package scenarios_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

const (
	autoplayOfferedOptions = "<Option>Search the desk</Option><Option>Question the guard</Option><Option>Leave the hall</Option>"
	autoplayFirstOption    = "Search the desk"
	autoplaySecondOption   = "Question the guard"
	autoplayThirdOption    = "Leave the hall"
	autoplayHeldReason     = "A generation or an Autoplay run holds this Game. Stop it to save."
)

func autoplayMsgIDStr(id ident.MessageID) string {
	return strconv.FormatInt(int64(id), 10)
}

func autoplayStart(t *testing.T, a *harness.App, form url.Values) {
	t.Helper()
	rec := a.Post("/autoplay", form)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("POST /autoplay (%v) = %d %q, want 200 empty body", form, rec.Code, rec.Body.String())
	}
}

func autoplayStop(t *testing.T, a *harness.App) {
	t.Helper()
	rec := a.Post("/status/reset-busy", url.Values{})
	if rec.Code != http.StatusOK || rec.Body.String() != "reset" {
		t.Fatalf("POST /status/reset-busy = %d %q, want 200 reset", rec.Code, rec.Body.String())
	}
}

func autoplayPauseBeforeFirst(t *testing.T, a *harness.App, pause *jobsuite.AutoplayPause, game ident.GameID) *jobsuite.PauseHandle {
	t.Helper()
	h := pause.Hold(game)
	form := url.Values{"cycles": {"1"}}
	autoplayStart(t, a, form)
	h.WaitPaused()
	return h
}

func autoplayPauseBetween(t *testing.T, a *harness.App, pause *jobsuite.AutoplayPause, game ident.GameID) *jobsuite.PauseHandle {
	t.Helper()
	gate, started := make(chan struct{}), make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Gate: gate, Started: started, Text: "I look around."})
	form := url.Values{"cycles": {"2"}}
	autoplayStart(t, a, form)
	<-started

	h := pause.Hold(game)
	close(gate)
	h.WaitPaused()
	return h
}

func autoplayEndPaused(t *testing.T, a *harness.App, h *jobsuite.PauseHandle) {
	t.Helper()
	autoplayStop(t, a)
	h.Release()
	a.Done()
}

func autoplayDoneGame(a *harness.App, id ident.GameID) {
	ctx := context.Background()
	jid := id
	a.WaitFor(func() bool {
		return !a.Engine.Status(ctx, jid).Busy
	})
}

func autoplayAlwaysOnSeed(s *ports.Shipped) {
	s.Worlds[0].OptionsAlwaysOn = true
}

