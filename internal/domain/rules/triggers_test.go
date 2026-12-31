package rules_test

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func triggerWorld(triggers []world.Trigger) world.World {
	w := testWorld()
	w.Map.Regions = append(w.Map.Regions, world.Region{
		ID:    "reg2",
		Name:  "Outskirts",
		Rooms: []world.Room{{ID: "gate", Name: "Outer Gate"}},
	})
	w.Lorebook = world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{
			{CharacterID: "alec", Mode: world.LoadAlwaysOn},
			{CharacterID: "lyra", Mode: world.LoadKeyed, Keys: []string{"Lyra"}},
		},
		Entries: []world.LoreEntry{
			{Key: "secret", Name: "Secret", Text: "Hidden.", Mode: world.LoadKeyed, Keys: []string{"secret"}},
			{Key: "always", Name: "Always", Text: "Known.", Mode: world.LoadAlwaysOn},
		},
	}
	w.Triggers = triggers
	return w
}

func TestFirstMeetingTriggerReadsTimesMetBeforeTransition(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{
		Key:         "meet_lyra",
		CharacterID: "lyra",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
		Narration:   &world.TriggerNarration{Name: "Arrival", Direction: "Lyra greets {{user}}."},
	}})
	start := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

	out, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{Present: []ident.CharacterID{"lyra"}}, nil, "", w, leonPersona, "", "", "", "", 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out.Fired == nil || out.Fired.TriggerKey != "meet_lyra" || out.Fired.Direction != "Lyra greets Leon." {
		t.Fatalf("fired = %+v", out.Fired)
	}
	if out.State.EventRecord == nil || out.State.EventRecord.TriggerKey != "meet_lyra" {
		t.Fatalf("state.EventRecord = %+v", out.State.EventRecord)
	}
	if slices.Contains(out.State.FiredTriggers, "meet_lyra") {
		t.Fatalf("narration trigger marked fired prematurely: %v", out.State.FiredTriggers)
	}
	if out.State.Encounters["lyra"].TimesMet != 1 {
		t.Fatalf("encounter = %+v", out.State.Encounters["lyra"])
	}

	rules.MarkEventFired(&out.State, out.Fired)
	if !slices.Contains(out.State.FiredTriggers, "meet_lyra") {
		t.Fatalf("expected meet_lyra in FiredTriggers: %v", out.State.FiredTriggers)
	}
	again, err := rules.Apply(rules.KindNarration, out.State, rules.QuantifierResult{Present: []ident.CharacterID{"lyra"}}, nil, "", w, leonPersona, "", "", "", "", 7, 0)
	if err != nil {
		t.Fatal(err)
	}
	if again.Fired != nil || again.State.EventRecord != nil {
		t.Fatalf("fired again: %+v", again.Fired)
	}
}

func TestTriggerOrderFollowsWorldFileAndLoadOnlyMarksImmediately(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{
		{Key: "load_only", Loads: world.TriggerLoads{Characters: []ident.CharacterID{"lyra", "alec", "missing"}, Lore: []ident.LoreKey{"secret", "always", "missing"}}},
		{Key: "first_ev", Narration: &world.TriggerNarration{Name: "First", Direction: "One."}},
		{Key: "second_ev", Narration: &world.TriggerNarration{Name: "Second", Direction: "Two."}},
	})
	start := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

	out, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(out.State.FiredTriggers, []ident.TriggerKey{"load_only"}) {
		t.Fatalf("FiredTriggers = %v, want [load_only]", out.State.FiredTriggers)
	}
	if out.Fired == nil || out.Fired.TriggerKey != "first_ev" {
		t.Fatalf("Fired = %+v, want first_ev", out.Fired)
	}
	if out.State.LoadedEntries.Characters["lyra"] != 3 || out.State.LoadedEntries.Lore["secret"] != 3 {
		t.Fatalf("LoadedEntries = %+v", out.State.LoadedEntries)
	}
	if _, hasAlways := out.State.LoadedEntries.Characters["alec"]; hasAlways {
		t.Fatalf("always-on character should not be anchored: %+v", out.State.LoadedEntries)
	}
	if _, hasAlwaysLore := out.State.LoadedEntries.Lore["always"]; hasAlwaysLore {
		t.Fatalf("always-on lore should not be anchored: %+v", out.State.LoadedEntries)
	}

	rules.MarkEventFired(&out.State, out.Fired)
	next, err := rules.Apply(rules.KindNarration, out.State, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	if next.Fired == nil || next.Fired.TriggerKey != "second_ev" {
		t.Fatalf("second Fired = %+v, want second_ev", next.Fired)
	}
}

