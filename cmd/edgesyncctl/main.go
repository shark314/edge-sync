// Command edgesyncctl reports pending and conflicting work in a local database.
package main

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shark314/edge-sync/internal/store/sqlite"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: edgesyncctl status|pending|conflicts --db PATH")
	}
	cmd := args[0]
	dbPath, err := flagDB(args[1:])
	if err != nil {
		return err
	}
	db, err := sqlite.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	switch cmd {
	case "status":
		return writeStatus(db, w)
	case "pending":
		return writePending(db, w)
	case "conflicts":
		return writeConflicts(db, w)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func flagDB(args []string) (string, error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--db" && i+1 < len(args) {
			return args[i+1], nil
		}
		if strings.HasPrefix(args[i], "--db=") {
			return strings.TrimPrefix(args[i], "--db="), nil
		}
	}
	return "", fmt.Errorf("missing --db PATH")
}

func writeStatus(db *sql.DB, w io.Writer) error {
	pending, err := scalar(db, `SELECT COUNT(*) FROM es_outbox WHERE state = 'pending'`)
	if err != nil {
		return err
	}
	conflicts, err := scalar(db, `SELECT COUNT(*) FROM es_conflict WHERE status = 'open'`)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "pending: %d\nconflicts: %d\n", pending, conflicts)
	return err
}

func writePending(db *sql.DB, w io.Writer) error {
	rows, err := db.Query(`SELECT origin_seq, state FROM es_outbox WHERE state = 'pending' ORDER BY origin_seq`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var seq int64
		var state string
		if err := rows.Scan(&seq, &state); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%d %s\n", seq, state); err != nil {
			return err
		}
	}
	return rows.Err()
}

func writeConflicts(db *sql.DB, w io.Writer) error {
	rows, err := db.Query(`SELECT entity_type, policy, status FROM es_conflict WHERE status = 'open' ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var entity, policy, status string
		if err := rows.Scan(&entity, &policy, &status); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "%s %s %s\n", entity, policy, status); err != nil {
			return err
		}
	}
	return rows.Err()
}

func scalar(db *sql.DB, q string) (int, error) {
	var n int
	err := db.QueryRow(q).Scan(&n)
	return n, err
}
