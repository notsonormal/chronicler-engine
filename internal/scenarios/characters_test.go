package scenarios_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

type uploadPart struct {
	field       string
	filename    string
	contentType string
	data        []byte
}

func makePNGBytes(tag string) []byte {
	return testimages.PNG(tag)
}

func makeJPEGBytes(tag string) []byte {
	return testimages.JPEG(tag)
}

func makeWebPBytes(tag string) []byte {
	return testimages.WebP(tag)
}

func padPNGToSize(base []byte, size int) []byte {
	const chunkOverhead = 12
	chunkDataLen := size - len(base) - chunkOverhead
	if chunkDataLen < 5 {
		panic("padPNGToSize: base is already too close to the target size")
	}
	chunk := make([]byte, 0, chunkOverhead+chunkDataLen)
	chunk = binary.BigEndian.AppendUint32(chunk, uint32(chunkDataLen))
	chunk = append(chunk, []byte("tEXt")...)
	chunk = append(chunk, []byte("pad\x00")...)
	chunk = append(chunk, bytes.Repeat([]byte{'x'}, chunkDataLen-4)...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	iend := bytes.LastIndex(base, []byte("\x00\x00\x00\x00IEND"))
	if iend < 0 {
		panic("padPNGToSize: no IEND chunk")
	}
	out := make([]byte, 0, size)
	out = append(out, base[:iend]...)
	out = append(out, chunk...)
	out = append(out, base[iend:]...)
	if len(out) != size {
		panic("padPNGToSize: wrong output size")
	}
	return out
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func postMultipart(t *testing.T, a *harness.App, path string, fields map[string]string, files ...uploadPart) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("WriteField(%s): %v", k, err)
		}
	}
	for _, f := range files {
		hdr := make(textproto.MIMEHeader)
		hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, f.field, f.filename))
		if f.contentType != "" {
			hdr.Set("Content-Type", f.contentType)
		} else {
			hdr.Set("Content-Type", "application/octet-stream")
		}
		part, err := mw.CreatePart(hdr)
		if err != nil {
			t.Fatalf("CreatePart(%s): %v", f.field, err)
		}
		if _, err := part.Write(f.data); err != nil {
			t.Fatalf("Write(%s): %v", f.field, err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("Close multipart: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := a.Do(req)
	return rec
}

func redmistWorld() world.World {
	w := seedWorld("redmist_estate", "Redmist Estate", world.ModeNovel, world.PerspectiveThird)
	w.Triggers = []world.Trigger{
		{
			Key:         "gabriella_intro",
			CharacterID: "gabriella",
			Narration:   &world.TriggerNarration{Name: "Gabriella Introduction", Direction: "She enters."},
		},
		{
			Key:         "gabriella_silent_flag",
			CharacterID: "gabriella",
		},
	}
	return w
}

func makeChar(worldKey ident.WorldKey, id ident.CharacterID, name string, rels ...world.Relationship) world.Character {
	return world.Character{
		WorldKey: worldKey,
		ID:       id,
		CardSheet: world.CardSheet{
			Name:          name,
			Description:   name + " desc",
			Personality:   name + " pers",
			Scenario:      name + " scen",
			Secrets:       name + " sec",
			Relationships: rels,
		},
	}
}

func seedGuestPersona(worldKey ident.WorldKey) world.Persona {
	return world.Persona{
		Key:      "guest",
		WorldKey: worldKey,
		CardSheet: world.CardSheet{
			Name: "Guest",
		},
	}
}

func requireChar(t *testing.T, a *harness.App, worldKey ident.WorldKey, id ident.CharacterID) world.Character {
	t.Helper()
	formCtx, err := a.Characters.EditContext(context.Background(), worldKey, id)
	if err != nil || formCtx.Character == nil {
		t.Fatalf("Character(%q, %q): %v", worldKey, id, err)
	}
	return *formCtx.Character
}

func baseRevision(t *testing.T, a *harness.App) uint64 {
	t.Helper()
	_, rev := a.Ledger.Changes()
	return uint64(rev)
}

func expectBumped(t *testing.T, a *harness.App, before uint64, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Header().Get("X-Revision") == "" {
		t.Fatalf("missing X-Revision header on %d", rec.Code)
	}
	_, after := a.Ledger.Changes()
	if uint64(after) <= before {
		t.Fatalf("revision did not bump: before=%d after=%d", before, after)
	}
}

// [docs/specs/characters.md] SCENARIO: 1
func TestCreatingACharacterSavesFieldsTrimsNameAndCleansInventoryAndRelationships(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{makeChar(w.Key, "gabriella", "Gabriella")}
		s.Personas = []world.Persona{seedGuestPersona(w.Key)}
	})

	before := baseRevision(t, a)
	rec := postMultipart(t, a, "/worlds/redmist_estate/characters", map[string]string{
		"id":                 "elara_vance",
		"name":               "  Elara Vance  ",
		"colour":             " #FF9ECB ",
		"description":        "Keeper of lanterns.",
		"personality":        "Measured and sharp.",
		"scenario":           "Arrives at dusk.",
		"example_dialogue":   "\"Mind the threshold.\"",
		"secrets":            "Carries the brass key.",
		"headshot_image":     "data/images/gabriella_headshot.png",
		"profile_image":      "data/images/gabriella.png",
		"inventory":          "\n  silver ring \n\n  lantern  \n",
		"relationships_json": `[{"with":"   ","static":"   "},{"with":"gabriella","static":"Old rival."}]`,
	})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST create = %d %q, want empty 200", rec.Code, rec.Body)
	}
	expectBumped(t, a, before, rec)

	got := requireChar(t, a, "redmist_estate", "elara_vance")
	if got.Name != "Elara Vance" ||
		got.Colour != "#ff9ecb" ||
		got.Description != "Keeper of lanterns." ||
		got.Personality != "Measured and sharp." ||
		got.Scenario != "Arrives at dusk." ||
		got.ExampleDialogue != `"Mind the threshold."` ||
		got.Secrets != "Carries the brass key." ||
		got.HeadshotImage != "data/images/gabriella_headshot.png" ||
		got.ProfileImage != "data/images/gabriella.png" {
		t.Fatalf("unexpected character fields: %+v", got)
	}
	if strings.Join(got.Inventory, "|") != "silver ring|lantern" {
		t.Fatalf("inventory = %#v, want [silver ring lantern]", got.Inventory)
	}
	if len(got.Relationships) != 1 || got.Relationships[0].With != "gabriella" || got.Relationships[0].Static != "Old rival." {
		t.Fatalf("relationships = %#v", got.Relationships)
	}
}

// [docs/specs/characters.md] SCENARIO: 2
func TestCreatingACharacterRefusesBlankNamesBadDuplicateAndDeletedSeedKeysAndDuplicateNames(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{
			makeChar(w.Key, "character_1", "Test Character"),
			makeChar(w.Key, "removed_seed", "Removed Seed"),
		}
	})
	if _, err := a.Characters.Delete(context.Background(), "test", "removed_seed"); err != nil {
		t.Fatalf("delete removed_seed: %v", err)
	}

	assertRejected := func(label string, fields map[string]string) {
		t.Helper()
		rec := postMultipart(t, a, "/worlds/test/characters", fields)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d %q, want 400", label, rec.Code, rec.Body)
		}
		if id := ident.CharacterID(fields["id"]); id != "" && id != "character_1" {
			if check := a.Get("/fragment/worlds/test/characters/" + string(id) + "/edit"); check.Code != http.StatusNotFound {
				t.Errorf("%s: unexpectedly created %q (edit=%d)", label, id, check.Code)
			}
		}
	}

	for _, blank := range []string{"", "   \t\n "} {
		assertRejected("blank name", map[string]string{"id": "new_char", "name": blank})
	}
	for _, badKey := range []string{"BadKey", "9lives", "_lead", "bad-key", strings.Repeat("a", 65), ""} {
		assertRejected("bad key "+badKey, map[string]string{"id": badKey, "name": "Valid Name"})
	}
	assertRejected("duplicate name", map[string]string{"id": "unique_key", "name": "  test character  "})
	assertRejected("duplicate key", map[string]string{"id": "character_1", "name": "Other Name"})
	assertRejected("deleted seed key", map[string]string{"id": "removed_seed", "name": "Other Name"})
	for _, badColour := range []string{"red", "#fff", "#12345g"} {
		assertRejected("bad colour "+badColour, map[string]string{"id": "bad_colour_char", "name": "Unique Name", "colour": badColour})
	}
}

