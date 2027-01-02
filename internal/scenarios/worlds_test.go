package scenarios_test

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func postSettings(t *testing.T, a *harness.App, key string, fields ...string) {
	t.Helper()
	postExpectEmpty200(t, a, "/worlds/"+key+"/settings", formOf(fields...))
}

func formOf(fields ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(fields); i += 2 {
		v.Add(fields[i], fields[i+1])
	}
	return v
}

func seedWorld(key ident.WorldKey, name string, mode world.NarratorMode, persp world.Perspective) world.World {
	return world.World{
		WorldMeta: world.WorldMeta{
			Key:          key,
			Name:         name,
			Description:  "Seeded description of " + name,
			NarratorMode: mode,
			Perspective:  persp,
			Tense:        world.TensePast,
			Scenarios: []world.Scenario{{
				ID:             "test_intro",
				Name:           "Test Intro",
				Description:    "Intro desc",
				StartingRoomID: "start",
				Text:           "Opening text.",
				Characters:     []ident.CharacterID{},
			}},
			DefaultScenarioID: "test_intro",
			Map: world.Map{
				ID:   "overworld",
				Name: "Overworld",
				Regions: []world.Region{{
					ID:   "r1",
					Name: "R1",
					Rooms: []world.Room{{
						ID:          "start",
						Name:        "Start",
						Description: "Start room.",
					}},
				}},
			},
		},
	}
}

func appWithSingleWorld(t *testing.T, w world.World, extra ...func(*ports.Shipped)) *harness.App {
	t.Helper()
	return harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = nil
		s.Personas = nil
		for _, fn := range extra {
			fn(s)
		}
	}))
}

func errorFragmentFirstLine(t *testing.T, raw string) string {
	t.Helper()
	unescaped := html.UnescapeString(raw)
	inner := strings.TrimPrefix(unescaped, `<div class="error-message">`)
	inner = strings.TrimSuffix(inner, `</div>`)
	line, _, _ := strings.Cut(inner, "\n")
	return line
}

func storedWorld(t *testing.T, a *harness.App, key ident.WorldKey) world.World {
	t.Helper()
	w, err := a.Worlds.Get(context.Background(), key)
	if err != nil {
		t.Fatalf("World(%q): %v", key, err)
	}
	return w
}

// editURI is the editor of a World, with the part "<kind>/<key>" selected if one is given.
func editURI(key string, part ...string) string {
	address := "world/" + url.PathEscape(key) + "/edit"
	for _, p := range part {
		kind, id, _ := strings.Cut(p, "/")
		address += "/" + kind + "/" + url.PathEscape(id)
	}
	return worldScreenURI(address)
}

// [docs/specs/worlds.md] SCENARIO: 1
func TestWorldSettingsSaveNarratorModePerspectiveAndTense(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond))

	postSettings(t, a, "if_world", "narrator_mode", "novel")
	postSettings(t, a, "if_world", "narrative_perspective", "third")
	postSettings(t, a, "if_world", "narrative_tense", "present")

	got := storedWorld(t, a, "if_world")
	if got.NarratorMode != world.ModeNovel || got.Perspective != world.PerspectiveThird || got.Tense != world.TensePresent {
		t.Fatalf("updated world mode/persp/tense = (%s, %s, %s), want (novel, third, present)",
			got.NarratorMode, got.Perspective, got.Tense)
	}
}

// [docs/specs/worlds.md] SCENARIO: 2
func TestWorldSettingsRefuseAnUnknownModePerspectiveOrTense(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond))

	for _, field := range []string{"narrator_mode", "narrative_perspective", "narrative_tense"} {
		rec := a.Post("/worlds/if_world/settings", formOf(field, "warp_drive"))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400: %s", field, rec.Code, rec.Body)
		}
		line := errorFragmentFirstLine(t, rec.Body.String())
		if !strings.HasPrefix(line, `The World "IF World" was not saved:`) || !strings.Contains(line, "warp_drive") {
			t.Fatalf("%s: first line = %q", field, line)
		}
	}

	got := storedWorld(t, a, "if_world")
	if got.NarratorMode != world.ModeInteractiveFiction || got.Perspective != world.PerspectiveSecond || got.Tense != world.TensePast {
		t.Fatalf("world changed after 400: (%s, %s, %s)", got.NarratorMode, got.Perspective, got.Tense)
	}
}

// [docs/specs/worlds.md] SCENARIO: 3
func TestWorldOptionsToggleObeysCheckboxGrammar(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("opt_world", "Opt World", world.ModeNovel, world.PerspectiveThird))

	// The form posts a hidden "false", and the checkbox after it when it is ticked.
	postSettings(t, a, "opt_world", "options_always_on", "false", "options_always_on", "true")
	if !storedWorld(t, a, "opt_world").OptionsAlwaysOn {
		t.Fatal("options_always_on = false after ticking")
	}

	postSettings(t, a, "opt_world", "options_always_on", "false")
	if storedWorld(t, a, "opt_world").OptionsAlwaysOn {
		t.Fatal("options_always_on = true after unticking")
	}
}

