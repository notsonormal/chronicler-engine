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
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// txKeywordRe matches standalone SQLite transaction-control statements (BEGIN/COMMIT)
// while allowing BEGIN inside CREATE TRIGGER ... BEGIN ... END; blocks.
var txKeywordRe = regexp.MustCompile(`(?i)(^|;)\s*(begin(\s+(deferred|immediate|exclusive))?(\s+transaction)?|commit(\s+transaction)?)\s*(;|$)`)

func migrationsGroup() group {
	return group{
		Name: "migrations",
		Scenarios: []scenario{
			{Name: "ordered_immutable_ddl_only", Run: testMigrationsContract},
			{Name: "step_by_step_and_reopen", Run: testMigrationsStepAndReopen},
			{Name: "older_version_rolls_back", Run: testOlderVersionRollsBack},
			{Name: "schema_too_new_no_mutation_or_sidecars", Run: testSchemaTooNew},
			{Name: "wal_foreign_keys_and_bad_paths", Run: testWALAndBadPaths},
		},
	}
}

func newestMigrationVersion(migs []ports.Migration) int {
	newest := 0
	for _, m := range migs {
		if m.Version > newest {
			newest = m.Version
		}
	}
	return newest
}

func testMigrationsContract(t *testing.T, design storetest.Design) {
	if design.Migrations == nil {
		t.Fatal("design.Migrations is nil")
	}
	m1 := design.Migrations()
	if len(m1) == 0 {
		t.Fatal("Migrations() returned empty slice")
	}
	for i, m := range m1 {
		if m.Version <= 0 {
			t.Fatalf("migration[%d].Version = %d, want positive", i, m.Version)
		}
		if i > 0 && m.Version <= m1[i-1].Version {
			t.Fatalf("migration[%d].Version = %d, want after %d", i, m.Version, m1[i-1].Version)
		}
		if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.SQL) == "" {
			t.Fatalf("migration %d has empty Name or SQL", m.Version)
		}
		stripped := stripSQLComments(m.SQL)
		if txKeywordRe.MatchString(stripped) {
			t.Fatalf("migration %d (%s) contains BEGIN or COMMIT in DDL: %s", m.Version, m.Name, stripped)
		}
	}
	origName := m1[0].Name
	origSQL := m1[0].SQL
	m1[0].Name = "MUTATED"
	m1[0].SQL = "MUTATED"
	m2 := design.Migrations()
	if len(m2) != len(m1) || m2[0].Name != origName || m2[0].SQL != origSQL {
		t.Fatalf("Migrations() did not return a fresh copy")
	}
}

func testMigrationsStepAndReopen(t *testing.T, design storetest.Design) {
	if design.Migrations == nil || design.OpenSQLite == nil {
		t.Fatal("design.Migrations or OpenSQLite is nil")
	}
	migs := design.Migrations()
	if len(migs) == 0 {
		t.Fatal("Migrations() is empty")
	}
	newest := newestMigrationVersion(migs)
	ctx := context.Background()

	stepPath := filepath.Join(t.TempDir(), "step.db")
	db := openRawSQLite(t, stepPath)
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("enable foreign_keys: %v", err)
	}
	for _, m := range migs {
		tx, err := db.BeginTx(ctx, nil)
		storetest.WantOK(t, fmt.Sprintf("begin migration %d", m.Version), err)
		if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
			_ = tx.Rollback()
			t.Fatalf("migration %d (%s) failed: %v", m.Version, m.Name, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
			_ = tx.Rollback()
			t.Fatalf("set user_version %d: %v", m.Version, err)
		}
		storetest.WantOK(t, fmt.Sprintf("commit migration %d", m.Version), tx.Commit())
		if got := queryUserVersion(t, db); got != m.Version {
			t.Fatalf("user_version after migration %d = %d", m.Version, got)
		}
		assertIntegrityAndFK(t, db, fmt.Sprintf("after migration %d", m.Version))
	}
	storetest.WantOK(t, "close stepped db", db.Close())

	store, err := design.OpenSQLite(ctx, stepPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite on the stepped database", err)
	t.Cleanup(func() { _ = store.Close() })
	checkDB := openRawSQLite(t, stepPath)
	if got := queryUserVersion(t, checkDB); got != newest {
		t.Fatalf("user_version after reopening the stepped database = %d, want %d", got, newest)
	}
	assertIntegrityAndFK(t, checkDB, "after reopening the stepped database")
}