// [docs/specs/characters.md] SCENARIO: 3
func TestEditingACharacterSavesUpdatesKeepsKeyAndPreservesMissingRelationships(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{
			makeChar(w.Key, "gabriella", "Gabriella", world.Relationship{With: "ghost_char", Static: "Long vanished."}),
			makeChar(w.Key, "carla", "Carla"),
		}
	})

	before := baseRevision(t, a)
	rec := postMultipart(t, a, "/worlds/redmist_estate/characters/gabriella", map[string]string{
		"id":                 "hijack",
		"name":               "  Gabriella Updated  ",
		"colour":             "#7FD9FF",
		"description":        "New description",
		"personality":        "New personality",
		"scenario":           "New scenario",
		"example_dialogue":   "New line",
		"secrets":            "New secret",
		"inventory":          " key \n\n fan ",
		"relationships_json": `[{"with":"ghost_char","static":"Still remembered."}]`,
	})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST edit = %d %q, want empty 200", rec.Code, rec.Body)
	}
	expectBumped(t, a, before, rec)

	got := requireChar(t, a, "redmist_estate", "gabriella")
	if got.ID != "gabriella" || got.Name != "Gabriella Updated" || got.Colour != "#7fd9ff" || got.Description != "New description" ||
		strings.Join(got.Inventory, "|") != "key|fan" ||
		len(got.Relationships) != 1 || got.Relationships[0].With != "ghost_char" || got.Relationships[0].Static != "Still remembered." {
		t.Fatalf("unexpected updated character: %+v", got)
	}
	if check := a.Get("/fragment/worlds/redmist_estate/characters/hijack/edit"); check.Code != http.StatusNotFound {
		t.Fatalf("hijack key edit = %d, want 404", check.Code)
	}

	clash := postMultipart(t, a, "/worlds/redmist_estate/characters/gabriella", map[string]string{
		"id":                 "gabriella",
		"name":               "Carla",
		"relationships_json": "[]",
	})
	if clash.Code != http.StatusBadRequest {
		t.Fatalf("name clash edit = %d %q, want 400", clash.Code, clash.Body)
	}
	after := requireChar(t, a, "redmist_estate", "gabriella")
	if after.Name != "Gabriella Updated" {
		t.Fatalf("character mutated after 400: %+v", after)
	}
}

// [docs/specs/characters.md] SCENARIO: 4
func TestRelationshipsRefuseSelfDuplicateBlankDescriptionBlankTargetAndMalformedJSON(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{
			makeChar(w.Key, "alpha", "Alpha"),
			makeChar(w.Key, "beta", "Beta"),
		}
	})

	cases := []struct {
		name string
		raw  string
	}{
		{"self", `[{"with":"alpha","static":"Knows herself."}]`},
		{"duplicate target", `[{"with":"beta","static":"One."},{"with":"beta","static":"Two."}]`},
		{"blank description", `[{"with":"beta","static":"   \t "}]`},
		{"blank target", `[{"with":"  ","static":"Missing target."}]`},
		{"malformed json", `{not-json`},
	}
	for _, tc := range cases {
		rec := postMultipart(t, a, "/worlds/test/characters/alpha", map[string]string{
			"name":               "Alpha",
			"description":        "Should not save",
			"relationships_json": tc.raw,
		})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d %q, want 400", tc.name, rec.Code, rec.Body)
		}
		got := requireChar(t, a, "test", "alpha")
		if got.Description != "Alpha desc" {
			t.Errorf("%s: stored character changed to %+v", tc.name, got)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 5
func TestEditAndCreateFormsShowPlainTextTriggersAndListSeedImagesRecursively(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	seedDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(seedDir, "images"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seedDir, "images", "test_room.jpg"), makeJPEGBytes("room"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := harness.New(t, harness.NoGame(), harness.WithDataDir(seedDir), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = []world.Character{
			makeChar(w.Key, "gabriella", "Gabriella", world.Relationship{With: "ghost_char", Static: "Missing friend."}),
		}
		s.Personas = nil
	}))
	subDir := filepath.Join(a.DataDirs[0], "images", "death_flag")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "sub_portrait.png"), makePNGBytes("sub"), 0o644); err != nil {
		t.Fatal(err)
	}

	editRec := a.Get("/fragment/worlds/redmist_estate/characters/gabriella/edit")
	if editRec.Code != http.StatusOK {
		t.Fatalf("GET edit = %d %q", editRec.Code, editRec.Body)
	}
	body := editRec.Body.String()
	for _, want := range []string{
		`name="id" value="gabriella" readonly`,
		`row-flag`,
		`ghost_char`,
		`Gabriella Introduction`,
		`Gabriella silent flag`,
		`Edit them in the World's Triggers group.`,
		`data-path="data/images/death_flag/sub_portrait.png"`,
		`data-path="data/images/test_room.jpg"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("edit form missing %q\n%s", want, body)
		}
	}
	if strings.Contains(body, "data-worlds-sel") {
		t.Fatalf("edit form must not contain data-worlds-sel trigger links:\n%s", body)
	}
	if imgRec := a.Get("/data/images/test_room.jpg"); imgRec.Code != http.StatusOK {
		t.Fatalf("GET seed dir image = %d, want 200", imgRec.Code)
	}

	newRec := a.Get("/fragment/worlds/redmist_estate/characters/new")
	if newRec.Code != http.StatusOK {
		t.Fatalf("GET new = %d %q", newRec.Code, newRec.Body)
	}
	newBody := newRec.Body.String()
	for _, want := range []string{
		`data-autokey`,
		`Save this Character first.`,
	} {
		if !strings.Contains(newBody, want) {
			t.Errorf("new form missing %q\n%s", want, newBody)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 6
func TestDeleteConfirmationStatesGamesTriggersAndRelationshipOwners(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{
			makeChar(w.Key, "gabriella", "Gabriella"),
			makeChar(w.Key, "carla", "Carla", world.Relationship{With: "gabriella", Static: "Tenses when she enters."}),
			makeChar(w.Key, "louise", "Louise"),
		}
		s.Personas = []world.Persona{seedGuestPersona(w.Key)}
	})
	for i := 0; i < 2; i++ {
		if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: w.Key, PersonaKey: "guest"}); err != nil {
			t.Fatal(err)
		}
	}

	gabRec := a.Get("/fragment/worlds/redmist_estate/characters/gabriella/delete")
	if gabRec.Code != http.StatusOK {
		t.Fatalf("GET delete gabriella = %d %q", gabRec.Code, gabRec.Body)
	}
	gabBody := gabRec.Body.String()
	for _, want := range []string{
		`<strong>2 Games</strong> in Redmist Estate keep playing without Gabriella.`,
		`<strong>Gabriella Introduction</strong>`,
		`<strong>Gabriella silent flag</strong>`,
		`will no longer fire`,
		`<strong>Carla</strong>`,
		`keep a missing Character name`,
	} {
		if !strings.Contains(gabBody, want) {
			t.Errorf("gabriella delete confirm missing %q\n%s", want, gabBody)
		}
	}

	louRec := a.Get("/fragment/worlds/redmist_estate/characters/louise/delete")
	if louRec.Code != http.StatusOK {
		t.Fatalf("GET delete louise = %d %q", louRec.Code, louRec.Body)
	}
	louBody := louRec.Body.String()
	for _, want := range []string{
		`<strong>2 Games</strong> in Redmist Estate keep playing without Louise.`,
		`Nothing else names this Character.`,
	} {
		if !strings.Contains(louBody, want) {
			t.Errorf("louise delete confirm missing %q\n%s", want, louBody)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 7
func TestDeletingACharacterWorksWithActiveGamesLeavesRefsIntactAndBlocksKeyReuse(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	w.Scenarios[0].Characters = []ident.CharacterID{"gabriella", "carla"}
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{
			makeChar(w.Key, "gabriella", "Gabriella"),
			makeChar(w.Key, "carla", "Carla", world.Relationship{With: "gabriella", Static: "Knows her."}),
		}
		s.Personas = []world.Persona{seedGuestPersona(w.Key)}
	})
	gid, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: w.Key, PersonaKey: "guest"})
	if err != nil {
		t.Fatal(err)
	}

	seeded := storedWorld(t, a, "redmist_estate").Triggers
	before := baseRevision(t, a)
	rec := a.Post("/worlds/redmist_estate/characters/gabriella/delete", url.Values{"name": {"Gabriella"}})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST delete = %d %q, want empty 200", rec.Code, rec.Body)
	}
	expectBumped(t, a, before, rec)

	if check := a.Get("/fragment/worlds/redmist_estate/characters/gabriella/edit"); check.Code != http.StatusNotFound {
		t.Fatalf("gabriella edit after delete = %d, want 404", check.Code)
	}
	if check := a.Get("/screen?parts=header,story-log&game=" + gid.String()); check.Code != http.StatusOK {
		t.Fatalf("active game screen after delete = %d %s", check.Code, check.Body)
	}
	if check := a.Get("/fragment/games/" + gid.String() + "/settings"); check.Code != http.StatusOK {
		t.Fatalf("active game settings after delete = %d %s", check.Code, check.Body)
	}
	storedW := storedWorld(t, a, "redmist_estate")
	if len(seeded) != 2 || !reflect.DeepEqual(storedW.Triggers, seeded) {
		t.Fatalf("triggers changed after delete: %+v", storedW.Triggers)
	}
	carla := requireChar(t, a, "redmist_estate", "carla")
	if len(carla.Relationships) != 1 || carla.Relationships[0].With != "gabriella" {
		t.Fatalf("carla relationship changed after delete: %+v", carla.Relationships)
	}

	a.Game = gid
	if present := debugStateJSON(t, a)["characters_present"]; !reflect.DeepEqual(present, []any{"gabriella", "carla"}) {
		t.Fatalf("the Game does not start with gabriella: %v", present)
	}
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":["carla"],"movement":{"destination":"Cellar"}}`})
	a.Run("look")
	if status := a.Status(); !strings.Contains(status, `data-status="idle"`) || strings.Contains(status, failure.LineContradiction) {
		t.Fatalf("the Action after the delete failed: %s", status)
	}
	after := debugStateJSON(t, a)
	if after["current_room_id"] != "added_cellar" || !reflect.DeepEqual(after["characters_present"], []any{"carla"}) {
		t.Fatalf("the Action after the delete did not update the state: %v", after)
	}

	reuse := postMultipart(t, a, "/worlds/redmist_estate/characters", map[string]string{
		"id":   "gabriella",
		"name": "Gabriella Returned",
	})
	if reuse.Code != http.StatusBadRequest {
		t.Fatalf("reusing deleted seed key = %d %q, want 400", reuse.Code, reuse.Body)
	}
}

