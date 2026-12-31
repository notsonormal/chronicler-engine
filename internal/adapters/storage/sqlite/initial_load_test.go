package sqlite_test

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func shippedWithConnection(id, name string) ports.Shipped {
	shipped := storetest.DefaultShipped()
	connID := ident.ConnectionID("conn-" + id)
	shipped.DefaultSettings.Connections = []settings.Connection{{
		ID: connID, Name: name, Provider: settings.ProviderMock, Model: "mock-1",
	}}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{
		Narration: connID, Quantifier: connID,
	}
	return shipped
}

func shippedWithoutConnections() ports.Shipped {
	shipped := storetest.DefaultShipped()
	shipped.DefaultSettings.Connections = nil
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{}
	return shipped
}

// [docs/specs/settings.md] SCENARIO: 67
func TestFreshDatabaseSeedsConnectionsAndSlotsFromShippedData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "fresh.db")
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	storetest.WantOK(t, "OpenSQLite", err)
	got, err := st.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	if len(got.Connections) != 1 || got.Connections[0].ID != "conn-file" || got.Connections[0].Name != "File Connection" {
		t.Fatalf("Connections = %+v", got.Connections)
	}
	if got.Slots.Narration != "conn-file" || got.Slots.Quantifier != "conn-file" {
		t.Fatalf("Slots = %+v", got.Slots)
	}
	if got.TextCheck.Mode != settings.TextCheckSpell {
		t.Fatalf("TextCheck = %+v, want shipped settings.json fields", got.TextCheck)
	}
	storetest.WantOK(t, "Close", st.Close())
}

// [docs/specs/settings.md] SCENARIO: 68
func TestExistingStoredConnectionsIgnoreChangedShippedConnections(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "existing.db")
	first, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	storetest.WantOK(t, "OpenSQLite first", err)
	storetest.WantOK(t, "Close first", first.Close())

	second, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("other", "Other Connection")})
	storetest.WantOK(t, "OpenSQLite second", err)
	defer func() { _ = second.Close() }()
	got, err := second.Settings(ctx)
	storetest.WantOK(t, "Settings", err)
	if len(got.Connections) != 1 || got.Connections[0].ID != "conn-file" || got.Connections[0].Name != "File Connection" {
		t.Fatalf("Connections = %+v, want stored File Connection", got.Connections)
	}
	if got.Slots.Narration != "conn-file" || got.Slots.Quantifier != "conn-file" {
		t.Fatalf("Slots = %+v, want stored slots", got.Slots)
	}
}

// [docs/specs/settings.md] SCENARIO: 69
func TestStoredSettingsWithNoConnectionTakeShippedConnectionsAndSlotsOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "zero.db")
	first, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithoutConnections()})
	storetest.WantOK(t, "OpenSQLite zero", err)
	zero, err := first.Settings(ctx)
	storetest.WantOK(t, "Settings zero", err)
	if len(zero.Connections) != 0 {
		t.Fatalf("fresh zero-Connection Settings = %+v", zero.Connections)
	}
	zero.TextCheck.Mode = settings.TextCheckGrammar
	storetest.WantOK(t, "SaveSettings zero Connections", first.SaveSettings(ctx, zero))
	storetest.WantOK(t, "Close zero", first.Close())

	second, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	storetest.WantOK(t, "OpenSQLite with file", err)
	got, err := second.Settings(ctx)
	storetest.WantOK(t, "Settings with file", err)
	if len(got.Connections) != 1 || got.Connections[0].ID != "conn-file" {
		t.Fatalf("Connections = %+v, want conn-file", got.Connections)
	}
	if got.Slots.Narration != "conn-file" || got.Slots.Quantifier != "conn-file" {
		t.Fatalf("Slots = %+v, want conn-file", got.Slots)
	}
	if got.TextCheck.Mode != settings.TextCheckGrammar {
		t.Fatalf("TextCheck = %+v, want stored grammar mode", got.TextCheck)
	}
	storetest.WantOK(t, "Close second", second.Close())

	third, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("other", "Other Connection")})
	storetest.WantOK(t, "OpenSQLite changed file", err)
	defer func() { _ = third.Close() }()
	got, err = third.Settings(ctx)
	storetest.WantOK(t, "Settings changed file", err)
	if len(got.Connections) != 1 || got.Connections[0].ID != "conn-file" {
		t.Fatalf("Connections = %+v, want stored conn-file to ignore changed file", got.Connections)
	}
	if got.TextCheck.Mode != settings.TextCheckGrammar {
		t.Fatalf("TextCheck = %+v, want stored grammar mode", got.TextCheck)
	}
}

// [docs/specs/settings.md] SCENARIO: 70
func TestReadOnlyOpenAppliesInitialConnectionsWithoutWriting(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "readonly.db")
	rw, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithoutConnections()})
	storetest.WantOK(t, "OpenSQLite", err)
	storetest.WantOK(t, "Close rw", rw.Close())
	for _, suffix := range []string{".lock", "-wal", "-shm"} {
		_ = os.Remove(dbPath + suffix)
	}
	before, err := os.ReadFile(dbPath)
	storetest.WantOK(t, "read before", err)

	ro, err := sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	storetest.WantOK(t, "OpenReadOnly", err)
	got, err := ro.Settings(ctx)
	storetest.WantOK(t, "Settings read-only", err)
	if len(got.Connections) != 1 || got.Connections[0].ID != "conn-file" || got.Slots.Narration != "conn-file" || got.Slots.Quantifier != "conn-file" {
		t.Fatalf("read-only initial Settings = %+v", got)
	}
	if got.TextCheck.Mode != settings.TextCheckSpell {
		t.Fatalf("read-only TextCheck = %+v, want stored mode", got.TextCheck)
	}
	storetest.WantOK(t, "Close ro", ro.Close())

	after, err := os.ReadFile(dbPath)
	storetest.WantOK(t, "read after", err)
	if !bytes.Equal(before, after) {
		t.Fatal("OpenReadOnly modified the database bytes")
	}
	for _, suffix := range []string{".lock", "-wal", "-shm"} {
		if _, statErr := os.Stat(dbPath + suffix); !os.IsNotExist(statErr) {
			t.Fatalf("OpenReadOnly created sidecar %s", dbPath+suffix)
		}
	}
}

// [docs/specs/settings.md] SCENARIO: 71
func TestStoredSlotNamingMissingConnectionStopsOpen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "missing-slot.db")
	rw, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithoutConnections()})
	storetest.WantOK(t, "OpenSQLite", err)
	storetest.WantOK(t, "Close rw", rw.Close())

	db, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw sqlite", err)
	_, err = db.ExecContext(ctx, `UPDATE settings SET slot_narration='ghost' WHERE id=1`)
	storetest.WantOK(t, "set missing slot", err)
	storetest.WantOK(t, "close raw", db.Close())

	_, err = sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	if err == nil || !strings.Contains(err.Error(), `narration connection "ghost"`) {
		t.Fatalf("OpenSQLite error = %v, want narration connection ghost", err)
	}
	_, err = sqlite.OpenReadOnly(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	if err == nil || !strings.Contains(err.Error(), `narration connection "ghost"`) {
		t.Fatalf("OpenReadOnly error = %v, want narration connection ghost", err)
	}
}
