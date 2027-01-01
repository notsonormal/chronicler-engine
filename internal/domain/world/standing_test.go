package world_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestAnObjectiveStandsAtItsPlaceItsEventItsStartOrThatOfWhatItNeeds(t *testing.T) {
	t.Parallel()
	w := world.World{
		Map: world.Map{Regions: []world.Region{{ID: "r", Name: "Ward", Rooms: []world.Room{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}}}},
		Objectives: []world.Objective{
			{Key: "placed", Place: "r"}, {Key: "evented", Needs: []ident.ObjectiveKey{"placed"}}, {Key: "started"},
			{Key: "later", Needs: []ident.ObjectiveKey{"started"}}, {Key: "lost"},
		},
		Triggers: []world.Trigger{
			{Key: "note", Objective: "evented", RoomID: "a", Nudge: "n"},
			{Key: "scene", Objective: "evented", RoomID: "b", Narration: &world.TriggerNarration{Name: "S"}},
		},
		Scenarios: []world.Scenario{{ID: "s", StartingRoomID: "b", Objectives: []ident.ObjectiveKey{"started"}}},
	}
	for key, want := range map[ident.ObjectiveKey]world.Standing{
		"placed":  {Place: "r", Of: "placed"},
		"evented": {Place: "b", Of: "evented", Event: "scene"},
		"started": {Place: "b", Of: "started", Scenario: "s"},
		"later":   {Place: "b", Of: "started", Scenario: "s"},
		"lost":    {},
	} {
		got, found := w.ObjectiveStanding(key)
		if got != want || found != (want.Place != "") {
			t.Errorf("%s: %+v %v, want %+v", key, got, found, want)
		}
	}
	if room, ok := w.PlaceRoom("r"); !ok || room != "a" {
		t.Errorf("the Room of a Region is %q", room)
	}
}
