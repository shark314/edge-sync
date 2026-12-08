package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shark314/edge-sync/internal/store/sqlite"
)

func TestCLIReportsPendingAndConflicts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "edge.db")
	db, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO es_outbox(event_id, lane, origin_seq, created_hlc, envelope, state)
		VALUES(x'01', 2, 7, 1, x'00', 'pending')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO es_conflict(entity_type, entity_id, local, remote, policy, status)
		VALUES('inventory.part', x'70', x'61', x'62', 'manual', 'open')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	var status, pending, conflicts bytes.Buffer
	if err := run([]string{"status", "--db", path}, &status); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"pending", "--db", path}, &pending); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"conflicts", "--db", path}, &conflicts); err != nil {
		t.Fatal(err)
	}
	if status.String() != "pending: 1\nconflicts: 1\n" {
		t.Fatalf("status %q", status.String())
	}
	if !strings.Contains(pending.String(), "7 pending") {
		t.Fatalf("pending %q", pending.String())
	}
	if !strings.Contains(conflicts.String(), "inventory.part manual open") {
		t.Fatalf("conflicts %q", conflicts.String())
	}
}
