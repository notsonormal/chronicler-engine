package scenarios_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

const storyScreen = "/screen?parts=worlds&worlds_selection=world:keep:"

func needs(keys ...ident.ObjectiveKey) []ident.ObjectiveKey { return keys }

func appWithStory(t *testing.T, objectives []world.Objective, triggers ...world.Trigger) *harness.App {
	t.Helper()
	w, characters, personas := triggerSeedWorld()
	w.Objectives, w.Triggers = objectives, triggers
	w.Lorebook.Entries = []world.LoreEntry{{Key: "old_song", Name: "The old song", Text: "La.", Mode: world.LoadKeyed}}
	return harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Characters, s.Personas = []world.World{w}, characters, personas
	}))
}

func written(key ident.ObjectiveKey, name string, need ...ident.ObjectiveKey) world.Objective {
	return world.Objective{Key: key, Name: name, Direction: name + " goes on.", DoneWhen: name + " has happened.", Needs: need}
}

func storyEvent(key ident.TriggerKey, name string, objective ident.ObjectiveKey) world.Trigger {
	return world.Trigger{Key: key, Objective: objective, Narration: &world.TriggerNarration{Name: name, Direction: "It happens."}}
}

func exportWorldShipped(t *testing.T, a *harness.App, key ident.WorldKey) ports.Shipped {
	t.Helper()
	rec := a.Get("/worlds/" + string(key) + "/export")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /worlds/%s/export = %d: %s", key, rec.Code, rec.Body)
	}
	dir := t.TempDir()
	unpackWorldZipToDir(t, rec.Body.Bytes(), dir)
	loaded, err := datafiles.LoadShipped(os.DirFS(dir))
	if err != nil {
		t.Fatalf("LoadShipped(%s): %v", key, err)
	}
	if len(loaded.Worlds) != 1 {
		t.Fatalf("exported worlds = %d, want 1", len(loaded.Worlds))
	}
	return loaded
}

func keepWorld(t *testing.T, a *harness.App) world.World {
	t.Helper()
	return exportWorldShipped(t, a, "keep").Worlds[0]
}

func keepChar(t *testing.T, a *harness.App, id ident.CharacterID) world.Character {
	t.Helper()
	for _, ch := range exportWorldShipped(t, a, "keep").Characters {
		if ch.ID == id {
			return ch
		}
	}
	t.Fatalf("keep export has no Character %q", id)
	return world.Character{}
}

func keepPersona(t *testing.T, a *harness.App, key ident.PersonaKey) world.Persona {
	t.Helper()
	for _, p := range exportWorldShipped(t, a, "keep").Personas {
		if p.Key == key {
			return p
		}
	}
	t.Fatalf("keep export has no Persona %q", key)
	return world.Persona{}
}

func keepObjective(t *testing.T, a *harness.App, key ident.ObjectiveKey) world.Objective {
	t.Helper()
	o, ok := keepWorld(t, a).Objective(key)
	if !ok {
		t.Fatalf("the World has no Objective %q", key)
	}
	return o
}

func added(t *testing.T, a *harness.App, name string) ident.ObjectiveKey {
	t.Helper()
	objectives := keepWorld(t, a).Objectives
	i := slices.IndexFunc(objectives, func(o world.Objective) bool { return o.Name == name })
	if i < 0 {
		t.Fatalf("the World has no Objective %q", name)
	}
	return objectives[i].Key
}

func inOrder(t *testing.T, body string, texts ...string) {
	t.Helper()
	at := 0
	for _, text := range texts {
		next := strings.Index(body[at:], text)
		if next < 0 {
			t.Fatalf("missing %q after the texts before it in %s", text, body)
		}
		at += next + len(text)
	}
}

func assertRefused(t *testing.T, a *harness.App, uri string, form url.Values, want string) {
	t.Helper()
	before := keepWorld(t, a)
	rec := a.Post(uri, form)
	lines := errorLines(t, rec.Body.String())
	if rec.Code != http.StatusBadRequest || len(lines) == 0 || !strings.HasPrefix(lines[0], want) {
		t.Errorf("POST %s %v = %d %q, want a 400 that starts with %q", uri, form, rec.Code, lines, want)
	}
	if !reflect.DeepEqual(keepWorld(t, a), before) {
		t.Errorf("POST %s %v was refused and changed the World", uri, form)
	}
}

