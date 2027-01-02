package scenarios_test

import (
	"encoding/json"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func tryNext(t *testing.T, a *harness.App, play worldeditor.TryPlay, form url.Values) (status int, body string) {
	t.Helper()
	held, err := json.Marshal(play)
	if err != nil {
		t.Fatal(err)
	}
	form.Set("play", string(held))
	rec := a.Post("/worlds/keep/try", form)
	return rec.Code, rec.Body.String()
}

// [docs/specs/try_it.md] SCENARIO: 2
func TestTryItPlaysAStepSaysWhyTheRestWaitsAndStoresNothing(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	page := getHTML(t, a, worldScreenURI("world/keep/try"))
	contains(t, page, "Try it", `id="try-next"`, "Waiting Events and Nudges", "The player is in Great Hall", "data-try-fresh")
	before := storedWorld(t, a, "keep")
	status, body := tryNext(t, a, worldeditor.TryPlay{}, url.Values{"do": {"next"}, "room": {"hall"}, "text": {"I listen."}})
	if status != 200 {
		t.Fatalf("answer = %d %s", status, body)
	}
	contains(t, body, "I listen.", "The bell", "It tolls.", "Already happened", "Take back the last Narration")
	if after := storedWorld(t, a, "keep"); len(after.Triggers) != len(before.Triggers) || len(a.Model.Requests()) != 0 {
		t.Error("Try it changed the World or called a model")
	}
}

// [docs/specs/try_it.md] SCENARIO: 3
func TestTryItStopsAtAStepThatTheWorldNoLongerAllowsAndAtTheLimit(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	gone := worldeditor.TryPlay{Answers: []worldeditor.TryAnswer{{Room: "gate"}, {Room: "attic"}, {Room: "hall"}}}
	_, body := tryNext(t, a, gone, url.Values{})
	contains(t, body, "One of your answers goes to a Room that is not on the map any more.", "Start again")
	if n := strings.Count(body, "<li><p"); n != 1 {
		t.Errorf("%d Narrations were played, want 1", n)
	}
	var long worldeditor.TryPlay
	for range worldeditor.MaxTryNarrations + 5 {
		long.Answers = append(long.Answers, worldeditor.TryAnswer{Room: "shed"})
	}
	_, body = tryNext(t, a, long, url.Values{})
	contains(t, body, "That is the most Narrations that Try it takes.", "A real player can feel stuck here.")
	if strings.Contains(body, `id="try-next"`) {
		t.Error("a full try still takes a Narration")
	}
}

// [docs/specs/try_it.md] SCENARIO: 4
func TestTryItFromAnObjectiveSaysWhatItCannotKnow(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	const unknown = "cannot know whom the player has met"
	if strings.Contains(getHTML(t, a, worldScreenURI("world/keep/try")), unknown) {
		t.Error("a start from a starting scenario says what only a start at an Objective cannot know")
	}
	contains(t, getHTML(t, a, worldScreenURI("world/keep/try/objective/arrive")), unknown)
}

// [docs/specs/try_it.md] SCENARIO: 6
func TestTryItMarksTheStartThatItTook(t *testing.T) {
	t.Parallel()
	w, chars, personas := triggerSeedWorld()
	w.Scenarios = append([]world.Scenario{{ID: "first", Name: "Listed first", StartingRoomID: w.Scenarios[0].StartingRoomID}}, w.Scenarios...)
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Characters, s.Personas = []world.World{w}, chars, personas
	}))
	contains(t, getHTML(t, a, worldScreenURI("world/keep/try")), `value="s:`+string(w.DefaultScenarioID)+`" selected`)
}

// [docs/specs/try_it.md] SCENARIO: 5
func TestTryItStartsWhereAGameStartsAndCanAlwaysStartAgain(t *testing.T) {
	t.Parallel()
	w, chars, personas := triggerSeedWorld()
	w.Scenarios, w.DefaultScenarioID = nil, ""
	w.Map.Regions = []world.Region{{ID: "outer", Name: "Outer Ward", Rooms: []world.Room{{ID: "start", Name: "Cellar Steps"}}}}
	a := harness.New(t, harness.NoGame(), harness.WithSeed(func(s *ports.Shipped) {
		s.Worlds, s.Characters, s.Personas = []world.World{w}, chars, personas
	}))
	contains(t, getHTML(t, a, worldScreenURI("world/keep/try")), "The player is in", "Cellar Steps", `id="try-next"`)

	status, body := tryNext(t, a, worldeditor.TryPlay{Scenario: "gone"}, url.Values{"do": {"next"}, "room": {"start"}})
	if status != 200 {
		t.Fatalf("answer = %d %s", status, body)
	}
	contains(t, body, "That starting scenario is not in this World any more.", "Start again", `value="reset"`)
	_, body = tryNext(t, a, worldeditor.TryPlay{Scenario: "gone"}, url.Values{"do": {"reset"}})
	contains(t, body, "Cellar Steps", `id="try-next"`)
}
