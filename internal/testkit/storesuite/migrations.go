package storesuite

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

// txKeywordRe matches standalone SQLite transaction-control statements (BEGIN/COMMIT)
// while allowing BEGIN inside CREATE TRIGGER ... BEGIN ... END; blocks.
var txKeywordRe = regexp.MustCompile(`(?i)(^|;)\s*(begin(\s+(deferred|immediate|exclusive))?(\s+transaction)?|commit(\s+transaction)?)\s*(;|$)`)

func migrationsGroup() group {
	return group{
		Name: "migrations",
		Scenarios: []scenario{
			{Name: "contiguous_immutable_ddl_only", Covers: "S1", Run: testMigrationsContract},
			{Name: "step_by_step_and_incremental_resume", Covers: "S2", Run: testMigrationsStepAndResume},
			{Name: "schema_too_new_no_mutation_or_sidecars", Covers: "S2", Run: testSchemaTooNew},
			{Name: "wal_foreign_keys_and_bad_paths", Covers: "S3,S4", Run: testWALAndBadPaths},
		},
	}
}

func testMigrationsContract(t *testing.T, design memstore.Design) {
	if design.Migrations == nil {
		t.Fatal("design.Migrations is nil")
	}
	m1 := design.Migrations()
	if len(m1) == 0 {
		t.Fatal("Migrations() returned empty slice")
	}
	for i, m := range m1 {
		want := i + 1
		if m.Version != want {
			t.Fatalf("migration[%d].Version = %d, want contiguous %d", i, m.Version, want)
		}
		if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.SQL) == "" {
			t.Fatalf("migration %d has empty Name or SQL", m.Version)
		}
		stripped := stripSQLComments(m.SQL)
		if txKeywordRe.MatchString(stripped) {
			t.Fatalf("migration %d (%s) contains BEGIN or COMMIT in DDL: %s", m.Version, m.Name, stripped)
		}
	}
	// Fresh copy check: mutating returned slice must not affect subsequent calls.
	origName := m1[0].Name
	origSQL := m1[0].SQL
	m1[0].Name = "MUTATED"
	m1[0].SQL = "MUTATED"
	m2 := design.Migrations()
	if len(m2) != len(m1) || m2[0].Name != origName || m2[0].SQL != origSQL {
		t.Fatalf("Migrations() did not return a fresh copy")
	}
}

func testMigrationsStepAndResume(t *testing.T, design memstore.Design) {
	if design.Migrations == nil || design.OpenSQLite == nil {
		t.Fatal("design.Migrations or OpenSQLite is nil")
	}
	migs := design.Migrations()
	if len(migs) == 0 {
		t.Fatal("Migrations() is empty")
	}
	ctx := context.Background()

	// Step-by-step build from empty DB checking user_version, integrity and FK check after each step.
	stepPath := filepath.Join(t.TempDir(), "step.db")
	db := openRawSQLite(t, stepPath)
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("enable foreign_keys: %v", err)
	}
	for _, m := range migs {
		tx, err := db.BeginTx(ctx, nil)
		memstore.WantOK(t, fmt.Sprintf("begin migration %d", m.Version), err)
		if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
			_ = tx.Rollback()
			t.Fatalf("migration %d (%s) failed: %v", m.Version, m.Name, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
			_ = tx.Rollback()
			t.Fatalf("set user_version %d: %v", m.Version, err)
		}
		memstore.WantOK(t, fmt.Sprintf("commit migration %d", m.Version), tx.Commit())
		if got := queryUserVersion(t, db); got != m.Version {
			t.Fatalf("user_version after migration %d = %d", m.Version, got)
		}
		assertIntegrityAndFK(t, db, fmt.Sprintf("after migration %d", m.Version))
	}

	// Incremental resume from partial k < N when len(migs) > 1 (or 0 when len(migs) == 1).
	resumePath := filepath.Join(t.TempDir(), "resume.db")
	k := len(migs) / 2
	rdb := openRawSQLite(t, resumePath)
	for i := range k {
		m := migs[i]
		_, err := rdb.ExecContext(ctx, m.SQL)
		memstore.WantOK(t, fmt.Sprintf("partial migration %d", m.Version), err)
		_, err = rdb.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version))
		memstore.WantOK(t, "partial user_version", err)
	}
	memstore.WantOK(t, "close partial db", rdb.Close())

	store, err := design.OpenSQLite(ctx, resumePath, ports.Options{Shipped: memstore.DefaultShipped()})
	memstore.WantOK(t, "OpenSQLite resume", err)
	t.Cleanup(func() { _ = store.Close() })
	checkDB := openRawSQLite(t, resumePath)
	if got := queryUserVersion(t, checkDB); got != len(migs) {
		t.Fatalf("resumed user_version = %d, want %d", got, len(migs))
	}
	assertIntegrityAndFK(t, checkDB, "after resume")
}

