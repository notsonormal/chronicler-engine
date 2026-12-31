package storesuite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	// Pure-Go SQLite driver used solely by the judge to inspect database files directly.
	_ "modernc.org/sqlite"
)

func openRawSQLite(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("raw sql.Open(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func queryUserVersion(t *testing.T, db *sql.DB) int {
	t.Helper()
	var v int
	if err := db.QueryRowContext(context.Background(), "PRAGMA user_version").Scan(&v); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	return v
}

func queryJournalMode(t *testing.T, db *sql.DB) string {
	t.Helper()
	var mode string
	if err := db.QueryRowContext(context.Background(), "PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	return strings.ToLower(mode)
}

func assertIntegrityAndFK(t *testing.T, db *sql.DB, label string) {
	t.Helper()
	ctx := context.Background()
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil {
		t.Fatalf("%s: PRAGMA integrity_check: %v", label, err)
	}
	if integrity != "ok" {
		t.Fatalf("%s: PRAGMA integrity_check = %q, want \"ok\"", label, integrity)
	}
	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		t.Fatalf("%s: PRAGMA foreign_key_check: %v", label, err)
	}
	defer func() { _ = rows.Close() }()
	if rows.Next() {
		t.Fatalf("%s: PRAGMA foreign_key_check reported violation(s)", label)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: PRAGMA foreign_key_check rows: %v", label, err)
	}
}

func hasAnyForeignKeyDeclared(t *testing.T, db *sql.DB) bool {
	t.Helper()
	for _, tbl := range listUserTables(t, db) {
		if tableHasForeignKey(t, db, tbl) {
			return true
		}
	}
	return false
}

func tableHasForeignKey(t *testing.T, db *sql.DB, tbl string) bool {
	t.Helper()
	rows, err := db.QueryContext(t.Context(), fmt.Sprintf("PRAGMA foreign_key_list(%s)", quoteIdent(tbl)))
	if err != nil {
		t.Fatalf("PRAGMA foreign_key_list(%s): %v", tbl, err)
	}
	defer func() { _ = rows.Close() }()
	found := rows.Next()
	if err := rows.Err(); err != nil {
		t.Fatalf("PRAGMA foreign_key_list(%s) rows: %v", tbl, err)
	}
	return found
}

func listUserTables(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		t.Fatalf("list sqlite_master tables: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table name: %v", err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list tables rows: %v", err)
	}
	return tables
}

func deleteAllRowsFromNonEmptyTables(t *testing.T, db *sql.DB) int {
	t.Helper()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatalf("disable foreign_keys: %v", err)
	}
	total := 0
	for _, tbl := range listUserTables(t, db) {
		res, err := db.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", quoteIdent(tbl)))
		if err != nil {
			t.Fatalf("DELETE FROM %s: %v", tbl, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			t.Fatalf("RowsAffected %s: %v", tbl, err)
		}
		total += int(n)
	}
	return total
}

func deleteRowsWithSentinel(t *testing.T, db *sql.DB, sentinel string) int {
	t.Helper()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatalf("disable foreign_keys: %v", err)
	}
	deleted := 0
	for _, tbl := range listUserTables(t, db) {
		cols := tableColumns(t, db, tbl)
		for _, col := range cols {
			q := fmt.Sprintf("DELETE FROM %s WHERE CAST(%s AS TEXT) = ?", quoteIdent(tbl), quoteIdent(col))
			res, err := db.ExecContext(ctx, q, sentinel)
			if err != nil {
				continue
			}
			n, err := res.RowsAffected()
			if err != nil {
				t.Fatalf("RowsAffected %s.%s: %v", tbl, col, err)
			}
			deleted += int(n)
		}
	}
	return deleted
}

func tableColumns(t *testing.T, db *sql.DB, tbl string) []string {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), fmt.Sprintf("PRAGMA table_info(%s)", quoteIdent(tbl)))
	if err != nil {
		t.Fatalf("PRAGMA table_info(%s): %v", tbl, err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info: %v", err)
		}
		cols = append(cols, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("table_info rows: %v", err)
	}
	return cols
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func sidecarExists(path string) bool {
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(path + suffix); err == nil {
			return true
		}
	}
	return false
}