// [docs/specs/worlds.md] SCENARIO: 4
func TestWorldSettingsPageShowsTheStoredChoicesAndHints(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond))

	body := getHTML(t, a, editURI("if_world"))
	contains(t, body,
		`hx-post="/worlds/if_world/settings"`,
		"New Games in this World start with these settings. Mode default uses the Narrator Mode&#39;s own System preset.",
		"The player sees it on the World page and when they start a new Game. The narrator reads it too.",
		"Added to the Writing style of the Prompt Preset. Leave empty to add nothing.",
	)
	for name, want := range map[string]string{
		"narrator_mode": "interactive_fiction", "narrative_perspective": "second", "narrative_tense": "past",
	} {
		if sel := selected(t, body, name); sel.Value != want {
			t.Errorf("%s selected = %q, want %q", name, sel.Value, want)
		}
	}
}

// [docs/specs/worlds.md] SCENARIO: 6
func TestDeletingTheDefaultStartingScenarioClearsIt(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("scn_world", "Scenario World", world.ModeNovel, world.PerspectiveThird))

	postExpectEmpty200(t, a, "/worlds/scn_world/scenarios/test_intro", formOf("name", "Intro"))
	if got := storedWorld(t, a, "scn_world").DefaultScenarioID; got != "test_intro" {
		t.Fatalf("DefaultScenarioID = %q, want test_intro", got)
	}

	rec := a.Post("/worlds/scn_world/scenarios/test_intro/delete", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete = %d: %s", rec.Code, rec.Body)
	}
	contains(t, html.UnescapeString(rec.Body.String()), "default starting scenario")
	if got := storedWorld(t, a, "scn_world").DefaultScenarioID; got != "" {
		t.Fatalf("DefaultScenarioID = %q, want empty", got)
	}
}

// [docs/specs/worlds.md] SCENARIO: 10
func TestWorldsPanelPluralisesGameCountAndOmitsEditorSlot(t *testing.T) {
	t.Parallel()
	w := seedWorld("tower", "Tower", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "amy", CardSheet: world.CardSheet{Name: "Amy"}}}
	})
	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}

	panel1 := a.Screen("worlds")
	for _, forbidden := range []string{`id="edit-dialog-body"`, "world-form-container", "<form", `id="worlds-panel"`} {
		if strings.Contains(panel1, forbidden) {
			t.Errorf("panel unexpectedly contains %q:\n%s", forbidden, panel1)
		}
	}
	if strings.Count(panel1, `data-part="worlds"`) != 1 {
		t.Errorf("expected exactly one wrapper <template data-part=\"worlds\">, got:\n%s", panel1)
	}
	contains(t, panel1,
		`href="#quick-setup"`,
		`id="world-import-open"`,
		`id="world-tower"`,
		`href="#world/tower"`,
		"1 Game",
	)
	if strings.Contains(panel1, "1 Games") {
		t.Errorf("panel pluralised 1 Games:\n%s", panel1)
	}

	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	panel2 := a.Screen("worlds")
	contains(t, panel2, "2 Games")
}

// [docs/specs/worlds.md] SCENARIO: 12
func TestWorldsTreeSortsWorldsCaseInsensitivelyByName(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{
			seedWorld("w_test", "Test World", world.ModeNovel, world.PerspectiveThird),
			seedWorld("w_mist", "Mist Harbour", world.ModeNovel, world.PerspectiveThird),
			seedWorld("w_apple", "apple Orchard", world.ModeNovel, world.PerspectiveThird),
		}
		s.Characters = nil
		s.Personas = nil
	}))

	panel := a.Screen("worlds")
	idxApple := strings.Index(panel, "apple Orchard")
	idxMist := strings.Index(panel, "Mist Harbour")
	idxTest := strings.Index(panel, "Test World")
	if idxApple < 0 || idxMist < 0 || idxTest < 0 || idxApple >= idxMist || idxMist >= idxTest {
		t.Fatalf("unexpected world order apple=%d mist=%d test=%d in:\n%s", idxApple, idxMist, idxTest, panel)
	}
}

// [docs/specs/worlds.md] SCENARIO: 13
func TestWorldsPreviewFlagsBrokenTriggersAndRelationships(t *testing.T) {
	t.Parallel()
	w := seedWorld("w1", "Flagged World", world.ModeNovel, world.PerspectiveThird)
	w.Characters = []world.Character{{
		WorldKey: "w1",
		ID:       "alice",
		CardSheet: world.CardSheet{
			Name:          "Alice",
			Relationships: []world.Relationship{{With: "ghost_char", Static: "Old friend"}},
		},
	}}
	w.Triggers = []world.Trigger{
		{
			Key:         "missing_char_trig",
			CharacterID: "missing_npc",
			Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1},
			Narration:   &world.TriggerNarration{Name: "Char Trig", Direction: "Dir"},
		},
		{
			Key:       "missing_room_trig",
			RoomID:    "missing_room",
			Narration: &world.TriggerNarration{Name: "Room Trig", Direction: "Dir"},
		},
	}
	a := appWithSingleWorld(t, w)

	list := getHTML(t, a, editURI("w1"))
	if flags := strings.Count(list, `class="frame-flag"`); flags != 2 {
		t.Errorf("the list flags %d Triggers, want 2:\n%s", flags, list)
	}
	contains(t, getHTML(t, a, editURI("w1", "trigger/missing_char_trig")), "never fires", "missing_npc")
	contains(t, getHTML(t, a, editURI("w1", "trigger/missing_room_trig")), "never fires", "missing_room")
	contains(t, getHTML(t, a, editURI("w1", "character/alice")), "names nobody", "Old friend")
}

