package scenarios_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

const stillThinking = "Still thinking..."

func assertBusyLine(t *testing.T, label string, rec *httptest.ResponseRecorder, words string) {
	t.Helper()
	lines := errorLines(t, rec.Body.String())
	if rec.Code != http.StatusConflict || len(lines) != 2 || lines[0] != "The Game is busy, so "+words+"." || lines[1] != stillThinking {
		t.Errorf("busy %s = %d %q", label, rec.Code, lines)
	}
}

type storyWrite struct {
	path string
	form url.Values
}

// storyWrites are the requests, other than an Action and a run, that write the story or a card.
// last is the Message that they name and swipe is the Swipe that the switch asks for.
func storyWrites(last ident.MessageID, swipe int) []storyWrite {
	message := msgForm(last)
	draft := url.Values{"message": {fmt.Sprint(last)}, "draft": {"999"}}
	return []storyWrite{
		{"/swipe/new", message},
		{"/retrigger", message},
		{fmt.Sprintf("/history/%d", last), url.Values{"text": {"edited"}}},
		{"/history/delete", message},
		{fmt.Sprintf("/message/%d/swipe/%d", last, swipe), nil},
		{fmt.Sprintf("/message/%d/room", last), url.Values{"room_id": {"hall"}}},
		{"/rewrite", url.Values{"message": {fmt.Sprint(last)}, "request": {"shorter"}}},
		{"/rewrite/new-draft", message},
		{"/rewrite/show", draft},
		{"/rewrite/use", draft},
		{"/rewrite/remove", url.Values{"message": {fmt.Sprint(last)}, "request": {"999"}}},
		{"/game/characters/save", nil},
		{"/game/characters/reset", nil},
		{"/game/characters/card-change", nil},
	}
}

// [docs/specs/screen.md] SCENARIO: 38
func TestAJobThatFreedSendStillRefusesStoryWritesAndTakesAnAction(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(alwaysOnSeed))
	gate, started := make(chan struct{}), make(chan struct{})
	a.Model.Queue("options", mock.Reply{Text: setA, Gate: gate, Started: started})
	a.Act("look")
	<-started
	last := a.Last().ID
	writes := append(storyWrites(last, 0), storyWrite{"/autoplay", url.Values{"cycles": {"1"}}})
	for _, tc := range writes {
		rec := a.Post(tc.path, tc.form)
		if lines := errorLines(t, rec.Body.String()); rec.Code != http.StatusConflict || len(lines) != 2 || lines[1] != stillThinking {
			t.Errorf("POST %s after Send frees = %d %q, want 409", tc.path, rec.Code, lines)
		}
	}

	a.Act("look again")
	close(gate)
	a.Done()
}

// [docs/specs/screen.md] SCENARIO: 39
func TestADraftJobRefusesAnActionAndASettingsSave(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Run("look")
	narration := a.Last().ID
	gate, started := make(chan struct{}), make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "A shorter look.", Gate: gate, Started: started})
	postExpectEmpty200(t, a, "/rewrite", url.Values{"message": {fmt.Sprint(narration)}, "request": {"Shorter"}})
	<-started
	game, err := a.Store.Game(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}

	assertBusyLine(t, "/action", a.Post("/action", harness.Command("again")), "the Action was not sent")
	assertBusyLine(t, "/action/check", a.Post("/action/check", harness.Command("again")), "the Action was not sent")
	assertBusyLine(t, "settings", a.Post("/games/"+a.Game.String()+"/settings", settingsFormValues(game)), "the Game settings were not saved")
	settingsForm := a.Get("/fragment/games/" + a.Game.String() + "/settings").Body.String()
	saveDisabled := slices.ContainsFunc(autoplayTagRe.FindAllString(settingsForm, -1), func(tag string) bool {
		return strings.Contains(tag, `type="submit"`) && strings.Contains(tag, " disabled")
	})
	if !saveDisabled || !strings.Contains(settingsForm, `<p class="game-settings-held" id="game-settings-held">`+autoplayHeldReason+`</p>`) {
		t.Errorf("Save is not disabled with its reason during a Draft Job: %s", settingsForm)
	}

	close(gate)
	a.Done()
}

