package settings_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	appsettings "github.com/notsonormal/chronicler-engine/internal/application/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func openRapidStore(t *rapid.T) ports.Store {
	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	presets := []preset.Preset{
		{ID: "sys-a", Name: "Sys A", Type: preset.System, AllowedModes: both},
		{ID: "sys-b", Name: "Sys B", Type: preset.System, AllowedModes: both},
		{ID: "sys-novel-only", Name: "Sys Novel", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}},
		{ID: "quant-a", Name: "Quant A", Type: preset.Quantifier, AllowedModes: both},
		{ID: "imp-a", Name: "Imp A", Type: preset.Impersonate, AllowedModes: both},
		{ID: "opt-a", Name: "Opt A", Type: preset.Options, AllowedModes: both},
	}
	initial := settings.Settings{
		Connections: []settings.Connection{
			{ID: "c1", Name: "Alpha", Provider: settings.ProviderMock, Model: "mock-a"},
			{ID: "c2", Name: "Beta", Provider: settings.ProviderMock, Model: "mock-b"},
		},
		Slots: settings.ConnectionSlots{
			Narration:   "c1",
			Quantifier:  "c1",
			Impersonate: "c2",
			Options:     "c2",
		},
		TextCheck: settings.TextCheck{Mode: settings.TextCheckDisabled, IgnoredWords: []string{}},
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel:              {System: "sys-a", Quantifier: "quant-a", Impersonate: "imp-a", Options: "opt-a"},
			world.ModeInteractiveFiction: {System: "sys-a", Quantifier: "quant-a", Impersonate: "imp-a", Options: "opt-a"},
		},
	}
	store, err := memstore.Open(ports.Options{
		Shipped: ports.Shipped{Presets: presets, DefaultSettings: initial},
	})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func assertSettingsInvariants(t *rapid.T, cfg settings.Settings) {
	t.Helper()
	if len(cfg.Connections) < 1 {
		t.Fatalf("expected at least 1 connection, got %d", len(cfg.Connections))
	}
	if err := cfg.Check(); err != nil {
		t.Fatalf("Settings.Check() failed: %v", err)
	}
	if cfg.Slots.Impersonate != "" {
		if _, ok := cfg.Connection(cfg.Slots.Impersonate); !ok {
			t.Fatalf("Impersonate slot %q points to missing connection", cfg.Slots.Impersonate)
		}
	}
	if cfg.Slots.Options != "" {
		if _, ok := cfg.Connection(cfg.Slots.Options); !ok {
			t.Fatalf("Options slot %q points to missing connection", cfg.Slots.Options)
		}
	}
	seenNames := make(map[string]ident.ConnectionID, len(cfg.Connections))
	for _, c := range cfg.Connections {
		if strings.TrimSpace(c.Name) == "" || c.Name != strings.TrimSpace(c.Name) {
			t.Fatalf("invalid connection name %q on %s", c.Name, c.ID)
		}
		key := strings.ToLower(c.Name)
		if prev, dup := seenNames[key]; dup {
			t.Fatalf("duplicate connection name %q (%s and %s)", c.Name, prev, c.ID)
		}
		seenNames[key] = c.ID
	}
	if !slices.Contains(settings.AllTextCheckModes, cfg.TextCheck.Mode) {
		t.Fatalf("invalid TextCheck.Mode %q", cfg.TextCheck.Mode)
	}
}

func pickConnectionID(t *rapid.T, cfg settings.Settings) ident.ConnectionID {
	choices := make([]ident.ConnectionID, 0, len(cfg.Connections)+2)
	for _, c := range cfg.Connections {
		choices = append(choices, c.ID)
	}
	choices = append(choices, "missing-conn")
	return rapid.SampledFrom(choices).Draw(t, "connID")
}

