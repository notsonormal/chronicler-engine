package story_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// objectivesNeeding builds Objectives from "key" and the keys that each needs.
func objectivesNeeding(needs ...[]ident.ObjectiveKey) []world.Objective {
	out := make([]world.Objective, len(needs))
	for i, entry := range needs {
		out[i] = world.Objective{Key: entry[0], Needs: entry[1:]}
	}
	return out
}

func messageAt(id ident.MessageID) *ident.MessageID { return &id }

func waiting() story.ObjectiveState {
	return story.ObjectiveState{Status: story.ObjectiveWaiting}
}

func currentSince(at ident.MessageID) story.ObjectiveState {
	return story.ObjectiveState{Status: story.ObjectiveCurrent, StartedAt: messageAt(at)}
}

func wantProgress(t *testing.T, got, want story.ObjectiveProgress) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("objectives:\n got %s\nwant %s", describe(got), describe(want))
	}
}

func describe(p story.ObjectiveProgress) string {
	at := func(id *ident.MessageID) any {
		if id == nil {
			return "-"
		}
		return *id
	}
	out := map[ident.ObjectiveKey][]any{}
	for key, s := range p {
		out[key] = []any{s.Status, s.Narrations, at(s.StartedAt), at(s.EndedAt)}
	}
	return fmt.Sprint(out)
}

func TestANewGameStartsAtTheNamedObjectivesWithWhatTheyNeedDone(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"a"},
		[]ident.ObjectiveKey{"b", "a"},
		[]ident.ObjectiveKey{"c", "b"},
		[]ident.ObjectiveKey{"side"},
	)
	done := story.ObjectiveState{Status: story.ObjectiveDone}

	wantProgress(t, story.StartingObjectives(objectives, nil), story.ObjectiveProgress{
		"a": currentSince(0), "b": waiting(), "c": waiting(), "side": currentSince(0),
	})
	wantProgress(t, story.StartingObjectives(objectives, []ident.ObjectiveKey{"c"}), story.ObjectiveProgress{
		"a": done, "b": done, "c": currentSince(0), "side": waiting(),
	})
	// A named Objective that needs another named one stays current.
	wantProgress(t, story.StartingObjectives(objectives, []ident.ObjectiveKey{"b", "a"}), story.ObjectiveProgress{
		"a": currentSince(0), "b": currentSince(0), "c": waiting(), "side": waiting(),
	})
	// A key that the World lacks is ignored, so nothing named means the Objectives without needs.
	wantProgress(t, story.StartingObjectives(objectives, []ident.ObjectiveKey{"gone"}), story.ObjectiveProgress{
		"a": currentSince(0), "b": waiting(), "c": waiting(), "side": currentSince(0),
	})
	if got := story.StartingObjectives(nil, []ident.ObjectiveKey{"a"}); got == nil || len(got) != 0 {
		t.Errorf("a World without Objectives: %v", got)
	}
}

func TestNeedsThatGoInACircleDoNotHang(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding([]ident.ObjectiveKey{"a", "b"}, []ident.ObjectiveKey{"b", "a"})
	wantProgress(t, story.StartingObjectives(objectives, []ident.ObjectiveKey{"a"}), story.ObjectiveProgress{
		"a": currentSince(0), "b": {Status: story.ObjectiveDone},
	})
}

// [docs/specs/objectives.md] SCENARIO: 15
func TestADoneObjectiveSkipsWhatItNeedsThroughTwoSteps(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"a"},
		[]ident.ObjectiveKey{"b", "a"},
		[]ident.ObjectiveKey{"c", "b"},
		[]ident.ObjectiveKey{"d", "c"},
	)
	// The Objective check asks about "c" only while the Objective that it needs is current.
	progress := story.StartingObjectives(objectives, []ident.ObjectiveKey{"a", "b"})

	promoted := progress.MarkDoneAndPromote(objectives, completed("c"), 4)

	wantProgress(t, progress, story.ObjectiveProgress{
		"a": {Status: story.ObjectiveSkipped, StartedAt: messageAt(0), EndedAt: messageAt(4)},
		"b": {Status: story.ObjectiveSkipped, StartedAt: messageAt(0), EndedAt: messageAt(4)},
		"c": {Status: story.ObjectiveDone, EndedAt: messageAt(4)},
		"d": currentSince(4),
	})
	if len(promoted) != 1 || promoted[0].Key != "d" {
		t.Errorf("promoted = %v", promoted)
	}
}

func TestObjectivesThatNeedTheSameOneBecomeCurrentTogetherInListOrder(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"right", "root"},
		[]ident.ObjectiveKey{"root"},
		[]ident.ObjectiveKey{"left", "root"},
	)
	progress := story.StartingObjectives(objectives, nil)

	promoted := progress.MarkDoneAndPromote(objectives, completed("root"), 2)

	if len(promoted) != 2 || promoted[0].Key != "right" || promoted[1].Key != "left" {
		t.Errorf("promoted = %v", promoted)
	}
	if got := progress.Current(objectives); len(got) != 2 || got[0].Key != "right" || got[1].Key != "left" {
		t.Errorf("current = %v", got)
	}
	wantProgress(t, progress, story.ObjectiveProgress{
		"root":  {Status: story.ObjectiveDone, StartedAt: messageAt(0), EndedAt: messageAt(2)},
		"right": currentSince(2),
		"left":  currentSince(2),
	})
}

