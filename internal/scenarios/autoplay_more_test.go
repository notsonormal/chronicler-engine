package scenarios_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
	"github.com/notsonormal/chronicler-engine/internal/testkit/jobsuite"
)

func autoplayStoryControlsFromLog(storyLog string) map[string][]string {
	controls := map[string][]string{
		"Edit":           nil,
		"Delete":         nil,
		"Previous swipe": nil,
		"Retry":          nil,
		"Rewrite":        nil,
	}
	for _, tag := range autoplayTagRe.FindAllString(storyLog, -1) {
		switch {
		case strings.Contains(tag, "edit-btn"):
			controls["Edit"] = append(controls["Edit"], tag)
		case strings.Contains(tag, "delete-btn"):
			controls["Delete"] = append(controls["Delete"], tag)
		case strings.Contains(tag, "swipe-btn") && strings.Contains(tag, `aria-label="Previous swipe"`):
			controls["Previous swipe"] = append(controls["Previous swipe"], tag)
		case strings.Contains(tag, "swipe-btn") && strings.Contains(tag, `aria-label="Retry"`):
			controls["Retry"] = append(controls["Retry"], tag)
		case strings.Contains(tag, "rewrite-btn"):
			controls["Rewrite"] = append(controls["Rewrite"], tag)
		}
	}
	return controls
}

func autoplayAssertStoryControlsDisabled(t *testing.T, storyLog string, wantDisabled bool, label string) {
	t.Helper()
	controls := autoplayStoryControlsFromLog(storyLog)
	for kind, tags := range controls {
		if len(tags) == 0 {
			t.Fatalf("%s: missing %s control in story log: %s", label, kind, storyLog)
		}
		for _, tag := range tags {
			got := strings.Contains(tag, " disabled")
			if got != wantDisabled {
				t.Errorf("%s: %s disabled=%v, want %v: %s", label, kind, got, wantDisabled, tag)
			}
		}
	}
}

func autoplayAssertDockShowsOptions(t *testing.T, dock string, wantShown bool, label string) {
	t.Helper()
	buttons := autoplayButtonTagsWithClass(dock, "option-btn")
	if !wantShown {
		if len(buttons) > 0 || strings.Contains(dock, "options-strip") || strings.Contains(dock, "options-notice") {
			t.Fatalf("%s: dock should show no Options: %s", label, dock)
		}
		return
	}
	if len(buttons) == 0 {
		t.Fatalf("%s: missing .option-btn in dock: %s", label, dock)
	}
	for _, btn := range buttons {
		if strings.Contains(btn, " disabled") {
			t.Errorf("%s: option button should have no disabled attribute: %s", label, btn)
		}
	}
}

func autoplayGameItemSlice(t *testing.T, panel, name string) string {
	t.Helper()
	marker := `<span class="game-name">` + name + `</span>`
	idx := strings.Index(panel, marker)
	if idx < 0 {
		t.Fatalf("games panel missing %q: %s", name, panel)
	}
	start := strings.LastIndex(panel[:idx], `<div class="game-item`)
	if start < 0 {
		t.Fatalf("games panel item start missing for %q: %s", name, panel)
	}
	relEnd := strings.Index(panel[idx:], `<div class="game-actions">`)
	if relEnd < 0 {
		t.Fatalf("games panel item actions missing for %q: %s", name, panel)
	}
	return panel[start : idx+relEnd]
}

// [docs/specs/autoplay.md] SCENARIO: 17
func TestAutoplayResetOfGameEndsItsRun(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gate := make(chan struct{})
	defer close(gate)
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "Late answer."})

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	<-a.Model.Started()

	if rec := a.Post("/reset", url.Values{}); rec.Code != http.StatusOK {
		t.Fatalf("POST /reset = %d %s", rec.Code, rec.Body.String())
	}
	afterGame := activeGame(t, a)
	a.WaitLate(1)
	autoplayDoneGame(a, afterGame)

	if got := autoplayStoryAfterOpening(t, a, afterGame); len(got) != 0 {
		t.Errorf("new Game story after reset = %+v, want opening only", got)
	}
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) {
		t.Errorf("status after reset = %s, want idle", st)
	}
	if calls := autoplayNarrationRequests(a); len(calls) != 1 {
		t.Errorf("narrator calls = %d, want 1", len(calls))
	}
}

