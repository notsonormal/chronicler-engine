package rules_test

import (
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func objectiveWorld(objectives []world.Objective, triggers ...world.Trigger) world.World {
	return world.World{
		WorldMeta: world.WorldMeta{Map: world.Map{Regions: []world.Region{{
			ID: "r1", Rooms: []world.Room{{ID: "hall", Name: "Hall"}},
		}}}},
		Objectives: objectives,
		Triggers:   triggers,
	}
}

func doneBy(key ident.TriggerKey, objective ident.ObjectiveKey, narrates bool) world.Trigger {
	tr := world.Trigger{Key: key, Objective: objective}
	if narrates {
		tr.Narration = &world.TriggerNarration{Name: string(key), Direction: "A direction."}
	}
	return tr
}

func storyOfThree() []world.Objective {
	return []world.Objective{
		{Key: "a", DoneBy: "t_a"},
		{Key: "b", DoneBy: "t_b", Needs: []ident.ObjectiveKey{"a"}},
		{Key: "c", Needs: []ident.ObjectiveKey{"b"}},
	}
}

func startAt(w world.World, named ...ident.ObjectiveKey) story.SwipeState {
	return story.StartingState(&world.Scenario{Objectives: named}, w, "hall")
}

func applyAt(t *testing.T, kind rules.Kind, state story.SwipeState, event ident.TriggerKey, w world.World, at ident.MessageID) rules.Outcome {
	t.Helper()
	out, err := rules.Apply(kind, state, rules.Keeping(state), nil, event, w, leonPersona, "", "", at, 0)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func firedKey(out rules.Outcome) ident.TriggerKey {
	if out.Fired == nil {
		return ""
	}
	return out.Fired.TriggerKey
}

func statusOf(state story.SwipeState, key ident.ObjectiveKey) story.ObjectiveStatus {
	return state.Objectives[key].Status
}

func messageAt(id ident.MessageID) *ident.MessageID { return &id }

func TestOnlyANarrationAddsToTheCountOfEachCurrentObjective(t *testing.T) {
	t.Parallel()
	w := objectiveWorld([]world.Objective{{Key: "a"}, {Key: "b"}})
	for kind, want := range map[rules.Kind]int{rules.KindNarration: 1, rules.KindEvent: 0, rules.KindImpersonate: 0} {
		out := applyAt(t, kind, startAt(w), "", w, 1)
		if out.State.Objectives["a"].Narrations != want || out.State.Objectives["b"].Narrations != want {
			t.Errorf("kind %d: %+v", kind, out.State.Objectives)
		}
	}
}

func TestEveryApplyPromotesAWaitingObjectiveWhoseNeedsHaveEnded(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree())
	state := startAt(w)
	state.Objectives["a"] = story.ObjectiveState{Status: story.ObjectiveDone}

	out := applyAt(t, rules.KindImpersonate, state, "", w, 3)

	want := story.ObjectiveState{Status: story.ObjectiveCurrent, StartedAt: messageAt(3)}
	if !reflect.DeepEqual(out.State.Objectives["b"], want) {
		t.Errorf("b = %+v", out.State.Objectives["b"])
	}
	if state.Objectives["b"].Status != story.ObjectiveWaiting {
		t.Errorf("Apply changed the state that it was given: %+v", state.Objectives)
	}
}

// [docs/specs/objectives.md] SCENARIO: 16
func TestADoneByTriggerWithoutAnEventEndsItsObjectiveOnTheMatchingNarration(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree(), doneBy("t_b", "b", false))

	out := applyAt(t, rules.KindNarration, startAt(w, "b"), "", w, 3)

	if out.Fired != nil {
		t.Errorf("fired %+v", out.Fired)
	}
	want := story.ObjectiveState{Status: story.ObjectiveDone, StartedAt: messageAt(0), EndedAt: messageAt(3)}
	if !reflect.DeepEqual(out.State.Objectives["b"], want) || statusOf(out.State, "c") != story.ObjectiveCurrent {
		t.Errorf("%+v", out.State.Objectives)
	}
}

