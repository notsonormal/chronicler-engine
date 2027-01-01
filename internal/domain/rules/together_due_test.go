package rules

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Two Events come together exactly when some state of the story has both due.
func TestCanComeTogetherMatchesWhatIsDue(t *testing.T) {
	t.Parallel()
	event := func(key ident.TriggerKey, objective ident.ObjectiveKey) world.Trigger {
		return world.Trigger{Key: key, Objective: objective, Repeat: true, Narration: &world.TriggerNarration{Name: string(key)}}
	}
	w := world.World{
		Objectives: []world.Objective{
			{Key: "first"},
			{Key: "then", Needs: []ident.ObjectiveKey{"first"}, DoneBy: "ends"},
			{Key: "beside"},
		},
		Triggers: []world.Trigger{
			event("loose", ""), event("in_first", "first"), event("in_then", "then"),
			event("in_beside", "beside"), event("ends", ""), event("lost", "gone"),
		},
	}
	both := map[[2]ident.TriggerKey]bool{}
	// Every set of current and done Objectives that the needs allow.
	statuses := []story.ObjectiveStatus{story.ObjectiveWaiting, story.ObjectiveCurrent, story.ObjectiveDone}
	for _, first := range statuses {
		for _, then := range statuses {
			for _, beside := range statuses {
				if then != story.ObjectiveWaiting && first != story.ObjectiveDone {
					continue
				}
				state := story.SwipeState{Objectives: story.ObjectiveProgress{
					"first": {Status: first}, "then": {Status: then}, "beside": {Status: beside},
				}}
				due, _ := evaluateTriggers(state, w, nil, story.EventsInstant)
				for _, a := range due {
					for _, b := range due {
						both[[2]ident.TriggerKey{a.Key, b.Key}] = true
					}
				}
			}
		}
	}
	for _, a := range w.Triggers {
		for _, b := range w.Triggers {
			if a.Key == b.Key {
				continue
			}
			if got, want := CanComeTogether(w, a, b), both[[2]ident.TriggerKey{a.Key, b.Key}]; got != want {
				t.Errorf("CanComeTogether(%s, %s) = %v, want %v", a.Key, b.Key, got, want)
			}
		}
	}
}
