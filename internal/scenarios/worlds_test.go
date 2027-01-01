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

const (
	validMapJSON       = `{"overworld":{"id":"overworld","name":"Overworld","regions":[{"id":"r1","name":"Region 1","rooms":[{"id":"start","name":"Start Room","description":"A room.","exits":{},"items":[]}]}]}}`
	validScenariosJSON = `[{"id":"intro","name":"Intro","description":"Desc","starting_room_id":"start","text":"Opening.","characters":[]}]`
)

func worldFormValues(key, name string, extra ...string) url.Values {
	v := url.Values{
		"key":                   {key},
		"name":                  {name},
		"description":           {"A test world."},
		"default_room_image":    {""},
		"narrator_mode":         {"novel"},
		"narrative_perspective": {"third"},
		"narrative_tense":       {"past"},
		"map_json":              {validMapJSON},
		"scenarios_json":        {validScenariosJSON},
	}
	for i := 0; i+1 < len(extra); i += 2 {
		v.Set(extra[i], extra[i+1])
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

func extractWorldsTreeSelections(htmlBody string) []string {
	re := regexp.MustCompile(`data-worlds-sel="([^"]+)"`)
	matches := re.FindAllStringSubmatch(htmlBody, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, html.UnescapeString(m[1]))
	}
	return out
}

// [docs/specs/worlds.md] SCENARIO: 1
func TestWorldSaveWritesNarratorModePerspectiveAndTense(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	a := appWithSingleWorld(t, w)

	updateForm := worldFormValues("if_world", "IF World",
		"narrator_mode", "novel",
		"narrative_perspective", "third",
		"narrative_tense", "present",
	)
	postExpectEmpty200(t, a, "/worlds/if_world", updateForm)

	got := storedWorld(t, a, "if_world")
	if got.NarratorMode != world.ModeNovel || got.Perspective != world.PerspectiveThird || got.Tense != world.TensePresent {
		t.Fatalf("updated world mode/persp/tense = (%s, %s, %s), want (novel, third, present)",
			got.NarratorMode, got.Perspective, got.Tense)
	}

	createForm := worldFormValues("created_world", "Created World",
		"narrator_mode", "interactive_fiction",
		"narrative_perspective", "second",
		"narrative_tense", "present",
	)
	postExpectEmpty200(t, a, "/worlds", createForm)

	created := storedWorld(t, a, "created_world")
	if created.NarratorMode != world.ModeInteractiveFiction || created.Perspective != world.PerspectiveSecond || created.Tense != world.TensePresent {
		t.Fatalf("created world mode/persp/tense = (%s, %s, %s), want (interactive_fiction, second, present)",
			created.NarratorMode, created.Perspective, created.Tense)
	}
}

// [docs/specs/worlds.md] SCENARIO: 2
func TestWorldSaveInvalidModePerspectiveOrTenseAnswers400(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	a := appWithSingleWorld(t, w)

	omitUpdate := worldFormValues("if_world", "Typed Name",
		"narrator_mode", "novel",
		"narrative_perspective", "third",
	)
	omitUpdate.Del("narrative_tense")
	rec := a.Post("/worlds/if_world", omitUpdate)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST update omitting tense = %d, want 400: %s", rec.Code, rec.Body)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not saved:`) {
		t.Fatalf("first line = %q", line)
	}

	badUpdate := worldFormValues("if_world", "Typed Name", "narrator_mode", "warp_drive")
	rec = a.Post("/worlds/if_world", badUpdate)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST update invalid mode = %d, want 400: %s", rec.Code, rec.Body)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not saved:`) || !strings.Contains(line, "warp_drive") {
		t.Fatalf("first line = %q", line)
	}

	got := storedWorld(t, a, "if_world")
	if got.NarratorMode != world.ModeInteractiveFiction || got.Perspective != world.PerspectiveSecond || got.Tense != world.TensePast {
		t.Fatalf("world changed after 400: (%s, %s, %s)", got.NarratorMode, got.Perspective, got.Tense)
	}

	omitCreate := worldFormValues("new_world", "Typed Name")
	omitCreate.Del("narrative_tense")
	rec = a.Post("/worlds", omitCreate)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST create omitting tense = %d, want 400: %s", rec.Code, rec.Body)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not created:`) {
		t.Fatalf("first line = %q", line)
	}

	badCreate := worldFormValues("new_world", "Typed Name", "narrator_mode", "warp_drive")
	rec = a.Post("/worlds", badCreate)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST create invalid mode = %d, want 400: %s", rec.Code, rec.Body)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not created:`) || !strings.Contains(line, "warp_drive") {
		t.Fatalf("first line = %q", line)
	}
	if rec := a.Get("/worlds/new_world/edit"); rec.Code != http.StatusNotFound {
		t.Fatalf("new_world should not exist after 400: %d", rec.Code)
	}
}

