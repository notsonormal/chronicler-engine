package scenarios_test

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// presetsOf is the preset bundle of a Narrator Mode as ModePresets names it.
func presetsOf(mode string) settings.ModePresetBundle {
	id := func(kind preset.Type) ident.PresetID { return ident.PresetID(harness.PresetID(kind, mode)) }
	return settings.ModePresetBundle{System: id(preset.System), Quantifier: id(preset.Quantifier), ObjectiveCheck: id(preset.ObjectiveCheck), Impersonate: id(preset.Impersonate), Options: id(preset.Options)}
}

// [docs/specs/games.md] SCENARIO: 36
func TestTheNewGameFormStartsFromTheGameSettingsOfTheFirstWorldNotOfTheActiveGame(t *testing.T) {
	t.Parallel()
	w := harness.NewWorld("test", "test", "novel")
	w.Perspective, w.Tense, w.OptionsAlwaysOn = "second", "present", true
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue([]world.World{w}, []world.Persona{harness.NewPersona("test_player", "Tess", "")}))
	a.StartGame("test", "test_player", &story.GameSettings{
		NarratorMode: "interactive_fiction", Perspective: "third", Tense: "past",
		Presets: presetsOf("interactive_fiction"),
	})
	form := openForm(t, a)
	contains(t, form, `<div class="game-settings-form" data-dialog-form>`, `<h2 id="edit-dialog-title">New Game</h2>`,
		`hx-post="/games"`, `data-error-slot="game-settings"`, "Start New Game", `data-close-dialog>Cancel</button>`)
	name := regexp.MustCompile(`<input [^>]*name="display_name"[^>]*>`).FindString(form)
	if name == "" || strings.Contains(name, "required") || strings.Contains(name, "value=") {
		t.Errorf("the Display name field: %q", name)
	}
	if got := texts(optionsOf(t, form, "world_key")); !slices.Equal(got, []string{"test"}) {
		t.Errorf("Worlds %v", got)
	}
	if got := texts(optionsOf(t, form, "persona_key")); !slices.Equal(got, []string{"Tess"}) {
		t.Errorf("Personas %v", got)
	}
	for field, want := range map[string]string{
		"narrator_mode": "novel", "narrative_perspective": "second", "narrative_tense": "present",
		"system_preset_id": harness.PresetID(preset.System, "novel"), "quantifier_preset_id": harness.PresetID(preset.Quantifier, "novel"),
		"impersonate_preset_id": harness.PresetID(preset.Impersonate, "novel"), "options_preset_id": harness.PresetID(preset.Options, "novel"),
		"objective_check_preset_id": harness.PresetID(preset.ObjectiveCheck, "novel"),
	} {
		if got := selected(t, form, field).Value; got != want {
			t.Errorf("%s selected %q, want %q", field, got, want)
		}
	}
	if !regexp.MustCompile(`<input [^>]*name="options_always_on"[^>]*checked`).MatchString(form) {
		t.Error("the options checkbox is not checked")
	}
	if strings.Contains(form, "interactive_fiction\" selected") {
		t.Error("the Game's own Mode leaked into the form")
	}
}

func worldsNamed(modes map[string]string, names ...string) []world.World {
	var out []world.World
	for _, name := range names {
		out = append(out, harness.NewWorld(strings.ToLower(strings.Fields(name)[0]), name, modes[name]))
	}
	return out
}

// [docs/specs/games.md] SCENARIO: 40
func TestTheNewGameFormListsTheWorldOfTheActiveGameFirstAndTheOthersByName(t *testing.T) {
	t.Parallel()
	worlds := worldsNamed(map[string]string{"Zulu World": "novel", "alpha World": "novel", "Mid World": "interactive_fiction"},
		"Zulu World", "alpha World", "Mid World")
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(worlds, []world.Persona{harness.NewPersona("p", "Pat", "")}))
	a.StartGame("mid", "p", nil)
	form := openForm(t, a)
	if got := texts(optionsOf(t, form, "world_key")); !slices.Equal(got, []string{"Mid World", "alpha World", "Zulu World"}) {
		t.Errorf("Worlds %v", got)
	}
	if got := selected(t, form, "world_key"); got.Text != "Mid World" {
		t.Errorf("World selected %+v", got)
	}
	if got := selected(t, form, "narrator_mode").Value; got != "interactive_fiction" {
		t.Errorf("Mode selected %q", got)
	}
}

// [docs/specs/games.md] SCENARIO: 41
func TestTheNewGameFormListsTheWorldsByNameWhenNoGameIsActive(t *testing.T) {
	t.Parallel()
	worlds := worldsNamed(nil, "Zulu World", "Mid World", "alpha World")
	for i := range worlds {
		worlds[i].NarratorMode = "novel"
	}
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(worlds, []world.Persona{harness.NewPersona("p", "Pat", "")}))
	if _, ok := a.Games.Initial(context.Background()); ok {
		t.Fatal("a Game is active")
	}
	if got := texts(optionsOf(t, openForm(t, a), "world_key")); !slices.Equal(got, []string{"alpha World", "Mid World", "Zulu World"}) {
		t.Errorf("Worlds %v", got)
	}
}

