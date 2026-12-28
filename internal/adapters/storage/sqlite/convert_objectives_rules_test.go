package sqlite

import (
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestChainedObjectivesArePlayedInListOrder(t *testing.T) {
	t.Parallel()

	chained, stored, err := chainObjectives(`[{"key":"a","direction":"A."},{"key":"b"},{"key":"c"}]`)
	if err != nil {
		t.Fatal(err)
	}

	if len(chained[0].Needs) != 0 || !reflect.DeepEqual(chained[1].Needs, []ident.ObjectiveKey{"a"}) ||
		!reflect.DeepEqual(chained[2].Needs, []ident.ObjectiveKey{"b"}) || chained[0].Direction != "A." {
		t.Errorf("%+v", chained)
	}
	read, err := decodeObjectives(stored)
	if err != nil || !reflect.DeepEqual(read, chained) {
		t.Errorf("stored = %s, read back %+v, %v", stored, read, err)
	}
}

// objectivesNeeding builds Objectives from "key" and the keys that each needs.
func objectivesNeeding(needs ...[]ident.ObjectiveKey) []world.Objective {
	out := make([]world.Objective, len(needs))
	for i, entry := range needs {
		out[i] = world.Objective{Key: entry[0], Needs: entry[1:]}
	}
	return out
}

func currentAt(narrations int, at ident.MessageID) story.ObjectiveState {
	return story.ObjectiveState{Status: story.ObjectiveCurrent, Narrations: narrations, StartedAt: &at}
}

// An Objective that the World lists before the current one has ended, even when the current one
// does not need it.
func TestAGameThatReachedAnObjectiveHasDoneEveryOneListedBeforeIt(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"a"}, []ident.ObjectiveKey{"b", "a"}, []ident.ObjectiveKey{"c", "a"},
		[]ident.ObjectiveKey{"d", "b", "c"},
	)
	done := story.ObjectiveState{Status: story.ObjectiveDone}

	got := reachedObjectives(objectives, "c", 1, 7)

	want := story.ObjectiveProgress{
		"a": done, "b": done, "c": currentAt(1, 7), "d": {Status: story.ObjectiveWaiting},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("objectives: %+v", got)
	}
}

func TestAGameThatReachedAnObjectiveStandsAsOneThatStartsThere(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"a"}, []ident.ObjectiveKey{"b", "a"}, []ident.ObjectiveKey{"c", "b"},
	)

	got := reachedObjectives(objectives, "b", 3, 7)

	want := story.ObjectiveProgress{
		"a": {Status: story.ObjectiveDone}, "b": currentAt(3, 7), "c": {Status: story.ObjectiveWaiting},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("objectives: %+v", got)
	}
	gone := reachedObjectives(objectives, "gone", 2, 7)
	if want := (story.ObjectiveProgress{"gone": currentAt(2, 7)}); !reflect.DeepEqual(gone, want) {
		t.Errorf("objectives: %+v", gone)
	}
	if promoted := gone.MarkDoneAndPromote(objectives, nil, 8); len(promoted) != 0 {
		t.Errorf("promoted = %v", promoted)
	}
}
