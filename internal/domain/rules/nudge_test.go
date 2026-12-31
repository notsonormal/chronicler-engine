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
	if got := rules.DueNudges(start, w, ""); len(got) != 0 {
		t.Fatalf("due at start = %v, want none", nudgeKeys(got))
	}
	out1, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{Destination: "kitchen"}, nil, "", w, leonPersona, "", "", "", "", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out1.Fired != nil || slices.Contains(out1.State.FiredTriggers, "tea") || out1.State.NarrationCount != 1 {
		t.Fatalf("after Narration 1: fired=%+v firedTriggers=%v count=%d", out1.Fired, out1.State.FiredTriggers, out1.State.NarrationCount)
	}
	start2 := out1.State
	if got := nudgeKeys(rules.DueNudges(start2, w, "")); !slices.Equal(got, []ident.TriggerKey{"tea"}) {
		t.Fatalf("due at start of Narration 2 in kitchen = %v, want [tea]", got)
	}
	out2, err := rules.Apply(rules.KindNarration, start2, rules.QuantifierResult{Destination: "hall"}, nil, "", w, leonPersona, "", "", "", "", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out2.Fired != nil || !slices.Contains(out2.State.FiredTriggers, "tea") {
		t.Fatalf("after Narration 2: fired=%+v firedTriggers=%v", out2.Fired, out2.State.FiredTriggers)
	}
	if got := out2.State.LoadedEntries.Lore["kettle"]; got != 2 {
		t.Fatalf("kettle anchor = %d, want 2", got)
	}
	if got := rules.DueNudges(out2.State, w, ""); len(got) != 0 {
		t.Fatalf("due after showing = %v, want none", nudgeKeys(got))
	}
	out2.State.CurrentRoomID = "kitchen"
	if got := rules.DueNudges(out2.State, w, ""); len(got) != 0 {
		t.Fatalf("due back in kitchen = %v, want none", nudgeKeys(got))
	}
}

// [docs/specs/triggers.md] SCENARIO: 13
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
		if len(rules.DueNudges(state, w, "")) > 0 {
			shownOn = append(shownOn, narrationNum)
		}
		out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", ident.MessageID(narrationNum), 0)
		if err != nil {
			t.Fatal(err)
		}
		state = out.State
	}
	if !slices.Equal(shownOn, []int{4, 10}) {
		t.Fatalf("shown on narrations %v, want [4 10]", shownOn)
	}
	if got := state.NudgeFirstShown["tired"]; got != 2 {
		t.Fatalf("nudge_first_shown = %d, want 2 Objective Narrations", got)
	}
}

// [docs/specs/triggers.md] SCENARIO: 13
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
		if len(rules.DueNudges(state, w, "")) > 0 {
			shownOn = append(shownOn, narrationNum)
		}
		out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", ident.MessageID(narrationNum), 0)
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
			ev, err := rules.Apply(rules.KindEvent, state, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 100, 0)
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
	out1, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(out1.State.HeldByRepeatingTriggers, fatigue) || out1.State.LoadedEntries.Lore["fatigue"] != 1 {
		t.Fatalf("after first Narration: held=%v loaded=%v", out1.State.HeldByRepeatingTriggers, out1.State.LoadedEntries.Lore)
	}
	out2, err := rules.Apply(rules.KindNarration, out1.State, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(out2.State.HeldByRepeatingTriggers, fatigue) {
		t.Fatalf("after non-due Narration: held=%v, want no fatigue", out2.State.HeldByRepeatingTriggers)
	}
}

// [docs/specs/triggers.md] SCENARIO: 12
func TestANudgeWithEveryStaysDueWhenItsKeyHasFired(t *testing.T) {
	t.Parallel()
	every := 2
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}}, nil,
		nudgeTrigger("again", "Again.", &every, "", nil, ""),
	)
	state := story.StartingState(&world.Scenario{StartingRoomID: "hall"}, w, "hall")
	// A Game can hold this key from the time when the Trigger had no every.
	state.FiredTriggers = []ident.TriggerKey{"again"}

	if got := nudgeKeys(rules.DueNudges(state, w, "")); !slices.Equal(got, []ident.TriggerKey{"again"}) {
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

	if got := nudgeKeys(rules.DueNudges(state, w, "")); !slices.Equal(got, []ident.TriggerKey{"one"}) {
		t.Errorf("due = %v, want [one]", got)
	}
	if got := rules.NudgesNeverDue(w); !slices.Equal(got, []ident.TriggerKey{"zero", "negative"}) {
		t.Errorf("never due = %v, want [zero negative]", got)
	}
}