// [docs/specs/worlds.md] SCENARIO: 3
func TestWorldOptionsToggleObeysCheckboxGrammar(t *testing.T) {
	t.Parallel()
	w := seedWorld("opt_world", "Opt World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	onForm := worldFormValues("opt_world", "Opt World", "options_always_on", "true")
	postExpectEmpty200(t, a, "/worlds/opt_world", onForm)
	if !storedWorld(t, a, "opt_world").OptionsAlwaysOn {
		t.Fatal("options_always_on = false after posting true")
	}

	offForm := worldFormValues("opt_world", "Opt World")
	postExpectEmpty200(t, a, "/worlds/opt_world", offForm)
	if storedWorld(t, a, "opt_world").OptionsAlwaysOn {
		t.Fatal("options_always_on = true after omitting field")
	}
}

// [docs/specs/worlds.md] SCENARIO: 4
func TestWorldEditFormRendersModePerspectiveAndTenseSelected(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	a := appWithSingleWorld(t, w)

	body := getHTML(t, a, "/worlds/if_world/edit")
	contains(t, body,
		"Edit World",
		`hx-post="/worlds/if_world"`,
		"New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset.",
		"data-dialog-form",
		`id="edit-dialog-title"`,
	)
	if strings.Contains(body, "Create New World") {
		t.Errorf("edit form shows Create New World:\n%s", body)
	}
	if sel := selected(t, body, "narrator_mode"); sel.Value != "interactive_fiction" {
		t.Errorf("narrator_mode selected = %q, want interactive_fiction", sel.Value)
	}
	if sel := selected(t, body, "narrative_perspective"); sel.Value != "second" {
		t.Errorf("narrative_perspective selected = %q, want second", sel.Value)
	}
	if sel := selected(t, body, "narrative_tense"); sel.Value != "past" {
		t.Errorf("narrative_tense selected = %q, want past", sel.Value)
	}
	for _, forbidden := range []string{"<fieldset", "<legend", "hx-target", "saved"} {
		if strings.Contains(strings.ToLower(body), forbidden) {
			t.Errorf("edit form unexpectedly contains %q:\n%s", forbidden, body)
		}
	}
	if strings.Contains(body, "Cancel discards") {
		t.Errorf("edit form unexpectedly contains Cancel scope note:\n%s", body)
	}
	if !strings.Contains(body, "<label>System preset:") {
		t.Errorf("edit form lacks the System preset label markup:\n%s", body)
	}
	if tense, preset := strings.Index(body, `name="narrative_tense"`), strings.Index(body, `name="system_preset"`); preset < 0 || preset < tense {
		t.Errorf("System preset select is not directly after Tense:\n%s", body)
	}
}

// [docs/specs/worlds.md] SCENARIO: 5
func TestNewWorldFormHoldsCreateInputs(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())

	body := getHTML(t, a, "/fragment/worlds/new")
	contains(t, body,
		`hx-post="/worlds"`,
		`name="key"`,
		`name="name"`,
		`name="description"`,
		`name="story_frame"`,
		`name="writing_style"`,
		`name="system_preset"`,
		`name="default_room_image"`,
		`name="map_json"`,
		`name="scenarios_json"`,
		`name="options_always_on"`,
		`name="narrator_mode"`,
		`name="narrative_perspective"`,
		`name="narrative_tense"`,
		"New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset.",
	)
	for _, forbidden := range []string{"<fieldset", "<legend"} {
		if strings.Contains(strings.ToLower(body), forbidden) {
			t.Errorf("new form unexpectedly contains %q:\n%s", forbidden, body)
		}
	}
}

// [docs/specs/worlds.md] SCENARIO: 6
func TestWorldUpdateKeepsDefaultScenarioOnlyWhilePresent(t *testing.T) {
	t.Parallel()
	w := seedWorld("scn_world", "Scenario World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	keepScn := `[{"id":"test_intro","name":"Intro","description":"D","starting_room_id":"start","text":"Hi","characters":[]}]`
	postExpectEmpty200(t, a, "/worlds/scn_world", worldFormValues("scn_world", "Scenario World", "scenarios_json", keepScn))
	if got := storedWorld(t, a, "scn_world").DefaultScenarioID; got != "test_intro" {
		t.Fatalf("DefaultScenarioID = %q, want test_intro", got)
	}

	dropScn := `[{"id":"other_intro","name":"Other","description":"D","starting_room_id":"start","text":"Hi","characters":[]}]`
	postExpectEmpty200(t, a, "/worlds/scn_world", worldFormValues("scn_world", "Scenario World", "scenarios_json", dropScn))
	if got := storedWorld(t, a, "scn_world").DefaultScenarioID; got != "" {
		t.Fatalf("DefaultScenarioID = %q, want empty", got)
	}
}

// [docs/specs/worlds.md] SCENARIO: 7
func TestWorldUpdateInvalidMapOrScenariosJSONAnswers400(t *testing.T) {
	t.Parallel()
	w := seedWorld("bad_upd", "Bad Update", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	badMap := worldFormValues("bad_upd", "Typed Name", "map_json", "{not json")
	rec := a.Post("/worlds/bad_upd", badMap)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad map POST = %d, want 400", rec.Code)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not saved: Invalid map JSON`) {
		t.Fatalf("bad map line = %q", line)
	}

	badScn := worldFormValues("bad_upd", "Typed Name", "scenarios_json", "not json")
	rec = a.Post("/worlds/bad_upd", badScn)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad scenarios POST = %d, want 400", rec.Code)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not saved: Invalid scenarios JSON`) {
		t.Fatalf("bad scenarios line = %q", line)
	}
}

