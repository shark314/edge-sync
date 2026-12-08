// Package edgesync is the in-process API for recording local changes.
package edgesync

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"github.com/shark314/edge-sync/internal/envelope"
	"github.com/shark314/edge-sync/internal/hlc"
	"github.com/shark314/edge-sync/internal/id"
	"github.com/shark314/edge-sync/internal/store/sqlite"
	"github.com/shark314/edge-sync/internal/vv"
)

// Change is one local write. Fields are the entity values included in the event.
type Change struct {
	EntityType string
	EntityID   []byte
	Op         envelope.Op
	Fields     map[string]string
}

// Config opens an engine against one SQLite file.
type Config struct {
	Path       string
	NodeID     [16]byte
	PrivateKey ed25519.PrivateKey
	Now        func() time.Time
}

// Engine records events into the outbox of a local SQLite database.
type Engine struct {
	db     *sql.DB
	node   [16]byte
	signer envelope.Signer
	now    func() time.Time
}

// Open opens the database and remembers the node key for later records.
func Open(cfg Config) (*Engine, error) {
	if len(cfg.PrivateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("private key length %d", len(cfg.PrivateKey))
	}
	db, err := sqlite.Open(cfg.Path)
	if err != nil {
		return nil, err
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	pub, ok := cfg.PrivateKey.Public().(ed25519.PublicKey)
	if !ok {
		_ = db.Close()
		return nil, fmt.Errorf("private key has no Ed25519 public key")
	}
	return &Engine{
		db:   db,
		node: cfg.NodeID,
		signer: envelope.Signer{
			NodeID:     cfg.NodeID,
			PublicKey:  pub,
			PrivateKey: cfg.PrivateKey,
		},
		now: now,
	}, nil
}

// DB returns the database so a caller can write application rows on the same transaction.
func (e *Engine) DB() *sql.DB { return e.db }

// Close closes the database.
func (e *Engine) Close() error { return e.db.Close() }

// NodeID is this engine's node identifier.
func (e *Engine) NodeID() [16]byte { return e.node }

// Record writes a signed event to the outbox on tx. The caller's application
// write must use the same transaction so the two rows commit or roll back together.
func (e *Engine) Record(ctx context.Context, tx *sql.Tx, c Change) ([16]byte, error) {
	var zero [16]byte
	if tx == nil {
		return zero, fmt.Errorf("nil transaction")
	}
	seq, err := nextSeq(ctx, tx)
	if err != nil {
		return zero, err
	}
	packed, err := nextHLC(ctx, tx, e.now())
	if err != nil {
		return zero, err
	}
	base, err := loadVV(ctx, tx, c.EntityType, c.EntityID)
	if err != nil {
		return zero, err
	}
	eventID, err := id.NewUUIDv7(e.now())
	if err != nil {
		return zero, err
	}
	payload, err := json.Marshal(c.Fields)
	if err != nil {
		return zero, err
	}
	ev := envelope.Event{
		EventID:       eventID,
		OriginNode:    e.node,
		OriginSeq:     seq,
		HLC:           packed,
		EntityType:    c.EntityType,
		EntityID:      append([]byte(nil), c.EntityID...),
		Op:            c.Op,
		BaseVV:        base,
		SchemaVersion: "1.0.0",
		QoS:           2,
		PayloadType:   "type.edgesync.dev/fields",
		Payload:       payload,
	}
	signed, err := envelope.Sign(e.signer, ev)
	if err != nil {
		return zero, err
	}
	blob, err := json.Marshal(signed)
	if err != nil {
		return zero, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO es_outbox(event_id, lane, origin_seq, created_hlc, envelope, state)
		VALUES(?, ?, ?, ?, ?, 'pending')`,
		eventID[:], ev.QoS, seq, int64(packed), blob)
	if err != nil {
		return zero, fmt.Errorf("insert outbox: %w", err)
	}
	base[id.Hex(e.node)] = seq
	if err := saveVV(ctx, tx, c.EntityType, c.EntityID, base); err != nil {
		return zero, err
	}
	return eventID, nil
}

// PutPart writes one inventory row on tx. It is the sample application table.
func PutPart(ctx context.Context, tx *sql.Tx, partID string, fields map[string]string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO inventory_part(id, qty, location, note) VALUES(?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
		  qty = excluded.qty,
		  location = excluded.location,
		  note = excluded.note`,
		partID, fields["qty"], fields["location"], fields["note"])
	if err != nil {
		return fmt.Errorf("put part: %w", err)
	}
	return nil
}

func nextSeq(ctx context.Context, tx *sql.Tx) (uint64, error) {
	raw, err := meta(ctx, tx, "origin_seq")
	if err != nil {
		return 0, err
	}
	var seq uint64
	if len(raw) == 8 {
		seq = binary.BigEndian.Uint64(raw)
	}
	seq++
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], seq)
	if err := setMeta(ctx, tx, "origin_seq", buf[:]); err != nil {
		return 0, err
	}
	return seq, nil
}

func nextHLC(ctx context.Context, tx *sql.Tx, now time.Time) (uint64, error) {
	raw, err := meta(ctx, tx, "hlc")
	if err != nil {
		return 0, err
	}
	var clock hlc.Clock
	if len(raw) == 8 {
		clock.Restore(binary.BigEndian.Uint64(raw))
	}
	packed := clock.Tick(uint64(now.UnixMilli()))
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], packed)
	if err := setMeta(ctx, tx, "hlc", buf[:]); err != nil {
		return 0, err
	}
	return packed, nil
}

func loadVV(ctx context.Context, tx *sql.Tx, entityType string, entityID []byte) (vv.Vector, error) {
	var raw []byte
	err := tx.QueryRowContext(ctx, `
		SELECT vv FROM es_version WHERE entity_type = ? AND entity_id = ?`,
		entityType, entityID).Scan(&raw)
	if err == sql.ErrNoRows {
		return vv.Vector{}, nil
	}
	if err != nil {
		return nil, err
	}
	var out vv.Vector
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("version: %w", err)
	}
	if out == nil {
		out = vv.Vector{}
	}
	return out, nil
}

func saveVV(ctx context.Context, tx *sql.Tx, entityType string, entityID []byte, vector vv.Vector) error {
	raw, err := json.Marshal(vector)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO es_version(entity_type, entity_id, vv, tombstone) VALUES(?, ?, ?, 0)
		ON CONFLICT(entity_type, entity_id) DO UPDATE SET vv = excluded.vv`,
		entityType, entityID, raw)
	return err
}

func meta(ctx context.Context, tx *sql.Tx, key string) ([]byte, error) {
	var raw []byte
	err := tx.QueryRowContext(ctx, `SELECT value FROM es_meta WHERE key = ?`, key).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return raw, err
}

func setMeta(ctx context.Context, tx *sql.Tx, key string, value []byte) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO es_meta(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}
