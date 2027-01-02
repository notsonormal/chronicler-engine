package scenarios_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/pages"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

func makePersona(worldKey ident.WorldKey, key ident.PersonaKey, name string) world.Persona {
	return world.Persona{
		Key:      key,
		WorldKey: worldKey,
		CardSheet: world.CardSheet{
			Name:            name,
			Description:     name + " desc",
			Personality:     name + " pers",
			Scenario:        name + " scen",
			ExampleDialogue: name + " dial",
			Secrets:         name + " sec",
		},
	}
}

type personaFormValues struct {
	Fields map[string]string
	Sub    string
}

func readPersonaEditForm(t *testing.T, a *harness.App, path string) personaFormValues {
	t.Helper()
	body := getHTML(t, a, path)
	fields, sub, err := pages.FormValues(body, "editor-dialog-sub")
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return personaFormValues{Fields: fields, Sub: sub}
}

func worldPersonaForm(t *testing.T, a *harness.App, worldKey ident.WorldKey, key ident.PersonaKey) personaFormValues {
	t.Helper()
	return readPersonaEditForm(t, a, fmt.Sprintf("/fragment/worlds/%s/personas/%s/edit", worldKey, key))
}

func freePersonaForm(t *testing.T, a *harness.App, key ident.PersonaKey) personaFormValues {
	t.Helper()
	return readPersonaEditForm(t, a, fmt.Sprintf("/fragment/personas/%s/edit", key))
}

// [docs/specs/personas.md] SCENARIO: 1
func TestCreatingWorldAndFreePersonasSavesFieldsTrimsNameAndDropsBlankInventoryLines(t *testing.T) {
	t.Parallel()
	w := seedWorld("redmist_estate", "Redmist Estate", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	before := baseRevision(t, a)
	rec := postMultipart(t, a, "/worlds/redmist_estate/personas", map[string]string{
		"key":              "clara_redmist",
		"name":             "  Clara Redmist  ",
		"colour":           " #7FD9FF ",
		"description":      "Heir to Redmist.",
		"personality":      "Sharp and guarded.",
		"scenario":         "Returns after seven years.",
		"example_dialogue": "\"Leave the lamp.\"",
		"secrets":          "Forged the will.",
		"headshot_image":   "data/images/clara_head.png",
		"profile_image":    "data/images/clara_prof.png",
		"inventory":        "\n  silver locket \n\n  brass key  \n",
	})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST world persona = %d %q, want empty 200", rec.Code, rec.Body)
	}
	expectBumped(t, a, before, rec)

	clara := worldPersonaForm(t, a, "redmist_estate", "clara_redmist")
	if !strings.Contains(clara.Sub, "World: Redmist Estate") ||
		clara.Fields["name"] != "Clara Redmist" ||
		clara.Fields["colour"] != "#7fd9ff" ||
		clara.Fields["description"] != "Heir to Redmist." ||
		clara.Fields["personality"] != "Sharp and guarded." ||
		clara.Fields["scenario"] != "Returns after seven years." ||
		clara.Fields["example_dialogue"] != `"Leave the lamp."` ||
		clara.Fields["secrets"] != "Forged the will." ||
		clara.Fields["headshot_image"] != "data/images/clara_head.png" ||
		clara.Fields["profile_image"] != "data/images/clara_prof.png" ||
		clara.Fields["inventory"] != "silver locket\nbrass key" {
		t.Fatalf("unexpected world persona form: %+v", clara)
	}

	before = baseRevision(t, a)
	freeRec := postMultipart(t, a, "/personas", map[string]string{
		"key":  "nomad_kai",
		"name": "  Nomad Kai  ",
	})
	if freeRec.Code != http.StatusOK || freeRec.Body.Len() != 0 {
		t.Fatalf("POST free persona = %d %q, want empty 200", freeRec.Code, freeRec.Body)
	}
	expectBumped(t, a, before, freeRec)

	kai := freePersonaForm(t, a, "nomad_kai")
	if !strings.Contains(kai.Sub, "Free Persona (no World)") ||
		kai.Fields["name"] != "Nomad Kai" ||
		kai.Fields["colour"] != "" ||
		kai.Fields["description"] != "" ||
		kai.Fields["personality"] != "" ||
		kai.Fields["scenario"] != "" ||
		kai.Fields["example_dialogue"] != "" ||
		kai.Fields["secrets"] != "" ||
		kai.Fields["headshot_image"] != "" ||
		kai.Fields["profile_image"] != "" ||
		kai.Fields["inventory"] != "" {
		t.Fatalf("unexpected free persona form: %+v", kai)
	}
}

// [docs/specs/personas.md] SCENARIO: 2
func TestCreatingPersonaRefusesBlankNameBadDuplicateAndDeletedSeedKeysAndSamePlaceNames(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	w2 := seedWorld("second_world", "Second World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1, w2}
		s.Characters = nil
		s.Personas = []world.Persona{
			makePersona("test", "test_resident", "Test Resident"),
			makePersona("", "test_player", "Test Player"),
			makePersona("", "removed_persona", "Removed Persona"),
		}
	}))
	if err := a.Personas.Delete(context.Background(), "", "removed_persona"); err != nil {
		t.Fatalf("delete removed_persona: %v", err)
	}

	assertRejected := func(label, path string, fields map[string]string) {
		t.Helper()
		rec := postMultipart(t, a, path, fields)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s (%s): status = %d %q, want 400", label, path, rec.Code, rec.Body)
		}
		if key := ident.PersonaKey(fields["key"]); key != "" && key != "test_resident" && key != "test_player" {
			if check := a.Get("/fragment" + path + "/" + string(key) + "/edit"); check.Code != http.StatusNotFound {
				t.Errorf("%s (%s): unexpectedly created %q (edit=%d)", label, path, key, check.Code)
			}
		}
	}

	for _, path := range []string{"/worlds/test/personas", "/personas"} {
		for _, blank := range []string{"", "   \t\n "} {
			assertRejected("blank name", path, map[string]string{"key": "valid_new_key", "name": blank})
		}
		for _, badKey := range []string{"BadKey", "9lives", "_lead", "bad-key", strings.Repeat("a", 65), ""} {
			assertRejected("bad key "+badKey, path, map[string]string{"key": badKey, "name": "Valid Name"})
		}
		assertRejected("deleted seed key", path, map[string]string{"key": "removed_persona", "name": "Other Name"})
		for _, badColour := range []string{"red", "#fff", "#12345g"} {
			assertRejected("bad colour "+badColour, path, map[string]string{"key": "bad_colour_pers", "name": "Unique Colour Name", "colour": badColour})
		}
	}
	assertRejected("dup world vs free key", "/worlds/test/personas", map[string]string{"key": "test_player", "name": "Unique World Name"})
	assertRejected("dup free vs world key", "/personas", map[string]string{"key": "test_resident", "name": "Unique Free Name"})
	assertRejected("dup world name", "/worlds/test/personas", map[string]string{"key": "unique_world_key", "name": "  test resident  "})
	assertRejected("dup free name", "/personas", map[string]string{"key": "unique_free_key", "name": "  test player  "})

	otherRec := postMultipart(t, a, "/worlds/second_world/personas", map[string]string{
		"key":  "other_resident",
		"name": "Test Resident",
	})
	freeRec := postMultipart(t, a, "/personas", map[string]string{
		"key":  "free_resident",
		"name": "Test Resident",
	})
	if otherRec.Code != http.StatusOK || freeRec.Code != http.StatusOK {
		t.Fatalf("cross-place same name failed: other=%d %q, free=%d %q", otherRec.Code, otherRec.Body, freeRec.Code, freeRec.Body)
	}
	if p := worldPersonaForm(t, a, "second_world", "other_resident"); !strings.Contains(p.Sub, "World: Second World") || p.Fields["name"] != "Test Resident" {
		t.Fatalf("unexpected other_resident: %+v", p)
	}
	if p := freePersonaForm(t, a, "free_resident"); !strings.Contains(p.Sub, "Free Persona (no World)") || p.Fields["name"] != "Test Resident" {
		t.Fatalf("unexpected free_resident: %+v", p)
	}
}

