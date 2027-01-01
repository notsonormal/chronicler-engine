package harness

import (
	"context"
	"net/url"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// The preset ID that ModePresets makes for a type and a Narrator Mode.
func PresetID(kind preset.Type, mode string) string { return string(kind) + "_" + mode }

func ModePresets(s *ports.Shipped) {
	s.Presets = nil
	s.DefaultSettings.ModeDefaults = map[world.NarratorMode]settings.ModePresetBundle{}
	for _, mode := range story.NarratorModes {
		var bundle settings.ModePresetBundle
		for _, kind := range preset.AllTypes {
			id := ident.PresetID(PresetID(kind, string(mode)))
			s.Presets = append(s.Presets, preset.Preset{ID: id, Name: string(kind) + " " + string(mode), Type: kind, AllowedModes: []world.NarratorMode{mode}})
			switch kind {
			case preset.System:
				bundle.System = id
			case preset.Quantifier:
				bundle.Quantifier = id
			case preset.ObjectiveCheck:
				bundle.ObjectiveCheck = id
			case preset.Impersonate:
				bundle.Impersonate = id
			case preset.Options:
				bundle.Options = id
			}
		}
		s.DefaultSettings.ModeDefaults[mode] = bundle
	}
}

func NewWorld(key, name, mode string) world.World {
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: ident.WorldKey(key), Name: name, Description: "About " + name + ".",
			NarratorMode: world.NarratorMode(mode), Perspective: world.PerspectiveThird, Tense: world.TensePast,
			Scenarios: []world.Scenario{{ID: "s1", Name: "One", StartingRoomID: "start", Text: "Opening of " + name + " for {{user}}."}},
		},
	}
	w.Map.Regions = []world.Region{{ID: "r", Name: "R", Rooms: []world.Room{{ID: "start", Name: "Start", Description: "A room."}}}}
	return w
}

// A Persona of a World, or a free one when worldKey is empty.
func NewPersona(key, name, worldKey string) world.Persona {
	return world.Persona{
		Key: ident.PersonaKey(key), WorldKey: ident.WorldKey(worldKey),
		CardSheet: world.CardSheet{Name: name, Description: "About " + name + ".", Inventory: []string{}},
	}
}

func WithCatalogue(worlds []world.World, personas []world.Persona) Option {
	return WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Personas, s.Characters = worlds, personas, nil
		ModePresets(s)
	})
}

// Makes the Game through the service, as POST /games does, and adopts it as the App's Game.
// A nil settings starts from the World's.
func (a *App) StartGame(worldKey, personaKey string, chosen *story.GameSettings) ident.GameID {
	a.T.Helper()
	id, err := a.Games.Create(context.Background(), games.CreateRequest{
		WorldKey: ident.WorldKey(worldKey), PersonaKey: ident.PersonaKey(personaKey), Settings: chosen,
	})
	if err != nil {
		a.T.Fatal(err)
	}
	a.Game = id
	return id
}

func CreateForm(t *testing.T, a *App, worldKey, personaKey string) url.Values {
	t.Helper()
	ctx := context.Background()
	w, err := a.Store.World(ctx, ident.WorldKey(worldKey))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := a.Store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	bundle, _ := cfg.PresetsOf(w.NarratorMode)
	chosen := story.SettingsOf(w, bundle)
	form := url.Values{
		"world_key": {worldKey}, "persona_key": {personaKey},
		"narrator_mode": {string(chosen.NarratorMode)}, "narrative_perspective": {string(chosen.Perspective)},
		"narrative_tense": {string(chosen.Tense)}, "system_preset_id": {string(chosen.Presets.System)},
		"quantifier_preset_id":      {string(chosen.Presets.Quantifier)},
		"objective_check_preset_id": {string(chosen.Presets.ObjectiveCheck)}, "impersonate_preset_id": {string(chosen.Presets.Impersonate)},
		"options_preset_id": {string(chosen.Presets.Options)},
	}
	if chosen.OptionsAlwaysOn {
		form.Set("options_always_on", "true")
	}
	return form
}

func (a *App) GameNames() []string {
	a.T.Helper()
	ctx := context.Background()
	ids, err := a.Store.ListAllGameIDs(ctx)
	if err != nil {
		a.T.Fatal(err)
	}
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		g, err := a.Store.Game(ctx, id)
		if err != nil {
			a.T.Fatal(err)
		}
		names = append(names, g.Name)
	}
	return names
}

// GameSettingsFormValues builds a POST /games/{id}/settings form from the rendered view.
func (a *App) GameSettingsFormValues(id ident.GameID) url.Values {
	a.T.Helper()
	f, ok, err := a.Reader.GameSettingsForm(context.Background(), id)
	if err != nil {
		a.T.Fatal(err)
	}
	if !ok {
		a.T.Fatalf("Game %d not found in GameSettingsForm", id)
	}
	v := url.Values{
		"display_name":              {f.DisplayName},
		"narrator_mode":             {selectedChoice(f.Mode)},
		"narrative_perspective":     {selectedChoice(f.Perspectives)},
		"narrative_tense":           {selectedChoice(f.Tenses)},
		"system_preset_id":          {selectedPreset(f.System)},
		"quantifier_preset_id":      {selectedPreset(f.Quantifier)},
		"objective_check_preset_id": {selectedPreset(f.ObjectiveCheck)},
		"impersonate_preset_id":     {selectedPreset(f.Impersonate)},
		"options_preset_id":         {selectedPreset(f.Options)},
	}
	if f.OptionsAlwaysOn {
		v.Set("options_always_on", "true")
	}
	if f.AllowRoomChange {
		v.Set("allow_room_change", "true")
	}
	if nudges := selectedChoice(f.Nudges); nudges != "" {
		v.Set("nudges", nudges)
	}
	if events := selectedChoice(f.Events); events != "" {
		v.Set("events", events)
	}
	if f.AuthorsNote != "" {
		v.Set("authors_note", f.AuthorsNote)
	}
	return v
}

func selectedChoice(opts []views.ChoiceOption) string {
	for _, o := range opts {
		if o.Selected {
			return o.Value
		}
	}
	return ""
}

func selectedPreset(opts []views.PresetOption) string {
	for _, o := range opts {
		if o.Selected {
			return o.Value
		}
	}
	return ""
}
