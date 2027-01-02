package scenarios_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

var testPNGBytes = testimages.PNG("worlds-export-import")

func buildWorldImportRequest(t *testing.T, filename string, content []byte, includeFile bool) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if includeFile {
		part, err := mw.CreateFormFile("world_file", filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/worlds/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

// The upload streams through a field the import skips: holding it in memory costs hundreds of MB under the race detector.
func buildOversizedWorldImportRequestOfUnknownSize(t *testing.T) *http.Request {
	t.Helper()
	var head bytes.Buffer
	mw := multipart.NewWriter(&head)
	if _, err := mw.CreateFormField("other"); err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 1024*1024)
	body := []io.Reader{&head}
	for range catalogue.MaxWorldFileBytes/len(chunk) + 1 {
		body = append(body, bytes.NewReader(chunk))
	}
	req := httptest.NewRequest("POST", "/worlds/import", io.MultiReader(body...))
	req.ContentLength = -1
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func zipEntriesMap(t *testing.T, raw []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("invalid zip: %v", err)
	}
	out := make(map[string][]byte, len(zr.File))
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		_, err = b.ReadFrom(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = b.Bytes()
	}
	return out
}

func unpackWorldZipToDir(t *testing.T, raw []byte, dir string) {
	t.Helper()
	for name, data := range zipEntriesMap(t, raw) {
		if !fs.ValidPath(name) {
			t.Fatalf("unsafe zip entry %q", name)
		}
		dst := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func seedRichExportableWorld(a *harness.App, key ident.WorldKey) {
	a.T.Helper()
	if err := os.WriteFile(filepath.Join(a.DataDirs[0], "images", "room_banner.png"), testPNGBytes, 0o644); err != nil {
		a.T.Fatal(err)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range map[string]string{
		"id":          "hero_ally",
		"name":        "Hero Ally",
		"colour":      " #FF9ECB ",
		"description": "Uploaded portrait character.",
	} {
		if err := mw.WriteField(k, v); err != nil {
			a.T.Fatal(err)
		}
	}
	fw, err := mw.CreateFormFile("headshot_upload", "ally.png")
	if err != nil {
		a.T.Fatal(err)
	}
	if _, err := fw.Write(testPNGBytes); err != nil {
		a.T.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		a.T.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/worlds/"+string(key)+"/characters", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if rec := a.Do(req); rec.Code != http.StatusOK {
		a.T.Fatalf("create character with upload: %d %s", rec.Code, rec.Body)
	}

	form := worldFormValues(string(key), "Edited Shipped World",
		"description", "Edited description.",
		"story_frame", "Edited story frame.",
		"writing_style", "Edited writing style.",
		"default_room_image", "data/images/room_banner.png",
		"narrator_mode", "interactive_fiction",
		"narrative_perspective", "second",
		"narrative_tense", "present",
		"options_always_on", "true",
	)
	if rec := a.Post("/worlds/"+string(key), form); rec.Code != http.StatusOK {
		a.T.Fatalf("update world: %d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/worlds.md] SCENARIO: 29
func TestWorldExportReturnsDataLayoutZipWithEditsAndImages(t *testing.T) {
	t.Parallel()
	w := seedWorld("shipped_world", "Original World", world.ModeNovel, world.PerspectiveThird)
	w.Triggers = []world.Trigger{{
		Key:       "t1",
		RoomID:    "start",
		Narration: &world.TriggerNarration{Name: "Bell", Direction: "Bell rings."},
	}}
	w.Lorebook = world.Lorebook{
		Entries: []world.LoreEntry{{Key: "l1", Name: "Bell", Text: "Old bronze.", Mode: world.LoadAlwaysOn}},
	}
	w.Objectives = []world.Objective{{Key: "o1", Direction: "Listen.", DoneWhen: "Heard bell."}}

	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{
			{Key: "wp_one", WorldKey: "shipped_world", CardSheet: world.CardSheet{Name: "World Hero"}},
			{Key: "free_one", WorldKey: "", CardSheet: world.CardSheet{Name: "Free Wanderer"}},
		}
	})
	seedRichExportableWorld(a, "shipped_world")

	rec := a.Get("/worlds/shipped_world/export")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /worlds/shipped_world/export = %d: %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("Content-Type = %q, want application/zip", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "shipped_world.zip") {
		t.Fatalf("Content-Disposition = %q", cd)
	}

	entries := zipEntriesMap(t, rec.Body.Bytes())
	for _, required := range []string{
		"format.json",
		"worlds/shipped_world/world.json",
		"worlds/shipped_world/map.json",
		"worlds/shipped_world/triggers.json",
		"worlds/shipped_world/lorebook.json",
		"worlds/shipped_world/objectives.json",
		"characters/shipped_world/hero_ally.json",
		"personas/shipped_world/wp_one.json",
		"images/room_banner.png",
	} {
		if _, ok := entries[required]; !ok {
			t.Errorf("exported zip missing %q", required)
		}
	}
	for name := range entries {
		if strings.Contains(name, "free_one") || name == "settings.json" || strings.HasPrefix(name, "prompt_presets/") {
			t.Errorf("exported zip must not include %q", name)
		}
	}
	if !strings.Contains(string(entries["worlds/shipped_world/world.json"]), "Edited Shipped World") {
		t.Errorf("exported world.json did not include player edits: %s", entries["worlds/shipped_world/world.json"])
	}
	if !strings.Contains(string(entries["characters/shipped_world/hero_ally.json"]), "data/images/shipped_world/") {
		t.Errorf("uploaded portrait was not rewritten to data/images path: %s", entries["characters/shipped_world/hero_ally.json"])
	}

	unpackedDir := t.TempDir()
	unpackWorldZipToDir(t, rec.Body.Bytes(), unpackedDir)
	loaded, err := datafiles.LoadShipped(os.DirFS(unpackedDir))
	if err != nil {
		t.Fatalf("LoadShipped(unpacked): %v", err)
	}
	if len(loaded.Worlds) != 1 || loaded.Worlds[0].Name != "Edited Shipped World" {
		t.Fatalf("loaded.Worlds = %+v", loaded.Worlds)
	}
	if len(loaded.Characters) != 1 || loaded.Characters[0].ID != "hero_ally" {
		t.Fatalf("loaded.Characters = %+v", loaded.Characters)
	}
	if len(loaded.Personas) != 1 || loaded.Personas[0].Key != "wp_one" {
		t.Fatalf("loaded.Personas = %+v", loaded.Personas)
	}
}

// [docs/specs/worlds.md] SCENARIO: 30
func TestWorldExportUnknownWorldAnswers404(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/worlds/missing_world/export")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /worlds/missing_world/export = %d, want 404: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "missing_world") {
		t.Fatalf("404 body did not name missing_world: %s", rec.Body)
	}
}

// [docs/specs/worlds.md] SCENARIO: 31
func TestWorldImportStoresWorldCharactersPersonasAndImagesAtomically(t *testing.T) {
	t.Parallel()
	w := seedWorld("export_src", "Export Source", world.ModeInteractiveFiction, world.PerspectiveSecond)
	w.StoryFrame = "Mystery frame"
	w.WritingStyle = "Crisp prose"
	w.Triggers = []world.Trigger{{Key: "t1", RoomID: "start", Nudge: "Watch the clock."}}
	w.Lorebook = world.Lorebook{Entries: []world.LoreEntry{{Key: "l1", Name: "Clock", Text: "Stopped at midnight.", Mode: world.LoadAlwaysOn}}}
	w.Objectives = []world.Objective{{Key: "o1", Direction: "Wind the clock.", DoneWhen: "The clock chimed."}}

	src := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Personas = []world.Persona{{Key: "wp_src", WorldKey: "export_src", CardSheet: world.CardSheet{Name: "Detective", Colour: "#7fd9ff"}}}
	})
	seedRichExportableWorld(src, "export_src")
	expRec := src.Get("/worlds/export_src/export")
	if expRec.Code != http.StatusOK {
		t.Fatalf("export = %d: %s", expRec.Code, expRec.Body)
	}

	dst := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds = nil
		s.Characters = nil
		s.Personas = nil
	}))
	impRec := dst.Do(buildWorldImportRequest(t, "export_src.zip", expRec.Body.Bytes(), true))
	if impRec.Code != http.StatusOK {
		t.Fatalf("POST /worlds/import = %d: %s", impRec.Code, impRec.Body)
	}
	if sel := impRec.Header().Get("X-Chronicler-World-Selection"); sel != "world:export_src" {
		t.Fatalf("X-Chronicler-World-Selection = %q, want world:export_src", sel)
	}

	got := exportWorldShipped(t, dst, "export_src")
	gotW := got.Worlds[0]
	if gotW.Name != "Edited Shipped World" || gotW.StoryFrame != "Edited story frame." || gotW.WritingStyle != "Edited writing style." {
		t.Fatalf("imported world = %+v", gotW)
	}
	if len(gotW.Triggers) != 1 || len(gotW.Lorebook.Entries) != 1 || len(gotW.Objectives) != 1 {
		t.Fatalf("imported world sections missing: %+v", gotW)
	}
	if len(got.Characters) != 1 || got.Characters[0].ID != "hero_ally" || got.Characters[0].Colour != "#ff9ecb" {
		t.Fatalf("imported chars = %+v", got.Characters)
	}
	charEdit := getHTML(t, dst, "/fragment/worlds/export_src/characters/hero_ally/edit")
	if !strings.Contains(charEdit, `name="headshot_image" value="`+world.UploadedImagePrefix) {
		t.Fatalf("imported character edit missing uploaded headshot /images/<hash>:\n%s", charEdit)
	}
	if !strings.Contains(charEdit, `name="colour" value="#ff9ecb"`) {
		t.Fatalf("imported character edit missing colour #ff9ecb:\n%s", charEdit)
	}
	if len(got.Personas) != 1 || got.Personas[0].Key != "wp_src" || got.Personas[0].WorldKey != "export_src" || got.Personas[0].Colour != "#7fd9ff" {
		t.Fatalf("imported personas = %+v", got.Personas)
	}
	persEdit := getHTML(t, dst, "/fragment/worlds/export_src/personas/wp_src/edit")
	contains(t, persEdit, `value="Detective"`, `name="colour" value="#7fd9ff"`, "World: Edited Shipped World")
}