// [docs/specs/autoplay.md] SCENARIO: 18
func TestAutoplayDeleteOfGameEndsItsRun(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	firstGame := a.Game
	gate := make(chan struct{})
	defer close(gate)
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "Late answer."})

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	<-a.Model.Started()

	if _, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"}); err != nil {
		t.Fatal(err)
	}
	if rec := a.Post("/games/"+firstGame.String()+"/delete", url.Values{}); rec.Code != http.StatusOK {
		t.Fatalf("POST /games/%d/delete = %d %s", firstGame, rec.Code, rec.Body.String())
	}
	a.WaitLate(1)
	autoplayDoneGame(a, firstGame)

	if calls := autoplayNarrationRequests(a); len(calls) != 1 {
		t.Errorf("narrator calls = %d, want 1", len(calls))
	}
}

// [docs/specs/autoplay.md] SCENARIO: 19
func TestAutoplayStoppedRunDoesNotReleaseNewerRun(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gateA := make(chan struct{})
	gateB := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Gate: gateA, Text: "Late from run A."},
		mock.Reply{Gate: gateB, Text: "I knock on the door."},
		mock.Reply{Text: "Footsteps approach from within."},
	)

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	<-a.Model.Started()
	autoplayStop(t, a)

	autoplayStart(t, a, url.Values{"cycles": {"1"}})
	for a.RequestsOf("narration") < 2 {
		<-a.Model.Started()
	}

	close(gateA)
	a.WaitLate(1)

	if st := a.Status(); !strings.Contains(st, `data-status="autoplay"`) ||
		!strings.Contains(st, "Autoplay: cycle 1/1 Writing an Impersonate Input…") {
		t.Fatalf("status after run A ended = %s, want run B progress", st)
	}
	refused := a.Post("/action", harness.Command("look"))
	if refused.Code != http.StatusConflict || !strings.Contains(refused.Body.String(), "Still thinking...") {
		t.Fatalf("Action while run B holds Game = %d %q, want 409 Still thinking...", refused.Code, refused.Body.String())
	}

	close(gateB)
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageImpersonateInput, story.MessageNarration},
		[]string{"I knock on the door.", "Footsteps approach from within."},
	)
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 20
func TestAutoplayAndJobDisableStoryLogAndHideOptionsDock(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	a.Model.Queue("narration",
		mock.Reply{Text: "First swipe text."},
		mock.Reply{Text: "Second swipe text."},
	)
	a.Run("look")
	last := a.Last()
	if rec := a.Post("/swipe/new", url.Values{"message": {autoplayMsgIDStr(last.ID)}}); rec.Code != 200 {
		t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body.String())
	}
	a.Done()
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		return tx.SetDock(story.Dock{Offered: []string{"Ask the bartender"}})
	}); err != nil {
		t.Fatal(err)
	}

	idleLog := a.Screen("story-log")
	idleDock := a.Screen("options-dock")
	autoplayAssertStoryControlsDisabled(t, idleLog, false, "idle")
	autoplayAssertDockShowsOptions(t, idleDock, true, "idle")

	h := autoplayPauseBeforeFirst(t, a, pause, a.Game)
	duringLog := a.Screen("story-log")
	duringDock := a.Screen("options-dock")
	autoplayAssertStoryControlsDisabled(t, duringLog, true, "run holds Game")
	autoplayAssertDockShowsOptions(t, duringDock, false, "run holds Game")
	if !strings.Contains(duringLog, "Second swipe text.") || !strings.Contains(duringLog, "look") {
		t.Errorf("story entries altered while held: %s", duringLog)
	}

	autoplayEndPaused(t, a, h)
	afterLog := a.Screen("story-log")
	afterDock := a.Screen("options-dock")
	autoplayAssertStoryControlsDisabled(t, afterLog, false, "after stop")
	autoplayAssertDockShowsOptions(t, afterDock, true, "after stop")

	release := a.Held("listen", mock.Reply{Text: "You listen carefully."})
	autoplayAssertStoryControlsDisabled(t, a.Screen("story-log"), true, "plain Job at narrator call")
	release()
	a.Done()
}

