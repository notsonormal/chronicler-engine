package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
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

func TestNonFreshDatabaseWithConnectionsAndNoSettingsRowKeepsConnections(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "existing.db")
	first, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("kept", "Kept Connection")})
	storetest.WantOK(t, "OpenSQLite first", err)
	storetest.WantOK(t, "Close first", first.Close())

	raw, err := sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw", err)
	_, err = raw.ExecContext(ctx, "DELETE FROM settings")
	storetest.WantOK(t, "delete settings row", err)
	storetest.WantOK(t, "close raw", raw.Close())

	second, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithConnection("file", "File Connection")})
	storetest.WantOK(t, "OpenSQLite second", err)
	if _, err := second.Settings(ctx); !errors.Is(err, ports.ErrMissingSettings) {
		t.Fatalf("Settings error = %v, want ErrMissingSettings", err)
	}
	storetest.WantOK(t, "Close second", second.Close())

	raw, err = sql.Open("sqlite", dbPath)
	storetest.WantOK(t, "open raw after", err)
	defer func() { _ = raw.Close() }()
	var id string
	storetest.WantOK(t, "query connection", raw.QueryRowContext(ctx, "SELECT id FROM connections").Scan(&id))
	if id != "conn-kept" {
		t.Fatalf("stored Connection id = %q, want conn-kept", id)
	}
}

func TestInitialConnectionsCheckErrorNamesTheDataFolders(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "existing.db")
	first, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shippedWithoutConnections()})
	storetest.WantOK(t, "OpenSQLite first", err)
	storetest.WantOK(t, "Close first", first.Close())

	bad := shippedWithoutConnections()
	bad.DefaultSettings.Connections = []settings.Connection{{
		ID: "bad", Name: "Bad", Provider: settings.ProviderCustom, Model: "m",
	}}
	bad.DefaultSettings.Slots = settings.ConnectionSlots{Narration: "bad", Quantifier: "bad"}
	_, err = sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: bad})
	if err == nil || !strings.Contains(err.Error(), "the initial Connections from the data folders") || strings.Contains(err.Error(), "stored Settings") {
		t.Fatalf("OpenSQLite error = %v, want the initial Connections from the data folders", err)
	}
}
