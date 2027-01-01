package scenarios_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/server"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

func changesStamp(t *testing.T, a *harness.App) (string, uint64) {
	t.Helper()
	rec := a.Get("/changes")
	if rec.Code != 200 {
		t.Fatalf("GET /changes = %d: %s", rec.Code, rec.Body)
	}
	var out struct {
		Server   string `json:"server"`
		Revision uint64 `json:"revision"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Server + ":" + jsonNumber(out.Revision), out.Revision
}

func jsonNumber(n uint64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func errorLines(t *testing.T, body string) []string {
	t.Helper()
	const prefix = `<div class="error-message">`
	const suffix = `</div>`
	if !strings.HasPrefix(body, prefix) || !strings.HasSuffix(body, suffix) {
		t.Fatalf("expected error-message fragment, got %q", body)
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(body, prefix), suffix)
	return strings.Split(html.UnescapeString(inner), "\n")
}

// [docs/specs/screen.md] SCENARIO: 1
func TestEveryPostRouteAnswersWithRevisionStamp(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	a.Model.Queue("narration", mock.Reply{Text: "First."}, mock.Reply{Text: "Second."})
	a.Run("setup")
	lastID := a.Last().ID
	connForm := url.Values{"conn_name": {"Probe"}, "conn_provider": {"mock"}, "conn_model": {"m2"}}
	addRec := a.Post("/connections/add", connForm)
	if addRec.Code != 200 || !stampRe.MatchString(addRec.Header().Get("X-Revision")) {
		t.Fatalf("POST /connections/add = %d rev=%q: %s", addRec.Code, addRec.Header().Get("X-Revision"), addRec.Body)
	}
	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var addedConnID string
	for _, c := range cfg.Connections {
		if c.Name == "Probe" {
			addedConnID = string(c.ID)
		}
	}
	if addedConnID == "" {
		t.Fatal("added Probe connection not found")
	}
	seen := map[string]bool{"/connections/add": true}
	for _, tc := range []struct {
		pattern string
		uri     string
		form    url.Values
	}{
		{"/action/check", "/action/check", harness.Command("look")},
		{"/autoplay", "/autoplay", url.Values{"cycles": {"0"}}},
		{"/swipe/new", "/swipe/new", url.Values{"message": {fmt.Sprint(lastID)}}},
		{"/retrigger", "/retrigger", url.Values{"message": {fmt.Sprint(lastID)}}},
		{"/events/trigger", "/events/trigger", url.Values{"message": {fmt.Sprint(lastID)}, "trigger": {"missing"}}},
		{"/message/{id}/swipe/{index}", fmt.Sprintf("/message/%d/swipe/0", lastID), nil},
		{"/message/{id}/room", fmt.Sprintf("/message/%d/room", lastID), url.Values{"room_id": {"roof"}}},
		{"/history/{id}", fmt.Sprintf("/history/%d", lastID), url.Values{"text": {"edited"}}},
		{"/history/delete", "/history/delete", url.Values{"message": {fmt.Sprint(lastID)}}},
		{"/rewrite", "/rewrite", url.Values{"message": {fmt.Sprint(lastID)}, "request": {""}}},
		{"/rewrite/new-draft", "/rewrite/new-draft", url.Values{"message": {fmt.Sprint(lastID)}}},
		{"/rewrite/show", "/rewrite/show", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {"999"}}},
		{"/rewrite/use", "/rewrite/use", url.Values{"message": {fmt.Sprint(lastID)}, "draft": {"999"}}},
		{"/rewrite/remove", "/rewrite/remove", url.Values{"message": {fmt.Sprint(lastID)}, "request": {"999"}}},
		{"/status/reset-busy", "/status/reset-busy", nil},
		{"/games", "/games", harness.CreateForm(t, a, "tower", "amy")},
		{"/games/import", "/games/import", nil},
		{"/games/{id}/settings", fmt.Sprintf("/games/%d/settings", a.Game), url.Values{"display_name": {"Updated"}}},
		{"/games/{id}/switch", fmt.Sprintf("/games/%d/switch", a.Game), nil},
		{"/games/{id}/delete", "/games/999/delete", nil},
		{"/reset", "/reset", nil},
		{"/connections/{id}/edit", "/connections/" + addedConnID + "/edit", url.Values{"conn_name": {"Probe2"}, "conn_provider": {"mock"}, "conn_model": {"m2"}}},
		{"/connections/test", "/connections/test", connForm},
		{"/connections/{id}/test", "/connections/" + addedConnID + "/test", nil},
		{"/connections/set-narrator", "/connections/set-narrator", url.Values{"connection_id": {string(cfg.Slots.Narration)}}},
		{"/connections/set-quantifier", "/connections/set-quantifier", url.Values{"connection_id": {string(cfg.Slots.Quantifier)}}},
		{"/connections/set-objective-check", "/connections/set-objective-check", url.Values{"connection_id": {""}}},
		{"/connections/{id}/delete", "/connections/" + addedConnID + "/delete", nil},
		{"/settings/text-check", "/settings/text-check", url.Values{"check_mode": {"spell"}}},
		{"/settings/prompt-storage", "/settings/prompt-storage", url.Values{"stop_storing_prompts": {"false"}}},
		{"/settings/prompt-storage/purge", "/settings/prompt-storage/purge", nil},
		{"/prompt-presets", "/prompt-presets", url.Values{"name": {"Probe"}, "preset_type": {"system"}}},
		{"/prompt-presets/{id}", "/prompt-presets/missing", url.Values{"name": {"Probe"}}},
		{"/prompt-presets/{id}/mode-default", "/prompt-presets/missing/mode-default", nil},
		{"/prompt-presets/{id}/delete", "/prompt-presets/missing/delete", nil},
		{"/prompt-presets/{id}/duplicate", "/prompt-presets/missing/duplicate", nil},
		{"/worlds/import", "/worlds/import", nil},
		{"/quick-setup", "/quick-setup", quickSetupForm()},
		{"/worlds/{key}/delete", "/worlds/probe_world/delete", nil},
		{"/worlds/{world_key}/undo", "/worlds/tower/undo", nil},
		{"/worlds/{world_key}/redo", "/worlds/tower/redo", nil},
		{"/worlds/{world_key}/settings", "/worlds/tower/settings", url.Values{"description": {"Probe."}}},
		{"/worlds/{world_key}/settings/room-image", "/worlds/tower/settings/room-image", nil},
		{"/worlds/{world_key}/objectives", "/worlds/tower/objectives", nil},
		{"/worlds/{world_key}/objectives/{objective_key}", "/worlds/tower/objectives/missing", nil},
		{"/worlds/{world_key}/objectives/{objective_key}/delete", "/worlds/tower/objectives/missing/delete", nil},
		{"/worlds/{world_key}/events", "/worlds/tower/events", nil},
		{"/worlds/{world_key}/nudges", "/worlds/tower/nudges", nil},
		{"/worlds/{world_key}/events/{key}", "/worlds/tower/events/missing", nil},
		{"/worlds/{world_key}/events/{key}/delete", "/worlds/tower/events/missing/delete", nil},
		{"/worlds/{world_key}/events/{key}/move", "/worlds/tower/events/missing/move", nil},
		{"/worlds/{world_key}/characters", "/worlds/tower/characters", nil},
		{"/worlds/{world_key}/characters/{key}", "/worlds/tower/characters/ann", nil},
		{"/worlds/{world_key}/characters/{key}/delete", "/worlds/tower/characters/missing/delete", nil},
		{"/worlds/{world_key}/characters/{key}/copy", "/worlds/tower/characters/missing/copy", nil},
		{"/worlds/{world_key}/personas", "/worlds/tower/personas", nil},
		{"/worlds/{world_key}/personas/{key}", "/worlds/tower/personas/amy", nil},
		{"/worlds/{world_key}/personas/{key}/delete", "/worlds/tower/personas/missing/delete", nil},
		{"/worlds/{world_key}/personas/{key}/copy", "/worlds/tower/personas/missing/copy", nil},
		{"/worlds/{world_key}/scenarios", "/worlds/tower/scenarios", nil},
		{"/worlds/{world_key}/scenarios/{key}", "/worlds/tower/scenarios/missing", nil},
		{"/worlds/{world_key}/scenarios/{key}/delete", "/worlds/tower/scenarios/missing/delete", nil},
		{"/worlds/{world_key}/lore", "/worlds/tower/lore", nil},
		{"/worlds/{world_key}/lore/{key}", "/worlds/tower/lore/missing", nil},
		{"/worlds/{world_key}/lore/{key}/delete", "/worlds/tower/lore/missing/delete", nil},
		{"/worlds/{world_key}/characters/{key}/images", "/worlds/tower/characters/missing/images", nil},
		{"/worlds/{world_key}/personas/{key}/images", "/worlds/tower/personas/missing/images", nil},
		{"/worlds/{world_key}/rooms", "/worlds/tower/rooms", nil},
		{"/worlds/{world_key}/rooms/{key}", "/worlds/tower/rooms/missing", nil},
		{"/worlds/{world_key}/rooms/{key}/image", "/worlds/tower/rooms/missing/image", nil},
		{"/worlds/{world_key}/rooms/{key}/delete", "/worlds/tower/rooms/missing/delete", nil},
		{"/worlds/{world_key}/regions", "/worlds/tower/regions", nil},
		{"/worlds/{world_key}/regions/{key}", "/worlds/tower/regions/missing", nil},
		{"/worlds/{world_key}/regions/{key}/delete", "/worlds/tower/regions/missing/delete", nil},
		{"/worlds/{world_key}/versions/{number}/restore", "/worlds/tower/versions/999/restore", nil},
		{"/personas", "/personas", nil},
		{"/personas/{key}", "/personas/missing", nil},
		{"/personas/{key}/delete", "/personas/missing/delete", nil},
		{"/personas/{key}/copy", "/personas/missing/copy", nil},
		{"/game/characters/save", "/game/characters/save", url.Values{"target_kind": {"character"}, "target_id": {"ann"}}},
		{"/game/characters/reset", "/game/characters/reset", url.Values{"target_kind": {"character"}, "target_id": {"ann"}, "field": {"scenario"}}},
		{"/game/characters/card-change", "/game/characters/card-change", nil},
	} {
		rec := a.Post(tc.uri, tc.form)
		if got := rec.Header().Get("X-Revision"); !stampRe.MatchString(got) {
			t.Errorf("POST %s: invalid X-Revision %q", tc.pattern, got)
		}
		seen[tc.pattern] = true
		a.Done()
	}

	b := harness.New(t)
	bLast := b.Last().ID
	gate := make(chan struct{})
	b.Model.Queue("narration", mock.Reply{Text: "You look.", Gate: gate})
	accepted := b.Post("/action", harness.Command("look"))
	if accepted.Code != 200 {
		t.Fatalf("accepted POST /action = %d: %s", accepted.Code, accepted.Body)
	}
	if got := accepted.Header().Get("X-Revision"); !stampRe.MatchString(got) {
		t.Errorf("accepted POST /action: invalid X-Revision %q", got)
	}
	<-b.Model.Started()
	for _, tc := range []struct {
		pattern string
		uri     string
		form    url.Values
	}{
		{"/action", "/action", harness.Command("again")},
		{"/action/check", "/action/check", harness.Command("again")},
		{"/autoplay", "/autoplay", url.Values{"cycles": {"2"}}},
		{"/swipe/new", "/swipe/new", url.Values{"message": {fmt.Sprint(bLast)}}},
		{"/retrigger", "/retrigger", url.Values{"message": {fmt.Sprint(bLast)}}},
		{"/events/trigger", "/events/trigger", url.Values{"message": {fmt.Sprint(bLast)}, "trigger": {"missing"}}},
		{"/message/{id}/swipe/{index}", fmt.Sprintf("/message/%d/swipe/0", bLast), nil},
		{"/message/{id}/room", fmt.Sprintf("/message/%d/room", bLast), url.Values{"room_id": {"roof"}}},
		{"/history/{id}", fmt.Sprintf("/history/%d", bLast), url.Values{"text": {"edited"}}},
		{"/history/delete", "/history/delete", url.Values{"message": {fmt.Sprint(bLast)}}},
		{"/rewrite", "/rewrite", url.Values{"message": {fmt.Sprint(bLast)}, "request": {""}}},
		{"/rewrite/new-draft", "/rewrite/new-draft", url.Values{"message": {fmt.Sprint(bLast)}}},
		{"/rewrite/show", "/rewrite/show", url.Values{"message": {fmt.Sprint(bLast)}, "draft": {"999"}}},
		{"/rewrite/use", "/rewrite/use", url.Values{"message": {fmt.Sprint(bLast)}, "draft": {"999"}}},
		{"/rewrite/remove", "/rewrite/remove", url.Values{"message": {fmt.Sprint(bLast)}, "request": {"999"}}},
		{"/game/characters/save", "/game/characters/save", nil},
		{"/game/characters/reset", "/game/characters/reset", nil},
		{"/game/characters/card-change", "/game/characters/card-change", nil},
	} {
		rec := b.Post(tc.uri, tc.form)
		if rec.Code != 409 {
			t.Errorf("busy POST %s = %d, want 409", tc.pattern, rec.Code)
		}
		if got := rec.Header().Get("X-Revision"); !stampRe.MatchString(got) {
			t.Errorf("busy POST %s: invalid X-Revision %q", tc.pattern, got)
		}
		seen[tc.pattern] = true
	}
	close(gate)
	b.Done()

	for _, r := range a.Handler.Routes {
		if r.Method == http.MethodPost && !seen[r.Pattern] {
			t.Errorf("POST route %s was not checked", r.Pattern)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 2
func TestStampOfAnswerIsStampAfterItsWrite(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	_, before := changesStamp(t, a)
	created := a.Post("/games", harness.CreateForm(t, a, "tower", "amy"))
	if created.Code != 200 {
		t.Fatalf("POST /games = %d %s", created.Code, created.Body)
	}
	stampAfterCreate, afterRev := changesStamp(t, a)
	if afterRev <= before || created.Header().Get("X-Revision") != stampAfterCreate {
		t.Fatalf("create stamp=%q, changes=%q (%d->%d)", created.Header().Get("X-Revision"), stampAfterCreate, before, afterRev)
	}

	bad := a.Post("/games", url.Values{"world_key": {"missing"}, "persona_key": {"amy"}})
	stampAfterBad, badRev := changesStamp(t, a)
	if bad.Code != 400 || badRev != afterRev || bad.Header().Get("X-Revision") != stampAfterBad {
		t.Fatalf("bad POST /games: code=%d stamp=%q changes=%q", bad.Code, bad.Header().Get("X-Revision"), stampAfterBad)
	}

	stampIs := func(label string, rec *httptest.ResponseRecorder, status int, want string) {
		t.Helper()
		if now, _ := changesStamp(t, a); rec.Code != status || rec.Header().Get("X-Revision") != now || (want != "" && now != want) {
			t.Fatalf("%s: code=%d stamp=%q changes=%q want=%q", label, rec.Code, rec.Header().Get("X-Revision"), now, want)
		}
	}
	a.Game = activeGame(t, a)
	game, err := a.Store.Game(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	form := settingsFormValues(game)
	form.Set("display_name", "A New Name")
	stampIs("settings save", a.Post("/games/"+a.Game.String()+"/settings", form), 200, "")

	stamp, _ := changesStamp(t, a)
	stampIs("delete of an unknown Game", a.Post("/games/99999999/delete", nil), 200, stamp)

	form.Set("display_name", "")
	stampIs("empty Display name", a.Post("/games/"+a.Game.String()+"/settings", form), 400, "")

	a.Faults.Fail("SaveSettings", errors.New("planted failure"))
	stampIs("failed write", a.Post("/settings/text-check", url.Values{"check_mode": {"spell"}}), 500, "")
}

// [docs/specs/screen.md] SCENARIO: 3
func TestBusyRefusalAnswers409WithWaitLineAndWritesNothing(t *testing.T) {
	t.Parallel()
	busyCases := []struct {
		pattern  string
		uri      string
		form     url.Values
		sentence string
	}{
		{"/action", "/action", harness.Command("/guide   "), "the Action was not sent"},
		{"/action/check", "/action/check", harness.Command("/guide   "), "the Action was not sent"},
		{"/autoplay", "/autoplay", url.Values{"cycles": {"2"}}, "the Autoplay run did not start"},
		{"/swipe/new", "/swipe/new", url.Values{"message": {"999999"}}, "the Retry was not started"},
		{"/retrigger", "/retrigger", url.Values{"message": {"999999"}}, "the Retrigger was not started"},
		{"/events/trigger", "/events/trigger", url.Values{"message": {"1"}, "trigger": {"missing"}}, "the event was not started"},
		{"/history/{id}", "/history/999999", url.Values{"text": {"edited"}}, "the edit was not saved"},
		{"/history/delete", "/history/delete", url.Values{"message": {"999999"}}, "the Message was not deleted"},
		{"/message/{id}/swipe/{index}", "/message/1/swipe/99", nil, "the swipe was not switched"},
		{"/message/{id}/room", "/message/1/room", url.Values{"room_id": {"no_such_room"}}, "the Room was not changed"},
		{"/rewrite", "/rewrite", url.Values{"message": {"1"}, "request": {""}}, "the Draft was not started"},
		{"/rewrite/new-draft", "/rewrite/new-draft", url.Values{"message": {"1"}}, "the Draft was not started"},
		{"/rewrite/show", "/rewrite/show", url.Values{"message": {"1"}, "draft": {"999"}}, "the Draft was not shown"},
		{"/rewrite/use", "/rewrite/use", url.Values{"message": {"1"}, "draft": {"999"}}, "the Draft was not used"},
		{"/rewrite/remove", "/rewrite/remove", url.Values{"message": {"1"}, "request": {"999"}}, "the request was not removed"},
		{"/game/characters/save", "/game/characters/save", url.Values{"target_kind": {"character"}, "target_id": {"missing"}}, "the card changes were not saved"},
		{"/game/characters/reset", "/game/characters/reset", url.Values{"target_kind": {"character"}, "target_id": {"missing"}, "field": {"scenario"}}, "the field was not reset to the World's text"},
		{"/game/characters/card-change", "/game/characters/card-change", url.Values{"card_change_id": {"999999"}, "undone": {"true"}}, "the story card change was not updated"},
	}

	wantBusy := map[string]bool{}
	for _, r := range server.Routes(false) {
		if r.Scope == server.ScopeGameBound && r.Method == http.MethodPost && r.Pattern != "/status/reset-busy" && r.Pattern != "/reset" {
			wantBusy[r.Pattern] = true
		}
	}
	seenBusy := map[string]bool{}
	for _, tc := range busyCases {
		if !wantBusy[tc.pattern] {
			t.Fatalf("busyCases pattern %q is not a busy-blocked ScopeGameBound POST route", tc.pattern)
		}
		seenBusy[tc.pattern] = true
	}
	for pattern := range wantBusy {
		if !seenBusy[pattern] {
			t.Fatalf("busyCases omits ScopeGameBound POST route %q", pattern)
		}
	}

	idle := harness.New(t)
	for _, tc := range busyCases {
		if tc.uri == "/autoplay" {
			// Valid cycles succeed on idle and would launch a background run.
			continue
		}
		rec := idle.Post(tc.uri, tc.form)
		if rec.Code == 200 || strings.Contains(rec.Body.String(), "Still thinking...") {
			t.Fatalf("idle %s: %d %s", tc.uri, rec.Code, rec.Body)
		}
	}

	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look."})
	beforeStamp, _ := changesStamp(t, a)
	rowsBefore := len(a.Rows())
	for _, tc := range busyCases {
		rec := a.Post(tc.uri, tc.form)
		if rec.Code != 409 {
			t.Fatalf("busy %s = %d, want 409: %s", tc.uri, rec.Code, rec.Body)
		}
		if rec.Header().Get("X-Revision") != beforeStamp {
			t.Errorf("busy %s stamp = %q, want %q", tc.uri, rec.Header().Get("X-Revision"), beforeStamp)
		}
		if strings.Contains(rec.Body.String(), "<span") {
			t.Errorf("busy %s contains status markup: %s", tc.uri, rec.Body)
		}
		lines := errorLines(t, rec.Body.String())
		wantLine := "The Game is busy, so " + tc.sentence + "."
		if len(lines) != 2 || lines[0] != wantLine || lines[1] != "Still thinking..." {
			t.Errorf("busy %s lines = %q, want %q", tc.uri, lines, wantLine)
		}
		if afterStamp, _ := changesStamp(t, a); afterStamp != beforeStamp {
			t.Errorf("busy %s moved revision: %s -> %s", tc.uri, beforeStamp, afterStamp)
		}
		if len(a.Rows()) != rowsBefore {
			t.Errorf("busy %s mutated story: %d -> %d", tc.uri, rowsBefore, len(a.Rows()))
		}
	}
	release()
	a.Done()
	if len(a.Rows()) != rowsBefore+2 {
		t.Fatalf("expected held job Input+Narration only, got %d rows", len(a.Rows()))
	}

	pause := &jobsuite.AutoplayPause{}
	ap := harness.New(t, harness.WithAutoplayPause(pause))
	h := autoplayPauseBeforeFirst(t, ap, pause, ap.Game)
	apStamp, _ := changesStamp(t, ap)
	apRowsBefore := len(ap.Rows())
	apRec := ap.Post("/autoplay", url.Values{"cycles": {"1"}})
	if apRec.Code != 409 {
		autoplayEndPaused(t, ap, h)
		t.Fatalf("autoplay busy /autoplay = %d, want 409: %s", apRec.Code, apRec.Body)
	}
	if apRec.Header().Get("X-Revision") != apStamp {
		t.Errorf("autoplay busy /autoplay stamp = %q, want %q", apRec.Header().Get("X-Revision"), apStamp)
	}
	if strings.Contains(apRec.Body.String(), "<span") {
		t.Errorf("autoplay busy /autoplay contains status markup: %s", apRec.Body)
	}
	apLines := errorLines(t, apRec.Body.String())
	const wantAutoplayLine = "The Game is busy, so the Autoplay run did not start."
	if len(apLines) != 2 || apLines[0] != wantAutoplayLine || apLines[1] != "Still thinking..." {
		t.Errorf("autoplay busy /autoplay lines = %q, want %q", apLines, wantAutoplayLine)
	}
	if afterStamp, _ := changesStamp(t, ap); afterStamp != apStamp {
		t.Errorf("autoplay busy /autoplay moved revision: %s -> %s", apStamp, afterStamp)
	}
	if len(ap.Rows()) != apRowsBefore {
		t.Errorf("autoplay busy /autoplay mutated story: %d -> %d", apRowsBefore, len(ap.Rows()))
	}
	autoplayEndPaused(t, ap, h)
}

func assertStaleGameRefused(t *testing.T, a *harness.App, staleHeader string) {
	t.Helper()
	beforeStamp, _ := changesStamp(t, a)
	beforeRows := len(a.Rows())
	for _, route := range a.Handler.Routes {
		if route.Scope != server.ScopeGameBound {
			continue
		}
		var rec *httptest.ResponseRecorder
		if route.Method == http.MethodPost {
			rec = a.Post(route.Pattern, harness.Command("look"), "X-Chronicler-Game", staleHeader)
		} else {
			rec = a.Get(route.Pattern, "X-Chronicler-Game", staleHeader)
		}
		if rec.Code != 409 {
			t.Errorf("stale %s %s = %d, want 409: %s", route.Method, route.Pattern, rec.Code, rec.Body)
			continue
		}
		if rec.Header().Get("X-Revision") == "" {
			t.Errorf("stale %s %s missing X-Revision", route.Method, route.Pattern)
		}
		lines := errorLines(t, rec.Body.String())
		wantLine1 := "The Game is gone, so " + strings.ToLower(route.Words.Sentence()[:1]) + route.Words.Sentence()[1:]
		if len(lines) != 2 || lines[0] != wantLine1 || lines[1] != "The request named a Game that does not exist." {
			t.Errorf("stale %s %s lines = %q, want [%q ...]", route.Method, route.Pattern, lines, wantLine1)
		}
		if afterStamp, _ := changesStamp(t, a); afterStamp != beforeStamp {
			t.Errorf("stale %s %s moved revision: %s -> %s", route.Method, route.Pattern, beforeStamp, afterStamp)
		}
	}
	if len(a.Rows()) != beforeRows {
		t.Errorf("stale requests changed story rows: %d -> %d", beforeRows, len(a.Rows()))
	}
}

// [docs/specs/screen.md] SCENARIO: 4
func TestStaleGameHeaderRefusedOnEachGameBoundRoute(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	second, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = second
	if rec := a.Post("/games/"+first.String()+"/delete", nil); rec.Code != 200 {
		t.Fatalf("delete first = %d %s", rec.Code, rec.Body)
	}
	assertStaleGameRefused(t, a, first.String())
}

// [docs/specs/screen.md] SCENARIO: 5
func TestStaleStopDoesNotStopActiveGamesJob(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look around."})

	refused := a.Post("/status/reset-busy", nil, "X-Chronicler-Game", "99999")
	if refused.Code != 409 {
		t.Fatalf("stale stop = %d, want 409: %s", refused.Code, refused.Body)
	}
	release()
	a.Done()

	rows := a.Rows()
	if len(rows) != 3 || rows[2].Text != "You look around." {
		t.Fatalf("job should have finished with its Narration: %+v", rows)
	}
}

// [docs/specs/screen.md] SCENARIO: 6
func TestRequestWithoutHeaderOrWithActiveGameActsOnActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	second, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = second
	openingID := a.Rows()[0].ID

	if rec := a.Post(fmt.Sprintf("/history/%d", openingID), url.Values{"text": {"First edit."}}); rec.Code != 200 {
		t.Fatalf("without header: %d %s", rec.Code, rec.Body)
	}
	if got := a.Rows()[0].Text; got != "First edit." {
		t.Fatalf("opening text after headerless edit = %q", got)
	}

	if rec := a.Post(fmt.Sprintf("/history/%d", openingID), url.Values{"text": {"Second edit."}}, "X-Chronicler-Game", second.String()); rec.Code != 200 {
		t.Fatalf("with second header: %d %s", rec.Code, rec.Body)
	}
	if got := a.Rows()[0].Text; got != "Second edit." {
		t.Fatalf("opening text after second-header edit = %q", got)
	}

	firstMsgsBefore, err := a.Store.Story(context.Background(), first)
	if err != nil || len(firstMsgsBefore) != 1 {
		t.Fatalf("read first: %v %+v", err, firstMsgsBefore)
	}
	if rec := a.Post(fmt.Sprintf("/history/%d", firstMsgsBefore[0].ID), url.Values{"text": {"First tab edit."}}, "X-Chronicler-Game", first.String()); rec.Code != 200 {
		t.Fatalf("with first header: %d %s", rec.Code, rec.Body)
	}
	firstMsgs, err := a.Store.Story(context.Background(), first)
	if err != nil || len(firstMsgs) != 1 || firstMsgs[0].Swipes[0].Text != "First tab edit." {
		t.Fatalf("first Game should hold its own edit: %v %+v", err, firstMsgs)
	}
	if got := a.Rows()[0].Text; got != "Second edit." {
		t.Fatalf("second Game should stay untouched: %q", got)
	}

	third := a.StartGame("tower", "amy", nil)
	for _, path := range []string{"/games/" + first.String() + "/switch", "/games/" + first.String() + "/delete"} {
		if rec := a.Post(path, nil); rec.Code != 200 {
			t.Fatalf("POST %s = %d %s", path, rec.Code, rec.Body)
		}
	}
	for _, newest := range []ident.GameID{second, third} {
		a.Game = newest
		opening := fmt.Sprintf("/history/%d", a.Rows()[0].ID)
		if rec := a.Post(opening, url.Values{"text": {"Saved last."}}, "X-Chronicler-Game", newest.String()); rec.Code != 200 {
			t.Fatalf("save %s: %d %s", newest, rec.Code, rec.Body)
		}
		if rec := a.Post(opening, url.Values{"text": {"No name."}}); rec.Code != 200 {
			t.Fatalf("headerless edit of the Game saved last: %d %s", rec.Code, rec.Body)
		}
		if got := a.Rows()[0].Text; got != "No name." {
			t.Errorf("Game %s saved last holds %q", newest, got)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 7
func TestHeaderNamingNoGameRefusedAndScreenShowsGameNotFound(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	openingID := a.Rows()[0].ID
	before, _ := changesStamp(t, a)
	refused := a.Post(fmt.Sprintf("/history/%d", openingID), url.Values{"text": {"bad"}}, "X-Chronicler-Game", "not-a-game")
	if refused.Code != 409 {
		t.Fatalf("not-a-game = %d, want 409", refused.Code)
	}
	if after, _ := changesStamp(t, a); after != before {
		t.Fatalf("not-a-game moved revision: %s -> %s", before, after)
	}

	for _, read := range []*httptest.ResponseRecorder{
		a.Get("/screen?parts=header,story-log,games", "X-Chronicler-Game", "999999"),
		a.Get("/screen?parts=header,story-log,games&game=999999"),
	} {
		body := read.Body.String()
		if read.Code != 200 || read.Header().Get("X-Game") != "" || read.Header().Get("X-Game-Missing") != "1" {
			t.Fatalf("missing game screen = %d X-Game=%q X-Game-Missing=%q", read.Code, read.Header().Get("X-Game"), read.Header().Get("X-Game-Missing"))
		}
		if !strings.Contains(body, `<template data-part="header"><span class="game-title">Chronicler Engine</span><span class="game-name">Game not found</span></template>`) {
			t.Fatalf("missing Game not found in header: %s", body)
		}
		if !strings.Contains(body, `<template data-part="story-log"></template>`) {
			t.Fatalf("story-log not empty: %s", body)
		}
	}

	noGame := harness.New(t, harness.NoGame())
	if rec := noGame.Post("/history/delete", url.Values{"message": {"1"}}, "X-Chronicler-Game", "1"); rec.Code != 409 {
		t.Fatalf("no-active-game with header = %d, want 409", rec.Code)
	}
}

// [docs/specs/screen.md] SCENARIO: 17
func TestRefusalNamesWhatWasNotDone(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	first := a.Game
	second, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = second
	if rec := a.Post("/games/"+first.String()+"/delete", nil); rec.Code != 200 {
		t.Fatalf("delete first = %d %s", rec.Code, rec.Body)
	}
	assertStaleGameRefused(t, a, first.String())

	release := a.Held("look", mock.Reply{Text: "You look."})
	for _, tc := range []struct {
		uri      string
		form     url.Values
		sentence string
	}{
		{"/action", harness.Command("again"), "the Action was not sent"},
		{"/action/check", harness.Command("again"), "the Action was not sent"},
		{"/autoplay", url.Values{"cycles": {"2"}}, "the Autoplay run did not start"},
		{"/swipe/new", url.Values{"message": {"1"}}, "the Retry was not started"},
		{"/retrigger", url.Values{"message": {"1"}}, "the Retrigger was not started"},
		{"/events/trigger", url.Values{"message": {"1"}, "trigger": {"missing"}}, "the event was not started"},
		{"/history/1", url.Values{"text": {"x"}}, "the edit was not saved"},
		{"/history/delete", url.Values{"message": {"1"}}, "the Message was not deleted"},
		{"/message/1/swipe/0", nil, "the swipe was not switched"},
		{"/message/1/room", url.Values{"room_id": {"roof"}}, "the Room was not changed"},
		{"/rewrite", url.Values{"message": {"1"}, "request": {"shorter"}}, "the Draft was not started"},
		{"/rewrite/new-draft", url.Values{"message": {"1"}}, "the Draft was not started"},
		{"/rewrite/show", url.Values{"message": {"1"}, "draft": {"1"}}, "the Draft was not shown"},
		{"/rewrite/use", url.Values{"message": {"1"}, "draft": {"1"}}, "the Draft was not used"},
		{"/rewrite/remove", url.Values{"message": {"1"}, "request": {"1"}}, "the request was not removed"},
	} {
		rec := a.Post(tc.uri, tc.form)
		lines := errorLines(t, rec.Body.String())
		wantLine := "The Game is busy, so " + tc.sentence + "."
		if rec.Code != 409 || len(lines) != 2 || lines[0] != wantLine || lines[1] != "Still thinking..." {
			t.Errorf("busy %s: %d %q", tc.uri, rec.Code, lines)
		}
	}
	release()
	a.Done()
}

// [docs/specs/screen.md] SCENARIO: 20
func TestEachRowOfWordsTableWordsItsRoute(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	checked := 0
	for _, r := range a.Handler.Routes {
		if r.Words.Noun == "" {
			continue
		}
		checked++
		wrongMethod := http.MethodGet
		if r.Method == http.MethodGet {
			wrongMethod = http.MethodPost
		}
		req := httptest.NewRequest(wrongMethod, r.Pattern, nil)
		rec := a.Do(req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d, want 405", wrongMethod, r.Pattern, rec.Code)
			continue
		}
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 1 || lines[0] != r.Words.Sentence() {
			t.Errorf("%s %s body = %q, want [%q]", wrongMethod, r.Pattern, lines, r.Words.Sentence())
		}
	}
	if checked != 120 {
		t.Fatalf("expected 120 words-table routes, checked %d", checked)
	}
}

// [docs/specs/screen.md] SCENARIO: 21
func TestSecondLineOfFailedAnswerHoldsOnlyEngineText(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	cause := errors.New("planted failure")
	for _, tc := range []struct {
		fault  string
		record failure.Record
	}{
		{"Worlds", failure.RecordWorld},
		{"Personas", failure.RecordPersona},
		{"Presets", failure.RecordPreset},
	} {
		a.Faults.Fail(tc.fault, cause)
		rec := a.Get("/fragment/games/new")
		a.Faults.Heal(tc.fault)
		if rec.Code != 500 || rec.Header().Get("HX-Reswap") != "" {
			t.Fatalf("%s fault: %d HX-Reswap=%q", tc.fault, rec.Code, rec.Header().Get("HX-Reswap"))
		}
		wantLine := (&ports.ReadError{Record: tc.record, Err: cause}).Error()
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 2 || lines[0] != "The form was not opened." || lines[1] != wantLine {
			t.Errorf("%s fault lines = %q, want second line %q", tc.fault, lines, wantLine)
		}
	}

	if rec := a.Post("/connections/add", url.Values{"conn_name": {"Spare"}, "conn_provider": {"mock"}, "conn_model": {"m"}}); rec.Code != 200 {
		t.Fatalf("seed spare conn: %d %s", rec.Code, rec.Body)
	}
	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var spareID string
	for _, c := range cfg.Connections {
		if c.Name == "Spare" {
			spareID = string(c.ID)
		}
	}
	if spareID == "" {
		t.Fatal("spare connection missing")
	}

	a.Faults.Fail("SaveSettings", cause)
	textCheckErr := a.Post("/settings/text-check", url.Values{"check_mode": {"spell"}})
	a.Faults.Heal("SaveSettings")
	if textCheckErr.Code != 500 || textCheckErr.Header().Get("HX-Reswap") != "" {
		t.Fatalf("text-check fault: %d HX-Reswap=%q", textCheckErr.Code, textCheckErr.Header().Get("HX-Reswap"))
	}
	if lines := errorLines(t, textCheckErr.Body.String()); len(lines) != 2 || lines[0] != "The text-check setting was not saved." || lines[1] != cause.Error() {
		t.Fatalf("text-check fault lines = %q", lines)
	}

	a.Faults.Fail("DeleteConnection", cause)
	delErr := a.Post("/connections/"+spareID+"/delete", nil)
	a.Faults.Heal("DeleteConnection")
	if delErr.Code != 500 || delErr.Header().Get("HX-Reswap") != "" {
		t.Fatalf("delete conn fault: %d HX-Reswap=%q", delErr.Code, delErr.Header().Get("HX-Reswap"))
	}
	if lines := errorLines(t, delErr.Body.String()); len(lines) != 2 || lines[0] != `The Connection "Spare" was not deleted.` || lines[1] != cause.Error() {
		t.Fatalf("delete conn fault lines = %q", lines)
	}

	a.Faults.Fail("LLMMessage", cause)
	llmErr := a.Get("/fragment/llm-messages/1")
	a.Faults.Heal("LLMMessage")
	if llmErr.Code != 500 || llmErr.Header().Get("HX-Reswap") != "" {
		t.Fatalf("llm-message fault: %d HX-Reswap=%q", llmErr.Code, llmErr.Header().Get("HX-Reswap"))
	}
	if lines := errorLines(t, llmErr.Body.String()); len(lines) != 2 || lines[0] != "The form was not opened." || lines[1] != cause.Error() {
		t.Fatalf("llm-message fault lines = %q", lines)
	}
}

// [docs/specs/screen.md] SCENARIO: 23
func TestFormPostWithNoContentTypeAnswers415WithRouteWords(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rowsBefore := len(a.Rows())
	gamesBefore := len(a.GameNames())

	for _, tc := range []struct {
		uri      string
		sentence string
	}{
		{"/history/delete", "The Message was not deleted."},
		{"/swipe/new", "The Retry was not started."},
		{"/history/1", "The edit was not saved."},
		{"/action", "The Action was not sent."},
		{"/games", "The Game was not started."},
	} {
		req := httptest.NewRequest(http.MethodPost, tc.uri, strings.NewReader("command=look"))
		rec := a.Do(req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("POST %s without Content-Type = %d, want 415", tc.uri, rec.Code)
		}
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 2 || lines[0] != tc.sentence || !strings.Contains(lines[1], "Content-Type") {
			t.Errorf("POST %s lines = %q", tc.uri, lines)
		}
	}
	if len(a.Rows()) != rowsBefore || len(a.GameNames()) != gamesBefore {
		t.Fatalf("415 requests wrote data: rows %d->%d games %d->%d", rowsBefore, len(a.Rows()), gamesBefore, len(a.GameNames()))
	}
}

// [docs/specs/screen.md] SCENARIO: 24
func TestLongNonNumericHistoryIDRejectionNamesWholeID(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	longID := strings.Repeat("x", 2000)
	rec := a.Post("/history/"+longID, url.Values{"text": {"edited"}})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /history/<2000> = %d, want 400: %s", rec.Code, rec.Body)
	}
	lines := errorLines(t, rec.Body.String())
	if len(lines) != 2 || lines[0] != "The edit was not saved." || !strings.Contains(lines[1], longID) {
		t.Fatalf("lines = %q (len line2 = %d)", lines, len(lines[len(lines)-1]))
	}
}

// [docs/specs/screen.md] SCENARIO: 27
func TestWithNoActiveGameEveryGameBoundRouteAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	for _, r := range a.Handler.Routes {
		if r.Scope != server.ScopeGameBound {
			continue
		}
		var rec *httptest.ResponseRecorder
		if r.Method == http.MethodPost {
			rec = a.Post(r.Pattern, harness.Command("look"))
			if rec.Header().Get("X-Revision") == "" {
				t.Errorf("POST %s missing X-Revision", r.Pattern)
			}
		} else {
			rec = a.Get(r.Pattern)
		}
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "No active game") {
			t.Errorf("%s %s = %d %q", r.Method, r.Pattern, rec.Code, rec.Body)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 25
func TestAFormTestFromAnotherSiteIsRefusedAndCallsNoProvider(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	form := url.Values{
		"conn_name":     {"Probe"},
		"conn_provider": {"mock"},
		"conn_model":    {"mock-model"},
	}

	for _, tc := range []struct {
		name  string
		key   string
		value string
	}{
		{"another site origin", "Origin", "https://evil.example"},
		{"another port of same host", "Origin", "http://example.com:8080"},
		{"null origin", "Origin", "null"},
		{"cross-site fetch", "Sec-Fetch-Site", "cross-site"},
		{"same-site fetch", "Sec-Fetch-Site", "same-site"},
	} {
		rec := a.Post("/connections/test", form, tc.key, tc.value)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d, want 403: %s", tc.name, rec.Code, rec.Body)
		}
		if got := rec.Header().Get("X-Revision"); !stampRe.MatchString(got) {
			t.Errorf("%s: missing/invalid X-Revision %q", tc.name, got)
		}
	}
	if len(a.Model.Requests()) != 0 {
		t.Fatalf("cross-site tests called provider %d times", len(a.Model.Requests()))
	}

	for _, headers := range [][]string{
		{"Origin", "http://example.com"},
		{"Origin", "https://example.com"},
		{"Sec-Fetch-Site", "none"},
		nil,
	} {
		rec := a.Post("/connections/test", form, headers...)
		if rec.Code != http.StatusOK {
			t.Errorf("allowed headers %v: status = %d: %s", headers, rec.Code, rec.Body)
		}
	}
	if len(a.Model.Requests()) != 4 {
		t.Fatalf("provider ran %d tests, want 4", len(a.Model.Requests()))
	}

	rowsBefore := len(a.Rows())
	before, _ := changesStamp(t, a)
	assertEveryPostRefusedFromAnotherSite(t, a, "X-Chronicler-Game", "999999")
	if after, _ := changesStamp(t, a); after != before || len(a.Rows()) != rowsBefore {
		t.Fatalf("refused requests wrote: stamp %s -> %s, rows %d -> %d", before, after, rowsBefore, len(a.Rows()))
	}
	assertEveryPostRefusedFromAnotherSite(t, harness.New(t, harness.NoGame()))
}

func assertEveryPostRefusedFromAnotherSite(t *testing.T, a *harness.App, headers ...string) {
	t.Helper()
	before, _ := changesStamp(t, a)
	for _, r := range a.Handler.Routes {
		if r.Method != http.MethodPost {
			continue
		}
		rec := a.Post(r.Pattern, harness.Command("look"), append([]string{"Origin", "https://evil.example"}, headers...)...)
		if rec.Code != http.StatusForbidden {
			t.Errorf("POST %s from another site = %d, want 403: %s", r.Pattern, rec.Code, rec.Body)
		}
		if after, _ := changesStamp(t, a); after != before {
			t.Errorf("POST %s from another site moved the revision: %s -> %s", r.Pattern, before, after)
		}
	}
}

// [docs/specs/screen.md] SCENARIO: 16
func TestEachKindOfFailedRequestAnswersItsStatusAndOneBody(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	assertOneError := func(label string, rec *httptest.ResponseRecorder, wantStatus int) string {
		t.Helper()
		if rec.Code != wantStatus {
			t.Fatalf("%s: status = %d, want %d: %s", label, rec.Code, wantStatus, rec.Body)
		}
		if rec.Header().Get("HX-Reswap") != "" {
			t.Fatalf("%s: unexpected HX-Reswap %q", label, rec.Header().Get("HX-Reswap"))
		}
		lines := errorLines(t, rec.Body.String())
		if strings.HasPrefix(lines[0], "Error: ") {
			t.Fatalf("%s: error prefix leaked: %q", label, lines[0])
		}
		return strings.Join(lines, "\n")
	}

	for _, tc := range []struct {
		uri  string
		form url.Values
	}{
		{"/history/999999", url.Values{"text": {"Changed."}}},
		{"/connections/no-such/edit", url.Values{"conn_name": {"Typed"}, "conn_provider": {"mock"}, "conn_model": {"m"}}},
		{"/connections/no-such/delete", nil},
		{"/prompt-presets/no-such", url.Values{"name": {"Typed"}}},
		{"/prompt-presets/no-such/delete", nil},
	} {
		assertOneError("POST "+tc.uri, a.Post(tc.uri, tc.form), http.StatusBadRequest)
	}

	for _, uri := range []string{
		"/fragment/connections/no-such/edit",
		"/fragment/prompt-presets/no-such/edit",
		"/fragment/prompt-presets/no-such/view",
		"/fragment/llm-messages/999999",
	} {
		rec := a.Get(uri)
		if strings.Contains(rec.Body.String(), "<form") {
			t.Fatalf("GET %s rendered a form on 404: %s", uri, rec.Body)
		}
		assertOneError("GET "+uri, rec, http.StatusNotFound)
	}

	a.Faults.Fail("SaveSettings", errors.New("settings save failure"))
	rec := a.Post("/connections/add", url.Values{"conn_name": {"Fail"}, "conn_provider": {"mock"}, "conn_model": {"m"}})
	a.Faults.Heal("SaveSettings")
	text := assertOneError("POST /connections/add 500", rec, http.StatusInternalServerError)
	if !strings.Contains(text, "settings save failure") {
		t.Fatalf("500 body missing cause: %q", text)
	}
}

// [docs/specs/screen.md] SCENARIO: 18
func TestFirstLineOfFailedAnswerSaysWhatWasNotDone(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, tc := range []struct {
		method string
		uri    string
		form   url.Values
		status int
		line1  string
	}{
		{"POST", "/history/999999", url.Values{"text": {"Changed."}}, 400, "The edit was not saved: Message not found."},
		{"POST", "/connections/no-such/edit", url.Values{"conn_name": {"Typed"}, "conn_provider": {"mock"}, "conn_model": {"m"}}, 400, `The Connection "Typed" was not saved: Connection not found.`},
		{"POST", "/connections/no-such/delete", nil, 400, "The Connection was not deleted: Connection not found."},
		{"POST", "/prompt-presets/no-such", url.Values{"name": {"Typed"}}, 400, `The preset "Typed" was not saved: Preset not found.`},
		{"POST", "/prompt-presets/no-such/delete", nil, 400, "The preset was not deleted: Preset not found."},
		{"GET", "/fragment/connections/no-such/edit", nil, 404, "The form was not opened: Connection not found."},
		{"GET", "/fragment/prompt-presets/no-such/edit", nil, 404, "The form was not opened: Preset not found."},
		{"GET", "/fragment/prompt-presets/no-such/view", nil, 404, "The form was not opened: Preset not found."},
		{"GET", "/fragment/llm-messages/999999", nil, 404, "The form was not opened: LLM message not found."},
	} {
		var rec *httptest.ResponseRecorder
		if tc.method == "POST" {
			rec = a.Post(tc.uri, tc.form)
		} else {
			rec = a.Get(tc.uri)
		}
		if rec.Code != tc.status {
			t.Fatalf("%s %s = %d, want %d: %s", tc.method, tc.uri, rec.Code, tc.status, rec.Body)
		}
		lines := errorLines(t, rec.Body.String())
		if len(lines) != 1 || lines[0] != tc.line1 {
			t.Errorf("%s %s lines = %q, want [%q]", tc.method, tc.uri, lines, tc.line1)
		}
	}

	if rec := a.Post("/connections/add", url.Values{"conn_name": {"Stored Conn"}, "conn_provider": {"mock"}, "conn_model": {"m"}}); rec.Code != 200 {
		t.Fatalf("seed Stored Conn: %d %s", rec.Code, rec.Body)
	}
	cfg, err := a.Settings.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var storedID string
	for _, c := range cfg.Connections {
		if c.Name == "Stored Conn" {
			storedID = string(c.ID)
		}
	}
	if storedID == "" {
		t.Fatal("Stored Conn missing")
	}

	a.Faults.Fail("SaveSettings", errors.New("settings write failure"))
	for _, uri := range []string{"/connections/add", "/connections/" + storedID + "/edit"} {
		rec := a.Post(uri, url.Values{"conn_name": {"Fail <b>"}, "conn_provider": {"mock"}, "conn_model": {"m"}})
		a.Faults.Heal("SaveSettings")
		if rec.Code != 500 {
			t.Fatalf("POST %s = %d, want 500: %s", uri, rec.Code, rec.Body)
		}
		raw := rec.Body.String()
		if !strings.Contains(raw, "Fail &lt;b&gt;") || strings.Contains(raw, "Fail <b>") || strings.Contains(raw, "Stored Conn") {
			t.Fatalf("POST %s failed escaping or leaked stored name: %s", uri, raw)
		}
		a.Faults.Fail("SaveSettings", errors.New("settings write failure"))
	}
	a.Faults.Heal("SaveSettings")
}

// [docs/specs/screen.md] SCENARIO: 26
func TestLastMessageRoutesRefuseOlderAndDeletedMessage(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Earlier narration."},
		mock.Reply{Text: "Earlier draft."},
		mock.Reply{Text: "Current narration."},
		mock.Reply{Text: "Deleted narration."},
	)
	a.Run("first step")
	earlier := a.Last()
	if rec := a.Post("/rewrite", url.Values{"message": {fmt.Sprint(earlier.ID)}, "request": {"Shorter"}}); rec.Code != 200 {
		t.Fatalf("seed draft = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	chatsBefore, err := a.Store.RewriteChats(context.Background(), a.Game)
	if err != nil || len(chatsBefore[earlier.ID].Requests) != 1 || len(chatsBefore[earlier.ID].Requests[0].Drafts) != 1 {
		t.Fatalf("seed draft missing: %v %+v", err, chatsBefore)
	}
	draftID := chatsBefore[earlier.ID].Requests[0].Drafts[0].ID

	a.Run("second step")
	a.Run("third step")
	deleted := a.Last()
	if rec := a.Post("/history/delete", msgForm(deleted.ID)); rec.Code != 200 {
		t.Fatalf("delete newest = %d %s", rec.Code, rec.Body)
	}
	rowsBefore := a.Rows()
	for _, target := range []struct {
		label string
		id    any
	}{
		{"earlier", earlier.ID},
		{"deleted", deleted.ID},
	} {
		msgStr := fmt.Sprint(target.id)
		for _, tc := range []struct {
			uri   string
			form  url.Values
			words string
		}{
			{"/history/delete", url.Values{"message": {msgStr}}, "the Message was not deleted"},
			{"/swipe/new", url.Values{"message": {msgStr}}, "the Retry was not started"},
			{"/retrigger", url.Values{"message": {msgStr}}, "the Retrigger was not started"},
			{"/events/trigger", url.Values{"message": {msgStr}, "trigger": {"missing"}}, "the event was not started"},
			{fmt.Sprintf("/message/%s/swipe/0", msgStr), nil, "the swipe was not switched"},
			{fmt.Sprintf("/message/%s/room", msgStr), url.Values{"room_id": {"roof"}}, "the Room was not changed"},
			{"/rewrite", url.Values{"message": {msgStr}, "request": {"Darker"}}, "the Draft was not started"},
			{"/rewrite/new-draft", url.Values{"message": {msgStr}}, "the Draft was not started"},
			{"/rewrite/show", url.Values{"message": {msgStr}, "draft": {fmt.Sprint(draftID)}}, "the Draft was not shown"},
			{"/rewrite/use", url.Values{"message": {msgStr}, "draft": {fmt.Sprint(draftID)}}, "the Draft was not used"},
			{"/rewrite/remove", url.Values{"message": {msgStr}, "request": {"1"}}, "the request was not removed"},
		} {
			rec := a.Post(tc.uri, tc.form)
			if rec.Code != http.StatusConflict {
				t.Errorf("%s %s = %d, want 409: %s", target.label, tc.uri, rec.Code, rec.Body)
				continue
			}
			lines := errorLines(t, rec.Body.String())
			want1 := "The last Message changed, so " + tc.words + "."
			const want2 = "The page showed a Message that is no longer the last one."
			if len(lines) != 2 || lines[0] != want1 || lines[1] != want2 {
				t.Errorf("%s %s lines = %q, want [%q %q]", target.label, tc.uri, lines, want1, want2)
			}
		}
	}
	rowsAfter := a.Rows()
	if len(rowsAfter) != len(rowsBefore) {
		t.Fatalf("story rows changed: %d -> %d", len(rowsBefore), len(rowsAfter))
	}
	chatsAfter, err := a.Store.RewriteChats(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if len(chatsAfter[earlier.ID].Requests) != 1 || len(chatsAfter[earlier.ID].Requests[0].Drafts) != 1 {
		t.Fatalf("rewrite chat changed: %+v", chatsAfter[earlier.ID])
	}
}