// [docs/specs/autoplay.md] SCENARIO: 21
func TestAutoplayGamesFragmentMarksHeldGame(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	ctx := context.Background()

	firstID := a.Game
	firstGame, err := a.Store.Game(ctx, firstID)
	if err != nil {
		t.Fatal(err)
	}
	h1 := autoplayPauseBeforeFirst(t, a, pause, firstID)
	defer h1.Release()

	secondID, err := a.Games.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	secondGame, err := a.Store.Game(ctx, secondID)
	if err != nil {
		t.Fatal(err)
	}

	panel1 := a.Screen("games")
	item1 := autoplayGameItemSlice(t, panel1, firstGame.DisplayName)
	item2 := autoplayGameItemSlice(t, panel1, secondGame.DisplayName)
	if !strings.Contains(item1, "run-badge") || !strings.Contains(item1, "data-run-held") {
		t.Errorf("first Game item missing run-badge/data-run-held: %s", item1)
	}
	if strings.Contains(item2, "run-badge") || strings.Contains(item2, "data-run-held") {
		t.Errorf("active Game item unexpectedly marked held: %s", item2)
	}

	h2 := autoplayPauseBeforeFirst(t, a, pause, secondID)
	defer h2.Release()

	panel2 := a.Screen("games")
	item2Held := autoplayGameItemSlice(t, panel2, secondGame.DisplayName)
	if !strings.Contains(item2Held, "run-badge") || !strings.Contains(item2Held, "data-run-held") {
		t.Errorf("active Game item missing run-badge/data-run-held when held: %s", item2Held)
	}

	a.Engine.Stop(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: secondID})
	h2.Release()
	autoplayDoneGame(a, secondID)

	if rec := a.Post("/games/"+firstID.String()+"/switch", url.Values{}); rec.Code != 200 {
		t.Fatalf("switch to first Game = %d %s", rec.Code, rec.Body.String())
	}
	autoplayStop(t, a)
	h1.Release()
	autoplayDoneGame(a, firstID)
}

// [docs/specs/autoplay.md] SCENARIO: 22
func TestAutoplayGameSettingsFormRendersSaveDisabledWithReason(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	formPath := "/fragment/games/" + a.Game.String() + "/settings"

	h := autoplayPauseBetween(t, a, pause, a.Game)
	defer h.Release()

	during := a.Get(formPath).Body.String()
	saveTag := ""
	for _, tag := range autoplayTagRe.FindAllString(during, -1) {
		if strings.Contains(tag, `type="submit"`) {
			saveTag = tag
			break
		}
	}
	if saveTag == "" || !strings.Contains(saveTag, " disabled") {
		t.Fatalf("Save control not disabled while held: %s", during)
	}
	if !strings.Contains(during, `<p class="game-settings-held" id="game-settings-held">`+autoplayHeldReason+`</p>`) {
		t.Errorf("held reason missing or hidden: %s", during)
	}
	for _, id := range []string{
		"game-settings-name",
		"game-settings-mode",
		"game-settings-perspective",
		"game-settings-tense",
		"game-settings-options-always-on",
		"game-settings-authors-note",
		"game-settings-system",
		"game-settings-quantifier",
		"game-settings-impersonate",
		"game-settings-options",
	} {
		tag := autoplayOpeningTagOfID(during, id)
		if tag == "" || strings.Contains(tag, " disabled") {
			t.Errorf("field #%s unexpectedly missing or disabled: %q", id, tag)
		}
	}

	autoplayEndPaused(t, a, h)
	after := a.Get(formPath).Body.String()
	if !strings.Contains(after, `<button type="submit" class="btn-primary">Save</button>`) {
		t.Errorf("Save control still disabled after stop: %s", after)
	}
	if !strings.Contains(after, `<p class="game-settings-held" id="game-settings-held" hidden>`) {
		t.Errorf("game-settings-held not hidden after stop: %s", after)
	}
}

