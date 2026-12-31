package storesuite

import (
	"context"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/memstore"
)

func settingsGroup() group {
	return group{
		Name: "settings",
		Scenarios: []scenario{
			{Name: "save_settings_validation_and_trim", Run: testSaveSettings},
			{Name: "delete_connection_rules", Run: testDeleteConnection},
			{Name: "set_mode_default_rules", Run: testSetModeDefault},
			{Name: "missing_settings_errors", Run: testMissingSettings},
		},
	}
}

func testSaveSettings(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, b memstore.Backend) {
		invalid := memstore.DefaultSettings()
		invalid.Slots.Narration = "ghost"
		memstore.WantErr(t, "invalid Settings", env.Store.SaveSettings(ctx, invalid), errtext.ErrInvalidInput)

		s := memstore.DefaultSettings()
		if s.StopStoringPrompts {
			t.Fatalf("default StopStoringPrompts = true, want false")
		}
		s.Connections[0].Name = "  Trimmed Main  "
		s.Slots.Impersonate = ""
		s.Slots.Options = ""
		s.Slots.ObjectiveCheck = "conn-aux"
		s.StopStoringPrompts = true
		bundle := memstore.DefaultPresetBundle()
		memstore.WantOK(t, "SaveSettings valid", env.Store.SaveSettings(ctx, s))
		if b.SQLite {
			env.Reopen(ctx, t)
		}
		got, err := env.Store.Settings(ctx)
		memstore.WantOK(t, "Settings", err)
		if got.Connections[0].Name != "Trimmed Main" {
			t.Fatalf("connection Name = %q, want %q", got.Connections[0].Name, "Trimmed Main")
		}
		if got.Slots.Impersonate != "" || got.Slots.Options != "" {
			t.Fatalf("optional slots = %+v, want empty", got.Slots)
		}
		if got.Slots.ObjectiveCheck != "conn-aux" {
			t.Fatalf("Objective check slot = %q, want conn-aux", got.Slots.ObjectiveCheck)
		}
		if !got.StopStoringPrompts {
			t.Fatalf("StopStoringPrompts = false after save/reopen, want true")
		}
		if got.ModeDefaults[world.ModeNovel] != bundle {
			t.Fatalf("Novel presets = %+v, want %+v", got.ModeDefaults[world.ModeNovel], bundle)
		}
		s.Slots.ObjectiveCheck = "ghost"
		memstore.WantErr(t, "unknown Objective check Connection", env.Store.SaveSettings(ctx, s), errtext.ErrInvalidInput)

		badMode := memstore.DefaultSettings()
		badMode.ModeDefaults["bogus"] = memstore.DefaultPresetBundle()
		memstore.WantErr(t, "unknown mode in ModeDefaults", env.Store.SaveSettings(ctx, badMode), errtext.ErrInvalidInput)

		badPresetID := memstore.DefaultSettings()
		nb := badPresetID.ModeDefaults[world.ModeNovel]
		nb.System = "missing-preset"
		badPresetID.ModeDefaults[world.ModeNovel] = nb
		memstore.WantErr(t, "missing preset in ModeDefaults", env.Store.SaveSettings(ctx, badPresetID), errtext.ErrNotFound)

		badPresetType := memstore.DefaultSettings()
		tb := badPresetType.ModeDefaults[world.ModeNovel]
		tb.System = "quant-default"
		badPresetType.ModeDefaults[world.ModeNovel] = tb
		memstore.WantErr(t, "wrong preset type in ModeDefaults", env.Store.SaveSettings(ctx, badPresetType), errtext.ErrInvalidInput)
	})
}