func drawConnectionInput(t *rapid.T, cfg settings.Settings) appsettings.ConnectionInput {
	namePool := []string{"Gamma", "  gamma  ", "Delta", "Alpha", "  ", "Echo", "Foxtrot"}
	for _, c := range cfg.Connections {
		namePool = append(namePool, c.Name, " "+strings.ToUpper(c.Name)+" ")
	}
	return appsettings.ConnectionInput{
		Name:              rapid.SampledFrom(namePool).Draw(t, "name"),
		Provider:          rapid.SampledFrom([]string{"openrouter", "opencode-go", "nanogpt", "ollama", "custom", "mock", "bogus"}).Draw(t, "provider"),
		Model:             rapid.SampledFrom([]string{"m1", "m2", ""}).Draw(t, "model"),
		MaxContextTokens:  rapid.SampledFrom([]string{"", "8192", "0", "-5", "abc"}).Draw(t, "maxContext"),
		MaxHistoryTokens:  rapid.SampledFrom([]string{"", "4096", "0"}).Draw(t, "maxHistory"),
		MaxOutputTokens:   rapid.SampledFrom([]string{"", "2000", "bad"}).Draw(t, "maxOutput"),
		CallTimeoutSecs:   rapid.SampledFrom([]string{"", "60", "-1"}).Draw(t, "timeout"),
		ReasoningEffort:   rapid.SampledFrom([]string{"", "low", "high", "turbo"}).Draw(t, "effort"),
		ProviderOrder:     rapid.SampledFrom([]string{"", "deepinfra, novita"}).Draw(t, "order"),
		PinProviderOrder:  rapid.Bool().Draw(t, "pin"),
		StructuredAnswers: rapid.Bool().Draw(t, "structured"),
	}
}