// [docs/specs/autoplay.md] SCENARIO: 23
func TestAutoplayTriggerInImpersonateJobAnswersInputAndEndsCycle(t *testing.T) {
	t.Parallel()
	tr := firstMeetingTrigger("greeting", "character_1", "Greeting", "The Character greets you warmly.")
	a := harness.New(t, harness.WithSeed(firstMeetingSeed("character_1", "Test Character", tr)))
	a.Model.Queue("narration",
		mock.Reply{Text: "I enter the courtyard."},
		mock.Reply{Text: "The Character greets you warmly."},
		mock.Reply{Text: "I ask about the gate."},
		mock.Reply{Text: "They point toward the iron arch."},
	).Queue("quantifier",
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
		harness.QuantifierResult("", "", "character_1"),
	)

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{
			story.MessageImpersonateInput,
			story.MessageEventNarration,
			story.MessageImpersonateInput,
			story.MessageNarration,
		},
		[]string{
			"I enter the courtyard.",
			"The Character greets you warmly.",
			"I ask about the gate.",
			"They point toward the iron arch.",
		},
	)
	if calls := a.CallsOf(failure.Narrator); len(calls) != 3 {
		t.Errorf("Narrator calls = %d, want 3 (2 Impersonate + 1 Continue)", len(calls))
	}
	if calls := a.CallsOf(failure.Trigger); len(calls) != 1 {
		t.Errorf("Trigger calls = %d, want 1", len(calls))
	}
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 24
func TestAutoplayDisablesRetriggerAndNextSwipeControlsWhileHeld(t *testing.T) {
	t.Parallel()
	t.Run("Retrigger", func(t *testing.T) {
		t.Parallel()
		pause := &jobsuite.AutoplayPause{}
		tr := firstMeetingTrigger("greeting", "ann", "Greeting", "Ann nods to you.")
		a := harness.New(t, harness.WithAutoplayPause(pause), harness.WithSeed(func(s *ports.Shipped) {
			s.Worlds[0].Triggers = append(s.Worlds[0].Triggers, tr)
			s.Worlds[0].Scenarios[0].Characters = nil
		}))
		a.Model.Queue("narration",
			mock.Reply{Text: "I wave to Ann."},
			mock.Reply{Err: errors.New("event backend down")},
		).Queue("quantifier", harness.QuantifierResult("", "", "ann"))
		a.Run("/impersonate")

		last := a.Last()
		if last.Kind != story.MessageImpersonateInput || last.State.EventRecord == nil {
			t.Fatalf("expected Impersonate Input with EventRecord, got %+v", last)
		}

		h := autoplayPauseBeforeFirst(t, a, pause, a.Game)
		duringBtns := autoplayButtonTagsWithClass(a.Screen("story-log"), "retrigger-btn")
		if len(duringBtns) != 1 || !strings.Contains(duringBtns[0], " disabled") {
			t.Fatalf("Retrigger button while held = %v, want disabled", duringBtns)
		}

		autoplayEndPaused(t, a, h)
		afterBtns := autoplayButtonTagsWithClass(a.Screen("story-log"), "retrigger-btn")
		if len(afterBtns) != 1 || strings.Contains(afterBtns[0], " disabled") {
			t.Fatalf("Retrigger button after stop = %v, want enabled", afterBtns)
		}
	})

	t.Run("NextSwipe", func(t *testing.T) {
		t.Parallel()
		pause := &jobsuite.AutoplayPause{}
		a := harness.New(t, harness.WithAutoplayPause(pause))
		a.Model.Queue("narration",
			mock.Reply{Text: "First swipe."},
			mock.Reply{Text: "Second swipe."},
		)
		a.Run("look")
		last := a.Last()
		if rec := a.Post("/swipe/new", url.Values{"message": {autoplayMsgIDStr(last.ID)}}); rec.Code != 200 {
			t.Fatalf("POST /swipe/new = %d %s", rec.Code, rec.Body.String())
		}
		a.Done()
		if rec := a.Post("/message/"+autoplayMsgIDStr(last.ID)+"/swipe/0", url.Values{}); rec.Code != 200 {
			t.Fatalf("switch swipe to 0 = %d %s", rec.Code, rec.Body.String())
		}

		nextSwipeBtn := func(body string) string {
			for _, tag := range autoplayButtonTagsWithClass(body, "swipe-btn") {
				if strings.Contains(tag, `aria-label="Next swipe"`) {
					return tag
				}
			}
			t.Fatalf("story log missing Next swipe button: %s", body)
			return ""
		}

		h := autoplayPauseBeforeFirst(t, a, pause, a.Game)
		if btn := nextSwipeBtn(a.Screen("story-log")); !strings.Contains(btn, " disabled") {
			t.Errorf("Next swipe while held = %s, want disabled", btn)
		}

		autoplayEndPaused(t, a, h)
		if btn := nextSwipeBtn(a.Screen("story-log")); strings.Contains(btn, " disabled") {
			t.Errorf("Next swipe after stop = %s, want enabled", btn)
		}
	})
}

