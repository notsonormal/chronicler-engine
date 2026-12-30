package bootstrap_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/sealer"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func testB64Key(seed byte) string {
	b := make([]byte, sealer.KeyBytes)
	for i := range b {
		b[i] = seed + byte(i)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func envLookup(m map[string]string) func(string) string {
	return func(k string) string {
		return m[k]
	}
}

func TestLoadServerConfigEncryptionKeyFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	nested := filepath.Join(dir, "nested")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(nested, "server.json")
	writeJSONFile(t, cfgPath, map[string]any{
		"encryption_key_file": "./keys/../secrets/engine.key",
	})
	cfg, err := bootstrap.LoadServerConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig: %v", err)
	}
	want := filepath.Join("secrets", "engine.key")
	if cfg.EncryptionKeyFile != want {
		t.Fatalf("EncryptionKeyFile = %q, want %q", cfg.EncryptionKeyFile, want)
	}

	for _, tc := range []struct {
		name     string
		body     string
		wantSubs []string
	}{
		{"empty_key_file", `{"encryption_key_file": "   "}`, []string{"encryption_key_file", "empty"}},
		{"null_key_file", `{"encryption_key_file": null}`, []string{"encryption_key_file", "null"}},
		{"raw_encryption_key", `{"encryption_key": "abc"}`, []string{"encryption_key", "environment"}},
		{"nested_encryption_key_file", `{"nested": {"encryption_key_file": "a"}}`, []string{"encryption_key_file", "environment"}},
		{"api_key", `{"api_key": "sk-test"}`, []string{"api_key", "environment"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := filepath.Join(dir, tc.name+".json")
			if err := os.WriteFile(p, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := bootstrap.LoadServerConfig(p)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			for _, sub := range tc.wantSubs {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error %q lacks %q", err, sub)
				}
			}
		})
	}
}