func autoplayWithIFPresetsSeed(s *ports.Shipped) {
	s.Presets = append(s.Presets, preset.Preset{
		ID:           "if_system_default",
		Name:         "IF Default",
		Type:         preset.System,
		Role:         "Interactive fiction narrator.",
		AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	s.DefaultSettings.ModeDefaults[world.ModeInteractiveFiction] = settings.ModePresetBundle{
		System:      "if_system_default",
		Quantifier:  "quantifier_default",
		Impersonate: "impersonate_default",
		Options:     "options_default",
	}
}

func autoplayNarrationRequests(a *harness.App) []ports.ModelRequest {
	var out []ports.ModelRequest
	for _, req := range a.Model.Requests() {
		if mock.KindOf(req) == "narration" {
			out = append(out, req)
		}
	}
	return out
}

func autoplayStoryAfterOpening(t *testing.T, a *harness.App, id ident.GameID) []story.Row {
	t.Helper()
	msgs, err := a.Store.Story(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) < 1 {
		t.Fatalf("story of game %d has no opening Narration", id)
	}
	return story.Rows(msgs[1:])
}

func autoplayCheckKindsAndTexts(t *testing.T, rows []story.Row, wantKinds []story.MessageKind, wantTexts []string) {
	t.Helper()
	if len(rows) != len(wantKinds) || len(rows) != len(wantTexts) {
		t.Fatalf("story rows = %d (%+v), want %d", len(rows), rows, len(wantKinds))
	}
	for i := range rows {
		if rows[i].Kind != wantKinds[i] || rows[i].Text != wantTexts[i] {
			t.Fatalf("row %d = (%s, %q), want (%s, %q)", i, rows[i].Kind, rows[i].Text, wantKinds[i], wantTexts[i])
		}
	}
}

func autoplayGameSettingsForm(g story.Game, name string) url.Values {
	return url.Values{
		"display_name":          {name},
		"narrator_mode":         {string(g.Settings.NarratorMode)},
		"narrative_perspective": {string(g.Settings.Perspective)},
		"narrative_tense":       {string(g.Settings.Tense)},
		"system_preset_id":      {string(g.Settings.Presets.System)},
		"quantifier_preset_id":  {string(g.Settings.Presets.Quantifier)},
		"impersonate_preset_id": {string(g.Settings.Presets.Impersonate)},
		"options_preset_id":     {string(g.Settings.Presets.Options)},
		"authors_note":          {g.Settings.AuthorsNote},
	}
}

var autoplayTagRe = regexp.MustCompile(`<button\b[^>]*>`)

func autoplayOpeningTagOfID(body, id string) string {
	re := regexp.MustCompile(`<[^>]*\bid="` + regexp.QuoteMeta(id) + `"[^>]*>`)
	return re.FindString(body)
}

func autoplayButtonTagsWithClass(body, class string) []string {
	var out []string
	for _, tag := range autoplayTagRe.FindAllString(body, -1) {
		if strings.Contains(tag, class) {
			out = append(out, tag)
		}
	}
	return out
}

// [docs/specs/autoplay.md] SCENARIO: 1
func TestAutoplayRunOnFreshGamePlaysItsCyclesAndThenIsIdle(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "I check the lock."},
		mock.Reply{Text: "The lock is rusted shut."},
		mock.Reply{Text: "I search the stairs."},
		mock.Reply{Text: "Dust swirls across the steps."},
	)

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{
			story.MessageImpersonateInput, story.MessageNarration,
			story.MessageImpersonateInput, story.MessageNarration,
		},
		[]string{"I check the lock.", "The lock is rusted shut.", "I search the stairs.", "Dust swirls across the steps."},
	)
	requireIdle(t, a)

	calls := autoplayNarrationRequests(a)
	if len(calls) != 4 {
		t.Fatalf("narrator requests = %d, want 4", len(calls))
	}
	for _, tc := range []struct {
		idx   int
		input string
	}{
		{1, "I check the lock."},
		{3, "I search the stairs."},
	} {
		req := calls[tc.idx]
		last := req.Messages[len(req.Messages)-1]
		if last.Role != ports.RoleUser {
			t.Fatalf("Continue call %d last role = %q, want user", tc.idx, last.Role)
		}
		if !strings.HasPrefix(last.Text, "<LatestMessage>\n"+tc.input+"\n</LatestMessage>") {
			t.Errorf("Continue call %d did not answer %q as LatestMessage: %s", tc.idx, tc.input, last.Text)
		}
		if strings.Contains(last.Text, "<PlayerInput>") {
			t.Errorf("Continue call %d unexpectedly carried <PlayerInput>: %s", tc.idx, last.Text)
		}
	}
}

