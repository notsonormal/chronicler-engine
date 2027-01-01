package world_test

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type keys = []ident.ObjectiveKey

// storyWorld: mall, then park and plaza side by side, then dinner after both.
func storyWorld() *world.World {
	return &world.World{
		WorldMeta: world.WorldMeta{
			Map: world.Map{Regions: []world.Region{{ID: "town", Name: "The town", Rooms: []world.Room{{ID: "hall", Name: "Hall"}}}}},
			Scenarios: []world.Scenario{
				{ID: "first", Objectives: keys{"mall"}},
				{ID: "second_day", Objectives: keys{"park", "plaza"}, FiredTriggers: []ident.TriggerKey{"alarm", "bell"}},
				{ID: "free"},
			},
		},
		Objectives: []world.Objective{
			{Key: "mall", DoneBy: "alarm"},
			{Key: "park", Needs: keys{"mall"}},
			{Key: "plaza", Name: "The plaza", Needs: keys{"mall"}},
			{Key: "dinner", Needs: keys{"park", "plaza"}},
		},
		Triggers: []world.Trigger{
			{Key: "alarm", Objective: "mall", Narration: &world.TriggerNarration{Name: "The alarm", Direction: "Run."}},
			{Key: "hint", Objective: "plaza", Nudge: "Go to the plaza."},
			{Key: "bell"},
		},
		Lorebook: world.Lorebook{Entries: []world.LoreEntry{{Key: "map"}}},
	}
}

func needsOf(t *testing.T, w *world.World, key ident.ObjectiveKey) keys {
	t.Helper()
	o, ok := w.Objective(key)
	if !ok {
		t.Fatalf("no Objective %q in %+v", key, w.Objectives)
	}
	return o.Needs
}

func wantKeys(t *testing.T, what string, got, want keys) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func startsWith(w *world.World, scenario ident.ScenarioID) keys {
	for _, s := range w.Scenarios {
		if s.ID == scenario {
			return s.Objectives
		}
	}
	return nil
}

func TestAnObjectiveAfterAnotherTakesOverWhatWaitedForIt(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	key, changes, err := w.AddObjective(" The gallery ", "t1", world.ObjectiveSpot{After: "plaza"})
	if err != nil {
		t.Fatal(err)
	}

	added, _ := w.Objective(key)
	if key != "the_gallery_t1" || added.Name != "The gallery" || w.Objectives[3].Key != key {
		t.Errorf("key %q, name %q, order %+v", key, added.Name, w.Objectives)
	}
	wantKeys(t, "the new one needs", added.Needs, keys{"plaza"})
	wantKeys(t, "dinner needs", needsOf(t, w, "dinner"), keys{"park", key})
	wantKeys(t, "changed needs", changes.Needs, keys{"dinner"})
}

func TestAnObjectiveBesideAnotherStartsWithItAndHoldsNothingUp(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	key, changes, err := w.AddObjective("The harbour", "t1", world.ObjectiveSpot{Beside: "plaza"})
	if err != nil {
		t.Fatal(err)
	}

	wantKeys(t, "the new one needs", needsOf(t, w, key), keys{"mall"})
	wantKeys(t, "dinner needs", needsOf(t, w, "dinner"), keys{"park", "plaza"})
	wantKeys(t, "the second day starts with", startsWith(w, "second_day"), keys{"park", "plaza", key})
	if len(changes.Needs) != 0 || !slices.Equal(changes.Scenarios, []ident.ScenarioID{"second_day"}) {
		t.Errorf("changes %+v", changes)
	}
}

// The list of a Scenario that starts at the beginning of the story names each first Objective, so
// the new one must join it. A Scenario that names none starts them all.
func TestAnObjectiveOpenFromTheStartJoinsTheScenariosThatStartThere(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	key, changes, err := w.AddObjective("Find a job", "t1", world.ObjectiveSpot{})
	if err != nil {
		t.Fatal(err)
	}

	wantKeys(t, "the first Scenario starts with", startsWith(w, "first"), keys{"mall", key})
	wantKeys(t, "the second day starts with", startsWith(w, "second_day"), keys{"park", "plaza"})
	wantKeys(t, "the free Scenario starts with", startsWith(w, "free"), nil)
	if !slices.Equal(changes.Scenarios, []ident.ScenarioID{"first"}) {
		t.Errorf("changes %+v", changes)
	}
}