// [docs/specs/characters.md] SCENARIO: 8
func TestEditingOrDeletingADeletedCharacterOrMissingWorldAnswers404(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{makeChar(w.Key, "gabriella", "Gabriella")}
	})
	if _, err := a.Characters.Delete(context.Background(), "redmist_estate", "gabriella"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		label string
		rec   *httptest.ResponseRecorder
	}{
		{"GET edit", a.Get("/fragment/worlds/redmist_estate/characters/gabriella/edit")},
		{"GET delete", a.Get("/fragment/worlds/redmist_estate/characters/gabriella/delete")},
		{"POST update", postMultipart(t, a, "/worlds/redmist_estate/characters/gabriella", map[string]string{"name": "Gabriella", "relationships_json": "[]"})},
		{"POST delete", a.Post("/worlds/redmist_estate/characters/gabriella/delete", url.Values{"name": {"Gabriella"}})},
	} {
		if tc.rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d %q, want 404", tc.label, tc.rec.Code, tc.rec.Body)
		}
		if body := tc.rec.Body.String(); !strings.Contains(body, "Gabriella") && !strings.Contains(body, "gabriella") {
			t.Errorf("%s: body does not name Gabriella/gabriella: %q", tc.label, body)
		}
	}

	for _, tc := range []struct {
		label string
		rec   *httptest.ResponseRecorder
	}{
		{"GET new missing world", a.Get("/fragment/worlds/no_such_world/characters/new")},
		{"POST create missing world", postMultipart(t, a, "/worlds/no_such_world/characters", map[string]string{"id": "x", "name": "X"})},
		{"POST update missing world", postMultipart(t, a, "/worlds/no_such_world/characters/x", map[string]string{"name": "X", "relationships_json": "[]"})},
		{"POST delete missing world", a.Post("/worlds/no_such_world/characters/x/delete", url.Values{"name": {"X"}})},
	} {
		if tc.rec.Code != http.StatusNotFound || !strings.Contains(tc.rec.Body.String(), "no_such_world") {
			t.Errorf("%s: status = %d %q, want 404 naming no_such_world", tc.label, tc.rec.Code, tc.rec.Body)
		}
	}
}

