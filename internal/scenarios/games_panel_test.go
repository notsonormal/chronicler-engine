package scenarios_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func splitGamesSections(t *testing.T, body string) (activeSection, savedSection string) {
	t.Helper()
	_, afterActive, ok := strings.Cut(body, "<h2>Active Game</h2>")
	if !ok {
		t.Fatalf("missing Active Game section:\n%s", body)
	}
	activePart, savedPart, ok := strings.Cut(afterActive, "<h2>Saved Games</h2>")
	if !ok {
		t.Fatalf("missing Saved Games section:\n%s", body)
	}
	return activePart, savedPart
}

func rowIDsIn(section string) []string {
	matches := regexp.MustCompile(`id="game-row-(\d+)"`).FindAllStringSubmatch(section, -1)
	out := make([]string, len(matches))
	for i, m := range matches {
		out[i] = m[1]
	}
	return out
}

func gameDisplayNamesIn(section string) []string {
	matches := regexp.MustCompile(`<span class="game-name">([^<]*)</span>`).FindAllStringSubmatch(section, -1)
	out := make([]string, len(matches))
	for i, m := range matches {
		out[i] = m[1]
	}
	return out
}

func createSavedGamesPageFixture(t *testing.T, savedCount int) (*harness.App, []ident.GameID) {
	t.Helper()
	a := harness.New(t, harness.NoGame())
	ctx := context.Background()
	savedIDs := make([]ident.GameID, savedCount)
	for i := range savedCount {
		id, err := a.Games.Create(ctx, games.CreateRequest{
			WorldKey:    "tower",
			PersonaKey:  "amy",
			DisplayName: fmt.Sprintf("Saved %02d", i),
		})
		if err != nil {
			t.Fatal(err)
		}
		savedIDs[i] = id
	}
	activeID, err := a.Games.Create(ctx, games.CreateRequest{
		WorldKey:    "tower",
		PersonaKey:  "amy",
		DisplayName: "Current Active",
	})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = activeID
	return a, savedIDs
}

// [docs/specs/games.md] SCENARIO: 30
func TestGamesFragmentListsOnlyNonActiveGamesAndNoEmptyActiveBadge(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	panel := a.Screen("games")
	activeSec, savedSec := splitGamesSections(t, panel)

	if !strings.Contains(savedSec, "No other saved games.") {
		t.Errorf("saved section missing empty message: %s", savedSec)
	}
	info, _, _ := strings.Cut(activeSec, `<div class="game-actions">`)
	if strings.Contains(info, "Active") {
		t.Errorf("active card repeats section heading badge: %s", info)
	}
}

// [docs/specs/games.md] SCENARIO: 31
func TestGamesFragmentListsSavedGamesAndExcludesActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	second := a.StartGame("tower", "amy", nil)

	panel := a.Screen("games")
	activeSec, savedSec := splitGamesSections(t, panel)

	if !strings.Contains(activeSec, `id="game-row-`+second.String()+`"`) {
		t.Errorf("active section missing second game: %s", activeSec)
	}
	if !strings.Contains(savedSec, `id="game-row-`+first.String()+`"`) {
		t.Errorf("saved section missing first game: %s", savedSec)
	}
	if strings.Contains(savedSec, `id="game-row-`+second.String()+`"`) {
		t.Errorf("saved section unexpectedly lists active game: %s", savedSec)
	}
}

// [docs/specs/games.md] SCENARIO: 32
func TestGamesFragmentIsPanelContentWithRowIDsAndNoInlineEditForms(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	saved := a.Game
	active := a.StartGame("tower", "amy", nil)

	panel := a.Screen("games")
	if strings.Contains(panel, "games-panel") {
		t.Errorf("games part should not wrap in .games-panel: %s", panel)
	}
	for _, id := range []ident.GameID{active, saved} {
		sid := id.String()
		contains(t, panel,
			`id="game-row-`+sid+`"`,
			`id="game-rename-open-`+sid+`"`,
			`id="game-settings-open-`+sid+`"`,
			`hx-get="/fragment/games/`+sid+`/settings"`,
		)
	}
	contains(t, panel,
		`id="game-new-open"`,
		`hx-get="/fragment/games/new"`,
		`hx-target="#edit-dialog-body"`,
		`hx-post="/games/`+saved.String()+`/delete"`,
		`hx-confirm="Delete this Game? This cannot be undone."`,
	)
	for _, forbidden := range []string{"<form", "<details", "<select"} {
		if strings.Contains(panel, forbidden) {
			t.Errorf("games part unexpectedly holds %q: %s", forbidden, panel)
		}
	}
}

// [docs/specs/games.md] SCENARIO: 33
func TestGamesFragmentEscapesDisplayNameHTML(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	if _, err := a.Games.Create(context.Background(), games.CreateRequest{
		WorldKey:    "tower",
		PersonaKey:  "amy",
		DisplayName: "<script>alert('xss')</script>",
	}); err != nil {
		t.Fatal(err)
	}
	if rec := a.Post("/games/"+a.Game.String()+"/switch", nil); rec.Code != 200 {
		t.Fatalf("switch back = %d %s", rec.Code, rec.Body)
	}

	panel := a.Screen("games")
	if strings.Contains(panel, "<script>") {
		t.Fatalf("raw <script> tag rendered in games part: %s", panel)
	}
	if !strings.Contains(panel, "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;") {
		t.Errorf("escaped display name missing: %s", panel)
	}
}