// [docs/specs/autoplay.md] SCENARIO: 25
func TestAutoplayAcceptReadErrorEndsWithRecordFailureLine(t *testing.T) {
	t.Parallel()
	t.Run("UnreadableStory", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Faults.Fail("RewriteChats", errors.New("the story read failed"))
		rec := a.Post("/autoplay", url.Values{"cycles": {"2"}})
		const line = "The data for this request is missing: the story."
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), line) {
			t.Fatalf("POST /autoplay = %d %q, want 500 %q", rec.Code, rec.Body.String(), line)
		}
		a.Faults.Heal("RewriteChats")
		harness.CheckFailed(t, a.Status(), line, "the story read failed")
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Errorf("GET /debug/is_busy = %q, want false", got)
		}
		if len(a.Model.Requests()) != 0 {
			t.Errorf("expected 0 model calls, got %d", len(a.Model.Requests()))
		}
	})

	t.Run("UnreadableStartState", func(t *testing.T) {
		t.Parallel()
		a := harness.New(t)
		a.Faults.Fail("Story", errors.New("the start state is unreadable"))
		rec := a.Post("/autoplay", url.Values{"cycles": {"2"}})
		const line = "The data for this request is missing: the start state."
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), line) {
			t.Fatalf("POST /autoplay = %d %q, want 500 %q", rec.Code, rec.Body.String(), line)
		}
		a.Faults.Heal("Story")
		harness.CheckFailed(t, a.Status(), line, "the start state is unreadable")
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Errorf("GET /debug/is_busy = %q, want false", got)
		}
		if len(a.Model.Requests()) != 0 {
			t.Errorf("expected 0 model calls, got %d", len(a.Model.Requests()))
		}
	})

	t.Run("UnreadableRecordBetweenJobs", func(t *testing.T) {
		t.Parallel()
		pause := &jobsuite.AutoplayPause{}
		a := harness.New(t, harness.WithAutoplayPause(pause))
		h := autoplayPauseBetween(t, a, pause, a.Game)
		a.Faults.Fail("Dock", errors.New("dock read failed"))
		h.Release()
		a.Done()
		a.Faults.Heal("Dock")
		harness.CheckFailed(t, a.Status(), "The data for this request is missing: the dock.", "dock read failed")
		if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
			t.Errorf("GET /debug/is_busy = %q, want false", got)
		}
	})
}