// [docs/specs/autoplay.md] SCENARIO: 2
func TestAutoplayRunWhoseLastMessageIsAnUnansweredInputStartsWithContinue(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "I look over the parapet."},
		mock.Reply{Text: "Far below, lanterns flicker in the courtyard."},
	)
	a.Run("/impersonate")
	if got := autoplayStoryAfterOpening(t, a, a.Game); len(got) != 1 || got[0].Kind != story.MessageImpersonateInput {
		t.Fatalf("setup story = %+v, want one Impersonate Input", got)
	}

	autoplayStart(t, a, url.Values{"cycles": {"1"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageImpersonateInput, story.MessageNarration},
		[]string{"I look over the parapet.", "Far below, lanterns flicker in the courtyard."},
	)
	if calls := autoplayNarrationRequests(a); len(calls) != 2 {
		t.Fatalf("narrator calls = %d, want 2 (1 setup Impersonate + 1 run Continue)", len(calls))
	}
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 3
func TestAutoplayTriggerInContinueJobAddsEventNarrationToCycle(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you warmly.")
	tr.RoomID = "hall"
	a := harness.New(t, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: "I step inside."},
		mock.Reply{Text: "The shop smells of cedar."},
		mock.Reply{Text: "The Character greets you warmly."},
		mock.Reply{Text: "I bow politely."},
		mock.Reply{Text: "They return the bow."},
	).Queue("quantifier",
		harness.QuantifierResult("", ""),
		harness.QuantifierResult("hall", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
	)

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	a.Done()

	after := autoplayStoryAfterOpening(t, a, a.Game)
	autoplayCheckKindsAndTexts(t,
		after,
		[]story.MessageKind{
			story.MessageImpersonateInput,
			story.MessageNarration,
			story.MessageEventNarration,
			story.MessageImpersonateInput,
			story.MessageNarration,
		},
		[]string{
			"I step inside.",
			"The shop smells of cedar.",
			"The Character greets you warmly.",
			"I bow politely.",
			"They return the bow.",
		},
	)
	if after[2].EventHeader != "Greeting" {
		t.Errorf("event header = %q, want Greeting", after[2].EventHeader)
	}
	if calls := a.CallsOf(failure.Narrator); len(calls) != 4 {
		t.Errorf("Narrator calls (2 Impersonate + 2 Continue) = %d, want 4", len(calls))
	}
	if calls := a.CallsOf(failure.Trigger); len(calls) != 1 {
		t.Errorf("Trigger calls = %d, want 1", len(calls))
	}
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 4
func TestAutoplayFailedNarratorCallEndsRunAndFailureLineStays(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		rate := httpFailure(429, "rate limited")
		a.Model.Queue("narration",
			mock.Reply{Text: "I try the latch."},
			rate, rate, rate, rate,
		)

		autoplayStart(t, a, url.Values{"cycles": {"3"}})
		a.Done()

		autoplayCheckKindsAndTexts(t,
			autoplayStoryAfterOpening(t, a, a.Game),
			[]story.MessageKind{story.MessageImpersonateInput},
			[]string{"I try the latch."},
		)
		harness.CheckFailed(t, a.Status(), "Too many requests. Wait a moment and try again.", "rate limited")
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Errorf("GET /debug/is_busy = %q, want false", got)
		}
		if calls := autoplayNarrationRequests(a); len(calls) != 5 {
			t.Errorf("narrator calls = %d, want 5 (1 impersonate + 4 narration attempts, no further Job started)", len(calls))
		}
		if msgs := a.CallsOf(failure.Narrator); len(msgs) != 2 {
			t.Errorf("recorded narrator messages = %d, want 2", len(msgs))
		}
	})
}