// [docs/specs/personas.md] SCENARIO: 3
func TestEditingPersonaSavesUpdatesKeepsKeyRefusesDuplicateAndReachesGameCalls(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.WithGame("test", "test_player"), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = nil
		s.Personas = []world.Persona{
			makePersona("", "test_player", "Test Player"),
			makePersona("", "wanderer", "Wanderer"),
			makePersona("", "copy", "Copy"),
			makePersona("test", "local_guide", "Local Guide"),
			makePersona("test", "gate_warden", "Gate Warden"),
		}
		for i := range s.Presets {
			if s.Presets[i].ID == "impersonate_default" {
				s.Presets[i].Role = "Write as {{user}}.\n{{persona_description}}"
			}
		}
	}))

	before := baseRevision(t, a)
	rec := postMultipart(t, a, "/personas/test_player", map[string]string{
		"key":              "hijack",
		"name":             "  Captain Rowan  ",
		"description":      "ROWAN_DESC_MARK",
		"personality":      "ROWAN_PERS_MARK",
		"scenario":         "ROWAN_SCEN_MARK",
		"example_dialogue": "ROWAN_DIAL_MARK",
		"secrets":          "ROWAN_SECR_MARK",
		"inventory":        " compass \n\n spyglass ",
		"headshot_image":   "data/images/rowan_head.png",
		"profile_image":    "data/images/rowan_prof.png",
	})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST edit free persona = %d %q, want empty 200", rec.Code, rec.Body)
	}
	expectBumped(t, a, before, rec)

	rowan := freePersonaForm(t, a, "test_player")
	if rowan.Fields["key"] != "test_player" || rowan.Fields["name"] != "Captain Rowan" ||
		rowan.Fields["description"] != "ROWAN_DESC_MARK" ||
		rowan.Fields["headshot_image"] != "data/images/rowan_head.png" ||
		rowan.Fields["profile_image"] != "data/images/rowan_prof.png" ||
		rowan.Fields["inventory"] != "compass\nspyglass" {
		t.Fatalf("unexpected updated test_player: %+v", rowan)
	}
	if check := a.Get("/fragment/personas/hijack/edit"); check.Code != http.StatusNotFound {
		t.Fatalf("hijack key edit = %d, want 404", check.Code)
	}

	seen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "Rowan steps forward."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"current_room":"start","characters_present":[]}`})
	a.Run("I check my compass.")

	var actionPrompt string
	for _, req := range a.Model.Requests()[seen:] {
		if mock.KindOf(req) == "narration" {
			actionPrompt = narratorPromptText(req)
		}
	}
	for _, mark := range []string{"Captain Rowan", "ROWAN_DESC_MARK", "ROWAN_PERS_MARK", "ROWAN_SCEN_MARK"} {
		if !strings.Contains(actionPrompt, mark) {
			t.Errorf("action prompt missing %s\n%s", mark, actionPrompt)
		}
	}

	impSeen := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "I keep the secret close."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"current_room":"start","characters_present":[]}`})
	a.Run("/impersonate")

	var impPrompt string
	for _, req := range a.Model.Requests()[impSeen:] {
		if mock.KindOf(req) == "narration" {
			impPrompt = narratorPromptText(req)
		}
	}
	for _, mark := range []string{"Captain Rowan", "ROWAN_DESC_MARK", "ROWAN_DIAL_MARK", "ROWAN_SECR_MARK"} {
		if !strings.Contains(impPrompt, mark) {
			t.Errorf("impersonate prompt missing %s\n%s", mark, impPrompt)
		}
	}

	freeClash := postMultipart(t, a, "/personas/test_player", map[string]string{"name": "  wanderer  "})
	if freeClash.Code != http.StatusBadRequest {
		t.Fatalf("free name clash = %d %q, want 400", freeClash.Code, freeClash.Body)
	}
	if got := freePersonaForm(t, a, "test_player"); got.Fields["name"] != "Captain Rowan" {
		t.Fatalf("free persona mutated after 400: %+v", got)
	}

	before = baseRevision(t, a)
	worldEdit := postMultipart(t, a, "/worlds/test/personas/local_guide", map[string]string{
		"key":            "hijack_world_key",
		"name":           "  Senior Guide  ",
		"description":    "Knows every gate.",
		"inventory":      "\n lantern \n",
		"headshot_image": "data/images/guide_head.png",
	})
	if worldEdit.Code != http.StatusOK || worldEdit.Body.Len() != 0 {
		t.Fatalf("POST edit world persona = %d %q, want empty 200", worldEdit.Code, worldEdit.Body)
	}
	expectBumped(t, a, before, worldEdit)
	guide := worldPersonaForm(t, a, "test", "local_guide")
	if guide.Fields["key"] != "local_guide" || !strings.Contains(guide.Sub, "World: Test World") || guide.Fields["name"] != "Senior Guide" ||
		guide.Fields["description"] != "Knows every gate." || guide.Fields["headshot_image"] != "data/images/guide_head.png" ||
		guide.Fields["inventory"] != "lantern" {
		t.Fatalf("unexpected updated world persona: %+v", guide)
	}
	if check := a.Get("/fragment/worlds/test/personas/hijack_world_key/edit"); check.Code != http.StatusNotFound {
		t.Fatalf("hijack_world_key edit = %d, want 404", check.Code)
	}

	worldClash := postMultipart(t, a, "/worlds/test/personas/local_guide", map[string]string{"name": "  gate warden  "})
	if worldClash.Code != http.StatusBadRequest {
		t.Fatalf("world name clash = %d %q, want 400", worldClash.Code, worldClash.Body)
	}
	if got := worldPersonaForm(t, a, "test", "local_guide"); got.Fields["name"] != "Senior Guide" {
		t.Fatalf("world persona mutated after 400: %+v", got)
	}

	copyKeyEdit := postMultipart(t, a, "/personas/copy", map[string]string{"name": "  Copycat Prime  "})
	if copyKeyEdit.Code != http.StatusOK || copyKeyEdit.Body.Len() != 0 {
		t.Fatalf("POST /personas/copy = %d %q, want empty 200", copyKeyEdit.Code, copyKeyEdit.Body)
	}
	if got := freePersonaForm(t, a, "copy"); got.Fields["name"] != "Copycat Prime" {
		t.Fatalf("copy persona name = %q, want Copycat Prime", got.Fields["name"])
	}
}

