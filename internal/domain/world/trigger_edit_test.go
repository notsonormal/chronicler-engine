package world_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

var cast = []world.Character{{ID: "ann"}, {ID: "bo"}}

func triggerOf(t *testing.T, w *world.World, key ident.TriggerKey) world.Trigger {
	t.Helper()
	i := slices.IndexFunc(w.Triggers, func(tr world.Trigger) bool { return tr.Key == key })
	if i < 0 {
		t.Fatalf("no Trigger %q in %+v", key, w.Triggers)
	}
	return w.Triggers[i]
}

func editTrigger(t *testing.T, w *world.World, key ident.TriggerKey, edit world.TriggerEdit) world.Trigger {
	t.Helper()
	if err := w.EditTrigger(key, edit, cast); err != nil {
		t.Fatal(err)
	}
	return triggerOf(t, w, key)
}

// wantRefused checks that a refused edit leaves the World as it was.
func wantRefused(t *testing.T, what string, w *world.World, change func() error) {
	t.Helper()
	before := *w
	before.Triggers = slices.Clone(w.Triggers)
	if err := change(); err == nil {
		t.Errorf("%s: not refused", what)
	}
	if !reflect.DeepEqual(*w, before) {
		t.Errorf("%s: the World changed: %+v", what, w.Triggers)
	}
}

func TestANewEventOrNudgeGetsItsKeyFromItsNameAndATag(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	event, err := w.AddTrigger(world.NewTrigger{Kind: world.TriggerEvent, Name: " The Guard's call ", Text: " He shouts. ", Objective: "park"}, "t1")
	if err != nil {
		t.Fatal(err)
	}
	nudge, err := w.AddTrigger(world.NewTrigger{Kind: world.TriggerNudge, Name: "!!!", Text: "It rains."}, "t2")
	if err != nil {
		t.Fatal(err)
	}

	if event != "the_guards_call_t1" || nudge != "trigger_t2" {
		t.Fatalf("keys = %q, %q", event, nudge)
	}
	got := triggerOf(t, w, event)
	if got.Name != "" || got.Narration.Name != "The Guard's call" || got.Narration.Direction != "He shouts." || got.Objective != "park" {
		t.Errorf("event = %+v %+v", got, got.Narration)
	}
	got = triggerOf(t, w, nudge)
	if got.Name != "!!!" || got.Nudge != "It rains." || got.Narration != nil || got.Objective != "" || got.DisplayName() != "!!!" {
		t.Errorf("nudge = %+v", got)
	}
	for what, draft := range map[string]world.NewTrigger{
		"no kind":           {Name: "A", Text: "B"},
		"no name":           {Kind: world.TriggerNudge, Text: "B"},
		"no text":           {Kind: world.TriggerEvent, Name: "A", Text: " "},
		"missing Objective": {Kind: world.TriggerEvent, Name: "A", Text: "B", Objective: "gone"},
	} {
		wantRefused(t, what, w, func() error { _, err := w.AddTrigger(draft, "t3"); return err })
	}
	for kind, want := range map[world.TriggerKind]string{
		world.TriggerNudge: "The World already has a Nudge 'trigger_t2'.",
		world.TriggerEvent: "The World already has an Event 'trigger_t2'.",
	} {
		taken := func() error {
			_, err := w.AddTrigger(world.NewTrigger{Kind: kind, Name: "trigger", Text: "B"}, "t2")
			return err
		}
		wantRefused(t, "a key that is taken", w, taken)
		if err := taken(); err == nil || err.Error() != want {
			t.Errorf("a key that is taken = %v, want %q", err, want)
		}
	}
}

