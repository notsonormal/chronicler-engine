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