// [docs/specs/autoplay.md] SCENARIO: 5
func TestAutoplayFailedOptionsRunWritesFailureAndRunGoesOn(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(autoplayAlwaysOnSeed))
	a.Model.Queue("narration",
		mock.Reply{Text: "I scan the hall."},
		mock.Reply{Text: "A draft stirs the banners."},
		mock.Reply{Text: "I cross to the hearth."},
		mock.Reply{Text: "Embers glow under ash."},
	).Queue("options",
		mock.Reply{Text: "no parseable options"},
		mock.Reply{Text: "still no parseable options"},
		mock.Reply{Text: "no parseable options"},
		mock.Reply{Text: "still no parseable options"},
	)

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{
			story.MessageImpersonateInput, story.MessageNarration,
			story.MessageImpersonateInput, story.MessageNarration,
		},
		[]string{"I scan the hall.", "A draft stirs the banners.", "I cross to the hearth.", "Embers glow under ash."},
	)
	if calls := autoplayNarrationRequests(a); len(calls) != 4 {
		t.Errorf("narrator calls = %d, want 4 (2 Impersonate + 2 Continue)", len(calls))
	}
	dock := a.Screen("options-dock")
	if !strings.Contains(dock, "options-notice-line") || !strings.Contains(dock, "Options generation failed") {
		t.Errorf("options dock missing failure notice: %s", dock)
	}
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 6
func TestAutoplayNarrationOfferingOptionsAnsweredWithFirstOptionAsAction(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(autoplayAlwaysOnSeed))
	a.Model.Queue("narration",
		mock.Reply{Text: "I enter the study."},
		mock.Reply{Text: "Papers cover the oak desk."},
		mock.Reply{Text: "You find a brass key under the blotter."},
	).Queue("options",
		mock.Reply{Text: autoplayOfferedOptions},
		mock.Reply{Text: autoplayOfferedOptions},
	)

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{
			story.MessageImpersonateInput,
			story.MessageNarration,
			story.MessageTypedInput,
			story.MessageNarration,
		},
		[]string{
			"I enter the study.",
			"Papers cover the oak desk.",
			autoplayFirstOption,
			"You find a brass key under the blotter.",
		},
	)
	calls := autoplayNarrationRequests(a)
	if len(calls) != 3 {
		t.Fatalf("narrator calls = %d, want 3 (1 Impersonate, 1 Continue, 1 Action)", len(calls))
	}
	lastReq := calls[2]
	if !strings.Contains(lastReq.Messages[len(lastReq.Messages)-1].Text, autoplayFirstOption) {
		t.Errorf("Action call did not carry %q: %s", autoplayFirstOption, lastReq.Messages[len(lastReq.Messages)-1].Text)
	}
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 7
func TestAutoplayRunWhoseLastMessageOffersOptionsStartsWithFirstOption(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(autoplayAlwaysOnSeed))
	const first = "Search the **old** desk"
	offered := strings.Replace(autoplayOfferedOptions, autoplayFirstOption, first, 1)
	a.Model.Queue("narration",
		mock.Reply{Text: "The study is quiet."},
		mock.Reply{Text: "Inside the drawer rests a ledger."},
	).Queue("options",
		mock.Reply{Text: offered},
		mock.Reply{Text: offered},
	)
	a.Run("look")
	if dock := a.Screen("options-dock"); !strings.Contains(dock, "Search the <strong>old</strong> desk") {
		t.Fatalf("setup dock missing offered options: %s", dock)
	}

	autoplayStart(t, a, url.Values{"cycles": {"1"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{
			story.MessageTypedInput,
			story.MessageNarration,
			story.MessageTypedInput,
			story.MessageNarration,
		},
		[]string{
			"look",
			"The study is quiet.",
			first,
			"Inside the drawer rests a ledger.",
		},
	)
	if calls := autoplayNarrationRequests(a); len(calls) != 2 {
		t.Errorf("narrator calls = %d, want 2 (no Impersonate call)", len(calls))
	}
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 8
func TestAutoplayStopDuringJobEndsRun(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	defer close(gate)
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "Late answer."})

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	<-a.Model.Started()

	autoplayStop(t, a)
	requireIdle(t, a)

	a.WaitLate(1)
	a.Done()
	if got := autoplayStoryAfterOpening(t, a, a.Game); len(got) != 0 {
		t.Errorf("story holds messages after stop: %+v", got)
	}
	if calls := autoplayNarrationRequests(a); len(calls) != 1 {
		t.Errorf("narrator calls = %d, want 1", len(calls))
	}
	a.Model.Queue("narration", mock.Reply{Text: "Fresh narration."})
	a.Run("look")
	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageTypedInput, story.MessageNarration},
		[]string{"look", "Fresh narration."},
	)
}

// [docs/specs/autoplay.md] SCENARIO: 9
func TestAutoplayStopBetweenTwoJobsEndsRun(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))

	h := autoplayPauseBetween(t, a, pause, a.Game)
	defer h.Release()

	autoplayStop(t, a)
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Fatalf("status after Stop between Jobs = %s, want idle", st)
	}

	h.Release()
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageImpersonateInput},
		[]string{"I look around."},
	)
	if calls := autoplayNarrationRequests(a); len(calls) != 1 {
		t.Errorf("narrator calls = %d, want 1", len(calls))
	}
	a.Model.Queue("narration", mock.Reply{Text: "You inspect the doorway."})
	a.Run("look")
	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageImpersonateInput, story.MessageTypedInput, story.MessageNarration},
		[]string{"I look around.", "look", "You inspect the doorway."},
	)
}

// [docs/specs/autoplay.md] SCENARIO: 10
func TestAutoplayBadBudgetAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, cycles := range []string{"0", "101", "many"} {
		rec := a.Post("/autoplay", url.Values{"cycles": {cycles}})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("cycles=%q: status = %d, want 400: %s", cycles, rec.Code, rec.Body.String())
		}
		requireIdle(t, a)
	}

	release := a.Held("look", mock.Reply{Text: "You look around."})
	rec := a.Post("/autoplay", url.Values{"cycles": {"0"}})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("held Job + cycles=0: status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	release()
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageTypedInput, story.MessageNarration},
		[]string{"look", "You look around."},
	)
}

