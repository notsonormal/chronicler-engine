package scenarios_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/world_check.md] SCENARIO: 1
func TestTheCheckListsWhatToLookAtAndLeadsToEachPart(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	page := getHTML(t, a, worldScreenURI("world/keep/check"))
	contains(t, page, "Check this World", "To look at", `href="#world/keep/edit/room/shed"`, "No exit leads to the Room “Shed”.",
		`href="#world/keep/edit/objective/arrive"`, "has no ending", "that a Description does not mention")
	if strings.Contains(page, "A Game cannot be played yet") {
		t.Error("a World that can be played is said to stop a Game")
	}
	for _, screen := range []string{"world/keep/edit", "world/keep/map", "world/keep/lines"} {
		contains(t, getHTML(t, a, worldScreenURI(screen)), `href="#world/keep/check"`, "to look at")
	}
}

func appWithStartOffTheMap(t *testing.T) *harness.App {
	t.Helper()
	w, chars, personas := triggerSeedWorld()
	w.Scenarios = []world.Scenario{{ID: "loft", Name: "In the loft", StartingRoomID: "loft"}}
	return harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Characters, s.Personas = []world.World{w}, chars, personas
	}))
}

// [docs/specs/world_check.md] SCENARIO: 2
func TestAGameDoesNotStartInAWorldThatCannotBePlayedAndTheWorldStillSaves(t *testing.T) {
	t.Parallel()
	a := appWithStartOffTheMap(t)
	rec := a.Post("/games", harness.CreateForm(t, a, "keep", "knight"))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "starts in the Room “loft”, which is not on the map") {
		t.Fatalf("create = %d %s", rec.Code, rec.Body)
	}
	contains(t, getHTML(t, a, worldScreenURI("world/keep/check")), "A Game cannot be played yet",
		`href="#world/keep/edit/scenario/loft"`, "1 to fix before a Game")
	if rec := a.Post("/worlds/keep/scenarios/loft", url.Values{"name": {"Another name"}}); rec.Code != 200 {
		t.Fatalf("save of a World with an old mistake = %d %s", rec.Code, rec.Body)
	}
}

// [docs/specs/world_check.md] SCENARIO: 3
func TestAWorldFileWithAStartOffTheMapIsNotImported(t *testing.T) {
	t.Parallel()
	a := appWithStartOffTheMap(t)
	exported := a.Get("/worlds/keep/export")
	if exported.Code != 200 {
		t.Fatalf("export = %d", exported.Code)
	}
	rec := a.Do(buildWorldImportRequest(t, "loft.zip", exported.Body.Bytes(), true))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "which is not on the map") {
		t.Fatalf("import = %d %s", rec.Code, rec.Body)
	}
}
