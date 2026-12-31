package scenarios_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

// [docs/specs/changes.md] SCENARIO: 1
func TestChangesAnswersTheServerIdAndTheRevision(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	rec := a.Get("/changes")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &fields); err != nil {
		t.Fatal(err)
	}
	var server string
	var revision uint32
	if len(fields) != 2 || json.Unmarshal(fields["server"], &server) != nil || server == "" || json.Unmarshal(fields["revision"], &revision) != nil {
		t.Fatalf("%s", rec.Body)
	}
}

// [docs/specs/changes.md] SCENARIO: 2
func TestTwoServersHaveTwoIds(t *testing.T) {
	t.Parallel()
	one, two := harness.New(t, harness.NoGame()), harness.New(t, harness.NoGame())
	if serverOf(one.Ledger) == serverOf(two.Ledger) {
		t.Fatal("two servers share an id")
	}
	first := one.Get("/changes").Body.String()
	one.Ledger.BumpData()
	second := one.Get("/changes").Body.String()
	var a, b struct{ Server string }
	if err := json.Unmarshal([]byte(first), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(second), &b); err != nil {
		t.Fatal(err)
	}
	if a.Server != b.Server {
		t.Fatal("the id of one server changed")
	}
}

// [docs/specs/changes.md] SCENARIO: 3
func TestReadsLeaveTheRevision(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	before := a.Ledger.Stamp()
	for _, path := range []string{
		"/changes", "/screen?parts=header", "/screen?parts=failure-banner", "/screen?parts=story-log",
		"/screen?parts=visual-sidebar", "/screen?parts=options-dock", "/screen?parts=status-display",
		"/screen?parts=settings", "/screen?parts=llm-messages",
		"/screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls",
		"/debug/is_busy", "/debug/state", "/debug/backend", "/",
	} {
		if rec := a.Get(path); rec.Code != 200 {
			t.Errorf("%s: %d", path, rec.Code)
		}
		if a.Ledger.Stamp() != before {
			t.Fatalf("%s moved the revision", path)
		}
	}
}

func revisionOf(t *testing.T, a *harness.App) uint32 {
	t.Helper()
	var answer struct{ Revision uint32 }
	if err := json.Unmarshal(a.Get("/changes").Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	return answer.Revision
}

// [docs/specs/changes.md] SCENARIO: 7
func TestAJobRaisesTheRevisionWhenItStartsAndAgainWhenItEnds(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	start := revisionOf(t, a)
	release := a.Held("look", mock.Reply{Text: "You look."})
	atCall := revisionOf(t, a)
	if atCall <= start {
		t.Fatalf("the revision did not rise when the Job started: %d then %d", start, atCall)
	}
	release()
	a.Done()
	if end := revisionOf(t, a); end <= atCall {
		t.Fatalf("the revision did not rise when the Job ended: %d then %d", atCall, end)
	}
}

// [docs/specs/changes.md] SCENARIO: 8
func TestAJobOfAGameThatIsNotActiveStillRaisesTheRevision(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	release := a.Held("look", mock.Reply{Text: "You look."})
	second, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	if active, _, _ := a.Games.Initial(context.Background()); active != second {
		t.Fatal("the second Game is not active")
	}
	created := revisionOf(t, a)
	release()
	a.Done()
	if end := revisionOf(t, a); end <= created {
		t.Fatalf("the end of the Job of the first Game left the revision at %d", end)
	}
}

type saveRequest struct {
	path string
	form url.Values
}

// The saves that the tables of changes.md name, in an App of newFullApp.
func savesOf(t *testing.T, a fullApp) map[string]saveRequest {
	t.Helper()
	settingsOf := func(id ident.GameID) url.Values {
		g, err := a.Store.Game(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		g.DisplayName = "Renamed Realm"
		return settingsFormValues(g)
	}
	return map[string]saveRequest{
		"create a Game":          {"/games", harness.CreateForm(t, a.App, "tower", "amy")},
		"settings, active Game":  {fmt.Sprintf("/games/%d/settings", a.Game), settingsOf(a.Game)},
		"settings, second Game":  {fmt.Sprintf("/games/%d/settings", a.second), settingsOf(a.second)},
		"switch the Game":        {fmt.Sprintf("/games/%d/switch", a.second), nil},
		"delete a Game":          {fmt.Sprintf("/games/%d/delete", a.second), nil},
		"reset":                  {"/reset", nil},
		"add a Connection":       {"/connections/add", url.Values{"conn_name": {"Probe"}, "conn_provider": {"mock"}, "conn_model": {"m2"}}},
		"text check":             {"/settings/text-check", url.Values{"check_mode": {"spell"}}},
		"create a Prompt Preset": {"/prompt-presets", url.Values{"name": {"Probe Preset"}, "preset_type": {"system"}}},
		"Mode default":           {fmt.Sprintf("/prompt-presets/%s/mode-default?mode=novel", a.preset), nil},
		"create a World":         {"/worlds", worldFormValues("probe", "Probe")},
		"save a World":           {"/worlds/spare", worldFormValues("spare", "Renamed")},
		"delete a World":         {"/worlds/spare/delete", nil},
		"edit a Message":         {fmt.Sprintf("/history/%d", a.Last().ID), url.Values{"text": {"new text"}}},
	}
}

// [docs/specs/changes.md] SCENARIO: 4
func TestACommittedSaveRaisesTheRevision(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"create a Game", "settings, second Game", "switch the Game", "delete a Game", "reset", "add a Connection", "text check",
		"create a Prompt Preset", "Mode default", "save a World", "delete a World", "edit a Message",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newFullApp(t)
			save := savesOf(t, a)[name]
			before := revisionOf(t, a.App)
			if rec := a.Post(save.path, save.form); rec.Code != 200 {
				t.Fatalf("%s = %d %s", save.path, rec.Code, rec.Body)
			}
			if after := revisionOf(t, a.App); after <= before {
				t.Fatalf("the revision after the save is %d, before it %d", after, before)
			}
		})
	}
}