func TestRepeatingTriggerHoldsAndReanchorsAcrossCutFloor(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{
		Key:    "hold_secret",
		Repeat: true,
		RoomID: "dungeon",
		Loads:  world.TriggerLoads{Characters: []ident.CharacterID{"lyra"}, Lore: []ident.LoreKey{"secret"}},
	}})
	start := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

	s1, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantHeld := []world.LoadedEntryKey{world.CharacterEntryKey("lyra"), world.LoreEntryKey("secret")}
	if !slices.Equal(s1.State.HeldByRepeatingTriggers, wantHeld) {
		t.Fatalf("held = %+v, want %+v", s1.State.HeldByRepeatingTriggers, wantHeld)
	}
	sEvOut, err := rules.Apply(rules.KindEvent, s1.State, rules.QuantifierResult{}, nil, "", w, world.Persona{}, "", "", "", "", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	sEv := sEvOut.State
	if !slices.Equal(sEv.HeldByRepeatingTriggers, wantHeld) {
		t.Fatalf("an event dropped held entries: %+v", sEv.HeldByRepeatingTriggers)
	}
	s2, err := rules.Apply(rules.KindNarration, s1.State, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 10, 5)
	if err != nil {
		t.Fatal(err)
	}
	if s2.State.LoadedEntries.Lore["secret"] != 2 {
		t.Fatalf("held entry re-anchored while still held: %+v", s2.State.LoadedEntries)
	}
	sOut, err := rules.Apply(rules.KindNarration, s2.State, rules.QuantifierResult{Destination: "gate"}, nil, "", w, leonPersona, "", "", "", "", 12, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(sOut.State.HeldByRepeatingTriggers) != 0 {
		t.Fatalf("expected held cleared outside room: %+v", sOut.State.HeldByRepeatingTriggers)
	}
	sBack, err := rules.Apply(rules.KindNarration, sOut.State, rules.QuantifierResult{Destination: "dungeon"}, nil, "", w, leonPersona, "", "", "", "", 14, 5)
	if err != nil {
		t.Fatal(err)
	}
	if sBack.State.LoadedEntries.Lore["secret"] != 14 {
		t.Fatalf("expected re-anchor on return after cut floor: %+v", sBack.State.LoadedEntries)
	}
}

func TestRegionTriggerFiresInAddedRoomInheritingRegionAndInvalidTriggersSkip(t *testing.T) {
	t.Parallel()
	intOne := 1
	w := triggerWorld([]world.Trigger{
		{Key: "both_room_region", RoomID: "gate", RegionID: "reg2", Narration: &world.TriggerNarration{Name: "Bad", Direction: "x"}},
		{Key: "unpaired_char", CharacterID: "lyra", Narration: &world.TriggerNarration{Name: "Bad", Direction: "x"}},
		{Key: "after_no_obj", After: &intOne, Narration: &world.TriggerNarration{Name: "Bad", Direction: "x"}},
		{Key: "region_reg2", RegionID: "reg2", Narration: &world.TriggerNarration{Name: "Outskirts", Direction: "Wind blows."}},
	})
	start := story.StartingState(&world.Scenario{StartingRoomID: "gate"}, w, "gate")

	out, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{Destination: "Windy Ridge"}, nil, "", w, leonPersona, "", "", "", "", 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	if out.State.AddedRooms["added_windy_ridge"].RegionID != "reg2" {
		t.Fatalf("added room region = %+v", out.State.AddedRooms)
	}
	if out.Fired == nil || out.Fired.TriggerKey != "region_reg2" {
		t.Fatalf("fired = %+v, want region_reg2", out.Fired)
	}
}

func TestRequirementOperators(t *testing.T) {
	t.Parallel()
	cases := []struct {
		op        world.RequirementOperator
		threshold int
		timesMet  int
		want      bool
	}{
		{world.OperatorEq, 1, 1, true},
		{world.OperatorEq, 1, 0, false},
		{world.OperatorLt, 2, 1, true},
		{world.OperatorLt, 2, 2, false},
		{world.OperatorGte, 2, 2, true},
		{world.OperatorGte, 2, 1, false},
		{world.OperatorLte, 2, 2, true},
		{world.OperatorLte, 2, 3, false},
		{world.OperatorGt, 2, 3, true},
		{world.OperatorGt, 2, 2, false},
	}
	for _, tc := range cases {
		w := triggerWorld([]world.Trigger{{
			Key:         "op",
			CharacterID: "alec",
			Requirement: &world.TriggerRequirement{Operator: tc.op, Threshold: tc.threshold},
			Narration:   &world.TriggerNarration{Name: "Op", Direction: "Go."},
		}})
		st := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")
		st.Encounters["alec"] = story.Encounter{TimesMet: tc.timesMet}
		out, err := rules.Apply(rules.KindNarration, st, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", "", "", 2, 0)
		if err != nil {
			t.Fatal(err)
		}
		got := out.Fired != nil
		if got != tc.want {
			t.Errorf("%s %d with timesMet=%d: got %v, want %v", tc.op, tc.threshold, tc.timesMet, got, tc.want)
		}
	}
}

func TestApplyRoomChoiceValidatesAndPreservesState(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{
		Key:       "in_estate",
		RoomID:    "estate",
		Narration: &world.TriggerNarration{Name: "Estate", Direction: "Never fires on manual change."},
	}})
	start := startState()
	start.FiredTriggers = []ident.TriggerKey{"prior"}

	if _, err := rules.ApplyRoomChoice(start, w.Map, rules.RoomChoice{ExistingRoomID: "missing"}); err == nil || err.Error() != "Room not found" {
		t.Fatalf("missing room err = %v", err)
	}
	if _, err := rules.ApplyRoomChoice(start, w.Map, rules.RoomChoice{IsNew: true, Name: "  "}); err == nil || err.Error() != "Room name cannot be empty" {
		t.Fatalf("empty name err = %v", err)
	}
	next, err := rules.ApplyRoomChoice(start, w.Map, rules.RoomChoice{ExistingRoomID: "estate"})
	if err != nil {
		t.Fatal(err)
	}
	if next.CurrentRoomID != "estate" || !next.PlayerChosenRoom || next.EventRecord != nil {
		t.Fatalf("unexpected state: %+v", next)
	}
	if !slices.Equal(next.CharactersPresent, start.CharactersPresent) || !slices.Equal(next.FiredTriggers, start.FiredTriggers) {
		t.Fatalf("manual room change altered characters or fired triggers: %+v", next)
	}
	created, err := rules.ApplyRoomChoice(next, w.Map, rules.RoomChoice{IsNew: true, Name: "Side Alley", Description: " Quiet brick. "})
	if err != nil {
		t.Fatal(err)
	}
	rm, ok := created.AddedRooms["added_side_alley"]
	if !ok || rm.Description != "Quiet brick." || rm.RegionID != "reg" || !created.PlayerChosenRoom {
		t.Fatalf("created room = %+v", created)
	}
}