func TestADoneByTriggerWithAnEventEndsItsObjectiveInTheEventNarration(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree(), doneBy("t_b", "b", true))

	matching := applyAt(t, rules.KindNarration, startAt(w, "b"), "", w, 5)
	if firedKey(matching) != "t_b" {
		t.Fatalf("fired %+v", matching.Fired)
	}
	if statusOf(matching.State, "b") != story.ObjectiveCurrent || statusOf(matching.State, "c") != story.ObjectiveWaiting {
		t.Fatalf("b must stay current until the event Narration is saved: %+v", matching.State.Objectives)
	}

	other := applyAt(t, rules.KindEvent, matching.State, "t_a", w, 6)
	if statusOf(other.State, "b") != story.ObjectiveCurrent {
		t.Errorf("%+v", other.State.Objectives)
	}

	event := applyAt(t, rules.KindEvent, matching.State, "t_b", w, 6)
	done := story.ObjectiveState{Status: story.ObjectiveDone, Narrations: 0, StartedAt: messageAt(0), EndedAt: messageAt(6)}
	promoted := story.ObjectiveState{Status: story.ObjectiveCurrent, StartedAt: messageAt(6)}
	if !reflect.DeepEqual(event.State.Objectives["b"], done) || !reflect.DeepEqual(event.State.Objectives["c"], promoted) {
		t.Errorf("%+v", event.State.Objectives)
	}
}

func endedA(w world.World) story.SwipeState {
	state := startAt(w)
	state.Objectives["a"] = story.ObjectiveState{Status: story.ObjectiveDone}
	return state
}

// [docs/specs/objectives.md] SCENARIO: 16
func TestTheDoneByTriggerOfANewObjectiveWaitsForTheNextApply(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree(), doneBy("t_b", "b", false))

	first := applyAt(t, rules.KindNarration, endedA(w), "", w, 1)
	if statusOf(first.State, "b") != story.ObjectiveCurrent {
		t.Fatalf("t_b must wait in the apply that began b: %+v", first.State.Objectives)
	}

	second := applyAt(t, rules.KindNarration, first.State, "", w, 2)
	if statusOf(second.State, "b") != story.ObjectiveDone || statusOf(second.State, "c") != story.ObjectiveCurrent {
		t.Errorf("%+v", second.State.Objectives)
	}
}

func TestAnotherTriggerOfANewObjectiveFiresInTheSameApply(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree(), doneBy("greet", "b", true))

	out := applyAt(t, rules.KindNarration, endedA(w), "", w, 1)

	if firedKey(out) != "greet" {
		t.Errorf("fired %+v", out.Fired)
	}
}

func TestEachCurrentObjectiveKeepsItsOwnCountForAfter(t *testing.T) {
	t.Parallel()
	one, two := 1, 2
	lateA := doneBy("late_a", "a", true)
	lateA.After = &two
	earlyB := doneBy("early_b", "b", true)
	earlyB.After = &one
	w := objectiveWorld([]world.Objective{{Key: "a"}, {Key: "b"}}, lateA, earlyB)

	first := applyAt(t, rules.KindNarration, startAt(w), "", w, 1)
	if firedKey(first) != "early_b" {
		t.Fatalf("fired %+v", first.Fired)
	}
	state := first.State
	state.FiredTriggers = append(state.FiredTriggers, "early_b")

	second := applyAt(t, rules.KindNarration, state, "", w, 2)
	if firedKey(second) != "late_a" {
		t.Errorf("fired %+v", second.Fired)
	}
}

func TestATriggerOfAnObjectiveThatIsNotCurrentDoesNotMatch(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree(),
		doneBy("of_a", "a", true), doneBy("of_b", "b", true), doneBy("of_c", "c", true), doneBy("of_gone", "gone", true))
	state := startAt(w)
	state.Objectives["a"] = story.ObjectiveState{Status: story.ObjectiveSkipped, EndedAt: messageAt(1)}
	state.Objectives["b"] = story.ObjectiveState{Status: story.ObjectiveDone, EndedAt: messageAt(1)}

	out := applyAt(t, rules.KindNarration, state, "", w, 2)

	if firedKey(out) != "of_c" {
		t.Errorf("fired %+v", out.Fired)
	}
}

func TestAnObjectiveThatTheWorldLacksFiresNoTrigger(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree(), doneBy("t", "gone", true))
	state := startAt(w)
	state.Objectives["gone"] = story.ObjectiveState{Status: story.ObjectiveCurrent, Narrations: 1, StartedAt: messageAt(0)}

	out := applyAt(t, rules.KindNarration, state, "t", w, 2)

	if out.Fired != nil || statusOf(out.State, "a") != story.ObjectiveCurrent || statusOf(out.State, "b") != story.ObjectiveWaiting {
		t.Errorf("fired %+v, objectives %+v", out.Fired, out.State.Objectives)
	}
}

