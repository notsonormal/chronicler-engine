package worldeditor_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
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

	if got, want := worldeditor.DeletedObjectiveNote(w, gone, changes), "“Leave” is deleted, and so is “Bell”."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
	if got, want := worldeditor.EditedNote(w, world.AlsoChanged{Starts: []ident.ScenarioID{"s"}}), "The Scenario “Dawn” now starts with “Wake”."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
}

func TestAnEditThatDeletesATriggerSaysSo(t *testing.T) {
	t.Parallel()
	changes := world.AlsoChanged{Triggers: []world.Trigger{{Key: "door", Name: "Door"}}}

	if got, want := worldeditor.EditedNote(world.World{}, changes), "“Door” is deleted, because it did nothing any more."; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}
}

func TestTheNotesOfANewAndADeletedObjectiveNameWhatElseChanged(t *testing.T) {
	t.Parallel()
	w := world.World{
		WorldMeta:  world.WorldMeta{Scenarios: []world.Scenario{{ID: "sc", Name: "Opening", Objectives: []ident.ObjectiveKey{"a", "b"}}}},
		Objectives: []world.Objective{{Key: "a", Name: "Alpha"}, {Key: "b", Name: "Beta", Needs: []ident.ObjectiveKey{"a"}}},
	}
	added := worldeditor.AddedNote(w, "a", world.AlsoChanged{Needs: []ident.ObjectiveKey{"b"}, Starts: []ident.ScenarioID{"sc"}})
	for _, part := range []string{"“Alpha” is added.", "“Beta” now waits for it.", "“Opening” now starts with"} {
		if !strings.Contains(added, part) {
			t.Errorf("AddedNote %q misses %q", added, part)
		}
	}
	deleted := worldeditor.DeletedObjectiveNote(w, world.Objective{Key: "x", Name: "X"}, world.AlsoChanged{Needs: []ident.ObjectiveKey{"a"}})
	for _, part := range []string{"“X” is deleted.", "“Alpha” now waits for nothing."} {
		if !strings.Contains(deleted, part) {
			t.Errorf("DeletedObjectiveNote %q misses %q", deleted, part)
		}
	}
}

func TestTheDialogOfANewObjectiveSelectsOnlyThePlaceThatWasAskedFor(t *testing.T) {
	t.Parallel()
	w := world.World{Objectives: []world.Objective{
		{Key: "a", Name: "Alpha"},
		{Key: "b", Name: "Beta", Needs: []ident.ObjectiveKey{"a"}},
		{Key: "c", Name: "Gamma", Needs: []ident.ObjectiveKey{"a"}},
	}}
	selected := func(form worldeditor.NewObjective) (out []string) {
		for _, s := range form.Spots {
			if s.Selected {
				out = append(out, s.Value)
			}
		}
		return out
	}
	form := worldeditor.NewObjectiveForm(w, "a", "")
	if got := selected(form); len(got) != 0 {
		t.Errorf("selected %v, want none", got)
	}
	if want := "“Beta” and “Gamma” then wait for it."; !strings.Contains(form.Spots[0].Description, want) {
		t.Errorf("description %q misses %q", form.Spots[0].Description, want)
	}
	for _, spot := range []string{worldeditor.SpotAfter, worldeditor.SpotStart} {
		if got := selected(worldeditor.NewObjectiveForm(w, "a", spot)); len(got) != 1 || got[0] != spot {
			t.Errorf("asked for %q, selected %v", spot, got)
		}
	}
	if got := selected(worldeditor.NewObjectiveForm(world.World{}, "", "")); len(got) != 1 || got[0] != worldeditor.SpotStart {
		t.Errorf("without Objectives, selected %v", got)
	}
}

func TestTheEndingSwitchOfAnEventSaysHowTheObjectiveEndsNow(t *testing.T) {
	t.Parallel()
	w := world.World{
		Objectives: []world.Objective{{Key: "run", Name: "The run", DoneWhen: "They are out."}},
		Triggers:   []world.Trigger{{Key: "gate", Objective: "run", Name: "Gate"}},
	}
	for _, step := range []struct {
		ends bool
		want string
	}{
		{true, "“The run” now ends when this Event happens, and no longer when the AI judges it."},
		{false, "“The run” now ends when the AI judges it, and no longer when this Event happens."},
	} {
		changes, err := w.SetEnds("gate", step.ends)
		if err != nil {
			t.Fatal(err)
		}
		if got := worldeditor.EditedNote(w, changes); !strings.HasPrefix(got, step.want) {
			t.Errorf("note = %q, want %q", got, step.want)
		}
	}
}