func TestTriggerDirectionUsesPerspectiveTenseAndPersonaFields(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{{
		Key: "greet",
		Narration: &world.TriggerNarration{
			Name:      "Greeting",
			Direction: "{{user}} ({{persona_description}}, {{persona_personality}}, {{persona_background}}) in {{narrative_perspective}}/{{narrative_tense}}.",
		},
	}})
	per := world.Persona{CardSheet: world.CardSheet{
		Name: "Leon", Description: "tall", Personality: "calm", Scenario: "an envoy",
	}}
	start := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")
	out, err := rules.Apply(rules.KindNarration, start, rules.QuantifierResult{}, nil, "", w, per, world.PerspectiveSecond, world.TensePresent, "", "", 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := "Leon (tall, calm, an envoy) in second/present."
	if out.Fired == nil || out.Fired.Direction != want {
		t.Fatalf("fired = %+v, want direction %q", out.Fired, want)
	}
}

func TestEventsSettingModesAndReadyEventsAndLoadOnlyTriggersUnaffected(t *testing.T) {
	t.Parallel()
	afterTwo := 2
	afterThree := 3
	w := triggerWorld([]world.Trigger{
		{
			Key:       "load_only_after",
			Objective: "obj",
			After:     &afterTwo,
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"secret"}},
		},
		{
			Key:       "ev_after",
			Objective: "obj",
			After:     &afterThree,
			RoomID:    "dungeon",
			Loads:     world.TriggerLoads{Characters: []ident.CharacterID{"lyra"}},
			Narration: &world.TriggerNarration{Name: "Dungeon Echo", Direction: "An echo."},
		},
		{
			Key:       "ev_gate",
			RoomID:    "gate",
			Narration: &world.TriggerNarration{Name: "Gate Watch", Direction: "The gate opens."},
		},
		{
			Key:       "ev_repeat",
			Objective: "obj",
			After:     &afterTwo,
			Repeat:    true,
			RoomID:    "dungeon",
			Narration: &world.TriggerNarration{Name: "Repeating", Direction: "Again."},
		},
	})
	w.Objectives = []world.Objective{{Key: "obj", Direction: "Explore."}}
	start := story.StartingState(&world.Scenario{StartingRoomID: "dungeon", Objectives: []ident.ObjectiveKey{"obj"}}, w, "dungeon")

	// ReadyEvents is empty when Events is normal or instant.
	for _, mode := range []story.EventsMode{story.EventsNormal, story.EventsInstant, ""} {
		if got := rules.ReadyEvents(start, w, story.GameSettings{Events: mode}); len(got) != 0 {
			t.Fatalf("ReadyEvents(%q) = %+v, want empty", mode, got)
		}
	}

	// ReadyEvents under manual ignores after, respects room, skips load-only triggers, and preserves file order.
	ready := rules.ReadyEvents(start, w, story.GameSettings{Events: story.EventsManual})
	if len(ready) != 2 || ready[0].Key != "ev_after" || ready[1].Key != "ev_repeat" {
		t.Fatalf("ReadyEvents(manual) = %+v, want [ev_after ev_repeat]", ready)
	}

	// One-time fired trigger is excluded from ReadyEvents, while repeating stays ready.
	firedOnce := story.CloneSwipeState(start)
	firedOnce.FiredTriggers = []ident.TriggerKey{"ev_after", "ev_repeat"}
	readyAfter := rules.ReadyEvents(firedOnce, w, story.GameSettings{Events: story.EventsManual})
	if len(readyAfter) != 1 || readyAfter[0].Key != "ev_repeat" {
		t.Fatalf("ReadyEvents after firing = %+v, want [ev_repeat]", readyAfter)
	}

	// Leaving the room drops dungeon events and makes gate event ready.
	atGate := story.CloneSwipeState(start)
	atGate.CurrentRoomID = "gate"
	readyGate := rules.ReadyEvents(atGate, w, story.GameSettings{Events: story.EventsManual})
	if len(readyGate) != 1 || readyGate[0].Key != "ev_gate" {
		t.Fatalf("ReadyEvents at gate = %+v, want [ev_gate]", readyGate)
	}

	// EventsManual fires no event automatically, while load_only_after still respects its own After=2 across every setting.
	for _, nudges := range story.NudgeModes {
		for _, events := range story.EventModes {
			st := story.CloneSwipeState(start)
			// Narration 1 (Narrations: 0 -> 1): load_only_after (After: 2) must NOT fire in any mode.
			out1, err := rules.Apply(rules.KindNarration, st, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", nudges, events, 1, 0)
			if err != nil {
				t.Fatal(err)
			}
			if slices.Contains(out1.State.FiredTriggers, "load_only_after") {
				t.Fatalf("(%s,%s) load_only_after fired prematurely at narration 1", nudges, events)
			}
			if events == story.EventsManual && out1.Fired != nil {
				t.Fatalf("(%s,%s) manual fired automatic event %+v", nudges, events, out1.Fired)
			}
			if events == story.EventsInstant && (out1.Fired == nil || out1.Fired.TriggerKey != "ev_after") {
				t.Fatalf("(%s,%s) instant did not ignore after on event: fired=%+v", nudges, events, out1.Fired)
			}
			if events == story.EventsNormal && out1.Fired != nil {
				t.Fatalf("(%s,%s) normal fired event at 0 before after: %+v", nudges, events, out1.Fired)
			}

			// Narration 2 (Narrations: 1 -> 2): load_only_after (After: 2) fires in all modes.
			out2, err := rules.Apply(rules.KindNarration, out1.State, rules.QuantifierResult{}, nil, "", w, leonPersona, "", "", nudges, events, 2, 0)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(out2.State.FiredTriggers, "load_only_after") {
				t.Fatalf("(%s,%s) load_only_after failed to fire at narration 2 (narrations=2): %v", nudges, events, out2.State.FiredTriggers)
			}
			if events == story.EventsManual && out2.Fired != nil {
				t.Fatalf("(%s,%s) manual fired automatic event at narration 2: %+v", nudges, events, out2.Fired)
			}
		}
	}
}