// [docs/specs/worlds.md] SCENARIO: 14
func TestWorldsPanelStaleSelectionFallbacksAndEmptyState(t *testing.T) {
	t.Parallel()
	w := seedWorld("w1", "First World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	for _, stale := range []string{"character/missing", "persona/missing", "trigger/missing", "nonsense/x"} {
		contains(t, getHTML(t, a, editURI("w1", stale)), `id="world-settings-w1"`)
	}
	for _, gone := range []string{"world/missing_world/edit", "world/missing_world", "nonsense"} {
		contains(t, getHTML(t, a, worldScreenURI(gone)), `data-world-address="worlds"`, `href="#world/w1"`)
	}

	emptyApp := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	emptyPanel := emptyApp.Screen("worlds")
	contains(t, emptyPanel, "Create New World", "Free Personas", "No worlds defined. Create your first world to get started.")
	if strings.Contains(emptyPanel, `href="#world/`) {
		t.Errorf("empty engine unexpectedly lists a world:\n%s", emptyPanel)
	}
}

// [docs/specs/worlds.md] SCENARIO: 16
func TestAPartWhoseKeyHoldsAColonCanBeSelected(t *testing.T) {
	t.Parallel()
	w := seedWorld("world:colon", "Colon World", world.ModeNovel, world.PerspectiveThird)
	w.Characters = []world.Character{{
		WorldKey:  "world:colon",
		ID:        "char:colon",
		CardSheet: world.CardSheet{Name: "Colon Character", Description: "Char with colon key."},
	}}
	w.Triggers = []world.Trigger{{
		Key:       "trig:colon",
		Narration: &world.TriggerNarration{Name: "Colon Trigger", Direction: "Colon trigger direction."},
	}}
	a := appWithSingleWorld(t, w)

	var addresses []string
	for _, m := range worldLinkRe.FindAllStringSubmatch(getHTML(t, a, editURI("world:colon")), -1) {
		addresses = append(addresses, m[1])
	}
	for _, want := range []struct{ suffix, shows string }{
		{"/character/char:colon", "Char with colon key."},
		{"/trigger/trig:colon", "Colon trigger direction."},
	} {
		i := slices.IndexFunc(addresses, func(address string) bool { return strings.HasSuffix(address, want.suffix) })
		if i < 0 {
			t.Fatalf("no link ends with %s in %v", want.suffix, addresses)
		}
		contains(t, getHTML(t, a, worldScreenURI(addresses[i])), want.shows)
	}
}

// [docs/specs/worlds.md] SCENARIO: 17
func TestThePageOfAPartShowsWhatItHolds(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("w1", "Alpha World", world.ModeNovel, world.PerspectiveThird)
	w1.Characters = []world.Character{
		{
			WorldKey: "w1",
			ID:       "alice",
			CardSheet: world.CardSheet{
				Name:          "Alice",
				Description:   "Alice card description.",
				ProfileImage:  "images/alice_prof.png",
				HeadshotImage: "images/alice_head.png",
				Inventory:     []string{"brass key"},
				Relationships: []world.Relationship{{With: "bob", Static: "Trusted ally"}},
			},
		},
		{WorldKey: "w1", ID: "bob", CardSheet: world.CardSheet{Name: "Bob"}},
	}
	w1.Triggers = []world.Trigger{{
		Key:         "t_first",
		CharacterID: "alice",
		Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2},
		Narration:   &world.TriggerNarration{Name: "First Event", Direction: "First direction."},
	}}
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1}
		s.Characters = nil
		s.Personas = []world.Persona{
			{Key: "wp1", WorldKey: "w1", CardSheet: world.CardSheet{
				Name: "World Hero", Description: "World persona description.",
				ProfileImage: "images/wp_prof.png", HeadshotImage: "images/wp_head.png", Inventory: []string{"compass"},
			}},
			{Key: "fp1", CardSheet: world.CardSheet{Name: "Free Traveler", Description: "Free persona description.", HeadshotImage: "images/fp_head.png"}},
		}
	}))

	contains(t, getHTML(t, a, editURI("w1", "character/alice")),
		"/images/alice_prof.png", "/images/alice_head.png", "Alice card description.", "Trusted ally", "brass key",
		`href="#world/w1/edit/trigger/t_first"`)
	contains(t, getHTML(t, a, editURI("w1", "persona/wp1")),
		"/images/wp_prof.png", "/images/wp_head.png", "World persona description.", "compass")
	contains(t, getHTML(t, a, editURI("w1", "trigger/t_first")), "First direction.", "at least 2 times")
	contains(t, a.Screen("worlds"), "/images/fp_head.png", "Free persona description.", `hx-get="/fragment/personas/fp1/edit"`)
}

