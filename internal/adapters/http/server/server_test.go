package server_test

import (
	"context"
	"fmt"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

var templateRe = regexp.MustCompile(`<template data-part="([^"]+)"[^>]*>`)

func partsOf(body string) []string {
	var names []string
	for _, m := range templateRe.FindAllStringSubmatch(body, -1) {
		names = append(names, m[1])
	}
	return names
}

func TestTheScreenShowsTheOpeningOfTheActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	body := a.Get("/screen?parts=header,story-log,visual-sidebar,send-control,more-actions-control,failure-banner,autoplay-controls").Body.String()
	for _, want := range []string{
		`<span class="game-name">The Tower — 17 May 2026 (1)</span>`,
		`id="entry-1"`, `You stand on the roof.`, `id="submit-btn"`, `id="more-actions-btn"`,
		`<template data-part="failure-banner"></template>`, `<template data-part="autoplay-controls"></template>`,
		`<img src="data/images/ann.png" alt="Ann" />`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s\nin %s", want, body)
		}
	}
}

func TestABusyGameShowsStopAndThePendingRow(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look."})
	body := a.Get("/screen?parts=story-log,send-control,status-display").Body.String()
	for _, want := range []string{`data-pending="input"`, `id="stop-btn"`, `Generating narration…`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s\nin %s", want, body)
		}
	}
	if strings.Contains(body, `id="submit-btn"`) {
		t.Error("a busy Game shows no Send")
	}
	if a.Get("/debug/is_busy").Body.String() != "true" {
		t.Error("is_busy")
	}
	release()
	a.Done()
	if a.Get("/debug/is_busy").Body.String() != "false" {
		t.Error("is_busy after release")
	}
}

func TestTheStampOfAScreenIsNotNewerThanItsData(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	stamp := a.Get("/screen?parts=header").Header().Get("X-Revision")
	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	later := a.Get("/screen?parts=header")
	if later.Header().Get("X-Revision") == stamp || !strings.Contains(later.Body.String(), "(2)") {
		t.Fatalf("%s %s", stamp, later.Body)
	}
}

func TestGameBoundDebugRoute(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Get("/debug/is_busy", "X-Chronicler-Game", "999")
	if rec.Code != 409 ||
		!strings.Contains(rec.Body.String(), "The Game is gone, so the busy state was not read.") ||
		rec.Header().Get("X-Revision") == "" {
		t.Fatalf("%d %s rev=%q", rec.Code, rec.Body, rec.Header().Get("X-Revision"))
	}
	if rec := harness.New(t, harness.NoGame()).Get("/debug/is_busy"); rec.Code != 400 || !strings.Contains(rec.Body.String(), "No active game") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestEveryGameBoundRouteEnforcesHeaderAndActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	noGame := harness.New(t, harness.NoGame())
	for _, route := range a.Handler.Routes {
		if route.Scope != server.ScopeGameBound {
			continue
		}
		var stale, missing *httptest.ResponseRecorder
		if route.Method == "POST" {
			stale = a.Post(route.Pattern, nil, "X-Chronicler-Game", "999")
			missing = noGame.Post(route.Pattern, nil)
		} else {
			stale = a.Get(route.Pattern, "X-Chronicler-Game", "999")
			missing = noGame.Get(route.Pattern)
		}
		if stale.Code != 409 || !strings.Contains(stale.Body.String(), "The Game is gone, so ") || stale.Header().Get("X-Revision") == "" {
			t.Errorf("%s %s stale: %d %q rev=%q", route.Method, route.Pattern, stale.Code, stale.Body, stale.Header().Get("X-Revision"))
		}
		if missing.Code != 400 || !strings.Contains(missing.Body.String(), "No active game") {
			t.Errorf("%s %s no-game: %d %q", route.Method, route.Pattern, missing.Code, missing.Body)
		}
	}
}

