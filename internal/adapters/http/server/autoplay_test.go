package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

func revisionOf(t *testing.T, a *harness.App) uint64 {
	t.Helper()
	rec := a.Get("/changes")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /changes = %d: %s", rec.Code, rec.Body)
	}
	var out struct {
		Revision uint64 `json:"revision"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Revision
}

func TestAutoplayHTTPValidationAndRefusals(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, raw := range []string{"0", "101", "-1", "many", "1.5"} {
		rec := a.Post("/autoplay", url.Values{"cycles": {raw}})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("cycles=%q: status = %d, want 400: %s", raw, rec.Code, rec.Body)
		}
		if a.Get("/debug/is_busy").Body.String() != "false" {
			t.Errorf("cycles=%q left Game busy", raw)
		}
	}

	if rec := a.Get("/autoplay"); rec.Code != http.StatusMethodNotAllowed ||
		!strings.Contains(rec.Body.String(), "The Autoplay run did not start.") {
		t.Errorf("GET /autoplay = %d %q, want 405", rec.Code, rec.Body.String())
	}

	noCT := httptest.NewRequest(http.MethodPost, "/autoplay", strings.NewReader("cycles=2"))
	noCTRec := a.Do(noCT)
	if noCTRec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("missing Content-Type = %d, want 415: %s", noCTRec.Code, noCTRec.Body.String())
	}

	// Default budget (omitted cycles) starts with 10 and is refused while busy.
	release := a.Held("look", mock.Reply{Text: "You look."})
	if rec := a.Post("/autoplay", url.Values{"cycles": {"many"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("busy cycles=many = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if rec := a.Post("/autoplay", url.Values{"cycles": {"0"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("busy cycles=0 = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	busy := a.Post("/autoplay", url.Values{})
	if busy.Code != http.StatusConflict ||
		!strings.Contains(busy.Body.String(), "The Game is busy, so the Autoplay run did not start.") ||
		!strings.Contains(busy.Body.String(), "Still thinking...") {
		t.Errorf("busy POST /autoplay = %d %q", busy.Code, busy.Body.String())
	}
	release()
	a.Done()

	// Gone X-Chronicler-Game refusal, while naming another existing Game acts on that Game.
	first := a.Game
	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	stale := a.Post("/autoplay", url.Values{"cycles": {"2"}}, "X-Chronicler-Game", "999")
	if stale.Code != http.StatusConflict || !strings.Contains(stale.Body.String(), "The Game is gone, so the Autoplay run did not start.") {
		t.Errorf("stale POST /autoplay = %d %q", stale.Code, stale.Body.String())
	}
	onFirst := a.Post("/autoplay", url.Values{"cycles": {"2"}}, "X-Chronicler-Game", first.String())
	if onFirst.Code != http.StatusOK {
		t.Errorf("POST /autoplay naming first Game = %d %q", onFirst.Code, onFirst.Body.String())
	}
	a.Done()

	noGame := harness.New(t, harness.NoGame())
	if rec := noGame.Post("/autoplay", url.Values{"cycles": {"2"}}); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "No active game") {
		t.Errorf("no-active-game POST /autoplay = %d %q", rec.Code, rec.Body.String())
	}
}

func TestAutoplayPausedBetweenJobsWiresStatusDebugGamesSettingsAndChanges(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	gid := a.Game

	// Hold before Job 1 to verify start revision bump before any message is written.
	revBeforeStart := revisionOf(t, a)
	h1 := pause.Hold(gid)
	defer h1.Release()
	startRec := a.Post("/autoplay", url.Values{"cycles": {"2"}})
	if startRec.Code != http.StatusOK || startRec.Body.Len() != 0 {
		t.Fatalf("POST /autoplay = %d %q, want 200 empty body", startRec.Code, startRec.Body.String())
	}
	h1.WaitPaused()
	revStarted := revisionOf(t, a)
	if revStarted <= revBeforeStart {
		t.Fatalf("revision did not rise on Autoplay start: %d -> %d", revBeforeStart, revStarted)
	}

	// Hold between Job 1 and Job 2.
	h2 := pause.Hold(gid)
	defer h2.Release()
	a.Model.Queue("narration", mock.Reply{Text: "I inspect the door."})
	h1.Release()
	h2.WaitPaused()

	statusBody := a.Status()
	if !strings.Contains(statusBody, `data-status="autoplay"`) || !strings.Contains(statusBody, "Autoplay: cycle 1/2") {
		t.Errorf("unexpected status between Jobs: %s", statusBody)
	}
	if got := a.Get("/debug/is_busy").Body.String(); got != "true" {
		t.Errorf("GET /debug/is_busy = %q, want true", got)
	}
	dbgRec := a.Get("/debug/state")
	if dbgRec.Code != http.StatusOK {
		t.Fatalf("GET /debug/state = %d: %s", dbgRec.Code, dbgRec.Body.String())
	}
	var dbg struct {
		GenerationStatus string  `json:"generation_status"`
		Step             *string `json:"step"`
	}
	if err := json.Unmarshal(dbgRec.Body.Bytes(), &dbg); err != nil {
		t.Fatal(err)
	}
	if dbg.GenerationStatus != "Busy" || dbg.Step != nil {
		t.Errorf("GET /debug/state = %+v, want Busy with nil step", dbg)
	}

	gamesBody := a.Screen("games")
	if !strings.Contains(gamesBody, "run-badge") || !strings.Contains(gamesBody, "data-run-held") {
		t.Errorf("games part missing run badge/data-run-held: %s", gamesBody)
	}
	settingsForm := a.Get("/fragment/games/" + a.Game.String() + "/settings").Body.String()
	if !strings.Contains(settingsForm, `game-settings-held"`) || strings.Contains(settingsForm, `game-settings-held" hidden`) ||
		!strings.Contains(settingsForm, `type="submit" class="btn-primary" disabled`) {
		t.Errorf("settings form did not disable Save with visible reason: %s", settingsForm)
	}

	// Blank Display name and invalid mode/preset Save both return 409 "Still thinking..." while held.
	blankSave := a.Post("/games/"+a.Game.String()+"/settings", url.Values{"display_name": {""}})
	if blankSave.Code != http.StatusConflict || !strings.Contains(blankSave.Body.String(), "Still thinking...") {
		t.Errorf("blank Save while held = %d %q, want 409", blankSave.Code, blankSave.Body.String())
	}
	badPresetSave := a.Post("/games/"+a.Game.String()+"/settings", url.Values{
		"display_name":          {"Renamed"},
		"narrator_mode":         {"interactive_fiction"},
		"narrative_perspective": {"second"},
		"narrative_tense":       {"past"},
		"system_preset_id":      {"novel_only_missing"},
		"quantifier_preset_id":  {"quantifier_default"},
		"impersonate_preset_id": {"impersonate_default"},
		"options_preset_id":     {"options_default"},
	})
	if badPresetSave.Code != http.StatusConflict || !strings.Contains(badPresetSave.Body.String(), "Still thinking...") {
		t.Errorf("bad preset Save while held = %d %q, want 409", badPresetSave.Code, badPresetSave.Body.String())
	}

	// Stop between Jobs frees the Game and raises revision.
	stopRec := a.Post("/status/reset-busy", url.Values{})
	if stopRec.Code != http.StatusOK || stopRec.Body.String() != "reset" {
		t.Fatalf("POST /status/reset-busy = %d %q, want 200 reset", stopRec.Code, stopRec.Body.String())
	}
	if revAfterStop := revisionOf(t, a); revAfterStop <= revStarted {
		t.Errorf("revision did not rise on Stop: %d -> %d", revStarted, revAfterStop)
	}
	h2.Release()
	a.Done()
	if rows := a.Rows(); len(rows) != 2 {
		t.Errorf("story rows after stop between Jobs = %d, want 2 (opening + Impersonate Input)", len(rows))
	}
	if !strings.Contains(a.Status(), `data-status="idle"`) {
		t.Errorf("status after Stop = %s, want idle", a.Status())
	}
}
