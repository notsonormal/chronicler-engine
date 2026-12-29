package storesuite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func bootSettingsScenario() scenario {
	return scenario{
		Name:   "boot_settings_only_on_brand_new_and_invalid_defaults",
		Covers: "S16",
		Run:    testBootSettings,
	}
}

func testBootSettings(t *testing.T, design memstore.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()

	// Invalid non-empty DefaultSettings must fail open cleanly and release the file lock.
	badPath := filepath.Join(t.TempDir(), "bad-defaults.db")
	badShipped := memstore.DefaultShipped()
	badShipped.DefaultSettings.Slots.Narration = "does-not-exist"
	s, err := design.OpenSQLite(ctx, badPath, ports.Options{Shipped: badShipped})
	if s != nil {
		_ = s.Close()
		t.Fatal("OpenSQLite succeeded with invalid DefaultSettings")
	}
	memstore.WantErr(t, "invalid DefaultSettings", err, errtext.ErrInvalidInput)
	// Opening again with valid DefaultSettings proves the lock was released.
	validStore, err := design.OpenSQLite(ctx, badPath, ports.Options{Shipped: memstore.DefaultShipped()})
	memstore.WantOK(t, "OpenSQLite after failed open", err)
	memstore.WantOK(t, "close validStore", validStore.Close())

	// Seeded Settings row deleted via raw SQL must NOT be re-seeded on reopen (user_version > 0).
	path := filepath.Join(t.TempDir(), "no-reseed.db")
	shipped := memstore.DefaultShipped()
	st, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	memstore.WantOK(t, "initial OpenSQLite", err)
	t.Cleanup(func() { _ = st.Close() })
	_, err = st.Settings(ctx)
	memstore.WantOK(t, "Settings seeded on fresh DB", err)
	memstore.WantOK(t, "close before raw delete", st.Close())

	raw := openRawSQLite(t, path)
	if removed := deleteAllRowsFromNonEmptyTables(t, raw); removed == 0 {
		t.Fatal("expected raw SQL delete to remove boot-seeded Settings row(s)")
	}
	memstore.WantOK(t, "close raw db", raw.Close())

	reopened, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	memstore.WantOK(t, "reopen after deleting Settings", err)
	t.Cleanup(func() { _ = reopened.Close() })
	_, err = reopened.Settings(ctx)
	memstore.WantReadErr(t, "Settings after reopen", err, failure.RecordSettings, ports.ErrMissingSettings)
	memstore.WantOK(t, "close reopened before bad-defaults reopen", reopened.Close())

	// Reopening an existing database (user_version > 0) skips DefaultSettings validation.
	reopenedBad, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: badShipped})
	memstore.WantOK(t, "reopen existing DB with invalid DefaultSettings", err)
	t.Cleanup(func() { _ = reopenedBad.Close() })
}

func danglingActiveScenario() scenario {
	return scenario{
		Name:   "dangling_active_pointer_fails_loudly",
		Covers: "S21,S22",
		Run:    testDanglingActivePointer,
	}
}

func testDanglingActivePointer(t *testing.T, design memstore.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dangling.db")
	opts := ports.Options{Shipped: memstore.DefaultShipped()}
	st, err := design.OpenSQLite(ctx, path, opts)
	memstore.WantOK(t, "OpenSQLite", err)
	t.Cleanup(func() { _ = st.Close() })

	const sentinelName = "__dangling_game_probe__"
	_, err = st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: sentinelName, DisplayName: "Probe", Settings: memstore.SampleGameSettings(),
	})
	memstore.WantOK(t, "CreateGame probe", err)
	memstore.WantOK(t, "close before raw delete", st.Close())

	// Delete only the Game row(s) containing sentinelName with foreign_keys OFF so the active
	// Game pointer remains dangling.
	raw := openRawSQLite(t, path)
	if removed := deleteRowsWithSentinel(t, raw, sentinelName); removed == 0 {
		t.Fatal("failed to locate and remove probe Game row via raw SQL")
	}
	memstore.WantOK(t, "close raw db", raw.Close())

	reopened, err := design.OpenSQLite(ctx, path, opts)
	memstore.WantOK(t, "reopen dangling", err)
	t.Cleanup(func() { _ = reopened.Close() })

	_, _, err = reopened.ActiveGame(ctx)
	memstore.WantReadErr(t, "ActiveGame dangling", err, failure.RecordGame, errtext.ErrNotFound)
	page, err := reopened.ListSavedGames(ctx, nil, 1, 50)
	memstore.WantOK(t, "ListSavedGames after dangling probe", err)
	if page.Total != 0 {
		t.Fatalf("ListSavedGames Total = %d, want 0", page.Total)
	}
	// Repeated read must still fail (pointer must not be silently cleared or repaired).
	_, _, err = reopened.ActiveGame(ctx)
	memstore.WantReadErr(t, "ActiveGame dangling repeated", err, failure.RecordGame, errtext.ErrNotFound)
}
