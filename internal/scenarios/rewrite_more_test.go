package scenarios_test

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/rewrite.md] SCENARIO: 26
func TestRewriteWithMissingStartStateAnswers500AndShowsFailureLine(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First narration."})
	a.Run("look")
	narr := a.Last()

	a.Faults.Fail("Story", errors.New("start state missing in storage"))
	rec := a.Post("/rewrite", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"request": {"Shorter"},
	})
	a.Faults.Heal("Story")

	if rec.Code != 500 {
		t.Fatalf("POST /rewrite = %d %s", rec.Code, rec.Body)
	}
	lines := errorLines(t, rec.Body.String())
	const wantLine = "The data for this request is missing: the start state."
	if len(lines) != 2 || lines[1] != wantLine {
		t.Fatalf("500 lines = %q, want 2nd line %q", lines, wantLine)
	}
	harness.CheckFailed(t, a.Status(), wantLine, "start state missing in storage")
	if got := a.Get("/debug/is_busy").Body.String(); got != "false" {
		t.Fatalf("Game still busy: %q", got)
	}
	if chat := rewriteChatOf(t, a, narr.ID); len(chat.Requests) != 0 {
		t.Fatalf("chat mutated on 500: %+v", chat)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 27
func TestRewriteFailedDraftCallKeepsRequestWritesNoDraftAndShowsFailed(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "upstream error"}},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")

	if status := a.Status(); !strings.Contains(status, `data-status="failed"`) {
		t.Errorf("status = %s, want Failed", status)
	}
	panel := rewritePanelHTML(t, a, narr.ID)
	if !strings.Contains(panel, "Shorter") || strings.Contains(panel, `class="rewrite-draft"`) || !strings.Contains(panel, `class="rewrite-failed"`) {
		t.Errorf("panel after failed draft = %s", panel)
	}
	if lastSwipeCount(t, a) != 1 {
		t.Fatalf("swipes = %d, want 1", lastSwipeCount(t, a))
	}
}

// [docs/specs/rewrite.md] SCENARIO: 28
func TestRewriteEmptyDraftAnswerWritesNoDraftAndReportsEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := harness.New(t)
		empty := mock.Reply{Text: "   "}
		a.Model.Queue("narration",
			mock.Reply{Text: "First narration."},
			mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "first fail"}},
			empty, empty, empty, empty,
		)
		a.Run("look")
		narr := a.Last()
		postRewriteOK(t, a, narr.ID, "Shorter")
		postNewDraftOK(t, a, narr.ID)

		status := a.Status()
		if !strings.Contains(status, `data-status="failed"`) || !strings.Contains(strings.ToLower(status), "empty") {
			t.Errorf("status after empty draft = %s", status)
		}
		panel := rewritePanelHTML(t, a, narr.ID)
		if !strings.Contains(panel, "Shorter") || strings.Contains(panel, `class="rewrite-draft"`) {
			t.Errorf("panel after empty draft = %s", panel)
		}
	})
}

