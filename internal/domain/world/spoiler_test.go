package world_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestWithoutSpoilersKeepsOnlyWhatAPersonMayReadBeforePlaying(t *testing.T) {
	t.Parallel()
	card := func(name string) world.CardSheet {
		return world.CardSheet{Name: name, Description: name + " in short", Personality: "sly", Secrets: "a secret", Scenario: "later"}
	}
	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "keep", Name: "Keep", Description: "A keep.", StoryFrame: "It ends badly.",
			Map: world.Map{Regions: []world.Region{{ID: "r", Rooms: []world.Room{{ID: "hall"}}}}},
			Scenarios: []world.Scenario{
				{ID: "start", Name: "Start", Characters: []ident.CharacterID{"host"}, Objectives: []ident.ObjectiveKey{"meet"}, StartingRoomID: "hall"},
				{ID: "late", Name: "Missing", Characters: []ident.CharacterID{"ghost"}, Objectives: []ident.ObjectiveKey{"find"}},
			},
		},
		Objectives: []world.Objective{{Key: "meet"}, {Key: "find", Needs: []ident.ObjectiveKey{"meet"}}},
		Triggers:   []world.Trigger{{Key: "t"}},
		Lorebook: world.Lorebook{
			Entries: []world.LoreEntry{{Key: "l"}},
			CharacterModes: []world.CharacterLoadRule{
				{CharacterID: "host", Mode: world.LoadKeyed}, {CharacterID: "ghost", Mode: world.LoadKeyed},
				{CharacterID: "thief", Mode: world.LoadKeyed},
			},
		},
	}
	c := world.Contents{
		World:      w,
		Characters: map[ident.CharacterID]world.CardSheet{"host": card("Host"), "ghost": card("Ghost"), "thief": card("Thief"), "cook": card("Cook")},
		Personas:   map[ident.PersonaKey]world.CardSheet{"you": card("You")},
	}

	got := c.WithoutSpoilers()

	if names := slices.Sorted(maps.Keys(got.Characters)); !slices.Equal(names, []ident.CharacterID{"cook", "host"}) {
		t.Errorf("Characters = %v, want the one always on and the one present at a start", names)
	}
	if len(got.World.Scenarios) != 1 || got.World.Scenarios[0].ID != "start" || got.World.Scenarios[0].StartingRoomID != "" {
		t.Errorf("starting scenarios = %+v", got.World.Scenarios)
	}
	for _, sheet := range []world.CardSheet{got.Characters["host"], got.Personas["you"]} {
		if sheet.Personality != "" || sheet.Secrets != "" || sheet.Scenario != "" || sheet.Description == "" {
			t.Errorf("card = %+v", sheet)
		}
	}
	rest := got.World
	if rest.StoryFrame != "" || len(rest.Objectives)+len(rest.Triggers)+len(rest.Lorebook.Entries)+len(rest.Map.Regions) != 0 {
		t.Errorf("World = %+v", rest)
	}
	if rest.Description != "A keep." || c.Characters["host"].Secrets == "" {
		t.Error("the description is kept and the given contents stay whole")
	}
}