func TestApplyEventLoadsReportsChangesAndReanchorsAcrossCutFloor(t *testing.T) {
	t.Parallel()
	w := triggerWorld([]world.Trigger{
		{
			Key:       "ev_once",
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"secret"}},
			Narration: &world.TriggerNarration{Name: "Once", Direction: "Reveal."},
		},
		{
			Key:       "ev_repeat",
			Repeat:    true,
			Loads:     world.TriggerLoads{Lore: []ident.LoreKey{"secret"}},
			Narration: &world.TriggerNarration{Name: "Repeat", Direction: "Echo."},
		},
	})
	st := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

	// New entry is added and reports changed=true.
	if !rules.ApplyEventLoads(&st, w.Triggers[0], w, 2, 0) {
		t.Fatal("ApplyEventLoads(new) = false, want true")
	}
	if got := st.LoadedEntries.Lore["secret"]; got != 2 {
		t.Fatalf("secret anchor = %d, want 2", got)
	}

	// Already anchored at or above cut floor reports changed=false.
	if rules.ApplyEventLoads(&st, w.Triggers[0], w, 5, 2) {
		t.Fatal("ApplyEventLoads(at floor) = true, want false")
	}

	// Pre-cut entry (< keptHistoryFloor) re-anchors in place and reports changed=true.
	if !rules.ApplyEventLoads(&st, w.Triggers[0], w, 10, 5) {
		t.Fatal("ApplyEventLoads(pre-cut) = false, want true")
	}
	if got := st.LoadedEntries.Lore["secret"]; got != 10 {
		t.Fatalf("re-anchored secret = %d, want 10", got)
	}

	// Repeating trigger adds to HeldByRepeatingTriggers even when anchor is already above floor.
	if !rules.ApplyEventLoads(&st, w.Triggers[1], w, 11, 5) {
		t.Fatal("ApplyEventLoads(repeat new held) = false, want true")
	}
	wantHeld := []world.LoadedEntryKey{world.LoreEntryKey("secret")}
	if !slices.Equal(st.HeldByRepeatingTriggers, wantHeld) {
		t.Fatalf("HeldByRepeatingTriggers = %+v, want %+v", st.HeldByRepeatingTriggers, wantHeld)
	}

	// Entry already held by repeating trigger stays anchored before cut floor and reports changed=false.
	if rules.ApplyEventLoads(&st, w.Triggers[1], w, 20, 15) {
		t.Fatal("ApplyEventLoads(already held) = true, want false")
	}
	if got := st.LoadedEntries.Lore["secret"]; got != 10 {
		t.Fatalf("held secret anchor moved to %d, want 10", got)
	}
}