// [docs/specs/rewrite.md] SCENARIO: 29
func TestStopDuringDraftJobKeepsRequestAndDropsLateAnswer(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration", mock.Reply{Text: "First narration."})
	a.Run("look")
	narr := a.Last()

	drainStarted(a)
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "Late draft.", Gate: gate})
	postExpectEmpty200(t, a, "/rewrite", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"request": {"Shorter"},
	})
	<-a.Model.Started()

	if status := a.Status(); !strings.Contains(status, "Writing a Draft…") {
		t.Fatalf("status while held = %s", status)
	}
	stop := a.Post("/status/reset-busy", nil)
	if stop.Code != 200 || stop.Body.String() != "reset" {
		t.Fatalf("stop = %d %q", stop.Code, stop.Body)
	}
	requireIdle(t, a)

	close(gate)
	a.WaitLate(1)

	panel := rewritePanelHTML(t, a, narr.ID)
	if !strings.Contains(panel, "Shorter") || strings.Contains(panel, `class="rewrite-draft"`) || strings.Contains(panel, "Late draft.") {
		t.Errorf("panel after stopped draft = %s", panel)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 30
func TestStopDuringUseDraftQuantifierKeepsSwipeShowsNoRoomAndMarksUsed(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	a.Model.Queue("narration",
		mock.Reply{Text: "You step into room2."},
		mock.Reply{Text: "Draft text."},
	).Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
	)
	a.Run("go east")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")
	draftID := firstDraftID(t, a, narr.ID)

	drainStarted(a)
	gate := make(chan struct{})
	a.Model.Queue("quantifier", mock.Reply{Text: `{"characters_present":["ann"],"movement":{"destination":"room2"}}`, Gate: gate})
	postExpectEmpty200(t, a, "/rewrite/use", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	<-a.Model.Started()

	stop := a.Post("/status/reset-busy", nil)
	if stop.Code != 200 || stop.Body.String() != "reset" {
		t.Fatalf("stop = %d %q", stop.Code, stop.Body)
	}
	close(gate)
	a.WaitLate(1)

	msg := storedMessage(t, a, narr.ID)
	if msg.ActiveSwipeIndex != 1 || msg.Swipes[msg.ActiveSwipeIndex].Text != "Draft text." {
		t.Fatalf("active swipe = %+v", msg)
	}
	if slice := entrySlice(a.Screen("story-log"), narr.ID); strings.Contains(slice, "location-header") {
		t.Errorf("story-log showed room header on stopped DraftUse message: %s", slice)
	}
	panel := rewritePanelHTML(t, a, narr.ID)
	if !strings.Contains(panel, "rewrite-used") {
		t.Errorf("panel did not mark Draft used: %s", panel)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 31
func TestUseDraftFailingBeforeSaveLeavesSwipesAndDraftUnused(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(harness.TwoRoomsSeed(false)))
	var narrID ident.MessageID
	var draftID ident.DraftID
	if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
		ids, err := tx.SaveText(
			story.NewMessage{Kind: story.MessageTypedInput, Timestamp: harness.Now, Swipe: story.NewSwipe{Text: "Go.", State: story.SwipeState{CurrentRoomID: "ghost_room"}}},
			story.NewMessage{Kind: story.MessageNarration, Timestamp: harness.Now, Swipe: story.NewSwipe{Text: "Original.", State: story.SwipeState{CurrentRoomID: "room_1"}}},
		)
		if err != nil {
			return err
		}
		narrID = ids[1]
		if _, err := tx.AddChatRequest(narrID, "Shorter"); err != nil {
			return err
		}
		// AddChatRequest returns reqID; StoreDraft targets that request.
		chats, err := tx.RewriteChats()
		if err != nil {
			return err
		}
		reqID := chats[narrID].Requests[0].ID
		draftID, err = tx.StoreDraft(narrID, reqID, "Draft one.")
		return err
	}); err != nil {
		t.Fatal(err)
	}

	rec := a.Post("/rewrite/use", url.Values{
		"message": {fmt.Sprint(narrID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	if rec.Code != 500 {
		t.Fatalf("use with ghost_room = %d %s", rec.Code, rec.Body)
	}
	a.Done()

	status := a.Status()
	if !strings.Contains(status, `data-status="failed"`) || !strings.Contains(status, "ghost_room") {
		t.Errorf("status = %s, want Failed naming ghost_room", status)
	}
	if msg := storedMessage(t, a, narrID); len(msg.Swipes) != 1 || msg.Swipes[0].Text != "Original." {
		t.Fatalf("swipes altered on failed use: %+v", msg.Swipes)
	}
	if panel := rewritePanelHTML(t, a, narrID); strings.Contains(panel, "rewrite-used") {
		t.Errorf("draft marked used despite failed save: %s", panel)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 32
func TestRewriteChatPersistsAcrossServerRestart(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "R1 D1."},
		mock.Reply{Text: "R1 D2."},
		mock.Reply{Text: "R2 D1."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "First")
	postNewDraftOK(t, a, narr.ID)
	postShowDraftOK(t, a, narr.ID, firstReqDraftID(t, a, narr.ID, 0))
	postRewriteOK(t, a, narr.ID, "Second")

	before := rewritePanelHTML(t, a, narr.ID)
	a.Restart()
	after := rewritePanelHTML(t, a, narr.ID)

	if before != after {
		t.Fatalf("panel changed across restart:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	for _, want := range []string{"First", "R1 D1.", "Second", "R2 D1."} {
		if !strings.Contains(html.UnescapeString(after), want) {
			t.Errorf("restarted panel missing %q: %s", want, after)
		}
	}
}

// [docs/specs/rewrite.md] SCENARIO: 33
func TestDeleteRemovesMessagesChatAndRestoresPriorMessageChat(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Narration one."},
		mock.Reply{Text: "Draft N1."},
		mock.Reply{Text: "Narration two."},
		mock.Reply{Text: "Draft N2."},
		mock.Reply{Text: "Darker N1."},
	)
	a.Run("first")
	n1 := a.Last()
	postRewriteOK(t, a, n1.ID, "Shorter")

	a.Run("second")
	n2 := a.Last()
	postRewriteOK(t, a, n2.ID, "Longer")
	i2 := a.Rows()[len(a.Rows())-2]

	postExpectEmpty200(t, a, "/history/delete", msgForm(n2.ID))
	postExpectEmpty200(t, a, "/history/delete", msgForm(i2.ID))

	gone := rewritePanelHTML(t, a, n2.ID)
	if gone != `<div class="rewrite-gone">This Message is no longer in the story.</div>` {
		t.Fatalf("deleted N2 panel = %q", gone)
	}
	if a.Last().ID != n1.ID {
		t.Fatalf("last = %d, want N1 %d", a.Last().ID, n1.ID)
	}
	if p1 := rewritePanelHTML(t, a, n1.ID); !strings.Contains(p1, "Shorter") {
		t.Errorf("N1 panel lost chat: %s", p1)
	}
	postRewriteOK(t, a, n1.ID, "Darker")
	if p1After := rewritePanelHTML(t, a, n1.ID); !strings.Contains(p1After, "Darker") || !strings.Contains(p1After, "Darker N1.") {
		t.Errorf("N1 panel missing new draft: %s", p1After)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 34
func TestRetrySwipeSwitchAndEditKeepChatAndUpdateCurrentText(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		apply    func(t *testing.T, a *harness.App, narr ident.MessageID)
		wantText string
	}{
		{
			name: "retry",
			apply: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				a.Model.Queue("narration", mock.Reply{Text: "Retry text."})
				retryLast(t, a)
			},
			wantText: "Retry text.",
		},
		{
			name: "swipe_switch",
			apply: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				switchSwipe(t, a, narr, 0)
			},
			wantText: "Swipe zero text.",
		},
		{
			name: "edit",
			apply: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				postExpectEmpty200(t, a, fmt.Sprintf("/history/%d", narr), url.Values{"text": {"Edited text."}})
			},
			wantText: "Edited text.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			a.Model.Queue("narration",
				mock.Reply{Text: "Swipe zero text."},
				mock.Reply{Text: "Swipe one text."},
				mock.Reply{Text: "Draft one."},
			)
			a.Run("look")
			retryLast(t, a)
			narr := a.Last().ID
			postRewriteOK(t, a, narr, "Shorter")

			tc.apply(t, a, narr)

			a.Model.Queue("narration", mock.Reply{Text: "Darker draft."})
			seen := len(a.Model.Requests())
			postRewriteOK(t, a, narr, "Darker")

			panel := html.UnescapeString(rewritePanelHTML(t, a, narr))
			if !strings.Contains(panel, "Shorter") || !strings.Contains(panel, "Draft one.") {
				t.Errorf("panel lost original request/draft: %s", panel)
			}
			cur, ok := betweenTags(reqUserPrompt(callsSince(a, seen)[0]), "<CurrentText>", "</CurrentText>")
			if !ok || strings.TrimSpace(cur) != tc.wantText {
				t.Fatalf("<CurrentText> = %q, want %q", cur, tc.wantText)
			}
		})
	}
}

// [docs/specs/rewrite.md] SCENARIO: 35
func TestActionLeavesOldMessagePanelIntactAndRefusesItsRoutes(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Draft one."},
		mock.Reply{Text: "Second narration."},
	)
	a.Run("look")
	oldNarr := a.Last()
	postRewriteOK(t, a, oldNarr.ID, "Shorter")
	draftID := firstDraftID(t, a, oldNarr.ID)
	beforePanel := rewritePanelHTML(t, a, oldNarr.ID)

	a.Run("walk")

	afterPanel := rewritePanelHTML(t, a, oldNarr.ID)
	if afterPanel != beforePanel {
		t.Fatalf("panel changed after Action:\nbefore:\n%s\nafter:\n%s", beforePanel, afterPanel)
	}
	rec := a.Post("/rewrite/use", url.Values{
		"message": {fmt.Sprint(oldNarr.ID)},
		"draft":   {fmt.Sprint(draftID)},
	})
	if rec.Code != 409 {
		t.Fatalf("use old draft = %d %s", rec.Code, rec.Body)
	}
	if lines := errorLines(t, rec.Body.String()); len(lines) < 1 || lines[0] != "The last Message changed, so the Draft was not used." {
		t.Fatalf("409 lines = %q", lines)
	}
	if msg := storedMessage(t, a, oldNarr.ID); len(msg.Swipes) != 1 {
		t.Fatalf("old narration swipes = %d, want 1", len(msg.Swipes))
	}
	if rewritePanelHTML(t, a, oldNarr.ID) != beforePanel {
		t.Errorf("old panel changed after refused use")
	}
}