func TestAnObjectiveWaitsUntilEveryNeedHasEnded(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"left"},
		[]ident.ObjectiveKey{"right"},
		[]ident.ObjectiveKey{"join", "left", "right"},
		[]ident.ObjectiveKey{"lost", "nowhere"},
	)
	progress := story.StartingObjectives(objectives, []ident.ObjectiveKey{"left", "right"})

	// A state can hold a key that the World no longer has; it meets no need.
	progress["nowhere"] = story.ObjectiveState{Status: story.ObjectiveDone}

	progress.MarkDoneAndPromote(objectives, completed("left"), 1)
	if progress["join"].Status != story.ObjectiveWaiting {
		t.Fatalf("join must wait for right: %s", describe(progress))
	}
	progress.MarkDoneAndPromote(objectives, completed("right"), 2)

	if !reflect.DeepEqual(progress["join"], currentSince(2)) {
		t.Errorf("join = %s", describe(progress))
	}
	if progress["lost"].Status != story.ObjectiveWaiting {
		t.Errorf("an Objective that needs one that the World lacks waits: %s", describe(progress))
	}
}

// [docs/specs/objectives.md] SCENARIO: 15
func TestADoneObjectiveAndItsNeedInOneStepAreBothDone(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding([]ident.ObjectiveKey{"a"}, []ident.ObjectiveKey{"b", "a"})
	progress := story.StartingObjectives(objectives, nil)

	progress.MarkDoneAndPromote(objectives, completed("b", "a", "gone"), 3)

	wantProgress(t, progress, story.ObjectiveProgress{
		"a": {Status: story.ObjectiveDone, StartedAt: messageAt(0), EndedAt: messageAt(3)},
		"b": {Status: story.ObjectiveDone, EndedAt: messageAt(3)},
	})
}

func TestAnEndedObjectiveNeverChangesAndAnEarlierStateKeepsItsOwn(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding([]ident.ObjectiveKey{"a"}, []ident.ObjectiveKey{"b", "a"})
	before := story.StartingObjectives(objectives, nil)
	after := before.Clone()

	after.MarkDoneAndPromote(objectives, completed("b"), 5)
	ended := story.ObjectiveProgress{
		"a": {Status: story.ObjectiveSkipped, StartedAt: messageAt(0), EndedAt: messageAt(5)},
		"b": {Status: story.ObjectiveDone, EndedAt: messageAt(5)},
	}
	wantProgress(t, after, ended)

	after.MarkDoneAndPromote(objectives, completed("a", "b"), 6)
	wantProgress(t, after, ended)
	wantProgress(t, before, story.ObjectiveProgress{"a": currentSince(0), "b": waiting()})
}

func TestOnlyCurrentObjectivesCountNarrations(t *testing.T) {
	t.Parallel()
	objectives := objectivesNeeding(
		[]ident.ObjectiveKey{"a"}, []ident.ObjectiveKey{"b"}, []ident.ObjectiveKey{"c", "a"},
	)
	progress := story.StartingObjectives(objectives, nil)

	progress.CountNarration()

	if progress["a"].Narrations != 1 || progress["b"].Narrations != 1 || progress["c"].Narrations != 0 {
		t.Errorf("%s", describe(progress))
	}
}

// completed names Objectives that happened with no quote.
func completed(keys ...ident.ObjectiveKey) []story.CompletedObjective {
	out := make([]story.CompletedObjective, len(keys))
	for i, key := range keys {
		out[i] = story.CompletedObjective{Key: key}
	}
	return out
}

func TestADoneObjectiveKeepsTheFirstQuoteThatNamesIt(t *testing.T) {
	t.Parallel()
	progress := story.ObjectiveProgress{"a": {Status: story.ObjectiveCurrent}, "b": {Status: story.ObjectiveWaiting}}
	objectives := []world.Objective{{Key: "a"}, {Key: "b", Needs: []ident.ObjectiveKey{"a"}}}
	progress.MarkDoneAndPromote(objectives, []story.CompletedObjective{
		{Key: "b", Quote: "  She left.\n"}, {Key: "b", Quote: "a second quote"},
	}, 4)

	if got := progress["b"]; got.Status != story.ObjectiveDone || got.Quote != "She left." {
		t.Errorf("b = %+v, want done with its trimmed first quote", got)
	}
	// a is skipped because b needs it: it was not seen to happen, so it has no quote.
	if got := progress["a"]; got.Status != story.ObjectiveSkipped || got.Quote != "" {
		t.Errorf("a = %+v, want skipped with no quote", got)
	}
}