func testOlderVersionRollsBack(t *testing.T, design storetest.Design) {
	if design.Migrations == nil || design.OpenSQLite == nil {
		t.Fatal("design.Migrations or OpenSQLite is nil")
	}
	newest := newestMigrationVersion(design.Migrations())
	older := newest - 1
	if older <= 0 {
		t.Fatalf("newest Migration Version = %d, want an older positive Version to test", newest)
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "older.db")
	st, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite fresh database", err)
	gid, err := st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "kept", DisplayName: "Kept Game", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame on fresh database", err)
	storetest.WantOK(t, "close fresh database", st.Close())

	db := openRawSQLite(t, path)
	storetest.WantOK(t, "set older user_version", func() error {
		_, err := db.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", older))
		return err
	}())
	if got := queryUserVersion(t, db); got != older {
		t.Fatalf("user_version before reopen = %d, want %d", got, older)
	}
	storetest.WantOK(t, "close older database", db.Close())

	reopened, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: storetest.DefaultShipped()})
	if reopened != nil {
		_ = reopened.Close()
		t.Fatal("OpenSQLite returned a store for an older non-empty database")
	}
	if err == nil {
		t.Fatal("OpenSQLite on an older non-empty database succeeded, want the Migration to fail")
	}

	check := openRawSQLite(t, path)
	if got := queryUserVersion(t, check); got != older {
		t.Fatalf("user_version after failed Migration = %d, want %d (transaction rolled back)", got, older)
	}
	var name string
	if err := check.QueryRowContext(ctx, "SELECT name FROM games WHERE id=?", gid).Scan(&name); err != nil {
		t.Fatalf("committed Game missing after failed Migration: %v", err)
	}
	if name != "kept" {
		t.Fatalf("Game name after failed Migration = %q, want %q", name, "kept")
	}
	assertIntegrityAndFK(t, check, "after failed older-version Migration")
}

func testSchemaTooNew(t *testing.T, design storetest.Design) {
	if design.Migrations == nil || design.OpenSQLite == nil {
		t.Fatal("design.Migrations or OpenSQLite is nil")
	}
	newest := newestMigrationVersion(design.Migrations())
	if newest == 0 {
		t.Fatal("Migrations() is empty")
	}
	path := filepath.Join(t.TempDir(), "future.db")
	db := openRawSQLite(t, path)
	_, err := db.ExecContext(context.Background(), fmt.Sprintf("PRAGMA user_version = %d", newest+1))
	storetest.WantOK(t, "set future user_version", err)
	storetest.WantOK(t, "close future db", db.Close())

	beforeHash := fileSHA256(t, path)
	if sidecarExists(path) {
		t.Fatal("sidecar file existed before OpenSQLite")
	}
	store, err := design.OpenSQLite(context.Background(), path, ports.Options{Shipped: storetest.DefaultShipped()})
	if store != nil {
		_ = store.Close()
		t.Fatal("OpenSQLite returned non-nil Store for newer schema")
	}
	storetest.WantErr(t, "OpenSQLite schema too new", err, ports.ErrSchemaTooNew)
	if afterHash := fileSHA256(t, path); afterHash != beforeHash {
		t.Fatalf("OpenSQLite modified future DB file bytes: %s -> %s", beforeHash, afterHash)
	}
	if sidecarExists(path) {
		t.Fatal("OpenSQLite created -wal or -shm sidecar for newer schema")
	}
}

func testWALAndBadPaths(t *testing.T, design storetest.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()
	for _, bad := range []string{"", ":memory:"} {
		store, err := design.OpenSQLite(ctx, bad, ports.Options{Shipped: storetest.DefaultShipped()})
		if store != nil {
			_ = store.Close()
		}
		storetest.WantErr(t, fmt.Sprintf("OpenSQLite(%q)", bad), err, errtext.ErrInvalidInput)
	}
	path := filepath.Join(t.TempDir(), "wal.db")
	store, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite nil clock/callback", err)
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
