package rules_test

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// TestRapidEncounterAndAddedRoomWalkBack checks two sequence invariants against a small
// reference machine:
//  1. A Character's encounter count, currently-meeting flag and one-shot Trigger fire mark stay
//     consistent across narrations, succeeded events, failed events (Trigger stays unfired) and
//     Retries.
//  2. Leaving an added Room and walking back to it by ID or variant name never creates a second
//     added Room, and manual Room changes preserve encounters and FiredTriggers.
func TestRapidEncounterAndAddedRoomWalkBack(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		w := triggerWorld([]world.Trigger{{
			Key:         "first_lyra",
			CharacterID: "lyra",
			Requirement: &world.TriggerRequirement{Operator: world.OperatorEq, Threshold: 0},
			Narration:   &world.TriggerNarration{Name: "First Lyra", Direction: "Lyra steps in."},
		}})
		state := story.StartingState(&world.Scenario{StartingRoomID: "dungeon"}, w, "dungeon")

		refPresent := false
		refTimesMet := 0
		refFired := false
		addedID := ident.RoomID("")
		msgID := ident.MessageID(1)

		steps := rapid.IntRange(1, 25).Draw(rt, "steps")
		for range steps {
			msgID++
			kind := rapid.IntRange(0, 4).Draw(rt, "step_kind")
			switch kind {
			case 0: // Narration with optional destination (including return to added Room) and Lyra toggle.
				lyraPresent := rapid.Bool().Draw(rt, "lyra_present")
				destChoice := rapid.IntRange(0, 3).Draw(rt, "dest")
				var dest string
				switch destChoice {
				case 0:
					dest = ""
				case 1:
					dest = "estate"
				case 2:
					if addedID == "" {
						dest = "The Rose's Garden"
					} else {
						dest = string(addedID)
					}
				case 3:
					dest = "roses garden"
				}
				var present []ident.CharacterID
				if lyraPresent {
					present = []ident.CharacterID{"lyra"}
				}
				out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{Present: present, Destination: dest}, nil, "", w, "Leon", msgID, 0)
				if err != nil {
					rt.Fatalf("Apply: %v", err)
				}
				wantFire := !refFired && refTimesMet == 0
				if (out.Fired != nil) != wantFire {
					rt.Fatalf("fired=%v want=%v (refFired=%v refTimesMet=%d)", out.Fired != nil, wantFire, refFired, refTimesMet)
				}
				if lyraPresent && !refPresent {
					refTimesMet++
				}
				refPresent = lyraPresent
				if destChoice == 2 || destChoice == 3 {
					if addedID == "" {
						if len(out.State.AddedRooms) != 1 {
							rt.Fatalf("expected 1 added room, got %+v", out.State.AddedRooms)
						}
						addedID = out.State.CurrentRoomID
					} else if len(out.State.AddedRooms) != 1 || out.State.CurrentRoomID != addedID {
						rt.Fatalf("walk-back duplicated or missed added room: cur=%q want=%q added=%+v", out.State.CurrentRoomID, addedID, out.State.AddedRooms)
					}
				}
				state = out.State
				// Commit or fail the event Narration when a Trigger fired.
				if out.Fired != nil {
					eventSucceeds := rapid.Bool().Draw(rt, "event_succeeds")
					if eventSucceeds {
						evState := story.CloneSwipeState(state)
						evState.EventRecord = nil
						rules.MarkEventFired(&evState, out.Fired)
						refFired = true
						evLyra := rapid.Bool().Draw(rt, "ev_lyra_present")
						var evPresent []ident.CharacterID
						if evLyra {
							evPresent = []ident.CharacterID{"lyra"}
						}
						evDest := rapid.SampledFrom([]string{"", "estate", "gate"}).Draw(rt, "ev_dest")
						afterEvOut, err := rules.Apply(rules.KindEvent, evState, rules.QuantifierResult{Present: evPresent, Destination: evDest}, nil, "", w, "", 0, 0)
						if err != nil {
							rt.Fatalf("event: %v", err)
						}
						afterEv := afterEvOut.State
						wantRoom := evState.CurrentRoomID
						if evDest != "" {
							wantRoom = ident.RoomID(evDest)
						}
						if afterEv.CurrentRoomID != wantRoom {
							rt.Fatalf("an event left the player in %q, want %q", afterEv.CurrentRoomID, wantRoom)
						}
						if evLyra && !refPresent {
							refTimesMet++
						}
						refPresent = evLyra
						state = afterEv
					}
					// If event fails, refFired stays false and state.EventRecord remains set.
				}
			case 1: // Manual Room change to an existing map Room or the added Room.
				target := ident.RoomID("estate")
				if addedID != "" && rapid.Bool().Draw(rt, "manual_added") {
					target = addedID
				}
				next, err := rules.ApplyRoomChoice(state, w.Map, rules.RoomChoice{ExistingRoomID: target})
				if err != nil {
					rt.Fatalf("ApplyRoomChoice: %v", err)
				}
				if next.CurrentRoomID != target || !next.PlayerChosenRoom {
					rt.Fatalf("manual room change failed: %+v", next)
				}
				state = next
			case 2: // Retry of an event Narration keeps the one-shot fire mark and moves as it reads.
				if refFired {
					afterOut, err := rules.Apply(rules.KindEvent, state, rules.QuantifierResult{Present: slices.Clone(state.CharactersPresent), Destination: "gate"}, nil, "", w, "", 0, 0)
					if err != nil {
						rt.Fatalf("event retry event: %v", err)
					}
					after := afterOut.State
					if after.CurrentRoomID != "gate" {
						rt.Fatalf("event retry left the player in %q, want the reported gate", after.CurrentRoomID)
					}
					state = after
				}
			case 3: // Action with no movement preserves current Room and checks encounter diff.
				lyraPresent := rapid.Bool().Draw(rt, "stay_lyra")
				var present []ident.CharacterID
				if lyraPresent {
					present = []ident.CharacterID{"lyra"}
				}
				out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{Present: present}, nil, "", w, "Leon", msgID, 0)
				if err != nil {
					rt.Fatalf("stay: %v", err)
				}
				if out.State.CurrentRoomID != state.CurrentRoomID {
					rt.Fatalf("no-destination moved room from %q to %q", state.CurrentRoomID, out.State.CurrentRoomID)
				}
				if lyraPresent && !refPresent {
					refTimesMet++
				}
				refPresent = lyraPresent
				if out.Fired != nil && !refFired && rapid.Bool().Draw(rt, "stay_event_ok") {
					rules.MarkEventFired(&out.State, out.Fired)
					out.State.EventRecord = nil
					refFired = true
				}
				state = out.State
			case 4: // Walk back by exact added Room ID when present.
				if addedID != "" {
					out, err := rules.Apply(rules.KindNarration, state, rules.QuantifierResult{Destination: string(addedID)}, nil, "", w, "Leon", msgID, 0)
					if err != nil {
						rt.Fatalf("walk-back by ID: %v", err)
					}
					if out.State.CurrentRoomID != addedID || len(out.State.AddedRooms) != 1 {
						rt.Fatalf("walk-back by ID failed: cur=%q added=%+v", out.State.CurrentRoomID, out.State.AddedRooms)
					}
					if out.Fired != nil && !refFired {
						rules.MarkEventFired(&out.State, out.Fired)
						out.State.EventRecord = nil
						refFired = true
					}
					if refPresent {
						refPresent = false
					}
					state = out.State
				}
			}

			enc := state.Encounters["lyra"]
			if enc.TimesMet != refTimesMet || enc.CurrentlyMeeting != refPresent {
				rt.Fatalf("encounter mismatch: got %+v, want times_met=%d meeting=%v", enc, refTimesMet, refPresent)
			}
			if slices.Contains(state.FiredTriggers, "first_lyra") != refFired {
				rt.Fatalf("firedTriggers=%v, want refFired=%v", state.FiredTriggers, refFired)
			}
		}
	})
}