// [docs/specs/personas.md] SCENARIO: 4
func TestPersonaFormsShowCardInventoryAndPortraitTabsWithoutRelationshipsOrTriggersAndListSeedImages(t *testing.T) {
	t.Parallel()
	w := seedWorld("redmist_estate", "Redmist Estate", world.ModeNovel, world.PerspectiveThird)
	seedDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(seedDir, "images"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seedDir, "images", "test_room.jpg"), makeJPEGBytes("room"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := harness.New(t, harness.NoGame(), harness.WithDataDir(seedDir), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = nil
		s.Personas = []world.Persona{
			makePersona("redmist_estate", "julian", "Julian"),
			makePersona("", "test_player", "Test Player"),
		}
	}))
	subDir := filepath.Join(a.DataDirs[0], "images", "death_flag")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "sub_portrait.png"), makePNGBytes("sub"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		path string
		key  string
	}{
		{"/fragment/worlds/redmist_estate/personas/julian/edit", "julian"},
		{"/fragment/personas/test_player/edit", "test_player"},
	} {
		rec := a.Get(tc.path)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %q", tc.path, rec.Code, rec.Body)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`data-dialog-tab="card"`,
			`data-dialog-tab="inventory"`,
			`data-dialog-tab="portrait"`,
			fmt.Sprintf(`name="key" value="%s" readonly`, tc.key),
			`data-path="data/images/death_flag/sub_portrait.png"`,
			`data-path="data/images/test_room.jpg"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q\n%s", tc.path, want, body)
			}
		}
		for _, forbidden := range []string{"Relationships", "Triggers"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("%s unexpectedly contains %q", tc.path, forbidden)
			}
		}
	}

	for _, path := range []string{"/fragment/worlds/redmist_estate/personas/new", "/fragment/personas/new"} {
		rec := a.Get(path)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %q", path, rec.Code, rec.Body)
		}
		if !strings.Contains(rec.Body.String(), "data-autokey") {
			t.Errorf("%s missing editable autokey input", path)
		}
	}
}

// [docs/specs/personas.md] SCENARIO: 5
func TestDeletingUnusedWorldOrFreePersonaRemovesItAndBlocksKeyReuse(t *testing.T) {
	t.Parallel()
	w := seedWorld("redmist_estate", "Redmist Estate", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{
			makePersona("redmist_estate", "julian", "Julian"),
			makePersona("", "wanderer", "Wanderer"),
		}
	})

	before := baseRevision(t, a)
	delWorld := a.Post("/worlds/redmist_estate/personas/julian/delete", url.Values{})
	if delWorld.Code != http.StatusOK || delWorld.Body.Len() != 0 {
		t.Fatalf("delete julian = %d %q", delWorld.Code, delWorld.Body)
	}
	expectBumped(t, a, before, delWorld)

	before = baseRevision(t, a)
	delFree := a.Post("/personas/wanderer/delete", url.Values{})
	if delFree.Code != http.StatusOK || delFree.Body.Len() != 0 {
		t.Fatalf("delete wanderer = %d %q", delFree.Code, delFree.Body)
	}
	expectBumped(t, a, before, delFree)

	if check := a.Get("/fragment/worlds/redmist_estate/personas/julian/edit"); check.Code != http.StatusNotFound {
		t.Errorf("world persona julian edit = %d, want 404", check.Code)
	}
	if check := a.Get("/fragment/personas/wanderer/edit"); check.Code != http.StatusNotFound {
		t.Errorf("free persona wanderer edit = %d, want 404", check.Code)
	}
	if rec := postMultipart(t, a, "/worlds/redmist_estate/personas", map[string]string{"key": "julian", "name": "Julian Reborn"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("reuse deleted world persona key = %d %q, want 400", rec.Code, rec.Body)
	}
	if rec := postMultipart(t, a, "/personas", map[string]string{"key": "wanderer", "name": "Wanderer Reborn"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("reuse deleted free persona key = %d %q, want 400", rec.Code, rec.Body)
	}
}

// [docs/specs/personas.md] SCENARIO: 6
func TestDeletingPersonaUsedByGamesIsRefusedWith400NamingThoseGames(t *testing.T) {
	t.Parallel()
	w := seedWorld("redmist_estate", "Redmist Estate", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{
			makePersona("redmist_estate", "julian", "Julian"),
			makePersona("", "test_player", "Test Player"),
		}
	})
	ctx := context.Background()
	for _, req := range []games.CreateRequest{
		{WorldKey: "redmist_estate", PersonaKey: "julian", DisplayName: "Redmist First"},
		{WorldKey: "redmist_estate", PersonaKey: "julian", DisplayName: "Redmist Second"},
		{WorldKey: "redmist_estate", PersonaKey: "test_player", DisplayName: "Free Play"},
	} {
		if _, err := a.Games.Create(ctx, req); err != nil {
			t.Fatal(err)
		}
	}

	worldDel := a.Post("/worlds/redmist_estate/personas/julian/delete", url.Values{})
	if worldDel.Code != http.StatusBadRequest ||
		!strings.Contains(worldDel.Body.String(), "Redmist First") ||
		!strings.Contains(worldDel.Body.String(), "Redmist Second") {
		t.Fatalf("delete in-use world persona = %d %q", worldDel.Code, worldDel.Body)
	}
	_ = worldPersonaForm(t, a, "redmist_estate", "julian")

	freeDel := a.Post("/personas/test_player/delete", url.Values{})
	if freeDel.Code != http.StatusBadRequest ||
		!strings.Contains(freeDel.Body.String(), "Free Play") {
		t.Fatalf("delete in-use free persona = %d %q", freeDel.Code, freeDel.Body)
	}
	_ = freePersonaForm(t, a, "test_player")
}

// [docs/specs/personas.md] SCENARIO: 7
func TestOpeningSavingOrDeletingGonePersonaOrMissingWorldAnswers404(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("redmist_estate", "Redmist Estate", world.ModeNovel, world.PerspectiveThird)
	w2 := seedWorld("ephemeral", "Ephemeral", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1, w2}
		s.Characters = nil
		s.Personas = []world.Persona{
			makePersona("redmist_estate", "julian", "Julian"),
			makePersona("", "wanderer", "Wanderer"),
			makePersona("ephemeral", "guest", "Guest"),
		}
	}))
	ctx := context.Background()
	if err := a.Personas.Delete(ctx, "redmist_estate", "julian"); err != nil {
		t.Fatal(err)
	}
	if err := a.Personas.Delete(ctx, "", "wanderer"); err != nil {
		t.Fatal(err)
	}
	if err := a.Worlds.Delete(ctx, "ephemeral"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		label string
		rec   *httptest.ResponseRecorder
		want  string
	}{
		{"GET edit julian", a.Get("/fragment/worlds/redmist_estate/personas/julian/edit"), "julian"},
		{"POST update julian", postMultipart(t, a, "/worlds/redmist_estate/personas/julian", map[string]string{"name": "Julian"}), "julian"},
		{"POST delete julian", a.Post("/worlds/redmist_estate/personas/julian/delete", url.Values{}), "julian"},
		{"GET edit wanderer", a.Get("/fragment/personas/wanderer/edit"), "wanderer"},
		{"POST update wanderer", postMultipart(t, a, "/personas/wanderer", map[string]string{"name": "Wanderer"}), "wanderer"},
		{"POST delete wanderer", a.Post("/personas/wanderer/delete", url.Values{}), "wanderer"},
		{"GET new ephemeral", a.Get("/fragment/worlds/ephemeral/personas/new"), "ephemeral"},
		{"GET edit ephemeral", a.Get("/fragment/worlds/ephemeral/personas/guest/edit"), "ephemeral"},
		{"POST create ephemeral", postMultipart(t, a, "/worlds/ephemeral/personas", map[string]string{"key": "new_p", "name": "New P"}), "ephemeral"},
		{"POST update ephemeral", postMultipart(t, a, "/worlds/ephemeral/personas/guest", map[string]string{"name": "Guest"}), "ephemeral"},
		{"POST delete ephemeral", a.Post("/worlds/ephemeral/personas/guest/delete", url.Values{}), "ephemeral"},
	} {
		if tc.rec.Code != http.StatusNotFound || !strings.Contains(tc.rec.Body.String(), tc.want) {
			t.Errorf("%s = %d %q, want 404 naming %q", tc.label, tc.rec.Code, tc.rec.Body, tc.want)
		}
	}
}

// [docs/specs/personas.md] SCENARIO: 8
func TestCreatedWorldPersonaAppearsInNewGameFormOfItsWorldOnlyAndEqualNamesCarryGroupLabel(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("test", "Alpha Test", world.ModeNovel, world.PerspectiveThird)
	w2 := seedWorld("second_world", "Second World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1, w2}
		s.Characters = nil
		s.Personas = []world.Persona{makePersona("test", "alpha_resident", "Alpha Resident")}
	}))
	if rec := postMultipart(t, a, "/worlds/second_world/personas", map[string]string{
		"key":  "lady_evelyn_world",
		"name": "Lady Evelyn",
	}); rec.Code != http.StatusOK {
		t.Fatalf("create world persona = %d %q", rec.Code, rec.Body)
	}
	if rec := postMultipart(t, a, "/personas", map[string]string{
		"key":  "lady_evelyn_free",
		"name": "Lady Evelyn",
	}); rec.Code != http.StatusOK {
		t.Fatalf("create free persona = %d %q", rec.Code, rec.Body)
	}

	firstForm := a.Get("/fragment/games/new").Body.String()
	worldGrpIdx := strings.Index(firstForm, `<optgroup label="World Personas"`)
	freeGrpIdx := strings.Index(firstForm, `<optgroup label="Free Personas"`)
	if worldGrpIdx < 0 || freeGrpIdx < 0 || freeGrpIdx <= worldGrpIdx {
		t.Fatalf("persona optgroup ordering wrong:\n%s", firstForm)
	}
	worldOpt := `<option value="lady_evelyn_world" data-worlds="[&#34;second_world&#34;]" data-description="" hidden>Lady Evelyn</option>`
	firstFreeOpt := `<option value="lady_evelyn_free" data-worlds="[&#34;test&#34;,&#34;second_world&#34;]" data-description="">Lady Evelyn</option>`
	if !strings.Contains(firstForm, worldOpt) {
		t.Errorf("expected hidden world option %s in:\n%s", worldOpt, firstForm)
	}
	if !strings.Contains(firstForm[freeGrpIdx:], firstFreeOpt) {
		t.Errorf("expected visible free option %s under Free Personas in:\n%s", firstFreeOpt, firstForm)
	}

	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "second_world", PersonaKey: "lady_evelyn_world"}); err != nil {
		t.Fatal(err)
	}
	secondForm := a.Get("/fragment/games/new").Body.String()
	worldGrpIdx2 := strings.Index(secondForm, `<optgroup label="World Personas"`)
	freeGrpIdx2 := strings.Index(secondForm, `<optgroup label="Free Personas"`)
	visibleWorldOpt := `<option value="lady_evelyn_world" data-worlds="[&#34;second_world&#34;]" data-description="" selected>Lady Evelyn</option>`
	secondFreeOpt := `<option value="lady_evelyn_free" data-worlds="[&#34;second_world&#34;,&#34;test&#34;]" data-description="">Lady Evelyn</option>`
	if !strings.Contains(secondForm[worldGrpIdx2:freeGrpIdx2], visibleWorldOpt) {
		t.Errorf("expected visible world option %s under World Personas in:\n%s", visibleWorldOpt, secondForm)
	}
	if !strings.Contains(secondForm[freeGrpIdx2:], secondFreeOpt) {
		t.Errorf("expected visible free option %s under Free Personas in:\n%s", secondFreeOpt, secondForm)
	}
}

// [docs/specs/personas.md] SCENARIO: 9
func TestUploadingPortraitIntoPersonaSlotStoresImageNamesItAndServesAtImagesHash(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	png := makePNGBytes("persona-head-png")
	webp := makeWebPBytes("persona-prof-webp")
	jpeg := makeJPEGBytes("persona-free-jpg")
	pngPath := catalogue.PathFor(sha256Hex(png))
	webpPath := catalogue.PathFor(sha256Hex(webp))
	jpegPath := catalogue.PathFor(sha256Hex(jpeg))

	worldRec := postMultipart(t, a, "/worlds/test/personas", map[string]string{
		"key":  "world_portrait",
		"name": "World Portrait",
	},
		uploadPart{field: "headshot_upload", filename: "h.png", contentType: "image/png", data: png},
		uploadPart{field: "profile_upload", filename: "p.webp", contentType: "image/webp", data: webp},
	)
	if worldRec.Code != http.StatusOK || worldRec.Body.Len() != 0 {
		t.Fatalf("create world persona with uploads = %d %q", worldRec.Code, worldRec.Body)
	}

	freeRec := postMultipart(t, a, "/personas", map[string]string{
		"key":  "free_portrait",
		"name": "Free Portrait",
	},
		uploadPart{field: "headshot_upload", filename: "f.jpg", contentType: "image/jpeg", data: jpeg},
	)
	if freeRec.Code != http.StatusOK || freeRec.Body.Len() != 0 {
		t.Fatalf("create free persona with upload = %d %q", freeRec.Code, freeRec.Body)
	}

	worldEdit := a.Get("/fragment/worlds/test/personas/world_portrait/edit").Body.String()
	if !strings.Contains(worldEdit, `name="headshot_image" value="`+pngPath+`"`) ||
		!strings.Contains(worldEdit, `name="profile_image" value="`+webpPath+`"`) {
		t.Fatalf("world edit missing upload slot paths:\n%s", worldEdit)
	}
	freeEdit := a.Get("/fragment/personas/free_portrait/edit").Body.String()
	if !strings.Contains(freeEdit, `name="headshot_image" value="`+jpegPath+`"`) {
		t.Fatalf("free edit missing upload slot path:\n%s", freeEdit)
	}
	for _, path := range []string{pngPath, webpPath, jpegPath} {
		if !strings.Contains(freeEdit, `data-path="`+path+`"`) {
			t.Errorf("free edit picker missing upload %s", path)
		}
	}

	for _, tc := range []struct {
		path string
		mime string
		data []byte
	}{
		{pngPath, world.ImagePNG, png},
		{webpPath, world.ImageWebP, webp},
		{jpegPath, world.ImageJPEG, jpeg},
	} {
		imgRec := a.Get(tc.path)
		if imgRec.Code != http.StatusOK ||
			imgRec.Header().Get("Content-Type") != tc.mime ||
			!bytes.Equal(imgRec.Body.Bytes(), tc.data) {
			t.Fatalf("GET %s = %d ct=%q len=%d", tc.path, imgRec.Code, imgRec.Header().Get("Content-Type"), imgRec.Body.Len())
		}
	}
}

// [docs/specs/personas.md] SCENARIO: 10
func TestPersonaRefusedFileTypeOrSizeAndFailedSaveStoreNothing(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{makePersona("", "shipped_tomb_persona", "Shipped Tomb Persona")}
	})
	if err := a.Personas.Delete(context.Background(), "", "shipped_tomb_persona"); err != nil {
		t.Fatal(err)
	}

	validPNG := makePNGBytes("should-not-persist-persona")
	validPath := catalogue.PathFor(sha256Hex(validPNG))
	missingPath := catalogue.PathFor(sha256Hex([]byte("never-stored-persona")))
	over21MB := bytes.Repeat([]byte{1}, catalogue.CardFormBodyLimitBytes+1024)

	for _, tc := range []struct {
		createPath string
		editPrefix string
		tag        string
	}{
		{"/worlds/test/personas", "/fragment/worlds/test/personas/", "w"},
		{"/personas", "/fragment/personas/", "f"},
	} {
		svgRec := postMultipart(t, a, tc.createPath, map[string]string{
			"key":  tc.tag + "_svg",
			"name": "SVG " + tc.tag,
		}, uploadPart{field: "profile_upload", filename: "bad.svg", contentType: "image/svg+xml", data: []byte("<svg></svg>")})
		if svgRec.Code != http.StatusBadRequest || !strings.Contains(svgRec.Body.String(), "profile picture") {
			t.Errorf("%s svg = %d %q", tc.createPath, svgRec.Code, svgRec.Body)
		}

		for _, refusal := range []struct {
			label string
			data  []byte
			want  string
		}{
			{"animated_png", scenarioAnimatedPNG(t), "animated images are not supported yet"},
			{"huge_pixels", testimages.FakePNGHeader(100000, 100000), "more than 40 million pixels"},
			{"damaged_png", validPNG[:20], "damaged or not a valid image"},
		} {
			rec := postMultipart(t, a, tc.createPath, map[string]string{
				"key":  tc.tag + "_" + refusal.label,
				"name": "Bad " + refusal.label + " " + tc.tag,
			}, uploadPart{field: "profile_upload", filename: "bad.png", data: refusal.data})
			if rec.Code != http.StatusBadRequest ||
				!strings.Contains(rec.Body.String(), "profile picture") ||
				!strings.Contains(rec.Body.String(), refusal.want) {
				t.Errorf("%s %s = %d %q, want 400 naming profile picture and %q", tc.createPath, refusal.label, rec.Code, rec.Body, refusal.want)
			}
		}

		bigRec := postMultipart(t, a, tc.createPath, map[string]string{
			"key":  tc.tag + "_big",
			"name": "Big " + tc.tag,
		}, uploadPart{field: "profile_upload", filename: "big.bin", data: over21MB})
		if bigRec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(bigRec.Body.String(), "21 MB") {
			t.Errorf("%s >21MB = %d %q", tc.createPath, bigRec.Code, bigRec.Body)
		}

		badKeyRec := postMultipart(t, a, tc.createPath, map[string]string{
			"key":  "BadKey",
			"name": "Bad Key " + tc.tag,
		}, uploadPart{field: "headshot_upload", filename: "ok.png", data: validPNG})
		if badKeyRec.Code != http.StatusBadRequest {
			t.Errorf("%s bad key = %d %q", tc.createPath, badKeyRec.Code, badKeyRec.Body)
		}

		missingRefRec := postMultipart(t, a, tc.createPath, map[string]string{
			"key":           tc.tag + "_missing_ref",
			"name":          "Missing Ref " + tc.tag,
			"profile_image": missingPath,
		})
		if missingRefRec.Code != http.StatusBadRequest || !strings.Contains(missingRefRec.Body.String(), "no longer stored") {
			t.Errorf("%s missing ref = %d %q", tc.createPath, missingRefRec.Code, missingRefRec.Body)
		}

		for _, key := range []string{tc.tag + "_svg", tc.tag + "_animated_png", tc.tag + "_huge_pixels", tc.tag + "_damaged_png", tc.tag + "_big", tc.tag + "_missing_ref"} {
			if rec := a.Get(tc.editPrefix + key + "/edit"); rec.Code != http.StatusNotFound {
				t.Errorf("refused persona %s unexpectedly exists: %d", key, rec.Code)
			}
		}
	}

	goneRec := postMultipart(t, a, "/personas/gone", map[string]string{
		"name": "Gone",
	}, uploadPart{field: "headshot_upload", filename: "ok.png", data: validPNG})
	if goneRec.Code != http.StatusNotFound {
		t.Fatalf("POST /personas/gone = %d %q, want 404", goneRec.Code, goneRec.Body)
	}
	for _, route := range []string{"/worlds/test/personas", "/personas"} {
		reservedRec := postMultipart(t, a, route, map[string]string{
			"key":  "shipped_tomb_persona",
			"name": "Reserved Persona",
		}, uploadPart{field: "headshot_upload", filename: "ok.png", data: validPNG})
		if reservedRec.Code != http.StatusBadRequest {
			t.Fatalf("POST %s reserved key + valid png = %d %q, want 400", route, reservedRec.Code, reservedRec.Body)
		}
	}
	if rec := a.Get(validPath); rec.Code != http.StatusNotFound {
		t.Fatalf("valid PNG from failed saves was stored: %d", rec.Code)
	}
	if newForm := getHTML(t, a, "/fragment/personas/new"); strings.Contains(newForm, `data-path="`+world.UploadedImagePrefix) {
		t.Fatalf("persona picker listed uploaded images after failed saves:\n%s", newForm)
	}
}