func TestAnEditChangesOnlyTheFieldsThatItNames(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	got := editTrigger(t, w, "alarm", world.TriggerEdit{Name: new(" The siren "), After: new(3), Place: new("hall"), Repeat: new(true),
		Meeting: &world.MeetingCondition{Character: "ann", Operator: world.OperatorGte, Count: 2}})
	want := world.Trigger{Key: "alarm", Objective: "mall", Narration: &world.TriggerNarration{Name: "The siren", Direction: "Run."}, RoomID: "hall", Repeat: true,
		After: new(3), CharacterID: "ann", Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("event = %+v", got)
	}

	got = editTrigger(t, w, "alarm", world.TriggerEdit{Place: new("town"), Text: new("It wails."), Objective: new(ident.ObjectiveKey("mall"))})
	want.RoomID, want.RegionID, want.Narration = "", "town", &world.TriggerNarration{Name: "The siren", Direction: "It wails."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("a Region takes the place of a Room: %+v", got)
	}

	got = editTrigger(t, w, "alarm", world.TriggerEdit{After: new(0), Place: new(""), Meeting: &world.MeetingCondition{}, Repeat: new(false)})
	want = world.Trigger{Key: "alarm", Objective: "mall", Narration: want.Narration}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("conditions taken away: %+v", got)
	}

	got = editTrigger(t, w, "hint", world.TriggerEdit{Name: new("Hint"), Text: new("Try the plaza."), Every: new(4), Objective: new(ident.ObjectiveKey(""))})
	if got.Name != "Hint" || got.Nudge != "Try the plaza." || got.Every == nil || *got.Every != 4 || got.Objective != "" || got.Narration != nil {
		t.Fatalf("nudge = %+v", got)
	}
	if got = editTrigger(t, w, "hint", world.TriggerEdit{Every: new(0), Name: new("")}); got.Every != nil || got.Name != "" || got.DisplayName() != "Hint" {
		t.Fatalf("nudge shown once, without a name = %+v", got)
	}
}

func TestLoreAndCharactersComeAndGoOneAtATime(t *testing.T) {
	t.Parallel()
	w := storyWorld()

	editTrigger(t, w, "bell", world.TriggerEdit{AddLore: "map"})
	editTrigger(t, w, "bell", world.TriggerEdit{AddCharacter: "ann"})
	got := editTrigger(t, w, "bell", world.TriggerEdit{AddCharacter: "bo", AddLore: "map"})
	if !slices.Equal(got.Loads.Lore, []ident.LoreKey{"map"}) || !slices.Equal(got.Loads.Characters, []ident.CharacterID{"ann", "bo"}) {
		t.Fatalf("loads = %+v", got.Loads)
	}
	got = editTrigger(t, w, "bell", world.TriggerEdit{RemoveCharacter: "ann", RemoveLore: "map"})
	if len(got.Loads.Lore) != 0 || !slices.Equal(got.Loads.Characters, []ident.CharacterID{"bo"}) {
		t.Fatalf("loads = %+v", got.Loads)
	}
}

func TestTheLastLoadOfATriggerThatOnlyBringsInLoreCannotBeRemoved(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	editTrigger(t, w, "bell", world.TriggerEdit{AddLore: "map"})
	editTrigger(t, w, "bell", world.TriggerEdit{AddCharacter: "ann"})
	editTrigger(t, w, "bell", world.TriggerEdit{RemoveLore: "map"})

	remove := func() error { return w.EditTrigger("bell", world.TriggerEdit{RemoveCharacter: "ann"}, cast) }
	wantRefused(t, "the last load", w, remove)
	if err := remove(); err == nil || !strings.Contains(err.Error(), "Delete it instead") {
		t.Errorf("removing the last load = %v", err)
	}
	editTrigger(t, w, "bell", world.TriggerEdit{RemoveCharacter: "ann", AddLore: "map"})
	// An Event keeps its scene, so its last load can go.
	editTrigger(t, w, "alarm", world.TriggerEdit{AddLore: "map"})
	editTrigger(t, w, "alarm", world.TriggerEdit{RemoveLore: "map"})
}