// TestRapidObjectivesRepeatingTriggersAndCutFloor checks the Objective states, done_by,
// repeating Triggers, and HeldByRepeatingTriggers re-anchoring across non-zero keptHistoryFloor
// values against an independent reference model.
func TestRapidObjectivesRepeatingTriggersAndCutFloor(t *testing.T) {
	t.Parallel()
	afterOne := 1
	afterTwo := 2
	loreRepeat := world.LoreEntryKey("lore_repeat")
	loreObj := world.LoreEntryKey("lore_obj")
	loreOnce := world.LoreEntryKey("lore_once")

	w := world.World{
		WorldMeta: world.WorldMeta{
			Key: "w", Name: "W",
			Map: world.Map{Regions: []world.Region{{
				ID: "reg1", Name: "Region 1",
				Rooms: []world.Room{
					{ID: "room_a", Name: "Room A"},
					{ID: "room_b", Name: "Room B"},
					{ID: "room_c", Name: "Room C"},
				},
			}}},
		},
		Lorebook: world.Lorebook{Entries: []world.LoreEntry{
			{Key: "lore_repeat", Name: "Repeat", Text: "Orchid.", Mode: world.LoadKeyed, Keys: []string{"orchid"}},
			{Key: "lore_obj", Name: "Obj", Text: "Compass.", Mode: world.LoadKeyed, Keys: []string{"compass"}},
			{Key: "lore_once", Name: "Once", Text: "Lantern.", Mode: world.LoadKeyed, Keys: []string{"lantern"}},
		}},
		Objectives: []world.Objective{
			{Key: "obj1", Direction: "Seek the orchid.", DoneBy: "t_done_1"},
			{Key: "obj2", Direction: "Follow the compass.", DoneBy: "t_done_2", Needs: []ident.ObjectiveKey{"obj1"}},
		},
		Triggers: []world.Trigger{
			{Key: "t_rep", Repeat: true, RoomID: "room_a", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"lore_repeat"}}},
			{Key: "t_rep_ev", Repeat: true, Objective: "obj1", After: &afterTwo, Loads: world.TriggerLoads{Lore: []ident.LoreKey{"lore_once"}}, Narration: &world.TriggerNarration{Name: "Echo", Direction: "An echo."}},
			{Key: "t_done_1", Repeat: false, RoomID: "room_c", Objective: "obj1"},
			{Key: "t_done_2", Repeat: false, RoomID: "room_b", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"lore_once"}}},
			{Key: "t_after_obj2", Repeat: false, Objective: "obj2", After: &afterOne, Loads: world.TriggerLoads{Lore: []ident.LoreKey{"lore_repeat"}}},
		},
	}

	rapid.Check(t, func(rt *rapid.T) {
		state := story.StartingState(&world.Scenario{StartingRoomID: "room_a", Objectives: []ident.ObjectiveKey{"obj1"}}, w, "room_a")
		refRoom := ident.RoomID("room_a")
		refObjIdx := 0 // 0=obj1, 1=obj2, 2=done
		refObjCount := 0
		refHeld := map[world.LoadedEntryKey]bool{}
		refAnchors := map[ident.LoreKey]ident.MessageID{}
		refFired := map[ident.TriggerKey]bool{}
		reanchor := func(key ident.LoreKey, repeat bool, prevHeld bool, cur, floor ident.MessageID) {
			at, exists := refAnchors[key]
			if !exists || (at < floor && (!repeat || !prevHeld)) {
				refAnchors[key] = cur
			}
		}

		msgID := ident.MessageID(1)
		steps := rapid.IntRange(1, 30).Draw(rt, "steps")
		for range steps {
			msgID++
			kind := rules.Kind(rapid.IntRange(0, 2).Draw(rt, "kind"))
			dest := rapid.SampledFrom([]string{"", "room_a", "room_b", "room_c"}).Draw(rt, "dest")
			var event ident.TriggerKey
			if kind == rules.KindEvent {
				event = rapid.SampledFrom([]ident.TriggerKey{"", "t_done_1", "t_done_2"}).Draw(rt, "event")
			}
			var floor ident.MessageID
			if rapid.Bool().Draw(rt, "has_cut") {
				floor = ident.MessageID(rapid.IntRange(1, int(msgID)).Draw(rt, "floor"))
			}

			out, err := rules.Apply(kind, state, rules.QuantifierResult{Destination: dest}, nil, event, w, "Leon", msgID, floor)
			if err != nil {
				rt.Fatalf("Apply: %v", err)
			}

			// Independent reference step.
			if dest != "" {
				refRoom = ident.RoomID(dest)
			}
			if kind == rules.KindNarration && refObjIdx < 2 {
				refObjCount++
			}
			// endRef ends the current Objective of the model.
			endRef := func() {
				refObjIdx++
				refObjCount = 0
				if refObjIdx == 1 {
					reanchor(loreObj.LoreKey, false, false, msgID, floor)
				}
			}
			if kind == rules.KindEvent && ((refObjIdx == 0 && event == "t_done_1") || (refObjIdx == 1 && event == "t_done_2")) {
				endRef()
			}
			var wantFiredEvent ident.TriggerKey
			if kind != rules.KindEvent {
				prevHeld := refHeld
				nextHeld := map[world.LoadedEntryKey]bool{}
				if refRoom == "room_a" {
					reanchor(loreRepeat.LoreKey, true, prevHeld[loreRepeat], msgID, floor)
					nextHeld[loreRepeat] = true
				}
				if refObjIdx == 0 && refObjCount >= 2 {
					reanchor(loreOnce.LoreKey, true, prevHeld[loreOnce], msgID, floor)
					nextHeld[loreOnce] = true
					wantFiredEvent = "t_rep_ev"
				}
				done1Matched := false
				if refObjIdx == 0 && !refFired["t_done_1"] && refRoom == "room_c" {
					refFired["t_done_1"] = true
					done1Matched = true
				}
				done2Matched := false
				if !refFired["t_done_2"] && refRoom == "room_b" {
					reanchor(loreOnce.LoreKey, false, false, msgID, floor)
					refFired["t_done_2"] = true
					done2Matched = true
				}
				if !refFired["t_after_obj2"] && refObjIdx == 1 && refObjCount >= 1 {
					reanchor(loreRepeat.LoreKey, false, false, msgID, floor)
					refFired["t_after_obj2"] = true
				}
				if (refObjIdx == 0 && done1Matched) || (refObjIdx == 1 && done2Matched) {
					endRef()
				}
				refHeld = nextHeld
			}

			state = out.State
			if wantFiredEvent == "" {
				if out.Fired != nil {
					rt.Fatalf("unexpected fired event %+v", out.Fired)
				}
			} else {
				if out.Fired == nil || out.Fired.TriggerKey != wantFiredEvent || !out.Fired.Repeat {
					rt.Fatalf("fired = %+v, want repeating %q", out.Fired, wantFiredEvent)
				}
				if rapid.Bool().Draw(rt, "commit_repeating_event") {
					rules.MarkEventFired(&state, out.Fired)
					state.EventRecord = nil
				}
			}

			// Verify the state of each Objective.
			for i, key := range []ident.ObjectiveKey{"obj1", "obj2"} {
				wantStatus, wantCount := story.ObjectiveWaiting, 0
				switch {
				case i < refObjIdx:
					wantStatus = story.ObjectiveDone
				case i == refObjIdx:
					wantStatus, wantCount = story.ObjectiveCurrent, refObjCount
				}
				if got := state.Objectives[key]; got.Status != wantStatus || got.Narrations != wantCount {
					rt.Fatalf("%s = %+v, want %s with %d", key, got, wantStatus, wantCount)
				}
			}

			// Verify HeldByRepeatingTriggers.
			wantHeld := make([]world.LoadedEntryKey, 0, len(refHeld))
			for k := range refHeld {
				wantHeld = append(wantHeld, k)
			}
			slices.SortFunc(wantHeld, world.LoadedEntryKey.Compare)
			if !slices.Equal(state.HeldByRepeatingTriggers, wantHeld) {
				rt.Fatalf("HeldByRepeatingTriggers = %+v, want %+v", state.HeldByRepeatingTriggers, wantHeld)
			}

			// Verify LoadedEntries anchors.
			if len(state.LoadedEntries.Lore) != len(refAnchors) {
				rt.Fatalf("LoadedEntries.Lore = %+v, want %+v (floor=%d, msg=%d)", state.LoadedEntries.Lore, refAnchors, floor, msgID)
			}
			for k, wantAt := range refAnchors {
				if gotAt, ok := state.LoadedEntries.Lore[k]; !ok || gotAt != wantAt {
					rt.Fatalf("LoadedEntries.Lore[%s] = (%d, %v), want %d (floor=%d, msg=%d)", k, gotAt, ok, wantAt, floor, msgID)
				}
			}

			// Verify FiredTriggers never includes repeating triggers and matches one-shot marks.
			if slices.Contains(state.FiredTriggers, "t_rep") || slices.Contains(state.FiredTriggers, "t_rep_ev") {
				rt.Fatalf("repeating trigger recorded in FiredTriggers: %v", state.FiredTriggers)
			}
			if len(state.FiredTriggers) != len(refFired) {
				rt.Fatalf("FiredTriggers = %v, want %+v", state.FiredTriggers, refFired)
			}
			for _, k := range state.FiredTriggers {
				if !refFired[k] {
					rt.Fatalf("unexpected fired trigger %q (want %+v)", k, refFired)
				}
			}
		}
	})
}