// [docs/specs/changes.md] SCENARIO: 5
func TestAFailedSaveLeavesTheRevision(t *testing.T) {
	t.Parallel()
	for name, method := range map[string]string{
		"settings, active Game":  "UpdateGameSettings",
		"text check":             "SaveSettings",
		"create a Prompt Preset": "SavePreset",
		"Mode default":           "SetModeDefault",
		"create a World":         "CreateWorld",
		"delete a World":         "DeleteWorld",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newFullApp(t)
			save := savesOf(t, a)[name]
			before := revisionOf(t, a.App)
			a.Faults.Fail(method, errors.New("planted write failure"))
			rec := a.Post(save.path, save.form)
			if rec.Code != 500 || !strings.Contains(rec.Body.String(), "planted write failure") {
				t.Fatalf("%s = %d, want 500 with the cause: %s", save.path, rec.Code, rec.Body)
			}
			if after := revisionOf(t, a.App); after != before {
				t.Fatalf("the failed save moved the revision: %d -> %d", before, after)
			}
		})
	}
}

// [docs/specs/changes.md] SCENARIO: 6
func TestAChangeOfTheBusyStateRaisesTheRevision(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	gid := a.Game
	before := revisionOf(t, a)

	h := pause.Hold(gid)
	defer h.Release()
	rec := a.Post("/autoplay", url.Values{"cycles": {"2"}})
	if rec.Code != 200 {
		t.Fatalf("POST /autoplay = %d: %s", rec.Code, rec.Body)
	}
	h.WaitPaused()
	if rows := a.Rows(); len(rows) != 1 {
		t.Fatalf("story rows while paused before first Job = %d, want 1", len(rows))
	}
	started := revisionOf(t, a)
	if started <= before {
		t.Fatalf("revision did not rise when Autoplay held the Game: %d -> %d", before, started)
	}

	stop := a.Post("/status/reset-busy", url.Values{})
	if stop.Code != 200 || stop.Body.String() != "reset" {
		t.Fatalf("POST /status/reset-busy = %d %q", stop.Code, stop.Body)
	}
	h.Release()
	a.Done()

	if ended := revisionOf(t, a); ended <= started {
		t.Fatalf("revision did not rise when Autoplay ended: %d -> %d", started, ended)
	}
}