func TestAnEditThatWouldBreakTheStoryIsRefused(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	edits := map[string]struct {
		key  ident.TriggerKey
		edit world.TriggerEdit
	}{
		"a Character without a count": {"bell", world.TriggerEdit{Meeting: &world.MeetingCondition{Character: "ann"}}},
		"a count without a Character": {"bell", world.TriggerEdit{Meeting: &world.MeetingCondition{Operator: world.OperatorEq, Count: 1}}},
		"a missing Character":         {"bell", world.TriggerEdit{Meeting: &world.MeetingCondition{Character: "cy", Operator: world.OperatorEq}}},
		"a missing place":             {"bell", world.TriggerEdit{Place: new("moon")}},
		"a missing Objective":         {"bell", world.TriggerEdit{Objective: new(ident.ObjectiveKey("gone"))}},
		"a missing lore entry":        {"bell", world.TriggerEdit{AddLore: "gone"}},
		"a missing loaded Character":  {"bell", world.TriggerEdit{AddCharacter: "cy"}},
		"a count below 0":             {"bell", world.TriggerEdit{After: new(-1)}},
		"every on an Event":           {"alarm", world.TriggerEdit{Every: new(2)}},
		"a name on lore only":         {"bell", world.TriggerEdit{Name: new("Bell")}},
		"a text on lore only":         {"bell", world.TriggerEdit{Text: new("Ring.")}},
		"an Event without a name":     {"alarm", world.TriggerEdit{Name: new(" ")}},
		"a Nudge without a text":      {"hint", world.TriggerEdit{Text: new(" ")}},
		"a bad field after a good one": {"hint", world.TriggerEdit{Name: new("Kept out"),
			Meeting: &world.MeetingCondition{Character: "ann", Operator: world.OperatorLt}}},
	}
	for what, e := range edits {
		wantRefused(t, what, w, func() error { return w.EditTrigger(e.key, e.edit, cast) })
	}
	err := w.EditTrigger("gone", world.TriggerEdit{}, cast)
	if !errors.Is(err, errtext.ErrNotFound) {
		t.Errorf("edit of a missing Trigger = %v", err)
	}
}

func TestTheRepeatOfANudgeTurnsItsCountOnAndOff(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	every := func() *int {
		i := slices.IndexFunc(w.Triggers, func(t world.Trigger) bool { return t.Key == "hint" })
		return w.Triggers[i].Every
	}
	editTrigger(t, w, "hint", world.TriggerEdit{Repeat: new(false)})
	if every() != nil {
		t.Fatalf("Every = %d, want none", *every())
	}
	editTrigger(t, w, "hint", world.TriggerEdit{Repeat: new(true)})
	editTrigger(t, w, "hint", world.TriggerEdit{Every: new(4)})
	editTrigger(t, w, "hint", world.TriggerEdit{Repeat: new(true)})
	if got := every(); got == nil || *got != 4 {
		t.Fatalf("Every = %v, want the count that it had", got)
	}
}

func TestAnEventThatEndsAnObjectiveCannotLeaveItOrBecomeANudge(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	w.Objectives[0].Name = "The mall"

	for what, change := range map[string]func() error{
		"leave": func() error {
			return w.EditTrigger("alarm", world.TriggerEdit{Objective: new(ident.ObjectiveKey("park"))}, cast)
		},
		"loose": func() error {
			return w.EditTrigger("alarm", world.TriggerEdit{Objective: new(ident.ObjectiveKey(""))}, cast)
		},
		"switch": func() error { return w.SwitchTrigger("alarm", world.TriggerNudge) },
	} {
		wantRefused(t, what, w, change)
		if err := change(); err != nil {
			for _, want := range []string{"ends the Objective “The mall”", "Give “The mall” another ending first"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%s: %q does not say %q", what, err, want)
				}
			}
		}
	}
}

func TestASwitchKeepsTheNameTheTextAndTheConditions(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	w.Triggers[2] = world.Trigger{Key: "bell", Narration: &world.TriggerNarration{Name: "Bell", Direction: "Ring."},
		Objective: "park", After: new(2), RoomID: "hall", CharacterID: "ann", Repeat: true,
		Requirement: &world.TriggerRequirement{Operator: world.OperatorLte, Threshold: 2},
		Loads:       world.TriggerLoads{Lore: []ident.LoreKey{"map"}}}
	event := w.Triggers[2]

	if err := w.SwitchTrigger("bell", world.TriggerNudge); err != nil {
		t.Fatal(err)
	}
	want := event
	want.Name, want.Nudge, want.Narration, want.Repeat = "Bell", "Ring.", nil, false
	if got := triggerOf(t, w, "bell"); !reflect.DeepEqual(got, want) {
		t.Fatalf("nudge = %+v", got)
	}

	editTrigger(t, w, "bell", world.TriggerEdit{Every: new(3)})
	if err := w.SwitchTrigger("bell", world.TriggerEvent); err != nil {
		t.Fatal(err)
	}
	want = event
	want.Repeat = false
	if got := triggerOf(t, w, "bell"); !reflect.DeepEqual(got, want) {
		t.Fatalf("event again = %+v", got)
	}

	if err := w.SwitchTrigger("hint", world.TriggerEvent); err != nil {
		t.Fatal(err)
	}
	if got := triggerOf(t, w, "hint"); got.Narration.Name != "Hint" {
		t.Errorf("a Nudge without a name takes the words of its key: %+v", got.Narration)
	}
	w.Triggers = append(w.Triggers, world.Trigger{Key: "quiet", Loads: world.TriggerLoads{Lore: []ident.LoreKey{"map"}}})
	wantRefused(t, "lore only", w, func() error { return w.SwitchTrigger("quiet", world.TriggerNudge) })
}