func testDeleteConnection(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		memstore.WantErr(t, "missing conn", env.Store.DeleteConnection(ctx, "nope"), errtext.ErrNotFound)
		memstore.WantErr(t, "required narration", env.Store.DeleteConnection(ctx, "conn-main"), errtext.ErrInUse)

		only := memstore.DefaultSettings()
		only.Slots.Impersonate, only.Slots.Options, only.Slots.ObjectiveCheck = "", "", "conn-aux"
		memstore.WantOK(t, "SaveSettings Objective check only", env.Store.SaveSettings(ctx, only))
		memstore.WantOK(t, "delete the Objective check Connection", env.Store.DeleteConnection(ctx, "conn-aux"))
		emptied, err := env.Store.Settings(ctx)
		memstore.WantOK(t, "Settings", err)
		if len(emptied.Connections) != 1 || emptied.Slots.ObjectiveCheck != "" {
			t.Fatalf("after deleting the Objective check Connection: %+v", emptied)
		}
		memstore.WantOK(t, "SaveSettings restore", env.Store.SaveSettings(ctx, memstore.DefaultSettings()))

		s := memstore.DefaultSettings()
		s.Slots.Quantifier = "conn-aux"
		memstore.WantOK(t, "SaveSettings move quantifier", env.Store.SaveSettings(ctx, s))
		memstore.WantErr(t, "required quantifier", env.Store.DeleteConnection(ctx, "conn-aux"), errtext.ErrInUse)
		s.Slots.Quantifier = "conn-main"
		memstore.WantOK(t, "SaveSettings restore quantifier", env.Store.SaveSettings(ctx, s))

		memstore.WantOK(t, "delete aux", env.Store.DeleteConnection(ctx, "conn-aux"))
		got, err := env.Store.Settings(ctx)
		memstore.WantOK(t, "Settings", err)
		if len(got.Connections) != 1 || got.Slots.Impersonate != "" || got.Slots.Options != "" {
			t.Fatalf("after deleting aux: %+v", got)
		}

		memstore.WantErr(t, "delete last conn", env.Store.DeleteConnection(ctx, "conn-main"), errtext.ErrInUse)
	})
}

func testSetModeDefault(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	forEachBackend(t, design, func(t *testing.T, env *memstore.Env, _ memstore.Backend) {
		memstore.WantErr(t, "bad mode", env.Store.SetModeDefault(ctx, "bad", "sys-default"), errtext.ErrInvalidInput)
		memstore.WantErr(t, "missing preset", env.Store.SetModeDefault(ctx, world.ModeNovel, "missing"), errtext.ErrNotFound)

		memstore.WantOK(t, "SavePreset if-only", env.Store.SavePreset(ctx, preset.Preset{
			ID: "if-only-sys", Name: "IF Only", Type: preset.System,
			AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
		}))
		memstore.WantErr(t, "mode not allowed", env.Store.SetModeDefault(ctx, world.ModeNovel, "if-only-sys"), errtext.ErrPresetModeNotAllowed)

		s := memstore.DefaultSettings()
		s.ModeDefaults = map[world.NarratorMode]settings.ModePresetBundle{}
		memstore.WantOK(t, "SaveSettings empty ModeDefaults", env.Store.SaveSettings(ctx, s))
		memstore.WantOK(t, "SetModeDefault Objective check", env.Store.SetModeDefault(ctx, world.ModeNovel, "obj-default"))
		memstore.WantOK(t, "SetModeDefault creates map entry", env.Store.SetModeDefault(ctx, world.ModeInteractiveFiction, "if-only-sys"))
		got, err := env.Store.Settings(ctx)
		memstore.WantOK(t, "Settings", err)
		if got.ModeDefaults[world.ModeInteractiveFiction].System != "if-only-sys" {
			t.Fatalf("ModeDefaults = %+v", got.ModeDefaults)
		}
		if got.ModeDefaults[world.ModeNovel].ObjectiveCheck != "obj-default" {
			t.Fatalf("Novel ModeDefaults = %+v", got.ModeDefaults[world.ModeNovel])
		}
	})
}

func testMissingSettings(t *testing.T, design memstore.Design) {
	ctx := context.Background()
	for _, b := range memstore.BothBackends() {
		t.Run(b.Name, func(t *testing.T) {
			shipped := memstore.DefaultShipped()
			shipped.DefaultSettings = settings.Settings{}
			env := memstore.OpenEnv(ctx, t, design, b, shipped)
			_, err := env.Store.Settings(ctx)
			memstore.WantReadErr(t, "Settings", err, failure.RecordSettings, ports.ErrMissingSettings)
			memstore.WantReadErr(t, "DeleteConnection", env.Store.DeleteConnection(ctx, "conn-main"), failure.RecordSettings, ports.ErrMissingSettings)
			memstore.WantReadErr(t, "SetModeDefault", env.Store.SetModeDefault(ctx, world.ModeNovel, "sys-default"), failure.RecordSettings, ports.ErrMissingSettings)
		})
	}
}