// [docs/specs/worlds.md] SCENARIO: 32
func TestWorldImportCollidingOrReservedKeyCreatesCopy(t *testing.T) {
	t.Parallel()
	w := seedWorld("the_pk_girl", "The PK Girl", world.ModeInteractiveFiction, world.PerspectiveSecond)
	a := appWithSingleWorld(t, w, func(s *ports.Shipped) {
		s.Characters = []world.Character{{WorldKey: "the_pk_girl", ID: "laurie", CardSheet: world.CardSheet{Name: "Laurie"}}}
		s.Personas = []world.Persona{{Key: "jake_calloway", WorldKey: "the_pk_girl", CardSheet: world.CardSheet{Name: "Jake"}}}
	})

	expRec := a.Get("/worlds/the_pk_girl/export")
	if expRec.Code != http.StatusOK {
		t.Fatalf("export = %d", expRec.Code)
	}

	impRec := a.Do(buildWorldImportRequest(t, "the_pk_girl.zip", expRec.Body.Bytes(), true))
	if impRec.Code != http.StatusOK {
		t.Fatalf("collision import = %d: %s", impRec.Code, impRec.Body)
	}
	if sel := impRec.Header().Get("X-Chronicler-World-Selection"); sel != "world:the_pk_girl_2" {
		t.Fatalf("selection = %q, want world:the_pk_girl_2", sel)
	}

	origShipped := exportWorldShipped(t, a, "the_pk_girl")
	if origShipped.Worlds[0].Name != "The PK Girl" {
		t.Fatalf("original World modified: %+v", origShipped.Worlds[0])
	}
	if len(origShipped.Personas) != 1 || origShipped.Personas[0].Key != "jake_calloway" || origShipped.Personas[0].WorldKey != "the_pk_girl" {
		t.Fatalf("original persona overwritten: %+v", origShipped.Personas)
	}
	copiedShipped := exportWorldShipped(t, a, "the_pk_girl_2")
	if copiedShipped.Worlds[0].Name != "The PK Girl (Copy)" {
		t.Fatalf("copied Name = %q, want The PK Girl (Copy)", copiedShipped.Worlds[0].Name)
	}
	if len(copiedShipped.Characters) != 1 || copiedShipped.Characters[0].WorldKey != "the_pk_girl_2" {
		t.Fatalf("copy chars = %+v", copiedShipped.Characters)
	}
	if len(copiedShipped.Personas) != 1 || copiedShipped.Personas[0].Key != "jake_calloway_2" || copiedShipped.Personas[0].WorldKey != "the_pk_girl_2" {
		t.Fatalf("copy persona = %+v, want jake_calloway_2 in the_pk_girl_2", copiedShipped.Personas)
	}
	contains(t, getHTML(t, a, "/fragment/worlds/the_pk_girl/personas/jake_calloway/edit"), "World: The PK Girl", `name="key" value="jake_calloway" readonly`)
	contains(t, getHTML(t, a, "/fragment/worlds/the_pk_girl_2/personas/jake_calloway_2/edit"), "World: The PK Girl (Copy)", `name="key" value="jake_calloway_2" readonly`)
}

