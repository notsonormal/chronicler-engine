package sqlite_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestOpenSQLiteCreatesTheMissingParentFolder(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "a", "b", "db.sqlite")
	st, err := sqlite.OpenSQLite(t.Context(), path, ports.Options{Shipped: storetest.DefaultShipped()})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("database file: %v", err)
	}
}

func TestOpenSQLiteNamesTheFolderItCannotCreate(t *testing.T) {
	t.Parallel()
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("not a folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(blocker, "db.sqlite")
	_, err := sqlite.OpenSQLite(t.Context(), path, ports.Options{Shipped: storetest.DefaultShipped()})
	if err == nil || !strings.Contains(err.Error(), "create the database folder") || !strings.Contains(err.Error(), blocker) {
		t.Fatalf("error = %v, want the folder %q named", err, blocker)
	}
}

func TestOpenReadOnlyCreatesNoFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dbPath := filepath.Join(root, "missing", "nested", "ro.db")
	st, err := sqlite.OpenReadOnly(t.Context(), dbPath, ports.Options{Shipped: storetest.DefaultShipped()})
	if st != nil {
		_ = st.Close()
		t.Fatal("OpenReadOnly succeeded for a missing file")
	}
	if err == nil {
		t.Fatal("want an error")
	}
	if _, statErr := os.Stat(filepath.Join(root, "missing")); !os.IsNotExist(statErr) {
		t.Fatalf("OpenReadOnly created the database folder: %v", statErr)
	}
}

func TestOpenSQLiteRejectedDefaultsCreateNoFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dbPath := filepath.Join(root, "missing", "nested", "db.sqlite")
	opts := ports.Options{Shipped: ports.Shipped{
		DefaultSettings: settings.Settings{Connections: []settings.Connection{{ID: "c", Name: " "}}},
	}}
	st, err := sqlite.OpenSQLite(t.Context(), dbPath, opts)
	if st != nil {
		_ = st.Close()
		t.Fatal("OpenSQLite accepted invalid DefaultSettings")
	}
	if err == nil {
		t.Fatal("want an error for the invalid DefaultSettings")
	}
	if _, statErr := os.Stat(filepath.Join(root, "missing")); !os.IsNotExist(statErr) {
		t.Fatalf("the database folder was created before the check: %v", statErr)
	}
}