// [docs/specs/autoplay.md] SCENARIO: 11
func TestAutoplayBudgetOf100StartsRun(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	defer close(gate)
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "I wait."})

	autoplayStart(t, a, url.Values{"cycles": {"100"}})
	<-a.Model.Started()

	st := a.Status()
	if !strings.Contains(st, `data-status="autoplay"`) ||
		!strings.Contains(st, "Autoplay: cycle 1/100 Writing an Impersonate Input…") {
		t.Errorf("status = %s, want Autoplay: cycle 1/100 Writing an Impersonate Input…", st)
	}

	autoplayStop(t, a)
	a.WaitLate(1)
	a.Done()
}

// [docs/specs/autoplay.md] SCENARIO: 12
func TestAutoplayStartWithNoCyclesFieldRunsWithBudgetOf10(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	defer close(gate)
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "I wait."})

	autoplayStart(t, a, url.Values{})
	<-a.Model.Started()

	st := a.Status()
	if !strings.Contains(st, `data-status="autoplay"`) ||
		!strings.Contains(st, "Autoplay: cycle 1/10 Writing an Impersonate Input…") {
		t.Errorf("status = %s, want Autoplay: cycle 1/10 Writing an Impersonate Input…", st)
	}

	autoplayStop(t, a)
	a.WaitLate(1)
	a.Done()
}

// [docs/specs/autoplay.md] SCENARIO: 13
func TestAutoplayStoryWritesRefusedWhileRunHoldsGameBetweenJobs(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Second swipe narration."},
	)
	a.Run("look")
	last := a.Last()
	if rec := a.Post("/swipe/new", url.Values{"message": {autoplayMsgIDStr(last.ID)}}); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body.String())
	}
	a.Done()
	last = a.Last()
	if last.SwipeCount != 2 {
		t.Fatalf("expected 2 swipes, got %+v", last)
	}
	otherSwipe := 1 - last.ActiveSwipeIndex

	h := autoplayPauseBetween(t, a, pause, a.Game)
	defer h.Release()
	before := a.Rows()
	callsBefore := len(a.Model.Requests())

	for _, tc := range []struct {
		name string
		path string
		form url.Values
	}{
		{"action", "/action", url.Values{"command": {"look"}}},
		{"swipe/new", "/swipe/new", url.Values{"message": {autoplayMsgIDStr(last.ID)}}},
		{"switch swipe", "/message/" + autoplayMsgIDStr(last.ID) + "/swipe/" + strconv.Itoa(otherSwipe), url.Values{}},
		{"edit", "/history/" + autoplayMsgIDStr(last.ID), url.Values{"text": {"Edited text"}}},
		{"delete", "/history/delete", url.Values{"message": {autoplayMsgIDStr(last.ID)}}},
		{"text check", "/action/check", url.Values{"command": {"look"}}},
		{"retrigger", "/retrigger", url.Values{"message": {autoplayMsgIDStr(last.ID)}}},
		{"room", "/message/" + autoplayMsgIDStr(last.ID) + "/room", url.Values{"room_id": {"hall"}}},
		{"rewrite", "/rewrite", url.Values{"message": {autoplayMsgIDStr(last.ID)}, "request": {"shorter"}}},
		{"new draft", "/rewrite/new-draft", url.Values{"message": {autoplayMsgIDStr(last.ID)}}},
		{"show draft", "/rewrite/show", url.Values{"message": {autoplayMsgIDStr(last.ID)}, "draft": {"999"}}},
		{"use draft", "/rewrite/use", url.Values{"message": {autoplayMsgIDStr(last.ID)}, "draft": {"999"}}},
		{"remove request", "/rewrite/remove", url.Values{"message": {autoplayMsgIDStr(last.ID)}, "request": {"999"}}},
		{"save card", "/game/characters/save", url.Values{}},
		{"reset card", "/game/characters/reset", url.Values{}},
		{"card change", "/game/characters/card-change", url.Values{}},
	} {
		rec := a.Post(tc.path, tc.form)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Still thinking...") {
			t.Errorf("%s while paused = %d %q, want 409 Still thinking...", tc.name, rec.Code, rec.Body.String())
		}
	}

	after := a.Rows()
	if len(after) != len(before) || after[len(after)-1].Text != before[len(before)-1].Text {
		t.Errorf("story changed while paused: before=%+v after=%+v", before, after)
	}
	if len(a.Model.Requests()) != callsBefore {
		t.Errorf("refused writes triggered model calls: %d -> %d", callsBefore, len(a.Model.Requests()))
	}

	autoplayEndPaused(t, a, h)
}