func TestAMoveSortsOnlyTheTriggersOfOneObjective(t *testing.T) {
	t.Parallel()
	event := func(key ident.TriggerKey, objective ident.ObjectiveKey) world.Trigger {
		return world.Trigger{Key: key, Objective: objective, Narration: &world.TriggerNarration{Name: "N", Direction: "D"}}
	}
	w := &world.World{Triggers: []world.Trigger{
		event("a1", "a"), event("loose1", ""), {Key: "a_note", Objective: "a", Nudge: "n"}, event("a2", "a"), event("loose2", ""),
	}}
	order := func() (keys []ident.TriggerKey) {
		for _, tr := range w.Triggers {
			keys = append(keys, tr.Key)
		}
		return keys
	}

	if err := w.MoveTrigger("a2", world.MoveUp); err != nil {
		t.Fatal(err)
	}
	if err := w.MoveTrigger("loose1", world.MoveDown); err != nil {
		t.Fatal(err)
	}
	want := []ident.TriggerKey{"a2", "loose2", "a_note", "a1", "loose1"}
	if got := order(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	for what, change := range map[string]func() error{
		"first of its Objective": func() error { return w.MoveTrigger("a2", world.MoveUp) },
		"last without one":       func() error { return w.MoveTrigger("loose1", world.MoveDown) },
		"the only Nudge":         func() error { return w.MoveTrigger("a_note", world.MoveDown) },
		"no direction":           func() error { return w.MoveTrigger("a1", 0) },
		"a missing Trigger":      func() error { return w.MoveTrigger("gone", world.MoveUp) },
	} {
		wantRefused(t, what, w, change)
	}
}

func TestADeletedTriggerIsNoLongerFiredInAScenario(t *testing.T) {
	t.Parallel()
	w := storyWorld()
	if _, err := w.DeleteTrigger("bell"); err != nil {
		t.Fatal(err)
	}
	if got := w.Scenarios[1].FiredTriggers; !slices.Equal(got, []ident.TriggerKey{"alarm"}) || len(w.Triggers) != 2 {
		t.Fatalf("fired = %v, triggers = %+v", got, w.Triggers)
	}
	wantRefused(t, "an Event that ends an Objective", w, func() error {
		_, err := w.DeleteTrigger("alarm")
		return err
	})
}

func TestAnEditKeepsTheNamesOfWhatIsGone(t *testing.T) {
	t.Parallel()
	gone := world.Trigger{Key: "old", Objective: "gone", RoomID: "moon", CharacterID: "cy",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGt, Threshold: 2}, Narration: &world.TriggerNarration{Name: "Old", Direction: "D"},
		Loads: world.TriggerLoads{Characters: []ident.CharacterID{"cy"}, Lore: []ident.LoreKey{"burnt"}}}
	w := storyWorld()
	w.Triggers = append(w.Triggers, gone)

	got := editTrigger(t, w, "old", world.TriggerEdit{Name: new("Older"), Place: new("moon"), Objective: new(ident.ObjectiveKey("gone")),
		Meeting: &world.MeetingCondition{Character: "cy", Operator: world.OperatorGt, Count: 2}})
	want := gone
	want.Narration = &world.TriggerNarration{Name: "Older", Direction: "D"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("trigger = %+v", got)
	}
}
