package scenarios_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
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

// revisionOf is the `revision` of GET /changes.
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
	if active, _ := a.Games.Initial(context.Background()); active != second {
		t.Fatal("the second Game is not active")
	}
	created := revisionOf(t, a)
	release()
	a.Done()
	if end := revisionOf(t, a); end <= created {
		t.Fatalf("the end of the Job of the first Game left the revision at %d", end)
	}
}

// [docs/specs/changes.md] SCENARIO: 4
// PARTIAL: covers POST /games, POST /connections/add, POST /settings/text-check, and
// POST /prompt-presets; Game settings/switch/delete, reset, worlds, and history edit come in
// later slices or other tests.
func TestACommittedSaveRaisesTheRevision(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		path string
		form func(*harness.App) url.Values
	}{
		{"POST /games", "/games", func(a *harness.App) url.Values { return harness.CreateForm(t, a, "tower", "amy") }},
		{"POST /connections/add", "/connections/add", func(*harness.App) url.Values {
			return url.Values{"conn_name": {"Probe"}, "conn_provider": {"mock"}, "conn_model": {"m2"}}
		}},
		{"POST /settings/text-check", "/settings/text-check", func(*harness.App) url.Values {
			return url.Values{"check_mode": {"spell"}}
		}},
		{"POST /prompt-presets", "/prompt-presets", func(*harness.App) url.Values {
			return url.Values{"name": {"Probe Preset"}, "preset_type": {"system"}}
		}},
	} {
		a := harness.New(t)
		before := revisionOf(t, a)
		rec := a.Post(tc.path, tc.form(a))
		if rec.Code != 200 {
			t.Fatalf("%s = %d %s", tc.name, rec.Code, rec.Body)
		}
		if after := revisionOf(t, a); after <= before {
			t.Fatalf("%s: the revision after the save is %d, before it %d", tc.name, after, before)
		}
	}
}

// [docs/specs/changes.md] SCENARIO: 5
// PARTIAL: covers POST /settings/text-check (and Settings saves in the slice); Game settings,
// prompt-presets, and worlds saves come in later slices.
func TestAFailedSaveLeavesTheRevision(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	before := revisionOf(t, a)
	a.Faults.Fail("SaveSettings", errors.New("settings write failure"))
	rec := a.Post("/settings/text-check", url.Values{"check_mode": {"spell"}})
	if rec.Code != 500 {
		t.Fatalf("POST /settings/text-check = %d, want 500: %s", rec.Code, rec.Body)
	}
	if after := revisionOf(t, a); after != before {
		t.Fatalf("failed save moved revision: %d -> %d", before, after)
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