// The Game started before the author added gallery between b and c.
func gameBeforeTheGallery(at ident.ObjectiveKey) (story.SwipeState, world.World) {
	state := startAt(objectiveWorld(storyOfThree()), at)
	w := objectiveWorld([]world.Objective{
		{Key: "a", DoneBy: "t_a"},
		{Key: "b", DoneBy: "t_b", Needs: []ident.ObjectiveKey{"a"}},
		{Key: "gallery", DoneWhen: "Seen.", Needs: []ident.ObjectiveKey{"b"}},
		{Key: "c", Needs: []ident.ObjectiveKey{"gallery"}},
	}, doneBy("t_b", "b", true))
	return state, w
}

func TestAnObjectiveAddedToARunningGameStartsInItsTurn(t *testing.T) {
	t.Parallel()
	state, w := gameBeforeTheGallery("a")
	out := applyAt(t, rules.KindNarration, state, "", w, 2)
	if got := statusOf(out.State, "gallery"); got != story.ObjectiveWaiting {
		t.Errorf("with a current: %q", got)
	}

	state, w = gameBeforeTheGallery("b")
	out = applyAt(t, rules.KindEvent, state, "t_b", w, 2)
	if statusOf(out.State, "gallery") != story.ObjectiveCurrent || statusOf(out.State, "c") != story.ObjectiveWaiting {
		t.Errorf("after b: %+v", out.State.Objectives)
	}
}

func TestAnObjectiveAddedToAPartThatTheGameHasPassedNeverStarts(t *testing.T) {
	t.Parallel()
	state, w := gameBeforeTheGallery("c")
	for at := ident.MessageID(2); at < 5; at++ {
		out := applyAt(t, rules.KindNarration, state, "", w, at)
		state = out.State
		if statusOf(state, "gallery") != story.ObjectiveSkipped || statusOf(state, "c") != story.ObjectiveCurrent {
			t.Fatalf("at %d: %+v", at, state.Objectives)
		}
	}
}

func TestAnObjectiveAddedBesideOneThatEndedNeverStarts(t *testing.T) {
	t.Parallel()
	after := objectiveWorld(append(storyOfThree(), world.Objective{Key: "detour", DoneWhen: "Seen.", Needs: []ident.ObjectiveKey{"a"}}))
	for at, want := range map[ident.ObjectiveKey]story.ObjectiveStatus{"b": story.ObjectiveCurrent, "c": story.ObjectiveSkipped} {
		out := applyAt(t, rules.KindNarration, startAt(objectiveWorld(storyOfThree()), at), "", after, 2)
		if got := statusOf(out.State, "detour"); got != want {
			t.Errorf("with %s current: %q, want %q", at, got, want)
		}
	}
}

func TestAnObjectiveAddedBesideACurrentOneStartsWhenAnotherBranchHasEnded(t *testing.T) {
	t.Parallel()
	branches := append(storyOfThree(), world.Objective{Key: "side", DoneWhen: "Seen.", Needs: []ident.ObjectiveKey{"a"}})
	state := startAt(objectiveWorld(branches), "b")
	state.Objectives["side"] = story.ObjectiveState{Status: story.ObjectiveDone}
	after := objectiveWorld(append(branches, world.Objective{Key: "detour", DoneWhen: "Seen.", Needs: []ident.ObjectiveKey{"a"}}))
	out := applyAt(t, rules.KindNarration, state, "", after, 2)
	if got := statusOf(out.State, "detour"); got != story.ObjectiveCurrent {
		t.Errorf("%q", got)
	}
}

func TestAnUndoneDeleteThatTheGameHasPassedStaysOver(t *testing.T) {
	t.Parallel()
	whole := objectiveWorld(storyOfThree())
	cut := objectiveWorld(storyOfThree())
	if _, err := cut.DeleteObjective("b"); err != nil {
		t.Fatal(err)
	}
	state := applyAt(t, rules.KindNarration, startAt(whole, "b"), "", cut, 2).State
	state = applyAt(t, rules.KindNarration, state, "", whole, 3).State
	if statusOf(state, "b") != story.ObjectiveSkipped || statusOf(state, "c") != story.ObjectiveCurrent {
		t.Errorf("%+v", state.Objectives)
	}
}

func TestDeletingTheCurrentObjectiveOfARunningGameStartsWhatCameNext(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree())
	state := startAt(w, "b")
	if _, err := w.DeleteObjective("b"); err != nil {
		t.Fatal(err)
	}
	out := applyAt(t, rules.KindNarration, state, "", w, 2)
	if len(out.State.Objectives.Current(w.Objectives)) != 1 || statusOf(out.State, "c") != story.ObjectiveCurrent {
		t.Errorf("%+v", out.State.Objectives)
	}
}