// [docs/specs/autoplay.md] SCENARIO: 14
func TestAutoplayAndActiveJobRefuseGameSettingsSaveUntilAvailable(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause), harness.WithSeed(autoplayWithIFPresetsSeed))
	ctx := context.Background()
	before, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}

	h := autoplayPauseBetween(t, a, pause, a.Game)
	defer h.Release()

	switchedForm := url.Values{
		"display_name":          {"Blocked Name"},
		"narrator_mode":         {string(world.ModeInteractiveFiction)},
		"narrative_perspective": {string(world.PerspectiveThird)},
		"narrative_tense":       {string(world.TensePresent)},
		"system_preset_id":      {"if_system_default"},
		"quantifier_preset_id":  {"quantifier_default"},
		"impersonate_preset_id": {"impersonate_default"},
		"options_preset_id":     {"options_default"},
	}
	refused := a.Post("/games/"+a.Game.String()+"/settings", switchedForm)
	if refused.Code != http.StatusConflict || !strings.Contains(refused.Body.String(), "Still thinking...") {
		t.Fatalf("Save while Autoplay paused = %d %q, want 409 Still thinking...", refused.Code, refused.Body.String())
	}
	during, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if during.DisplayName != before.DisplayName || during.Settings != before.Settings {
		t.Fatalf("settings changed despite refusal: before=%+v during=%+v", before, during)
	}

	autoplayEndPaused(t, a, h)
	afterStopForm := autoplayGameSettingsForm(before, "Updated After Stop")
	afterStopForm.Set("narrative_perspective", string(world.PerspectiveThird))
	afterStopForm.Set("narrative_tense", string(world.TensePresent))
	afterStopForm.Set("options_always_on", "true")
	if rec := a.Post("/games/"+a.Game.String()+"/settings", afterStopForm); rec.Code != 200 {
		t.Fatalf("Save after stop = %d %s", rec.Code, rec.Body.String())
	}
	afterStop, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if afterStop.DisplayName != "Updated After Stop" ||
		afterStop.Settings.Perspective != world.PerspectiveThird ||
		afterStop.Settings.Tense != world.TensePresent {
		t.Fatalf("settings did not update after stop: %+v", afterStop)
	}

	narrGate := make(chan struct{})
	optGate := make(chan struct{})
	narrating := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Gate: narrGate, Started: narrating, Text: "Plain narration."})
	a.Model.Queue("options", mock.Reply{Gate: optGate, Text: autoplayOfferedOptions})
	a.Act("look")
	<-narrating

	heldForm := autoplayGameSettingsForm(afterStop, "Blocked During Narrator")
	heldForm.Set("narrative_perspective", string(world.PerspectiveSecond))
	heldForm.Set("options_always_on", "true")
	refusedPlain := a.Post("/games/"+a.Game.String()+"/settings", heldForm)
	if refusedPlain.Code != http.StatusConflict || !strings.Contains(refusedPlain.Body.String(), "Still thinking...") {
		t.Fatalf("Save while plain Job before Send frees = %d %q, want 409", refusedPlain.Code, refusedPlain.Body.String())
	}
	still, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if still.DisplayName != "Updated After Stop" || still.Settings != afterStop.Settings {
		t.Fatalf("settings changed while held: got %+v, want DisplayName %q and Settings %+v", still, "Updated After Stop", afterStop.Settings)
	}

	close(narrGate)
	for a.RequestsOf("options") < 1 {
		<-a.Model.Started()
	}

	tailForm := autoplayGameSettingsForm(afterStop, "Saved In Tail")
	tailForm.Set("narrative_perspective", string(world.PerspectiveSecond))
	tailForm.Set("narrative_tense", string(world.TensePast))
	tailForm.Set("options_always_on", "true")
	acceptedTail := a.Post("/games/"+a.Game.String()+"/settings", tailForm)
	if acceptedTail.Code != 200 {
		t.Fatalf("Save in post-Quantifier tail = %d %s", acceptedTail.Code, acceptedTail.Body.String())
	}
	close(optGate)
	a.Done()

	finalGame, err := a.Store.Game(ctx, a.Game)
	if err != nil {
		t.Fatal(err)
	}
	if finalGame.DisplayName != "Saved In Tail" ||
		finalGame.Settings.Perspective != world.PerspectiveSecond ||
		finalGame.Settings.Tense != world.TensePast {
		t.Fatalf("settings after tail Save = %+v", finalGame)
	}
}

