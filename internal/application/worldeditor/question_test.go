package worldeditor

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestTheDeleteQuestionNamesTheScenarioThatLosesAnEventOfTheObjective(t *testing.T) {
	t.Parallel()
	w := world.World{
		WorldMeta:  world.WorldMeta{Scenarios: []world.Scenario{{ID: "s", Name: "Dawn", FiredTriggers: []ident.TriggerKey{"bell"}}}},
		Objectives: []world.Objective{{Key: "wake", Name: "Wake"}, {Key: "leave", Name: "Leave"}},
		Triggers:   []world.Trigger{{Key: "bell", Objective: "leave", Name: "Bell"}},
	}
	leave, _ := w.Objective("leave")

	got := objectiveDeleteQuestion(w, leave)

	if want := "The starting scenario “Dawn” will no longer name it."; !strings.Contains(got, want) {
		t.Errorf("question %q misses %q", got, want)
	}
	if strings.Count(got, "Bell") != 1 {
		t.Errorf("question %q names the Event twice", got)
	}
}

func TestTheNoteOfASwitchSaysThatTheRepeatIsGone(t *testing.T) {
	t.Parallel()
	before := world.Trigger{Key: "bell", Repeat: true, Narration: &world.TriggerNarration{Name: "Bell"}}

	got := EditedNote(world.World{}, world.AlsoChanged{Switched: &before})

	want := "“Bell” is now a Nudge: a hint that the narrator may use. Read its text again, because it was written as a scene. It no longer repeats."
	if got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
}