func narratorPromptText(req ports.ModelRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		b.WriteString(m.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

// [docs/specs/characters.md] SCENARIO: 9
func TestEditingACharacterReachesActionAndRetryPromptsOfARunningGame(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	w.Scenarios[0].Characters = []ident.CharacterID{"character_1"}
	a := harness.New(t, harness.WithGame("test", "guest"), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = []world.Character{
			makeChar(w.Key, "character_1", "Initial Name"),
			makeChar(w.Key, "partner", "Partner"),
		}
		s.Personas = []world.Persona{seedGuestPersona(w.Key)}
	}))

	rec := postMultipart(t, a, "/worlds/test/characters/character_1", map[string]string{
		"name":               "ACTION_NAME_MARK",
		"description":        "ACTION_DESC_MARK",
		"personality":        "ACTION_PERS_MARK",
		"scenario":           "ACTION_SCEN_MARK",
		"example_dialogue":   "ACTION_DIAL_MARK",
		"secrets":            "ACTION_SECR_MARK",
		"relationships_json": "[]",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("first edit = %d %q", rec.Code, rec.Body)
	}
	a.Model.Queue("narration", mock.Reply{Text: "First narration."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"current_room":"start","characters_present":["character_1"]}`})
	a.Run("I speak to her.")

	var actionPrompt string
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) == "narration" {
			actionPrompt = narratorPromptText(req)
		}
	}
	for _, mark := range []string{"ACTION_NAME_MARK", "ACTION_DESC_MARK", "ACTION_PERS_MARK", "ACTION_SCEN_MARK", "ACTION_DIAL_MARK", "ACTION_SECR_MARK"} {
		if !strings.Contains(actionPrompt, mark) {
			t.Errorf("action narrator prompt missing %s\n%s", mark, actionPrompt)
		}
	}

	seen := len(a.Model.Requests())
	rec = postMultipart(t, a, "/worlds/test/characters/character_1", map[string]string{
		"name":               "RETRY_NAME_MARK",
		"description":        "RETRY_DESC_MARK",
		"personality":        "RETRY_PERS_MARK",
		"scenario":           "RETRY_SCEN_MARK",
		"example_dialogue":   "RETRY_DIAL_MARK",
		"secrets":            "RETRY_SECR_MARK",
		"relationships_json": `[{"with":"partner","static":"RETRY_REL_MARK"}]`,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("second edit = %d %q", rec.Code, rec.Body)
	}
	a.Model.Queue("narration", mock.Reply{Text: "Retried narration."})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"current_room":"start","characters_present":["character_1"]}`})
	if code := postOnLastMessage(a, "/swipe/new"); code != http.StatusOK {
		t.Fatalf("POST /swipe/new = %d, want 200", code)
	}
	a.Done()

	var retryPrompt string
	for _, req := range a.Model.Requests()[seen:] {
		if mock.KindOf(req) == "narration" {
			retryPrompt = narratorPromptText(req)
		}
	}
	for _, mark := range []string{"RETRY_DESC_MARK", "RETRY_PERS_MARK", "RETRY_REL_MARK"} {
		if !strings.Contains(retryPrompt, mark) {
			t.Errorf("retry narrator prompt missing %s\n%s", mark, retryPrompt)
		}
	}
	for _, stale := range []string{"ACTION_DESC_MARK", "ACTION_PERS_MARK"} {
		if strings.Contains(retryPrompt, stale) {
			t.Errorf("retry narrator prompt still contains stale %s", stale)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 10
func TestUploadingAPortraitStoresServesAndShowsItInPortraitStrip(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	w.Scenarios[0].Characters = []ident.CharacterID{"character_1"}
	a := harness.New(t, harness.WithGame("test", "guest"), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w}
		s.Characters = []world.Character{makeChar(w.Key, "character_1", "Test Character")}
		s.Personas = []world.Persona{seedGuestPersona(w.Key)}
	}))

	png := makePNGBytes("headshot-png")
	webp := makeWebPBytes("profile-webp")
	pngHash, webpHash := sha256Hex(png), sha256Hex(webp)

	rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   "uploader",
		"name": "Uploader",
	},
		uploadPart{field: "headshot_upload", filename: "head.png", contentType: "image/png", data: png},
		uploadPart{field: "profile_upload", filename: "prof.webp", contentType: "image/webp", data: webp},
	)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("create uploader = %d %q", rec.Code, rec.Body)
	}

	editBody := a.Get("/fragment/worlds/test/characters/uploader/edit").Body.String()
	for _, want := range []string{catalogue.PathFor(pngHash), catalogue.PathFor(webpHash)} {
		if !strings.Contains(editBody, want) {
			t.Errorf("edit form missing %s", want)
		}
	}
	for _, tc := range []struct {
		hash string
		mime string
		data []byte
	}{
		{pngHash, world.ImagePNG, png},
		{webpHash, world.ImageWebP, webp},
	} {
		imgRec := a.Get(catalogue.PathFor(tc.hash))
		if imgRec.Code != http.StatusOK ||
			imgRec.Header().Get("Content-Type") != tc.mime ||
			!strings.Contains(imgRec.Header().Get("Cache-Control"), "immutable") ||
			imgRec.Header().Get("X-Content-Type-Options") != "nosniff" ||
			!bytes.Equal(imgRec.Body.Bytes(), tc.data) {
			t.Fatalf("GET /images/%s = %d headers=%v len=%d", tc.hash, imgRec.Code, imgRec.Header(), imgRec.Body.Len())
		}
	}

	jpeg := makeJPEGBytes("disguised-svg")
	jpegHash := sha256Hex(jpeg)
	upd := postMultipart(t, a, "/worlds/test/characters/character_1", map[string]string{
		"name":               "Test Character",
		"relationships_json": "[]",
	}, uploadPart{field: "headshot_upload", filename: "evil.svg", contentType: "image/svg+xml", data: jpeg})
	if upd.Code != http.StatusOK {
		t.Fatalf("upload spoofed jpeg = %d %q", upd.Code, upd.Body)
	}
	sidebar := a.Screen("visual-sidebar")
	if !strings.Contains(sidebar, catalogue.PathFor(jpegHash)) || !strings.Contains(sidebar, "Test Character") {
		t.Fatalf("portrait strip missing uploaded headshot:\n%s", sidebar)
	}
	if ct := a.Get(catalogue.PathFor(jpegHash)).Header().Get("Content-Type"); ct != world.ImageJPEG {
		t.Fatalf("spoofed .svg Content-Type = %q, want %q", ct, world.ImageJPEG)
	}

	tenMBBase := makePNGBytes("ten-mb")
	exact10MB := padPNGToSize(tenMBBase, catalogue.MaxImageBytes)
	bigHash := sha256Hex(tenMBBase)
	bigRec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   "ten_mb",
		"name": "Ten MB",
	}, uploadPart{field: "profile_upload", filename: "exact.png", contentType: "image/png", data: exact10MB})
	if bigRec.Code != http.StatusOK || a.Get(catalogue.PathFor(bigHash)).Code != http.StatusOK {
		t.Fatalf("exact 10 MB upload failed: %d %q", bigRec.Code, bigRec.Body)
	}

	keepRec := postMultipart(t, a, "/worlds/test/characters/uploader", map[string]string{
		"name":               "Uploader",
		"headshot_image":     catalogue.PathFor(pngHash),
		"profile_image":      catalogue.PathFor(webpHash),
		"relationships_json": "[]",
	},
		uploadPart{field: "headshot_upload", filename: "", data: nil},
		uploadPart{field: "profile_upload", filename: "", data: nil},
	)
	if keepRec.Code != http.StatusOK {
		t.Fatalf("keep uploads = %d %q", keepRec.Code, keepRec.Body)
	}
	editAfter := a.Get("/fragment/worlds/test/characters/uploader/edit").Body.String()
	if !strings.Contains(editAfter, catalogue.PathFor(pngHash)) || !strings.Contains(editAfter, catalogue.PathFor(webpHash)) {
		t.Fatalf("empty file parts wiped stored image paths")
	}
}