func TestEveryKnownPartHasARenderer(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	emptyWhenIdle := map[string]bool{
		"failure-banner":    true,
		"options-dock":      true,
		"ready-events":      true,
		"autoplay-controls": true,
	}
	for _, name := range render.KnownParts {
		path := "/screen?parts=" + name
		if name == "rewrite-panel" {
			path += "&rewrite_message=" + fmt.Sprint(a.Last().ID)
		}
		rec := a.Get(path)
		if rec.Code != 200 || !slices.Equal(partsOf(rec.Body.String()), []string{name}) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
		empty := rec.Body.String() == `<template data-part="`+name+`"></template>`
		if empty && !emptyWhenIdle[name] {
			t.Errorf("%s is empty", name)
		}
	}
}

func TestShellAndAssetsAreServedWithNoCacheAndETag(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/")
	if rec.Code != 200 || rec.Body.String() != "<html>shell</html>" || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("%d %q %v", rec.Code, rec.Body, rec.Header())
	}
	js := a.Get("/assets/app.js")
	if js.Code != 200 || js.Header().Get("Cache-Control") != "no-cache" || js.Header().Get("ETag") == "" ||
		!strings.Contains(js.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("%d %v", js.Code, js.Header())
	}
	if again := a.Get("/assets/app.js", "If-None-Match", js.Header().Get("ETag")); again.Code != 304 {
		t.Fatalf("revalidation: %d", again.Code)
	}
	if a.Get("/assets/missing.js").Code != 404 || a.Get("/assets/../secret").Code == 200 {
		t.Fatal("a missing or escaping path is not served")
	}
}

func TestImagesAreServedFromTheDataFolder(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	if rec := a.Get("/data/images/a.png"); rec.Code != 200 || rec.Body.String() != "PNG" {
		t.Fatalf("%d %q", rec.Code, rec.Body)
	}
	if a.Get("/data/images/../images.go").Code == 200 || a.Get("/data/images/none.png").Code != 404 {
		t.Fatal("images")
	}
}

func TestOtherMethodsAreRefused(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	req := httptest.NewRequest("POST", "/screen?parts=header", nil)
	rec := a.Do(req)
	if rec.Code != 405 || rec.Header().Get("X-Revision") == "" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
}

func TestContextScreenPartScopesByTabGameAndRendersReadOnlyForecast(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	second, err := a.Games.Create(context.Background(), games.CreateRequest{
		WorldKey: "tower", PersonaKey: "amy", DisplayName: "Second Tower Game",
	})
	if err != nil {
		t.Fatal(err)
	}

	rec1 := a.Get("/screen?parts=context", "X-Chronicler-Game", fmt.Sprint(a.Game))
	rec2 := a.Get("/screen?parts=context", "X-Chronicler-Game", fmt.Sprint(second))
	if rec1.Code != 200 || rec2.Code != 200 {
		t.Fatalf("codes = %d, %d", rec1.Code, rec2.Code)
	}
	b1, b2 := rec1.Body.String(), rec2.Body.String()
	if !strings.Contains(b1, "The Tower — 17 May 2026 (1)") || strings.Contains(b1, "Second Tower Game") {
		t.Fatalf("tab 1 context leaked or wrong game: %s", b1)
	}
	if !strings.Contains(b2, "Second Tower Game") || strings.Contains(b2, "The Tower — 17 May 2026 (1)") {
		t.Fatalf("tab 2 context leaked or wrong game: %s", b2)
	}
	for _, want := range []string{
		`data-context-slice="characters"`,
		`data-context-slice="lore"`,
		`data-context-slice="objectives"`,
		`data-context-slice="story_memory"`,
		`data-context-slice="messages"`,
		`data-context-slice="notes"`,
		`data-context-slice="instructions"`,
		`data-context-slice="not-in-prompt"`,
		`your next Action`,
	} {
		if !strings.Contains(b1, want) {
			t.Errorf("missing %s in context part:\n%s", want, b1)
		}
	}
	if strings.Contains(b1, "xxxx") {
		t.Fatalf("stand-in placeholder leaked in HTML: %s", b1)
	}
}
