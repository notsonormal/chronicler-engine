package bootstrap_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func TestExampleInstanceFileLoadsAndValidates(t *testing.T) {
	t.Parallel()
	examplePath := filepath.Join("..", "..", "instance.example.json")
	cfg, err := bootstrap.LoadInstanceFile(examplePath)
	if err != nil {
		t.Fatalf("LoadInstanceFile(%s): %v", examplePath, err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:3000" {
		t.Errorf("Addr = %q, want 127.0.0.1:3000", cfg.Addr)
	}
	if cfg.StorageMode != bootstrap.StorageSQLite {
		t.Errorf("StorageMode = %q, want %q", cfg.StorageMode, bootstrap.StorageSQLite)
	}
	wantDB := filepath.Join(repoRoot, "db", "chronicler.sqlite")
	if cfg.DBPath != wantDB {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, wantDB)
	}
	wantData := filepath.Join(repoRoot, "data")
	if !slices.Equal(cfg.DataDirs, []string{wantData}) {
		t.Errorf("DataDirs = %v, want [%s]", cfg.DataDirs, wantData)
	}
	if cfg.World != "" || cfg.Persona != "leon_blackwood" {
		t.Errorf("starting world/persona = (%q, %q)", cfg.World, cfg.Persona)
	}
	if cfg.StorePrompts == nil || !*cfg.StorePrompts {
		t.Errorf("StorePrompts = %v, want true", cfg.StorePrompts)
	}

	// Verify the example config builds a real engine when pointed at a temporary database.
	cfg.DBPath = filepath.Join(t.TempDir(), "example.sqlite")
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("bootstrap.Build with example instance file: %v", err)
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestStartWithoutInstanceFileBehavesAsBefore(t *testing.T) {
	t.Parallel()
	defaults := bootstrap.DefaultConfig()
	if defaults.Addr != "0.0.0.0:3000" || defaults.StorageMode != bootstrap.StorageSQLite ||
		!slices.Equal(defaults.DataDirs, []string{"data"}) || defaults.DBPath != "db/chronicler.sqlite" ||
		defaults.World != "" || defaults.Persona != "leon_blackwood" ||
		defaults.StorePrompts == nil || !*defaults.StorePrompts {
		t.Fatalf("unexpected DefaultConfig: %+v", defaults)
	}

	cfg := config(t)
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Build without instance file: %v", err)
	}
	defer func() { _ = app.Close() }()
	if app.Game == 0 {
		t.Fatal("expected an active boot Game")
	}
}

