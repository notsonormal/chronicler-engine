package memstore

import (
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Now is the fixed starting timestamp used by test clocks.
var Now = time.Date(2026, 5, 17, 9, 30, 0, 0, time.UTC)

// SampleShipped is a small shipped dataset: two Worlds, a free and a World Persona, and
// default presets and settings configured for the Mock provider.
func SampleShipped() ports.Shipped {
	ann := world.Character{
		ID: "ann", WorldKey: "tower",
		CardSheet: world.CardSheet{
			Name: "Ann", Description: "A guard.", Inventory: []string{"key"}, HeadshotImage: "data/images/ann.png",
			Relationships: []world.Relationship{{With: "bob", Static: "her brother"}},
		},
	}
	bob := world.Character{
		ID: "bob", WorldKey: "tower",
		CardSheet: world.CardSheet{Name: "Bob", Inventory: []string{}},
	}
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "tower", Name: "The Tower", Description: "A tall tower, {{user}}.",
			GlobalRules:      []string{"No flying."},
			DefaultRoomImage: "data/images/tower.png",
			NarratorMode:     world.ModeNovel,
			Perspective:      world.PerspectiveSecond,
			Tense:            world.TensePast,
			Scenarios: []world.Scenario{{
				ID: "top", Name: "The Top", StartingRoomID: "roof", Text: "You stand on the roof.",
				Characters: []ident.CharacterID{"ann"},
			}},
		},
		Characters: []world.Character{ann, bob},
	}
	w.Map.ID = "tower"
	w.Map.Name = "The Tower"
	w.Map.Regions = []world.Region{{ID: "r1", Name: "Top", Rooms: []world.Room{
		{ID: "roof", Name: "Roof", Description: "Windy.", Exits: map[string]ident.RoomID{"down": "hall"}},
		{ID: "hall", Name: "Hall", Description: "Quiet.", Items: []string{"lamp"}, ImagePath: "data/images/hall.png"},
	}}}
	second := world.World{WorldMeta: world.WorldMeta{Key: "cellar", Name: "The Cellar", NarratorMode: world.ModeNovel, Perspective: world.PerspectiveThird, Tense: world.TensePast}}
	return ports.Shipped{
		Worlds:     []world.World{w, second},
		Characters: []world.Character{ann, bob},
		Personas: []world.Persona{
			{Key: "zed", CardSheet: world.CardSheet{Name: "Zed", Inventory: []string{}}},
			{Key: "amy", WorldKey: "tower", CardSheet: world.CardSheet{Name: "Amy", Inventory: []string{"coat"}}},
		},
		Presets: []preset.Preset{
			{ID: "system_default", Name: "Default", Type: preset.System, Role: "You write.", AllowedModes: []world.NarratorMode{world.ModeNovel}, IsDefault: true},
			{ID: "quantifier_default", Name: "Default", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
			{ID: "objective_check_default", Name: "Default", Type: preset.ObjectiveCheck, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
			{ID: "impersonate_default", Name: "Default", Type: preset.Impersonate, Role: "Write as {{user}}.", AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
			{ID: "options_default", Name: "Default", Type: preset.Options, AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}},
		},
		DefaultSettings: settings.Settings{
			Connections:  []settings.Connection{{ID: "c1", Name: "c1", Provider: settings.ProviderMock, Model: "m"}},
			Slots:        settings.ConnectionSlots{Narration: "c1", Quantifier: "c1"},
			TextCheck:    settings.TextCheck{Mode: settings.TextCheckDisabled, IgnoredWords: []string{}},
			Agents:       []settings.Agent{{Name: "quantifier", AgentType: "quantifier", Enabled: true}, {Name: "objective_check", AgentType: "objective_check", Enabled: true}, {Name: "options", AgentType: "options", Enabled: true}},
			ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{world.ModeNovel: {System: "system_default", Quantifier: "quantifier_default", ObjectiveCheck: "objective_check_default", Impersonate: "impersonate_default", Options: "options_default"}},
		},
	}
}