func TestNudgesSettingModesOffNormalAndInstant(t *testing.T) {
	t.Parallel()
	afterThree := 3
	everyTwo := 2
	oneShot := nudgeTrigger("once", "Once.", nil, "obj", &afterThree, "kitchen")
	oneShot.Loads = world.TriggerLoads{Lore: []ident.LoreKey{"kettle"}}
	repeating := nudgeTrigger("rep", "Repeat.", &everyTwo, "obj", &afterThree, "kitchen")
	w := nudgeWorld(
		[]world.Room{{ID: "hall", Name: "Hall"}, {ID: "kitchen", Name: "Kitchen"}},
		[]world.Objective{{Key: "obj", Direction: "Stay."}},
		oneShot, repeating,
	)
	w.Lorebook = world.Lorebook{Entries: []world.LoreEntry{
		{Key: "kettle", Name: "Kettle", Text: "Copper.", Mode: world.LoadKeyed},
	}}
	start := story.StartingState(&world.Scenario{StartingRoomID: "kitchen", Objectives: []ident.ObjectiveKey{"obj"}}, w, "kitchen")

	t.Run("off suppresses all nudges and leaves state unmarked", func(t *testing.T) {
		t.Parallel()
		st := story.CloneSwipeState(start)
		st.Objectives["obj"] = story.ObjectiveState{Status: story.ObjectiveCurrent, Narrations: 5}
		if got := rules.DueNudges(st, w, story.NudgesOff); len(got) != 0 {
			t.Fatalf("DueNudges(off) = %v, want none", nudgeKeys(got))
		}
		out, err := rules.Apply(rules.KindNarration, st, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", story.NudgesOff, story.EventsNormal, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(out.State.FiredTriggers) != 0 || len(out.State.NudgeFirstShown) != 0 || len(out.State.LoadedEntries.Lore) != 0 {
			t.Fatalf("off modified nudge state: fired=%v shown=%v loaded=%v", out.State.FiredTriggers, out.State.NudgeFirstShown, out.State.LoadedEntries)
		}
		// Switching back to normal allows the nudges to show immediately since conditions hold.
		if got := nudgeKeys(rules.DueNudges(out.State, w, story.NudgesNormal)); !slices.Equal(got, []ident.TriggerKey{"once", "rep"}) {
			t.Fatalf("after switching off->normal: due = %v, want [once rep]", got)
		}
	})

	t.Run("instant ignores after while keeping every and other conditions", func(t *testing.T) {
		t.Parallel()
		// Wrong room: still not due even with instant.
		wrongRoom := story.CloneSwipeState(start)
		wrongRoom.CurrentRoomID = "hall"
		if got := rules.DueNudges(wrongRoom, w, story.NudgesInstant); len(got) != 0 {
			t.Fatalf("instant in wrong room = %v, want none", nudgeKeys(got))
		}

		// Right room at Narrations=0 (< after=3): normal has none, instant has both.
		if got := rules.DueNudges(start, w, story.NudgesNormal); len(got) != 0 {
			t.Fatalf("normal at 0 = %v, want none", nudgeKeys(got))
		}
		if got := nudgeKeys(rules.DueNudges(start, w, story.NudgesInstant)); !slices.Equal(got, []ident.TriggerKey{"once", "rep"}) {
			t.Fatalf("instant at 0 = %v, want [once rep]", got)
		}

		// Repeating nudge keeps every=2 across narrations: shown at 0, skipped at 1, due at 2.
		st := story.CloneSwipeState(start)
		var shownRep []int
		for i := range 5 {
			for _, tr := range rules.DueNudges(st, w, story.NudgesInstant) {
				if tr.Key == "rep" {
					shownRep = append(shownRep, i)
				}
			}
			out, err := rules.Apply(rules.KindNarration, st, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", story.NudgesInstant, story.EventsNormal, ident.MessageID(i+1), 0)
			if err != nil {
				t.Fatal(err)
			}
			st = out.State
		}
		if !slices.Equal(shownRep, []int{0, 2, 4}) {
			t.Fatalf("instant repeating nudge shown at %v, want [0 2 4]", shownRep)
		}
	})
}
