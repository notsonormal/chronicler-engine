package scenarios_test

import (
	"context"
	"html"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/games.md] SCENARIO: 1
func TestACreateWithAWorldAndAPersonaAnswersNothingAndMakesTheNewGameActive(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	before := a.Game
	rec := a.Post("/games", harness.CreateForm(t, a, "tower", "amy"))
	if rec.Code != 200 || rec.Body.Len() != 0 || rec.Header().Get("HX-Refresh") != "" || rec.Header().Get("X-Revision") == "" {
		t.Fatalf("%d %q %v", rec.Code, rec.Body, rec.Header())
	}
	id := activeGame(t, a)
	if id == before {
		t.Fatal("the old Game is still active")
	}
	rows := rowsOf(t, a, id)
	if len(rows) != 1 || !story.IsNarrationKind(rows[0].Kind) || rows[0].Text != "You stand on the roof." {
		t.Fatalf("%+v", rows)
	}
	if log := a.Screen("story-log"); !strings.Contains(log, "You stand on the roof.") {
		t.Fatal(log)
	}
	if rec := a.Get("/screen?parts=header"); rec.Header().Get("X-Game") != id.String() {
		t.Fatalf("X-Game %q, active %s", rec.Header().Get("X-Game"), id)
	}
}

// [docs/specs/games.md] SCENARIO: 2
func TestACreateWithAnUnknownWorldKeyAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := harness.CreateForm(t, a, "tower", "amy")
	form.Set("world_key", "no_such_world")
	rec := a.Post("/games", form)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "World not found") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(a.GameNames()) != 1 {
		t.Fatalf("a Game was made: %v", a.GameNames())
	}
}

// [docs/specs/games.md] SCENARIO: 3
func TestACreateWithAnUnknownPersonaKeyAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := harness.CreateForm(t, a, "tower", "amy")
	form.Set("persona_key", "no_such_persona")
	rec := a.Post("/games", form)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Persona not found") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(a.GameNames()) != 1 {
		t.Fatalf("a Game was made: %v", a.GameNames())
	}
}

// [docs/specs/games.md] SCENARIO: 5
func TestACreateWithABlankDisplayNameGetsTheNameGeneratedFromTheStableName(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := harness.CreateForm(t, a, "tower", "amy")
	form.Set("display_name", "   ")
	if rec := a.Post("/games", form); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	game, err := a.Store.Game(context.Background(), activeGame(t, a))
	if err != nil {
		t.Fatal(err)
	}
	// The app already holds a Game of the same World and day, so this is the second.
	if game.Name != "The Tower_2026-05-17_2" || game.DisplayName != story.DefaultDisplayName(game.Name) ||
		game.DisplayName != "The Tower — 17 May 2026 (2)" {
		t.Fatalf("%q / %q", game.Name, game.DisplayName)
	}
	if !strings.Contains(a.Screen("header"), game.DisplayName) {
		t.Fatal("the header does not show the Display name")
	}
}

// [docs/specs/games.md] SCENARIO: 7
func TestACreateWithIncompleteSettingsOrARejectedValueAnswers400AndMakesNoGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	full := func(edit func(url.Values)) url.Values {
		form := harness.CreateForm(t, a, "tower", "amy")
		edit(form)
		return form
	}
	for _, tc := range []struct {
		name string
		form url.Values
		want string
	}{
		{"no Game setting", url.Values{"world_key": {"tower"}, "persona_key": {"amy"}}, "The Game settings are incomplete"},
		{"no tense", full(func(f url.Values) { f.Del("narrative_tense") }), "The Game settings are incomplete"},
		{"only the options flag", url.Values{"world_key": {"tower"}, "persona_key": {"amy"}, "options_always_on": {"true"}}, "The Game settings are incomplete"},
		{"an unknown mode", full(func(f url.Values) { f.Set("narrator_mode", "no_such_mode") }), "no_such_mode"},
		{"an unknown preset", full(func(f url.Values) { f.Set("system_preset_id", "no_such_preset") }), "Preset not found"},
	} {
		rec := a.Post("/games", tc.form)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
	}
	if id := activeGame(t, a); id != a.Game {
		t.Errorf("the active Game changed to %s", id)
	}
	if len(a.GameNames()) != 1 {
		t.Errorf("a Game was made: %v", a.GameNames())
	}
}

// [docs/specs/games.md] SCENARIO: 8
func TestAnEmptyCreateFormAnswers400AndMakesNoGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Post("/games", url.Values{})
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "The Game settings are incomplete") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if id := activeGame(t, a); id != a.Game || len(a.GameNames()) != 1 {
		t.Fatalf("active %s, Games %v", id, a.GameNames())
	}
}

func twoScenarioWorld(defaultID string) world.World {
	w := harness.NewWorld("duo", "Duo", "novel")
	w.Scenarios = []world.Scenario{
		{ID: "first", Name: "First", StartingRoomID: "start", Text: "First opening for {{user}}."},
		{ID: "second", Name: "Second", StartingRoomID: "start", Text: "Second opening for {{user}}."},
	}
	w.DefaultScenarioID = ident.ScenarioID(defaultID)
	return w
}