func mustPost(t *testing.T, a *harness.App, uri string, form url.Values) (note string, header http.Header) {
	t.Helper()
	rec := a.Post(uri, form)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST %s = %d %s", uri, rec.Code, rec.Body)
	}
	return rec.Body.String(), rec.Header()
}

// [docs/specs/story_editor.md] SCENARIO: 1
func TestTheStoryEditorListsAndDrawsTheObjectives(t *testing.T) {
	t.Parallel()
	a := appWithStory(t, []world.Objective{
		written("dinner", "Dinner", "park", "plaza"),
		written("mall", "The mall"),
		written("park", "The park", "mall"),
		{Key: "plaza", Name: "The plaza", Needs: needs("mall")},
	})
	body := getHTML(t, a, storyScreen+"story")
	list, rest, _ := strings.Cut(body, `class="story-picture"`)
	inOrder(t, list, "<b>The mall</b>", "Then, in any order", "<b>The park</b>", "<b>The plaza</b>", "needs its text and its ending",
		"Once “The park” and “The plaza” are over", "<b>Dinner</b>")
	picture, pane, _ := strings.Cut(rest, `class="story-pane"`)
	if boxes, lines := strings.Count(picture, `id="story-box-`), strings.Count(picture, `class="story-wire`); boxes != 4 || lines != 4 {
		t.Errorf("the picture holds %d boxes and %d lines, want 4 and 4", boxes, lines)
	}
	for _, wire := range regexp.MustCompile(`d="M\d+ (\d+)C[^"]* (\d+)"`).FindAllStringSubmatch(picture, -1) {
		from, _ := strconv.Atoi(wire[1])
		if to, _ := strconv.Atoi(wire[2]); from >= to {
			t.Errorf("the line %s goes up", wire[0])
		}
	}
	for _, later := range []string{"The park", "The plaza", "Dinner"} {
		if strings.Contains(pane, later) {
			t.Errorf("the pane says that a Game starts at %q", later)
		}
	}
	inOrder(t, pane, "Where a Game starts", "Intro", "The mall")
	contains(t, body, `data-story-undo disabled`)
}

// [docs/specs/story_editor.md] SCENARIO: 2
func TestTheFormOfAnObjectiveShowsItsFields(t *testing.T) {
	t.Parallel()
	park := written("park", "The park", "mall")
	park.Place, park.Material = "hall", []ident.LoreKey{"old_song"}
	after := 3
	nudge := world.Trigger{Key: "aria_hums", Objective: "park", Nudge: "Aria hums.", After: &after, Every: &after}
	song := storyEvent("the_song", "The song", "park")
	song.RegionID = "inner"
	a := appWithStory(t, []world.Objective{written("mall", "The mall"), park, written("dinner", "Dinner", "park"), written("storm", "The storm")}, song, nudge)

	_, pane, _ := strings.Cut(getHTML(t, a, storyScreen+"objective:park"), `class="story-pane"`)
	contains(t, pane, `value="The park"`, "The park goes on.</textarea>", "The park has happened.</textarea>",
		`<option value="hall" selected>Great Hall</option>`, "Anywhere in Inner Keep",
		`name="remove_need" value="mall"`, `<option value="storm">The storm</option>`,
		`name="remove_material" value="old_song"`,
		`<option value="the_song">With the Event “The song”</option>`,
		"Event · In Inner Keep", "It happens.", "Nudge · After 3 Narrations, then every 3 Narrations", "<p>Aria hums.</p>",
		"A model reads the story after each Narration and judges this.")
	for _, wrong := range []string{`<option value="aria_hums">`, `<option value="dinner">`, `<option value="park">`} {
		if strings.Contains(pane, wrong) {
			t.Errorf("the form offers %s", wrong)
		}
	}
	contains(t, getHTML(t, a, storyScreen+"objective:gone"), "Where a Game starts")
}