func TestTwoInstancesRunFromTwoInstanceFilesWithSeparateWorldsAndImages(t *testing.T) {
	t.Parallel()
	shippedMockDir := mockData(t)

	// Extra private folder holding only a private World, Character, World Persona, and image
	// (no settings.json, no prompt_presets/).
	privateDir := filepath.Join(t.TempDir(), "private-data")
	privatePNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	writeDataFile(t, privateDir, "worlds/obsidian_keep/world.json", `{
  "id": "obsidian_keep",
  "name": "Obsidian Keep",
  "description": "A basalt fortress above the sea.",
  "default_room_image": "data/images/obsidian_keep/hall.png",
  "map_file": "map.json",
  "characters_dir": "obsidian_keep",
  "scenarios": [
    {
      "id": "gate",
      "name": "At the Gate",
      "description": "Iron hinges groan.",
      "starting_room_id": "courtyard",
      "text": "{{user}} steps inside as torches hiss in the salt wind.",
      "characters": ["castellan"]
    }
  ]
}`)
	writeDataFile(t, privateDir, "worlds/obsidian_keep/map.json", `{
  "overworld": {
    "id": "obsidian_keep",
    "name": "Obsidian Keep",
    "regions": [
      {
        "id": "outer",
        "name": "Outer Ward",
        "rooms": [
          {
            "id": "courtyard",
            "name": "Courtyard",
            "description": "Wet flagstones.",
            "image_path": "data/images/obsidian_keep/hall.png",
            "exits": {},
            "items": []
          }
        ]
      }
    ]
  }
}`)
	writeDataFile(t, privateDir, "characters/obsidian_keep/castellan.json", `{
  "id": "castellan",
  "name": "Castellan Vane",
  "description": "Keeps the keep keys.",
  "personality": "Stern",
  "scenario": "",
  "secrets": "",
  "example_dialogue": "",
  "inventory": [],
  "relationships": []
}`)
	writeDataFile(t, privateDir, "personas/obsidian_keep/warden.json", `{
  "name": "Warden Mire",
  "description": "Sworn to the gate.",
  "personality": "Steady",
  "scenario": "",
  "secrets": "",
  "example_dialogue": "",
  "inventory": []
}`)
	imgPath := filepath.Join(privateDir, "images", "obsidian_keep", "hall.png")
	if err := os.MkdirAll(filepath.Dir(imgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(imgPath, privatePNG, 0o644); err != nil {
		t.Fatal(err)
	}

	inst1Dir := t.TempDir()
	inst1Path := filepath.Join(inst1Dir, "public.json")
	writeJSONFile(t, inst1Path, map[string]any{
		"address":          "127.0.0.1:0",
		"storage_mode":     "sqlite",
		"database":         "public.sqlite",
		"data_dirs":        []string{shippedMockDir},
		"starting_world":   "death_flag",
		"starting_persona": "leon_blackwood",
		"store_prompts":    true,
	})

	inst2Dir := t.TempDir()
	inst2Path := filepath.Join(inst2Dir, "private.json")
	relPrivateDir, err := filepath.Rel(inst2Dir, privateDir)
	if err != nil {
		t.Fatal(err)
	}
	writeJSONFile(t, inst2Path, map[string]any{
		"address":          "127.0.0.1:0",
		"storage_mode":     "sqlite",
		"database":         "db/private.sqlite",
		"data_dirs":        []string{shippedMockDir, relPrivateDir},
		"starting_world":   "obsidian_keep",
		"starting_persona": "warden",
		"store_prompts":    false,
	})

	cfg1, err := bootstrap.LoadInstanceFile(inst1Path)
	if err != nil {
		t.Fatalf("LoadInstanceFile(inst1): %v", err)
	}
	cfg2, err := bootstrap.LoadInstanceFile(inst2Path)
	if err != nil {
		t.Fatalf("LoadInstanceFile(inst2): %v", err)
	}
	if cfg2.StorePrompts == nil || *cfg2.StorePrompts {
		t.Fatalf("inst2 StorePrompts = %v, want false", cfg2.StorePrompts)
	}
	sig2 := newStepSignal()
	cfg2.Observer = sig2

	addr1 := servingAddr.FindStringSubmatch(startEngine(t, cfg1))[1]
	addr2 := servingAddr.FindStringSubmatch(startEngine(t, cfg2))[1]

	// Instance 1 shows only shipped Worlds and does not serve the private image.
	worlds1 := httpGetText(t, "http://"+addr1+"/screen?parts=worlds")
	for _, want := range []string{"Death Flag", "Redmist Estate", "The PK Girl"} {
		if !strings.Contains(worlds1, want) {
			t.Errorf("instance 1 missing shipped World %q", want)
		}
	}
	if strings.Contains(worlds1, "Obsidian Keep") || strings.Contains(worlds1, "obsidian_keep") {
		t.Errorf("instance 1 unexpectedly shows private World:\n%s", worlds1)
	}
	img1Req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr1+"/data/images/obsidian_keep/hall.png", nil)
	if err != nil {
		t.Fatal(err)
	}
	img1Res, err := http.DefaultClient.Do(img1Req)
	if err != nil {
		t.Fatal(err)
	}
	_ = img1Res.Body.Close()
	if img1Res.StatusCode != http.StatusNotFound {
		t.Errorf("instance 1 private image status = %d, want 404", img1Res.StatusCode)
	}

	// Instance 2 shows shipped + private Worlds, serves the private image, and plays a Game in the private World.
	worlds2 := httpGetText(t, "http://"+addr2+"/screen?parts=worlds")
	if !strings.Contains(worlds2, "Death Flag") || !strings.Contains(worlds2, "Obsidian Keep") {
		t.Errorf("instance 2 worlds missing shipped or private World:\n%s", worlds2)
	}
	img2Req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr2+"/data/images/obsidian_keep/hall.png", nil)
	if err != nil {
		t.Fatal(err)
	}
	img2Res, err := http.DefaultClient.Do(img2Req)
	if err != nil {
		t.Fatal(err)
	}
	img2Bytes, err := io.ReadAll(img2Res.Body)
	_ = img2Res.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if img2Res.StatusCode != http.StatusOK || string(img2Bytes) != string(privatePNG) {
		t.Fatalf("instance 2 private image = %d len=%d, want 200 len=%d", img2Res.StatusCode, len(img2Bytes), len(privatePNG))
	}

	screen2 := httpGetText(t, "http://"+addr2+"/screen?parts=header,story-log,visual-sidebar,status-display,games")
	for _, want := range []string{"Obsidian Keep", "Warden Mire", "data/images/obsidian_keep/hall.png", "Warden Mire steps inside as torches hiss in the salt wind."} {
		if !strings.Contains(screen2, want) {
			t.Errorf("instance 2 boot screen missing %q:\n%s", want, screen2)
		}
	}

	// Play one Action in the private World and observe the Narration in the story log.
	postReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+addr2+"/action", strings.NewReader(url.Values{"command": {"unbar the iron gate"}}.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postRes, err := http.DefaultClient.Do(postReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = postRes.Body.Close()
	if postRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /action status = %d", postRes.StatusCode)
	}
	waitHTTPIdle(t, addr2, sig2)

	afterPlay := httpGetText(t, "http://"+addr2+"/screen?parts=story-log,status-display")
	for _, want := range []string{"unbar the iron gate", "[MockNarration] unbar the iron gate", `data-status="idle"`} {
		if !strings.Contains(afterPlay, want) {
			t.Errorf("instance 2 story log after play missing %q:\n%s", want, afterPlay)
		}
	}
}

func TestLoadInstanceFileValidationErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	writeCase := func(name, content string) string {
		p := filepath.Join(dir, name+".json")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	missingPath := filepath.Join(dir, "missing.json")
	if _, err := bootstrap.LoadInstanceFile(missingPath); err == nil || !strings.Contains(err.Error(), missingPath) {
		t.Fatalf("missing file error = %v, want path %q", err, missingPath)
	}
	if _, err := bootstrap.LoadInstanceFile(dir); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("directory path error = %v, want path %q", err, dir)
	}

	cases := []struct {
		name     string
		body     string
		wantSubs []string
	}{
		{"invalid_json", `{not json`, []string{"invalid JSON"}},
		{"trailing_json", `{}{}`, []string{"trailing"}},
		{"unknown_field", `{"unknown_field": 1}`, []string{"unknown_field"}},
		{"null_field", `{"address": null}`, []string{"address", "null"}},
		{"empty_address", `{"address": "   "}`, []string{"address"}},
		{"unsupported_storage_mode", `{"storage_mode": "browser"}`, []string{"storage_mode", "browser"}},
		{"empty_storage_mode", `{"storage_mode": ""}`, []string{"storage_mode"}},
		{"empty_database", `{"database": ""}`, []string{"database"}},
		{"memory_database", `{"database": ":memory:"}`, []string{"database", ":memory:"}},
		{"empty_data_dirs", `{"data_dirs": []}`, []string{"data_dirs"}},
		{"empty_data_dir_item", `{"data_dirs": ["data", "  "]}`, []string{"data_dirs"}},
		{"secret_api_key", `{"api_key": "sk-test"}`, []string{"api_key", "environment"}},
		{"secret_password", `{"password": "hunter2"}`, []string{"password", "environment"}},
		{"secret_token", `{"token": "tok"}`, []string{"token", "environment"}},
		{"secret_field", `{"secret": "shh"}`, []string{"secret", "environment"}},
		{"nested_secret", `{"provider": {"openrouter_api_key": "sk-test"}}`, []string{"openrouter_api_key", "environment"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := writeCase(tc.name, tc.body)
			_, err := bootstrap.LoadInstanceFile(p)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			for _, sub := range tc.wantSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q lacks %q", err, sub)
				}
			}
			if !strings.Contains(err.Error(), p) {
				t.Errorf("error %q lacks file path %q", err, p)
			}
		})
	}
}

