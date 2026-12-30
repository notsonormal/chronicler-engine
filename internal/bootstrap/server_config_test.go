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

func TestExampleServerConfigLoadsAndValidates(t *testing.T) {
	t.Parallel()
	examplePath := filepath.Join("..", "..", "server.example.json")
	cfg, err := bootstrap.LoadServerConfig(examplePath)
	if err != nil {
		t.Fatalf("LoadServerConfig(%s): %v", examplePath, err)
	}
	if cfg.Addr != "127.0.0.1:3000" {
		t.Errorf("Addr = %q, want 127.0.0.1:3000", cfg.Addr)
	}
	if cfg.AllowUnauthenticatedNetwork {
		t.Errorf("AllowUnauthenticatedNetwork = true, want false")
	}
	if cfg.StorageMode != bootstrap.StorageSQLite {
		t.Errorf("StorageMode = %q, want %q", cfg.StorageMode, bootstrap.StorageSQLite)
	}
	wantDB := filepath.Join("db", "chronicler.sqlite")
	if cfg.DBPath != wantDB {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, wantDB)
	}
	wantData := []string{"data"}
	if !slices.Equal(cfg.DataDirs, wantData) {
		t.Errorf("DataDirs = %v, want %v", cfg.DataDirs, wantData)
	}
	if cfg.World != "" || cfg.Persona != "leon_blackwood" {
		t.Errorf("starting world/persona = (%q, %q)", cfg.World, cfg.Persona)
	}
	if cfg.StorePrompts == nil || !*cfg.StorePrompts {
		t.Errorf("StorePrompts = %v, want true", cfg.StorePrompts)
	}

	cfg.DBPath = filepath.Join(t.TempDir(), "example.sqlite")
	cfg.DataDirs = []string{filepath.Join("..", "..", "data")}
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("bootstrap.Build with example server config: %v", err)
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadServerConfigResolvesRelativePathsFromCWD(t *testing.T) {
	t.Parallel()
	nestedDir := filepath.Join(t.TempDir(), "configs", "nested")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(nestedDir, "server.json")
	writeJSONFile(t, cfgPath, map[string]any{
		"database":  "./db/../db/custom.sqlite",
		"data_dirs": []string{"./data/", "sub/../extra-data/"},
	})
	cfg, err := bootstrap.LoadServerConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig(%s): %v", cfgPath, err)
	}
	wantDB := filepath.Join("db", "custom.sqlite")
	if cfg.DBPath != wantDB {
		t.Errorf("DBPath = %q, want %q (relative to CWD, not %s)", cfg.DBPath, wantDB, nestedDir)
	}
	wantDirs := []string{"data", "extra-data"}
	if !slices.Equal(cfg.DataDirs, wantDirs) {
		t.Errorf("DataDirs = %v, want %v (relative to CWD, not %s)", cfg.DataDirs, wantDirs, nestedDir)
	}

	absDir := filepath.Join(t.TempDir(), "abs-data")
	absDB := filepath.Join(t.TempDir(), "abs", "game.sqlite")
	absCfgPath := filepath.Join(nestedDir, "abs-server.json")
	writeJSONFile(t, absCfgPath, map[string]any{
		"database":  absDB + string(filepath.Separator) + ".." + string(filepath.Separator) + "game.sqlite",
		"data_dirs": []string{absDir + string(filepath.Separator)},
	})
	absCfg, err := bootstrap.LoadServerConfig(absCfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig(%s): %v", absCfgPath, err)
	}
	if absCfg.DBPath != absDB {
		t.Errorf("abs DBPath = %q, want %q", absCfg.DBPath, absDB)
	}
	if !slices.Equal(absCfg.DataDirs, []string{absDir}) {
		t.Errorf("abs DataDirs = %v, want [%s]", absCfg.DataDirs, absDir)
	}
}

func TestStartWithoutServerConfigBehavesAsBefore(t *testing.T) {
	t.Parallel()
	defaults := bootstrap.DefaultConfig()
	if defaults.Addr != "127.0.0.1:3000" || defaults.AllowUnauthenticatedNetwork || defaults.StorageMode != bootstrap.StorageSQLite ||
		!slices.Equal(defaults.DataDirs, []string{"data"}) || defaults.DBPath != "db/chronicler.sqlite" ||
		defaults.World != "" || defaults.Persona != "leon_blackwood" ||
		defaults.StorePrompts == nil || !*defaults.StorePrompts {
		t.Fatalf("unexpected DefaultConfig: %+v", defaults)
	}

	cfg := config(t)
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Build without server config: %v", err)
	}
	defer func() { _ = app.Close() }()
	if app.Game == 0 {
		t.Fatal("expected an active boot Game")
	}
}

