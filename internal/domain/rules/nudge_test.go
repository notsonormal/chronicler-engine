package rules_test

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func nudgeWorld(rooms []world.Room, objectives []world.Objective, triggers ...world.Trigger) world.World {
	w := triggerWorld(triggers)
	w.Map = world.Map{ID: "proof", Name: "Proof", Regions: []world.Region{{ID: "reg", Name: "Region", Rooms: rooms}}}
	w.Objectives = objectives
	w.Lorebook = world.Lorebook{}
	return w
}

func nudgeTrigger(key, text string, every *int, objective ident.ObjectiveKey, after *int, roomID ident.RoomID) world.Trigger {
	return world.Trigger{
		Key:       ident.TriggerKey(key),
		Nudge:     text,
		Every:     every,
		Objective: objective,
		After:     after,
		RoomID:    roomID,
	}
}

func nudgeKeys(triggers []world.Trigger) []ident.TriggerKey {
	keys := make([]ident.TriggerKey, len(triggers))
	for i, tr := range triggers {
		keys[i] = tr.Key
	}
	return keys
}

// [docs/specs/triggers.md] SCENARIO: 12
// A one-shot nudge shows once even on a repeat Trigger, loads its entry when it shows,
// never fires an event, and reads the room at the start of the Narration.
func TestOneShotNudgeShowsOnceNeverFiresEventAndRespectsStartingStateRoom(t *testing.T) {
	t.Parallel()
	tea := nudgeTrigger("tea", "Offer tea.", nil, "", nil, "kitchen")
	tea.Repeat = true
	tea.Loads = world.TriggerLoads{Lore: []ident.LoreKey{"kettle"}}
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}, {ID: "kitchen", Name: "Kitchen"}},
		nil, tea,
	)
	w.Lorebook = world.Lorebook{Entries: []world.LoreEntry{
		{Key: "kettle", Name: "Kettle", Text: "A copper kettle.", Mode: world.LoadKeyed},
	}}
	start := story.StartingState(&world.Scenario{StartingRoomID: "hall"}, w, "hall")
	if got := rules.DueNudges(start, w); len(got) != 0 {
		t.Fatalf("due at start = %v, want none", nudgeKeys(got))
	}
	out1, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{Destination: "kitchen"}, nil, "", w, "Leon", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out1.Fired != nil || slices.Contains(out1.State.FiredTriggers, "tea") || out1.State.NarrationCount != 1 {
		t.Fatalf("after Narration 1: fired=%+v firedTriggers=%v count=%d", out1.Fired, out1.State.FiredTriggers, out1.State.NarrationCount)
	}
	start2 := out1.State
	if got := nudgeKeys(rules.DueNudges(start2, w)); !slices.Equal(got, []ident.TriggerKey{"tea"}) {
		t.Fatalf("due at start of Narration 2 in kitchen = %v, want [tea]", got)
	}
	out2, err := rules.Apply(rules.KindNarration, start2, rules.QuantifierResult{Destination: "hall"}, nil, "", w, "Leon", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out2.Fired != nil || !slices.Contains(out2.State.FiredTriggers, "tea") {
		t.Fatalf("after Narration 2: fired=%+v firedTriggers=%v", out2.Fired, out2.State.FiredTriggers)
	}
	if got := out2.State.LoadedEntries.Lore["kettle"]; got != 2 {
		t.Fatalf("kettle anchor = %d, want 2", got)
	}
	if got := rules.DueNudges(out2.State, w); len(got) != 0 {
		t.Fatalf("due after showing = %v, want none", nudgeKeys(got))
	}
	out2.State.CurrentRoomID = "kitchen"
	if got := rules.DueNudges(out2.State, w); len(got) != 0 {
		t.Fatalf("due back in kitchen = %v, want none", nudgeKeys(got))
	}
}

// [docs/specs/triggers.md] SCENARIO: 13
// An Objective's every interval counts that Objective's Narrations, even after it starts
// later than the Game, and a Nudge stops when the condition fails.
func TestRepeatingNudgeFiresEveryThreeObjectiveNarrationsAndStopsWhenConditionFails(t *testing.T) {
	t.Parallel()
	every, after := 3, 2
	tired := nudgeTrigger("tired", "Laurie yawns.", &every, "first_night", &after, "kitchen")
	promote := world.Trigger{Key: "promote", Repeat: false}
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}, {ID: "kitchen", Name: "Kitchen"}},
		[]world.Objective{
			{Key: "prologue", Direction: "The day ends.", DoneBy: "promote"},
			{Key: "first_night", Direction: "Night deepens.", Needs: []ident.ObjectiveKey{"prologue"}},
		},
		promote, tired,
	)
	state := story.StartingState(&world.Scenario{StartingRoomID: "kitchen"}, w, "kitchen")
	var shownOn []int
	for narrationNum := 1; narrationNum <= 12; narrationNum++ {
		if narrationNum == 7 {
			state.CurrentRoomID = "hall"
		} else {
			state.CurrentRoomID = "kitchen"
		}
		if len(rules.DueNudges(state, w)) > 0 {
			shownOn = append(shownOn, narrationNum)
		}
		out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{}, nil, "", w, "Leon", ident.MessageID(narrationNum), 0)
		if err != nil {
			t.Fatal(err)
		}
		state = out.State
	}
	// Narration 1 ends the prologue and starts first_night with no counted Narration yet.
	// `after: 2` makes Narration 4 the first matching Narration, while the Game has already
	// counted 3; `every: 3` then hits 4, 7 (skipped because the state starts in the hall) and 10.
	if !slices.Equal(shownOn, []int{4, 10}) {
		t.Fatalf("shown on narrations %v, want [4 10]", shownOn)
	}
	if got := state.NudgeFirstShown["tired"]; got != 2 {
		t.Fatalf("nudge_first_shown = %d, want 2 Objective Narrations", got)
	}
}