// [docs/specs/worlds.md] SCENARIO: 18
func TestWorldDeleteInUsePluralisesGameCount(t *testing.T) {
	t.Parallel()
	w := seedWorld("in_use", "In Use World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "amy", CardSheet: world.CardSheet{Name: "Amy"}}}
	})
	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "in_use", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}

	body1 := postExpect400(t, a, "/worlds/in_use/delete", nil)
	if !strings.Contains(body1, "Cannot delete world with 1 game") || strings.Contains(body1, "1 games") {
		t.Fatalf("delete with 1 game = %q", body1)
	}

	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "in_use", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	body2 := postExpect400(t, a, "/worlds/in_use/delete", nil)
	if !strings.Contains(body2, "Cannot delete world with 2 games") {
		t.Fatalf("delete with 2 games = %q", body2)
	}
	_ = storedWorld(t, a, "in_use")
}

// [docs/specs/worlds.md] SCENARIO: 19
func TestWorldDeleteRemovesUnusedAndIgnoresUnknown(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	a := appWithSingleWorld(t, w)

	postExpectEmpty200(t, a, "/worlds/if_world/delete", nil)
	if _, err := a.Worlds.Get(context.Background(), "if_world"); err == nil {
		t.Fatal("if_world still exists after delete")
	}
	panel := a.Screen("worlds")
	if strings.Contains(panel, `id="world-if_world"`) {
		t.Errorf("deleted world still listed in worlds panel:\n%s", panel)
	}

	postExpectEmpty200(t, a, "/worlds/nonexistent/delete", nil)
}

// [docs/specs/worlds.md] SCENARIO: 20
func TestWorldDeleteRemovesWorldPersonasAndKeepsFreePersonas(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	other := seedWorld("other_world", "Other World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w, other}
		s.Characters = nil
		s.Personas = []world.Persona{
			{Key: "wp_if", WorldKey: "if_world", CardSheet: world.CardSheet{Name: "World Hero"}},
			{Key: "fp_free", CardSheet: world.CardSheet{Name: "Free Hero"}},
		}
	}))

	postExpectEmpty200(t, a, "/worlds/if_world/delete", nil)

	form := getHTML(t, a, "/fragment/games/new")
	if strings.Contains(form, "World Hero") || strings.Contains(form, "wp_if") {
		t.Errorf("deleted world's persona still listed in new game form:\n%s", form)
	}
	if !strings.Contains(form, "Free Hero") {
		t.Errorf("free persona missing from new game form:\n%s", form)
	}
}

// [docs/specs/worlds.md] SCENARIO: 23
func TestWorldDefaultRoomImageSavesAndClears(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("img_world", "Image World", world.ModeNovel, world.PerspectiveThird))

	for _, want := range []string{"/x.png", ""} {
		rec := postMultipart(t, a, "/worlds/img_world/settings/room-image", map[string]string{"default_room_image": want})
		if rec.Code != http.StatusOK {
			t.Fatalf("image %q = %d: %s", want, rec.Code, rec.Body)
		}
		if got := storedWorld(t, a, "img_world").DefaultRoomImage; got != want {
			t.Fatalf("DefaultRoomImage = %q, want %q", got, want)
		}
	}
}

// [docs/specs/worlds.md] SCENARIO: 24
func TestWorldEditsKeepTriggersLorebookAndObjectives(t *testing.T) {
	t.Parallel()
	w := seedWorld("sec_world", "Sections World", world.ModeNovel, world.PerspectiveThird)
	w.Triggers = []world.Trigger{{
		Key:       "kept_trig",
		Narration: &world.TriggerNarration{Name: "Kept Trigger", Direction: "Kept direction."},
	}}
	w.Lorebook = world.Lorebook{
		CharacterModes: []world.CharacterLoadRule{{CharacterID: "alice", Mode: world.LoadKeyed, Keys: []string{"sigil"}}},
		Entries:        []world.LoreEntry{{Key: "lore1", Name: "Lore One", Text: "Ancient lore.", Mode: world.LoadAlwaysOn}},
	}
	w.Objectives = []world.Objective{{
		Key:       "find_key",
		Direction: "Find the brass key.",
		DoneWhen:  "The Persona holds the brass key.",
	}, {
		Key:       "open_door",
		Direction: "Open the door.",
		Needs:     []ident.ObjectiveKey{"find_key"},
		Material:  []ident.LoreKey{"lore1"},
	}}
	w.Scenarios[0].Objectives = []ident.ObjectiveKey{"open_door"}
	a := appWithSingleWorld(t, w)
	before := storedWorld(t, a, "sec_world")

	postSettings(t, a, "sec_world", "name", "Updated Name")
	postExpectEmpty200(t, a, "/worlds/sec_world/scenarios/test_intro", formOf("name", "Renamed Intro"))

	got := storedWorld(t, a, "sec_world")
	if got.Name != "Updated Name" || got.Scenarios[0].Name != "Renamed Intro" {
		t.Fatalf("names = %q, %q", got.Name, got.Scenarios[0].Name)
	}
	if !reflect.DeepEqual(got.Triggers, before.Triggers) || !reflect.DeepEqual(got.Lorebook, before.Lorebook) {
		t.Fatalf("Triggers = %+v, Lorebook = %+v", got.Triggers, got.Lorebook)
	}
	if !reflect.DeepEqual(got.Objectives, before.Objectives) || !slices.Equal(got.Scenarios[0].Objectives, before.Scenarios[0].Objectives) {
		t.Fatalf("Objectives = %+v of %+v", got.Objectives, got.Scenarios[0].Objectives)
	}
}