// [docs/specs/worlds.md] SCENARIO: 33
func TestWorldImportHostileFilesAnswer400Or413AndChangeNothing(t *testing.T) {
	t.Parallel()
	w := seedWorld("safe_world", "Safe World", world.ModeNovel, world.PerspectiveThird)
	a := appWithSingleWorld(t, w)

	makeZip := func(entries map[string]string) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, content := range entries {
			f, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	cases := []struct {
		name        string
		req         *http.Request
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "missing file",
			req:         buildWorldImportRequest(t, "", nil, false),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Choose a World file",
		},
		{
			name:        "non-zip",
			req:         buildWorldImportRequest(t, "bad.zip", []byte("not a zip"), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "not a valid zip",
		},
		{
			name:        "damaged zip",
			req:         buildWorldImportRequest(t, "bad.zip", append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0xff}, 32)...), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "not a valid zip",
		},
		{
			name: "missing format.json",
			req: buildWorldImportRequest(t, "missing_fmt.zip", makeZip(map[string]string{
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D"}`,
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "missing format.json",
		},
		{
			name: "newer format version",
			req: buildWorldImportRequest(t, "v99.zip", makeZip(map[string]string{
				"format.json":         `{"format_version":99}`,
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D"}`,
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "format version 99",
		},
		{
			name: "missing world.json",
			req: buildWorldImportRequest(t, "no_world.zip", makeZip(map[string]string{
				"format.json":       `{"format_version":1}`,
				"worlds/x/map.json": `{"overworld":{"id":"o","name":"O","regions":[]}}`,
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "world.json",
		},
		{
			name: "path traversal",
			req: buildWorldImportRequest(t, "traversal.zip", makeZip(map[string]string{
				"format.json":         `{"format_version":1}`,
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D"}`,
				"../escape.txt":       "bad",
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "unsafe path",
		},
		{
			name: "invalid image bytes",
			req: buildWorldImportRequest(t, "bad_img.zip", makeZip(map[string]string{
				"format.json":         `{"format_version":1}`,
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D","default_room_image":"data/images/evil.png"}`,
				"images/evil.png":     "not a real png",
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "PNG, JPEG or WebP",
		},
		{
			name: "damaged image",
			req: buildWorldImportRequest(t, "damaged_img.zip", makeZip(map[string]string{
				"format.json":         `{"format_version":1}`,
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D","default_room_image":"data/images/evil.png"}`,
				"images/evil.png":     string(testPNGBytes[:len(testPNGBytes)-8]),
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "damaged or not a valid image",
		},
		{
			name: "animated image",
			req: buildWorldImportRequest(t, "anim_img.zip", makeZip(map[string]string{
				"format.json":         `{"format_version":1}`,
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D","default_room_image":"data/images/evil.png"}`,
				"images/evil.png":     string(scenarioAnimatedPNG(t)),
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "animated images are not supported yet",
		},
		{
			name: "image over pixel limit",
			req: buildWorldImportRequest(t, "huge_img.zip", makeZip(map[string]string{
				"format.json":         `{"format_version":1}`,
				"worlds/x/world.json": `{"id":"x","name":"X","description":"D","default_room_image":"data/images/evil.png"}`,
				"images/evil.png":     string(testimages.FakePNGHeader(100000, 100000)),
			}), true),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "more than 40 million pixels",
		},
		{
			name: "oversized unpacked archive",
			req: func() *http.Request {
				var buf bytes.Buffer
				zw := zip.NewWriter(&buf)
				for i := range 15 {
					if _, err := zw.CreateRaw(&zip.FileHeader{
						Name:               fmt.Sprintf("images/bomb_%d.png", i),
						UncompressedSize64: 9 * 1024 * 1024,
					}); err != nil {
						t.Fatal(err)
					}
				}
				if err := zw.Close(); err != nil {
					t.Fatal(err)
				}
				return buildWorldImportRequest(t, "bomb.zip", buf.Bytes(), true)
			}(),
			wantStatus:  http.StatusBadRequest,
			wantMessage: "unpacked",
		},
		{
			name: "upload that states an oversized length",
			req: func() *http.Request {
				req := buildWorldImportRequest(t, "huge.zip", []byte("a"), true)
				req.ContentLength = catalogue.MaxWorldFileBytes + 128*1024
				return req
			}(),
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantMessage: "larger than",
		},
		{
			name:        "oversized upload of unknown length",
			req:         buildOversizedWorldImportRequestOfUnknownSize(t),
			wantStatus:  http.StatusRequestEntityTooLarge,
			wantMessage: "larger than",
		},
	}

	beforeWorlds := a.Screen("worlds")
	beforeNewGame := getHTML(t, a, "/fragment/games/new")
	beforeNewChar := getHTML(t, a, "/fragment/worlds/safe_world/characters/new")
	beforeExport := a.Get("/worlds/safe_world/export").Body.Bytes()
	beforeStamp, _ := changesStamp(t, a)

	for _, tc := range cases {
		rec := a.Do(tc.req)
		if rec.Code != tc.wantStatus {
			t.Errorf("%s: status = %d, want %d; body=%s", tc.name, rec.Code, tc.wantStatus, rec.Body)
		}
		if !strings.Contains(rec.Body.String(), tc.wantMessage) {
			t.Errorf("%s: body %q missing %q", tc.name, rec.Body.String(), tc.wantMessage)
		}
	}

	afterWorlds := a.Screen("worlds")
	afterNewGame := getHTML(t, a, "/fragment/games/new")
	afterNewChar := getHTML(t, a, "/fragment/worlds/safe_world/characters/new")
	afterExport := a.Get("/worlds/safe_world/export").Body.Bytes()
	afterStamp, _ := changesStamp(t, a)
	if afterWorlds != beforeWorlds || afterNewGame != beforeNewGame || afterNewChar != beforeNewChar ||
		!bytes.Equal(afterExport, beforeExport) || afterStamp != beforeStamp ||
		strings.Contains(afterNewChar, `data-path="`+world.UploadedImagePrefix) {
		t.Fatalf("hostile imports mutated server state")
	}
}