// [docs/specs/characters.md] SCENARIO: 11
func TestRefusedPortraitTypeOrSizeAndFailedSaveStoreNothing(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{makeChar(w.Key, "shipped_tomb", "Shipped Tomb")}
	})
	if _, err := a.Characters.Delete(context.Background(), w.Key, "shipped_tomb"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		label    string
		filename string
		data     []byte
	}{
		{"svg", "x.svg", []byte("<svg></svg>")},
		{"gif", "x.gif", []byte("GIF89a")},
		{"wave", "x.wav", []byte("RIFF\x24\x00\x00\x00WAVE")},
		{"text", "x.txt", []byte("hello world")},
		{"two_byte_jpeg", "x.jpg", []byte{0xFF, 0xD8}},
		{"empty named file", "empty.png", nil},
	} {
		rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
			"id":   "bad_" + strings.ReplaceAll(tc.label, " ", "_"),
			"name": "Bad " + tc.label,
		}, uploadPart{field: "headshot_upload", filename: tc.filename, data: tc.data})
		if rec.Code != http.StatusBadRequest ||
			!strings.Contains(rec.Body.String(), "headshot") ||
			!strings.Contains(rec.Body.String(), "PNG, JPEG or WebP") {
			t.Errorf("%s: got %d %q", tc.label, rec.Code, rec.Body)
		}
	}

	for _, tc := range []struct {
		label    string
		filename string
		data     []byte
		want     string
	}{
		{"animated_png", "anim.png", scenarioAnimatedPNG(t), "animated images are not supported yet"},
		{"animated_webp", "anim.webp", scenarioAnimatedWebP(t), "animated images are not supported yet"},
		{"huge_pixels", "huge.png", testimages.FakePNGHeader(100000, 100000), "more than 40 million pixels"},
		{"damaged_png", "broken.png", makePNGBytes("broken")[:20], "damaged or not a valid image"},
	} {
		rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
			"id":   "bad_" + tc.label,
			"name": "Bad " + tc.label,
		}, uploadPart{field: "headshot_upload", filename: tc.filename, data: tc.data})
		if rec.Code != http.StatusBadRequest ||
			!strings.Contains(rec.Body.String(), "headshot image") ||
			!strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%s: got %d %q, want 400 naming headshot image and %q", tc.label, rec.Code, rec.Body, tc.want)
		}
	}

	over10MB := append(makePNGBytes(""), bytes.Repeat([]byte{1}, catalogue.MaxImageBytes)...)
	overRec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   "over_ten",
		"name": "Over Ten",
	}, uploadPart{field: "profile_upload", filename: "huge.png", data: over10MB})
	if overRec.Code != http.StatusBadRequest || !strings.Contains(overRec.Body.String(), "10 MB") {
		t.Fatalf("over 10 MB = %d %q, want 400 naming 10 MB", overRec.Code, overRec.Body)
	}

	over21MB := bytes.Repeat([]byte{1}, catalogue.CardFormBodyLimitBytes+1024)
	body21Rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   "over_21",
		"name": "Over 21",
	}, uploadPart{field: "profile_upload", filename: "too_big.bin", data: over21MB})
	if body21Rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(body21Rec.Body.String(), "21 MB") {
		t.Fatalf("over 21 MB = %d %q, want 413 naming 21 MB", body21Rec.Code, body21Rec.Body)
	}

	validPNG := makePNGBytes("should-not-persist")
	validHash := sha256Hex(validPNG)
	blankName := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   "blank_name_char",
		"name": "   ",
	}, uploadPart{field: "headshot_upload", filename: "ok.png", data: validPNG})
	if blankName.Code != http.StatusBadRequest {
		t.Fatalf("blank name + valid png = %d %q, want 400", blankName.Code, blankName.Body)
	}

	missingChar := postMultipart(t, a, "/worlds/test/characters/gone", map[string]string{
		"name":               "Gone",
		"relationships_json": "[]",
	}, uploadPart{field: "headshot_upload", filename: "ok.png", data: validPNG})
	if missingChar.Code != http.StatusNotFound {
		t.Fatalf("missing char + valid png = %d %q, want 404", missingChar.Code, missingChar.Body)
	}

	missingHash := sha256Hex([]byte("never-uploaded"))
	missingRef := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":             "missing_ref_char",
		"name":           "Missing Ref",
		"headshot_image": catalogue.PathFor(missingHash),
	})
	if missingRef.Code != http.StatusBadRequest || !strings.Contains(missingRef.Body.String(), "no longer stored") {
		t.Fatalf("missing ref = %d %q, want 400 naming no longer stored", missingRef.Code, missingRef.Body)
	}

	reservedRec := postMultipart(t, a, "/worlds/test/characters", map[string]string{
		"id":   "shipped_tomb",
		"name": "Reserved Key",
	}, uploadPart{field: "headshot_upload", filename: "ok.png", data: validPNG})
	if reservedRec.Code != http.StatusBadRequest {
		t.Fatalf("reserved key + valid png = %d %q, want 400", reservedRec.Code, reservedRec.Body)
	}

	if rec := a.Get(catalogue.PathFor(validHash)); rec.Code != http.StatusNotFound {
		t.Fatalf("valid PNG from failed saves was stored: %d", rec.Code)
	}
	if newForm := getHTML(t, a, "/fragment/worlds/test/characters/new"); strings.Contains(newForm, `data-path="`+world.UploadedImagePrefix) {
		t.Fatalf("character picker listed uploaded images after failed saves:\n%s", newForm)
	}
	for _, key := range []string{"over_ten", "over_21", "blank_name_char", "missing_ref_char", "shipped_tomb", "bad_animated_png", "bad_animated_webp", "bad_huge_pixels", "bad_damaged_png"} {
		if rec := a.Get("/fragment/worlds/test/characters/" + key + "/edit"); rec.Code != http.StatusNotFound {
			t.Errorf("refused character %s unexpectedly exists: %d", key, rec.Code)
		}
	}
	if rec := a.Get(catalogue.PathFor(missingHash)); rec.Code != http.StatusNotFound {
		t.Fatalf("missing hash GET = %d, want 404", rec.Code)
	}
}