// [docs/specs/games.md] SCENARIO: 42
func TestTheNewGameFormListsThePersonasByName(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{harness.NewWorld("w", "W", "novel")},
		[]world.Persona{harness.NewPersona("p1", "Mid Persona", ""), harness.NewPersona("p2", "Zulu Persona", ""), harness.NewPersona("p3", "alpha Persona", "")}))
	if got := texts(optionsOf(t, openForm(t, a), "persona_key")); !slices.Equal(got, []string{"alpha Persona", "Mid Persona", "Zulu Persona"}) {
		t.Errorf("Personas %v", got)
	}
}

// [docs/specs/games.md] SCENARIO: 43
func TestAWorldOptionOfTheNewGameFormShowsTheWorldsNameAlone(t *testing.T) {
	t.Parallel()
	w := harness.NewWorld("long", "Long World", "novel")
	w.Description = "The first long sentence. The second long sentence. The third long sentence."
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue([]world.World{w}, []world.Persona{harness.NewPersona("p", "Pat", "")}))
	form := openForm(t, a)
	options := optionsOf(t, form, "world_key")
	if len(options) != 1 || options[0].Text != "Long World" {
		t.Fatalf("%+v", options)
	}
	for _, title := range regexp.MustCompile(`title="([^"]*)"`).FindAllStringSubmatch(form, -1) {
		if strings.Contains(title[1], "sentence") {
			t.Errorf("a tooltip holds the description: %q", title[1])
		}
	}
}

// [docs/specs/games.md] SCENARIO: 51
func TestTheNewGameFormListsTheChosenWorldsPersonasFirstHidesOthersAndListsFreePersonasSecond(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{harness.NewWorld("a", "World A", "novel"), harness.NewWorld("b", "World B", "novel")},
		[]world.Persona{
			harness.NewPersona("zara", "Zara", "a"), harness.NewPersona("ada", "Ada", "a"), harness.NewPersona("bea", "Beatrice", "b"),
			harness.NewPersona("quinn", "Quinn", ""), harness.NewPersona("adam", "Adam", ""),
		}))
	a.StartGame("a", "ada", nil)
	form := openForm(t, a)
	body := selectBody(t, form, "persona_key")
	groups := regexp.MustCompile(`<optgroup label="([^"]*)"[^>]*>(.*?)</optgroup>`).FindAllStringSubmatch(body, -1)
	if len(groups) != 2 || groups[0][1] != "World Personas" || groups[1][1] != "Free Personas" {
		t.Fatalf("groups %q", groups)
	}
	world, free := parseOptions(groups[0][2]), parseOptions(groups[1][2])
	if !slices.Equal(texts(world), []string{"Ada", "Zara", "Beatrice"}) || world[0].Hidden || world[1].Hidden || !world[2].Hidden ||
		!slices.Equal(world[0].Worlds, []string{"a"}) || !slices.Equal(world[1].Worlds, []string{"a"}) || !slices.Equal(world[2].Worlds, []string{"b"}) {
		t.Errorf("World Personas %+v", world)
	}
	if !slices.Equal(texts(free), []string{"Adam", "Quinn"}) || free[0].Hidden || free[1].Hidden ||
		!slices.Equal(free[0].Worlds, []string{"a", "b"}) || !slices.Equal(free[1].Worlds, []string{"a", "b"}) {
		t.Errorf("Free Personas %+v", free)
	}
	if got := selected(t, form, "persona_key"); got.Text != "Ada" {
		t.Errorf("selected %+v", got)
	}
	contains(t, form, `id="game-settings-persona-description">About Ada.</p>`)
}

// [docs/specs/games.md] SCENARIO: 52
func TestTheNewGameFormShowsTheEmptyStateAndDisablesStartWhenTheChosenWorldOffersNoPersona(t *testing.T) {
	t.Parallel()
	// With no active Game, World A sorts first alphabetically and has no matching Persona.
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{harness.NewWorld("a", "World A", "novel"), harness.NewWorld("b", "World B", "novel")},
		[]world.Persona{harness.NewPersona("bea", "Beatrice", "b")}))
	form := openForm(t, a)
	contains(t, form, `<div class="game-settings-persona-empty games-empty">No personas available. Create a persona first.</div>`,
		`<div class="game-settings-persona-picker" hidden>`, `<button type="submit" class="btn-primary" disabled>Start New Game</button>`)
	if got := optionsOf(t, form, "persona_key"); len(got) != 1 || got[0].Text != "Beatrice" || !got[0].Hidden {
		t.Errorf("the Persona select %+v", got)
	}
	if !regexp.MustCompile(`<select [^>]*name="persona_key"[^>]*disabled`).MatchString(form) {
		t.Error("the Persona select is not disabled")
	}
}

// [docs/specs/games.md] SCENARIO: 53
func TestTheNewGameFormDoesNotOpenWhenThePersonasCannotBeRead(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Faults.Fail("Personas", errors.New("personas table locked"))
	rec := a.Get("/fragment/games/new")
	body := rec.Body.String()
	if rec.Code != 500 {
		t.Fatalf("%d %s", rec.Code, body)
	}
	contains(t, body, "The form was not opened.", "personas table locked")
	for _, not := range []string{"No personas available", "data-dialog-form", "<form"} {
		if strings.Contains(body, not) {
			t.Errorf("the body holds %q: %s", not, body)
		}
	}
}

// [docs/specs/games.md] SCENARIO: 37
func TestTheNewGameFormHasNoFormWhenNoWorldExists(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(nil, nil))
	form := openForm(t, a)
	contains(t, form, "No worlds available. Create a world first.")
	if strings.Contains(form, "<form") {
		t.Errorf("the body has a form: %s", form)
	}
}
