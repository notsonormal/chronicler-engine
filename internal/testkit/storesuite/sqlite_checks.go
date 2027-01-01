package storesuite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func bootSettingsScenario() scenario {
	return scenario{
		Name: "boot_settings_on_a_missing_record_and_invalid_defaults",
		Run:  testBootSettings,
	}
}

func testBootSettings(t *testing.T, design storetest.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()

	badPath := filepath.Join(t.TempDir(), "bad-defaults.db")
	badShipped := storetest.DefaultShipped()
	badShipped.DefaultSettings.Slots.Narration = "does-not-exist"
	s, err := design.OpenSQLite(ctx, badPath, ports.Options{Shipped: badShipped})
	if s != nil {
		_ = s.Close()
		t.Fatal("OpenSQLite succeeded with invalid DefaultSettings")
	}
	storetest.WantErr(t, "invalid DefaultSettings", err, errtext.ErrInvalidInput)

	for _, tc := range []struct {
		name  string
		spoil func(*ports.Shipped)
	}{
		{
			name: "missing_mode_default_preset",
			spoil: func(sh *ports.Shipped) {
				b := sh.DefaultSettings.ModeDefaults[world.ModeNovel]
				b.System = "does-not-exist"
				sh.DefaultSettings.ModeDefaults[world.ModeNovel] = b
			},
		},
		{
			name: "wrong_type_mode_default_preset",
			spoil: func(sh *ports.Shipped) {
				b := sh.DefaultSettings.ModeDefaults[world.ModeNovel]
				b.System = "quant-default"
				sh.DefaultSettings.ModeDefaults[world.ModeNovel] = b
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			badMD := storetest.DefaultShipped()
			tc.spoil(&badMD)
			st, err := design.OpenSQLite(ctx, filepath.Join(t.TempDir(), "bad-md.db"), ports.Options{Shipped: badMD})
			if st != nil {
				_ = st.Close()
				t.Fatalf("OpenSQLite succeeded with %s", tc.name)
			}
			storetest.WantErr(t, tc.name, err, errtext.ErrInvalidInput)
			if design.OpenMemory != nil {
				mst, merr := design.OpenMemory(ports.Options{Shipped: badMD})
				if merr == nil {
					if mst != nil {
						_ = mst.Close()
					}
					t.Fatalf("OpenMemory succeeded with %s", tc.name)
				}
				storetest.WantErr(t, tc.name+" memory", merr, errtext.ErrInvalidInput)
			}
		})
	}
	validStore, err := design.OpenSQLite(ctx, badPath, ports.Options{Shipped: storetest.DefaultShipped()})
	storetest.WantOK(t, "OpenSQLite after failed open", err)
	storetest.WantOK(t, "close validStore", validStore.Close())

	path := filepath.Join(t.TempDir(), "no-reseed.db")
	shipped := storetest.DefaultShipped()
	st, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	storetest.WantOK(t, "initial OpenSQLite", err)
	t.Cleanup(func() { _ = st.Close() })
	_, err = st.Settings(ctx)
	storetest.WantOK(t, "Settings seeded on fresh DB", err)
	storetest.WantOK(t, "close before raw delete", st.Close())

	raw := openRawSQLite(t, path)
	if removed := deleteAllRowsFromNonEmptyTables(t, raw); removed == 0 {
		t.Fatal("expected raw SQL delete to remove boot-seeded Settings row(s)")
	}
	storetest.WantOK(t, "close raw db", raw.Close())

	reopened, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: shipped})
	storetest.WantOK(t, "reopen after deleting Settings", err)
	t.Cleanup(func() { _ = reopened.Close() })
	if _, err := reopened.Settings(ctx); err == nil {
		t.Fatal("Settings after reopen succeeded, want the missing record left unchanged")
	} else {
		storetest.WantReadErr(t, "Settings after reopen", err, failure.RecordSettings, ports.ErrMissingSettings)
	}
	storetest.WantOK(t, "close reopened before bad-defaults reopen", reopened.Close())

	reopenedBad, err := design.OpenSQLite(ctx, path, ports.Options{Shipped: badShipped})
	storetest.WantOK(t, "reopen existing DB with invalid DefaultSettings", err)
	t.Cleanup(func() { _ = reopenedBad.Close() })
}

func danglingInitialGameScenario() scenario {
	return scenario{
		Name: "dangling_initial_game_pointer_fails_loudly",
		Run:  testDanglingInitialGamePointer,
	}
}

func testDanglingInitialGamePointer(t *testing.T, design storetest.Design) {
	if design.OpenSQLite == nil {
		t.Fatal("design.OpenSQLite is nil")
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "dangling.db")
	opts := ports.Options{Shipped: storetest.DefaultShipped()}
	st, err := design.OpenSQLite(ctx, path, opts)
	storetest.WantOK(t, "OpenSQLite", err)
	t.Cleanup(func() { _ = st.Close() })

	const sentinelName = "__dangling_game_probe__"
	_, err = st.CreateGame(ctx, story.NewGame{
		WorldKey: "alpha", PersonaKey: "hero-alpha", Name: sentinelName, DisplayName: "Probe", Settings: storetest.SampleGameSettings(),
	})
	storetest.WantOK(t, "CreateGame probe", err)
	storetest.WantOK(t, "close before raw delete", st.Close())

	// Foreign keys are off so the initial Game pointer is left dangling.
	raw := openRawSQLite(t, path)
	if removed := deleteRowsWithSentinel(t, raw, sentinelName); removed == 0 {
		t.Fatal("failed to locate and remove probe Game row via raw SQL")
	}
	storetest.WantOK(t, "close raw db", raw.Close())

	reopened, err := design.OpenSQLite(ctx, path, opts)
	storetest.WantOK(t, "reopen dangling", err)
	t.Cleanup(func() { _ = reopened.Close() })

	_, _, err = reopened.InitialGame(ctx)
	storetest.WantReadErr(t, "InitialGame dangling", err, failure.RecordGame, errtext.ErrNotFound)
	page, err := reopened.ListSavedGames(ctx, nil, 1, 50)
	storetest.WantOK(t, "ListSavedGames after dangling probe", err)
	if page.Total != 0 {
		t.Fatalf("ListSavedGames Total = %d, want 0", page.Total)
	}
	// The pointer must not be silently cleared or repaired.
	_, _, err = reopened.InitialGame(ctx)
	storetest.WantReadErr(t, "InitialGame dangling repeated", err, failure.RecordGame, errtext.ErrNotFound)
}
