package scenarios_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// [docs/specs/objectives.md] SCENARIO: 19
func TestObjectivePageSavesEachFieldAndTakesALooseEvent(t *testing.T) {
	t.Parallel()
	a := appWithTriggerWorld(t, []world.Trigger{
		{Key: "bell", Narration: &world.TriggerNarration{Name: "The bell", Direction: "It tolls."}},
		{Key: "hint", Name: "A hint", Nudge: "Look up."},
	}, false)
	add := func(name, where, reference string) string {
		form := url.Values{"name": {name}, "where": {where}, "objective": {reference}, "screen": {"edit"}}
		rec := a.Post("/worlds/keep/objectives", form)
		if rec.Code != 200 {
			t.Fatalf("add %s: %d %s", name, rec.Code, rec.Body)
		}
		address := rec.Header().Get("X-Chronicler-World-Address")
		_, key, found := strings.Cut(address, "/objective/")
		if !found {
			t.Fatalf("address = %q, want the page of the Objective", address)
		}
		return key
	}
	first := add("Wake", "start", "")
	add("Leave", "after", first)
	page := func() string { return getHTML(t, a, editURI("keep", "objective/"+first)) }
	save := func(name string, values ...string) {
		t.Helper()
		if rec := a.Post("/worlds/keep/objectives/"+first, url.Values{name: values}); rec.Code != 200 {
			t.Fatalf("save %s=%v: %d %s", name, values, rec.Code, rec.Body)
		}
	}
	stored := func() world.Objective {
		o, ok := storedWorld(t, a, "keep").Objective(ident.ObjectiveKey(first))
		if !ok {
			t.Fatal("no Objective")
		}
		return o
	}

	contains(t, page(), "Add an existing one", "The bell (Event)", "A hint (Nudge)", "The AI judges that this has happened", "Needed by")
	if strings.Contains(page(), "The Event “The bell” happens") {
		t.Fatal("an Event of no Objective is offered as the End condition")
	}
	save("name", "Wake up")
	save("direction", "The bell is silent.")
	save("done_when", "The player stands.")
	if o := stored(); o.Name != "Wake up" || o.Direction != "The bell is silent." || o.DoneWhen != "The player stands." ||
		o.DoneBy != "" || o.Place != "" || len(o.Needs)+len(o.Material)+len(o.Shows) != 0 {
		t.Fatalf("stored = %+v", o)
	}
	save("add_trigger", "bell")
	contains(t, page(), "Event · At once", "The Event “The bell” happens")
	save("done_by", "bell")
	if o := stored(); o.DoneBy != "bell" {
		t.Fatalf("stored = %+v", o)
	}
	if strings.Contains(page(), `name="done_when"`) {
		t.Fatal("the page still asks what has happened")
	}
	contains(t, page(), "The Event “The bell” is deleted too.", "“Leave” will then wait for nothing.")

	if rec := a.Post("/worlds/keep/objectives/"+first+"/delete", url.Values{}); rec.Code != 200 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	w := storedWorld(t, a, "keep")
	if _, there := w.Objective(ident.ObjectiveKey(first)); there || !slices.EqualFunc(w.Triggers, []string{"hint"}, func(tr world.Trigger, key string) bool { return string(tr.Key) == key }) {
		t.Fatalf("after delete: %+v %+v", w.Objectives, w.Triggers)
	}
}

// [docs/specs/objectives.md] SCENARIO: 20
func TestAnObjectiveWithoutAnEndingSaysSo(t *testing.T) {
	t.Parallel()
	a := appWithTriggerWorld(t, nil, false)
	add := func(name, doneWhen string) (ident.ObjectiveKey, string) {
		_, header := mustPost(t, a, "/worlds/keep/objectives",
			url.Values{"name": {name}, "done_when": {doneWhen}, "where": {"start"}, "screen": {"edit"}})
		_, key, _ := strings.Cut(header.Get("X-Chronicler-World-Address"), "/objective/")
		return ident.ObjectiveKey(key), getHTML(t, a, editURI("keep", "objective/"+key))
	}
	contains(t, getHTML(t, a, "/fragment/worlds/keep/objectives/new"), `name="done_when"`)

	open, page := add("Wake", "")
	contains(t, page, "This Objective has no ending", "Choose how it ends", `data-world-focus="objective-field-done-by"`,
		`frame-lacks">No ending yet<`)
	contains(t, getHTML(t, a, "/screen?parts=worlds&world_address=world/keep/lines/objective/"+string(open)),
		"No ending, no Direction", "This Objective has no ending")

	closed, page := add("Leave", "The door is shut.")
	if o := keepObjective(t, a, closed); o.DoneWhen != "The door is shut." {
		t.Fatalf("DoneWhen = %q", o.DoneWhen)
	}
	if strings.Contains(page, "This Objective has no ending") || strings.Contains(page, "Choose how it ends") {
		t.Fatal("an Objective with an ending is said to have none")
	}
}

// [docs/specs/objectives.md] SCENARIO: 21
func TestWhatCanNeverComeIsFlagged(t *testing.T) {
	t.Parallel()
	a := appWithStory(t, []world.Objective{
		written("dinner", "Dinner", "mall"),
		written("mall", "The mall", "dinner"),
		written("park", "The park"),
		written("plaza", "The plaza", "park"),
	},
		storyEvent("song", "The song", "dinner"),
		storyEvent("bells", "The bells", "plaza"),
		world.Trigger{Key: "rain", Repeat: true, Narration: &world.TriggerNarration{Name: "The rain", Direction: "It rains."}},
		storyEvent("fair", "The fair", "park"),
	)
	part := func(address string) string { return getHTML(t, a, editURI("keep", address)) }
	contains(t, part("objective/dinner"), "This Objective never starts: the Objectives that it waits for need each other in a circle.",
		`frame-lacks">Never starts<`)
	contains(t, part("trigger/song"), "never fires: the Objective “Dinner” never starts.")
	contains(t, part("trigger/bells"), "As soon as “The plaza” starts.")
	contains(t, part("trigger/fair"), "“The rain” repeats and stands before this Event")
	picture, _, _ := strings.Cut(getHTML(t, a, storyScreen), `class="lines-drawer"`)
	contains(t, picture, "Never starts")
	if lines := strings.Count(picture, `class="story-wire`); lines != 2*3 {
		t.Errorf("%d lines, want the three needs for each size of box", lines)
	}
	question := part("objective/park")
	contains(t, question, "Delete the Objective “The park”?")
}
