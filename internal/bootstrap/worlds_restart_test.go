package bootstrap_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

// This scenario lives here, not in internal/scenarios: it boots the real SQLite store through
// bootstrap, and a package that links SQLite makes the largest test binary slower to link.

func writeSeedFile(t *testing.T, root, rel, body string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// [docs/specs/worlds.md] SCENARIO: 21
func TestDeletedSeededWorldStaysDeletedAcrossRestartWhileNewArrives(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dataDir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "engine.db")

	writeMinimalWorld := func(key, name string) {
		writeSeedFile(t, dataDir, "worlds/"+key+"/world.json", `{
  "id": "`+key+`",
  "name": "`+name+`",
  "description": "Seeded world.",
  "map_file": "map.json",
  "scenarios": [{"id":"intro","name":"Intro","description":"D","starting_room_id":"start","text":"Open.","characters":[]}]
}`)
		writeSeedFile(t, dataDir, "worlds/"+key+"/map.json", `{"overworld":{"id":"overworld","name":"Overworld","regions":[{"id":"r1","name":"R1","rooms":[{"id":"start","name":"Start","description":"Room."}]}]}}`)
	}

	writeMinimalWorld("seed_a", "Seed A")
	writeMinimalWorld("other", "Other World")
	writeSeedFile(t, dataDir, "personas/seed_a/seed_a_hero.json", `{"name":"Seed A Hero","description":"D","personality":"P","scenario":"","secrets":"","example_dialogue":"","inventory":[]}`)
	writeSeedFile(t, dataDir, "personas/free_traveler.json", `{"name":"Free Traveler","description":"D","personality":"P","scenario":"","secrets":"","example_dialogue":"","inventory":[]}`)
	writeSeedFile(t, dataDir, "prompt_presets/system/sys.json", `{"id":"system_default","name":"Default","preset_type":"System","role":"Narrator","instructions":"Write.","allowed_modes":["novel","interactive_fiction"],"is_default":true}`)
	writeSeedFile(t, dataDir, "prompt_presets/quantifier/q.json", `{"id":"quantifier_default","name":"Default Quant","preset_type":"Quantifier","role":"Quant","instructions":"Count.","allowed_modes":["novel","interactive_fiction"],"is_default":true}`)
	writeSeedFile(t, dataDir, "prompt_presets/impersonate/i.json", `{"id":"impersonate_default","name":"Default Imp","preset_type":"Impersonate","role":"Imp","instructions":"Act.","allowed_modes":["novel","interactive_fiction"],"is_default":true}`)
	writeSeedFile(t, dataDir, "prompt_presets/options/o.json", `{"id":"options_default","name":"Default Opt","preset_type":"Options","role":"Opt","instructions":"Opt.","allowed_modes":["novel","interactive_fiction"],"is_default":true}`)
	writeSeedFile(t, dataDir, "settings.json", `{
  "connections":[{"id":"mock","name":"Mock","provider":"mock","model":"mock-1","max_context_tokens":32768}],
  "narration_connection_id":"mock",
  "quantifier_connection_id":"mock",
  "mode_preset_registry":[
    {"mode":"novel","system_prompt_preset_id":"system_default","quantifier_prompt_preset_id":"quantifier_default","impersonate_prompt_preset_id":"impersonate_default","options_prompt_preset_id":"options_default"},
    {"mode":"interactive_fiction","system_prompt_preset_id":"system_default","quantifier_prompt_preset_id":"quantifier_default","impersonate_prompt_preset_id":"impersonate_default","options_prompt_preset_id":"options_default"}
  ]
}`)

	cfg := bootstrap.Config{DataDirs: []string{dataDir}, DBPath: dbPath, World: "other", Persona: "free_traveler"}
	app1, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatalf("first boot: %v", err)
	}
	doReq := func(h http.Handler, method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	delRec := doReq(app1.Handler, http.MethodPost, "/worlds/seed_a/delete")
	if delRec.Code != http.StatusOK || delRec.Body.Len() != 0 {
		_ = app1.Close()
		t.Fatalf("delete seed_a = %d %q", delRec.Code, delRec.Body)
	}
	panel1 := doReq(app1.Handler, http.MethodGet, "/screen?parts=worlds")
	if strings.Contains(panel1.Body.String(), "Seed A") || strings.Contains(panel1.Body.String(), `id="world-seed_a"`) {
		_ = app1.Close()
		t.Fatalf("seed_a still listed before restart:\n%s", panel1.Body)
	}
	if err := app1.Close(); err != nil {
		t.Fatal(err)
	}

	writeMinimalWorld("seed_b", "Seed B")
	app2, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatalf("second boot: %v", err)
	}
	defer func() { _ = app2.Close() }()

	panel2 := doReq(app2.Handler, http.MethodGet, "/screen?parts=worlds")
	body2 := panel2.Body.String()
	if strings.Contains(body2, "Seed A") || strings.Contains(body2, `id="world-seed_a"`) {
		t.Errorf("seed_a returned after restart:\n%s", body2)
	}
	if !strings.Contains(body2, "Seed B") || !strings.Contains(body2, `id="world-seed_b"`) {
		t.Errorf("seed_b missing after restart:\n%s", body2)
	}
	newGameForm := doReq(app2.Handler, http.MethodGet, "/fragment/games/new").Body.String()
	if strings.Contains(newGameForm, "Seed A Hero") || strings.Contains(newGameForm, "seed_a_hero") {
		t.Errorf("seed_a's World Persona still listed in new game form:\n%s", newGameForm)
	}
}