// [docs/specs/worlds.md] SCENARIO: 26
func TestWorldStoryFrameAndWritingStyleSaveAndDisplay(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond))

	postSettings(t, a, "if_world", "story_frame", "Keep the stakes rising.")
	postSettings(t, a, "if_world", "writing_style", "Plain, understated prose.")
	stored := storedWorld(t, a, "if_world")
	if stored.StoryFrame != "Keep the stakes rising." || stored.WritingStyle != "Plain, understated prose." {
		t.Fatalf("stored World fields = (%q, %q)", stored.StoryFrame, stored.WritingStyle)
	}
	contains(t, getHTML(t, a, editURI("if_world")), "Keep the stakes rising.</textarea>", "Plain, understated prose.</textarea>")
}

// [docs/specs/worlds.md] SCENARIO: 28
func TestStartPremiseSavesOnTheStartingScenarioPage(t *testing.T) {
	t.Parallel()
	a := appWithSingleWorld(t, seedWorld("prem_world", "Premise World", world.ModeInteractiveFiction, world.PerspectiveSecond))

	postExpectEmpty200(t, a, "/worlds/prem_world/scenarios/test_intro",
		formOf("start_premise", "{{user}} came alone and knows nobody."))

	stored := storedWorld(t, a, "prem_world")
	if stored.Scenarios[0].StartPremise != "{{user}} came alone and knows nobody." {
		t.Fatalf("stored Scenarios = %+v", stored.Scenarios)
	}
	contains(t, getHTML(t, a, editURI("prem_world", "scenario/test_intro")), "came alone and knows nobody.</textarea>")
}

// [docs/specs/worlds.md] SCENARIO: 35
func TestWorldUpdateGuardsActiveGameRoomAndAllowsKeptAndAddedRooms(t *testing.T) {
	t.Parallel()
	w := seedWorld("keep_map", "Keep Map World", world.ModeNovel, world.PerspectiveThird)
	w.Map.Regions[0].Rooms = []world.Room{
		{ID: "hall", Name: "Great Hall", Description: "A stone hall."},
		{ID: "cellar", Name: "Wine Cellar", Description: "A cool cellar."},
	}
	w.Scenarios[0].StartingRoomID = "hall"
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "amy", CardSheet: world.CardSheet{Name: "Amy"}}}
	})

	created, err := a.Games.Create(context.Background(), games.CreateRequest{
		WorldKey:    "keep_map",
		PersonaKey:  "amy",
		DisplayName: "Courtyard Game",
	})
	if err != nil {
		t.Fatal(err)
	}

	// The starting scenario is deleted first: it would refuse the delete of its Room by itself.
	if rec := a.Post("/worlds/keep_map/scenarios/test_intro/delete", nil); rec.Code != http.StatusOK {
		t.Fatalf("delete of the starting scenario = %d: %s", rec.Code, rec.Body)
	}
	rec := a.Post("/worlds/keep_map/rooms/hall/delete", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("delete of the active room = %d, want 400: %s", rec.Code, rec.Body)
	}
	line := errorFragmentFirstLine(t, rec.Body.String())
	if !strings.HasPrefix(line, `The Room "Great Hall" was not deleted:`) ||
		!strings.Contains(line, "hall") || !strings.Contains(line, "Courtyard Game") {
		t.Fatalf("unexpected 400 line: %q", line)
	}
	if got, gerr := a.Worlds.Get(context.Background(), "keep_map"); gerr != nil || len(got.Map.Rooms()) != 2 {
		t.Fatalf("refused delete altered map rooms: (%+v, %v)", got.Map.Rooms(), gerr)
	}

	if rec := a.Post("/worlds/keep_map/rooms/cellar/delete", nil); rec.Code != http.StatusOK {
		t.Fatalf("delete of a free Room = %d: %s", rec.Code, rec.Body)
	}
	if got, gerr := a.Worlds.Get(context.Background(), "keep_map"); gerr != nil || len(got.Map.Rooms()) != 1 || got.Map.Rooms()[0].ID != "hall" {
		t.Fatalf("map rooms = (%+v, %v), want only hall", got.Map.Rooms(), gerr)
	}

	if err := a.Store.Update(context.Background(), created, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration,
			Swipe: story.NewSwipe{
				Text: "Walked into the alley.",
				State: story.SwipeState{
					CurrentRoomID: "added_alley",
					AddedRooms: map[ident.RoomID]story.AddedRoom{
						"added_alley": {ID: "added_alley", Name: "Side Alley"},
					},
				},
			},
		})
		return e
	}); err != nil {
		t.Fatal(err)
	}

	if rec := a.Post("/worlds/keep_map/rooms/hall/delete", nil); rec.Code != http.StatusOK {
		t.Fatalf("delete with the Game in an added Room = %d: %s", rec.Code, rec.Body)
	}
	if got, gerr := a.Worlds.Get(context.Background(), "keep_map"); gerr != nil || len(got.Map.Rooms()) != 0 {
		t.Fatalf("map rooms = (%+v, %v), want none", got.Map.Rooms(), gerr)
	}
}

