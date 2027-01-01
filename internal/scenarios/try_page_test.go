package scenarios_test

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func tryStep(t *testing.T, a *harness.App, way worldeditor.TryWay, form url.Values) (status int, body string) {
	t.Helper()
	held, err := json.Marshal(way)
	if err != nil {
		t.Fatal(err)
	}
	form.Set("way", string(held))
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
	status, body := tryStep(t, a, worldeditor.TryWay{}, url.Values{"do": {"next"}, "room": {"hall"}, "text": {"I listen."}})
	if status != 200 {
		t.Fatalf("step = %d %s", status, body)
	}
	contains(t, body, "I listen.", "The bell", "It tolls.", "Already happened", "Take back the last one")
	if after := storedWorld(t, a, "keep"); len(after.Triggers) != len(before.Triggers) || len(a.Model.Requests()) != 0 {
		t.Error("a run of Try it changed the World or called a model")
	}
}

// [docs/specs/try_it.md] SCENARIO: 3
func TestTryItStopsAtAStepThatTheWorldNoLongerAllowsAndAtTheLimit(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	gone := worldeditor.TryWay{Steps: []worldeditor.TryStep{{Room: "gate"}, {Room: "attic"}, {Room: "hall"}}}
	_, body := tryStep(t, a, gone, url.Values{})
	contains(t, body, "A step goes to a Room that is not on the map any more.", "Start again")
	if n := strings.Count(body, "<li><p"); n != 1 {
		t.Errorf("%d Narrations were played, want 1", n)
	}
	var long worldeditor.TryWay
	for range worldeditor.MaxTrySteps + 5 {
		long.Steps = append(long.Steps, worldeditor.TryStep{Room: "shed"})
	}
	_, body = tryStep(t, a, long, url.Values{})
	contains(t, body, "That is the most Narrations that one run takes.", "A real player can feel stuck here.")
	if strings.Contains(body, `id="try-next"`) {
		t.Error("a full run still takes a step")
	}
}

// [docs/specs/try_it.md] SCENARIO: 4
func TestTryItFromAnObjectiveSaysWhatItCannotKnow(t *testing.T) {
	t.Parallel()
	a := appWithMap(t)
	const unknown = "cannot know whom the player has met"
	if strings.Contains(getHTML(t, a, worldScreenURI("world/keep/try")), unknown) {
		t.Error("a run from a starting scenario says what only a start at an Objective cannot know")
	}
	contains(t, getHTML(t, a, worldScreenURI("world/keep/try/objective/arrive")), unknown)
}