func TestLoadInstanceFileStorePromptsDefaultAndOverride(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	omitted := filepath.Join(dir, "omitted.json")
	writeJSONFile(t, omitted, map[string]any{"starting_world": "death_flag"})
	cfgOmitted, err := bootstrap.LoadInstanceFile(omitted)
	if err != nil {
		t.Fatal(err)
	}
	if cfgOmitted.StorePrompts == nil || !*cfgOmitted.StorePrompts {
		t.Fatalf("omitted StorePrompts = %v, want true", cfgOmitted.StorePrompts)
	}

	disabled := filepath.Join(dir, "disabled.json")
	writeJSONFile(t, disabled, map[string]any{"store_prompts": false})
	cfgDisabled, err := bootstrap.LoadInstanceFile(disabled)
	if err != nil {
		t.Fatal(err)
	}
	if cfgDisabled.StorePrompts == nil || *cfgDisabled.StorePrompts {
		t.Fatalf("disabled StorePrompts = %v, want false", cfgDisabled.StorePrompts)
	}
}

func TestBuildRejectsUnsupportedStorageModeAndBadDataDirs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	badMode := config(t)
	badMode.StorageMode = "browser"
	if app, err := bootstrap.Build(ctx, badMode); err == nil {
		_ = app.Close()
		t.Fatal("want error for unsupported StorageMode")
	} else if !strings.Contains(err.Error(), "browser") {
		t.Errorf("error %q lacks mode name", err)
	}

	missingDir := filepath.Join(t.TempDir(), "missing-data")
	badDir := config(t)
	badDir.DataDirs = []string{missingDir}
	if app, err := bootstrap.Build(ctx, badDir); err == nil {
		_ = app.Close()
		t.Fatal("want error for missing data dir")
	} else if !strings.Contains(err.Error(), missingDir) {
		t.Errorf("error %q lacks path %q", err, missingDir)
	}

	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	fileDir := config(t)
	fileDir.DataDirs = []string{notADir}
	if app, err := bootstrap.Build(ctx, fileDir); err == nil {
		_ = app.Close()
		t.Fatal("want error for non-directory data dir")
	} else if !strings.Contains(err.Error(), notADir) {
		t.Errorf("error %q lacks path %q", err, notADir)
	}
}