func TestAnObjectiveWhoseDoneByTriggerTheWorldLacksNeverEnds(t *testing.T) {
	t.Parallel()
	w := objectiveWorld(storyOfThree())

	out := applyAt(t, rules.KindNarration, startAt(w, "b"), "", w, 1)

	if statusOf(out.State, "b") != story.ObjectiveCurrent || out.State.Objectives["b"].Narrations != 1 {
		t.Errorf("%+v", out.State.Objectives)
	}
}

// [docs/specs/objectives.md] SCENARIO: 17
func TestANewObjectiveLoadsWhatItsDirectionNamesButNotItsMaterial(t *testing.T) {
	t.Parallel()
	w := objectiveWorld([]world.Objective{
		{Key: "chase", DoneBy: "t_chase"},
		{
			Key: "bridge", DoneBy: "t_bridge", Needs: []ident.ObjectiveKey{"chase"},
			Direction: "Sera waits where the vault hums under the bridge.",
			Material:  []ident.LoreKey{"bridge_bar", "nowhere"},
		},
	}, doneBy("t_chase", "chase", false), doneBy("t_bridge", "bridge", false))
	w.Characters = []world.Character{{ID: "sera", CardSheet: world.CardSheet{Name: "Sera"}}}
	w.Lorebook = world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{{CharacterID: "sera", Mode: world.LoadKeyed, Keys: []string{"Sera"}}},
		Entries: []world.LoreEntry{
			{Key: "vault", Name: "Vault", Mode: world.LoadKeyed, Keys: []string{"vault"}},
			{Key: "bridge_bar", Name: "Langston Bridge", Mode: world.LoadKeyed, Keys: []string{"bridge"}},
		},
	}

	out := applyAt(t, rules.KindNarration, startAt(w), "", w, 5)

	want := story.LoadedEntries{
		Characters: map[ident.CharacterID]ident.MessageID{"sera": 5},
		Lore:       map[ident.LoreKey]ident.MessageID{"vault": 5},
	}
	if !reflect.DeepEqual(out.State.LoadedEntries, want) {
		t.Errorf("loaded = %+v", out.State.LoadedEntries)
	}
	next := applyAt(t, rules.KindNarration, out.State, "", w, 6)
	done := story.ObjectiveState{Status: story.ObjectiveDone, Narrations: 0, StartedAt: messageAt(5), EndedAt: messageAt(6)}
	if !reflect.DeepEqual(next.State.Objectives["bridge"], done) {
		t.Errorf("bridge = %+v", next.State.Objectives["bridge"])
	}
}

