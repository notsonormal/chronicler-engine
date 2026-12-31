package scenarios_test

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

// [docs/specs/dashboard.md] SCENARIO: 1
func TestStatusDisplayAnswersWithRunningJobStepFailureLineOrReady(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)

	if got := r.screen("status-display"); !strings.Contains(got, `<span class="status ready" data-status="idle">Ready</span>`) {
		t.Fatalf("idle status: %s", got)
	}

	hNarr := r.model.hold(jobspec.RoleNarrator)
	r.act("look")
	<-hNarr.started
	if got := r.screen("status-display"); !strings.Contains(got, `<span class="status thinking" data-status="thinking">Generating narration…</span>`) {
		t.Fatalf("narration status: %s", got)
	}
	hQuant := r.model.hold(jobspec.RoleQuantifier)
	close(hNarr.release)
	<-hQuant.started
	if got := r.screen("status-display"); !strings.Contains(got, `<span class="status thinking" data-status="thinking">Quantifying…</span>`) {
		t.Fatalf("quantifier status: %s", got)
	}
	close(hQuant.release)
	r.obs.waitIdle(context.Background(), r.engine, r.jid)

	hImp := r.model.hold(jobspec.RoleNarrator)
	if rep := r.engine.Send(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, jobspec.Action{Kind: jobspec.Impersonate}); rep.Refusal != nil {
		t.Fatalf("impersonate refused: %+v", rep.Refusal)
	}
	<-hImp.started
	if got := r.screen("status-display"); !strings.Contains(got, `<span class="status thinking" data-status="thinking">Writing an Impersonate Input…</span>`) {
		t.Fatalf("impersonate status: %s", got)
	}
	close(hImp.release)
	r.obs.waitIdle(context.Background(), r.engine, r.jid)

	r.memory.mu.Lock()
	r.memory.cutDue = true
	r.memory.mu.Unlock()
	hMem := r.model.hold(jobspec.RoleStoryMemory)
	r.act("cut")
	<-hMem.started
	if got := r.screen("status-display"); !strings.Contains(got, `<span class="status thinking" data-status="thinking">Writing the story memory…</span>`) {
		t.Fatalf("memory status: %s", got)
	}
	close(hMem.release)
	r.obs.waitIdle(context.Background(), r.engine, r.jid)

	r.mock.Queue("narration", mock.Reply{Err: errors.New("connection refused")})
	r.act("fail")
	r.obs.waitIdle(context.Background(), r.engine, r.jid)
	if got := r.screen("status-display"); !strings.Contains(got, `data-status="failed"`) || !strings.Contains(got, failure.Unreachable.Line("")) {
		t.Fatalf("failed status: %s", got)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 17
func TestWhileMemoryWriterBeforeNarratorRunsStopReplacesSendAndLocksMoreActions(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	r.memory.mu.Lock()
	r.memory.cutDue = true
	r.memory.mu.Unlock()
	hMem := r.model.hold(jobspec.RoleStoryMemory)
	r.act("look")
	<-hMem.started

	during := r.screen("more-actions-control,send-control")
	if !strings.Contains(during, `id="stop-btn"`) || strings.Contains(during, `id="submit-btn"`) ||
		!strings.Contains(during, `id="more-actions-btn"`) || !strings.Contains(during, " disabled>") {
		t.Fatalf("during memory writer: %s", during)
	}

	r.stop()
	close(hMem.release)
	r.obs.waitOne(jobspec.ActLateAnswer)

	after := r.screen("more-actions-control,send-control")
	if !strings.Contains(after, `id="submit-btn"`) || strings.Contains(after, `id="stop-btn"`) || strings.Contains(after, " disabled>") {
		t.Fatalf("after stop: %s", after)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 18
func TestWhileStoryMemoryWriterRunsStatusShowsMemoryWithoutStoryMemoryLine(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	r.memory.mu.Lock()
	r.memory.cutDue = true
	r.memory.mu.Unlock()
	hMem := r.model.hold(jobspec.RoleStoryMemory)
	r.act("look")
	<-hMem.started

	if st := r.screen("status-display"); !strings.Contains(st, "Writing the story memory…") {
		t.Fatalf("status-display missing memory label: %s", st)
	}
	log := r.screen("story-log")
	if strings.Contains(log, "story-memory-line") || strings.Contains(log, "Writing the story memory…") {
		t.Fatalf("story-log must not duplicate memory line: %s", log)
	}
	pendingIdx := strings.LastIndex(log, `data-pending="input"`)
	if pendingIdx < 0 || !strings.Contains(log[pendingIdx:], "look") {
		t.Fatalf("story-log missing pending input row: %s", log)
	}

	r.stop()
	close(hMem.release)
	r.obs.waitOne(jobspec.ActLateAnswer)
	if afterStop := r.screen("story-log"); strings.Contains(afterStop, "story-memory-line") {
		t.Fatalf("stopped job left story-memory-line: %s", afterStop)
	}

	hNarr := r.model.hold(jobspec.RoleNarrator)
	r.act("listen")
	<-hNarr.started
	if narrLog := r.screen("story-log"); strings.Contains(narrLog, "story-memory-line") {
		t.Fatalf("narrator call showed story-memory-line: %s", narrLog)
	}
	close(hNarr.release)
	r.obs.waitIdle(context.Background(), r.engine, r.jid)
}

// [docs/specs/dashboard.md] SCENARIO: 22
func TestWhileDraftJobRunsStopReplacesSendAndLocksMoreActions(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	r.act("look")
	r.obs.waitIdle(context.Background(), r.engine, r.jid)
	msgs := r.story()
	lastID := msgs[len(msgs)-1].ID

	hDraft := r.model.hold(jobspec.RoleNarrator)
	if rep := r.engine.Rewrite(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, lastID, "Shorter"); rep.Refusal != nil {
		t.Fatalf("rewrite refused: %+v", rep.Refusal)
	}
	<-hDraft.started

	during := r.screen(allActionControlParts)
	if !strings.Contains(during, `id="stop-btn"`) || strings.Contains(during, `id="submit-btn"`) ||
		!strings.Contains(during, `hx-post="/status/reset-busy"`) || !strings.Contains(during, `id="more-actions-btn"`) ||
		!strings.Contains(during, `id="autoplay-btn"`) || strings.Contains(during, `<template data-part="autoplay-controls"><button`) {
		t.Fatalf("during draft: %s", during)
	}
	if strings.Count(during, " disabled>") < 2 {
		t.Fatalf("more-actions and autoplay must both be disabled: %s", during)
	}

	close(hDraft.release)
	r.obs.waitIdle(context.Background(), r.engine, r.jid)
	after := r.screen(allActionControlParts)
	if !strings.Contains(after, `id="submit-btn"`) || strings.Contains(after, `id="stop-btn"`) || strings.Contains(after, " disabled>") {
		t.Fatalf("after draft: %s", after)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 23
func TestSendAndMoreActionsEnableBesideStopDuringOptionsTail(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	r.enableOptionsAlwaysOn()

	hOpts := r.model.hold(jobspec.RoleOptions)
	r.act("look")
	<-hOpts.started

	during := r.screen(allActionControlParts)
	submitIdx := strings.Index(during, `id="submit-btn"`)
	stopIdx := strings.Index(during, `id="stop-btn"`)
	if submitIdx < 0 || stopIdx < submitIdx || !strings.Contains(during, `hx-post="/status/reset-busy"`) ||
		strings.Contains(during, "Generating…") {
		t.Fatalf("send-control during options tail: %s", during)
	}
	moreActions := templatePart(t, during, "more-actions-control")
	if !strings.Contains(moreActions, `id="more-actions-btn"`) || strings.Contains(moreActions, "disabled") {
		t.Fatalf("more-actions should be enabled: %s", moreActions)
	}
	autoplayStart := templatePart(t, during, "autoplay-start-control")
	if !strings.Contains(autoplayStart, `id="autoplay-btn"`) || !strings.Contains(autoplayStart, `disabled>Start</button>`) {
		t.Fatalf("autoplay should stay disabled: %s", autoplayStart)
	}
	if st := r.screen("status-display"); !strings.Contains(st, "Generating options…") {
		t.Fatalf("status during options tail: %s", st)
	}

	r.stop()
	close(hOpts.release)
	r.obs.waitOne(jobspec.ActLateAnswer)

	after := r.screen(allActionControlParts)
	if !strings.Contains(after, `id="submit-btn"`) || strings.Contains(after, `id="stop-btn"`) || strings.Contains(after, " disabled>") {
		t.Fatalf("after stop: %s", after)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 25
func TestFailedSecondJobDuringTailSurfacesFailureImmediately(t *testing.T) {
	t.Parallel()
	r := newDashRig(t)
	r.enableOptionsAlwaysOn()

	hOpts := r.model.hold(jobspec.RoleOptions)
	r.act("look")
	<-hOpts.started

	r.model.mu.Lock()
	r.model.narrReplies = append(r.model.narrReplies, struct {
		text string
		err  error
	}{err: &jobspec.CallError{Failure: jobspec.CallOther, Detail: "second job failed"}})
	r.model.mu.Unlock()
	r.act("listen")
	r.obs.waitOne(jobspec.ActWriteFails)

	got := r.screen("status-display,send-control,story-log")
	if !strings.Contains(got, `data-status="failed"`) {
		t.Fatalf("status-display should show failed: %s", got)
	}
	sendPart, _, _ := strings.Cut(got, `<template data-part="story-log"`)
	_, sendPart, _ = strings.Cut(sendPart, `<template data-part="send-control">`)
	if !strings.Contains(sendPart, `id="submit-btn"`) || !strings.Contains(sendPart, `id="stop-btn"`) || strings.Contains(sendPart, " disabled>") {
		t.Fatalf("send-control should keep enabled submit beside stop: %s", sendPart)
	}
	if strings.Contains(got, "data-pending") {
		t.Fatalf("story-log should have no pending row: %s", got)
	}

	close(hOpts.release)
	r.obs.waitIdle(context.Background(), r.engine, r.jid)
	if finalStatus := r.screen("status-display"); !strings.Contains(finalStatus, `data-status="failed"`) {
		t.Fatalf("failure line must remain after tail finishes: %s", finalStatus)
	}
}

// [docs/specs/dashboard.md] SCENARIO: 4
func TestStopAtEachModelCallLeavesTheRecordsOfTheStepReached(t *testing.T) {
	t.Parallel()
	oneShotTriggerSeed := func(s *ports.Shipped) {
		s.Worlds[0].Triggers = []world.Trigger{{
			Key:       "alarm",
			Repeat:    false,
			Narration: &world.TriggerNarration{Name: "Alarm", Direction: "Ring."},
		}}
	}

	t.Run("narration at narrator", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		h := r.model.hold(jobspec.RoleNarrator)
		r.act("look")
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Generating narration…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		if st := r.screen("status-display"); !strings.Contains(st, `data-status="idle"`) {
			t.Fatalf("after stop: %s", st)
		}
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		if len(r.story()) != 1 {
			t.Fatalf("expected only opening message, got %d", len(r.story()))
		}
	})

	t.Run("narration at quantifier", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, harness.TwoRoomsSeed(false))
		r.model.mu.Lock()
		r.model.quantReplies = append(r.model.quantReplies, struct {
			res jobspec.QuantifierResult
			err error
		}{res: jobspec.QuantifierResult{Room: "room2"}})
		r.model.mu.Unlock()
		h := r.model.hold(jobspec.RoleQuantifier)
		r.act("look")
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Quantifying…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs := r.story()
		if len(msgs) != 3 || msgs[2].Swipes[0].State.CurrentRoomID != "room_1" {
			t.Fatalf("expected Input+Narration in room_1 without room move, got %+v", msgs)
		}
	})

	t.Run("narration at options", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, harness.TwoRoomsSeed(false))
		r.enableOptionsAlwaysOn()
		r.mock.Queue("quantifier", harness.QuantifierResult("room2", ""))
		h := r.model.hold(jobspec.RoleOptions)
		r.act("look")
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Generating options…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs := r.story()
		if len(msgs) != 3 || msgs[2].Swipes[0].State.CurrentRoomID != "room2" {
			t.Fatalf("expected Input+Narration arrived in room2, got %+v", msgs)
		}
		dock, _ := r.store.Dock(context.Background(), r.game)
		if len(dock.Offered) != 0 {
			t.Fatalf("stopped options should not populate dock: %+v", dock)
		}
	})

	t.Run("narration at cut story memory", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		r.memory.mu.Lock()
		r.memory.cutDue = true
		r.memory.mu.Unlock()
		h := r.model.hold(jobspec.RoleStoryMemory)
		r.act("look")
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Writing the story memory…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		if len(r.story()) != 1 {
			t.Fatalf("expected no message of job, got %d", len(r.story()))
		}
	})

	t.Run("narration at write ahead story memory", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, harness.TwoRoomsSeed(false))
		r.memory.mu.Lock()
		r.memory.waDue = true
		r.memory.mu.Unlock()
		r.mock.Queue("quantifier", harness.QuantifierResult("room2", ""))
		h := r.model.hold(jobspec.RoleStoryMemory)
		r.act("look")
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Writing the story memory…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs := r.story()
		if len(msgs) != 3 || msgs[2].Swipes[0].State.CurrentRoomID != "room2" {
			t.Fatalf("expected Input+Narration in room2, got %+v", msgs)
		}
		entries, err := r.store.MemoryEntries(context.Background(), r.game)
		if err != nil || len(entries) != 0 {
			t.Fatalf("expected zero memory entries saved, got %d (err=%v): %+v", len(entries), err, entries)
		}
	})

	t.Run("impersonate at narrator", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		h := r.model.hold(jobspec.RoleNarrator)
		if rep := r.engine.Send(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, jobspec.Action{Kind: jobspec.Impersonate}); rep.Refusal != nil {
			t.Fatal(rep.Refusal)
		}
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Writing an Impersonate Input…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		if len(r.story()) != 1 {
			t.Fatalf("expected no message of job, got %d", len(r.story()))
		}
	})

	t.Run("impersonate at quantifier", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		h := r.model.hold(jobspec.RoleQuantifier)
		if rep := r.engine.Send(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, jobspec.Action{Kind: jobspec.Impersonate}); rep.Refusal != nil {
			t.Fatal(rep.Refusal)
		}
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Quantifying…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs := r.story()
		if len(msgs) != 2 || msgs[1].Kind != story.MessageImpersonateInput {
			t.Fatalf("expected Impersonate Input only, got %+v", msgs)
		}
	})

	t.Run("event at event narrator", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, oneShotTriggerSeed)
		h := r.model.hold(jobspec.RoleNarrator)
		r.model.mu.Lock()
		r.model.holds[jobspec.RoleNarrator] = []*callHold{newHold(), h}
		r.model.mu.Unlock()
		close(r.model.holds[jobspec.RoleNarrator][0].release)
		r.act("look")
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Generating event…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs := r.story()
		if len(msgs) != 3 || msgs[2].Kind != story.MessageNarration {
			t.Fatalf("expected Input+Narration without event, got %+v", msgs)
		}
		if slices.Contains(msgs[2].Swipes[0].State.FiredTriggers, "alarm") {
			t.Fatalf("stopping before event narration should not mark trigger fired: %+v", msgs[2].Swipes[0].State)
		}
	})

	t.Run("event at quantifier", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, harness.TwoRoomsSeed(false), oneShotTriggerSeed)
		r.mock.Queue("quantifier",
			harness.QuantifierResult("", ""),
			harness.QuantifierResult("room2", ""),
		)
		h1 := newHold()
		close(h1.release)
		h2 := r.model.hold(jobspec.RoleQuantifier)
		r.model.mu.Lock()
		r.model.holds[jobspec.RoleQuantifier] = []*callHold{h1, h2}
		r.model.mu.Unlock()
		r.act("look")
		<-h2.started
		if st := r.screen("status-display"); !strings.Contains(st, "Quantifying…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h2.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs := r.story()
		if len(msgs) != 4 || msgs[1].Kind != story.MessageTypedInput || msgs[2].Kind != story.MessageNarration || msgs[3].Kind != story.MessageEventNarration {
			t.Fatalf("expected Input+Narration+EventNarration, got %+v", msgs)
		}
		if slices.Contains(msgs[2].Swipes[0].State.FiredTriggers, "alarm") {
			t.Fatalf("triggering narration should not yet list alarm fired: %+v", msgs[2].Swipes[0].State)
		}
		evState := msgs[3].Swipes[0].State
		if !slices.Contains(evState.FiredTriggers, "alarm") || evState.CurrentRoomID != "room_1" {
			t.Fatalf("expected event narration with alarm fired and no room move from stopped analysis, got %+v", evState)
		}
	})

	t.Run("draft at draft call", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t)
		r.act("look")
		r.obs.waitIdle(context.Background(), r.engine, r.jid)
		msgs := r.story()
		lastID := msgs[len(msgs)-1].ID
		h := r.model.hold(jobspec.RoleNarrator)
		if rep := r.engine.Rewrite(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, lastID, "Shorter"); rep.Refusal != nil {
			t.Fatal(rep.Refusal)
		}
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Writing a Draft…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		chats, _ := r.store.RewriteChats(context.Background(), r.game)
		if len(chats[lastID].Requests) != 1 || len(chats[lastID].Requests[0].Drafts) != 0 {
			t.Fatalf("expected request with no draft, got %+v", chats[lastID])
		}
	})

	t.Run("draft use at quantifier", func(t *testing.T) {
		t.Parallel()
		r := newDashRig(t, harness.TwoRoomsSeed(false))
		r.act("look")
		r.obs.waitIdle(context.Background(), r.engine, r.jid)
		msgs := r.story()
		lastID := msgs[len(msgs)-1].ID
		var draftID ident.DraftID
		if err := r.store.Update(context.Background(), r.game, func(tx ports.GameTx) error {
			reqID, err := tx.AddChatRequest(lastID, "Shorter")
			if err != nil {
				return err
			}
			draftID, err = tx.StoreDraft(lastID, reqID, "Brief draft.", nil)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		r.model.mu.Lock()
		r.model.quantReplies = append(r.model.quantReplies, struct {
			res jobspec.QuantifierResult
			err error
		}{res: jobspec.QuantifierResult{Room: "room2"}})
		r.model.mu.Unlock()
		h := r.model.hold(jobspec.RoleQuantifier)
		if rep := r.engine.DraftUse(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, lastID, draftID); rep.Refusal != nil {
			t.Fatal(rep.Refusal)
		}
		<-h.started
		if st := r.screen("status-display"); !strings.Contains(st, "Quantifying…") {
			t.Fatalf("status: %s", st)
		}
		r.stop()
		close(h.release)
		r.obs.waitOne(jobspec.ActLateAnswer)
		msgs = r.story()
		last := msgs[len(msgs)-1]
		if len(last.Swipes) != 2 || last.ActiveSwipeIndex != 1 || last.Swipes[1].Text != "Brief draft." || last.Swipes[1].State.CurrentRoomID != "room_1" {
			t.Fatalf("expected draft swipe without room move, got %+v", last)
		}
		if rep := r.engine.SwitchSwipe(context.Background(), jobspec.GameRef{Kind: jobspec.NamesGame, Game: r.jid}, lastID, 1); rep.Refusal != nil {
			t.Fatal(rep.Refusal)
		}
		chats, _ := r.store.RewriteChats(context.Background(), r.game)
		if !chats[lastID].Requests[0].Drafts[0].Used {
			t.Fatalf("expected draft marked used: %+v", chats[lastID])
		}
	})
}

// [docs/specs/dashboard.md] SCENARIO: 29
func TestStatusElementMarksLastJobEndAndClearsOnClearingEvents(t *testing.T) {
	t.Parallel()
	a := harness.New(t)
	ctx := context.Background()

	requireMark := func(want string) {
		t.Helper()
		st := a.Status()
		if want == "" {
			if strings.Contains(st, "data-last-job-end") {
				t.Fatalf("expected no data-last-job-end, got: %s", st)
			}
			return
		}
		if !strings.Contains(st, `data-last-job-end="`+want+`"`) {
			t.Fatalf("expected data-last-job-end=%q, got: %s", want, st)
		}
	}

	requireMark("")

	// Narration Job succeeds -> done; Delete clears.
	a.Model.Queue("narration", mock.Reply{Text: "First room."})
	a.Run("look")
	requireMark("done")
	rows := a.Rows()
	lastID := strconv.FormatInt(int64(rows[len(rows)-1].ID), 10)
	if rec := a.Post("/history/delete", url.Values{"message": {lastID}}); rec.Code != 200 {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body)
	}
	requireMark("")

	// /options Job succeeds -> done; Continue + Retry sets done; Swipe switch clears.
	a.Model.Queue("options", mock.Reply{Text: "<Option>Wait</Option>"})
	a.Run("/options")
	requireMark("done")
	a.Model.Queue("narration", mock.Reply{Text: "Wind blows."})
	a.Run("")
	requireMark("done")
	rows = a.Rows()
	lastID = strconv.FormatInt(int64(rows[len(rows)-1].ID), 10)
	a.Model.Queue("narration", mock.Reply{Text: "Retried."})
	if rec := a.Post("/swipe/new", url.Values{"message": {lastID}}); rec.Code != 200 {
		t.Fatalf("retry = %d %s", rec.Code, rec.Body)
	}
	a.Done()
	requireMark("done")
	if rec := a.Post("/message/"+lastID+"/swipe/0", nil); rec.Code != 200 {
		t.Fatalf("swipe switch = %d %s", rec.Code, rec.Body)
	}
	requireMark("")

	// /options Job fails at Options call -> failed (even though data-status is idle).
	a.Model.Queue("options", mock.Reply{Err: errors.New("options error")}, mock.Reply{Err: errors.New("options error")})
	a.Run("/options")
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, `data-last-job-end="failed"`) {
		t.Fatalf("failed /options status = %s", st)
	}

	// Stop while idle clears the mark; Autoplay start clears it while running, then sets done.
	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		t.Fatalf("idle stop = %d %s", rec.Code, rec.Body)
	}
	requireMark("")
	gate := make(chan struct{})
	a.Model.Queue("narration", mock.Reply{Gate: gate, Text: "Autoplay scene."})
	if rec := a.Post("/autoplay", url.Values{"cycles": {"1"}}); rec.Code != 200 {
		close(gate)
		t.Fatalf("autoplay = %d %s", rec.Code, rec.Body)
	}
	<-a.Model.Started()
	requireMark("")
	close(gate)
	a.Done()
	requireMark("done")

	// Stop while a Job runs -> stopped; new Job clears it while running.
	releaseHeld := a.Held("held action", mock.Reply{Text: "Too late."})
	if rec := a.Post("/status/reset-busy", nil); rec.Code != 200 {
		releaseHeld()
		t.Fatalf("busy stop = %d %s", rec.Code, rec.Body)
	}
	releaseHeld()
	a.WaitLate(1)
	requireMark("stopped")

	releaseNext := a.Held("check clear", mock.Reply{Text: "Running."})
	requireMark("")
	releaseNext()
	a.Done()
	requireMark("done")

	// Job failing before its text save with normal failure-line saving -> failed.
	a.Model.Queue("narration", mock.Reply{Err: errors.New("model down")})
	a.Run("fail saved")
	if st := a.Status(); !strings.Contains(st, `data-status="failed"`) || !strings.Contains(st, `data-last-job-end="failed"`) {
		t.Fatalf("saved failure status = %s", st)
	}

	// Failed Job whose failure line save fails -> failed; Reset clears.
	releaseFail := a.Held("fail unsaved", mock.Reply{Err: errors.New("model down")})
	a.Faults.Fail("SetFailure", errors.New("disk full"))
	releaseFail()
	a.Done()
	if st := a.Status(); !strings.Contains(st, `data-status="idle"`) || !strings.Contains(st, `data-last-job-end="failed"`) {
		t.Fatalf("unsaved failure line status = %s", st)
	}
	if rec := a.Post("/reset", nil); rec.Code != 200 {
		t.Fatalf("reset = %d %s", rec.Code, rec.Body)
	}
	newID, ok, err := a.Games.Initial(ctx)
	if err != nil || !ok {
		t.Fatalf("initial after reset = (%d, %v, %v)", newID, ok, err)
	}
	a.Game = newID
	requireMark("")

	t.Run("tail job does not clobber newer failure or newer job mark", func(t *testing.T) {
		t.Parallel()
		ctx := context.Background()

		// Tail Job finishes normally after a newer Job failed -> mark stays "failed".
		r1 := newDashRig(t)
		r1.memory.mu.Lock()
		r1.memory.waDue = true
		r1.memory.mu.Unlock()
		hMem1 := r1.model.hold(jobspec.RoleStoryMemory)
		r1.act("look")
		<-hMem1.started

		r1.model.mu.Lock()
		r1.model.narrReplies = append(r1.model.narrReplies, struct {
			text string
			err  error
		}{err: &jobspec.CallError{Failure: jobspec.CallOther, Detail: "second job failed"}})
		r1.model.mu.Unlock()
		r1.act("listen")
		r1.obs.waitOne(jobspec.ActWriteFails)
		if st := r1.screen("status-display"); !strings.Contains(st, `data-last-job-end="failed"`) {
			close(hMem1.release)
			t.Fatalf("after newer failure = %s", st)
		}

		close(hMem1.release)
		r1.obs.waitIdle(ctx, r1.engine, r1.jid)
		if st := r1.screen("status-display"); !strings.Contains(st, `data-last-job-end="failed"`) {
			t.Fatalf("tail job clobbered newer failure mark: %s", st)
		}

		// Superseded tail finishes while a newer Job is running -> stays cleared, then sets "done".
		r2 := newDashRig(t)
		r2.memory.mu.Lock()
		r2.memory.waDue = true
		r2.memory.mu.Unlock()
		hMem2 := r2.model.hold(jobspec.RoleStoryMemory)
		r2.act("look")
		<-hMem2.started

		hNarr2 := r2.model.hold(jobspec.RoleNarrator)
		r2.act("listen")
		<-hNarr2.started
		close(hMem2.release)
		r2.obs.waitOne(jobspec.ActWriteAheadDone)
		if st := r2.screen("status-display"); strings.Contains(st, "data-last-job-end") {
			close(hNarr2.release)
			t.Fatalf("superseded tail marked while newer job runs: %s", st)
		}

		close(hNarr2.release)
		r2.obs.waitIdle(ctx, r2.engine, r2.jid)
		if st := r2.screen("status-display"); !strings.Contains(st, `data-last-job-end="done"`) {
			t.Fatalf("after newer job finishes = %s", st)
		}
	})
}