// [docs/specs/characters.md] SCENARIO: 12
func TestUnreferencedUploadIsDeletedAndSharedUploadStays(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	w2 := seedWorld("second_world", "Second World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1, w2}
		s.Characters = nil
		s.Personas = nil
	}))

	shared := makePNGBytes("shared-upload")
	sharedHash := sha256Hex(shared)
	sharedPath := catalogue.PathFor(sharedHash)
	if rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{"id": "uploader", "name": "Uploader"},
		uploadPart{field: "headshot_upload", filename: "s.png", data: shared}); rec.Code != http.StatusOK {
		t.Fatalf("create uploader = %d %q", rec.Code, rec.Body)
	}
	if rec := postMultipart(t, a, "/worlds/second_world/characters", map[string]string{"id": "twin", "name": "Twin", "headshot_image": sharedPath}); rec.Code != http.StatusOK {
		t.Fatalf("create twin = %d %q", rec.Code, rec.Body)
	}
	if err := storetest.SavePersona(context.Background(), a.Store, world.Persona{
		Key:       "keeper",
		CardSheet: world.CardSheet{Name: "Keeper", HeadshotImage: sharedPath},
	}); err != nil {
		t.Fatal(err)
	}
	if a.Get(sharedPath).Code != http.StatusOK {
		t.Fatal("shared image should be served")
	}

	if rec := postMultipart(t, a, "/worlds/test/characters/uploader", map[string]string{
		"name": "Uploader", "headshot_image": "", "relationships_json": "[]",
	}); rec.Code != http.StatusOK {
		t.Fatalf("clear uploader = %d %q", rec.Code, rec.Body)
	}
	if a.Get(sharedPath).Code != http.StatusOK {
		t.Fatal("shared image deleted while twin and keeper still name it")
	}
	if rec := a.Post("/worlds/second_world/characters/twin/delete", url.Values{"name": {"Twin"}}); rec.Code != http.StatusOK {
		t.Fatalf("delete twin = %d %q", rec.Code, rec.Body)
	}
	if a.Get(sharedPath).Code != http.StatusOK {
		t.Fatal("shared image deleted while keeper still names it")
	}
	if err := storetest.SavePersona(context.Background(), a.Store, world.Persona{
		Key:       "keeper",
		CardSheet: world.CardSheet{Name: "Keeper", HeadshotImage: "data/images/a.png"},
	}); err != nil {
		t.Fatal(err)
	}
	if a.Get(sharedPath).Code != http.StatusOK {
		t.Fatal("shared image deleted while the history of a World names it")
	}

	first := makePNGBytes("first")
	second := makeJPEGBytes("second")
	third := makeWebPBytes("third")
	p1, p2, p3 := catalogue.PathFor(sha256Hex(first)), catalogue.PathFor(sha256Hex(second)), catalogue.PathFor(sha256Hex(third))
	if rec := postMultipart(t, a, "/worlds/test/characters/uploader", map[string]string{"name": "Uploader", "relationships_json": "[]"},
		uploadPart{field: "headshot_upload", filename: "1.png", data: first},
		uploadPart{field: "profile_upload", filename: "2.jpg", data: second},
	); rec.Code != http.StatusOK {
		t.Fatalf("save 1+2 = %d %q", rec.Code, rec.Body)
	}
	if rec := postMultipart(t, a, "/worlds/test/characters/uploader", map[string]string{
		"name": "Uploader", "profile_image": p2, "relationships_json": "[]",
	}, uploadPart{field: "headshot_upload", filename: "3.webp", data: third}); rec.Code != http.StatusOK {
		t.Fatalf("save 3+keep2 = %d %q", rec.Code, rec.Body)
	}
	if a.Get(p1).Code != http.StatusOK || a.Get(p2).Code != http.StatusOK || a.Get(p3).Code != http.StatusOK {
		t.Fatalf("unexpected GC state after replace: p1=%d p2=%d p3=%d", a.Get(p1).Code, a.Get(p2).Code, a.Get(p3).Code)
	}

	if rec := a.Post("/worlds/test/characters/uploader/delete", url.Values{"name": {"Uploader"}}); rec.Code != http.StatusOK {
		t.Fatalf("delete uploader = %d %q", rec.Code, rec.Body)
	}
	for _, path := range []string{sharedPath, p1, p2, p3} {
		if a.Get(path).Code != http.StatusOK {
			t.Fatalf("%s deleted while the history of a World names it", path)
		}
	}
	deleteWorlds(t, a, "test", "second_world")
	for _, path := range []string{sharedPath, p1, p2, p3} {
		if a.Get(path).Code != http.StatusNotFound {
			t.Fatalf("%s should be gone with the last history that names it", path)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 13
func TestPortraitPickerListsUploadsAfterSeedImages(t *testing.T) {
	t.Parallel()
	w := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	png := makePNGBytes("picker-upload")
	uploadPath := catalogue.PathFor(sha256Hex(png))
	if rec := postMultipart(t, a, "/worlds/test/characters", map[string]string{"id": "uploader", "name": "Uploader"},
		uploadPart{field: "headshot_upload", filename: "p.png", data: png}); rec.Code != http.StatusOK {
		t.Fatalf("create uploader = %d %q", rec.Code, rec.Body)
	}

	body := a.Get("/fragment/worlds/test/characters/new").Body.String()
	slots := strings.Split(body, `data-slot-grid`)
	if len(slots) != 3 {
		t.Fatalf("expected 2 portrait slot grids, got %d", len(slots)-1)
	}
	for i, grid := range slots[1:] {
		seedIdx := strings.Index(grid, `data-path="data/images/a.png"`)
		upIdx := strings.Index(grid, fmt.Sprintf(`data-path="%s"`, uploadPath))
		if seedIdx < 0 || upIdx < 0 || upIdx <= seedIdx {
			t.Errorf("slot %d picker order wrong: seedIdx=%d upIdx=%d", i, seedIdx, upIdx)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 14
func TestDeletingAWorldDeletesUploadsOnlyItsCardsName(t *testing.T) {
	t.Parallel()
	w1 := seedWorld("test", "Test World", world.ModeNovel, world.PerspectiveThird)
	w2 := seedWorld("second_world", "Second World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{w1, w2}
		s.Characters = nil
		s.Personas = nil
	}))

	png := makePNGBytes("alone-png")
	jpeg := makeJPEGBytes("shared-jpg")
	webp := makeWebPBytes("resident-webp")
	pngImg := world.Image{Hash: sha256Hex(png), MIMEType: world.ImagePNG, Data: png}
	jpgImg := world.Image{Hash: sha256Hex(jpeg), MIMEType: world.ImageJPEG, Data: jpeg}
	webpImg := world.Image{Hash: sha256Hex(webp), MIMEType: world.ImageWebP, Data: webp}
	ctx := context.Background()
	for _, img := range []world.Image{pngImg, jpgImg, webpImg} {
		if err := storetest.PutImage(ctx, a.Store, img); err != nil {
			t.Fatal(err)
		}
	}
	pPNG, pJPG, pWebP := catalogue.PathFor(pngImg.Hash), catalogue.PathFor(jpgImg.Hash), catalogue.PathFor(webpImg.Hash)
	if err := storetest.SaveCharacter(ctx, a.Store, world.Character{WorldKey: "second_world", ID: "alone", CardSheet: world.CardSheet{Name: "Alone", HeadshotImage: pPNG}}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SaveCharacter(ctx, a.Store, world.Character{WorldKey: "second_world", ID: "shared", CardSheet: world.CardSheet{Name: "Shared", HeadshotImage: pJPG}}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SavePersona(ctx, a.Store, world.Persona{Key: "resident", WorldKey: "second_world", CardSheet: world.CardSheet{Name: "Resident", ProfileImage: pWebP}}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SaveCharacter(ctx, a.Store, world.Character{WorldKey: "test", ID: "elsewhere", CardSheet: world.CardSheet{Name: "Elsewhere", HeadshotImage: pJPG}}); err != nil {
		t.Fatal(err)
	}

	rec := a.Post("/worlds/second_world/delete", url.Values{})
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST delete world = %d %q", rec.Code, rec.Body)
	}
	if a.Get(pPNG).Code != http.StatusNotFound || a.Get(pWebP).Code != http.StatusNotFound || a.Get(pJPG).Code != http.StatusOK {
		t.Fatalf("unexpected image states: png=%d webp=%d jpg=%d", a.Get(pPNG).Code, a.Get(pWebP).Code, a.Get(pJPG).Code)
	}
}

// [docs/specs/characters.md] SCENARIO: 15
func TestCopyingACharacterToOtherWorldsKeepsOrSuffixesKeyAndLeavesRunningGameUnchanged(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_keep", "Source Keep", world.ModeNovel, world.PerspectiveThird)
	src.Triggers = []world.Trigger{{Key: "gab_trig", CharacterID: "gabriella", Narration: &world.TriggerNarration{Name: "Gab Trig"}}}
	empty := seedWorld("empty_world", "Empty World", world.ModeNovel, world.PerspectiveThird)
	tomb := seedWorld("tombstone_world", "Tombstone World", world.ModeNovel, world.PerspectiveThird)
	crowded := seedWorld("crowded_world", "Crowded World", world.ModeNovel, world.PerspectiveThird)

	gab := world.Character{
		WorldKey: "source_keep",
		ID:       "gabriella",
		CardSheet: world.CardSheet{
			Name:            "Gabriella",
			Description:     "Sharp eyes.",
			Personality:     "Wry.",
			Scenario:        "In the parlor.",
			ExampleDialogue: "Hmph.",
			Secrets:         "Hidden letter.",
			HeadshotImage:   "data/images/gabriella_headshot.png",
			ProfileImage:    "data/images/gabriella.png",
			Inventory:       []string{"brooch"},
			Relationships:   []world.Relationship{{With: "vanished", Static: "Still misses her."}},
		},
	}
	a := harness.New(t, harness.WithGame("source_keep", "guest"), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, empty, tomb, crowded}
		s.Characters = []world.Character{
			gab,
			makeChar("tombstone_world", "gabriella", "Tomb Gab"),
			makeChar("crowded_world", "gabriella", "Crowded Gab 1"),
			makeChar("crowded_world", "gabriella_2", "Crowded Gab 2"),
		}
		s.Personas = []world.Persona{seedGuestPersona("source_keep")}
	}))
	if _, err := a.Characters.Delete(context.Background(), "tombstone_world", "gabriella"); err != nil {
		t.Fatal(err)
	}
	rowsBefore := a.Rows()

	dialogRec := a.Get("/fragment/worlds/source_keep/characters/gabriella/copy")
	if dialogRec.Code != http.StatusOK {
		t.Fatalf("GET copy dialog = %d %q", dialogRec.Code, dialogRec.Body)
	}
	dialogBody := dialogRec.Body.String()
	for _, want := range []string{"Crowded World", "Empty World", "Tombstone World"} {
		if !strings.Contains(dialogBody, want) {
			t.Errorf("copy dialog missing target %q", want)
		}
	}
	if strings.Contains(dialogBody, `value="world:source_keep"`) {
		t.Fatal("copy dialog must not offer source_keep")
	}

	for _, tc := range []struct {
		target  string
		wantKey string
	}{
		{"empty_world", "gabriella"},
		{"tombstone_world", "gabriella_2"},
		{"crowded_world", "gabriella_3"},
	} {
		rec := a.Post("/worlds/source_keep/characters/gabriella/copy", url.Values{"target": {"world:" + tc.target}})
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Fatalf("copy to %s = %d %q", tc.target, rec.Code, rec.Body)
		}
		wantSel := fmt.Sprintf("world:%s:character:%s", tc.target, tc.wantKey)
		wantEdit := fmt.Sprintf("/fragment/worlds/%s/characters/%s/edit", tc.target, tc.wantKey)
		if rec.Header().Get("X-Chronicler-Copy-Selection") != wantSel || rec.Header().Get("X-Chronicler-Copy-Edit") != wantEdit {
			t.Fatalf("copy headers = (%q, %q), want (%q, %q)",
				rec.Header().Get("X-Chronicler-Copy-Selection"),
				rec.Header().Get("X-Chronicler-Copy-Edit"),
				wantSel, wantEdit)
		}
		editBody := a.Get(wantEdit).Body.String()
		for _, want := range []string{
			fmt.Sprintf(`name="id" value="%s" readonly`, tc.wantKey),
			"Sharp eyes.",
			"data/images/gabriella_headshot.png",
			"data/images/gabriella.png",
			"brooch",
			"Still misses her.",
			"row-flag",
		} {
			if !strings.Contains(editBody, want) {
				t.Errorf("copy editor for %s missing %q", tc.target, want)
			}
		}
		if len(storedWorld(t, a, ident.WorldKey(tc.target)).Triggers) != 0 {
			t.Errorf("target world %s unexpectedly received a trigger", tc.target)
		}
	}

	if got := requireChar(t, a, "source_keep", "gabriella"); got.Name != "Gabriella" {
		t.Fatalf("source character changed: %+v", got)
	}
	if len(a.Rows()) != len(rowsBefore) {
		t.Fatalf("running game story changed: before=%d after=%d", len(rowsBefore), len(a.Rows()))
	}
}

// [docs/specs/characters.md] SCENARIO: 16
func TestCharacterCopyRefusesSelfWorldClashesInvalidSourceAndMissingRecords(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_world", "Source World", world.ModeNovel, world.PerspectiveThird)
	clash := seedWorld("clash_world", "Target Clash World", world.ModeNovel, world.PerspectiveThird)
	other := seedWorld("other_world", "Other World", world.ModeNovel, world.PerspectiveThird)
	goneWorld := seedWorld("gone_world", "Gone World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, clash, other, goneWorld}
		s.Characters = []world.Character{
			makeChar("source_world", "gabriella", "Gabriella"),
			makeChar("source_world", "gone_char", "Gone Char"),
			makeChar("source_world", "broken_char", "Broken Char", world.Relationship{With: "broken_char", Static: "Self."}),
			makeChar("clash_world", "resident", "Gabriella"),
		}
		s.Personas = nil
	}))
	if _, err := a.Characters.Delete(context.Background(), "source_world", "gone_char"); err != nil {
		t.Fatal(err)
	}
	if err := a.Worlds.Delete(context.Background(), "gone_world"); err != nil {
		t.Fatal(err)
	}

	if rec := a.Post("/worlds/source_world/characters/gabriella/copy", url.Values{"target": {"world:source_world"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("copy to own world = %d %q, want 400", rec.Code, rec.Body)
	}
	clashRec := a.Post("/worlds/source_world/characters/gabriella/copy", url.Values{"target": {"world:clash_world"}})
	if clashRec.Code != http.StatusBadRequest || !strings.Contains(clashRec.Body.String(), "Gabriella") || !strings.Contains(clashRec.Body.String(), "Target Clash World") {
		t.Fatalf("name clash copy = %d %q", clashRec.Code, clashRec.Body)
	}
	brokenRec := a.Post("/worlds/source_world/characters/broken_char/copy", url.Values{"target": {"world:other_world"}})
	if brokenRec.Code != http.StatusBadRequest || !strings.Contains(brokenRec.Body.String(), "herself") {
		t.Fatalf("broken source copy = %d %q", brokenRec.Code, brokenRec.Body)
	}

	for _, tc := range []struct {
		label string
		rec   *httptest.ResponseRecorder
		want  string
	}{
		{"copy missing source world", a.Post("/worlds/no_world/characters/gabriella/copy", url.Values{"target": {"world:other_world"}}), "no_world"},
		{"copy missing char", a.Post("/worlds/source_world/characters/no_char/copy", url.Values{"target": {"world:other_world"}}), "no_char"},
		{"copy deleted char", a.Post("/worlds/source_world/characters/gone_char/copy", url.Values{"target": {"world:other_world"}}), "gone_char"},
		{"copy missing target world", a.Post("/worlds/source_world/characters/gabriella/copy", url.Values{"target": {"world:no_target"}}), "no_target"},
		{"copy deleted target world", a.Post("/worlds/source_world/characters/gabriella/copy", url.Values{"target": {"world:gone_world"}}), "gone_world"},
		{"dialog missing world", a.Get("/fragment/worlds/no_world/characters/gabriella/copy"), "no_world"},
		{"dialog deleted char", a.Get("/fragment/worlds/source_world/characters/gone_char/copy"), "gone_char"},
	} {
		if tc.rec.Code != http.StatusNotFound || !strings.Contains(tc.rec.Body.String(), tc.want) {
			t.Errorf("%s = %d %q, want 404 naming %q", tc.label, tc.rec.Code, tc.rec.Body, tc.want)
		}
	}
}

// [docs/specs/characters.md] SCENARIO: 17
func TestCharacterCopyRespects64CharLimitAndSkipsRelationshipTargets(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_world", "Source World", world.ModeNovel, world.PerspectiveThird)
	dst := seedWorld("target_world", "Target World", world.ModeNovel, world.PerspectiveThird)
	keyUnder := ident.CharacterID(strings.Repeat("a", 61) + "__b")
	keyAll := ident.CharacterID(strings.Repeat("c", 64))
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, dst}
		s.Characters = []world.Character{
			makeChar("source_world", keyUnder, "Under Source"),
			makeChar("source_world", keyAll, "All Source"),
			makeChar("source_world", "gabriella", "Gabriella", world.Relationship{With: "gabriella_2", Static: "Knows rival."}),
			makeChar("target_world", keyUnder, "Under Target"),
			makeChar("target_world", keyAll, "All Target"),
			makeChar("target_world", "gabriella", "Gabriella Target"),
		}
		s.Personas = nil
	}))

	for _, tc := range []struct {
		srcKey  ident.CharacterID
		wantKey ident.CharacterID
	}{
		{keyUnder, ident.CharacterID(strings.Repeat("a", 61) + "_2")},
		{keyAll, ident.CharacterID(strings.Repeat("c", 62) + "_2")},
		{"gabriella", "gabriella_3"},
	} {
		rec := a.Post("/worlds/source_world/characters/"+string(tc.srcKey)+"/copy", url.Values{"target": {"world:target_world"}})
		if rec.Code != http.StatusOK {
			t.Fatalf("copy %s = %d %q", tc.srcKey, rec.Code, rec.Body)
		}
		wantSel := "world:target_world:character:" + string(tc.wantKey)
		if got := rec.Header().Get("X-Chronicler-Copy-Selection"); got != wantSel {
			t.Fatalf("copy %s selection = %q, want %q", tc.srcKey, got, wantSel)
		}
		if !world.IsValidCardKey(string(tc.wantKey)) {
			t.Fatalf("derived key %q invalid", tc.wantKey)
		}
		_ = requireChar(t, a, "target_world", tc.wantKey)
	}
	copiedGab := requireChar(t, a, "target_world", "gabriella_3")
	if len(copiedGab.Relationships) != 1 || copiedGab.Relationships[0].With != "gabriella_2" {
		t.Fatalf("copied gabriella relationships = %+v", copiedGab.Relationships)
	}
	raw, _ := json.Marshal(copiedGab.Relationships)
	if !strings.Contains(string(raw), "gabriella_2") {
		t.Fatalf("expected gabriella_2 kept in relationships JSON: %s", raw)
	}
}