func TestEncryptionKeyConfigValidationAndPrecedence(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dataDir := mockData(t)

	badEnvCfg := bootstrap.Config{
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": "too-short"}),
	}
	if app, err := bootstrap.Build(ctx, badEnvCfg); err == nil {
		_ = app.Close()
		t.Fatal("expected Build to reject bad CHRONICLER_ENCRYPTION_KEY")
	} else if !strings.Contains(err.Error(), "CHRONICLER_ENCRYPTION_KEY") {
		t.Fatalf("error %q lacks CHRONICLER_ENCRYPTION_KEY", err)
	}

	missingFile := filepath.Join(t.TempDir(), "missing.key")
	missingCfg := bootstrap.Config{
		StorageMode:       bootstrap.StorageBrowser,
		DataDirs:          []string{dataDir},
		Persona:           "leon_blackwood",
		EncryptionKeyFile: missingFile,
		Env:               envLookup(nil),
	}
	if app, err := bootstrap.Build(ctx, missingCfg); err == nil {
		_ = app.Close()
		t.Fatal("expected Build to reject missing encryption_key_file")
	} else if !strings.Contains(err.Error(), missingFile) {
		t.Fatalf("error %q lacks file path %q", err, missingFile)
	}

	emptyFile := filepath.Join(t.TempDir(), "empty.key")
	if err := os.WriteFile(emptyFile, []byte("\n  \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	emptyCfg := missingCfg
	emptyCfg.EncryptionKeyFile = emptyFile
	if app, err := bootstrap.Build(ctx, emptyCfg); err == nil {
		_ = app.Close()
		t.Fatal("expected Build to reject empty encryption_key_file")
	} else if !strings.Contains(err.Error(), emptyFile) {
		t.Fatalf("error %q lacks file path %q", err, emptyFile)
	}

	// CHRONICLER_ENCRYPTION_KEY overrides encryption_key_file when both are set.
	keyEnv := testB64Key(0x20)
	keyFile := filepath.Join(t.TempDir(), "other.key")
	if err := os.WriteFile(keyFile, []byte(testB64Key(0x70)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(t.TempDir(), "precedence.sqlite")
	app1, err := bootstrap.Build(ctx, bootstrap.Config{
		StorageMode:       bootstrap.StorageSQLite,
		DBPath:            dbPath,
		DataDirs:          []string{dataDir},
		Persona:           "leon_blackwood",
		EncryptionKeyFile: keyFile,
		Env:               envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": keyEnv}),
	})
	if err != nil {
		t.Fatalf("Build with both env and file: %v", err)
	}
	status, body := httpPostFormHandler(app1.Handler, "/connections/add", url.Values{
		"conn_name":     {"Precedence LLM"},
		"conn_provider": {"openrouter"},
		"conn_model":    {"openai/gpt-4o-mini"},
		"conn_api_key":  {"sk-precedence-secret"},
	})
	if status != http.StatusOK {
		_ = app1.Close()
		t.Fatalf("POST /connections/add = (%d, %s)", status, body)
	}
	_ = app1.Close()

	// Opening with only the file key fails because env key encrypted the row.
	if bad, err := bootstrap.Build(ctx, bootstrap.Config{
		StorageMode:       bootstrap.StorageSQLite,
		DBPath:            dbPath,
		DataDirs:          []string{dataDir},
		Persona:           "leon_blackwood",
		EncryptionKeyFile: keyFile,
		Env:               envLookup(nil),
	}); err == nil {
		_ = bad.Close()
		t.Fatal("expected Build with file key only to fail when env key encrypted the DB")
	}
	// Opening with only the env key succeeds.
	app2, err := bootstrap.Build(ctx, bootstrap.Config{
		StorageMode: bootstrap.StorageSQLite,
		DBPath:      dbPath,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": keyEnv}),
	})
	if err != nil {
		t.Fatalf("Build with env key: %v", err)
	}
	_ = app2.Close()
}

// [docs/specs/settings.md] SCENARIO: 60
func TestSQLiteEncryptionAtRestRotationStartupCheckAndOfflineExport(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	dataDir := mockData(t)
	dbPath := filepath.Join(dir, "encrypted.sqlite")
	keyFile := filepath.Join(dir, "keys.txt")
	k1 := testB64Key(0x10)
	k2 := testB64Key(0x50)
	wrongKey := testB64Key(0x90)
	if err := os.WriteFile(keyFile, []byte(k1+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	serverCfgPath := filepath.Join(dir, "server.json")
	writeJSONFile(t, serverCfgPath, map[string]any{
		"address":             "127.0.0.1:0",
		"storage_mode":        "sqlite",
		"database":            dbPath,
		"data_dirs":           []string{dataDir},
		"starting_persona":    "leon_blackwood",
		"encryption_key_file": keyFile,
	})
	cfg, err := bootstrap.LoadServerConfig(serverCfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig: %v", err)
	}
	cfg.Env = envLookup(nil)

	llmSrv, llmCalls, llmMu := startStubLLMServer(t)
	const secretAPIKey = "sk-sqlite-live-secret-9988"

	sig1 := newStepSignal()
	cfg.Observer = sig1
	app1, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatalf("initial Build: %v", err)
	}
	if status, body := httpPostFormHandler(app1.Handler, "/connections/add", url.Values{
		"conn_name":     {"Encrypted LLM"},
		"conn_provider": {"openrouter"},
		"conn_model":    {"openai/gpt-4o-mini"},
		"conn_api_key":  {secretAPIKey},
		"conn_base_url": {llmSrv.URL},
	}); status != http.StatusOK {
		_ = app1.Close()
		t.Fatalf("POST /connections/add = (%d, %s)", status, body)
	}
	settingsHTML := httpGetHandler(app1.Handler, "/screen?parts=settings")
	connID := extractLastConnectionID(t, settingsHTML)
	if status, body := httpPostFormHandler(app1.Handler, "/connections/set-narrator", url.Values{"connection_id": {connID}}); status != http.StatusOK {
		_ = app1.Close()
		t.Fatalf("set-narrator = (%d, %s)", status, body)
	}
	if status, body := httpPostFormHandler(app1.Handler, "/action", url.Values{"command": {"knock on the oak door"}}); status != http.StatusOK {
		_ = app1.Close()
		t.Fatalf("POST /action = (%d, %s)", status, body)
	}
	waitIdle(ctx, t, app1, sig1, app1.Game)
	if err := app1.Close(); err != nil {
		t.Fatalf("Close app1: %v", err)
	}

	llmMu.Lock()
	if len(*llmCalls) == 0 || (*llmCalls)[0].auth != "Bearer "+secretAPIKey {
		llmMu.Unlock()
		t.Fatalf("expected live call with Bearer %s, got %+v", secretAPIKey, *llmCalls)
	}
	llmMu.Unlock()

	// Verify SQLite file on disk holds enc:v1: ciphertext and no plaintext key bytes.
	rawBytes, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(rawBytes, []byte(secretAPIKey)) {
		t.Fatalf("plaintext API key found in SQLite file %s", dbPath)
	}
	rawSQL, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	var dbStoredKey string
	if err := rawSQL.QueryRowContext(ctx, "SELECT api_key FROM connections WHERE id=?", connID).Scan(&dbStoredKey); err != nil {
		_ = rawSQL.Close()
		t.Fatal(err)
	}
	_ = rawSQL.Close()
	if !strings.HasPrefix(dbStoredKey, "enc:v1:") || strings.Contains(dbStoredKey, secretAPIKey) {
		t.Fatalf("connections.api_key = %q, want enc:v1: ciphertext", dbStoredKey)
	}

	// Starting without key or with wrong key fails startup clearly.
	noKeyCfg := cfg
	noKeyCfg.EncryptionKeyFile = ""
	if bad, err := bootstrap.Build(ctx, noKeyCfg); err == nil {
		_ = bad.Close()
		t.Fatal("expected Build without encryption key to fail")
	} else if !strings.Contains(err.Error(), "encryption key") {
		t.Fatalf("missing key error = %q, want encryption key mention", err)
	}

	wrongCfg := cfg
	wrongCfg.Env = envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": wrongKey})
	if bad, err := bootstrap.Build(ctx, wrongCfg); err == nil {
		_ = bad.Close()
		t.Fatal("expected Build with wrong encryption key to fail")
	} else if !strings.Contains(err.Error(), "encryption key") {
		t.Fatalf("wrong key error = %q, want encryption key mention", err)
	}

	// Offline export succeeds without any encryption key and outputs zero API key bytes.
	expBytes, err := bootstrap.Export(ctx, bootstrap.ExportConfig{
		DataDirs: []string{dataDir},
		DBPath:   dbPath,
		Game:     "active",
	})
	if err != nil {
		t.Fatalf("offline Export failed: %v", err)
	}
	if bytes.Contains(expBytes, []byte(secretAPIKey)) || bytes.Contains(expBytes, []byte("enc:v1:")) || bytes.Contains(expBytes, []byte(`"api_key"`)) {
		t.Fatalf("offline Export leaked key material: %s", expBytes)
	}

	// Rotate keys: prepend k2 ahead of k1, save Settings to re-encrypt with k2, then drop k1.
	if err := os.WriteFile(keyFile, []byte(k2+"\n"+k1+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	appRot, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatalf("Build with rotated keys: %v", err)
	}
	if status, body := httpPostFormHandler(appRot.Handler, "/connections/"+connID+"/edit", url.Values{
		"conn_id":       {connID},
		"conn_name":     {"Encrypted LLM"},
		"conn_provider": {"openrouter"},
		"conn_model":    {"openai/gpt-4o"},
		"conn_base_url": {llmSrv.URL},
	}); status != http.StatusOK {
		_ = appRot.Close()
		t.Fatalf("POST /connections/%s/edit = (%d, %s)", connID, status, body)
	}
	if err := appRot.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen with k2 alone; it opens and still sends the decrypted API key.
	if err := os.WriteFile(keyFile, []byte(k2+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sig2 := newStepSignal()
	cfg.Observer = sig2
	app2, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatalf("Build with k2 alone after rotation: %v", err)
	}
	defer func() { _ = app2.Close() }()
	llmMu.Lock()
	callsBefore := len(*llmCalls)
	llmMu.Unlock()
	if status, body := httpPostFormHandler(app2.Handler, "/action", url.Values{"command": {"step through the hall"}}); status != http.StatusOK {
		t.Fatalf("POST /action after rotation = (%d, %s)", status, body)
	}
	waitIdle(ctx, t, app2, sig2, app2.Game)
	llmMu.Lock()
	defer llmMu.Unlock()
	if len(*llmCalls) <= callsBefore || (*llmCalls)[len(*llmCalls)-1].auth != "Bearer "+secretAPIKey {
		t.Fatalf("post-rotation call did not use decrypted API key: %+v", (*llmCalls)[callsBefore:])
	}
}

// [docs/specs/visitor_storage.md] SCENARIO: 8
func TestBrowserStorageSealingRotationPlainMigrationAndWrongKey(t *testing.T) {
	t.Parallel()
	dataDir := mockData(t)
	k1 := testB64Key(0x31)
	k2 := testB64Key(0x62)
	wrongKey := testB64Key(0x93)
	const secretKey = "sk-browser-sealed-secret-77"
	const actionText = "unique-lantern-cipher-action"
	const charName = "Cipher Keeper"

	// 1. Sealed server with k1.
	sig1 := newStepSignal()
	base1 := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Observer:    sig1,
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": k1}),
	}))[1]
	c1 := newBrowserTestClient(t)

	if status, body := httpPostFormWithClient(t, c1, base1+"/connections/add", url.Values{
		"conn_name":     {"Sealed Conn"},
		"conn_provider": {"openrouter"},
		"conn_model":    {"openai/gpt-4o-mini"},
		"conn_api_key":  {secretKey},
	}); status != http.StatusOK {
		t.Fatalf("POST /connections/add = (%d, %s)", status, body)
	}
	if status, body := httpPostFormWithClient(t, c1, base1+"/games", url.Values{
		"world_key": {"death_flag"}, "persona_key": {"leon_blackwood"}, "display_name": {"Unchanged Sealed Game"},
		"narrator_mode": {"novel"}, "narrative_perspective": {"third"}, "narrative_tense": {"past"},
		"system_preset_id": {"system_default"}, "quantifier_preset_id": {"quantifier_default"},
		"objective_check_preset_id": {"objective_check_default"},
		"impersonate_preset_id":     {"impersonate_default"}, "options_preset_id": {"options_default"},
	}); status != http.StatusOK {
		t.Fatalf("POST /games = (%d, %s)", status, body)
	}
	if status, body := httpPostFormWithClient(t, c1, base1+"/games/1/switch", url.Values{}); status != http.StatusOK {
		t.Fatalf("switch game 1 = (%d, %s)", status, body)
	}
	if status, body := httpPostFormWithClient(t, c1, base1+"/action", url.Values{"command": {actionText}}); status != http.StatusOK {
		t.Fatalf("POST /action = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, c1, base1, sig1)

	pngBytes := []byte("\x89PNG\r\n\x1a\nbrowser-storage-sealed-portrait")
	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	for k, v := range map[string]string{"id": "cipher_keeper", "name": charName, "description": "Secret portrait."} {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("headshot_upload", "keeper.png")
	_, _ = fw.Write(pngBytes)
	_ = mw.Close()
	upReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, base1+"/worlds/death_flag/characters", &mp)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upRes, err := c1.Do(upReq)
	if err != nil || upRes.StatusCode != http.StatusOK {
		t.Fatalf("POST character upload err=%v status=%v", err, upRes)
	}
	_ = upRes.Body.Close()

	save1 := fetchFullBrowserStorage(t, c1, base1)
	if !sealer.IsSealed(save1.state) {
		t.Fatal("state payload is not sealed")
	}
	for id, gb := range save1.games {
		if !sealer.IsSealed(gb) {
			t.Fatalf("game %s payload is not sealed", id)
		}
	}
	for h, ib := range save1.images {
		if !sealer.IsSealed(ib) {
			t.Fatalf("image %s payload is not sealed", h)
		}
		if bytes.Contains(ib, []byte("CHRIMG")) || bytes.Contains(ib, []byte("PNG")) {
			t.Fatalf("sealed image %s leaked plaintext header", h)
		}
	}
	for label, blob := range map[string][]byte{"state": save1.state, "game1": save1.games["1"], "game2": save1.games["2"]} {
		for _, needle := range []string{secretKey, actionText, charName, "Unchanged Sealed Game", "Sealed Conn"} {
			if bytes.Contains(blob, []byte(needle)) {
				t.Fatalf("sealed %s leaked plaintext %q", label, needle)
			}
		}
	}

	// Unchanged Game 2 and unchanged image keep identical wire hashes across an Action in Game 1.
	if status, body := httpPostFormWithClient(t, c1, base1+"/action", url.Values{"command": {"second-turn-action"}}); status != http.StatusOK {
		t.Fatalf("POST /action 2 = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, c1, base1, sig1)
	m2, _ := getManifestWithClient(t, c1, base1)
	if m2.Games["2"] != save1.manifest.Games["2"] {
		t.Fatalf("unchanged game 2 hash changed: %q -> %q", save1.manifest.Games["2"], m2.Games["2"])
	}
	if m2.Games["1"] == save1.manifest.Games["1"] {
		t.Fatalf("changed game 1 hash did not advance")
	}
	if len(save1.manifest.Images) != 1 {
		t.Fatalf("expected 1 image in manifest, got %v", save1.manifest.Images)
	}
	imgHash := save1.manifest.Images[0]
	if m2.ImageWireHashes[imgHash] != save1.manifest.ImageWireHashes[imgHash] {
		t.Fatalf("unchanged image wire hash changed: %q -> %q", save1.manifest.ImageWireHashes[imgHash], m2.ImageWireHashes[imgHash])
	}
	save2 := fetchFullBrowserStorage(t, c1, base1)

	// 2. Wrong key and missing key both refuse sealed restore with 400.
	baseNoKey := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Env:         envLookup(nil),
	}))[1]
	if code, _ := postRestoreMultipart(t, newBrowserTestClient(t), baseNoKey, strconv.FormatUint(save2.manifest.Generation, 10), save2.state, save2.games, save2.images); code != http.StatusBadRequest {
		t.Fatalf("restore sealed without key = %d, want 400", code)
	}

	baseWrongKey := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": wrongKey}),
	}))[1]
	if code, _ := postRestoreMultipart(t, newBrowserTestClient(t), baseWrongKey, strconv.FormatUint(save2.manifest.Generation, 10), save2.state, save2.games, save2.images); code != http.StatusBadRequest {
		t.Fatalf("restore sealed with wrong key = %d, want 400", code)
	}

	// 3. Key rotation [k2, k1]: restores k1-sealed save and re-seals next save with k2.
	sigRot := newStepSignal()
	baseRot := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Observer:    sigRot,
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": k2 + "," + k1}),
	}))[1]
	cRot := newBrowserTestClient(t)
	if code, body := postRestoreMultipart(t, cRot, baseRot, strconv.FormatUint(save2.manifest.Generation, 10), save2.state, save2.games, save2.images); code != http.StatusOK {
		t.Fatalf("rotated restore = (%d, %s)", code, body)
	}
	if status, body := httpPostFormWithClient(t, cRot, baseRot+"/action", url.Values{"command": {"rotated-browser-turn"}}); status != http.StatusOK {
		t.Fatalf("POST /action on rotated = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, cRot, baseRot, sigRot)
	saveRot := fetchFullBrowserStorage(t, cRot, baseRot)
	if saveRot.manifest.ImageWireHashes[imgHash] == save2.manifest.ImageWireHashes[imgHash] {
		t.Fatalf("rotated server did not re-seal image wire hash")
	}

	// New server with k2 alone accepts the re-sealed save (including re-sealed image).
	baseK2 := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": k2}),
	}))[1]
	if code, body := postRestoreMultipart(t, newBrowserTestClient(t), baseK2, strconv.FormatUint(saveRot.manifest.Generation, 10), saveRot.state, saveRot.games, saveRot.images); code != http.StatusOK {
		t.Fatalf("k2-only restore after rotation = (%d, %s)", code, body)
	}

	// 4. Plain save migration: plain save from unencrypted server restores onto encrypted server and re-seals.
	sigPlain := newStepSignal()
	basePlain := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Observer:    sigPlain,
		Env:         envLookup(nil),
	}))[1]
	cPlain := newBrowserTestClient(t)
	var plainMP bytes.Buffer
	plainMW := multipart.NewWriter(&plainMP)
	for k, v := range map[string]string{"id": "plain_ally", "name": "Plain Ally", "description": "Plain portrait."} {
		_ = plainMW.WriteField(k, v)
	}
	plainFW, _ := plainMW.CreateFormFile("headshot_upload", "plain.png")
	_, _ = plainFW.Write([]byte("\x89PNG\r\n\x1a\nplain-before-seal"))
	_ = plainMW.Close()
	plainImgReq, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, basePlain+"/worlds/death_flag/characters", &plainMP)
	plainImgReq.Header.Set("Content-Type", plainMW.FormDataContentType())
	plainImgRes, err := cPlain.Do(plainImgReq)
	if err != nil || plainImgRes.StatusCode != http.StatusOK {
		t.Fatalf("POST plain character upload err=%v status=%v", err, plainImgRes)
	}
	_ = plainImgRes.Body.Close()

	if status, body := httpPostFormWithClient(t, cPlain, basePlain+"/action", url.Values{"command": {"plain-before-encryption"}}); status != http.StatusOK {
		t.Fatalf("plain action = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, cPlain, basePlain, sigPlain)
	plainSave := fetchFullBrowserStorage(t, cPlain, basePlain)
	if sealer.IsSealed(plainSave.state) || len(plainSave.images) != 1 {
		t.Fatal("unencrypted server state/images mismatch")
	}
	plainImgHash := plainSave.manifest.Images[0]
	if sealer.IsSealed(plainSave.images[plainImgHash]) {
		t.Fatal("unencrypted server unexpectedly sealed image")
	}

	sigMigrated := newStepSignal()
	baseMigrated := "http://" + servingAddr.FindStringSubmatch(startEngine(t, bootstrap.Config{
		Addr:        "127.0.0.1:0",
		StorageMode: bootstrap.StorageBrowser,
		DataDirs:    []string{dataDir},
		Persona:     "leon_blackwood",
		Observer:    sigMigrated,
		Env:         envLookup(map[string]string{"CHRONICLER_ENCRYPTION_KEY": k2}),
	}))[1]
	cMigrated := newBrowserTestClient(t)
	if code, body := postRestoreMultipart(t, cMigrated, baseMigrated, strconv.FormatUint(plainSave.manifest.Generation, 10), plainSave.state, plainSave.games, plainSave.images); code != http.StatusOK {
		t.Fatalf("plain-to-sealed restore = (%d, %s)", code, body)
	}
	if status, body := httpPostFormWithClient(t, cMigrated, baseMigrated+"/action", url.Values{"command": {"now-sealed"}}); status != http.StatusOK {
		t.Fatalf("action after plain restore = (%d, %s)", status, body)
	}
	waitHTTPIdleWithClient(t, cMigrated, baseMigrated, sigMigrated)
	sealedSave := fetchFullBrowserStorage(t, cMigrated, baseMigrated)
	if !sealer.IsSealed(sealedSave.state) || !sealer.IsSealed(sealedSave.games["1"]) || !sealer.IsSealed(sealedSave.images[plainImgHash]) {
		t.Fatal("migrated server did not seal next save state, game, and image")
	}
}

func httpPostFormHandler(h http.Handler, path string, form url.Values) (int, string) {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func httpGetHandler(h http.Handler, path string) string {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Body.String()
}

func extractLastConnectionID(t *testing.T, settingsHTML string) string {
	t.Helper()
	const prefix = `id="connection-edit-open-`
	idx := strings.LastIndex(settingsHTML, prefix)
	if idx < 0 {
		t.Fatalf("could not find created connection id in settings HTML")
	}
	rest := settingsHTML[idx+len(prefix):]
	connID, _, ok := strings.Cut(rest, `"`)
	if !ok || connID == "" {
		t.Fatalf("could not parse connection id")
	}
	return connID
}
