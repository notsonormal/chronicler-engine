package wiring_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/wiring"
)

type spyTextChecker struct {
	calls int
}

func (s *spyTextChecker) Check(_ context.Context, text string, _ settings.TextCheckMode, _ []string) (ports.TextCheckResult, error) {
	s.calls++
	return ports.TextCheckResult{Original: text, Corrected: text}, nil
}

func TestWireDemoModeEnforcesRuntimePolicyOverrides(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	locked := settings.Connection{
		ID:               "demo",
		Name:             "Demo",
		Provider:         settings.ProviderOpenRouter,
		Model:            "m",
		MaxContextTokens: 8192,
		MaxOutputTokens:  512,
	}
	visitorNoKey := settings.Connection{
		ID:               "visitor",
		Name:             "Visitor OR",
		Provider:         settings.ProviderOpenRouter,
		Model:            "m2",
		MaxContextTokens: 8192,
		MaxOutputTokens:  512,
	}

	shipped := storetest.SampleShipped()
	shipped.DefaultSettings.Connections = []settings.Connection{locked, visitorNoKey}
	shipped.DefaultSettings.Slots = settings.ConnectionSlots{
		Narration:  locked.ID,
		Quantifier: visitorNoKey.ID,
	}
	shipped.DefaultSettings.TextCheck = settings.TextCheck{Mode: settings.TextCheckSpell, IgnoredWords: []string{}}
	shipped.DefaultSettings.StopStoringPrompts = false

	demoPolicy := settings.DemoPolicy{
		Enabled:          true,
		LockedConnection: locked,
		ProviderLabel:    "OpenRouter",
		TermsURL:         "https://example.org/terms",
		PrivacyURL:       "https://example.org/privacy",
	}

	storeTrue := true
	openApp := func(t *testing.T, demo settings.DemoPolicy, browserStorage bool) (*wiring.App, *spyTextChecker) {
		t.Helper()
		sh := shipped
		if !demo.Enabled {
			sh.DefaultSettings.Connections = []settings.Connection{visitorNoKey}
			sh.DefaultSettings.Slots = settings.ConnectionSlots{
				Narration:  visitorNoKey.ID,
				Quantifier: visitorNoKey.ID,
			}
		}
		store, err := memstore.Open(ports.Options{
			Shipped: sh,
			Clock:   func() time.Time { return storetest.Now },
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })

		mdl := mock.New()
		spy := &spyTextChecker{}
		app, err := wiring.Wire(store, wiring.Deps{
			Models:             func(settings.Connection) (ports.Model, error) { return mdl, nil },
			Env:                func(string) string { return "server-env-secret" },
			TextChecker:        spy,
			Assets:             fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
			StorePrompts:       &storeTrue,
			BrowserStorageMode: browserStorage,
			Demo:               demo,
			DemoAPIKey:         "demo-api-secret",
		})
		if err != nil {
			t.Fatalf("wiring.Wire: %v", err)
		}
		t.Cleanup(app.Engine.Close)
		if _, err := app.Games.Boot(ctx, "tower", "amy"); err != nil {
			t.Fatalf("Boot: %v", err)
		}
		return app, spy
	}

	t.Run("demo_enabled_forces_all_overrides", func(t *testing.T) {
		t.Parallel()
		app, spy := openApp(t, demoPolicy, false)

		if !app.Settings.ForceStopStoringPrompts() {
			t.Fatal("expected ForceStopStoringPrompts = true when demo is enabled")
		}
		panel, err := app.Reader.Settings(ctx)
		if err != nil {
			t.Fatalf("Reader.Settings: %v", err)
		}
		if !panel.StopStoringPrompts || !panel.StopStoringPromptsForced {
			t.Fatalf("Settings panel prompt storage = (%v, forced=%v), want (true, true)", panel.StopStoringPrompts, panel.StopStoringPromptsForced)
		}
		if panel.BrowserStorageMode || !panel.DemoMode {
			t.Fatalf("Settings panel mode flags = (browser=%v, demo=%v), want (false, true)", panel.BrowserStorageMode, panel.DemoMode)
		}
		if len(panel.MissingAPIKeyWarnings) != 1 || panel.MissingAPIKeyWarnings[0].ConnectionID != visitorNoKey.ID {
			t.Fatalf("MissingAPIKeyWarnings = %+v, want warning only for %q (proving env was blanked and demo key was populated)", panel.MissingAPIKeyWarnings, visitorNoKey.ID)
		}

		// With BrowserStorageMode=false, only clearing TextChecker prevents spy from running.
		req := httptest.NewRequest(http.MethodPost, "/action/check", strings.NewReader(url.Values{"command": {"look around"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /action/check = %d %s", rec.Code, rec.Body.String())
		}
		if spy.calls != 0 {
			t.Fatalf("TextChecker calls = %d, want 0 when demo is enabled", spy.calls)
		}

		changesRec := httptest.NewRecorder()
		app.Handler.ServeHTTP(changesRec, httptest.NewRequest(http.MethodGet, "/changes", nil))
		if changesRec.Code != http.StatusOK {
			t.Fatalf("GET /changes = %d", changesRec.Code)
		}
		body := changesRec.Body.String()
		if strings.Contains(body, "demo-api-secret") || strings.Contains(body, "server-env-secret") {
			t.Fatalf("/changes leaked secret: %s", body)
		}
		var ch struct {
			BrowserStorage bool             `json:"browser_storage"`
			Demo           *server.DemoMeta `json:"demo"`
		}
		if err := json.Unmarshal(changesRec.Body.Bytes(), &ch); err != nil {
			t.Fatalf("decode /changes: %v", err)
		}
		if ch.BrowserStorage || ch.Demo == nil || !ch.Demo.Enabled ||
			ch.Demo.ProviderLabel != "OpenRouter" ||
			ch.Demo.TermsURL != "https://example.org/terms" ||
			ch.Demo.PrivacyURL != "https://example.org/privacy" ||
			ch.Demo.LockedConnection != "demo" {
			t.Fatalf("unexpected /changes payload: %+v", ch)
		}
	})

	t.Run("browser_storage_and_demo_forwarded_to_changes_and_settings", func(t *testing.T) {
		t.Parallel()
		app, _ := openApp(t, demoPolicy, true)

		panel, err := app.Reader.Settings(ctx)
		if err != nil {
			t.Fatalf("Reader.Settings: %v", err)
		}
		if !panel.BrowserStorageMode || !panel.DemoMode {
			t.Fatalf("Settings panel mode flags = (browser=%v, demo=%v), want (true, true)", panel.BrowserStorageMode, panel.DemoMode)
		}

		changesRec := httptest.NewRecorder()
		app.Handler.ServeHTTP(changesRec, httptest.NewRequest(http.MethodGet, "/changes", nil))
		if changesRec.Code != http.StatusOK {
			t.Fatalf("GET /changes = %d", changesRec.Code)
		}
		var ch struct {
			BrowserStorage bool             `json:"browser_storage"`
			Demo           *server.DemoMeta `json:"demo"`
		}
		if err := json.Unmarshal(changesRec.Body.Bytes(), &ch); err != nil {
			t.Fatalf("decode /changes: %v", err)
		}
		if !ch.BrowserStorage || ch.Demo == nil || !ch.Demo.Enabled {
			t.Fatalf("unexpected /changes payload: %+v", ch)
		}
	})

	t.Run("demo_disabled_keeps_env_text_checker_and_prompt_storage", func(t *testing.T) {
		t.Parallel()
		app, spy := openApp(t, settings.DemoPolicy{}, false)

		if app.Settings.ForceStopStoringPrompts() {
			t.Fatal("expected ForceStopStoringPrompts = false when StorePrompts=true and demo is disabled")
		}
		panel, err := app.Reader.Settings(ctx)
		if err != nil {
			t.Fatalf("Reader.Settings: %v", err)
		}
		if len(panel.MissingAPIKeyWarnings) != 0 {
			t.Fatalf("MissingAPIKeyWarnings = %+v, want none when env supplies key", panel.MissingAPIKeyWarnings)
		}

		req := httptest.NewRequest(http.MethodPost, "/action/check", strings.NewReader(url.Values{"command": {"look around"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /action/check = %d %s", rec.Code, rec.Body.String())
		}
		if spy.calls != 1 {
			t.Fatalf("TextChecker calls = %d, want 1", spy.calls)
		}

		changesRec := httptest.NewRecorder()
		app.Handler.ServeHTTP(changesRec, httptest.NewRequest(http.MethodGet, "/changes", nil))
		if changesRec.Code != http.StatusOK {
			t.Fatalf("GET /changes = %d", changesRec.Code)
		}
		var ch struct {
			BrowserStorage bool             `json:"browser_storage"`
			Demo           *server.DemoMeta `json:"demo"`
		}
		if err := json.Unmarshal(changesRec.Body.Bytes(), &ch); err != nil {
			t.Fatalf("decode /changes: %v", err)
		}
		if ch.BrowserStorage || ch.Demo != nil {
			t.Fatalf("unexpected /changes payload: %+v", ch)
		}
	})
}