// [docs/specs/rewrite.md] SCENARIO: 36
func TestResetDeletesChatsOfOldGame(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Old narration."},
		mock.Reply{Text: "Old draft."},
	)
	a.Run("look")
	oldNarr := a.Last()
	postRewriteOK(t, a, oldNarr.ID, "Shorter")

	postExpectEmpty200(t, a, "/reset", nil)
	active, ok := a.Games.Active(context.Background())
	if !ok {
		t.Fatal("no active game after reset")
	}
	a.Game = active

	gone := rewritePanelHTML(t, a, oldNarr.ID)
	if gone != `<div class="rewrite-gone">This Message is no longer in the story.</div>` {
		t.Fatalf("old narration panel after reset = %q", gone)
	}
	newOpen := a.Last()
	if panel := rewritePanelHTML(t, a, newOpen.ID); strings.Contains(panel, "rewrite-request") {
		t.Errorf("new game opening panel has request: %s", panel)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 37
func TestGameSwitchShowsChatOnlyWhileItsGameIsActive(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gameA := a.Game
	a.Model.Queue("narration",
		mock.Reply{Text: "Narration A."},
		mock.Reply{Text: "Draft A."},
	)
	a.Run("look")
	narrA := a.Last()
	postRewriteOK(t, a, narrA.ID, "Shorter")

	gameB, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	// Create activates gameB; explicitly switch back and forth via HTTP.
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/switch", gameA), nil)
	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/switch", gameB), nil)
	if gone := rewritePanelHTML(t, a, narrA.ID); gone != `<div class="rewrite-gone">This Message is no longer in the story.</div>` {
		t.Fatalf("panel under gameB = %q", gone)
	}

	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/switch", gameA), nil)
	if panelA := rewritePanelHTML(t, a, narrA.ID); !strings.Contains(panelA, "Shorter") {
		t.Errorf("panel back under gameA missing Shorter: %s", panelA)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 38
func TestDeletingSavedGameLeavesActiveGameChatIntact(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	gameB := a.Game
	a.Model.Queue("narration",
		mock.Reply{Text: "Draft B."},
		mock.Reply{Text: "Draft A."},
	)
	postRewriteOK(t, a, a.Last().ID, "B request")

	gameA, err := a.Games.Create(context.Background(), games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}
	a.Game = gameA
	narrA := a.Last()
	postRewriteOK(t, a, narrA.ID, "Shorter")

	postExpectEmpty200(t, a, fmt.Sprintf("/games/%d/delete", gameB), nil)
	if panelA := rewritePanelHTML(t, a, narrA.ID); !strings.Contains(panelA, "Shorter") || !strings.Contains(panelA, "Draft A.") {
		t.Errorf("active game A panel lost chat after deleting B: %s", panelA)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 39
func TestRewritePanelRendersLastMessageChatStructure(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Active narration text."},
		mock.Reply{Text: "Draft text."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")

	raw := a.Get(fmt.Sprintf("/screen?parts=rewrite-panel&rewrite_message=%d", narr.ID))
	if raw.Code != 200 {
		t.Fatalf("status = %d %s", raw.Code, raw.Body)
	}
	tpl := rewritePartBody(t, raw.Body.String(), "rewrite-panel")
	if !strings.Contains(tpl, `class="rewrite-body"`) ||
		!strings.Contains(tpl, `<div class="rewrite-current">Active narration text.</div>`) {
		t.Fatalf("rewrite-panel missing root or current text: %s", tpl)
	}
	if strings.Count(tpl, `class="rewrite-request"`) != 1 || strings.Count(tpl, `class="rewrite-draft"`) != 1 {
		t.Errorf("request/draft count mismatch: %s", tpl)
	}
	if strings.Contains(tpl, `id="rewrite-request"`) || strings.Contains(tpl, "<textarea") {
		t.Errorf("panel must not hold #rewrite-request or textarea: %s", tpl)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 40
func TestRewritePanelMissingOrInvalidMessageParamAnswers400(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	for _, query := range []string{
		"/screen?parts=rewrite-panel",
		"/screen?parts=rewrite-panel&rewrite_message=two",
	} {
		rec := a.Get(query)
		if rec.Code != 400 {
			t.Fatalf("GET %s = %d %s", query, rec.Code, rec.Body)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="error-message"`) || !strings.Contains(body, "rewrite_message") || strings.Contains(body, "<template") {
			t.Fatalf("GET %s body = %q", query, body)
		}
	}
}

// [docs/specs/rewrite.md] SCENARIO: 41
func TestRewritePanelWithNoActiveGameRendersEmpty(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.NoGame())
	rec := a.Get("/screen?parts=rewrite-panel&rewrite_message=1")
	if rec.Code != 200 {
		t.Fatalf("status = %d %s", rec.Code, rec.Body)
	}
	if got := rewritePartBody(t, rec.Body.String(), "rewrite-panel"); got != "" {
		t.Fatalf("rewrite-panel template = %q, want empty", got)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 42
func TestRewritePanelShowsPendingAndDisablesControlsWhileDraftRuns(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "First narration."},
		mock.Reply{Text: "Draft one."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "Shorter")

	drainStarted(a)
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Text: "Draft two.", Gate: gate})
	postExpectEmpty200(t, a, "/rewrite/new-draft", msgForm(narr.ID))
	<-a.Model.Started()

	rec := a.Get(fmt.Sprintf("/screen?parts=rewrite-panel,status-display&rewrite_message=%d", narr.ID))
	if rec.Code != 200 {
		t.Fatalf("screen while held = %d %s", rec.Code, rec.Body)
	}
	panel := rewritePartBody(t, rec.Body.String(), "rewrite-panel")
	status := rewritePartBody(t, rec.Body.String(), "status-display")
	if !strings.Contains(status, "Writing a Draft…") {
		t.Errorf("status = %s", status)
	}
	if !strings.Contains(panel, `<div class="rewrite-pending" role="status">Writing a Draft…</div>`) {
		t.Errorf("panel missing .rewrite-pending: %s", panel)
	}
	if !strings.Contains(panel, `rewrite-draft-arrow`) || !strings.Contains(panel, `aria-label="Another Draft" disabled>`) ||
		!strings.Contains(panel, `class="rewrite-use"`) || !strings.Contains(panel, `hx-swap="none" disabled>Use this</button>`) {
		t.Errorf("panel controls not disabled while busy: %s", panel)
	}

	close(gate)
	a.Done()

	panelAfter := rewritePanelHTML(t, a, narr.ID)
	if strings.Contains(panelAfter, "rewrite-pending") || strings.Contains(panelAfter, " disabled") {
		t.Errorf("panel after completion still pending or disabled: %s", panelAfter)
	}
	t.Run("non_draft_memory_writer_not_pending", rewritePanelDoesNotShowPendingDuringActionMemoryWriter)
}

// [docs/specs/rewrite.md] SCENARIO: 43
func TestRewritePanelShowsFailedLineAndTryAgainAfterFailureOrStop(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"failed", "stopped"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			a.Model.Queue("narration", mock.Reply{Text: "First narration."})
			a.Run("look")
			narr := a.Last()

			if mode == "failed" {
				a.Model.Queue("narration", mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 500, Detail: "fail"}})
				postRewriteOK(t, a, narr.ID, "Shorter")
			} else {
				drainStarted(a)
				gate := make(chan struct{})
				a.Model.Queue("narration", mock.Reply{Text: "Late.", Gate: gate})
				postExpectEmpty200(t, a, "/rewrite", url.Values{
					"message": {fmt.Sprint(narr.ID)},
					"request": {"Shorter"},
				})
				<-a.Model.Started()
				stop := a.Post("/status/reset-busy", nil)
				if stop.Code != 200 || stop.Body.String() != "reset" {
					t.Fatalf("stop = %d %q", stop.Code, stop.Body)
				}
				close(gate)
				a.WaitLate(1)
			}

			panel := html.UnescapeString(rewritePanelHTML(t, a, narr.ID))
			if !strings.Contains(panel, `<div class="rewrite-failed">No Draft was written.`) {
				t.Errorf("%s panel missing .rewrite-failed: %s", mode, panel)
			}
			wantTryAgain := fmt.Sprintf(`class="rewrite-try-again" hx-post="/rewrite/new-draft" hx-vals='{"message": %d}'`, narr.ID)
			if !strings.Contains(panel, wantTryAgain) {
				t.Errorf("%s panel missing try-again control %q: %s", mode, wantTryAgain, panel)
			}

			a.Model.Queue("narration", mock.Reply{Text: "Retried draft."})
			postNewDraftOK(t, a, narr.ID)
			if after := rewritePanelHTML(t, a, narr.ID); !strings.Contains(after, "Retried draft.") || strings.Contains(after, "rewrite-failed") {
				t.Errorf("%s panel after try again = %s", mode, after)
			}
		})
	}
}

// [docs/specs/rewrite.md] SCENARIO: 44
func TestRewriteChatWritesRaiseRevision(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		run  func(t *testing.T, a *harness.App, narr ident.MessageID)
	}{
		{
			name: "post_rewrite",
			run: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				a.Model.Queue("narration", mock.Reply{Text: "Second req draft."})
				postRewriteOK(t, a, narr, "Second")
			},
		},
		{
			name: "post_new_draft",
			run: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				a.Model.Queue("narration", mock.Reply{Text: "Third draft."})
				postNewDraftOK(t, a, narr)
			},
		},
		{
			name: "post_show",
			run: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				postShowDraftOK(t, a, narr, firstReqDraftID(t, a, narr, 0))
			},
		},
		{
			name: "post_use_options_off",
			run: func(t *testing.T, a *harness.App, narr ident.MessageID) {
				postUseDraftOK(t, a, narr, firstReqDraftID(t, a, narr, 1))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := harness.New(t)
			a.Model.Queue("narration",
				mock.Reply{Text: "First narration."},
				mock.Reply{Text: "Draft one."},
				mock.Reply{Text: "Draft two."},
			)
			a.Run("look")
			narr := a.Last().ID
			postRewriteOK(t, a, narr, "First")
			postNewDraftOK(t, a, narr)

			before := revisionOf(t, a)
			tc.run(t, a, narr)
			if after := revisionOf(t, a); after <= before {
				t.Fatalf("%s revision = %d, want > %d", tc.name, after, before)
			}
		})
	}
}

// [docs/specs/rewrite.md] SCENARIO: 45
func TestUseDraftOnOpeningRunsQuantifierRulesAndOptions(t *testing.T) {
	t.Parallel()
	tr := world.Trigger{
		Key:       "enter_room2",
		RoomID:    "room2",
		Narration: &world.TriggerNarration{Name: "Threshold", Direction: "A bell rings in room2."},
	}
	a := harness.New(t,
		harness.WithSeed(alwaysOnSeed),
		harness.WithSeed(harness.TwoRoomsSeed(false)),
		harness.WithSeed(triggerSeed(tr)),
	)
	open := a.Last()
	a.Model.Queue("narration",
		mock.Reply{Text: "You step straight into room2."},
		mock.Reply{Text: "A bronze bell rings across room2."},
	).Queue("quantifier",
		harness.QuantifierResult("room2", "", "ann"),
		harness.QuantifierResult("room2", "", "ann"),
	).Queue("options",
		mock.Reply{Text: "<Suggestion>Set B1</Suggestion>\n<Suggestion>Set B2</Suggestion>"},
	)

	postRewriteOK(t, a, open.ID, "Move to room2")
	draftID := firstDraftID(t, a, open.ID)
	seen := len(a.Model.Requests())
	postUseDraftOK(t, a, open.ID, draftID)

	msg := storedMessage(t, a, open.ID)
	if len(msg.Swipes) != 2 || msg.Swipes[msg.ActiveSwipeIndex].Text != "You step straight into room2." {
		t.Fatalf("opening after use = %+v", msg)
	}
	qCall := ofKind(t, callsSince(a, seen), "quantifier")
	if !strings.Contains(reqUserPrompt(qCall), "You step straight into room2.") {
		t.Errorf("quantifier prompt missing draft text:\n%s", reqUserPrompt(qCall))
	}
	if got := readDebugState(t, a).CurrentRoomID; got != "room2" {
		t.Fatalf("room = %q, want room2", got)
	}
	rows := a.Rows()
	if len(rows) != 2 || rows[1].Kind != story.MessageEventNarration || rows[1].EventHeader != "Threshold" {
		t.Fatalf("rows = %+v, want event Narration after opening", rows)
	}
	if got := currentDock(t, a).Offered; len(got) != 2 || got[0] != "Set B1" || got[1] != "Set B2" {
		t.Fatalf("dock = %+v, want Set B", got)
	}
}

// [docs/specs/rewrite.md] SCENARIO: 46
func TestUseDraftOnTypedInputHoldsForWriteAheadAndKeepsFailureLine(t *testing.T) {
	t.Parallel()
	setupFailedChat := func(t *testing.T, seedPrior bool, draftText string) (*harness.App, ident.MessageID, ident.DraftID) {
		t.Helper()
		assertInputsHoldTheirSizes(t)
		a := newStoryMemoryApp(t, memShape{window: memWideWindow, history: 2000, padding: 0})
		if seedPrior {
			var prior strings.Builder
			for prompt.MessageTokens(prior.String()) < 1000 {
				prior.WriteString("PRIOR-SCENE ")
			}
			priorState := a.Last().State
			if err := a.Store.Update(context.Background(), a.Game, func(tx ports.GameTx) error {
				_, err := tx.SaveText(story.NewMessage{
					Kind: story.MessageNarration, Timestamp: harness.Now,
					Swipe: story.NewSwipe{Text: prior.String(), State: priorState},
				})
				return err
			}); err != nil {
				t.Fatal(err)
			}
		}
		a.AppendInput("I walk north.")
		inp := a.Last()
		rate := mock.Reply{Err: &ports.ModelError{Kind: ports.ErrHTTP, Status: 429, Detail: "rate limited"}}
		a.Model.Queue("narration",
			mock.Reply{Text: draftText},
			rate, rate, rate, rate,
		)
		postRewriteOK(t, a, inp.ID, "First")
		draftID := firstDraftID(t, a, inp.ID)
		postRewriteOK(t, a, inp.ID, "Second")
		if status := a.Status(); !strings.Contains(status, "Too many requests.") {
			t.Fatalf("expected failure line before DraftUse, got: %s", status)
		}
		return a, inp.ID, draftID
	}

	t.Run("short_draft_runs_no_model_call", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			a, inpID, draftID := setupFailedChat(t, false, "I walk slowly north.")
			seen := len(a.Model.Requests())

			pause := a.Faults.PauseNext("MemoryEntries")
			rec := a.Post("/rewrite/use", url.Values{
				"message": {fmt.Sprint(inpID)},
				"draft":   {fmt.Sprint(draftID)},
			})
			if rec.Code != 200 || rec.Body.Len() != 0 {
				t.Fatalf("POST /rewrite/use = %d %q", rec.Code, rec.Body)
			}
			<-pause.Entered()
			if busy := a.Get("/debug/is_busy").Body.String(); busy != "true" {
				t.Fatalf("expected Game busy during write-ahead check, got %q", busy)
			}
			pause.Release()
			a.Done()

			if calls := callsSince(a, seen); len(calls) != 0 {
				t.Fatalf("expected 0 model calls for short Draft, got %+v", kindsOf(calls))
			}
			if status := a.Status(); !strings.Contains(status, "Too many requests.") {
				t.Errorf("failure line cleared after short input DraftUse: %s", status)
			}
		})
	})

	t.Run("long_draft_writes_ahead_and_keeps_failure_line", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var b strings.Builder
			for prompt.MessageTokens(b.String()) < 1200 {
				b.WriteString("LONG-INPUT-DRAFT ")
			}
			a, inpID, draftID := setupFailedChat(t, true, b.String())
			seen := len(a.Model.Requests())

			drainStarted(a)
			gate := make(chan struct{})
			reply := sceneReply(memFirstEntry)
			reply.Gate = gate
			a.Model.Queue("memory", reply)

			rec := a.Post("/rewrite/use", url.Values{
				"message": {fmt.Sprint(inpID)},
				"draft":   {fmt.Sprint(draftID)},
			})
			if rec.Code != 200 || rec.Body.Len() != 0 {
				t.Fatalf("POST /rewrite/use = %d %q", rec.Code, rec.Body)
			}
			<-a.Model.Started()

			if status := a.Status(); !strings.Contains(status, "Writing the story memory…") {
				t.Errorf("status while write-ahead held = %s", status)
			}
			if busy := a.Get("/debug/is_busy").Body.String(); busy != "true" {
				t.Errorf("Game not busy during write-ahead: %q", busy)
			}
			close(gate)
			a.Done()

			calls := callsSince(a, seen)
			if got := kindsOf(calls); !slices.Equal(got, []string{"memory"}) {
				t.Fatalf("calls = %v, want [memory]", got)
			}
			if status := a.Status(); !strings.Contains(status, "Too many requests.") {
				t.Errorf("failure line cleared after write-ahead: %s", status)
			}
		})
	})
}

// [docs/specs/rewrite.md] SCENARIO: 47
func TestUseDraftAcceptsUnshownDraftFromEarlierRequest(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	a.Model.Queue("narration",
		mock.Reply{Text: "Original narration."},
		mock.Reply{Text: "R1 D1."},
		mock.Reply{Text: "R1 D2."},
		mock.Reply{Text: "R2 D1."},
	)
	a.Run("look")
	narr := a.Last()
	postRewriteOK(t, a, narr.ID, "First")
	postNewDraftOK(t, a, narr.ID)
	postRewriteOK(t, a, narr.ID, "Second")

	chatBefore := rewriteChatOf(t, a, narr.ID)
	if chatBefore.Requests[0].ShownDraft != 1 {
		t.Fatalf("first request shown = %d, want 1", chatBefore.Requests[0].ShownDraft)
	}
	unshownDraftID := chatBefore.Requests[0].Drafts[0].ID

	postUseDraftOK(t, a, narr.ID, unshownDraftID)

	msg := storedMessage(t, a, narr.ID)
	if len(msg.Swipes) != 2 || msg.ActiveSwipeIndex != 1 ||
		msg.Swipes[0].Text != "Original narration." || msg.Swipes[1].Text != "R1 D1." {
		t.Fatalf("swipes = %+v", msg)
	}
	chatAfter := rewriteChatOf(t, a, narr.ID)
	if !chatAfter.Requests[0].Drafts[0].Used || chatAfter.Requests[0].Drafts[1].Used {
		t.Fatalf("draft used flags = %+v", chatAfter.Requests[0].Drafts)
	}
}

func rewritePartBody(t *testing.T, body, part string) string {
	t.Helper()
	got, ok := betweenTags(body, `<template data-part="`+part+`">`, `</template>`)
	if !ok {
		t.Fatalf("template %q not found in %s", part, body)
	}
	return got
}