func TestUnboundOneShotDoneByTriggerStaysArmedWhileWaitingAndEndsObjectiveOnceCurrent(t *testing.T) {
	t.Parallel()
	t.Run("load_only", func(t *testing.T) {
		t.Parallel()
		w := objectiveWorld([]world.Objective{
			{Key: "a", DoneBy: "t_a"},
			{Key: "b", DoneBy: "t_b", Needs: []ident.ObjectiveKey{"a"}},
			{Key: "c", Needs: []ident.ObjectiveKey{"b"}},
		},
			world.Trigger{Key: "t_a", Objective: "a", RoomID: "gate"},
			world.Trigger{Key: "t_b", Repeat: false, RoomID: "hall"},
		)
		w.Map.Regions[0].Rooms = append(w.Map.Regions[0].Rooms, world.Room{ID: "gate", Name: "Gate"})
		state := startAt(w, "a")

		// While "a" is current in "hall", t_b matches room "hall" but must stay armed while "b" waits.
		waiting := applyAt(t, rules.KindNarration, state, "", w, 1)
		if statusOf(waiting.State, "b") != story.ObjectiveWaiting {
			t.Fatalf("b should still be waiting: %+v", waiting.State.Objectives)
		}
		if len(waiting.State.FiredTriggers) != 0 {
			t.Fatalf("unbound done_by t_b fired early while waiting: %v", waiting.State.FiredTriggers)
		}

		// Move to "gate" so t_a finishes "a" and promotes "b". t_b is held back in the promotion apply.
		promoteOut, err := rules.Apply(rules.KindNarration, waiting.State, rules.QuantifierResult{Destination: "gate"}, nil, "", w, leonPersona, "", "", 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		if statusOf(promoteOut.State, "b") != story.ObjectiveCurrent {
			t.Fatalf("b should now be current: %+v", promoteOut.State.Objectives)
		}

		// Return to "hall" while "b" is current: t_b is still armed and finishes "b".
		finishOut, err := rules.Apply(rules.KindNarration, promoteOut.State, rules.QuantifierResult{Destination: "hall"}, nil, "", w, leonPersona, "", "", 3, 0)
		if err != nil {
			t.Fatal(err)
		}
		if statusOf(finishOut.State, "b") != story.ObjectiveDone || statusOf(finishOut.State, "c") != story.ObjectiveCurrent {
			t.Fatalf("t_b failed to finish b once current: %+v", finishOut.State.Objectives)
		}
	})

	t.Run("event_narration", func(t *testing.T) {
		t.Parallel()
		w := objectiveWorld([]world.Objective{
			{Key: "a", DoneBy: "t_a"},
			{Key: "b", DoneBy: "t_b", Needs: []ident.ObjectiveKey{"a"}},
			{Key: "c", Needs: []ident.ObjectiveKey{"b"}},
		},
			world.Trigger{Key: "t_a", Objective: "a", RoomID: "gate"},
			world.Trigger{Key: "t_b", Repeat: false, RoomID: "hall", Narration: &world.TriggerNarration{Name: "Bell", Direction: "Bell rings."}},
		)
		w.Map.Regions[0].Rooms = append(w.Map.Regions[0].Rooms, world.Room{ID: "gate", Name: "Gate"})
		state := startAt(w, "a")

		// While "a" is current in "hall", t_b must not fire or enter FiredTriggers.
		waiting := applyAt(t, rules.KindNarration, state, "", w, 1)
		if waiting.Fired != nil || len(waiting.State.FiredTriggers) != 0 {
			t.Fatalf("unbound done_by event t_b fired while waiting: fired=%+v, firedTriggers=%v", waiting.Fired, waiting.State.FiredTriggers)
		}

		// Finish "a" in "gate" to make "b" current.
		promoteOut, err := rules.Apply(rules.KindNarration, waiting.State, rules.QuantifierResult{Destination: "gate"}, nil, "", w, leonPersona, "", "", 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		if statusOf(promoteOut.State, "b") != story.ObjectiveCurrent {
			t.Fatalf("b = %v, want current", promoteOut.State.Objectives["b"])
		}

		// Return to "hall" while "b" is current: t_b fires its event Narration, then ends "b".
		fireOut, err := rules.Apply(rules.KindNarration, promoteOut.State, rules.QuantifierResult{Destination: "hall"}, nil, "", w, leonPersona, "", "", 3, 0)
		if err != nil {
			t.Fatal(err)
		}
		if firedKey(fireOut) != "t_b" {
			t.Fatalf("fired = %+v, want t_b", fireOut.Fired)
		}
		evOut := applyAt(t, rules.KindEvent, fireOut.State, "t_b", w, 4)
		if statusOf(evOut.State, "b") != story.ObjectiveDone || statusOf(evOut.State, "c") != story.ObjectiveCurrent {
			t.Fatalf("event narration did not finish b: %+v", evOut.State.Objectives)
		}
	})

	t.Run("with_after", func(t *testing.T) {
		t.Parallel()
		afterTwo := 2
		w := objectiveWorld([]world.Objective{
			{Key: "a", DoneBy: "t_a"},
			{Key: "b", DoneBy: "t_b", Needs: []ident.ObjectiveKey{"a"}},
		},
			world.Trigger{Key: "t_a", Objective: "a", RoomID: "gate"},
			world.Trigger{Key: "t_b", Repeat: false, After: &afterTwo, RoomID: "hall"},
		)
		w.Map.Regions[0].Rooms = append(w.Map.Regions[0].Rooms, world.Room{ID: "gate", Name: "Gate"})
		state := startAt(w, "a")

		promoteOut, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{Destination: "gate"}, nil, "", w, leonPersona, "", "", 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		if statusOf(promoteOut.State, "b") != story.ObjectiveCurrent {
			t.Fatalf("b = %v, want current", promoteOut.State.Objectives["b"])
		}

		firstInHall, err := rules.Apply(rules.KindNarration, promoteOut.State, rules.QuantifierResult{Destination: "hall"}, nil, "", w, leonPersona, "", "", 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		if statusOf(firstInHall.State, "b") != story.ObjectiveCurrent {
			t.Fatalf("t_b fired before After=2 Narrations: %+v", firstInHall.State.Objectives)
		}

		secondInHall := applyAt(t, rules.KindNarration, firstInHall.State, "", w, 3)
		if statusOf(secondInHall.State, "b") != story.ObjectiveDone {
			t.Fatalf("t_b failed to finish b at After=2 Narrations: %+v", secondInHall.State.Objectives)
		}
	})
}