func TestSettingsMutationSequencesRapid(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		ctx := context.Background()
		store := openRapidStore(t)
		defer func() { _ = store.Close() }()
		svc := appsettings.New(store, nil)

		initial, err := svc.Get(ctx)
		if err != nil {
			t.Fatal(err)
		}
		assertSettingsInvariants(t, initial)

		t.Repeat(map[string]func(*rapid.T){
			"add_connection": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				in := drawConnectionInput(t, before)
				_, err := svc.AddConnection(ctx, in)
				after, gerr := svc.Get(ctx)
				if gerr != nil {
					t.Fatal(gerr)
				}
				if err != nil {
					if !reflect.DeepEqual(after, before) {
						t.Fatalf("failed AddConnection mutated settings: %v", err)
					}
				} else if len(after.Connections) != len(before.Connections)+1 {
					t.Fatalf("AddConnection did not append: %d -> %d", len(before.Connections), len(after.Connections))
				}
				assertSettingsInvariants(t, after)
			},
			"update_connection": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				id := pickConnectionID(t, before)
				in := drawConnectionInput(t, before)
				_, err := svc.UpdateConnection(ctx, id, in)
				after, gerr := svc.Get(ctx)
				if gerr != nil {
					t.Fatal(gerr)
				}
				if err != nil && !reflect.DeepEqual(after, before) {
					t.Fatalf("failed UpdateConnection mutated settings: %v", err)
				}
				assertSettingsInvariants(t, after)
			},
			"delete_connection": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				id := pickConnectionID(t, before)
				err := svc.DeleteConnection(ctx, id)
				after, gerr := svc.Get(ctx)
				if gerr != nil {
					t.Fatal(gerr)
				}
				_, existed := before.Connection(id)
				inRequired := id == before.Slots.Narration || id == before.Slots.Quantifier
				switch {
				case !existed:
					if !errors.Is(err, errtext.ErrNotFound) || !reflect.DeepEqual(after, before) {
						t.Fatalf("missing DeleteConnection(%q) = %v", id, err)
					}
				case len(before.Connections) <= 1 || inRequired:
					if !errors.Is(err, errtext.ErrInUse) || !reflect.DeepEqual(after, before) {
						t.Fatalf("in-use/last DeleteConnection(%q) = %v (before=%+v)", id, err, before.Slots)
					}
				default:
					if err != nil {
						t.Fatalf("eligible DeleteConnection(%q) failed: %v", id, err)
					}
					if _, still := after.Connection(id); still {
						t.Fatalf("deleted connection %q still present", id)
					}
					if before.Slots.ObjectiveCheck == id && after.Slots.ObjectiveCheck != "" {
						t.Fatalf("Objective check slot not cleared after deleting %q", id)
					}
					if before.Slots.Impersonate == id && after.Slots.Impersonate != "" {
						t.Fatalf("Impersonate slot not cleared after deleting %q", id)
					}
					if before.Slots.Options == id && after.Slots.Options != "" {
						t.Fatalf("Options slot not cleared after deleting %q", id)
					}
				}
				assertSettingsInvariants(t, after)
			},
			"set_narrator": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				id := pickConnectionID(t, before)
				err := svc.SetNarrator(ctx, id)
				after, _ := svc.Get(ctx)
				if err != nil {
					if !reflect.DeepEqual(after, before) {
						t.Fatalf("failed SetNarrator mutated state: %v", err)
					}
				} else if after.Slots.Narration != id {
					t.Fatalf("SetNarrator(%q) -> %q", id, after.Slots.Narration)
				}
				assertSettingsInvariants(t, after)
			},
			"set_quantifier": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				id := pickConnectionID(t, before)
				err := svc.SetQuantifier(ctx, id)
				after, _ := svc.Get(ctx)
				if err != nil {
					if !reflect.DeepEqual(after, before) {
						t.Fatalf("failed SetQuantifier mutated state: %v", err)
					}
				} else if after.Slots.Quantifier != id {
					t.Fatalf("SetQuantifier(%q) -> %q", id, after.Slots.Quantifier)
				}
				assertSettingsInvariants(t, after)
			},
			"set_objective_check": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				id := ident.ConnectionID("")
				if !rapid.Bool().Draw(t, "empty") {
					id = pickConnectionID(t, before)
				}
				err := svc.SetObjectiveCheck(ctx, id)
				after, _ := svc.Get(ctx)
				if err != nil {
					if _, known := before.Connection(id); known || id == "" || !reflect.DeepEqual(after, before) {
						t.Fatalf("SetObjectiveCheck(%q) = %v", id, err)
					}
				} else if after.Slots.ObjectiveCheck != id {
					t.Fatalf("SetObjectiveCheck(%q) -> %q", id, after.Slots.ObjectiveCheck)
				}
				assertSettingsInvariants(t, after)
			},
			"set_text_check_mode": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				valid := []string{"disabled", "spell", "grammar", "spell_grammar"}
				invalid := []string{"", "off", "Disabled", "bogus"}
				raw := rapid.SampledFrom(append(slices.Clone(valid), invalid...)).Draw(t, "mode")
				err := svc.SetTextCheckMode(ctx, raw)
				after, _ := svc.Get(ctx)
				if slices.Contains(invalid, raw) {
					if !errors.Is(err, errtext.ErrInvalidInput) {
						t.Fatalf("invalid SetTextCheckMode(%q) = %v, want ErrInvalidInput", raw, err)
					}
					if !reflect.DeepEqual(after, before) {
						t.Fatalf("invalid SetTextCheckMode(%q) mutated state: %+v -> %+v", raw, before, after)
					}
				} else if err != nil || string(after.TextCheck.Mode) != raw {
					t.Fatalf("valid SetTextCheckMode(%q) = (%v, %q)", raw, err, after.TextCheck.Mode)
				}
				assertSettingsInvariants(t, after)
			},
			"set_mode_default": func(t *rapid.T) {
				before, _ := svc.Get(ctx)
				mode := rapid.SampledFrom([]world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}).Draw(t, "mode")
				pid := rapid.SampledFrom([]ident.PresetID{"sys-a", "sys-b", "sys-novel-only", "quant-a", "imp-a", "opt-a", "missing"}).Draw(t, "preset")
				err := svc.SetModeDefault(ctx, mode, pid)
				after, _ := svc.Get(ctx)
				if err != nil && !reflect.DeepEqual(after, before) {
					t.Fatalf("failed SetModeDefault mutated state: %v", err)
				}
				assertSettingsInvariants(t, after)
			},
		})
	})
}