// [docs/specs/games.md] SCENARIO: 34
func TestGamesFragmentShowsWorldNameOnEachGameRow(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame(), harness.WithCatalogue(
		[]world.World{
			harness.NewWorld("world_a", "Test World", "novel"),
			harness.NewWorld("world_b", "World B Test", "novel"),
		},
		[]world.Persona{harness.NewPersona("p", "Pat", "")},
	))
	saved := a.StartGame("world_b", "p", nil)
	active := a.StartGame("world_a", "p", nil)

	panel := a.Screen("games")
	activeSec, savedSec := splitGamesSections(t, panel)
	if !strings.Contains(activeSec, `id="game-row-`+active.String()+`"`) || !strings.Contains(activeSec, `<span class="world-badge">Test World</span>`) {
		t.Errorf("active row missing Test World: %s", activeSec)
	}
	if !strings.Contains(savedSec, `id="game-row-`+saved.String()+`"`) || !strings.Contains(savedSec, `<span class="world-badge">World B Test</span>`) {
		t.Errorf("saved row missing World B Test: %s", savedSec)
	}
}

// [docs/specs/games.md] SCENARIO: 44
func TestSavedGamesFirstPageLists50NewestFirstAndOffersNextPage(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a, _ := createSavedGamesPageFixture(t, 51)

		panel := a.Screen("games")
		activeSec, savedSec := splitGamesSections(t, panel)
		if !strings.Contains(activeSec, "Current Active") || strings.Contains(savedSec, "Current Active") {
			t.Errorf("active game placement wrong:\nactive=%s\nsaved=%s", activeSec, savedSec)
		}
		names := gameDisplayNamesIn(savedSec)
		if len(names) != 50 || names[0] != "Saved 50" || names[49] != "Saved 01" {
			t.Fatalf("page 1 names (len=%d): first=%q last=%q", len(names), names[0], names[len(names)-1])
		}
		contains(t, savedSec,
			`<nav class="games-pager" aria-label="Saved Games pages">`,
			`<span class="games-page-position">Page 1 of 2</span>`,
			`<button type="button" class="btn-cyan games-page-previous" data-page="1" aria-disabled="true">Previous</button>`,
			`<button type="button" class="btn-cyan games-page-next" data-page="2">Next</button>`,
		)
	})
}

// [docs/specs/games.md] SCENARIO: 45
func TestSavedGamesLastPageListsRemainingOldestAndOffersPreviousPage(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a, _ := createSavedGamesPageFixture(t, 51)

		panel := a.Screen("games&games_page=2")
		_, savedSec := splitGamesSections(t, panel)
		names := gameDisplayNamesIn(savedSec)
		if len(names) != 1 || names[0] != "Saved 00" {
			t.Fatalf("page 2 names = %v, want [Saved 00]", names)
		}
		contains(t, savedSec,
			`<span class="games-page-position">Page 2 of 2</span>`,
			`<button type="button" class="btn-cyan games-page-previous" data-page="1">Previous</button>`,
			`<button type="button" class="btn-cyan games-page-next" data-page="2" aria-disabled="true">Next</button>`,
		)
	})
}

// [docs/specs/games.md] SCENARIO: 46
func TestSavedGameMovesToFirstPageWhenWriteUpdatesIt(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a, savedIDs := createSavedGamesPageFixture(t, 51)
		oldestID := savedIDs[0]

		time.Sleep(time.Second)
		form := harness.CreateForm(t, a, "tower", "amy")
		form.Del("world_key")
		form.Del("persona_key")
		form.Set("display_name", "Renamed Oldest")
		if rec := a.Post("/games/"+oldestID.String()+"/settings", form); rec.Code != 200 {
			t.Fatalf("POST settings = %d %s", rec.Code, rec.Body)
		}

		_, savedP1 := splitGamesSections(t, a.Screen("games"))
		namesP1 := gameDisplayNamesIn(savedP1)
		if len(namesP1) != 50 || namesP1[0] != "Renamed Oldest" {
			t.Fatalf("page 1 names = %v", namesP1[:min(3, len(namesP1))])
		}
		_, savedP2 := splitGamesSections(t, a.Screen("games&games_page=2"))
		namesP2 := gameDisplayNamesIn(savedP2)
		if len(namesP2) != 1 || namesP2[0] != "Saved 01" {
			t.Fatalf("page 2 names = %v, want [Saved 01]", namesP2)
		}
	})
}

// [docs/specs/games.md] SCENARIO: 47
func TestSavedGamesPagePastEndClampsToLastPage(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a, _ := createSavedGamesPageFixture(t, 51)

		panel := a.Screen("games&games_page=9")
		_, savedSec := splitGamesSections(t, panel)
		names := gameDisplayNamesIn(savedSec)
		if len(names) != 1 || names[0] != "Saved 00" {
			t.Fatalf("clamped page names = %v, want [Saved 00]", names)
		}
		if !strings.Contains(savedSec, `<span class="games-page-position">Page 2 of 2</span>`) {
			t.Errorf("pager position wrong: %s", savedSec)
		}
	})
}

// [docs/specs/games.md] SCENARIO: 48
func TestSavedGamesExactly50HidesPager(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a, _ := createSavedGamesPageFixture(t, 50)

		panel := a.Screen("games")
		_, savedSec := splitGamesSections(t, panel)
		if ids := rowIDsIn(savedSec); len(ids) != 50 {
			t.Fatalf("saved row count = %d, want 50", len(ids))
		}
		if strings.Contains(panel, "games-pager") {
			t.Errorf("pager unexpectedly shown for 50 saved games: %s", panel)
		}
	})
}