// [docs/specs/personas.md] SCENARIO: 11
func TestPersonaUploadIsDeletedWithLastCardThatNamesIt(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	webp := makeWebPBytes("shared-persona-upload")
	uploadPath := catalogue.PathFor(sha256Hex(webp))

	if rec := postMultipart(t, a, "/worlds/test/personas", map[string]string{
		"key":  "resident",
		"name": "Resident",
	}, uploadPart{field: "profile_upload", filename: "prof.webp", data: webp}); rec.Code != http.StatusOK {
		t.Fatalf("create resident = %d %q", rec.Code, rec.Body)
	}
	if rec := postMultipart(t, a, "/personas", map[string]string{
		"key":           "nomad",
		"name":          "Nomad",
		"profile_image": uploadPath,
	}); rec.Code != http.StatusOK {
		t.Fatalf("create nomad = %d %q", rec.Code, rec.Body)
	}

	if rec := a.Post("/worlds/test/personas/resident/delete", url.Values{}); rec.Code != http.StatusOK {
		t.Fatalf("delete resident = %d %q", rec.Code, rec.Body)
	}
	if rec := a.Get(uploadPath); rec.Code != http.StatusOK {
		t.Fatalf("GET upload after first delete = %d, want 200", rec.Code)
	}

	if rec := a.Post("/personas/nomad/delete", url.Values{}); rec.Code != http.StatusOK {
		t.Fatalf("delete nomad = %d %q", rec.Code, rec.Body)
	}
	if rec := a.Get(uploadPath); rec.Code != http.StatusOK {
		t.Fatalf("GET upload that an Undo can show again = %d, want 200", rec.Code)
	}
	deleteWorlds(t, a, "test")
	if rec := a.Get(uploadPath); rec.Code != http.StatusNotFound {
		t.Fatalf("GET upload after the history is gone = %d, want 404", rec.Code)
	}
	if newForm := getHTML(t, a, "/fragment/personas/new"); strings.Contains(newForm, `data-path="`+world.UploadedImagePrefix) {
		t.Fatalf("persona picker still lists deleted upload:\n%s", newForm)
	}
}