// [docs/specs/autoplay.md] SCENARIO: 26
func TestAutoplayQuantifierFailureAtEachAttemptPlaysWholeBudget(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "I examine the door."},
		mock.Reply{Text: "A bronze plate bears an inscription."},
		mock.Reply{Text: "I trace the letters."},
		mock.Reply{Text: "Cold metal hums beneath your fingers."},
	)
	for range 8 {
		a.Model.Queue("quantifier", httpFailure(502, "quantifier unavailable"))
	}

	autoplayStart(t, a, url.Values{"cycles": {"2"}})
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{
			story.MessageImpersonateInput, story.MessageNarration,
			story.MessageImpersonateInput, story.MessageNarration,
		},
		[]string{
			"I examine the door.",
			"A bronze plate bears an inscription.",
			"I trace the letters.",
			"Cold metal hums beneath your fingers.",
		},
	)
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 27
func TestAutoplayActionControlsRenderSendAndAutoplayDisabledAndStopPresent(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))

	h := autoplayPauseBeforeFirst(t, a, pause, a.Game)
	during := a.Screen(allActionControlParts)
	sendPart := templatePart(t, during, "send-control")
	morePart := templatePart(t, during, "more-actions-control")
	startPart := templatePart(t, during, "autoplay-start-control")
	controlsPart := templatePart(t, during, "autoplay-controls")

	if !strings.Contains(sendPart, `id="submit-btn"`) || !strings.Contains(sendPart, " disabled>") {
		t.Errorf("send-control while held = %s, want disabled #submit-btn", sendPart)
	}
	if strings.Contains(sendPart, `id="stop-btn"`) {
		t.Errorf("send-control unexpectedly holds #stop-btn: %s", sendPart)
	}
	if !strings.Contains(morePart, `id="more-actions-btn"`) || !strings.Contains(morePart, " disabled>") {
		t.Errorf("more-actions-control while held = %s, want disabled", morePart)
	}
	if !strings.Contains(startPart, `id="autoplay-btn"`) || !strings.Contains(startPart, " disabled>") {
		t.Errorf("autoplay-start-control while held = %s, want disabled", startPart)
	}
	if !strings.Contains(controlsPart, `id="stop-btn"`) || !strings.Contains(controlsPart, `hx-post="/status/reset-busy"`) {
		t.Errorf("autoplay-controls while held = %s, want #stop-btn posting to /status/reset-busy", controlsPart)
	}

	autoplayEndPaused(t, a, h)
	after := a.Screen(allActionControlParts)
	for _, part := range []string{"send-control", "more-actions-control", "autoplay-start-control"} {
		if strings.Contains(templatePart(t, after, part), " disabled") {
			t.Errorf("%s still disabled after stop: %s", part, templatePart(t, after, part))
		}
	}
	if strings.Contains(templatePart(t, after, "autoplay-controls"), `id="stop-btn"`) {
		t.Errorf("autoplay-controls still holds #stop-btn after stop: %s", templatePart(t, after, "autoplay-controls"))
	}
}

// [docs/specs/autoplay.md] SCENARIO: 28
func TestAutoplayStoppedRunStartsNoJobOnGameOfNewerRun(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))
	gid := a.Game

	hA := autoplayPauseBetween(t, a, pause, a.Game)
	defer hA.Release()
	autoplayStop(t, a)

	hB := pause.Hold(gid)
	defer hB.Release()
	autoplayStart(t, a, url.Values{"cycles": {"1"}})
	hB.WaitPaused()

	hA.Release()
	if calls := autoplayNarrationRequests(a); len(calls) != 1 {
		t.Fatalf("narrator calls = %d, want 1 (run A started no Job)", len(calls))
	}
	if st := a.Status(); !strings.Contains(st, `data-status="autoplay"`) || !strings.Contains(st, "Autoplay: cycle 1/1") {
		t.Fatalf("status while run B paused = %s, want Autoplay: cycle 1/1", st)
	}

	a.Model.Queue("narration", mock.Reply{Text: "Run B finishes the thought."})
	hB.Release()
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageImpersonateInput, story.MessageNarration},
		[]string{"I look around.", "Run B finishes the thought."},
	)
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 29
func TestAutoplayActionAfterStopBetweenJobsKeepsItsGame(t *testing.T) {
	t.Parallel()
	pause := &jobsuite.AutoplayPause{}
	a := harness.New(t, harness.WithAutoplayPause(pause))

	h := autoplayPauseBetween(t, a, pause, a.Game)
	defer h.Release()
	autoplayStop(t, a)

	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "The roof stones are damp."})
	a.Act("look")
	for a.RequestsOf("narration") < 2 {
		<-a.Model.Started()
	}

	h.Release()
	if st := a.Status(); !strings.Contains(st, `data-status="thinking"`) || !strings.Contains(st, "Generating narration…") {
		t.Fatalf("status after stopped run exited = %s, want Generating narration…", st)
	}

	close(gate)
	a.Done()

	autoplayCheckKindsAndTexts(t,
		autoplayStoryAfterOpening(t, a, a.Game),
		[]story.MessageKind{story.MessageImpersonateInput, story.MessageTypedInput, story.MessageNarration},
		[]string{"I look around.", "look", "The roof stones are damp."},
	)
	requireIdle(t, a)
}

