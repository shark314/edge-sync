// Package sqlite opens the edge database and creates the sync tables.
package sqlite

import (
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS es_outbox (
  event_id BLOB PRIMARY KEY,
  lane INTEGER NOT NULL,
  origin_seq INTEGER NOT NULL,
  created_hlc INTEGER NOT NULL,
  envelope BLOB NOT NULL,
  state TEXT NOT NULL,
  attempts INTEGER NOT NULL DEFAULT 0,
  next_attempt_at INTEGER
);
CREATE TABLE IF NOT EXISTS es_inbox (
  origin_node BLOB NOT NULL,
  lane INTEGER NOT NULL,
  origin_seq INTEGER NOT NULL,
  event_id BLOB NOT NULL UNIQUE,
  applied_at INTEGER NOT NULL,
  PRIMARY KEY (origin_node, lane, origin_seq)
);
CREATE TABLE IF NOT EXISTS es_checkpoint (
  peer BLOB NOT NULL,
  direction TEXT NOT NULL,
  stream TEXT NOT NULL,
  last_seq INTEGER NOT NULL,
  last_hlc INTEGER NOT NULL,
  PRIMARY KEY (peer, direction, stream)
);
CREATE TABLE IF NOT EXISTS es_version (
  entity_type TEXT NOT NULL,
  entity_id BLOB NOT NULL,
  vv BLOB NOT NULL,
  tombstone INTEGER NOT NULL DEFAULT 0,
  deleted_hlc INTEGER,
  PRIMARY KEY (entity_type, entity_id)
);
CREATE TABLE IF NOT EXISTS es_conflict (
  id INTEGER PRIMARY KEY,
  entity_type TEXT NOT NULL,
  entity_id BLOB NOT NULL,
  local BLOB,
  remote BLOB,
  policy TEXT NOT NULL,
  status TEXT NOT NULL,
  resolved_by TEXT,
  resolved_at INTEGER
);
CREATE TABLE IF NOT EXISTS es_audit (
  seq INTEGER PRIMARY KEY,
  hlc INTEGER NOT NULL,
  actor BLOB,
  action TEXT NOT NULL,
  event_id BLOB,
  decision TEXT NOT NULL,
  detail TEXT
);
CREATE TABLE IF NOT EXISTS es_meta (
  key TEXT PRIMARY KEY,
  value BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS inventory_part (
  id TEXT PRIMARY KEY,
  qty TEXT NOT NULL DEFAULT '',
  location TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT ''
);
`

// Open creates the database at path if needed. The connection uses WAL
// and synchronous=FULL so a committed transaction survives a crash.
func Open(path string) (*sql.DB, error) {
	dsn, err := dsn(path)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func dsn(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	slash := filepath.ToSlash(abs)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash
	}
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(FULL)")
	u := url.URL{Scheme: "file", Path: slash, RawQuery: q.Encode()}
	return u.String(), nil
}