// [docs/specs/characters.md] SCENARIO: 18
func TestCopiedCharacterSharesUploadedPortraitUntilBothAreDeleted(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_world", "Source World", world.ModeNovel, world.PerspectiveThird)
	dst := seedWorld("target_world", "Target World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, dst}
		s.Characters = nil
		s.Personas = nil
	}))

	png := makePNGBytes("copy-shared")
	path := catalogue.PathFor(sha256Hex(png))
	if rec := postMultipart(t, a, "/worlds/source_world/characters", map[string]string{"id": "uploader", "name": "Uploader"},
		uploadPart{field: "headshot_upload", filename: "u.png", data: png}); rec.Code != http.StatusOK {
		t.Fatalf("create uploader = %d %q", rec.Code, rec.Body)
	}
	if rec := a.Post("/worlds/source_world/characters/uploader/copy", url.Values{"target": {"world:target_world"}}); rec.Code != http.StatusOK {
		t.Fatalf("copy uploader = %d %q", rec.Code, rec.Body)
	}
	if rec := a.Get(path); rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), png) {
		t.Fatalf("GET after copy = %d len=%d", rec.Code, rec.Body.Len())
	}
	if rec := a.Post("/worlds/source_world/characters/uploader/delete", url.Values{"name": {"Uploader"}}); rec.Code != http.StatusOK {
		t.Fatalf("delete source = %d %q", rec.Code, rec.Body)
	}
	if rec := a.Get(path); rec.Code != http.StatusOK {
		t.Fatalf("GET after source delete = %d, want 200", rec.Code)
	}
	if rec := a.Post("/worlds/target_world/characters/uploader/delete", url.Values{"name": {"Uploader"}}); rec.Code != http.StatusOK {
		t.Fatalf("delete copy = %d %q", rec.Code, rec.Body)
	}
	if rec := a.Get(path); rec.Code != http.StatusOK {
		t.Fatalf("GET after copy delete, which Undo can take back = %d, want 200", rec.Code)
	}
	deleteWorlds(t, a, "source_world")
	if rec := a.Get(path); rec.Code != http.StatusOK {
		t.Fatalf("GET while the history of the other World names the upload = %d, want 200", rec.Code)
	}
	deleteWorlds(t, a, "target_world")
	if rec := a.Get(path); rec.Code != http.StatusNotFound {
		t.Fatalf("GET after both histories are gone = %d, want 404", rec.Code)
	}
}

