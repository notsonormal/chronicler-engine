package sqlite_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func TestOpenSQLiteLogsMigrationAndOpen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "logged.db")
	latest := len(sqlite.Migrations())

	var buf bytes.Buffer
	debugLog := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	st, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: memstore.DefaultShipped(), Log: debugLog})
	memstore.WantOK(t, "OpenSQLite fresh", err)
	memstore.WantOK(t, "Close fresh", st.Close())

	freshOut := buf.String()
	wantMig := fmt.Sprintf("level=INFO msg=\"migrated database\" from_version=0 to_version=%d", latest)
	wantOpen := fmt.Sprintf("level=DEBUG msg=\"opened database\" path=%s schema_version=%d", dbPath, latest)
	if !strings.Contains(freshOut, wantMig) {
		t.Fatalf("missing migration log %q in:\n%s", wantMig, freshOut)
	}
	if !strings.Contains(freshOut, wantOpen) {
		t.Fatalf("missing open log %q in:\n%s", wantOpen, freshOut)
	}

	// Reopening at the current schema version logs open only (no migration).
	buf.Reset()
	st2, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: memstore.DefaultShipped(), Log: debugLog})
	memstore.WantOK(t, "OpenSQLite reopen", err)
	memstore.WantOK(t, "Close reopen", st2.Close())

	reopenOut := buf.String()
	if strings.Contains(reopenOut, "migrated database") {
		t.Fatalf("unexpected migration log on reopen:\n%s", reopenOut)
	}
	if !strings.Contains(reopenOut, wantOpen) {
		t.Fatalf("missing open log on reopen %q in:\n%s", wantOpen, reopenOut)
	}

	// At Info level, migration logs and debug open does not.
	buf.Reset()
	infoLog := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	infoDB := filepath.Join(t.TempDir(), "info.db")
	st3, err := sqlite.OpenSQLite(ctx, infoDB, ports.Options{Shipped: memstore.DefaultShipped(), Log: infoLog})
	memstore.WantOK(t, "OpenSQLite info", err)
	memstore.WantOK(t, "Close info", st3.Close())

	infoOut := buf.String()
	if !strings.Contains(infoOut, wantMig) {
		t.Fatalf("missing migration log at info level in:\n%s", infoOut)
	}
	if strings.Contains(infoOut, "opened database") {
		t.Fatalf("debug open log appeared at info level:\n%s", infoOut)
	}
}