// [docs/specs/worlds.md] SCENARIO: 27
func TestBlankStoryFrameAndWritingStyleLeaveNoTraceInPrompt(t *testing.T) {
	t.Parallel()
	seedWithFrame := func(storyFrame, writingStyle string) harness.Option {
		return harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].StoryFrame = storyFrame
			s.Worlds[0].WritingStyle = writingStyle
			for i := range s.Presets {
				if s.Presets[i].Type == preset.System {
					s.Presets[i].Instructions = "Before.\n\n{{story_frame}}\n\n{{writing_style}}\n\nAfter."
					s.Presets[i].WritingStyle = ""
				}
			}
		})
	}

	t.Run("non-blank expands user and wraps blocks", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, seedWithFrame("Watch {{user}} closely.", "Spare prose for {{user}}."))
		a.Model.Queue("narration", mock.Reply{Text: "Look."})
		a.Run("look")

		reqs := a.RequestTexts("narration")
		if len(reqs) != 1 {
			t.Fatalf("narration calls = %d, want 1", len(reqs))
		}
		want := "    " + preset.StoryFrameLeadIn + "\n    <StoryFrame>\n    Watch Amy closely.\n    </StoryFrame>\n\n    <WorldWritingStyle>\n    Spare prose for Amy.\n    </WorldWritingStyle>"
		if !strings.Contains(reqs[0], want) {
			t.Fatalf("prompt missing expanded blocks %q:\n%s", want, reqs[0])
		}
	})

	t.Run("blank leaves no trace or extra blank lines", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t, seedWithFrame("   ", "\t\n"))
		a.Model.Queue("narration", mock.Reply{Text: "Look."})
		a.Run("look")

		reqs := a.RequestTexts("narration")
		if len(reqs) != 1 {
			t.Fatalf("narration calls = %d, want 1", len(reqs))
		}
		for _, forbidden := range []string{"{{story_frame}}", "{{writing_style}}", preset.StoryFrameLeadIn, "<StoryFrame>", "<WorldWritingStyle>"} {
			if strings.Contains(reqs[0], forbidden) {
				t.Fatalf("prompt held %q:\n%s", forbidden, reqs[0])
			}
		}
		if !strings.Contains(reqs[0], "    Before.\n\n    After.") {
			t.Fatalf("blank placeholders left extra blank lines:\n%s", reqs[0])
		}
	})
}