func writePrivateObsidianKeepDir(t *testing.T, privatePNG []byte) string {
	t.Helper()
	privateDir := filepath.Join(t.TempDir(), "private-data")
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
	return privateDir
}

func TestTwoServersRunFromTwoServerConfigsWithSeparateWorldsAndImages(t *testing.T) {
	t.Parallel()
	shippedMockDir := mockData(t)

	// Extra private folder holding only a private World, Character, World Persona, and image
	// (no settings.json, no prompt_presets/).
	privatePNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	privateDir := writePrivateObsidianKeepDir(t, privatePNG)

	inst1Dir := t.TempDir()
	inst1Path := filepath.Join(inst1Dir, "public.json")
	writeJSONFile(t, inst1Path, map[string]any{
		"address":          "127.0.0.1:0",
		"storage_mode":     "sqlite",
		"database":         filepath.Join(inst1Dir, "public.sqlite"),
		"data_dirs":        []string{shippedMockDir},
		"starting_world":   "death_flag",
		"starting_persona": "leon_blackwood",
		"store_prompts":    true,
	})

	inst2Dir := t.TempDir()
	inst2Path := filepath.Join(inst2Dir, "private.json")
	writeJSONFile(t, inst2Path, map[string]any{
		"address":          "127.0.0.1:0",
		"storage_mode":     "sqlite",
		"database":         filepath.Join(inst2Dir, "db", "private.sqlite"),
		"data_dirs":        []string{shippedMockDir, privateDir},
		"starting_world":   "obsidian_keep",
		"starting_persona": "warden",
		"store_prompts":    false,
	})

	cfg1, err := bootstrap.LoadServerConfig(inst1Path)
	if err != nil {
		t.Fatalf("LoadServerConfig(inst1): %v", err)
	}
	cfg2, err := bootstrap.LoadServerConfig(inst2Path)
	if err != nil {
		t.Fatalf("LoadServerConfig(inst2): %v", err)
	}
	if cfg2.StorePrompts == nil || *cfg2.StorePrompts {
		t.Fatalf("inst2 StorePrompts = %v, want false", cfg2.StorePrompts)
	}
	sig2 := newStepSignal()
	cfg2.Observer = sig2

	addr1 := servingAddr.FindStringSubmatch(startEngine(t, cfg1))[1]
	addr2 := servingAddr.FindStringSubmatch(startEngine(t, cfg2))[1]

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

func TestAppendDataDirsAndBuildLoadsExtraWorldAndImages(t *testing.T) {
	t.Parallel()
	shippedMockDir := mockData(t)
	privatePNG := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	privateDir := writePrivateObsidianKeepDir(t, privatePNG)

	sep := string(os.PathListSeparator)
	extraRaw := strings.Join([]string{
		"  ",
		shippedMockDir + string(filepath.Separator),
		" " + privateDir + " ",
		privateDir + string(filepath.Separator),
	}, sep)

	cfg := bootstrap.DefaultConfig()
	cfg.Addr = "127.0.0.1:0"
	cfg.DBPath = filepath.Join(t.TempDir(), "extra.sqlite")
	cfg.DataDirs = bootstrap.AppendDataDirs([]string{shippedMockDir}, extraRaw)
	if !slices.Equal(cfg.DataDirs, []string{shippedMockDir, privateDir}) {
		t.Fatalf("AppendDataDirs = %v, want [%s %s]", cfg.DataDirs, shippedMockDir, privateDir)
	}

	addr := servingAddr.FindStringSubmatch(startEngine(t, cfg))[1]
	worlds := httpGetText(t, "http://"+addr+"/screen?parts=worlds")
	if !strings.Contains(worlds, "Death Flag") || !strings.Contains(worlds, "Obsidian Keep") {
		t.Fatalf("worlds missing shipped or private World:\n%s", worlds)
	}

	imgReq, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/data/images/obsidian_keep/hall.png", nil)
	if err != nil {
		t.Fatal(err)
	}
	imgRes, err := http.DefaultClient.Do(imgReq)
	if err != nil {
		t.Fatal(err)
	}
	imgBytes, err := io.ReadAll(imgRes.Body)
	_ = imgRes.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if imgRes.StatusCode != http.StatusOK || string(imgBytes) != string(privatePNG) {
		t.Fatalf("private image = %d len=%d, want 200 len=%d", imgRes.StatusCode, len(imgBytes), len(privatePNG))
	}
}

func TestLoadServerConfigValidationErrors(t *testing.T) {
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
	if _, err := bootstrap.LoadServerConfig(missingPath); err == nil || !strings.Contains(err.Error(), missingPath) {
		t.Fatalf("missing file error = %v, want path %q", err, missingPath)
	}
	if _, err := bootstrap.LoadServerConfig(dir); err == nil || !strings.Contains(err.Error(), dir) {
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
		{"unsupported_storage_mode", `{"storage_mode": "redis"}`, []string{"storage_mode", "redis"}},
		{"empty_storage_mode", `{"storage_mode": ""}`, []string{"storage_mode"}},
		{"empty_database", `{"database": ""}`, []string{"database"}},
		{"memory_database", `{"database": ":memory:"}`, []string{"database", ":memory:"}},
		{"empty_data_dirs", `{"data_dirs": []}`, []string{"data_dirs"}},
		{"empty_data_dir_item", `{"data_dirs": ["data", "  "]}`, []string{"data_dirs"}},
		{"secret_api_key", `{"api_key": "sk-test"}`, []string{"api_key", "environment"}},
		{"secret_password", `{"password": "hunter2"}`, []string{"password", "environment"}},
		{"secret_token", `{"token": "tok"}`, []string{"token", "environment"}},
		{"secret_field", `{"secret": "shh"}`, []string{"secret", "environment"}},
		{"secret_auth", `{"auth": "yes"}`, []string{"auth", "environment"}},
		{"secret_auth_token", `{"auth_token": "tok"}`, []string{"auth_token", "environment"}},
		{"nested_allow_unauthenticated", `{"nested": {"allow_unauthenticated_network": true}}`, []string{"allow_unauthenticated_network", "environment"}},
		{"nested_secret", `{"provider": {"openrouter_api_key": "sk-test"}}`, []string{"openrouter_api_key", "environment"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := writeCase(tc.name, tc.body)
			_, err := bootstrap.LoadServerConfig(p)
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

func TestLoadServerConfigStorePromptsDefaultAndOverride(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	omitted := filepath.Join(dir, "omitted.json")
	writeJSONFile(t, omitted, map[string]any{"starting_world": "death_flag"})
	cfgOmitted, err := bootstrap.LoadServerConfig(omitted)
	if err != nil {
		t.Fatal(err)
	}
	if cfgOmitted.StorePrompts == nil || !*cfgOmitted.StorePrompts {
		t.Fatalf("omitted StorePrompts = %v, want true", cfgOmitted.StorePrompts)
	}

	disabled := filepath.Join(dir, "disabled.json")
	writeJSONFile(t, disabled, map[string]any{"store_prompts": false})
	cfgDisabled, err := bootstrap.LoadServerConfig(disabled)
	if err != nil {
		t.Fatal(err)
	}
	if cfgDisabled.StorePrompts == nil || *cfgDisabled.StorePrompts {
		t.Fatalf("disabled StorePrompts = %v, want false", cfgDisabled.StorePrompts)
	}

	browser := filepath.Join(dir, "browser.json")
	writeJSONFile(t, browser, map[string]any{"storage_mode": "browser", "store_prompts": true})
	cfgBrowser, err := bootstrap.LoadServerConfig(browser)
	if err != nil {
		t.Fatal(err)
	}
	if cfgBrowser.StorageMode != bootstrap.StorageBrowser {
		t.Fatalf("browser StorageMode = %q, want %q", cfgBrowser.StorageMode, bootstrap.StorageBrowser)
	}
	if cfgBrowser.StorePrompts == nil || *cfgBrowser.StorePrompts {
		t.Fatalf("browser StorePrompts = %v, want false (forced)", cfgBrowser.StorePrompts)
	}
}

func TestBuildRejectsUnsupportedStorageModeAndBadDataDirs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	badMode := config(t)
	badMode.StorageMode = "redis"
	if app, err := bootstrap.Build(ctx, badMode); err == nil {
		_ = app.Close()
		t.Fatal("want error for unsupported StorageMode")
	} else if !strings.Contains(err.Error(), "redis") {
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

func TestServerConfigStorePromptsFalseEnforcesNonStorage(t *testing.T) {
	t.Parallel()
	mockDir := mockData(t)
	dbPath := filepath.Join(t.TempDir(), "db.sqlite")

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

	cfgPath := filepath.Join(t.TempDir(), "server.json")
	writeJSONFile(t, cfgPath, map[string]any{
		"address":       "127.0.0.1:0",
		"storage_mode":  "sqlite",
		"database":      dbPath,
		"data_dirs":     []string{mockDir},
		"store_prompts": false,
	})
	cfg, err := bootstrap.LoadServerConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig: %v", err)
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

	enableStatus, enableBody := httpPostForm(t, "http://"+addr+"/settings/prompt-storage", url.Values{
		"stop_storing_prompts": {"false"},
	})
	if enableStatus != http.StatusBadRequest || !strings.Contains(enableBody, "server config") {
		t.Fatalf("POST /settings/prompt-storage = (%d, %q), want 400 mentioning server config", enableStatus, enableBody)
	}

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

func TestNonLoopbackStartupGuard(t *testing.T) {
	t.Parallel()
	noEnv := func(string) string { return "" }

	for _, addr := range []string{"0.0.0.0:3000", ":3000", "[::]:3000", "192.168.1.25:3000", "example.com:3000"} {
		cfg := config(t)
		cfg.Addr = addr
		cfg.Env = noEnv
		err := bootstrap.Run(t.Context(), cfg, nil)
		if err == nil || !strings.Contains(err.Error(), "CHRONICLER_PASSWORD") || !strings.Contains(err.Error(), "allow_unauthenticated_network") {
			t.Fatalf("Run(%q) without password = %v, want non-loopback refusal", addr, err)
		}
	}

	for _, addr := range []string{"127.0.0.1:0", "[::1]:0", "localhost:0"} {
		cfg := config(t)
		cfg.Addr = addr
		cfg.Env = noEnv
		if err := bootstrap.ValidateNetworkGuard(cfg); err != nil {
			t.Errorf("ValidateNetworkGuard(%q) = %v, want nil for loopback", addr, err)
		}
	}

	// Password via Env allows non-loopback startup.
	withPW := config(t)
	withPW.Addr = "0.0.0.0:0"
	withPW.DataDirs = []string{mockData(t)}
	withPW.Env = func(k string) string {
		if k == "CHRONICLER_PASSWORD" {
			return "network-pass"
		}
		return ""
	}
	logOut := startEngine(t, withPW)
	if !servingAddr.MatchString(logOut) {
		t.Fatalf("expected non-loopback server with password to start: %s", logOut)
	}

	// Browser storage mode exception passes the guard cleanly.
	browserCfg := config(t)
	browserCfg.Addr = "0.0.0.0:3000"
	browserCfg.StorageMode = "browser"
	browserCfg.Env = noEnv
	if err := bootstrap.ValidateNetworkGuard(browserCfg); err != nil {
		t.Fatalf("ValidateNetworkGuard(browser mode) = %v, want nil", err)
	}

	// Explicit allow_unauthenticated_network: true in Server config loads and allows non-loopback startup.
	cfgPath := filepath.Join(t.TempDir(), "allow-net.json")
	writeJSONFile(t, cfgPath, map[string]any{
		"address":                       "0.0.0.0:0",
		"database":                      filepath.Join(t.TempDir(), "allow.sqlite"),
		"data_dirs":                     []string{mockData(t)},
		"allow_unauthenticated_network": true,
	})
	loaded, err := bootstrap.LoadServerConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig(allow_unauthenticated_network): %v", err)
	}
	if !loaded.AllowUnauthenticatedNetwork {
		t.Fatal("AllowUnauthenticatedNetwork = false, want true")
	}
	loaded.Env = noEnv
	if out := startEngine(t, loaded); !servingAddr.MatchString(out) {
		t.Fatalf("expected allow_unauthenticated_network server to start: %s", out)
	}
}
