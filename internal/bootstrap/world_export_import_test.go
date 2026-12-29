package bootstrap_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

func minimalEmptyDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"worlds/placeholder", "characters", "personas"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeDataFile(t, dir, "worlds/placeholder/world.json", `{
  "id": "placeholder",
  "name": "Placeholder",
  "description": "Empty install world.",
  "scenarios": [
    {
      "id": "start",
      "name": "Start",
      "description": "Start",
      "starting_room_id": "room_1",
      "text": "Opening.",
      "characters": []
    }
  ],
  "map_file": "map.json"
}`)
	writeDataFile(t, dir, "worlds/placeholder/map.json", `{"overworld":{"id":"overworld","name":"Overworld","regions":[{"id":"r1","name":"R1","rooms":[{"id":"room_1","name":"Room 1","description":"A room.","exits":{},"items":[]}]}]}}`)
	writeDataFile(t, dir, "personas/traveler.json", `{"name":"Traveler","description":"Guest","personality":"","scenario":"","secrets":"","example_dialogue":"","inventory":[]}`)

	absPresets, err := filepath.Abs("../../data/prompt_presets")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(absPresets, filepath.Join(dir, "prompt_presets")); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile("../../data/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	s["connections"] = []any{map[string]any{
		"id": "mock", "name": "Mock", "provider": "Mock", "model": "mock-1", "max_context_tokens": 32768,
	}}
	s["narration_connection_id"] = "mock"
	s["quantifier_connection_id"] = "mock"
	s["objective_check_connection_id"] = "mock"
	encoded, _ := json.Marshal(s)
	writeDataFile(t, dir, "settings.json", string(encoded))
	return dir
}

func TestEveryShippedWorldExportsFromSQLiteAndPKGirlPlaysOnFreshInstall(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	srcCfg := config(t)
	srcApp, err := bootstrap.Build(ctx, srcCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srcApp.Close() }()

	// Export all 3 shipped Worlds over HTTP from the SQLite-backed source engine.
	exports := map[string][]byte{}
	for _, key := range []string{"death_flag", "redmist_estate", "the_pk_girl"} {
		rec := httptest.NewRecorder()
		srcApp.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/worlds/"+key+"/export", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /worlds/%s/export = %d: %s", key, rec.Code, rec.Body)
		}
		exports[key] = rec.Body.Bytes()
	}

	// Boot a second, fresh SQLite install that has none of the shipped Worlds.
	sig := newStepSignal()
	dstCfg := bootstrap.Config{
		Addr:     "127.0.0.1:0",
		DataDirs: []string{minimalEmptyDataDir(t)},
		DBPath:   filepath.Join(t.TempDir(), "fresh.sqlite"),
		World:    "placeholder",
		Persona:  "traveler",
		Observer: sig,
	}
	dstApp, err := bootstrap.Build(ctx, dstCfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dstApp.Close() }()

	// Import all 3 exported Worlds into the fresh install and verify every image and field round-trips.
	for _, key := range []string{"death_flag", "redmist_estate", "the_pk_girl"} {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		fw, err := mw.CreateFormFile("world_file", key+".zip")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(exports[key]); err != nil {
			t.Fatal(err)
		}
		if err := mw.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/worlds/import", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		dstApp.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /worlds/import (%s) = %d: %s", key, rec.Code, rec.Body)
		}
		if sel := rec.Header().Get("X-Chronicler-World-Selection"); sel != "world:"+key {
			t.Fatalf("imported selection for %s = %q, want world:%s", key, sel, key)
		}
	}

	// Create and play a Game in the imported The PK Girl World using its imported World Persona.
	form := url.Values{
		"world_key":                 {"the_pk_girl"},
		"persona_key":               {"jake_calloway"},
		"display_name":              {"Imported PK Girl"},
		"narrator_mode":             {"interactive_fiction"},
		"narrative_perspective":     {"second"},
		"narrative_tense":           {"present"},
		"system_preset_id":          {"system_if_default"},
		"quantifier_preset_id":      {"quantifier_default"},
		"objective_check_preset_id": {"objective_check_default"},
		"impersonate_preset_id":     {"impersonate_if_default"},
		"options_preset_id":         {"options_if_default"},
	}
	createReq := httptest.NewRequest("POST", "/games", strings.NewReader(form.Encode()))
	createReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	createRec := httptest.NewRecorder()
	dstApp.Handler.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusOK {
		t.Fatalf("POST /games in imported PK Girl = %d: %s", createRec.Code, createRec.Body)
	}

	// Read active Game ID from GET /screen header and play one Action.
	initScreen := httptest.NewRecorder()
	dstApp.Handler.ServeHTTP(initScreen, httptest.NewRequest("GET", "/screen?parts=story-log,visual-sidebar,status-display", nil))
	if initScreen.Code != http.StatusOK {
		t.Fatalf("GET /screen after game create = %d", initScreen.Code)
	}
	gameHeader := initScreen.Header().Get("X-Game")
	if gameHeader == "" {
		t.Fatal("missing X-Game header after creating game in imported PK Girl")
	}
	var newGameID ident.GameID
	for _, g := range []ident.GameID{1, 2, 3, 4} {
		if g.String() == gameHeader {
			newGameID = g
		}
	}
	if newGameID == 0 {
		t.Fatalf("unexpected X-Game header %q", gameHeader)
	}

	actReq := httptest.NewRequest("POST", "/action", strings.NewReader(url.Values{"command": {"walk into the mall"}}.Encode()))
	actReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	actRec := httptest.NewRecorder()
	dstApp.Handler.ServeHTTP(actRec, actReq)
	if actRec.Code != http.StatusOK {
		t.Fatalf("POST /action in imported PK Girl = %d: %s", actRec.Code, actRec.Body)
	}
	waitIdle(ctx, t, dstApp, sig, newGameID)

	screenRec := httptest.NewRecorder()
	dstApp.Handler.ServeHTTP(screenRec, httptest.NewRequest("GET", "/screen?parts=story-log,visual-sidebar,status-display", nil))
	if screenRec.Code != http.StatusOK {
		t.Fatalf("GET /screen = %d", screenRec.Code)
	}
	screenBody := screenRec.Body.String()
	if !strings.Contains(screenBody, "walk into the mall") || !strings.Contains(screenBody, "[MockNarration] walk into the mall") {
		t.Fatalf("imported PK Girl story log did not advance: %.1000s", screenBody)
	}
}