// [docs/specs/worlds.md] SCENARIO: 45
func TestWorldSystemPresetSavesShowsAndRejectsInvalidPresets(t *testing.T) {
	t.Parallel()
	w := seedWorld("world", "World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Presets = append(s.Presets,
			preset.Preset{ID: "system_world", Name: "World System", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}},
			preset.Preset{ID: "system_if_only", Name: "IF Only System", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}},
			preset.Preset{ID: "quantifier_x", Name: "Quantifier X", Type: preset.Quantifier, AllowedModes: []world.NarratorMode{world.ModeNovel}},
		)
	})

	const save = "/worlds/world/settings"
	choose := func(id string) url.Values { return url.Values{"system_preset": {id}} }
	postExpectEmpty200(t, a, save, choose("system_world"))
	if got := storedWorld(t, a, "world").SystemPreset; got != "system_world" {
		t.Fatalf("stored World SystemPreset = %q, want system_world", got)
	}
	page := getHTML(t, a, worldScreenURI("world/world/edit"))
	opts := optionsOf(t, page, "system_preset")
	offered := map[string]bool{}
	for _, o := range opts {
		offered[o.Value] = true
	}
	if selected(t, page, "system_preset").Value != "system_world" || offered["quantifier_x"] || offered["system_if_only"] ||
		opts[0].Value != "" || opts[0].Text != "Mode default" {
		t.Fatalf("system_preset options = %+v", opts)
	}

	for _, tc := range []struct{ value, want string }{
		{"system_missing", "Preset not found: system_missing"},
		{"quantifier_x", "Quantifier X"},
		{"system_if_only", "Preset not allowed for novel mode: IF Only System"},
	} {
		line := errorFragmentFirstLine(t, postExpect400(t, a, save, choose(tc.value)))
		if !strings.HasPrefix(line, `The World "World" was not saved:`) || !strings.Contains(line, tc.want) {
			t.Errorf("system_preset %q refused with %q, want prefix and %q", tc.value, line, tc.want)
		}
	}
	if got := storedWorld(t, a, "world").SystemPreset; got != "system_world" {
		t.Fatalf("refused updates changed SystemPreset to %q", got)
	}

	rec := a.Post(save, url.Values{"narrator_mode": {"interactive_fiction"}})
	const note = "System preset is now Mode default, because the chosen preset does not allow this Narrator Mode."
	if rec.Code != 200 || rec.Body.String() != note {
		t.Fatalf("changing the Mode = %d %q, want the note about the System preset", rec.Code, rec.Body)
	}
	if got := storedWorld(t, a, "world"); got.SystemPreset != "" || got.NarratorMode != world.ModeInteractiveFiction {
		t.Fatalf("World after the Mode change = %q in %q", got.SystemPreset, got.NarratorMode)
	}

	postExpectEmpty200(t, a, save, choose("system_if_only"))
	postExpectEmpty200(t, a, save, choose(""))
	if got := storedWorld(t, a, "world").SystemPreset; got != "" {
		t.Fatalf("cleared World SystemPreset = %q, want empty", got)
	}
}

// [docs/specs/worlds.md] SCENARIO: 46
func TestANewGameTakesTheSystemPresetOfItsWorldAndTheModeDefaultsForOtherPresets(t *testing.T) {
	t.Parallel()
	w := harness.NewWorld("if_world", "IF World", "interactive_fiction")
	w.SystemPreset = "system_world"
	w.Perspective, w.Tense = world.PerspectiveSecond, world.TensePresent
	a := harness.New(t, harness.NoGame(),
		harness.WithCatalogue([]world.World{w}, []world.Persona{harness.NewPersona("p", "Pat", "")}),
		harness.WithSeed(func(s *ports.Shipped) {
			s.Presets = append(s.Presets, preset.Preset{
				ID: "system_world", Name: "World System", Type: preset.System,
				AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction}, Instructions: "World preset instructions.",
			})
		}),
	)

	form := openForm(t, a)
	if got := selected(t, form, "system_preset_id").Value; got != "system_world" {
		t.Errorf("New Game form System preset = %q, want system_world", got)
	}
	for field, kind := range map[string]preset.Type{
		"quantifier_preset_id": preset.Quantifier, "objective_check_preset_id": preset.ObjectiveCheck,
		"impersonate_preset_id": preset.Impersonate, "options_preset_id": preset.Options,
	} {
		if got, want := selected(t, form, field).Value, harness.PresetID(kind, "interactive_fiction"); got != want {
			t.Errorf("New Game form %s = %q, want Mode default %q", field, got, want)
		}
	}
	attr := func(name string) string {
		t.Helper()
		re := regexp.MustCompile(`<option value="if_world"[^>]*` + name + `="([^"]*)"`)
		m := re.FindStringSubmatch(form)
		if m == nil {
			t.Fatalf("World option lacks %s in:\n%s", name, form)
		}
		return html.UnescapeString(m[1])
	}
	var worldSettings map[string]string
	if err := json.Unmarshal([]byte(attr("data-settings")), &worldSettings); err != nil {
		t.Fatalf("World option data-settings is not JSON: %v", err)
	}
	if got := worldSettings["system_preset_id"]; got != "system_world" {
		t.Errorf("World option data-settings system_preset_id = %q, want system_world", got)
	}
	var worldDefaults map[string]map[string]string
	if err := json.Unmarshal([]byte(attr("data-mode-defaults")), &worldDefaults); err != nil {
		t.Fatalf("World option data-mode-defaults is not JSON: %v", err)
	}
	if got := worldDefaults["interactive_fiction"]["system_preset_id"]; got != "system_world" {
		t.Errorf("World option IF system default = %q, want system_world", got)
	}
	if got, want := worldDefaults["novel"]["system_preset_id"], harness.PresetID(preset.System, "novel"); got != want {
		t.Errorf("World option Novel system default = %q, want Mode default %q", got, want)
	}

	a.StartGame("if_world", "p", nil)
	gameForm, ok, err := a.Reader.GameSettingsForm(context.Background(), a.Game)
	if err != nil || !ok {
		t.Fatalf("GameSettingsForm = (%+v, %v, %v)", gameForm, ok, err)
	}
	found := false
	for _, o := range gameForm.System {
		if o.Selected && o.Value == "system_world" {
			found = true
		}
	}
	if !found {
		t.Fatalf("started Game System options = %+v, want system_world selected", gameForm.System)
	}
	if got := gameForm.ModeDefaults["interactive_fiction"].System; got != "system_world" {
		t.Errorf("GameSettingsForm ModeDefaults interactive_fiction System = %q, want system_world", got)
	}
	if got, want := gameForm.ModeDefaults["novel"].System, harness.PresetID(preset.System, "novel"); got != want {
		t.Errorf("GameSettingsForm ModeDefaults novel System = %q, want Mode default %q", got, want)
	}
}

