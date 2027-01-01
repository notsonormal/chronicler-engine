package rules_test

import (
	"fmt"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// A Trigger comes exactly when all its reasons are met, on random Worlds and states. Nothing
// moves in the Narration that is applied, so the reasons of a Nudge can be read before it.
func TestRapidATriggerComesExactlyWhenAllItsReasonsAreMet(t *testing.T) {
	t.Parallel()
	came := map[string]bool{}
	rapid.Check(t, func(rt *rapid.T) {
		w := triggerWorld(nil)
		w.Objectives = []world.Objective{{Key: "a"}, {Key: "b", Needs: []ident.ObjectiveKey{"a"}}}
		for i := range rapid.IntRange(1, 5).Draw(rt, "triggers") {
			tr := drawTrigger(rt, ident.TriggerKey(fmt.Sprint("t", i)))
			if tr.Nudge == "" && rapid.IntRange(0, 4).Draw(rt, "ends") == 0 {
				w.Objectives[rapid.IntRange(0, 1).Draw(rt, "ended")].DoneBy = tr.Key
			}
			w.Triggers = append(w.Triggers, tr)
		}
		state := drawState(rt, w)
		nudges := rapid.SampledFrom([]story.NudgesMode{story.NudgesNormal, story.NudgesInstant, story.NudgesOff}).Draw(rt, "nudges")
		events := rapid.SampledFrom([]story.EventsMode{story.EventsNormal, story.EventsInstant, story.EventsManual}).Draw(rt, "events")

		due := rules.DueNudges(state, w, nudges)
		out, err := rules.Apply(rules.KindNarration, state, rules.Keeping(state), nil, "", w, leonPersona, "", "",
			nudges, events, 5, 0)
		if err != nil {
			rt.Fatal(err)
		}
		reasons := map[ident.TriggerKey][]rules.Reason{}
		for _, e := range out.Events {
			reasons[e.Key] = e.Reasons
		}
		for _, tr := range w.Triggers {
			if tr.Nudge != "" {
				why := rules.NudgeReasons(tr, state, w, nudges)
				is := slices.ContainsFunc(due, func(d world.Trigger) bool { return d.Key == tr.Key })
				if is != rules.AllMet(why) {
					rt.Fatalf("Nudge %s due = %v, reasons %+v", tr.Key, is, why)
				}
				came["nudge"] = came["nudge"] || is
				continue
			}
			why, known := reasons[tr.Key]
			if !known {
				rt.Fatalf("%s has no reasons", tr.Key)
			}
			if tr.Narration != nil {
				is := out.Fired != nil && out.Fired.TriggerKey == tr.Key
				if is != rules.AllMet(why) {
					rt.Fatalf("Event %s fired = %v, reasons %+v", tr.Key, is, why)
				}
				came["event"] = came["event"] || is
			} else if !tr.Repeat && !slices.Contains(state.FiredTriggers, tr.Key) {
				is := slices.Contains(out.State.FiredTriggers, tr.Key)
				if is != rules.AllMet(why) {
					rt.Fatalf("loading %s came = %v, reasons %+v", tr.Key, is, why)
				}
				came["loading"] = came["loading"] || is
			}
		}
	})
	if len(came) != 3 {
		t.Errorf("only these came at all: %v", came)
	}
}

func drawTrigger(rt *rapid.T, key ident.TriggerKey) world.Trigger {
	tr := world.Trigger{Key: key, Repeat: rapid.Bool().Draw(rt, "repeat")}
	switch rapid.IntRange(0, 2).Draw(rt, "kind") {
	case 0:
		tr.Narration = &world.TriggerNarration{Name: "Event", Direction: "It happens."}
	case 1:
		tr.Nudge = "A hint."
		if rapid.Bool().Draw(rt, "repeats") {
			tr.Every = new(rapid.IntRange(1, 3).Draw(rt, "every"))
		}
	default:
		tr.Loads.Lore = []ident.LoreKey{"secret"}
	}
	tr.Objective = rapid.SampledFrom([]ident.ObjectiveKey{"", "", "a", "b"}).Draw(rt, "objective")
	if rapid.Bool().Draw(rt, "waits") {
		tr.After = new(rapid.IntRange(0, 3).Draw(rt, "after"))
	}
	if rapid.IntRange(0, 2).Draw(rt, "meets") == 0 {
		tr.CharacterID = "lyra"
		tr.Requirement = &world.TriggerRequirement{
			Operator:  rapid.SampledFrom([]world.RequirementOperator{world.OperatorEq, world.OperatorGte}).Draw(rt, "operator"),
			Threshold: rapid.IntRange(0, 1).Draw(rt, "threshold"),
		}
	}
	switch rapid.IntRange(0, 3).Draw(rt, "place") {
	case 0:
		tr.RoomID = rapid.SampledFrom([]ident.RoomID{"dungeon", "gate"}).Draw(rt, "room")
	case 1:
		tr.RegionID = "reg2"
	}
	return tr
}

func drawState(rt *rapid.T, w world.World) story.SwipeState {
	state := story.StartingState(nil, w, rapid.SampledFrom([]ident.RoomID{"dungeon", "gate"}).Draw(rt, "here"))
	state.NarrationCount = rapid.IntRange(0, 4).Draw(rt, "count")
	for _, o := range w.Objectives {
		state.Objectives[o.Key] = story.ObjectiveState{
			Status: rapid.SampledFrom([]story.ObjectiveStatus{story.ObjectiveWaiting, story.ObjectiveCurrent, story.ObjectiveDone}).
				Draw(rt, "status"),
			Narrations: rapid.IntRange(0, 4).Draw(rt, "narrations"),
		}
	}
	state.Encounters["lyra"] = story.Encounter{TimesMet: rapid.IntRange(0, 2).Draw(rt, "met")}
	for _, tr := range w.Triggers {
		if rapid.IntRange(0, 4).Draw(rt, "fired") == 0 {
			state.FiredTriggers = append(state.FiredTriggers, tr.Key)
		}
		if tr.Every != nil && rapid.Bool().Draw(rt, "shown") {
			state.NudgeFirstShown[tr.Key] = rapid.IntRange(0, 4).Draw(rt, "first")
		}
	}
	return state
}