// [docs/specs/autoplay.md] SCENARIO: 15
func TestAutoplayStatusDisplayShowsProgressWhileRunHoldsGame(t *testing.T) {
	t.Parallel()
	t.Run("DuringEachStepOfTwoCycles", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		imp1Gate := make(chan struct{})
		q1Gate := make(chan struct{})
		cont1Gate := make(chan struct{})
		imp2Gate := make(chan struct{})
		a.Model.Queue("narration",
			mock.Reply{Gate: imp1Gate, Text: "I step forward."},
			mock.Reply{Gate: cont1Gate, Text: "The floorboards creak."},
			mock.Reply{Gate: imp2Gate, Text: "I listen closely."},
			mock.Reply{Text: "Silence returns."},
		).Queue("quantifier",
			mock.Reply{Gate: q1Gate, Text: `{"characters_present":[],"movement":{"destination":null}}`},
		)

		autoplayStart(t, a, url.Values{"cycles": {"2"}})
		<-a.Model.Started()
		if st := a.Status(); !strings.Contains(st, `data-status="autoplay"`) ||
			!strings.Contains(st, "Autoplay: cycle 1/2 Writing an Impersonate Input…") {
			t.Fatalf("step 1 status = %s", st)
		}

		close(imp1Gate)
		for a.RequestsOf("quantifier") < 1 {
			<-a.Model.Started()
		}
		if st := a.Status(); !strings.Contains(st, `data-status="autoplay"`) ||
			!strings.Contains(st, "Autoplay: cycle 1/2 Quantifying…") {
			t.Fatalf("quantifier status = %s", st)
		}

		close(q1Gate)
		for a.RequestsOf("narration") < 2 {
			<-a.Model.Started()
		}
		if st := a.Status(); !strings.Contains(st, `data-status="autoplay"`) ||
			!strings.Contains(st, "Autoplay: cycle 1/2 Generating narration…") {
			t.Fatalf("continue status = %s", st)
		}

		close(cont1Gate)
		for a.RequestsOf("narration") < 3 {
			<-a.Model.Started()
		}
		if st := a.Status(); !strings.Contains(st, `data-status="autoplay"`) ||
			!strings.Contains(st, "Autoplay: cycle 2/2 Writing an Impersonate Input…") {
			t.Fatalf("cycle 2 impersonate status = %s", st)
		}

		close(imp2Gate)
		a.Done()
		requireIdle(t, a)
	})

	t.Run("BetweenTwoJobs", func(t *testing.T) {
		t.Parallel()
		pause := &jobsuite.AutoplayPause{}
		a := harness.New(t, harness.WithAutoplayPause(pause))
		h := autoplayPauseBetween(t, a, pause, a.Game)
		defer h.Release()

		st := a.Status()
		if !strings.Contains(st, `data-status="autoplay"`) ||
			!strings.Contains(st, "Autoplay: cycle 1/2<") {
			t.Fatalf("between-jobs status = %s, want Autoplay: cycle 1/2 with no step label", st)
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

		autoplayEndPaused(t, a, h)
	})
}

// [docs/specs/autoplay.md] SCENARIO: 16
func TestAutoplayRunGoesOnWhenClientSwitchesActiveGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	firstGame := a.Game
	gate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Gate: gate, Text: "I climb the spiral stair."},
		mock.Reply{Text: "The upper landing opens before you."},
	)

	autoplayStart(t, a, url.Values{"cycles": {"1"}})
	<-a.Model.Started()

	secondGame, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	close(gate)
	autoplayDoneGame(a, firstGame)

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, firstGame),
		[]story.MessageKind{story.MessageImpersonateInput, story.MessageNarration},
		[]string{"I climb the spiral stair.", "The upper landing opens before you."},
	)
	if got := autoplayStoryAfterOpening(t, a, secondGame); len(got) != 0 {
		t.Errorf("second game story changed: %+v", got)
	}
}