// [docs/specs/triggers.md] SCENARIO: 13
// A Game-level every interval counts the Game's Narrations, and an event Narration does not
// advance either count.
func TestGameLevelRepeatingNudgeTracksGameNarrationsAndEventDoesNotAdvance(t *testing.T) {
	t.Parallel()
	every := 3
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}}, nil,
		nudgeTrigger("clock", "Clock chimes.", &every, "", nil, ""),
	)
	state := story.StartingState(&world.Scenario{StartingRoomID: "hall"}, w, "hall")
	var shownOn []int
	for narrationNum := 1; narrationNum <= 7; narrationNum++ {
		if len(rules.DueNudges(state, w)) > 0 {
			shownOn = append(shownOn, narrationNum)
		}
		out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{}, nil, "", w, "Leon", ident.MessageID(narrationNum), 0)
		if err != nil {
			t.Fatal(err)
		}
		state = out.State
		if narrationNum == 1 {
			beforeCount := state.NarrationCount
			beforeFired := slices.Clone(state.FiredTriggers)
			beforeShown := make(map[ident.TriggerKey]int, len(state.NudgeFirstShown))
			for k, v := range state.NudgeFirstShown {
				beforeShown[k] = v
			}
			ev, err := rules.Apply(rules.KindEvent, state, rules.QuantifierResult{}, nil, "", w, "Leon", 100, 0)
			if err != nil {
				t.Fatal(err)
			}
			state = ev.State
			if state.NarrationCount != beforeCount || !slices.Equal(state.FiredTriggers, beforeFired) ||
				len(state.NudgeFirstShown) != len(beforeShown) || state.NudgeFirstShown["clock"] != beforeShown["clock"] {
				t.Fatalf("event changed nudge state: count=%d fired=%v shown=%v, want %d %v %v",
					state.NarrationCount, state.FiredTriggers, state.NudgeFirstShown, beforeCount, beforeFired, beforeShown)
			}
		}
	}
	if !slices.Equal(shownOn, []int{1, 4, 7}) {
		t.Fatalf("shown on narrations %v, want [1 4 7]", shownOn)
	}
}

// [docs/specs/triggers.md] SCENARIO: 14
// An every-3 Nudge holds its loads only on the Narration where it is due.
func TestRepeatingNudgeWithLoadsTracksHeldEntriesOnlyWhenDue(t *testing.T) {
	t.Parallel()
	every := 3
	tired := nudgeTrigger("tired", "Laurie yawns.", &every, "", nil, "")
	tired.Loads = world.TriggerLoads{Lore: []ident.LoreKey{"fatigue"}}
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}}, nil, tired,
	)
	w.Lorebook = world.Lorebook{Entries: []world.LoreEntry{
		{Key: "fatigue", Name: "Fatigue", Text: "Heavy eyes.", Mode: world.LoadKeyed},
	}}
	state := story.StartingState(&world.Scenario{StartingRoomID: "hall"}, w, "hall")
	fatigue := world.LoreEntryKey("fatigue")
	out1, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{}, nil, "", w, "Leon", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(out1.State.HeldByRepeatingTriggers, fatigue) || out1.State.LoadedEntries.Lore["fatigue"] != 1 {
		t.Fatalf("after first Narration: held=%v loaded=%v", out1.State.HeldByRepeatingTriggers, out1.State.LoadedEntries.Lore)
	}
	out2, err := rules.Apply(rules.KindNarration, out1.State, rules.QuantifierResult{}, nil, "", w, "Leon", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(out2.State.HeldByRepeatingTriggers, fatigue) {
		t.Fatalf("after non-due Narration: held=%v, want no fatigue", out2.State.HeldByRepeatingTriggers)
	}
}

// [docs/specs/triggers.md] SCENARIO: 12
// Only a nudge without every is over once its key is in FiredTriggers: a Game can hold such a key
// from the time when the Trigger had no every.
func TestANudgeWithEveryStaysDueWhenItsKeyHasFired(t *testing.T) {
	t.Parallel()
	every := 2
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}}, nil,
		nudgeTrigger("again", "Again.", &every, "", nil, ""),
	)
	state := story.StartingState(&world.Scenario{StartingRoomID: "hall"}, w, "hall")
	state.FiredTriggers = []ident.TriggerKey{"again"}

	if got := nudgeKeys(rules.DueNudges(state, w)); !slices.Equal(got, []ident.TriggerKey{"again"}) {
		t.Fatalf("due = %v, want [again]", got)
	}
}

func TestANudgeWithEveryBelowOneIsNeverDue(t *testing.T) {
	t.Parallel()
	zero, negative, one := 0, -1, 1
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}}, nil,
		nudgeTrigger("zero", "Zero.", &zero, "", nil, ""),
		nudgeTrigger("negative", "Negative.", &negative, "", nil, ""),
		nudgeTrigger("one", "One.", &one, "", nil, ""),
	)
	state := story.StartingState(&world.Scenario{StartingRoomID: "hall"}, w, "hall")

	if got := nudgeKeys(rules.DueNudges(state, w)); !slices.Equal(got, []ident.TriggerKey{"one"}) {
		t.Errorf("due = %v, want [one]", got)
	}
	if got := rules.NudgesNeverDue(w); !slices.Equal(got, []ident.TriggerKey{"zero", "negative"}) {
		t.Errorf("never due = %v, want [zero negative]", got)
	}
}