// [docs/specs/personas.md] SCENARIO: 12
func TestCopyingPersonaBetweenWorldAndFreeTakesFirstFreeSuffixAndLeavesRunningGameUnchanged(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_world", "Source World", world.ModeNovel, world.PerspectiveThird)
	dst := seedWorld("target_world", "Target World", world.ModeNovel, world.PerspectiveThird)
	third := seedWorld("third_world", "Third World", world.ModeNovel, world.PerspectiveThird)
	julian := world.Persona{
		Key:      "julian",
		WorldKey: "source_world",
		CardSheet: world.CardSheet{
			Name:            "Julian",
			Description:     "Quiet scholar.",
			Personality:     "Measured.",
			Scenario:        "Arrives by carriage.",
			ExampleDialogue: "Let us begin.",
			Secrets:         "Carries a cipher.",
			HeadshotImage:   "data/images/julian_head.png",
			ProfileImage:    "data/images/julian_prof.png",
			Inventory:       []string{"ledger", "quill"},
		},
	}
	wanderer := world.Persona{
		Key: "wanderer",
		CardSheet: world.CardSheet{
			Name:            "Wanderer",
			Description:     "Travels light.",
			Personality:     "Dry wit.",
			Scenario:        "Passing through.",
			ExampleDialogue: "Which road?",
			Secrets:         "Former courier.",
			HeadshotImage:   "data/images/wanderer_head.png",
			ProfileImage:    "data/images/wanderer_prof.png",
			Inventory:       []string{"cloak"},
		},
	}
	a := harness.New(t, harness.WithGame("source_world", "julian"), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, dst, third}
		s.Characters = nil
		s.Personas = []world.Persona{
			julian,
			wanderer,
			makePersona("", "julian_2", "Julian Two"),
			makePersona("", "julian_3", "Julian Three"),
		}
	}))
	if err := a.Personas.Delete(context.Background(), "", "julian_3"); err != nil {
		t.Fatal(err)
	}
	rowsBefore := a.Rows()

	worldDialog := a.Get("/fragment/worlds/source_world/personas/julian/copy")
	if worldDialog.Code != http.StatusOK {
		t.Fatalf("GET world copy dialog = %d %q", worldDialog.Code, worldDialog.Body)
	}
	worldBody := worldDialog.Body.String()
	for _, want := range []string{"Target World", "Third World", "Free Personas"} {
		if !strings.Contains(worldBody, want) {
			t.Errorf("world copy dialog missing %q", want)
		}
	}
	if strings.Contains(worldBody, `value="world:source_world"`) || strings.Contains(worldBody, ">Source World<") {
		t.Fatalf("world copy dialog must not offer Source World:\n%s", worldBody)
	}

	freeDialog := a.Get("/fragment/personas/wanderer/copy")
	if freeDialog.Code != http.StatusOK {
		t.Fatalf("GET free copy dialog = %d %q", freeDialog.Code, freeDialog.Body)
	}
	freeBody := freeDialog.Body.String()
	for _, want := range []string{"Source World", "Target World", "Third World"} {
		if !strings.Contains(freeBody, want) {
			t.Errorf("free copy dialog missing %q", want)
		}
	}
	if strings.Contains(freeBody, `value="free"`) {
		t.Fatalf("free copy dialog must not offer Free Personas target:\n%s", freeBody)
	}

	for _, tc := range []struct {
		postPath      string
		target        string
		wantWorld     ident.WorldKey
		wantWorldName string
		wantKey       ident.PersonaKey
		wantSel       string
		wantEdit      string
		wantDesc      string
		wantHead      string
		wantProf      string
		wantInvJoin   string
	}{
		{
			postPath:      "/worlds/source_world/personas/julian/copy",
			target:        "world:target_world",
			wantWorld:     "target_world",
			wantWorldName: "Target World",
			wantKey:       "julian_4",
			wantSel:       "world:target_world:persona:julian_4",
			wantEdit:      "/fragment/worlds/target_world/personas/julian_4/edit",
			wantDesc:      "Quiet scholar.",
			wantHead:      "data/images/julian_head.png",
			wantProf:      "data/images/julian_prof.png",
			wantInvJoin:   "ledger|quill",
		},
		{
			postPath:    "/worlds/source_world/personas/julian/copy",
			target:      "free",
			wantWorld:   "",
			wantKey:     "julian_5",
			wantSel:     "free:persona:julian_5",
			wantEdit:    "/fragment/personas/julian_5/edit",
			wantDesc:    "Quiet scholar.",
			wantHead:    "data/images/julian_head.png",
			wantProf:    "data/images/julian_prof.png",
			wantInvJoin: "ledger|quill",
		},
		{
			postPath:      "/personas/wanderer/copy",
			target:        "world:target_world",
			wantWorld:     "target_world",
			wantWorldName: "Target World",
			wantKey:       "wanderer_2",
			wantSel:       "world:target_world:persona:wanderer_2",
			wantEdit:      "/fragment/worlds/target_world/personas/wanderer_2/edit",
			wantDesc:      "Travels light.",
			wantHead:      "data/images/wanderer_head.png",
			wantProf:      "data/images/wanderer_prof.png",
			wantInvJoin:   "cloak",
		},
		{
			postPath:      "/personas/wanderer/copy",
			target:        "world:third_world",
			wantWorld:     "third_world",
			wantWorldName: "Third World",
			wantKey:       "wanderer_3",
			wantSel:       "world:third_world:persona:wanderer_3",
			wantEdit:      "/fragment/worlds/third_world/personas/wanderer_3/edit",
			wantDesc:      "Travels light.",
			wantHead:      "data/images/wanderer_head.png",
			wantProf:      "data/images/wanderer_prof.png",
			wantInvJoin:   "cloak",
		},
	} {
		rec := a.Post(tc.postPath, url.Values{"target": {tc.target}})
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Fatalf("POST %s (%s) = %d %q", tc.postPath, tc.target, rec.Code, rec.Body)
		}
		if rec.Header().Get("X-Chronicler-Copy-Selection") != tc.wantSel ||
			rec.Header().Get("X-Chronicler-Copy-Edit") != tc.wantEdit {
			t.Fatalf("headers = (%q, %q), want (%q, %q)",
				rec.Header().Get("X-Chronicler-Copy-Selection"),
				rec.Header().Get("X-Chronicler-Copy-Edit"),
				tc.wantSel, tc.wantEdit)
		}
		stored := readPersonaEditForm(t, a, tc.wantEdit)
		if tc.wantWorld == "" {
			if !strings.Contains(stored.Sub, "Free Persona (no World)") {
				t.Fatalf("expected free persona %s: %+v", tc.wantKey, stored)
			}
		} else if !strings.Contains(stored.Sub, "World: "+tc.wantWorldName) {
			t.Fatalf("expected world persona %s in %s (%s): %+v", tc.wantKey, tc.wantWorld, tc.wantWorldName, stored)
		}
		if stored.Fields["description"] != tc.wantDesc ||
			stored.Fields["headshot_image"] != tc.wantHead || stored.Fields["profile_image"] != tc.wantProf ||
			strings.ReplaceAll(stored.Fields["inventory"], "\n", "|") != tc.wantInvJoin {
			t.Fatalf("unexpected copied persona %s: %+v", tc.wantKey, stored)
		}
		editBody := a.Get(tc.wantEdit).Body.String()
		for _, want := range []string{
			fmt.Sprintf(`name="key" value="%s" readonly`, tc.wantKey),
			tc.wantDesc,
			tc.wantHead,
			tc.wantProf,
		} {
			if !strings.Contains(editBody, want) {
				t.Errorf("copy edit %s missing %q", tc.wantEdit, want)
			}
		}
	}

	if got := worldPersonaForm(t, a, "source_world", "julian"); !strings.Contains(got.Sub, "World: Source World") || got.Fields["name"] != "Julian" {
		t.Fatalf("source julian changed: %+v", got)
	}
	if got := freePersonaForm(t, a, "wanderer"); !strings.Contains(got.Sub, "Free Persona (no World)") || got.Fields["name"] != "Wanderer" {
		t.Fatalf("source wanderer changed: %+v", got)
	}
	if len(a.Rows()) != len(rowsBefore) {
		t.Fatalf("running game story changed: before=%d after=%d", len(rowsBefore), len(a.Rows()))
	}
}