// [docs/specs/characters.md] SCENARIO: 19
func TestCharacterEditFormAndCopyPreservePersonaRelationship(t *testing.T) {
	t.Parallel()
	src := seedWorld("source_world", "Source World", world.ModeNovel, world.PerspectiveThird)
	dst := seedWorld("target_world", "Target World", world.ModeNovel, world.PerspectiveThird)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = []world.World{src, dst}
		s.Characters = []world.Character{
			makeChar("source_world", "aria", "Aria",
				world.Relationship{WithPersona: true, Static: "Trusts the traveler."},
				world.Relationship{With: "bram", Static: "Knows Bram."},
			),
			makeChar("source_world", "bram", "Bram"),
		}
		s.Personas = nil
	}))

	editForm := a.Get("/fragment/worlds/source_world/characters/aria/edit")
	if editForm.Code != http.StatusOK {
		t.Fatalf("GET edit form = %d %q", editForm.Code, editForm.Body)
	}
	body := editForm.Body.String()
	if !strings.Contains(body, `<option value="" data-rel-persona selected>Persona</option>`) {
		t.Fatalf("expected Persona option in edit form: %s", body)
	}
	if strings.Contains(body, "(missing Character)") {
		t.Fatalf("WithPersona row must not render as missing Character: %s", body)
	}

	relsJSON, err := json.Marshal([]world.Relationship{
		{WithPersona: true, Static: "Updated Persona bond."},
		{With: "bram", Static: "Knows Bram."},
	})
	if err != nil {
		t.Fatal(err)
	}
	editResp := postMultipart(t, a, "/worlds/source_world/characters/aria", map[string]string{
		"name":               "Aria",
		"relationships_json": string(relsJSON),
	})
	if editResp.Code != http.StatusOK {
		t.Fatalf("POST edit with WithPersona = %d %q", editResp.Code, editResp.Body)
	}
	edited := requireChar(t, a, "source_world", "aria")
	wantRels := []world.Relationship{
		{WithPersona: true, Static: "Updated Persona bond."},
		{With: "bram", Static: "Knows Bram."},
	}
	if !reflect.DeepEqual(edited.Relationships, wantRels) {
		t.Fatalf("edited.Relationships = %+v, want %+v", edited.Relationships, wantRels)
	}

	copyResp := a.Post("/worlds/source_world/characters/aria/copy", url.Values{"target": {"world:target_world"}})
	if copyResp.Code != http.StatusOK {
		t.Fatalf("POST copy with WithPersona = %d %q", copyResp.Code, copyResp.Body)
	}
	copied := requireChar(t, a, "target_world", "aria")
	if !reflect.DeepEqual(copied.Relationships, wantRels) {
		t.Fatalf("copied.Relationships = %+v, want %+v", copied.Relationships, wantRels)
	}
}

func deleteWorlds(t *testing.T, a *harness.App, keys ...ident.WorldKey) {
	t.Helper()
	for _, key := range keys {
		storetest.WantOK(t, "DeleteWorld", a.Store.DeleteWorld(context.Background(), key))
	}
}

// [docs/specs/characters.md] SCENARIO: 21
func TestDeletingACharacterTakesHerOutOfStartingScenariosAndLoads(t *testing.T) {
	t.Parallel()
	w := redmistWorld()
	w.Scenarios[0].Characters = []ident.CharacterID{"gabriella", "carla"}
	w.Lorebook.CharacterModes = []world.CharacterLoadRule{{CharacterID: "gabriella", Mode: world.LoadKeyed}}
	w.Triggers = []world.Trigger{
		{
			Key:       "gabriella_intro",
			Narration: &world.TriggerNarration{Name: "Gabriella Introduction", Direction: "She enters."},
			Loads:     world.TriggerLoads{Characters: []ident.CharacterID{"gabriella", "carla"}},
		},
		{Key: "quiet_arrival", Loads: world.TriggerLoads{Characters: []ident.CharacterID{"gabriella"}}},
	}
	other := w.Scenarios[0]
	other.ID, other.Name, other.Characters = "other", "Other start", nil
	other.FiredTriggers = []ident.TriggerKey{"quiet_arrival"}
	w.Scenarios = append(w.Scenarios, other)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{makeChar(w.Key, "gabriella", "Gabriella"), makeChar(w.Key, "carla", "Carla")}
	})

	dialog := a.Get("/fragment/worlds/redmist_estate/characters/gabriella/delete")
	if dialog.Code != http.StatusOK {
		t.Fatalf("GET delete = %d %q", dialog.Code, dialog.Body)
	}
	for _, want := range []string{
		`Gabriella is taken out of these starting scenarios: <strong>Test Intro</strong>.`,
		`The loading mode and key words of Gabriella are deleted from the Lorebook.`,
		`no longer bring Gabriella in: <strong>Gabriella Introduction</strong>.`,
		`are deleted, because they only brought Gabriella in: <strong>Quiet arrival</strong>.`,
	} {
		if !strings.Contains(dialog.Body.String(), want) {
			t.Errorf("the confirmation misses %q\n%s", want, dialog.Body)
		}
	}

	rec := a.Post("/worlds/redmist_estate/characters/gabriella/delete", url.Values{"name": {"Gabriella"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST delete = %d %q", rec.Code, rec.Body)
	}
	stored := storedWorld(t, a, "redmist_estate")
	if got := stored.Scenarios[0].Characters; !reflect.DeepEqual(got, []ident.CharacterID{"carla"}) {
		t.Errorf("starting Characters = %v", got)
	}
	if got := stored.Scenarios[1].FiredTriggers; len(got) != 0 {
		t.Errorf("fired = %v", got)
	}
	if got := stored.Lorebook.CharacterModes; len(got) != 0 {
		t.Errorf("Lorebook rules = %+v", got)
	}
	if len(stored.Triggers) != 1 || !reflect.DeepEqual(stored.Triggers[0].Loads.Characters, []ident.CharacterID{"carla"}) {
		t.Errorf("Triggers = %+v", stored.Triggers)
	}
}