// [docs/specs/worlds.md] SCENARIO: 47
func TestAWorldWithAnAbsentSystemPresetShowsItMissingAndStartingRefusesIt(t *testing.T) {
	t.Parallel()
	w := harness.NewWorld("pk_like", "PK Like", "interactive_fiction")
	w.SystemPreset = "gone_world_system"
	a := harness.New(t, harness.NoGame(),
		harness.WithCatalogue([]world.World{w}, []world.Persona{harness.NewPersona("p", "Pat", "")}),
	)
	form := openForm(t, a)
	sel := selected(t, form, "system_preset_id")
	if sel.Value != "gone_world_system" || !strings.HasPrefix(sel.Text, "(missing) gone_world_system") {
		t.Fatalf("New Game form System preset = %+v, want the missing option selected", sel)
	}
	rec := a.Post("/games", harness.CreateForm(t, a, "pk_like", "p"))
	body := html.UnescapeString(rec.Body.String())
	if rec.Code != 400 || !strings.Contains(body, "gone_world_system") || !strings.Contains(strings.ToLower(body), "found") {
		t.Fatalf("starting a Game with the absent World System preset = %d %q, want 400 saying it was not found", rec.Code, body)
	}
}

// [docs/specs/worlds.md] SCENARIO: 48
func TestAWorldWithAnAbsentSystemPresetCanBeRenamedButNotChangeItsPresetOrMode(t *testing.T) {
	t.Parallel()
	w := seedWorld("absent_world", "Absent World", world.ModeNovel, world.PerspectiveThird)
	w.SystemPreset = "gone_world_system"
	a := appWithSingleWorld(t, w)

	const save = "/worlds/absent_world/settings"
	postExpectEmpty200(t, a, save, url.Values{"name": {"Renamed World"}})
	postExpectEmpty200(t, a, save, url.Values{"system_preset": {"gone_world_system"}})
	if got := storedWorld(t, a, "absent_world"); got.Name != "Renamed World" || got.SystemPreset != "gone_world_system" {
		t.Fatalf("renamed World = %q SystemPreset=%q, want Renamed World with gone_world_system", got.Name, got.SystemPreset)
	}
	if sel := selected(t, getHTML(t, a, worldScreenURI("world/absent_world/edit")), "system_preset"); sel.Value != "gone_world_system" || sel.Text != "(missing) gone_world_system" {
		t.Fatalf("settings System preset = %+v, want the missing option selected", sel)
	}

	body := postExpect400(t, a, save, url.Values{"system_preset": {"other_missing_system"}})
	if line := errorFragmentFirstLine(t, body); !strings.Contains(line, "Preset not found: other_missing_system") {
		t.Errorf("changed absent preset error = %q, want Preset not found: other_missing_system", line)
	}
	body = postExpect400(t, a, save, url.Values{"narrator_mode": {"interactive_fiction"}})
	if line := errorFragmentFirstLine(t, body); !strings.Contains(line, "Preset not found: gone_world_system") {
		t.Errorf("changed Mode with absent preset error = %q, want Preset not found: gone_world_system", line)
	}
	if got := storedWorld(t, a, "absent_world"); got.SystemPreset != "gone_world_system" {
		t.Fatalf("refused updates changed SystemPreset to %q", got.SystemPreset)
	}
}

// [docs/specs/worlds.md] SCENARIO: 51
func TestAWorldThatHasAGameSaysSoAndAsksNoDeleteQuestion(t *testing.T) {
	t.Parallel()
	w := seedWorld("w1", "First World", world.ModeNovel, world.PerspectiveThird)
	w.Description = "{{user}} comes home."
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "p", WorldKey: "w1", CardSheet: world.CardSheet{Name: "Ada"}}}
	})
	page := func() string { return getHTML(t, a, worldScreenURI("world/w1")) }
	editor := func() string { return getHTML(t, a, worldScreenURI("world/w1/edit")) }

	contains(t, page(), "hx-confirm=\"Delete the World “First World”?", "Ada comes home.")
	if body := page(); strings.Contains(body, "{{user}}") {
		t.Errorf("page shows the placeholder:\n%s", body)
	}
	if body := editor(); strings.Contains(body, "uses this World") {
		t.Errorf("editor of a World without a Game speaks of Games:\n%s", body)
	}

	a.StartGame("w1", "p", nil)

	contains(t, editor(), "1 Game uses this World. Edits reach it at once.")
	if body := page(); strings.Contains(body, "Delete the World") {
		t.Errorf("page asks about a delete that is refused:\n%s", body)
	}
}