func TestTheKeyOfAnObjectiveComesFromItsNameAndItsTag(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	for _, c := range []struct{ name, key string }{
		{"Monika's house!", "monikas_house_t1"},
		{"3rd day, 2nd try", "objective_3rd_day_2nd_try_t1"},
		{"夜", "objective_t1"},
		{strings.Repeat("ab", 40), strings.Repeat("ab", 24) + "_t1"},
	} {
		key, _, err := w.AddObjective(c.name, "t1", world.ObjectiveSpot{})
		if err != nil || string(key) != c.key || !world.IsValidCardKey(string(key)) {
			t.Errorf("%q: got %q, %v; want %q", c.name, key, err, c.key)
		}
	}
	if _, _, err := w.AddObjective("Monikas house", "t1", world.ObjectiveSpot{}); err == nil {
		t.Error("two Objectives have one key")
	}
}

func TestDeletingAnObjectiveClosesTheGapThatItLeaves(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	changes, err := w.DeleteObjective("plaza")
	if err != nil {
		t.Fatal(err)
	}

	wantKeys(t, "dinner needs", needsOf(t, w, "dinner"), keys{"park"})
	wantKeys(t, "the second day starts with", startsWith(w, "second_day"), keys{"park"})
	if len(w.Triggers) != 2 || len(changes.Triggers) != 1 || changes.Triggers[0].Key != "hint" {
		t.Errorf("Triggers %+v, changes %+v", w.Triggers, changes)
	}
}

// An empty list would start the Scenario at the beginning of the story.
func TestAScenarioWhoseOnlyObjectiveIsDeletedStartsWithWhatCameNext(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	if _, err := w.DeleteObjective("mall"); err != nil {
		t.Fatal(err)
	}
	wantKeys(t, "the first Scenario starts with", startsWith(w, "first"), keys{"park", "plaza"})
	if fired := w.Scenarios[1].FiredTriggers; !slices.Equal(fired, []ident.TriggerKey{"bell"}) {
		t.Errorf("fired Triggers %v", fired)
	}

	w = storyWorld()
	w.Scenarios[1].Objectives = keys{"dinner"}
	if _, err := w.DeleteObjective("dinner"); err != nil {
		t.Fatal(err)
	}
	wantKeys(t, "with nothing after it, a Scenario starts with", startsWith(w, "second_day"), keys{"park", "plaza"})

	w = storyWorld()
	w.Scenarios[1].Objectives = keys{"park"}
	if _, err := w.DeleteObjective("park"); err != nil {
		t.Fatal(err)
	}
	wantKeys(t, "when what came next also waits for another, a Scenario starts with", startsWith(w, "second_day"), keys{"plaza"})
}

func TestAScenarioThatLosesOneOfItsObjectivesGoesOnWithWhatThatOneLedTo(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	w.Objectives = append(w.Objectives, world.Objective{Key: "picnic", Needs: keys{"park"}})

	if _, err := w.DeleteObjective("park"); err != nil {
		t.Fatal(err)
	}
	wantKeys(t, "the second day starts with", startsWith(w, "second_day"), keys{"plaza", "picnic"})
}

func TestATriggerThatEndsAnObjectiveIsNotDeleted(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	if _, err := w.DeleteTrigger("alarm"); err == nil || !strings.Contains(err.Error(), "“Mall”") || len(w.Triggers) != 3 {
		t.Errorf("got %v, left %+v", err, w.Triggers)
	}
	if _, err := w.DeleteTrigger("bell"); err != nil || len(w.Triggers) != 2 {
		t.Errorf("got %v, left %+v", err, w.Triggers)
	}
}

