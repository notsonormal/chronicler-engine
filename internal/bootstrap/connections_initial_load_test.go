package bootstrap_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
)

func settingsPanelHTML(t *testing.T, app *bootstrap.App) string {
	t.Helper()
	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/screen?parts=settings", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /screen?parts=settings = %d: %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func postForm(t *testing.T, app *bootstrap.App, path string, form url.Values) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST %s = %d: %s", path, rec.Code, rec.Body)
	}
}

func requirePanelText(t *testing.T, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Fatalf("settings panel lacks %q:\n%s", want, body)
		}
	}
}

func requirePanelMissing(t *testing.T, body string, forbidden ...string) {
	t.Helper()
	for _, text := range forbidden {
		if strings.Contains(body, text) {
			t.Fatalf("settings panel unexpectedly holds %q:\n%s", text, body)
		}
	}
}

func dataDirWithSettings(t *testing.T, mode string) string {
	t.Helper()
	dir := mockData(t)
	if err := os.Remove(filepath.Join(dir, "connections.json")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../data/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	settings := strings.Replace(string(raw), `"mode": "Disabled"`, `"mode": "`+mode+`"`, 1)
	if settings == string(raw) {
		t.Fatal("settings.json did not hold the expected default text check mode")
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeConnectionsFile(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "connections.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func bootWithData(t *testing.T, dataDir, dbPath string) *bootstrap.App {
	t.Helper()
	cfg := bootstrap.DefaultConfig()
	cfg.DataDirs = []string{dataDir}
	cfg.DBPath = dbPath
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatalf("bootstrap.Build: %v", err)
	}
	return app
}

func closeApp(t *testing.T, app *bootstrap.App) {
	t.Helper()
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}
}

// [docs/specs/settings.md] SCENARIO: 67
func TestFreshDatabaseSeedsSettingsFromSettingsAndConnectionsFromConnectionsJSON(t *testing.T) {
	t.Parallel()
	dataDir := dataDirWithSettings(t, "grammar")
	writeConnectionsFile(t, dataDir, `{
  "connections": [
    {"id": "alpha", "name": "Alpha", "provider": "Mock", "model": "mock-1"},
    {"id": "beta", "name": "Beta", "provider": "Mock", "model": "mock-1"}
  ],
  "narration_connection_id": "alpha",
  "quantifier_connection_id": "beta"
}`)
	dbPath := filepath.Join(t.TempDir(), "engine.db")
	app := bootWithData(t, dataDir, dbPath)
	body := settingsPanelHTML(t, app)
	closeApp(t, app)
	requirePanelText(t, body,
		`<span class="connection-name">Alpha</span>`,
		`<span class="connection-name">Beta</span>`,
		`<option value="alpha" selected>Alpha</option>`,
		`<option value="beta" selected>Beta</option>`,
		`<option value="grammar" selected>`,
	)
}

// [docs/specs/settings.md] SCENARIO: 68
func TestStoredSettingsWithConnectionIgnoreChangedOrRemovedConnectionsJSON(t *testing.T) {
	t.Parallel()
	dataDir := dataDirWithSettings(t, "grammar")
	writeConnectionsFile(t, dataDir, `{
  "connections": [
    {"id": "alpha", "name": "Alpha", "provider": "Mock", "model": "mock-1"},
    {"id": "beta", "name": "Beta", "provider": "Mock", "model": "mock-1"}
  ],
  "narration_connection_id": "alpha",
  "quantifier_connection_id": "alpha"
}`)
	dbPath := filepath.Join(t.TempDir(), "engine.db")
	app := bootWithData(t, dataDir, dbPath)
	postForm(t, app, "/settings/text-check", url.Values{"check_mode": {"spell_grammar"}})
	postForm(t, app, "/connections/beta/delete", url.Values{})
	closeApp(t, app)

	writeConnectionsFile(t, dataDir, `{
  "connections": [
    {"id": "gamma", "name": "Gamma", "provider": "Mock", "model": "mock-1"}
  ],
  "narration_connection_id": "gamma",
  "quantifier_connection_id": "gamma"
}`)
	app = bootWithData(t, dataDir, dbPath)
	body := settingsPanelHTML(t, app)
	closeApp(t, app)
	requirePanelText(t, body,
		`<span class="connection-name">Alpha</span>`,
		`<option value="alpha" selected>Alpha</option>`,
		`<option value="spell_grammar" selected>`,
	)
	requirePanelMissing(t, body, "Beta", "Gamma")

	if err := os.Remove(filepath.Join(dataDir, "connections.json")); err != nil {
		t.Fatal(err)
	}
	app = bootWithData(t, dataDir, dbPath)
	body = settingsPanelHTML(t, app)
	closeApp(t, app)
	requirePanelText(t, body,
		`<span class="connection-name">Alpha</span>`,
		`<option value="alpha" selected>Alpha</option>`,
		`<option value="spell_grammar" selected>`,
	)
	requirePanelMissing(t, body, "Beta", "Gamma")
}

// [docs/specs/settings.md] SCENARIO: 69
func TestStoredSettingsWithoutConnectionTakeConnectionsJSONOnce(t *testing.T) {
	t.Parallel()
	dataDir := dataDirWithSettings(t, "grammar")
	dbPath := filepath.Join(t.TempDir(), "engine.db")
	app := bootWithData(t, dataDir, dbPath)
	postForm(t, app, "/settings/text-check", url.Values{"check_mode": {"spell_grammar"}})
	closeApp(t, app)

	writeConnectionsFile(t, dataDir, `{
  "connections": [
    {"id": "alpha", "name": "Alpha", "provider": "Mock", "model": "mock-1"},
    {"id": "beta", "name": "Beta", "provider": "Mock", "model": "mock-1"}
  ],
  "narration_connection_id": "alpha",
  "quantifier_connection_id": "beta"
}`)
	app = bootWithData(t, dataDir, dbPath)
	body := settingsPanelHTML(t, app)
	closeApp(t, app)
	requirePanelText(t, body,
		`<span class="connection-name">Alpha</span>`,
		`<span class="connection-name">Beta</span>`,
		`<option value="alpha" selected>Alpha</option>`,
		`<option value="beta" selected>Beta</option>`,
		`<option value="spell_grammar" selected>`,
	)

	writeConnectionsFile(t, dataDir, `{
  "connections": [
    {"id": "gamma", "name": "Gamma", "provider": "Mock", "model": "mock-1"}
  ],
  "narration_connection_id": "gamma",
  "quantifier_connection_id": "gamma"
}`)
	app = bootWithData(t, dataDir, dbPath)
	body = settingsPanelHTML(t, app)
	closeApp(t, app)
	requirePanelText(t, body,
		`<span class="connection-name">Alpha</span>`,
		`<span class="connection-name">Beta</span>`,
		`<option value="alpha" selected>Alpha</option>`,
		`<option value="beta" selected>Beta</option>`,
		`<option value="spell_grammar" selected>`,
	)
	requirePanelMissing(t, body, "Gamma")
}
