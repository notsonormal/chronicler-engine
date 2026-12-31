package sqlite_test

import (
	"context"
	"path/filepath"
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