func TestAnObjectiveWhoseTriggerEndsAnotherIsNotDeleted(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	w.Objectives[1].DoneBy = "alarm"
	before := w.Clone()

	_, err := w.DeleteObjective("mall")

	if err == nil || !strings.Contains(err.Error(), "“Mall”") || !strings.Contains(err.Error(), "“Park”") || !strings.Contains(err.Error(), "“The alarm”") {
		t.Errorf("got %v", err)
	}
	if !reflect.DeepEqual(w.Clone(), before) {
		t.Error("the refused delete changed the World")
	}
}

func ptr[T any](v T) *T { return &v }

func TestEditingAnObjectiveChangesOnlyTheNamedFields(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	_, err := w.EditObjective("mall", world.ObjectiveEdit{
		Name: ptr(" The mall "), Place: ptr("hall"), AddMaterial: "map",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := world.Objective{Key: "mall", Name: "The mall", DoneBy: "alarm", Place: "hall", Material: []ident.LoreKey{"map"}}
	if !reflect.DeepEqual(w.Objectives[0], want) {
		t.Errorf("got %+v", w.Objectives[0])
	}

	if _, err := w.EditObjective("mall", world.ObjectiveEdit{DoneWhen: ptr("The player left.")}); err != nil {
		t.Fatal(err)
	}
	if o := w.Objectives[0]; o.DoneBy != "" || o.DoneWhen != "The player left." {
		t.Errorf("an Objective must have one ending, got %+v", o)
	}
	if _, err := w.EditObjective("mall", world.ObjectiveEdit{DoneBy: ptr(ident.TriggerKey("alarm"))}); err != nil {
		t.Fatal(err)
	}
	if o := w.Objectives[0]; o.DoneBy != "alarm" || o.DoneWhen != "The player left." {
		t.Errorf("the text of the old ending must stay for the author, got %+v", o)
	}
}

func TestAnObjectiveThatNowWaitsLeavesTheScenariosThatAlsoStartWithWhatItWaitsFor(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	key, _, err := w.AddObjective("Find a job", "t1", world.ObjectiveSpot{})
	if err != nil {
		t.Fatal(err)
	}

	changes, err := w.EditObjective(key, world.ObjectiveEdit{AddNeed: "mall"})
	if err != nil {
		t.Fatal(err)
	}

	wantKeys(t, "the first Scenario starts with", startsWith(w, "first"), keys{"mall"})
	if !slices.Equal(changes.Scenarios, []ident.ScenarioID{"first"}) {
		t.Errorf("changes %+v", changes)
	}
}

func TestARefusedEditOfAnObjectiveSaysWhyAndChangesNothing(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		key  ident.ObjectiveKey
		edit world.ObjectiveEdit
		says string
	}{
		{"empty name", "mall", world.ObjectiveEdit{Name: ptr("  ")}, "cannot be empty"},
		{"itself", "mall", world.ObjectiveEdit{AddNeed: "mall"}, "“Mall” cannot wait for itself"},
		{"circle", "mall", world.ObjectiveEdit{AddNeed: "dinner"}, "“Mall” cannot wait for “Dinner”, because “Dinner” already waits for “Mall”"},
		{"unknown need", "mall", world.ObjectiveEdit{AddNeed: "gone"}, "'gone'"},
		{"unknown place", "mall", world.ObjectiveEdit{Place: ptr("gone")}, "'gone'"},
		{"unknown lore", "mall", world.ObjectiveEdit{AddMaterial: "gone"}, "'gone'"},
		{"unknown Trigger", "mall", world.ObjectiveEdit{DoneBy: ptr(ident.TriggerKey("gone"))}, "'gone'"},
		{"nudge as ending", "mall", world.ObjectiveEdit{DoneBy: ptr(ident.TriggerKey("hint"))}, "is a Nudge"},
		{"ending of another", "park", world.ObjectiveEdit{DoneBy: ptr(ident.TriggerKey("alarm"))}, "belongs to another Objective"},
		{"unknown Objective", "gone", world.ObjectiveEdit{Name: ptr("x")}, "no longer exists"},
	} {
		w := storyWorld()
		before := w.Clone()
		_, err := w.EditObjective(c.key, c.edit)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v", c.name, err)
		}
		if !reflect.DeepEqual(w.Clone(), before) {
			t.Errorf("%s: the World changed", c.name)
		}
	}
	for _, spot := range []world.ObjectiveSpot{{After: "gone"}, {Beside: "gone"}} {
		if _, _, err := storyWorld().AddObjective("New", "t1", spot); !errors.Is(err, errtext.ErrNotFound) {
			t.Errorf("%+v: got %v", spot, err)
		}
	}
	if _, _, err := storyWorld().AddObjective(" ", "t1", world.ObjectiveSpot{}); err == nil {
		t.Error("an Objective without a name was added")
	}
	if _, err := storyWorld().DeleteObjective("gone"); !errors.Is(err, errtext.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

// brokenLink names something in the World that points at nothing, or needs that go in a circle.
func brokenLink(w *world.World) string {
	seen := map[ident.ObjectiveKey]bool{}
	for _, o := range w.Objectives {
		if seen[o.Key] || !world.IsValidCardKey(string(o.Key)) {
			return "key " + string(o.Key)
		}
		seen[o.Key] = true
		if world.ObjectiveNeeds(w.Objectives, o.Key)[o.Key] {
			return "circle at " + string(o.Key)
		}
		if o.DoneBy != "" && !slices.ContainsFunc(w.Triggers, func(tr world.Trigger) bool { return tr.Key == o.DoneBy }) {
			return string(o.Key) + " ends by " + string(o.DoneBy)
		}
	}
	for _, o := range w.Objectives {
		for _, need := range o.Needs {
			if !seen[need] {
				return string(o.Key) + " needs " + string(need)
			}
		}
	}
	for _, tr := range w.Triggers {
		if tr.Objective != "" && !seen[tr.Objective] {
			return "Trigger " + string(tr.Key) + " names " + string(tr.Objective)
		}
	}
	for _, s := range w.Scenarios {
		for _, key := range s.Objectives {
			if !seen[key] {
				return "Scenario " + string(s.ID) + " names " + string(key)
			}
		}
	}
	return ""
}

func TestPropertyEditsOfTheStoryLeaveNoBrokenLinkAndKeepTheOrder(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		w := storyWorld()
		for step := range rapid.IntRange(1, 12).Draw(rt, "steps") {
			pick := func(label string) ident.ObjectiveKey {
				if len(w.Objectives) == 0 {
					return ""
				}
				return rapid.SampledFrom(w.Objectives).Draw(rt, label).Key
			}
			before := w.Clone()
			var err error
			gone := ident.ObjectiveKey("")
			reordered := false
			switch rapid.IntRange(0, 4).Draw(rt, "edit") {
			case 0:
				_, _, err = w.AddObjective("Step", strconv.Itoa(step), world.ObjectiveSpot{After: pick("after")})
			case 1:
				_, _, err = w.AddObjective("Step", strconv.Itoa(step), world.ObjectiveSpot{Beside: pick("beside")})
			case 2:
				_, _, err = w.AddObjective("Step", strconv.Itoa(step), world.ObjectiveSpot{})
			case 3:
				reordered = true
				_, err = w.EditObjective(pick("waits"), world.ObjectiveEdit{AddNeed: pick("need"), RemoveNeed: pick("other need")})
			case 4:
				gone = pick("gone")
				_, err = w.DeleteObjective(gone)
			}
			if err != nil {
				if !reflect.DeepEqual(w.Clone(), before) {
					rt.Fatalf("a refused edit (%v) changed the World", err)
				}
				continue
			}
			if broken := brokenLink(w); broken != "" {
				rt.Fatalf("broken link: %s in %+v", broken, w)
			}
			for _, o := range before.Objectives {
				if reordered || o.Key == gone {
					continue
				}
				now := world.ObjectiveNeeds(w.Objectives, o.Key)
				for need := range world.ObjectiveNeeds(before.Objectives, o.Key) {
					if need != gone && !now[need] {
						rt.Fatalf("%s no longer comes after %s", o.Key, need)
					}
				}
			}
		}
	})
}
