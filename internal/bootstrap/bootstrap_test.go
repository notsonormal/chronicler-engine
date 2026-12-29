package bootstrap_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/bootstrap"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type stepSignal struct {
	mu sync.Mutex
	ch chan struct{}
}

func newStepSignal() *stepSignal { return &stepSignal{ch: make(chan struct{})} }

func (s *stepSignal) Step(string, observe.Fields) {
	s.mu.Lock()
	close(s.ch)
	s.ch = make(chan struct{})
	s.mu.Unlock()
}

func (s *stepSignal) next() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ch
}

// waitIdle waits until no Job of the Game runs.
func waitIdle(ctx context.Context, t *testing.T, app *bootstrap.App, sig *stepSignal, game ident.GameID) {
	t.Helper()
	for {
		ch := sig.next()
		if !app.Engine.Status(ctx, game).Busy {
			return
		}
		<-ch
	}
}

func config(t *testing.T) bootstrap.Config {
	cfg := bootstrap.DefaultConfig()
	cfg.DataDirs = []string{"../../data"}
	cfg.DBPath = filepath.Join(t.TempDir(), "db.sqlite")
	return cfg
}

// The first start seeds the catalogue and makes the Death Flag Game; the second start of
// the same database opens that Game and makes no new one.
func TestFirstStartMakesTheDeathFlagGameAndASecondStartOpensIt(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	ctx := context.Background()
	first, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	first.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/screen?parts=header,story-log,visual-sidebar,status-display", nil))
	body := rec.Body.String()
	if rec.Code != 200 || rec.Header().Get("X-Game") != first.Game.String() {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if strings.Count(body, "<img ") < 12 || !strings.Contains(body, "Death Flag") ||
		!strings.Contains(body, `data-status="idle"`) {
		t.Fatalf("the screen of the opening: %.1500s", body)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.Close() }()
	if second.Game != first.Game {
		t.Fatalf("a second start made Game %d, not %d", second.Game, first.Game)
	}
}

func TestAStartWithAnUnknownWorldFails(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.World = "nowhere"
	if app, err := bootstrap.Build(context.Background(), cfg); err == nil {
		_ = app.Close()
		t.Fatal("want an error")
	}
}

func TestADatabaseInAFolderThatDoesNotExistCreatesTheFolder(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	folder := filepath.Join(t.TempDir(), "missing", "nested")
	cfg.DBPath = filepath.Join(folder, "db.sqlite")
	app, err := bootstrap.Build(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = app.Close() }()
	if fi, err := os.Stat(folder); err != nil || !fi.IsDir() {
		t.Fatalf("database folder: %v %v", fi, err)
	}
	if _, err := os.Stat(cfg.DBPath); err != nil {
		t.Fatalf("database file: %v", err)
	}
}

func TestADatabaseFolderThatCannotBeCreatedStopsTheStartAndNamesIt(t *testing.T) {
	t.Parallel()
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("not a folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config(t)
	cfg.DBPath = filepath.Join(blocker, "db.sqlite")
	app, err := bootstrap.Build(context.Background(), cfg)
	if err == nil {
		_ = app.Close()
		t.Fatal("want an error")
	}
	if !strings.Contains(err.Error(), "create the database folder") || !strings.Contains(err.Error(), blocker) {
		t.Fatalf("error %q does not name the folder %q", err, blocker)
	}
}

// mockData is a data folder like the shipped one, with its settings changed so that both
// Roles use the Mock provider.
func mockData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	entries, err := os.ReadDir("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() == "settings.json" {
			continue
		}
		abs, _ := filepath.Abs(filepath.Join("../../data", e.Name()))
		if err := os.Symlink(abs, filepath.Join(dir, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile("../../data/settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	s["connections"] = []any{map[string]any{"id": "mock", "name": "Mock", "provider": "Mock", "model": "mock-1", "max_context_tokens": 32768, "single_user_message": false}}
	s["narration_connection_id"], s["quantifier_connection_id"] = "mock", "mock"
	raw, _ = json.Marshal(s)
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// An Action on the real SQLite store with the Mock provider: the Narration is saved, and a
// restart shows the same story and the call records.
func TestAnActionSurvivesARestartOnTheRealStore(t *testing.T) {
	t.Parallel()
	cfg := config(t)
	cfg.DataDirs = []string{mockData(t)}
	sig := newStepSignal()
	cfg.Observer = sig
	ctx := context.Background()
	app, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	post := httptest.NewRequest("POST", "/action", strings.NewReader(url.Values{"command": {"examine the flag"}}.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, post)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	waitIdle(ctx, t, app, sig, app.Game)
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}

	again, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = again.Close() }()
	rec = httptest.NewRecorder()
	again.Handler.ServeHTTP(rec, httptest.NewRequest("GET", "/screen?parts=story-log,status-display,failure-banner", nil))
	body := rec.Body.String()
	for _, want := range []string{"examine the flag", "[MockNarration] examine the flag", `data-status="idle"`} {
		if !strings.Contains(body, want) {
			t.Errorf("after the restart the screen lacks %q", want)
		}
	}
	if strings.Contains(body, "failure-banner-role") {
		t.Error("no Role failed")
	}
}
