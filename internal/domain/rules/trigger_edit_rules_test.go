package rules_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// firedByNarration plays count Narrations in the dungeon, with nobody there, and gives the key
// that fired in each.
func firedByNarration(t *testing.T, w world.World, state story.SwipeState, count int) []ident.TriggerKey {
	t.Helper()
	var keys []ident.TriggerKey
	for i := range count {
		out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{Destination: "dungeon"}, nil, "", w, leonPersona, "", "", "", "", ident.MessageID(i), 0)
		if err != nil {
			t.Fatal(err)
		}
		state = out.State
		var key ident.TriggerKey
		if out.Fired != nil {
			key = out.Fired.TriggerKey
		}
		keys = append(keys, key)
	}
	return keys
}

func TestACountOfNarrationsWithoutAnObjectiveCountsThoseOfTheGame(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{Key: "later", After: new(3), Narration: &world.TriggerNarration{Name: "Later", Direction: "x"}}})
	state := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

	got := firedByNarration(t, w, state, 3)

	if got[0] != "" || got[1] != "" || got[2] != "later" {
		t.Fatalf("fired by Narration = %q, want only the third", got)
	}
}

func TestAnEventThatEndsAnObjectiveCountsThatObjectiveAlsoWhenItDoesNotNameIt(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{Key: "ending", After: new(2), Narration: &world.TriggerNarration{Name: "End", Direction: "x"}}})
	w.Objectives = []world.Objective{{Key: "escape", DoneBy: "ending"}}
	state := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")
	state.NarrationCount = 9 // the Objective is not yet current, so its own count is 0

	got := firedByNarration(t, w, state, 2)

	if got[0] != "" {
		t.Fatalf("fired by Narration = %q, want nothing before the Objective was current for 2", got)
	}
}

func TestAnEditNeverBringsBackAnEventThatAGameAlreadyHad(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{Key: "once", Narration: &world.TriggerNarration{Name: "Once", Direction: "x"}}})
	state := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")
	state.FiredTriggers = []ident.TriggerKey{"once"}

	if err := w.EditTrigger("once", world.TriggerEdit{Name: new("Again"), Text: new("y"), Place: new("dungeon")}, nil); err != nil {
		t.Fatal(err)
	}
	if got := firedByNarration(t, w, state, 2); got[0] != "" || got[1] != "" {
		t.Fatalf("an edited Event came again: %q", got)
	}
	for _, to := range []world.TriggerKind{world.TriggerNudge, world.TriggerEvent} {
		if err := w.SwitchTrigger("once", to); err != nil {
			t.Fatal(err)
		}
		if due := rules.DueNudges(state, w, story.NudgesNormal); len(due) != 0 {
			t.Fatalf("as a %s it is due again: %+v", to, due)
		}
		if got := firedByNarration(t, w, state, 1); got[0] != "" {
			t.Fatalf("as a %s it came again: %q", to, got)
		}
	}
}

func TestATriggerWhoseRoomRegionCharacterOrObjectiveIsGoneNeverComes(t *testing.T) {
	t.Parallel()
	event := &world.TriggerNarration{Name: "N", Direction: "x"}
	w := triggerWorld([]world.Trigger{
		{Key: "room_gone", RoomID: "moon", Narration: event},
		{Key: "region_gone", RegionID: "mars", Narration: event},
		{Key: "character_gone", CharacterID: "cy", Requirement: &world.TriggerRequirement{Operator: world.OperatorEq}, Narration: event},
		{Key: "objective_gone", Objective: "burnt", Narration: event},
	})
	state := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

	if got := firedByNarration(t, w, state, 2); got[0] != "" || got[1] != "" {
		t.Fatalf("fired = %q", got)
	}
}