// [docs/specs/story_editor.md] SCENARIO: 3
func TestANewObjectiveGoesWhereThePersonPutsIt(t *testing.T) {
	t.Parallel()
	a := appWithStory(t, []world.Objective{written("mall", "The mall"), written("dinner", "Dinner", "mall")})
	contains(t, getHTML(t, a, "/fragment/worlds/keep/objectives/new?objective=mall"),
		"After “The mall”", "“Dinner” then waits for it.", "Alongside “The mall”", "Open from the start", "required")

	note, header := mustPost(t, a, "/worlds/keep/objectives", url.Values{"name": {"The arcade"}, "where": {"after"}, "objective": {"mall"}})
	arcade := added(t, a, "The arcade")
	if note != "“The arcade” is added. “Dinner” now waits for it." || header.Get("X-Chronicler-World-Selection") != "world:keep:objective:"+string(arcade) {
		t.Errorf("note %q, header %v", note, header)
	}
	mustPost(t, a, "/worlds/keep/objectives", url.Values{"name": {"The rooftop"}, "where": {"beside"}, "objective": {string(arcade)}})
	mustPost(t, a, "/worlds/keep/objectives", url.Values{"name": {"The storm"}, "where": {"start"}, "objective": {"mall"}})
	for key, want := range map[ident.ObjectiveKey][]ident.ObjectiveKey{
		arcade: needs("mall"), "dinner": needs(arcade), added(t, a, "The rooftop"): needs("mall"), added(t, a, "The storm"): {},
	} {
		if got := keepObjective(t, a, key).Needs; !slices.Equal(got, want) {
			t.Errorf("%s needs %v, want %v", key, got, want)
		}
	}
	for _, form := range []url.Values{
		{"name": {" "}, "where": {"start"}}, {"name": {"Lost"}}, {"name": {"Lost"}, "where": {"after"}},
	} {
		assertRefused(t, a, "/worlds/keep/objectives", form, "The Objective ")
	}
	gone := url.Values{"name": {"Lost"}, "where": {"after"}, "objective": {"gone"}}
	if rec := a.Post("/worlds/keep/objectives", gone); rec.Code != http.StatusNotFound || len(keepWorld(t, a).Objectives) != 5 {
		t.Errorf("a new Objective after a missing one = %d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/story_editor.md] SCENARIO: 4
func TestAFieldOfAnObjectiveSavesAlone(t *testing.T) {
	t.Parallel()
	park := world.Objective{Key: "park", Name: "The park", Direction: "Birds.", DoneBy: "the_song", Place: "hall", Needs: needs("mall")}
	a := appWithStory(t, []world.Objective{written("mall", "The mall"), written("attic", "The attic"), park, written("dinner", "Dinner", "park")}, storyEvent("the_song", "The song", "park"))
	const uri = "/worlds/keep/objectives/park"

	want := keepObjective(t, a, "park")
	for _, step := range []struct {
		form   url.Values
		change func()
	}{
		{url.Values{"direction": {"Rain."}}, func() { want.Direction = "Rain." }},
		{url.Values{"done_when": {"It is dry."}}, func() { want.DoneWhen, want.DoneBy = "It is dry.", "" }},
		{url.Values{"add_need": {"attic"}}, func() { want.Needs = needs("mall", "attic") }},
		{url.Values{"remove_need": {"mall"}}, func() { want.Needs = needs("attic") }},
		{url.Values{"add_material": {"old_song"}}, func() { want.Material = []ident.LoreKey{"old_song"} }},
		{url.Values{"place": {""}}, func() { want.Place = "" }},
	} {
		mustPost(t, a, uri, step.form)
		step.change()
		if got := keepObjective(t, a, "park"); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("after %v: %+v, want %+v", step.form, got, want)
		}
	}
	note, _ := mustPost(t, a, uri, url.Values{"done_by": {"the_song"}, "add_need": {"mall"}})
	if want := "“The park” now waits for “The attic” and “The mall”."; note != want {
		t.Errorf("note %q, want %q", note, want)
	}
	if got := keepObjective(t, a, "park"); got.DoneBy != "the_song" || got.DoneWhen != "It is dry." {
		t.Errorf("the text of the old ending must stay: %+v", got)
	}
	for _, form := range []url.Values{
		{"name": {""}}, {"add_need": {"dinner"}}, {"place": {"moon"}}, {"done_by": {"gone"}},
	} {
		assertRefused(t, a, uri, form, `The Objective "The park" was not saved: `)
	}
}

// [docs/specs/story_editor.md] SCENARIO: 5
func TestDeletingAnObjectiveClosesTheGap(t *testing.T) {
	t.Parallel()
	dinner := written("dinner", "Dinner", "park")
	dinner.DoneWhen, dinner.DoneBy = "", "the_bell"
	a := appWithStory(t, []world.Objective{written("mall", "The mall"), written("park", "The park", "mall"), dinner},
		storyEvent("the_song", "The song", "park"), storyEvent("the_bell", "The bell", "mall"))
	if err := a.Store.UpdateWorld(context.Background(), "keep", storetest.OnWorld(func(w *world.World) error {
		w.Scenarios[0].Objectives = []ident.ObjectiveKey{"park"}
		return nil
	})); err != nil {
		t.Fatal(err)
	}

	note, _ := mustPost(t, a, "/worlds/keep/objectives/park/delete", nil)
	if want := "“The park” is deleted, and so is “The song”. “Dinner” now waits for “The mall”. The Scenario “Intro” now starts with “Dinner”."; note != want {
		t.Errorf("note %q, want %q", note, want)
	}
	w := keepWorld(t, a)
	if len(w.Objectives) != 2 || len(w.Triggers) != 1 {
		t.Errorf("left: %v %v", w.Objectives, w.Triggers)
	}
	assertRefused(t, a, "/worlds/keep/objectives/mall/delete", nil, `The Objective "The mall" was not deleted: `)
	rec := a.Post("/worlds/keep/objectives/mall/delete", nil)
	contains(t, rec.Body.String(), "Dinner")
}

// [docs/specs/story_editor.md] SCENARIO: 6
func TestUndoTakesBackTheLastEditOfTheWorld(t *testing.T) {
	t.Parallel()
	a := appWithStory(t, []world.Objective{written("mall", "The mall"), written("park", "The park", "mall")})
	before := keepWorld(t, a)
	mustPost(t, a, "/worlds/keep/objectives/park", url.Values{"name": {"The lake"}})
	mustPost(t, a, "/worlds/keep/objectives/mall/delete", nil)
	for _, want := range []string{"Undone: “The mall” is back.", "Undone: “The park” is as it was."} {
		if note, _ := mustPost(t, a, "/worlds/keep/undo", nil); note != want {
			t.Errorf("note %q, want %q", note, want)
		}
	}
	if got := keepWorld(t, a); !reflect.DeepEqual(got, before) {
		t.Errorf("after two undos: %+v, want %+v", got, before)
	}
	assertRefused(t, a, "/worlds/keep/undo", nil, "The last change was not undone: There is nothing to undo.")
}

// [docs/specs/story_editor.md] SCENARIO: 8
func TestUndoTakesBackAnEditThatWasMadeBeforeARestart(t *testing.T) {
	t.Parallel()
	a := appWithStory(t, []world.Objective{written("mall", "The mall")})
	before := keepWorld(t, a)
	mustPost(t, a, "/worlds/keep/objectives/mall", url.Values{"name": {"The lake"}})
	a.Restart()
	if note, _ := mustPost(t, a, "/worlds/keep/undo", nil); note != "Undone: “The mall” is as it was." {
		t.Errorf("note %q", note)
	}
	if got := keepWorld(t, a); !reflect.DeepEqual(got, before) {
		t.Errorf("after the undo: %+v, want %+v", got, before)
	}
}

// [docs/specs/story_editor.md] SCENARIO: 7
func TestARunningGamePlaysTheEditedStory(t *testing.T) {
	t.Parallel()
	a := harness.New(t, objectiveSeed(storyObjectives(), nil))
	const newDirection = "Hail breaks the first window."
	mustPost(t, a, "/worlds/tower/objectives/arrive", url.Values{"direction": {newDirection}})
	_, header := mustPost(t, a, "/worlds/tower/objectives", url.Values{"name": {"The cellar"}, "where": {"after"}, "objective": {"arrive"}})
	cellar := strings.TrimPrefix(header.Get("X-Chronicler-World-Selection"), "world:tower:objective:")

	a.Model.Queue("quantifier", objReport()).Queue("narration", mock.Reply{Text: "You look around."})
	a.Run("look")
	calls := reqsOfKind(a, "narration")
	if len(calls) != 1 {
		t.Fatalf("got %d Narration calls, want 1", len(calls))
	}
	contains(t, reqUserPrompt(calls[0]), objBlockOf(newDirection))
	assertObjectives(t, readObjDebug(t, a), "arrive current 1", cellar+" waiting", "leave waiting", "end waiting")
}

// [docs/specs/story_editor.md] SCENARIO: 9
func TestUndoTakesBackAnEditOfACharacterAndOfAWorldPersona(t *testing.T) {
	t.Parallel()
	a := appWithCards(t)
	for uri, form := range map[string]map[string]string{
		"/worlds/keep/characters/aria": {"name": "Ada", "relationships_json": "[]"},
		"/worlds/keep/personas/hero":   {"name": "Hera"},
	} {
		if rec := postMultipart(t, a, uri, form); rec.Code != http.StatusOK {
			t.Fatalf("POST %s = %d %s", uri, rec.Code, rec.Body)
		}
	}
	for range 2 {
		note, _ := mustPost(t, a, "/worlds/keep/undo", nil)
		contains(t, note, "Undone: ")
	}
	if got := keepChar(t, a, "aria").Name; got != "Aria" {
		t.Errorf("the Character is %q", got)
	}
	if got := keepPersona(t, a, "hero").Name; got != "Hero" {
		t.Errorf("the Persona is %q", got)
	}
}

// [docs/specs/story_editor.md] SCENARIO: 10
func TestUndoBringsBackADeletedCharacterThatCameWithChronicler(t *testing.T) {
	t.Parallel()
	a := appWithCards(t)
	before := keepChar(t, a, "aria")
	mustPost(t, a, "/worlds/keep/characters/aria/delete", url.Values{"name": {"Aria"}})
	note, _ := mustPost(t, a, "/worlds/keep/undo", nil)
	contains(t, note, "Undone: ")
	if got := keepChar(t, a, "aria"); !reflect.DeepEqual(got, before) {
		t.Errorf("the Character is %+v, want %+v", got, before)
	}
}

// [docs/specs/story_editor.md] SCENARIO: 11
func TestUndoIsRefusedForAPersonaThatAGameUses(t *testing.T) {
	t.Parallel()
	a := appWithCards(t)
	if rec := postMultipart(t, a, "/worlds/keep/personas", map[string]string{"key": "guest", "name": "Guest"}); rec.Code != http.StatusOK {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	if rec := a.Post("/games", harness.CreateForm(t, a, "keep", "guest")); rec.Code != http.StatusOK {
		t.Fatalf("create Game = %d %s", rec.Code, rec.Body)
	}
	rec := a.Post("/worlds/keep/undo", nil)
	if lines := errorLines(t, rec.Body.String()); rec.Code != http.StatusBadRequest || len(lines) == 0 ||
		!strings.Contains(lines[0], "Cannot delete Persona used by 1 Game") {
		t.Errorf("undo = %d %q, want a 400 that names the Game", rec.Code, lines)
	}
	if got := keepPersona(t, a, "guest").Name; got != "Guest" {
		t.Errorf("the Persona is %q", got)
	}
}

// appWithCards has the World "keep" with the Character "aria" and the World Persona "hero", as
// they come with Chronicler.
func appWithCards(t *testing.T) *harness.App {
	t.Helper()
	return harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{seedWorld("keep", "Keep", world.ModeNovel, world.PerspectiveThird)}
		s.Characters = []world.Character{makeChar("keep", "aria", "Aria")}
		s.Personas = []world.Persona{{Key: "hero", WorldKey: "keep", CardSheet: world.CardSheet{Name: "Hero"}}}
	}))
}