// [docs/specs/personas.md] SCENARIO: 13
func TestPersonaCopyRefusesOwnPlaceNameClashesMissingRecordsAndInvalidSource(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_world", "Source World", world.ModeNovel, world.PerspectiveThird)
	clash := seedWorld("clash_world", "Target Clash World", world.ModeNovel, world.PerspectiveThird)
	other := seedWorld("other_world", "Other World", world.ModeNovel, world.PerspectiveThird)
	goneWorld := seedWorld("gone_world", "Gone World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, clash, other, goneWorld}
		s.Characters = nil
		s.Personas = []world.Persona{
			makePersona("source_world", "julian", "Julian"),
			makePersona("source_world", "local", "Free Name"),
			makePersona("source_world", "broken", "   "),
			makePersona("source_world", "gone_persona", "Gone Persona"),
			makePersona("clash_world", "resident", "Julian"),
			makePersona("", "free_existing", "Free Name"),
			makePersona("", "wanderer", "Wanderer"),
			makePersona("", "broken_free", ""),
			makePersona("", "gone_free", "Gone Free"),
		}
	}))
	ctx := context.Background()
	for _, fn := range []func() error{
		func() error { return a.Personas.Delete(ctx, "source_world", "gone_persona") },
		func() error { return a.Personas.Delete(ctx, "", "gone_free") },
		func() error { return a.Worlds.Delete(ctx, "gone_world") },
	} {
		if err := fn(); err != nil {
			t.Fatal(err)
		}
	}

	if rec := a.Post("/worlds/source_world/personas/julian/copy", url.Values{"target": {"world:source_world"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("world persona copy to own world = %d %q, want 400", rec.Code, rec.Body)
	}
	if rec := a.Post("/personas/wanderer/copy", url.Values{"target": {"free"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("free persona copy to free = %d %q, want 400", rec.Code, rec.Body)
	}

	clashWorld := a.Post("/worlds/source_world/personas/julian/copy", url.Values{"target": {"world:clash_world"}})
	if clashWorld.Code != http.StatusBadRequest ||
		!strings.Contains(clashWorld.Body.String(), "Julian") ||
		!strings.Contains(clashWorld.Body.String(), "Target Clash World") {
		t.Fatalf("copy clash to world = %d %q", clashWorld.Code, clashWorld.Body)
	}
	clashFree := a.Post("/worlds/source_world/personas/local/copy", url.Values{"target": {"free"}})
	if clashFree.Code != http.StatusBadRequest ||
		!strings.Contains(clashFree.Body.String(), "Free Name") ||
		!strings.Contains(clashFree.Body.String(), "Free Personas") {
		t.Fatalf("copy clash to free = %d %q", clashFree.Code, clashFree.Body)
	}

	for _, path := range []string{"/worlds/source_world/personas/broken/copy", "/personas/broken_free/copy"} {
		rec := a.Post(path, url.Values{"target": {"world:other_world"}})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Name cannot be empty") {
			t.Errorf("copy blank-named %s = %d %q, want 400 naming empty name", path, rec.Code, rec.Body)
		}
	}

	for _, tc := range []struct {
		label string
		rec   *httptest.ResponseRecorder
		want  string
	}{
		{"copy missing source world", a.Post("/worlds/no_world/personas/julian/copy", url.Values{"target": {"world:other_world"}}), "no_world"},
		{"copy deleted source world", a.Post("/worlds/gone_world/personas/julian/copy", url.Values{"target": {"world:other_world"}}), "gone_world"},
		{"copy missing world persona", a.Post("/worlds/source_world/personas/no_persona/copy", url.Values{"target": {"world:other_world"}}), "no_persona"},
		{"copy deleted world persona", a.Post("/worlds/source_world/personas/gone_persona/copy", url.Values{"target": {"world:other_world"}}), "gone_persona"},
		{"copy missing free persona", a.Post("/personas/no_free/copy", url.Values{"target": {"world:other_world"}}), "no_free"},
		{"copy deleted free persona", a.Post("/personas/gone_free/copy", url.Values{"target": {"world:other_world"}}), "gone_free"},
		{"copy missing target world", a.Post("/worlds/source_world/personas/julian/copy", url.Values{"target": {"world:no_target"}}), "no_target"},
		{"copy deleted target world", a.Post("/worlds/source_world/personas/julian/copy", url.Values{"target": {"world:gone_world"}}), "gone_world"},
		{"dialog missing world", a.Get("/fragment/worlds/no_world/personas/julian/copy"), "no_world"},
		{"dialog deleted world", a.Get("/fragment/worlds/gone_world/personas/julian/copy"), "gone_world"},
		{"dialog deleted world persona", a.Get("/fragment/worlds/source_world/personas/gone_persona/copy"), "gone_persona"},
		{"dialog deleted free persona", a.Get("/fragment/personas/gone_free/copy"), "gone_free"},
	} {
		if tc.rec.Code != http.StatusNotFound || !strings.Contains(tc.rec.Body.String(), tc.want) {
			t.Errorf("%s = %d %q, want 404 naming %q", tc.label, tc.rec.Code, tc.rec.Body, tc.want)
		}
	}
}

// [docs/specs/personas.md] SCENARIO: 14
func TestOneWorldInstallOffersSubmittableFreePersonasCopyTarget(t *testing.T) {
	t.Parallel()
	w := seedWorld("lone_world", "Lone World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{makePersona("lone_world", "julian", "Julian")}
	})

	dialogRec := a.Get("/fragment/worlds/lone_world/personas/julian/copy")
	if dialogRec.Code != http.StatusOK {
		t.Fatalf("GET copy dialog = %d %q", dialogRec.Code, dialogRec.Body)
	}
	body := dialogRec.Body.String()
	wantOpt := `<option value="free">Free Personas</option>`
	if !strings.Contains(body, wantOpt) || strings.Count(body, "<option ") != 1 {
		t.Fatalf("expected single Free Personas option in:\n%s", body)
	}

	copyRec := a.Post("/worlds/lone_world/personas/julian/copy", url.Values{"target": {"free"}})
	if copyRec.Code != http.StatusOK {
		t.Fatalf("POST copy to free = %d %q", copyRec.Code, copyRec.Body)
	}
	if copyRec.Header().Get("X-Chronicler-Copy-Selection") != "free:persona:julian_2" ||
		copyRec.Header().Get("X-Chronicler-Copy-Edit") != "/fragment/personas/julian_2/edit" {
		t.Fatalf("unexpected headers: sel=%q edit=%q",
			copyRec.Header().Get("X-Chronicler-Copy-Selection"),
			copyRec.Header().Get("X-Chronicler-Copy-Edit"))
	}
	copied := freePersonaForm(t, a, "julian_2")
	if !strings.Contains(copied.Sub, "Free Persona (no World)") || copied.Fields["name"] != "Julian" {
		t.Fatalf("unexpected copied persona: %+v", copied)
	}
}
