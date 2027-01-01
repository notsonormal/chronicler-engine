package views_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestAScenarioWhoseFiredListAloneChangedIsNotSaidToStartWithOtherObjectives(t *testing.T) {
	t.Parallel()
	w := world.World{
		WorldMeta:  world.WorldMeta{Scenarios: []world.Scenario{{ID: "s", Name: "Dawn", FiredTriggers: []ident.TriggerKey{"bell"}}}},
		Objectives: []world.Objective{{Key: "wake", Name: "Wake"}, {Key: "leave", Name: "Leave"}},
		Triggers:   []world.Trigger{{Key: "bell", Objective: "leave", Name: "Bell"}},
	}
	gone, _ := w.Objective("leave")

	changes, err := w.DeleteObjective("leave")
	if err != nil {
		t.Fatal(err)
	}

	if got, want := views.DeletedNote(w, gone, changes), "“Leave” is deleted, and so is “Bell”."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
	changes.Starts = []ident.ScenarioID{"s"}
	if got, want := views.EditedNote(w, world.AlsoChanged{Starts: changes.Starts}), "The Scenario “Dawn” now starts with “Wake”."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
}

func TestAnEditThatDeletesATriggerSaysSo(t *testing.T) {
	t.Parallel()
	changes := world.AlsoChanged{Triggers: []world.Trigger{{Key: "door", Name: "Door"}}}

	if got, want := views.EditedNote(world.World{}, changes), "“Door” is deleted, because it did nothing any more."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
}
