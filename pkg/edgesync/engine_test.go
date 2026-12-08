package edgesync

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/shark314/edge-sync/internal/envelope"
	"github.com/shark314/edge-sync/internal/id"
	"github.com/shark314/edge-sync/internal/store/sqlite"
)

func openTest(t *testing.T) *Engine {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = pub
	node, err := id.NewNodeID()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "edge.db")
	e, err := Open(Config{
		Path:       path,
		NodeID:     node,
		PrivateKey: priv,
		Now:        func() time.Time { return time.UnixMilli(1_700_000_000_000) },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

func TestDurablePragmas(t *testing.T) {
	e := openTest(t)
	var journal string
	if err := e.DB().QueryRow(`PRAGMA journal_mode`).Scan(&journal); err != nil {
		t.Fatal(err)
	}
	if journal != "wal" {
		t.Fatalf("journal_mode=%s", journal)
	}
	var syncMode int
	if err := e.DB().QueryRow(`PRAGMA synchronous`).Scan(&syncMode); err != nil {
		t.Fatal(err)
	}
	if syncMode != 2 {
		t.Fatalf("synchronous=%d, want FULL (2)", syncMode)
	}
	rows, err := e.DB().Query(`SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		got[name] = true
	}
	for _, name := range []string{"es_outbox", "es_inbox", "es_checkpoint", "es_version", "es_conflict", "es_audit", "es_meta"} {
		if !got[name] {
			t.Fatalf("missing table %s", name)
		}
	}
}

func TestRecordRollsBackWithTheAppRow(t *testing.T) {
	e := openTest(t)
	ctx := context.Background()
	tx, err := e.DB().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{"qty": "1", "location": "dock", "note": "a"}
	if err := PutPart(ctx, tx, "p1", fields); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Record(ctx, tx, Change{
		EntityType: "inventory.part",
		EntityID:   []byte("p1"),
		Op:         envelope.OpInsert,
		Fields:     fields,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := count(t, e.DB(), `SELECT COUNT(*) FROM es_outbox`); n != 0 {
		t.Fatalf("outbox rows after rollback: %d", n)
	}
	if n := count(t, e.DB(), `SELECT COUNT(*) FROM inventory_part`); n != 0 {
		t.Fatalf("part rows after rollback: %d", n)
	}

	tx, err = e.DB().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := PutPart(ctx, tx, "p1", fields); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Record(ctx, tx, Change{
		EntityType: "inventory.part",
		EntityID:   []byte("p1"),
		Op:         envelope.OpInsert,
		Fields:     fields,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := count(t, e.DB(), `SELECT COUNT(*) FROM es_outbox`); n != 1 {
		t.Fatalf("outbox rows after commit: %d", n)
	}
	if n := count(t, e.DB(), `SELECT COUNT(*) FROM inventory_part`); n != 1 {
		t.Fatalf("part rows after commit: %d", n)
	}
}

func TestRecordSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "edge.db")
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = pub
	node, err := id.NewNodeID()
	if err != nil {
		t.Fatal(err)
	}
	const total = 1000
	var e *Engine
	for i := 0; i < total; i++ {
		if i%200 == 0 {
			if e != nil {
				if err := e.Close(); err != nil {
					t.Fatal(err)
				}
			}
			e, err = Open(Config{Path: path, NodeID: node, PrivateKey: priv})
			if err != nil {
				t.Fatal(err)
			}
		}
		tx, err := e.DB().BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		fields := map[string]string{"qty": "1"}
		if err := PutPart(ctx, tx, "p", fields); err != nil {
			t.Fatal(err)
		}
		if _, err := e.Record(ctx, tx, Change{
			EntityType: "inventory.part",
			EntityID:   []byte("p"),
			Op:         envelope.OpUpdate,
			Fields:     fields,
		}); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if n := count(t, db, `SELECT COUNT(*) FROM es_outbox`); n != total {
		t.Fatalf("outbox rows after restart: %d", n)
	}
	var gaps int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM (
		  SELECT origin_seq, LAG(origin_seq) OVER (ORDER BY origin_seq) AS prev
		  FROM es_outbox
		) WHERE prev IS NOT NULL AND origin_seq != prev + 1`).Scan(&gaps)
	if err != nil {
		t.Fatal(err)
	}
	if gaps != 0 {
		t.Fatalf("origin_seq gaps: %d", gaps)
	}
}

func count(t *testing.T, db *sql.DB, q string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