// [docs/specs/autoplay.md] SCENARIO: 30
func TestAutoplayRunOnGameWithOldFailureLinePlaysBudgetAndClearsLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		rate := httpFailure(429, "rate limited")
		a.Model.Queue("narration",
			rate, rate, rate, rate,
			mock.Reply{Text: "I check the stairs."},
			mock.Reply{Text: "The stairs wind down into shadow."},
		)
		a.Run("look")
		harness.CheckFailed(t, a.Status(), "Too many requests. Wait a moment and try again.", "rate limited")

		autoplayStart(t, a, url.Values{"cycles": {"1"}})
		a.Done()

		autoplayCheckKindsAndTexts(t,
			autoplayStoryAfterOpening(t, a, a.Game),
			[]story.MessageKind{story.MessageImpersonateInput, story.MessageNarration},
			[]string{"I check the stairs.", "The stairs wind down into shadow."},
		)
		st := a.Status()
		if !strings.Contains(st, `data-status="idle"`) || strings.Contains(st, "status-error-popover") {
			t.Errorf("status after run = %s, want Ready with no failure line", st)
		}
	})
}

// [docs/specs/autoplay.md] SCENARIO: 31
func TestAutoplayFailedImpersonateJobEndsRunAndStoresNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		rate := httpFailure(429, "rate limited")
		a.Model.Queue("narration", rate, rate, rate, rate)

		autoplayStart(t, a, url.Values{"cycles": {"3"}})
		a.Done()

		if got := autoplayStoryAfterOpening(t, a, a.Game); len(got) != 0 {
			t.Errorf("story after failed Impersonate = %+v, want empty", got)
		}
		harness.CheckFailed(t, a.Status(), "Too many requests. Wait a moment and try again.", "rate limited")
		if calls := autoplayNarrationRequests(a); len(calls) != 4 {
			t.Errorf("narrator calls = %d, want 4", len(calls))
		}
		if msgs := a.CallsOf(failure.Narrator); len(msgs) != 1 {
			t.Errorf("recorded narrator messages = %d, want 1", len(msgs))
		}
	})
}

// [docs/specs/autoplay.md] SCENARIO: 32
func TestAutoplayGameSettingsSaveRefusedBeforePresetChecks(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	g, err := a.Store.Game(context.Background(), a.Game)
	if err != nil {
		t.Fatal(err)
	}
	gate := make(chan struct{})
	a.Model.Queue("narration",
		mock.Reply{Gate: gate, Text: "I peer down the stairwell."},
		mock.Reply{Text: "Nothing stirs below."},
	)

	autoplayStart(t, a, url.Values{"cycles": {"1"}})
	<-a.Model.Started()

	form := autoplayGameSettingsForm(g, g.DisplayName)
	form.Set("narrator_mode", "interactive_fiction")
	form.Set("system_preset_id", "system_default")
	rec := a.Post("/games/"+a.Game.String()+"/settings", form)

	close(gate)
	a.Done()

	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Still thinking...") {
		t.Fatalf("POST /games/%d/settings while Autoplay held = %d %q, want 409 Still thinking...", a.Game, rec.Code, rec.Body.String())
	}
}
