package bootstrap_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func TestLoadServerConfigDemoModeValidationAndForcing(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	validPath := filepath.Join(dir, "demo.json")
	writeJSONFile(t, validPath, map[string]any{
		"storage_mode":  "sqlite",
		"store_prompts": true,
		"demo": map[string]any{
			"enabled": true,
			"connection": map[string]any{
				"id":                 "demo",
				"name":               "Demo (DeepSeek V4.1 Flash)",
				"provider":           "openrouter",
				"model":              "deepseek/deepseek-v4.1-flash",
				"max_context_tokens": 32768,
				"max_history_tokens": 16384,
				"max_output_tokens":  2048,
			},
			"provider_label": "OpenRouter",
			"terms_url":      "https://openrouter.ai/terms",
			"privacy_url":    "https://openrouter.ai/privacy",
		},
	})
	cfg, err := bootstrap.LoadServerConfig(validPath)
	if err != nil {
		t.Fatalf("LoadServerConfig valid demo: %v", err)
	}
	if !cfg.Demo.Enabled {
		t.Fatal("expected Demo.Enabled = true")
	}
	if cfg.StorageMode != bootstrap.StorageBrowser {
		t.Fatalf("StorageMode = %q, want %q", cfg.StorageMode, bootstrap.StorageBrowser)
	}
	if cfg.StorePrompts == nil || *cfg.StorePrompts {
		t.Fatalf("StorePrompts = %v, want false", cfg.StorePrompts)
	}
	if cfg.Demo.Connection.ID != "demo" || cfg.Demo.Connection.Provider != settings.ProviderOpenRouter {
		t.Fatalf("unexpected Demo.Connection: %+v", cfg.Demo.Connection)
	}

	defaultsPath := filepath.Join(dir, "demo-defaults.json")
	writeJSONFile(t, defaultsPath, map[string]any{
		"demo": map[string]any{
			"enabled": true,
			"connection": map[string]any{
				"id":       "demo",
				"name":     "Demo",
				"provider": "openrouter",
				"model":    "deepseek/deepseek-v4.1-flash",
			},
		},
	})
	defCfg, err := bootstrap.LoadServerConfig(defaultsPath)
	if err != nil {
		t.Fatalf("LoadServerConfig demo defaults: %v", err)
	}
	defCfg.DataDirs = []string{filepath.Join("..", "..", "data")}
	defCfg.Env = func(name string) string {
		if name == "CHRONICLER_DEMO_API_KEY" {
			return "demo-test-key"
		}
		return ""
	}
	app, err := bootstrap.Build(context.Background(), defCfg)
	if err != nil {
		t.Fatalf("Build with defaults demo config: %v", err)
	}
	defer func() { _ = app.Close() }()
	changesRec := httptest.NewRecorder()
	app.Handler.ServeHTTP(changesRec, httptest.NewRequest(http.MethodGet, "/changes", nil))
	if changesRec.Code != http.StatusOK ||
		!strings.Contains(changesRec.Body.String(), `"provider_label":"OpenRouter"`) ||
		!strings.Contains(changesRec.Body.String(), `"terms_url":"https://openrouter.ai/terms"`) ||
		!strings.Contains(changesRec.Body.String(), `"privacy_url":"https://openrouter.ai/privacy"`) {
		t.Fatalf("GET /changes = %d %s", changesRec.Code, changesRec.Body.String())
	}

	invalidCases := []struct {
		name string
		body map[string]any
	}{
		{
			name: "secret api_key inside demo connection",
			body: map[string]any{
				"demo": map[string]any{
					"enabled": true,
					"connection": map[string]any{
						"id": "demo", "name": "Demo", "provider": "openrouter", "model": "m", "api_key": "nope",
					},
				},
			},
		},
		{
			name: "custom base_url rejected",
			body: map[string]any{
				"demo": map[string]any{
					"enabled": true,
					"connection": map[string]any{
						"id": "demo", "name": "Demo", "provider": "openrouter", "model": "m", "base_url": "http://127.0.0.1:8080/v1",
					},
				},
			},
		},
		{
			name: "non-openrouter provider rejected",
			body: map[string]any{
				"demo": map[string]any{
					"enabled": true,
					"connection": map[string]any{
						"id": "demo", "name": "Demo", "provider": "opencode-go", "model": "m",
					},
				},
			},
		},
		{
			name: "missing model rejected",
			body: map[string]any{
				"demo": map[string]any{
					"enabled": true,
					"connection": map[string]any{
						"id": "demo", "name": "Demo", "provider": "openrouter",
					},
				},
			},
		},
		{
			name: "id with slash rejected",
			body: map[string]any{
				"demo": map[string]any{
					"enabled": true,
					"connection": map[string]any{
						"id": "demo/bad", "name": "Demo", "provider": "openrouter", "model": "m",
					},
				},
			},
		},
		{
			name: "non-http terms_url rejected",
			body: map[string]any{
				"demo": map[string]any{
					"enabled":   true,
					"terms_url": "javascript:alert(1)",
					"connection": map[string]any{
						"id": "demo", "name": "Demo", "provider": "openrouter", "model": "m",
					},
				},
			},
		},
		{
			name: "non-http privacy_url rejected",
			body: map[string]any{
				"demo": map[string]any{
					"enabled":     true,
					"privacy_url": "javascript:alert(1)",
					"connection": map[string]any{
						"id": "demo", "name": "Demo", "provider": "openrouter", "model": "m",
					},
				},
			},
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := filepath.Join(dir, strings.ReplaceAll(tc.name, " ", "_")+".json")
			writeJSONFile(t, p, tc.body)
			if _, err := bootstrap.LoadServerConfig(p); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestBootstrapDemoModeKeyPrecedenceRedirectsAndRestore(t *testing.T) {
	t.Parallel()
	dataDir := filepath.Join("..", "..", "data")

	baseDemo := bootstrap.DemoConfig{
		Enabled: true,
		Connection: settings.Connection{
			ID:               "demo",
			Name:             "Demo (DeepSeek V4.1 Flash)",
			Provider:         settings.ProviderOpenRouter,
			Model:            "deepseek/deepseek-v4.1-flash",
			MaxContextTokens: 32768,
			MaxHistoryTokens: 16384,
			MaxOutputTokens:  2048,
		},
		ProviderLabel: "OpenRouter",
		TermsURL:      "https://openrouter.ai/terms",
		PrivacyURL:    "https://openrouter.ai/privacy",
	}

	// Missing both demo and OpenRouter env keys fails startup cleanly.
	if app, err := bootstrap.Build(context.Background(), bootstrap.Config{
		DataDirs: []string{dataDir},
		Persona:  "leon_blackwood",
		Env:      func(string) string { return "" },
		Demo:     baseDemo,
	}); err == nil {
		_ = app.Close()
		t.Fatal("expected error when no demo API key is set")
	}

	// Falls back to OPENROUTER_API_KEY only for the locked demo Connection, and prefers CHRONICLER_DEMO_API_KEY.
	var capturedAuth atomic.Value
	var trapHits atomic.Int32
	trapSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		trapHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer trapSrv.Close()

	var redirectNext atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth.Store(r.Header.Get("Authorization"))
		if redirectNext.Load() {
			http.Redirect(w, r, trapSrv.URL+"/steal", http.StatusTemporaryRedirect)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Demo prose reply."},"finish_reason":"stop"}]}`))
	}))
	defer upstream.Close()

	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	sig := newStepSignal()

	demoCfg := baseDemo
	demoCfg.BaseURLOverride = upstream.URL
	demoCfg.HTTPClient = upstream.Client()

	app, err := bootstrap.Build(context.Background(), bootstrap.Config{
		DataDirs: []string{dataDir},
		Persona:  "leon_blackwood",
		Env: func(name string) string {
			switch name {
			case "CHRONICLER_DEMO_API_KEY":
				return "preferred-demo-key"
			case "OPENROUTER_API_KEY":
				return "fallback-or-key"
			default:
				return ""
			}
		},
		Log:      log,
		Observer: sig,
		Demo:     demoCfg,
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	defer func() { _ = app.Close() }()

	client := newBrowserTestClient(t)
	srv := httptest.NewServer(app.Handler)
	defer srv.Close()

	// Debug routes return 404 without spawning visitors.
	for _, dbg := range []string{"/debug/is_busy", "/debug/state", "/debug/backend"} {
		st, _, _ := getBytesWithClient(t, client, srv.URL+dbg)
		if st != http.StatusNotFound {
			t.Fatalf("GET %s = %d, want 404", dbg, st)
		}
	}

	// Test saved locked demo Connection uses CHRONICLER_DEMO_API_KEY and never leaks it.
	testRes, err := client.Post(srv.URL+"/connections/demo/test", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	testBody, _ := io.ReadAll(testRes.Body)
	_ = testRes.Body.Close()
	if testRes.StatusCode != http.StatusOK || !strings.Contains(string(testBody), "OK") {
		t.Fatalf("POST /connections/demo/test = %d %s", testRes.StatusCode, testBody)
	}
	if got, _ := capturedAuth.Load().(string); got != "Bearer preferred-demo-key" {
		t.Fatalf("Authorization = %q, want Bearer preferred-demo-key", got)
	}

	// Redirect from upstream is refused and trap server receives zero requests.
	redirectNext.Store(true)
	redirRes, err := client.Post(srv.URL+"/connections/demo/test", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatal(err)
	}
	redirBody, _ := io.ReadAll(redirRes.Body)
	_ = redirRes.Body.Close()
	if !strings.Contains(string(redirBody), "failed") {
		t.Fatalf("expected connection test failure on redirect, got %s", redirBody)
	}
	if trapHits.Load() != 0 {
		t.Fatalf("trap server received %d request(s), want 0", trapHits.Load())
	}
	redirectNext.Store(false)

	// Text check setting is rejected, and /action/check sends the Action cleanly.
	tcRes, err := client.PostForm(srv.URL+"/settings/text-check", url.Values{"check_mode": {"spell"}})
	if err != nil {
		t.Fatal(err)
	}
	_ = tcRes.Body.Close()
	if tcRes.StatusCode != http.StatusBadRequest {
		t.Fatalf("POST /settings/text-check = %d, want 400", tcRes.StatusCode)
	}

	actRes, err := client.PostForm(srv.URL+"/action/check", url.Values{"command": {"look around"}})
	if err != nil {
		t.Fatal(err)
	}
	_ = actRes.Body.Close()
	if actRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /action/check = %d", actRes.StatusCode)
	}
	for {
		ch := sig.next()
		_, _, stBody := getBytesWithClient(t, client, srv.URL+"/screen?parts=status-display")
		if !strings.Contains(string(stBody), `data-status="thinking"`) && !strings.Contains(string(stBody), `data-status="autoplay"`) {
			break
		}
		<-ch
	}

	// Verify browser storage state does not contain the demo key, and tampered restore is normalized/rejected.
	fetched := fetchFullBrowserStorage(t, client, srv.URL)
	if bytes.Contains(fetched.state, []byte("preferred-demo-key")) || bytes.Contains(fetched.state, []byte("fallback-or-key")) {
		t.Fatal("demo key leaked into browser storage state")
	}

	decodedState, err := datafiles.DecodeBrowserStorageState(fetched.state)
	if err != nil {
		t.Fatalf("DecodeBrowserStorageState: %v", err)
	}
	tampered := decodedState
	tampered.Settings.StopStoringPrompts = false
	tampered.Settings.TextCheck.Mode = settings.TextCheckSpell
	tampered.Settings.Connections = append([]settings.Connection(nil), decodedState.Settings.Connections...)
	tampered.Settings.Connections[0].Model = "openai/gpt-5"
	tampered.Settings.Connections[0].APIKey = "injected"
	encTampered, err := datafiles.EncodeBrowserStorageState(tampered)
	if err != nil {
		t.Fatal(err)
	}
	status, body := postRestoreMultipart(t, client, srv.URL, strconv.FormatUint(fetched.manifest.Generation+1, 10), encTampered.Data, fetched.games, fetched.images)
	if status != http.StatusOK {
		t.Fatalf("restore with tampered locked connection = %d %s", status, body)
	}

	// Re-fetch state and verify locked Connection was restored to server config and prompt storage forced on.
	afterRestore := fetchFullBrowserStorage(t, client, srv.URL)
	afterDecoded, err := datafiles.DecodeBrowserStorageState(afterRestore.state)
	if err != nil {
		t.Fatal(err)
	}
	if !afterDecoded.Settings.StopStoringPrompts || afterDecoded.Settings.TextCheck.Mode != settings.TextCheckDisabled {
		t.Fatalf("restored settings did not force privacy/text-check: %+v", afterDecoded.Settings)
	}
	if afterDecoded.Settings.Connections[0].Model != "deepseek/deepseek-v4.1-flash" || afterDecoded.Settings.Connections[0].APIKey != "" {
		t.Fatalf("restored locked connection was not overwritten: %+v", afterDecoded.Settings.Connections[0])
	}

	// Restoring with a forbidden Ollama visitor Connection is refused with 400.
	badState := afterDecoded
	badState.Settings.Connections = append(badState.Settings.Connections, settings.Connection{
		ID: "evil", Name: "Evil Ollama", Provider: settings.ProviderOllama, Model: "llama3",
	})
	encBad, err := datafiles.EncodeBrowserStorageState(badState)
	if err != nil {
		t.Fatal(err)
	}
	badStatus, badBody := postRestoreMultipart(t, client, srv.URL, strconv.FormatUint(afterRestore.manifest.Generation+1, 10), encBad.Data, afterRestore.games, afterRestore.images)
	if badStatus != http.StatusBadRequest {
		t.Fatalf("restore with forbidden visitor connection = %d (%s), want 400", badStatus, badBody)
	}

	// Verify changes endpoint includes demo metadata.
	_, _, chBody := getBytesWithClient(t, client, srv.URL+"/changes")
	var changesPayload map[string]any
	if err := json.Unmarshal(chBody, &changesPayload); err != nil {
		t.Fatalf("unmarshal /changes: %v", err)
	}
	if _, ok := changesPayload["demo"]; !ok {
		t.Fatalf("/changes missing demo object: %s", chBody)
	}

	if strings.Contains(logBuf.String(), "preferred-demo-key") || strings.Contains(logBuf.String(), "fallback-or-key") {
		t.Fatalf("demo key leaked into logs:\n%s", logBuf.String())
	}
}

func TestBootstrapDemoModeWithEncryptionKeyFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "enc.key")
	if err := os.WriteFile(keyPath, []byte(testB64Key(1)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "server.json")
	writeJSONFile(t, cfgPath, map[string]any{
		"data_dirs":           []string{filepath.Join("..", "..", "data")},
		"encryption_key_file": keyPath,
		"demo": map[string]any{
			"enabled": true,
			"connection": map[string]any{
				"id":       "demo",
				"name":     "Demo OpenRouter",
				"provider": "openrouter",
				"model":    "deepseek/deepseek-v4.1-flash",
			},
		},
	})
	cfg, err := bootstrap.LoadServerConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadServerConfig: %v", err)
	}
	cfg.Env = func(name string) string {
		if name == "CHRONICLER_DEMO_API_KEY" {
			return "demo-secret-for-sealed-test"
		}
		return ""
	}
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	defer func() { _ = app.Close() }()

	srv := httptest.NewServer(app.Handler)
	defer srv.Close()
	client := newBrowserTestClient(t)

	// Add a visitor Connection with a secret key so it is included in the sealed browser state.
	form := url.Values{
		"conn_name":     {"My OpenRouter"},
		"conn_provider": {"openrouter"},
		"conn_model":    {"deepseek/deepseek-chat"},
		"conn_api_key":  {"visitor-secret-api-key-999"},
	}
	addRes, err := client.PostForm(srv.URL+"/connections/add", form)
	if err != nil {
		t.Fatal(err)
	}
	_ = addRes.Body.Close()
	if addRes.StatusCode != http.StatusOK {
		t.Fatalf("POST /connections/add = %d", addRes.StatusCode)
	}

	fetched := fetchFullBrowserStorage(t, client, srv.URL)
	if bytes.Contains(fetched.state, []byte("visitor-secret-api-key-999")) ||
		bytes.Contains(fetched.state, []byte("demo-secret-for-sealed-test")) ||
		bytes.Contains(fetched.state, []byte("My OpenRouter")) {
		t.Fatal("sealed demo browser state leaked plaintext data")
	}

	// Restore on a fresh server using the same key file succeeds; a wrong key fails with 400.
	app2, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Build 2: %v", err)
	}
	defer func() { _ = app2.Close() }()
	srv2 := httptest.NewServer(app2.Handler)
	defer srv2.Close()
	client2 := newBrowserTestClient(t)
	st, body := postRestoreMultipart(t, client2, srv2.URL, strconv.FormatUint(fetched.manifest.Generation, 10), fetched.state, fetched.games, fetched.images)
	if st != http.StatusOK {
		t.Fatalf("restore with matching key = %d %s", st, body)
	}

	wrongCfg := cfg
	wrongCfg.Env = func(name string) string {
		switch name {
		case "CHRONICLER_DEMO_API_KEY":
			return "demo-secret-for-sealed-test"
		case "CHRONICLER_ENCRYPTION_KEY":
			return testB64Key(99)
		default:
			return ""
		}
	}
	appWrong, err := bootstrap.Build(context.Background(), wrongCfg)
	if err != nil {
		t.Fatalf("Build wrong key: %v", err)
	}
	defer func() { _ = appWrong.Close() }()
	srvWrong := httptest.NewServer(appWrong.Handler)
	defer srvWrong.Close()
	clientWrong := newBrowserTestClient(t)
	wrongSt, _ := postRestoreMultipart(t, clientWrong, srvWrong.URL, strconv.FormatUint(fetched.manifest.Generation, 10), fetched.state, fetched.games, fetched.images)
	if wrongSt != http.StatusBadRequest {
		t.Fatalf("restore with wrong key = %d, want 400", wrongSt)
	}
}
