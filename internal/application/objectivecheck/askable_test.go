package objectivecheck

import (
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func words(key ident.ObjectiveKey, needs ...ident.ObjectiveKey) world.Objective {
	return world.Objective{Key: key, DoneWhen: "it happened", Needs: needs}
}

func TestAskableAsksWhatTheStoryCanShow(t *testing.T) {
	t.Parallel()
	at := func(status story.ObjectiveStatus) story.ObjectiveState { return story.ObjectiveState{Status: status} }
	current, waiting := at(story.ObjectiveCurrent), at(story.ObjectiveWaiting)
	byTrigger := world.Objective{Key: "knock", DoneWhen: "it happened", DoneBy: "knock_done"}
	cases := []struct {
		name       string
		objectives []world.Objective
		progress   story.ObjectiveProgress
		want       []ident.ObjectiveKey
	}{
		{
			name:       "each current one with a done_when, in World order",
			objectives: []world.Objective{words("b"), words("a"), {Key: "silent", DoneWhen: "  "}},
			progress:   story.ObjectiveProgress{"a": current, "b": current, "silent": current},
			want:       []ident.ObjectiveKey{"b", "a"},
		},
		{
			name:       "none that a Trigger ends",
			objectives: []world.Objective{byTrigger},
			progress:   story.ObjectiveProgress{"knock": current},
		},
		{
			name:       "none that has ended",
			objectives: []world.Objective{words("done"), words("skipped")},
			progress:   story.ObjectiveProgress{"done": at(story.ObjectiveDone), "skipped": at(story.ObjectiveSkipped)},
		},
		{
			name:       "a waiting one whose needs are asked or have ended",
			objectives: []world.Objective{words("a"), words("b", "a", "old"), words("old"), words("c", "b")},
			progress: story.ObjectiveProgress{
				"a": current, "b": waiting, "old": at(story.ObjectiveSkipped), "c": waiting,
			},
			want: []ident.ObjectiveKey{"a", "b"},
		},
		{
			name:       "no waiting one whose need a Trigger ends",
			objectives: []world.Objective{byTrigger, words("after", "knock")},
			progress:   story.ObjectiveProgress{"knock": current, "after": waiting},
		},
		{
			name:       "a waiting one whose need a Trigger has ended",
			objectives: []world.Objective{byTrigger, words("after", "knock")},
			progress:   story.ObjectiveProgress{"knock": at(story.ObjectiveDone), "after": waiting},
			want:       []ident.ObjectiveKey{"after"},
		},
		{
			name:       "no waiting one without needs or with an unknown need",
			objectives: []world.Objective{words("alone"), words("lost", "nothing")},
			progress:   story.ObjectiveProgress{"alone": waiting, "lost": waiting},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var got []ident.ObjectiveKey
			for _, o := range Askable(tc.objectives, tc.progress) {
				got = append(got, o.Key)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("Askable = %v, want %v", got, tc.want)
			}
		})
	}
}