// [docs/specs/worlds.md] SCENARIO: 8
func TestWorldCreateInvalidMapOrScenariosJSONAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())

	badMap := worldFormValues("fresh_key", "Typed Name", "map_json", "{not json")
	rec := a.Post("/worlds", badMap)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad map POST = %d, want 400", rec.Code)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not created: Invalid map JSON`) {
		t.Fatalf("bad map line = %q", line)
	}

	badScn := worldFormValues("fresh_key", "Typed Name", "scenarios_json", "not json")
	rec = a.Post("/worlds", badScn)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad scenarios POST = %d, want 400", rec.Code)
	}
	if line := errorFragmentFirstLine(t, rec.Body.String()); !strings.HasPrefix(line, `The World "Typed Name" was not created: Invalid scenarios JSON`) {
		t.Fatalf("bad scenarios line = %q", line)
	}
}

// [docs/specs/worlds.md] SCENARIO: 9
func TestWorldCreateExistingKeyAnswers400(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "Original Name", world.ModeInteractiveFiction, world.PerspectiveSecond)
	w.Description = "Original description"
	a := appWithSingleWorld(t, w)

	dupForm := worldFormValues("if_world", "Duplicate Name", "description", "Overwritten")
	rec := a.Post("/worlds", dupForm)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate create = %d, want 400", rec.Code)
	}
	body := html.UnescapeString(rec.Body.String())
	contains(t, body, "if_world", "already exists")

	got := storedWorld(t, a, "if_world")
	if got.Name != "Original Name" || got.Description != "Original description" || len(got.Map.Rooms()) != 1 {
		t.Fatalf("existing world altered: %+v", got.WorldMeta)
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
		`id="world-new-open"`,
		`hx-target="#edit-dialog-body"`,
		`id="world-edit-open-tower"`,
		`id="world-tower"`,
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

// [docs/specs/worlds.md] SCENARIO: 11
func TestWorldsGroupPreviewTruncatesCharacterDescription(t *testing.T) {
	t.Parallel()
	longWorldDesc := strings.Repeat("worldword ", 20) + "WORLDTAIL"
	longCharDesc := strings.Repeat("charword ", 20) + "CHARTAIL"
	w := seedWorld("w1", "Alpha World", world.ModeNovel, world.PerspectiveThird)
	w.Description = longWorldDesc
	w.Characters = []world.Character{{
		WorldKey: "w1",
		ID:       "alice",
		CardSheet: world.CardSheet{
			Name:        "Alice",
			Description: longCharDesc,
		},
	}}
	a := appWithSingleWorld(t, w)

	panel := a.Screen("worlds")
	treePart, previewPart, ok := strings.Cut(panel, `<section class="world-pane"`)
	if !ok {
		t.Fatalf("missing preview pane:\n%s", panel)
	}
	if strings.Contains(treePart, "worldword") {
		t.Errorf("tree unexpectedly contains world description:\n%s", treePart)
	}
	if !strings.Contains(previewPart, longWorldDesc) {
		t.Errorf("preview missing full world description:\n%s", previewPart)
	}

	groupPanel := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:characters")
	_, groupPreview, _ := strings.Cut(groupPanel, `<section class="world-pane"`)
	if !strings.Contains(groupPreview, "charword…") {
		t.Errorf("character row does not cut the description after a whole word:\n%s", groupPreview)
	}
	if strings.Contains(groupPreview, "CHARTAIL") {
		t.Errorf("character row unexpectedly shows end of long description:\n%s", groupPreview)
	}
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

	triggersGroup := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:triggers")
	contains(t, triggersGroup, "world-tree-flag", "never fires", "missing_npc", "missing_room")

	trig1 := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:trigger:missing_char_trig")
	contains(t, trig1, "never fires", "missing_npc")

	trig2 := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:trigger:missing_room_trig")
	contains(t, trig2, "never fires", "missing_room")

	charView := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:character:alice")
	contains(t, charView, "names nobody", "ghost_char")
}

// [docs/specs/worlds.md] SCENARIO: 14
func TestWorldsPanelStaleSelectionFallbacksAndEmptyState(t *testing.T) {
	t.Parallel()
	w := seedWorld("w1", "First World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	for _, stale := range []string{
		"world:w1:character:missing",
		"world:w1:persona:missing",
		"world:w1:trigger:missing",
	} {
		body := getHTML(t, a, "/screen?parts=worlds&worlds_selection="+url.QueryEscape(stale))
		_, preview, _ := strings.Cut(body, `<section class="world-pane"`)
		if !strings.Contains(preview, "<h2>First World</h2>") {
			t.Errorf("selection %q did not fall back to First World preview:\n%s", stale, preview)
		}
	}

	freeBody := getHTML(t, a, "/screen?parts=worlds&worlds_selection="+url.QueryEscape("free:persona:missing"))
	_, freePreview, _ := strings.Cut(freeBody, `<section class="world-pane"`)
	if !strings.Contains(freePreview, "<h2>Free Personas</h2>") {
		t.Errorf("missing free persona did not fall back to Free Personas:\n%s", freePreview)
	}

	missingWorldBody := getHTML(t, a, "/screen?parts=worlds&worlds_selection="+url.QueryEscape("world:missing_world"))
	_, missingWorldPreview, _ := strings.Cut(missingWorldBody, `<section class="world-pane"`)
	if !strings.Contains(missingWorldPreview, "<h2>First World</h2>") {
		t.Errorf("missing world did not fall back to First World:\n%s", missingWorldPreview)
	}

	emptyApp := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	emptyPanel := emptyApp.Screen("worlds")
	contains(t, emptyPanel, "Create New World", "Free Personas", "No worlds defined. Create your first world to get started.")
	if strings.Count(emptyPanel, `class="world-tree-world`) != 1 || !strings.Contains(emptyPanel, `id="world-free-personas"`) {
		t.Errorf("empty engine tree unexpectedly lists a world:\n%s", emptyPanel)
	}
}

// [docs/specs/worlds.md] SCENARIO: 15
func TestWorldsScreenMalformedSelectionAnswers400(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	for _, bad := range []string{"", "bogus", "world:", "world:test:unknown", "free:other"} {
		rec := a.Get("/screen?parts=worlds&worlds_selection=" + url.QueryEscape(bad))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("worlds_selection=%q status = %d, want 400", bad, rec.Code)
			continue
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="error-message"`) || !strings.Contains(body, "worlds_selection") {
			t.Errorf("worlds_selection=%q body = %q, want error fragment naming worlds_selection", bad, body)
		}
		if strings.Contains(body, "<template") {
			t.Errorf("worlds_selection=%q unexpectedly holds a template: %q", bad, body)
		}
	}
}

// [docs/specs/worlds.md] SCENARIO: 16
func TestWorldsTreeAndPreviewSelectKeysContainingColons(t *testing.T) {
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

	panel := a.Screen("worlds")
	sels := extractWorldsTreeSelections(panel)
	var worldSel, charSel, trigSel string
	for _, s := range sels {
		switch s {
		case "world:world%3Acolon":
			worldSel = s
		case "world:world%3Acolon:character:char%3Acolon":
			charSel = s
		case "world:world%3Acolon:trigger:trig%3Acolon":
			trigSel = s
		}
	}
	if worldSel == "" || charSel == "" || trigSel == "" {
		t.Fatalf("missing colon selections in %v", sels)
	}

	wBody := getHTML(t, a, "/screen?parts=worlds&worlds_selection="+url.QueryEscape(worldSel))
	contains(t, wBody, "<h2>Colon World</h2>")

	cBody := getHTML(t, a, "/screen?parts=worlds&worlds_selection="+url.QueryEscape(charSel))
	contains(t, cBody, "<h2>Colon Character</h2>", "Char with colon key.")

	tBody := getHTML(t, a, "/screen?parts=worlds&worlds_selection="+url.QueryEscape(trigSel))
	contains(t, tBody, "<h2>Colon Trigger</h2>", "<code>trig:colon</code>")
}

// [docs/specs/worlds.md] SCENARIO: 17
func TestWorldsPreviewRendersEachTreeItemKind(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("w1", "Alpha World", world.ModeNovel, world.PerspectiveThird)
	w1.Description = "Full alpha world description."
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
		{
			WorldKey:  "w1",
			ID:        "bob",
			CardSheet: world.CardSheet{Name: "Bob"},
		},
	}
	w1.Triggers = []world.Trigger{
		{
			Key:         "t_first",
			CharacterID: "alice",
			Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2},
			Narration:   &world.TriggerNarration{Name: "First Event", Direction: "First direction."},
		},
		{
			Key:       "t_second",
			RoomID:    "start",
			Repeat:    true,
			Narration: &world.TriggerNarration{Name: "Second Event", Direction: "Second direction."},
		},
	}
	w2 := seedWorld("w2", "Beta World", world.ModeNovel, world.PerspectiveThird)
	w2.Characters = []world.Character{{
		WorldKey:  "w2",
		ID:        "secret_other",
		CardSheet: world.CardSheet{Name: "Other Char", Description: "UNIQUE_OTHER_WORLD_CARD_TEXT"},
	}}
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1, w2}
		s.Characters = nil
		s.Personas = []world.Persona{
			{
				Key:      "wp1",
				WorldKey: "w1",
				CardSheet: world.CardSheet{
					Name:          "World Hero",
					Description:   "World persona description.",
					ProfileImage:  "images/wp_prof.png",
					HeadshotImage: "images/wp_head.png",
					Inventory:     []string{"compass"},
				},
			},
			{
				Key: "fp1",
				CardSheet: world.CardSheet{
					Name:          "Free Traveler",
					Description:   "Free persona description.",
					ProfileImage:  "images/fp_prof.png",
					HeadshotImage: "images/fp_head.png",
					Inventory:     []string{"lantern"},
				},
			},
		}
	}))

	assertNoOtherWorldText := func(label, body string) {
		t.Helper()
		if strings.Contains(body, "UNIQUE_OTHER_WORLD_CARD_TEXT") {
			t.Errorf("%s unexpectedly leaked second world character text:\n%s", label, body)
		}
	}

	worldPane := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1")
	contains(t, worldPane, "Full alpha world description.", "<strong>2</strong><span>Characters</span>", "<strong>1</strong><span>World Personas</span>", "<strong>2</strong><span>Triggers</span>", "<strong>1</strong><span>Rooms</span>", "0 Games")
	assertNoOtherWorldText("worldPane", worldPane)

	charsGroup := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:characters")
	contains(t, charsGroup, "Characters of Alpha World", "Alice", "Bob")
	assertNoOtherWorldText("charsGroup", charsGroup)

	personasGroup := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:personas")
	contains(t, personasGroup, "World Personas of Alpha World", "World Hero")
	assertNoOtherWorldText("personasGroup", personasGroup)

	triggersGroup := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:triggers")
	contains(t, triggersGroup, "The first matching Trigger in this order fires.", "First Event", "Second Event", "→")
	if strings.Index(triggersGroup, "First Event") > strings.Index(triggersGroup, "Second Event") {
		t.Errorf("triggers out of order:\n%s", triggersGroup)
	}
	assertNoOtherWorldText("triggersGroup", triggersGroup)

	freeGroup := getHTML(t, a, "/screen?parts=worlds&worlds_selection=free")
	contains(t, freeGroup, "Free Personas", "Free Traveler")
	assertNoOtherWorldText("freeGroup", freeGroup)

	charPane := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:character:alice")
	contains(t, charPane, "/images/alice_prof.png", "/images/alice_head.png", "Alice card description.", "Trusted ally", "brass key", `data-worlds-sel="world:w1:trigger:t_first"`)
	assertNoOtherWorldText("charPane", charPane)

	wpPane := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:persona:wp1")
	contains(t, wpPane, "/images/wp_prof.png", "/images/wp_head.png", "World persona description.", "compass")
	assertNoOtherWorldText("wpPane", wpPane)

	fpPane := getHTML(t, a, "/screen?parts=worlds&worlds_selection=free:persona:fp1")
	contains(t, fpPane, "/images/fp_prof.png", "/images/fp_head.png", "Free persona description.", "lantern")
	assertNoOtherWorldText("fpPane", fpPane)

	trigPane := getHTML(t, a, "/screen?parts=worlds&worlds_selection=world:w1:trigger:t_first")
	contains(t, trigPane, "First direction.", "<code>t_first</code>", "at least 2 times")
	assertNoOtherWorldText("trigPane", trigPane)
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
	if rec := a.Get("/worlds/if_world/edit"); rec.Code != http.StatusNotFound {
		t.Fatalf("if_world edit after delete = %d, want 404", rec.Code)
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
	w := seedWorld("img_world", "Image World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	postExpectEmpty200(t, a, "/worlds/img_world", worldFormValues("img_world", "Image World", "default_room_image", "/x.png"))
	if got := storedWorld(t, a, "img_world").DefaultRoomImage; got != "/x.png" {
		t.Fatalf("updated DefaultRoomImage = %q, want /x.png", got)
	}

	postExpectEmpty200(t, a, "/worlds/img_world", worldFormValues("img_world", "Image World", "default_room_image", ""))
	if got := storedWorld(t, a, "img_world").DefaultRoomImage; got != "" {
		t.Fatalf("cleared DefaultRoomImage = %q, want empty", got)
	}

	postExpectEmpty200(t, a, "/worlds", worldFormValues("img_new_1", "Img New 1", "default_room_image", "/x.png"))
	if got := storedWorld(t, a, "img_new_1").DefaultRoomImage; got != "/x.png" {
		t.Fatalf("created DefaultRoomImage = %q, want /x.png", got)
	}

	postExpectEmpty200(t, a, "/worlds", worldFormValues("img_new_2", "Img New 2", "default_room_image", ""))
	if got := storedWorld(t, a, "img_new_2").DefaultRoomImage; got != "" {
		t.Fatalf("created empty DefaultRoomImage = %q, want empty", got)
	}
}

// [docs/specs/worlds.md] SCENARIO: 24
func TestWorldUpdatePreservesTriggersAndLorebook(t *testing.T) {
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
	a := appWithSingleWorld(t, w)

	before := storedWorld(t, a, "sec_world")
	postExpectEmpty200(t, a, "/worlds/sec_world", worldFormValues("sec_world", "Updated Name"))

	got := storedWorld(t, a, "sec_world")
	if got.Name != "Updated Name" {
		t.Fatalf("Name = %q, want Updated Name", got.Name)
	}
	if len(before.Triggers) != 1 || !reflect.DeepEqual(got.Triggers, before.Triggers) {
		t.Fatalf("Triggers = %+v, want %+v", got.Triggers, before.Triggers)
	}
	if len(before.Lorebook.Entries) != 1 || !reflect.DeepEqual(got.Lorebook, before.Lorebook) {
		t.Fatalf("Lorebook = %+v, want %+v", got.Lorebook, before.Lorebook)
	}
}

// [docs/specs/worlds.md] SCENARIO: 25
func TestWorldUpdateKeepsObjectivesAndScenarioObjective(t *testing.T) {
	t.Parallel()
	w := seedWorld("obj_world", "Objectives World", world.ModeNovel, world.PerspectiveThird)
	w.Objectives = []world.Objective{{
		Key:       "find_key",
		Direction: "Find the brass key.",
		DoneWhen:  "The Persona holds the brass key.",
	}, {
		Key:       "open_door",
		Direction: "Open the door.",
		Needs:     []ident.ObjectiveKey{"find_key"},
		Material:  []ident.LoreKey{"door_lore"},
	}}
	w.Scenarios[0].Objectives = []ident.ObjectiveKey{"open_door"}
	a := appWithSingleWorld(t, w)

	scnJSON, err := world.FormatScenariosJSON(w.Scenarios)
	if err != nil {
		t.Fatal(err)
	}
	postExpectEmpty200(t, a, "/worlds/obj_world", worldFormValues("obj_world", "Updated Obj World", "scenarios_json", scnJSON))

	got := storedWorld(t, a, "obj_world")
	if !reflect.DeepEqual(got.Objectives, w.Clone().Objectives) {
		t.Fatalf("Objectives = %+v, want %+v", got.Objectives, w.Objectives)
	}
	if len(got.Scenarios) != 1 || !slices.Equal(got.Scenarios[0].Objectives, []ident.ObjectiveKey{"open_door"}) {
		t.Fatalf("Scenarios = %+v, want the Objectives of the Scenario preserved", got.Scenarios)
	}
}

// [docs/specs/worlds.md] SCENARIO: 26
func TestWorldStoryFrameAndWritingStyleSaveAndDisplay(t *testing.T) {
	t.Parallel()
	w := seedWorld("if_world", "IF World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	a := appWithSingleWorld(t, w)

	postExpectEmpty200(t, a, "/worlds/if_world", worldFormValues("if_world", "IF World",
		"story_frame", "Keep the stakes rising.",
		"writing_style", "Plain, understated prose.",
	))
	stored := storedWorld(t, a, "if_world")
	if stored.StoryFrame != "Keep the stakes rising." || stored.WritingStyle != "Plain, understated prose." {
		t.Fatalf("stored World fields = (%q, %q)", stored.StoryFrame, stored.WritingStyle)
	}
	editHTML := getHTML(t, a, "/worlds/if_world/edit")
	for _, want := range []string{
		`<textarea name="story_frame">Keep the stakes rising.</textarea>`,
		`<textarea name="writing_style">Plain, understated prose.</textarea>`,
	} {
		if !strings.Contains(editHTML, want) {
			t.Errorf("edit form lacks %s:\n%s", want, editHTML)
		}
	}

	postExpectEmpty200(t, a, "/worlds", worldFormValues("styled_world", "Styled World",
		"story_frame", "Escalate tensions naturally.",
		"writing_style", "Dry wit with short sentences.",
	))
	created := storedWorld(t, a, "styled_world")
	if created.StoryFrame != "Escalate tensions naturally." || created.WritingStyle != "Dry wit with short sentences." {
		t.Fatalf("created World fields = (%q, %q)", created.StoryFrame, created.WritingStyle)
	}
}

// [docs/specs/worlds.md] SCENARIO: 28
func TestWorldStartPremiseRoundTripsThroughWorldForm(t *testing.T) {
	t.Parallel()
	w := seedWorld("prem_world", "Premise World", world.ModeInteractiveFiction, world.PerspectiveSecond)
	w.Scenarios[0].StartPremise = "{{user}} came alone and knows nobody."
	a := appWithSingleWorld(t, w)

	scnJSON, err := world.FormatScenariosJSON(w.Scenarios)
	if err != nil {
		t.Fatal(err)
	}
	postExpectEmpty200(t, a, "/worlds/prem_world", worldFormValues("prem_world", "Premise World", "scenarios_json", scnJSON))

	stored := storedWorld(t, a, "prem_world")
	if len(stored.Scenarios) != 1 || stored.Scenarios[0].StartPremise != "{{user}} came alone and knows nobody." {
		t.Fatalf("stored Scenarios = %+v", stored.Scenarios)
	}
	editHTML := getHTML(t, a, "/worlds/prem_world/edit")
	if !strings.Contains(editHTML, "came alone and knows nobody.") {
		t.Fatalf("edit form missing start_premise in scenarios_json:\n%s", editHTML)
	}
}

// [docs/specs/worlds.md] SCENARIO: 34
func TestWorldCreateUnsafeKeyAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())

	for _, badKey := range []string{"bad/key", "bad?key", "bad#key", "bad%key", "bad key", "BadKey", "1world"} {
		t.Run(badKey, func(t *testing.T) {
			rec := a.Post("/worlds", worldFormValues(badKey, "Typed Name"))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("POST /worlds key=%q status = %d, want 400: %s", badKey, rec.Code, rec.Body)
			}
			line := errorFragmentFirstLine(t, rec.Body.String())
			if !strings.HasPrefix(line, `The World "Typed Name" was not created:`) || !strings.Contains(line, "World key") {
				t.Fatalf("key=%q first line = %q", badKey, line)
			}
			if _, err := a.Worlds.Get(context.Background(), ident.WorldKey(badKey)); err == nil {
				t.Fatalf("unsafe key %q was stored", badKey)
			}
			if strings.Contains(a.Screen("worlds"), "Typed Name") {
				t.Fatalf("unsafe key %q appeared in worlds screen", badKey)
			}
		})
	}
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

	withoutHallMap, err := world.FormatMapJSON(world.Map{
		ID:      "overworld",
		Name:    "Overworld",
		Regions: []world.Region{{ID: "r1", Name: "R1", Rooms: []world.Room{{ID: "cellar", Name: "Wine Cellar"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := a.Post("/worlds/keep_map", worldFormValues("keep_map", "Typed Name", "map_json", withoutHallMap))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST removing active room = %d, want 400: %s", rec.Code, rec.Body)
	}
	line := errorFragmentFirstLine(t, rec.Body.String())
	if !strings.HasPrefix(line, `The World "Typed Name" was not saved:`) ||
		!strings.Contains(line, "Great Hall") || !strings.Contains(line, "hall") || !strings.Contains(line, "Courtyard Game") {
		t.Fatalf("unexpected 400 line: %q", line)
	}
	if got, gerr := a.Worlds.Get(context.Background(), "keep_map"); gerr != nil || len(got.Map.Rooms()) != 2 {
		t.Fatalf("refused update altered map rooms: (%+v, %v)", got.Map.Rooms(), gerr)
	}

	keepHallOnlyMap, err := world.FormatMapJSON(world.Map{
		ID:      "overworld",
		Name:    "Overworld",
		Regions: []world.Region{{ID: "r1", Name: "R1", Rooms: []world.Room{{ID: "hall", Name: "Great Hall"}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	postExpectEmpty200(t, a, "/worlds/keep_map", worldFormValues("keep_map", "Typed Name", "map_json", keepHallOnlyMap))
	if got, gerr := a.Worlds.Get(context.Background(), "keep_map"); gerr != nil || len(got.Map.Rooms()) != 1 || got.Map.Rooms()[0].ID != "hall" {
		t.Fatalf("updated map rooms = (%+v, %v), want only hall", got.Map.Rooms(), gerr)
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

	postExpectEmpty200(t, a, "/worlds/keep_map", worldFormValues("keep_map", "Typed Name", "map_json", withoutHallMap))
	if got, gerr := a.Worlds.Get(context.Background(), "keep_map"); gerr != nil || len(got.Map.Rooms()) != 1 || got.Map.Rooms()[0].ID != "cellar" {
		t.Fatalf("updated map rooms with added Room = (%+v, %v), want cellar", got.Map.Rooms(), gerr)
	}
	contains(t, getHTML(t, a, "/worlds/keep_map/edit"), "Wine Cellar")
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

// [docs/specs/worlds.md] SCENARIO: 37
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

	postExpectEmpty200(t, a, "/worlds/world", worldFormValues("world", "World", "system_preset", "system_world"))
	if got := storedWorld(t, a, "world").SystemPreset; got != "system_world" {
		t.Fatalf("stored World SystemPreset = %q, want system_world", got)
	}
	editHTML := getHTML(t, a, "/worlds/world/edit")
	if !strings.Contains(editHTML, `>Mode default</option>`) {
		t.Fatalf("edit form lacks the Mode default option:\n%s", editHTML)
	}
	opts := optionsOf(t, editHTML, "system_preset")
	selectedPreset := ""
	hasWorld, hasQuantifier := false, false
	for _, o := range opts {
		if o.Selected {
			selectedPreset = o.Value
		}
		if o.Value == "system_world" {
			hasWorld = true
		}
		if o.Value == "quantifier_x" {
			hasQuantifier = true
		}
	}
	if selectedPreset != "system_world" || !hasWorld || hasQuantifier || opts[0].Value != "" || opts[0].Text != "Mode default" {
		t.Fatalf("system_preset options = %+v, selected = %q", opts, selectedPreset)
	}

	for _, tc := range []struct{ value, want string }{
		{"system_missing", "Preset not found: system_missing"},
		{"quantifier_x", "Quantifier X"},
		{"system_if_only", "Preset not allowed for novel mode: IF Only System"},
	} {
		body := postExpect400(t, a, "/worlds/world", worldFormValues("world", "World", "system_preset", tc.value))
		line := errorFragmentFirstLine(t, body)
		if !strings.HasPrefix(line, `The World "World" was not saved:`) || !strings.Contains(line, tc.want) {
			t.Errorf("system_preset %q refused with %q, want prefix and %q", tc.value, line, tc.want)
		}
	}
	if got := storedWorld(t, a, "world").SystemPreset; got != "system_world" {
		t.Fatalf("refused updates changed SystemPreset to %q", got)
	}

	postExpectEmpty200(t, a, "/worlds", worldFormValues("created_world", "Created World", "system_preset", "system_world"))
	if got := storedWorld(t, a, "created_world").SystemPreset; got != "system_world" {
		t.Fatalf("created World SystemPreset = %q, want system_world", got)
	}
	postExpectEmpty200(t, a, "/worlds/world", worldFormValues("world", "World", "system_preset", ""))
	if got := storedWorld(t, a, "world").SystemPreset; got != "" {
		t.Fatalf("cleared World SystemPreset = %q, want empty", got)
	}
}

// [docs/specs/worlds.md] SCENARIO: 38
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

// [docs/specs/worlds.md] SCENARIO: 39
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

// [docs/specs/worlds.md] SCENARIO: 40
func TestAWorldWithAnAbsentSystemPresetCanBeRenamedButNotChangeItsPresetOrMode(t *testing.T) {
	t.Parallel()
	w := seedWorld("absent_world", "Absent World", world.ModeNovel, world.PerspectiveThird)
	w.SystemPreset = "gone_world_system"
	a := appWithSingleWorld(t, w)

	postExpectEmpty200(t, a, "/worlds/absent_world", worldFormValues("absent_world", "Renamed World", "system_preset", "gone_world_system"))
	if got := storedWorld(t, a, "absent_world"); got.Name != "Renamed World" || got.SystemPreset != "gone_world_system" {
		t.Fatalf("renamed World = %q SystemPreset=%q, want Renamed World with gone_world_system", got.Name, got.SystemPreset)
	}

	body := postExpect400(t, a, "/worlds/absent_world", worldFormValues("absent_world", "Renamed World", "system_preset", "other_missing_system"))
	if line := errorFragmentFirstLine(t, body); !strings.Contains(line, "Preset not found: other_missing_system") {
		t.Errorf("changed absent preset error = %q, want Preset not found: other_missing_system", line)
	}
	body = postExpect400(t, a, "/worlds/absent_world", worldFormValues("absent_world", "Renamed World", "system_preset", "gone_world_system", "narrator_mode", "interactive_fiction"))
	if line := errorFragmentFirstLine(t, body); !strings.Contains(line, "Preset not found: gone_world_system") {
		t.Errorf("changed Mode with absent preset error = %q, want Preset not found: gone_world_system", line)
	}
	if got := storedWorld(t, a, "absent_world"); got.SystemPreset != "gone_world_system" {
		t.Fatalf("refused updates changed SystemPreset to %q", got.SystemPreset)
	}
}