func writeJSONFile(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func httpGetText(t *testing.T, rawURL string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d: %s", rawURL, res.StatusCode, body)
	}
	return string(body)
}

func waitHTTPIdle(t *testing.T, addr string, sig *stepSignal) {
	t.Helper()
	for {
		ch := sig.next()
		if httpGetText(t, "http://"+addr+"/debug/is_busy") == "false" {
			return
		}
		<-ch
	}
}

func TestInstanceFileStorePromptsFalseEnforcesNonStorage(t *testing.T) {
	t.Parallel()
	mockDir := mockData(t)
	dbPath := filepath.Join(t.TempDir(), "db.sqlite")

	// Seed a database with StopStoringPrompts off and one recorded call holding a stored prompt.
	seedSig := newStepSignal()
	seedCfg := bootstrap.DefaultConfig()
	seedCfg.DataDirs = []string{mockDir}
	seedCfg.DBPath = dbPath
	seedCfg.Observer = seedSig
	seedApp, err := bootstrap.Build(context.Background(), seedCfg)
	if err != nil {
		t.Fatalf("seed Build: %v", err)
	}
	seedReq := httptest.NewRequest(http.MethodPost, "/action", strings.NewReader(url.Values{"command": {"seed stored prompt"}}.Encode()))
	seedReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	seedRec := httptest.NewRecorder()
	seedApp.Handler.ServeHTTP(seedRec, seedReq)
	if seedRec.Code != http.StatusOK {
		_ = seedApp.Close()
		t.Fatalf("seed POST /action = %d: %s", seedRec.Code, seedRec.Body)
	}
	waitIdle(context.Background(), t, seedApp, seedSig, seedApp.Game)
	if err := seedApp.Close(); err != nil {
		t.Fatal(err)
	}

	instPath := filepath.Join(t.TempDir(), "instance.json")
	writeJSONFile(t, instPath, map[string]any{
		"address":       "127.0.0.1:0",
		"storage_mode":  "sqlite",
		"database":      dbPath,
		"data_dirs":     []string{mockDir},
		"store_prompts": false,
	})
	cfg, err := bootstrap.LoadInstanceFile(instPath)
	if err != nil {
		t.Fatalf("LoadInstanceFile: %v", err)
	}
	sig := newStepSignal()
	cfg.Observer = sig

	addr := servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]

	llmMsgOpenRe := regexp.MustCompile(`id="llm-msg-open-(\d+)"`)
	extractIDs := func(html string) []string {
		matches := llmMsgOpenRe.FindAllStringSubmatch(html, -1)
		ids := make([]string, 0, len(matches))
		for _, m := range matches {
			ids = append(ids, m[1])
		}
		return ids
	}

	// Non-storage notice shows even though the DB Settings record still has StopStoringPrompts=false.
	beforePanel := httpGetText(t, "http://"+addr+"/screen?parts=llm-messages")
	if !strings.Contains(beforePanel, `id="llm-messages-notice"`) {
		t.Fatalf("llm-messages panel missing notice:\n%s", beforePanel)
	}
	oldIDs := extractIDs(beforePanel)
	if len(oldIDs) == 0 {
		t.Fatalf("expected seeded LLM messages in panel:\n%s", beforePanel)
	}
	oldSet := make(map[string]bool, len(oldIDs))
	for _, id := range oldIDs {
		oldSet[id] = true
	}

	// Settings shows the switch on and disabled with the instance-file note and purge control.
	settingsPanel := httpGetText(t, "http://"+addr+"/screen?parts=settings")
	for _, want := range []string{
		`id="stop-storing-prompts-switch"`,
		`aria-checked="true"`,
		` disabled`,
		`id="prompt-storage-forced-note"`,
		`id="purge-stored-prompts-open"`,
	} {
		if !strings.Contains(settingsPanel, want) {
			t.Fatalf("settings panel missing %q:\n%s", want, settingsPanel)
		}
	}

	// Turning prompt storage back on is refused with 400.
	enableStatus, enableBody := httpPostForm(t, "http://"+addr+"/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"false"},
	})
	if enableStatus != http.StatusBadRequest || !strings.Contains(enableBody, "instance file") {
		t.Fatalf("POST /settings/prompt-storage = (%d, %q), want 400 mentioning instance file", enableStatus, enableBody)
	}

	// Playing a new Action stores no prompt, reply, or parsed text.
	actStatus, actBody := httpPostForm(t, "http://"+addr+"/action", url.Values{"command": {"inspect the stone gate"}})
	if actStatus != http.StatusOK {
		t.Fatalf("POST /action = %d: %s", actStatus, actBody)
	}
	waitHTTPIdle(t, addr, sig)

	afterPanel := httpGetText(t, "http://"+addr+"/screen?parts=llm-messages")
	var newIDs []string
	for _, id := range extractIDs(afterPanel) {
		if !oldSet[id] {
			newIDs = append(newIDs, id)
		}
	}
	if len(newIDs) < 2 {
		t.Fatalf("expected at least 2 new LLM messages (Narrator + Quantifier), got %v", newIDs)
	}
	for _, id := range newIDs {
		detail := httpGetText(t, "http://"+addr+"/fragment/llm-messages/"+id)
		if !strings.Contains(detail, "No prompt or reply is stored for this call.") {
			t.Fatalf("new call %s stored prompt/reply:\n%s", id, detail)
		}
		for _, forbidden := range []string{"inspect the stone gate", "[MockNarration]", "Raw Request JSON", "Raw Response JSON"} {
			if strings.Contains(detail, forbidden) {
				t.Fatalf("new call %s leaked %q:\n%s", id, forbidden, detail)
			}
		}
	}

	// Purging previously stored prompts is still allowed.
	purgeStatus, purgeBody := httpPostForm(t, "http://"+addr+"/settings/prompt-storage/purge", nil)
	if purgeStatus != http.StatusOK {
		t.Fatalf("POST /settings/prompt-storage/purge = (%d, %q), want 200", purgeStatus, purgeBody)
	}
	for _, id := range oldIDs {
		detail := httpGetText(t, "http://"+addr+"/fragment/llm-messages/"+id)
		if !strings.Contains(detail, "No prompt or reply is stored for this call.") || strings.Contains(detail, "seed stored prompt") {
			t.Fatalf("seeded call %s not purged:\n%s", id, detail)
		}
	}
}

func httpPostForm(t *testing.T, rawURL string, form url.Values) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, rawURL, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}