func testSchemaTooNew(t *testing.T, design memstore.Design) {
	if design.Migrations == nil || design.OpenSQLite == nil {
		t.Fatal("design.Migrations or OpenSQLite is nil")
	}
	n := len(design.Migrations())
	if n == 0 {
		t.Fatal("Migrations() is empty")
	}
	path := filepath.Join(t.TempDir(), "future.db")
	db := openRawSQLite(t, path)
	_, err := db.ExecContext(context.Background(), fmt.Sprintf("PRAGMA user_version = %d", n+1))
	memstore.WantOK(t, "set future user_version", err)
	memstore.WantOK(t, "close future db", db.Close())

	beforeHash := fileSHA256(t, path)
	if sidecarExists(path) {
		t.Fatal("sidecar file existed before OpenSQLite")
	}
	store, err := design.OpenSQLite(context.Background(), path, ports.Options{Shipped: memstore.DefaultShipped()})
	if store != nil {
		_ = store.Close()
		t.Fatal("OpenSQLite returned non-nil Store for newer schema")
	}
	memstore.WantErr(t, "OpenSQLite schema too new", err, ports.ErrSchemaTooNew)
	if afterHash := fileSHA256(t, path); afterHash != beforeHash {
		t.Fatalf("OpenSQLite modified future DB file bytes: %s -> %s", beforeHash, afterHash)
	}
	if sidecarExists(path) {
		t.Fatal("OpenSQLite created -wal or -shm sidecar for newer schema")
	}
}

func testWALAndBadPaths(t *testing.T, design memstore.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()
	for _, bad := range []string{"", ":memory:"} {
		store, err := design.OpenSQLite(ctx, bad, ports.Options{Shipped: memstore.DefaultShipped()})
		if store != nil {
			_ = store.Close()
		}
		memstore.WantErr(t, fmt.Sprintf("OpenSQLite(%q)", bad), err, errtext.ErrInvalidInput)
	}
	// Nil Clock and nil OnCommit must work cleanly.
	path := filepath.Join(t.TempDir(), "wal.db")
	store, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: memstore.DefaultShipped()})
	memstore.WantOK(t, "OpenSQLite nil clock/callback", err)
	t.Cleanup(func() { _ = store.Close() })

	db := openRawSQLite(t, path)
	if mode := queryJournalMode(t, db); mode != "wal" {
		t.Fatalf("PRAGMA journal_mode = %q, want \"wal\"", mode)
	}
	if !hasAnyForeignKeyDeclared(t, db) {
		t.Fatalf("schema declares no foreign keys")
	}
	assertIntegrityAndFK(t, db, "fresh wal db")
}

func stripSQLComments(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		switch {
		case s[i] == '\'':
			b.WriteByte(s[i])
			i++
			for i < len(s) {
				b.WriteByte(s[i])
				if s[i] == '\'' {
					i++
					if i < len(s) && s[i] == '\'' {
						b.WriteByte(s[i])
						i++
						continue
					}
					break
				}
				i++
			}
		case i+1 < len(s) && s[i] == '-' && s[i+1] == '-':
			i += 2
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case i+1 < len(s) && s[i] == '/' && s[i+1] == '*':
			b.WriteByte(' ')
			i += 2
			for i < len(s) {
				if i+1 < len(s) && s[i] == '*' && s[i+1] == '/' {
					i += 2
					break
				}
				i++
			}
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}