// [docs/specs/screen.md] SCENARIO: 40
func TestAPostRouteThatWritesNoStoryIsNotRefusedAsBusy(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look."})
	busyChecked := []string{
		"/action", "/action/check", "/autoplay", "/swipe/new", "/retrigger", "/history/{id}", "/history/delete",
		"/message/{id}/swipe/{index}", "/message/{id}/room", "/rewrite", "/rewrite/new-draft", "/rewrite/show",
		"/rewrite/use", "/rewrite/remove", "/game/characters/save", "/game/characters/reset",
		"/game/characters/card-change", "/games/{id}/settings", "/status/reset-busy", "/reset",
	}
	placeholders := strings.NewReplacer("{id}", "999", "{key}", "missing", "{world_key}", "tower",
		"{objective_key}", "missing", "{trigger_key}", "missing")
	for _, r := range a.Handler.Routes {
		if r.Method != http.MethodPost || slices.Contains(busyChecked, r.Pattern) {
			continue
		}
		uri := r.Pattern
		if strings.HasPrefix(uri, "/games/{id}") {
			uri = strings.Replace(uri, "{id}", a.Game.String(), 1)
		}
		if rec := a.Post(placeholders.Replace(uri), nil, "X-Chronicler-Game", a.Game.String()); strings.Contains(rec.Body.String(), stillThinking) {
			t.Errorf("POST %s was refused as busy: %d %s", r.Pattern, rec.Code, rec.Body)
		}
	}
	if !a.Engine.Status(context.Background(), a.Game).Busy {
		t.Fatal("the Job ended during the sweep")
	}
	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("Stop = %d %s", rec.Code, rec.Body)
	}
	release()
	a.Done()

	releaseAgain := a.Held("look again", mock.Reply{Text: "You look again."})
	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("reset = %d %s", rec.Code, rec.Body)
	}
	releaseAgain()
	a.Done()
}

// [docs/specs/screen.md] SCENARIO: 41
func TestACheckThatRunsBeforeTheBusyRefusalAnswersOnABusyGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(spellSeed), harness.WithTextChecker(realHarperChecker(t)))
	release := a.Held("look", mock.Reply{Text: "You look."})
	message := fmt.Sprint(a.Last().ID)

	for _, uri := range []string{
		"/swipe/new", "/retrigger", "/history/delete", "/rewrite", "/rewrite/new-draft",
		"/rewrite/show", "/rewrite/use", "/rewrite/remove",
	} {
		rec := a.Post(uri, url.Values{"request": {"1"}})
		lines := errorLines(t, rec.Body.String())
		if rec.Code != 400 || len(lines) != 1 || !strings.HasSuffix(lines[0], ": The request names no Message.") {
			t.Errorf("POST %s with no message = %d %q", uri, rec.Code, lines)
		}
	}
	for _, uri := range []string{"/rewrite/show", "/rewrite/use", "/rewrite/remove"} {
		if rec := a.Post(uri, url.Values{"message": {message}}); rec.Code != 400 {
			t.Errorf("POST %s with only a message = %d %s", uri, rec.Code, rec.Body)
		}
	}
	noType := httptest.NewRequest(http.MethodPost, "/history/delete", strings.NewReader("message="+message))
	if rec := a.Do(noType); rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("POST /history/delete with no Content-Type = %d %s", rec.Code, rec.Body)
	}

	game, err := a.Store.Game(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	settings := "/games/" + a.Game.String() + "/settings"
	form := settingsFormValues(game)
	form.Set("narrator_mode", "no_such_mode")
	if rec := a.Post(settings, form); rec.Code != 400 {
		t.Errorf("save with an unknown Narrator Mode = %d %s", rec.Code, rec.Body)
	}
	form.Set("display_name", "")
	if rec := a.Post(settings, form); rec.Code != http.StatusConflict {
		t.Errorf("save with an empty Display name = %d %s", rec.Code, rec.Body)
	}

	preview := a.Post("/action/check", harness.Command("look at the casle"))
	if preview.Code != 200 || !strings.Contains(preview.Body.String(), `<div class="preview-issues">`) {
		t.Errorf("text check on a busy Game = %d %s", preview.Code, preview.Body)
	}
	if st := a.Status(); !strings.Contains(st, "Generating narration…") {
		t.Errorf("status = %s", st)
	}
	release()
	a.Done()
}

// [docs/specs/screen.md] SCENARIO: 42
func TestEachGetRouteThatReadsAGameReadsTheNamedGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	g1 := a.Game.String()
	release := a.Held("look", mock.Reply{Text: "You look."})
	if rec := a.Post("/games", harness.CreateForm(t, a, "cellar", "zed")); rec.Code != 200 {
		t.Fatalf("create g2 = %d %s", rec.Code, rec.Body)
	}

	for _, tc := range []struct {
		label                        string
		headers                      []string
		busy, firstWorld, otherWorld string
		persona                      string
	}{
		{"named", []string{"X-Chronicler-Game", g1}, "true", "The Tower", "The Cellar", "Amy"},
		{"no name", nil, "false", "The Cellar", "The Tower", "Zed"},
	} {
		if got := a.Get("/debug/is_busy", tc.headers...).Body.String(); got != tc.busy {
			t.Errorf("%s: is_busy = %q, want %q", tc.label, got, tc.busy)
		}
		form := a.Get("/fragment/games/new", tc.headers...).Body.String()
		first, other := strings.Index(form, tc.firstWorld), strings.Index(form, tc.otherWorld)
		if first < 0 || other < 0 || first > other {
			t.Errorf("%s: New Game form does not list %q first: %s", tc.label, tc.firstWorld, form)
		}
		if body := a.Get("/fragment/game/persona", tc.headers...).Body.String(); !strings.Contains(body, tc.persona) {
			t.Errorf("%s: Persona dialog lacks %q: %s", tc.label, tc.persona, body)
		}
	}
	release()
	a.Done()
}