// [docs/specs/games.md] SCENARIO: 10
func TestANewGameOpensOnTheFirstScenarioWhenTheWorldNamesNoDefault(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{twoScenarioWorld("")}, []world.Persona{harness.NewPersona("julian", "Julian", "")}))
	rec := a.Post("/games", harness.CreateForm(t, a, "duo", "julian"))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rows := rowsOf(t, a, activeGame(t, a))
	if len(rows) != 1 || rows[0].SwipeCount != 2 || rows[0].ActiveSwipeIndex != 0 || rows[0].Text != "First opening for Julian." {
		t.Fatalf("%+v", rows)
	}
}

// [docs/specs/games.md] SCENARIO: 9
func TestANewGameOpensOnTheWorldsDefaultScenarioWithOneSwipeForEachScenario(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{twoScenarioWorld("second")}, []world.Persona{harness.NewPersona("julian", "Julian", "")}))
	if rec := a.Post("/games", harness.CreateForm(t, a, "duo", "julian")); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rows := rowsOf(t, a, activeGame(t, a))
	if len(rows) != 1 || rows[0].SwipeCount != 2 || rows[0].ActiveSwipeIndex != 1 || rows[0].Text != "Second opening for Julian." {
		t.Fatalf("%+v", rows)
	}
}

// [docs/specs/games.md] SCENARIO: 50
func TestAPersonaOfAnotherWorldIsRefusedWhileAFreePersonaPlaysInAnyWorld(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{harness.NewWorld("a", "World A", "novel"), harness.NewWorld("b", "World B", "novel")},
		[]world.Persona{harness.NewPersona("pa", "Ada", "a"), harness.NewPersona("pb", "Bea", "b"), harness.NewPersona("pf", "Free Fay", "")}))
	a.StartGame("a", "pa", nil)
	before := a.Game
	rec := a.Post("/games", harness.CreateForm(t, a, "b", "pa"))
	body := html.UnescapeString(rec.Body.String())
	if rec.Code != 400 || !strings.Contains(body, "Ada") || !strings.Contains(body, "cannot play in 'World B'") {
		t.Fatalf("%d %s", rec.Code, body)
	}
	if id := activeGame(t, a); id != before {
		t.Fatalf("the active Game changed to %s", id)
	}
	games := len(a.GameNames())
	if rec := a.Post("/games", harness.CreateForm(t, a, "b", "pf")); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	game, err := a.Store.Game(context.Background(), activeGame(t, a))
	if err != nil {
		t.Fatal(err)
	}
	if game.WorldKey != "b" || game.PersonaKey != "pf" || len(a.GameNames()) != games+1 {
		t.Fatalf("%+v, Games %v", game, a.GameNames())
	}
}

// [docs/specs/games.md] SCENARIO: 56
func TestScenarioStartPremiseRendersForModelsAndStaysOutOfStoryLog(t *testing.T) {
	t.Parallel()
	w := harness.NewWorld("prem", "Premise World", "novel")
	w.Lorebook = world.Lorebook{
		Entries: []world.LoreEntry{
			{Key: "vault", Name: "Vault", Text: "Hidden beneath the floor.", Mode: world.LoadKeyed, Keys: []string{"vault"}},
		},
	}
	w.Scenarios = []world.Scenario{{
		ID:             "s1",
		Name:           "Start",
		StartingRoomID: "start",
		Text:           "You enter the quiet hall.",
		StartPremise:   "{{user}} already knows about the vault.",
		Characters:     []ident.CharacterID{},
	}}
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{w},
		[]world.Persona{harness.NewPersona("julian", "Julian", "")},
	))
	if rec := a.Post("/games", harness.CreateForm(t, a, "prem", "julian")); rec.Code != 200 {
		t.Fatalf("POST /games: %d %s", rec.Code, rec.Body)
	}
	a.Game = activeGame(t, a)
	storyLog := a.Screen("story-log")
	if !strings.Contains(storyLog, "You enter the quiet hall.") || strings.Contains(storyLog, "already knows about the vault") || strings.Contains(storyLog, "<StartPremise>") {
		t.Fatalf("story-log leaked StartPremise:\n%s", storyLog)
	}
	a.Act("look")
	a.Done()
	reqs := a.RequestTexts("narration")
	if len(reqs) != 1 {
		t.Fatalf("the Action made %d narrator calls, want 1", len(reqs))
	}
	_, loaded, _ := strings.Cut(reqs[0], "<LoadedLore>")
	loaded, _, _ = strings.Cut(loaded, "</LoadedLore>")
	if !strings.Contains(reqs[0], "<StartPremise>\nHow things stood when the story began. The player does not see this note.\nJulian already knows about the vault.\n</StartPremise>") ||
		!strings.Contains(loaded, "--- Vault ---\nHidden beneath the floor.") {
		t.Fatalf("narrator prompt missing rendered StartPremise or keyed lore:\n%v", reqs)
	}
}
