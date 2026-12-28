package jobs

import (
	"context"
	"errors"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (e *Engine) begin(ctx context.Context, ref jobspec.GameRef, r jobspec.Request) (*gameState, *jobspec.Reply) {
	if e.closed {
		rep := e.closedRefusal(r)
		return nil, &rep
	}
	active, ok, rep := e.activeGame(ctx)
	if rep != nil {
		return nil, rep
	}
	if !ok {
		r := e.refuse(400, jobspec.ReasonNoGame, jobspec.NoActiveGame)
		return nil, &r
	}
	switch ref.Kind {
	case jobspec.NamesNothing:
	case jobspec.NamesGame:
		if ref.Game != active {
			rep := e.staleRefusal(ref.Game.String(), r)
			return nil, &rep
		}
	case jobspec.NamesNoGame:
		rep := e.staleRefusal("", r)
		return nil, &rep
	}
	return e.state(active), nil
}

func (e *Engine) idleLast(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID, needDraft bool, r jobspec.Request) (*gameState, *jobspec.Reply) {
	if last == 0 {
		rep := e.noMessage(r)
		return nil, &rep
	}
	if needDraft && draft == 0 {
		rep := e.invalid(r, noDraft)
		return nil, &rep
	}
	e.mu.Lock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		e.mu.Unlock()
		return nil, rep
	}
	if g.busy() {
		rep := e.busyRefusal(g, r)
		e.mu.Unlock()
		return nil, &rep
	}
	return g, nil
}

func (e *Engine) idleLastMsg(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID, needDraft bool, r jobspec.Request) (*gameState, jobspec.Story, jobspec.Message, *jobspec.Reply) {
	g, rep := e.idleLast(ctx, ref, last, draft, needDraft, r)
	if rep != nil {
		return nil, nil, jobspec.Message{}, rep
	}
	story, err := e.store.Story(ctx, g.id)
	if err != nil {
		e.mu.Unlock()
		rep := e.notSaved(r, err)
		return nil, nil, jobspec.Message{}, &rep
	}
	msg, rep := e.lastIs(story, last, r)
	if rep != nil {
		e.mu.Unlock()
		return nil, nil, jobspec.Message{}, rep
	}
	return g, story, msg, nil
}

type prepared struct {
	game     jobspec.Game
	settings jobspec.Settings
	story    jobspec.Story
}

// prepare reads accept-time state and snapshots the Game settings once (R26, G40).
func (e *Engine) prepare(ctx context.Context, g *gameState, fail func(*jobspec.FailureLine) jobspec.Reply) (prepared, *jobspec.Reply) {
	var p prepared
	var err error
	if p.game, err = e.store.Game(ctx, g.id); err != nil {
		rep := fail(missingFrom(err, jobspec.RecordGame))
		return p, &rep
	}
	if p.settings, err = e.store.Settings(ctx, g.id); err != nil {
		rep := fail(missingFrom(err, jobspec.RecordGame))
		return p, &rep
	}
	if p.story, err = e.store.Story(ctx, g.id); err != nil {
		rep := fail(missingFrom(err, jobspec.RecordStory))
		return p, &rep
	}
	return p, nil
}

func (e *Engine) prepareLast(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, r jobspec.Request) (*gameState, prepared, jobspec.Message, *jobspec.Reply) {
	g, rep := e.idleLast(ctx, ref, last, 0, false, r)
	if rep != nil {
		return nil, prepared{}, jobspec.Message{}, rep
	}
	p, rep := e.prepare(ctx, g, func(l *jobspec.FailureLine) jobspec.Reply { return e.accept500(ctx, g, l) })
	if rep != nil {
		e.mu.Unlock()
		return nil, prepared{}, jobspec.Message{}, rep
	}
	msg, rep := e.lastIs(p.story, last, r)
	if rep != nil {
		e.mu.Unlock()
		return nil, prepared{}, jobspec.Message{}, rep
	}
	return g, p, msg, nil
}

func lastMessageID(s jobspec.Story) jobspec.MessageID {
	var maxID jobspec.MessageID
	for _, m := range s {
		if m.ID > maxID {
			maxID = m.ID
		}
	}
	return maxID
}

func (e *Engine) acceptJob(ctx context.Context, g *gameState, j *job, r jobspec.Request, act string, fields observe.Fields, story jobspec.Story, extra func(jobspec.Tx) error) jobspec.Reply {
	if e.closed {
		j.cancel()
		return e.closedRefusal(r)
	}
	j.baseLastID = lastMessageID(story)
	err := e.update(ctx, g, func(tx jobspec.Tx) error {
		if err := tx.SetFailure(ctx, g.id, nil); err != nil {
			return err
		}
		if extra != nil {
			return extra(tx)
		}
		return nil
	})
	if err != nil {
		j.cancel()
		return e.notSaved(r, err)
	}
	wasBusy := g.busy()
	g.add(j)
	e.report(act, fields)
	if !wasBusy {
		e.reportGameLife(observe.ActJobStart, observe.Fields{observe.FieldGame: g.id.String()})
	}
	e.start(j)
	return e.answer()
}

func (e *Engine) lastIs(story jobspec.Story, id jobspec.MessageID, r jobspec.Request) (jobspec.Message, *jobspec.Reply) {
	if len(story) == 0 || story[len(story)-1].ID != id {
		rep := e.lastChanged(r)
		return jobspec.Message{}, &rep
	}
	return story[len(story)-1], nil
}

func findDraft(chat []jobspec.RewriteRequest, id jobspec.DraftID) (int, int, bool) {
	for ri, rq := range chat {
		for di, d := range rq.Drafts {
			if d.ID == id {
				return ri, di, true
			}
		}
	}
	return 0, 0, false
}

func offersRetrigger(s jobspec.Story) bool {
	if len(s) == 0 {
		return false
	}
	m := s[len(s)-1]
	return m.HasEvent && story.HasRetrigger(m.Kind)
}

func (e *Engine) jobFields(g *gameState, j *job) observe.Fields {
	return observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldJob: j.id, jobspec.FieldWriteAhead: j.wa}
}

// Send sends an Action (R1, R3, R5, R6, R13, R18, R24, R26).
func (e *Engine) Send(ctx context.Context, ref jobspec.GameRef, a jobspec.Action) jobspec.Reply {
	const r = jobspec.RequestAction
	e.mu.Lock()
	defer e.mu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	if g.sendHeld() {
		return e.busyRefusal(g, r)
	}
	blank, added := strings.TrimSpace(a.Text) == "", 1
	kind, step := kindAct, jobspec.StepWrite
	switch a.Kind {
	case jobspec.Typed:
		if blank {
			// A blank typed Action is a Continue.
			a = jobspec.Action{Kind: jobspec.Continue}
		} else {
			added = 2
		}
	case jobspec.Guide:
		if blank {
			return e.invalid(r, guideBlank)
		}
	case jobspec.Continue:
		a.Text = ""
	case jobspec.Impersonate:
		kind = kindImp
	case jobspec.Options:
		kind, step, added = kindOpts, jobspec.StepOptions, 0
	default:
		return e.invalid(r, unknownKind)
	}
	p, rep := e.prepare(ctx, g, func(l *jobspec.FailureLine) jobspec.Reply { return e.accept500(ctx, g, l) })
	if rep != nil {
		return *rep
	}
	if a.Kind == jobspec.Options {
		hasText, err := e.store.StoryHasText(ctx, g.id)
		if err != nil {
			return e.accept500(ctx, g, missingFrom(err, jobspec.RecordStory))
		}
		if len(p.story) == 0 || !hasText {
			return e.invalid(r, noScene)
		}
	} else if len(p.story) == 0 {
		return e.invalid(r, storyEmpty)
	}
	j := e.makeJob(g, kind, step, p.settings)
	j.action, j.inp = a, a.Kind == jobspec.Typed
	j.fire, j.tgtKind = a.Kind != jobspec.Options, jobspec.KindNarration
	if a.Kind != jobspec.Options {
		j.wa = e.writeAheadDue(ctx, g.id, p.story, added, len(p.story), p.settings)
	}
	f := observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldKind: string(a.Kind), jobspec.FieldJob: j.id, jobspec.FieldWriteAhead: j.wa}
	return e.acceptJob(ctx, g, j, r, jobspec.ActSendAccept, f, p.story, nil)
}

// Retry redoes the last Message as a new Swipe (R14, R15, R16).
func (e *Engine) Retry(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestRetry
	g, p, msg, rep := e.prepareLast(ctx, ref, last, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if !story.HasRetry(msg.Kind) {
		return e.invalid(r, inputNoRetry)
	}
	step := jobspec.StepWrite
	if msg.Kind == jobspec.KindEvent {
		step = jobspec.StepEvent
	}
	j := e.makeJob(g, kindRetry, step, p.settings)
	j.tgtKind, j.target, j.lastKind = msg.Kind, msg.ID, msg.Kind
	j.fire = story.HasRetrigger(msg.Kind)
	j.wa = e.writeAheadDue(ctx, g.id, p.story, 0, len(p.story)-1, p.settings)
	return e.acceptJob(ctx, g, j, r, jobspec.ActRetryAccept, e.jobFields(g, j), p.story, nil)
}

// Retrigger writes the event Narration of the last Narration again (R17).
func (e *Engine) Retrigger(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestRetrigger
	g, p, msg, rep := e.prepareLast(ctx, ref, last, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	switch {
	case msg.Kind == jobspec.KindInput:
		return e.invalid(r, lastIsInput)
	case msg.Kind == jobspec.KindEvent:
		return e.invalid(r, lastIsEvent)
	case !offersRetrigger(p.story):
		return e.invalid(r, noEventRecord)
	}
	j := e.makeJob(g, kindRetrigger, jobspec.StepEvent, p.settings)
	j.tgtKind, j.target, j.lastKind, j.ev = msg.Kind, msg.ID, msg.Kind, true
	j.wa = e.writeAheadDue(ctx, g.id, p.story, 1, len(p.story), p.settings)
	return e.acceptJob(ctx, g, j, r, jobspec.ActRetriggerAccept, e.jobFields(g, j), p.story, nil)
}

// Rewrite starts a Draft Job with a request of the player (R20, R20b).
func (e *Engine) Rewrite(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, request string) jobspec.Reply {
	return e.draftStart(ctx, ref, last, request, false)
}

// AnotherDraft starts a Draft Job for the last request of the chat (R20, R20b).
func (e *Engine) AnotherDraft(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	return e.draftStart(ctx, ref, last, "", true)
}

func (e *Engine) draftStart(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, request string, again bool) jobspec.Reply {
	r := jobspec.RequestRewrite
	if again {
		r = jobspec.RequestAnotherDraft
	}
	g, p, msg, rep := e.prepareLast(ctx, ref, last, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if again {
		if len(msg.Chat) == 0 {
			return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftNoRequest)
		}
		request = msg.Chat[len(msg.Chat)-1].Text
	} else if strings.TrimSpace(request) == "" {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftRequestEmpty)
	}
	if _, err := e.store.CheckStartState(ctx, g.id, true); err != nil {
		return e.accept500(ctx, g, startStateLine(err))
	}
	j := e.makeJob(g, kindDraft, jobspec.StepWrite, p.settings)
	j.tgtKind, j.target, j.lastKind, j.action = msg.Kind, msg.ID, msg.Kind, jobspec.Action{Text: request}
	var extra func(jobspec.Tx) error
	if !again {
		extra = func(tx jobspec.Tx) error { return tx.AddChatRequest(ctx, g.id, msg.ID, request) }
	}
	f := observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldJob: j.id, jobspec.FieldAgain: again}
	return e.acceptJob(ctx, g, j, r, jobspec.ActDraftAccept, f, p.story, extra)
}

// DraftShow shows a Draft of the last request (R20b). It changes nothing the model holds.
func (e *Engine) DraftShow(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID) jobspec.Reply {
	const r = jobspec.RequestDraftShow
	g, _, msg, rep := e.idleLastMsg(ctx, ref, last, draft, true, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	ri, _, found := findDraft(msg.Chat, draft)
	if !found {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftNotShown)
	}
	if ri != len(msg.Chat)-1 {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftOldRequest)
	}
	if err := e.update(ctx, g, func(tx jobspec.Tx) error {
		return tx.ShowDraft(ctx, g.id, msg.ID, draft)
	}); err != nil {
		return e.notSaved(r, err)
	}
	return e.answer()
}

// DraftUse makes the Draft a Swipe at once and starts a Job when required (R21, G32, G35).
func (e *Engine) DraftUse(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID) (reply jobspec.Reply) {
	const r = jobspec.RequestDraftUse
	g, rep := e.idleLast(ctx, ref, last, draft, true, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	accepted := false
	defer func() {
		if p := recover(); p != nil {
			if accepted {
				reply = e.answer()
				return
			}
			reply = e.useFails(ctx, g, internalLine(p))
		}
	}()
	fail := func(l *jobspec.FailureLine) jobspec.Reply { return e.useFails(ctx, g, l) }
	p, rep := e.prepare(ctx, g, fail)
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(p.story, last, r)
	if rep != nil {
		return *rep
	}
	ri, di, found := findDraft(msg.Chat, draft)
	if !found {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftNotUsed)
	}
	if msg.Chat[ri].Drafts[di].Used {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftAlreadySwipe)
	}
	onInput := msg.Kind == jobspec.KindInput
	worldSnap, startErr := e.store.CheckStartState(ctx, g.id, !onInput)
	if !onInput && startErr != nil {
		return fail(startStateLine(startErr))
	}
	wa := e.writeAheadDue(ctx, g.id, p.story, 0, len(p.story)-1, p.settings)
	if err := e.update(ctx, g, func(tx jobspec.Tx) error {
		if err := tx.DraftUse(ctx, g.id, msg.ID, draft, worldSnap); err != nil {
			return err
		}
		if onInput {
			return nil
		}
		return tx.SetFailure(ctx, g.id, nil)
	}); err != nil {
		return fail(lineFor(jobspec.FailInternal, failure.LineSaveFailed, errText(err)))
	}
	accepted = true
	if onInput && !wa {
		e.report(jobspec.ActUseAccept, gameF(g))
		return e.answer()
	}
	step := jobspec.StepQuantify
	if onInput {
		step = jobspec.StepWriteAhead
	}
	j := e.makeJob(g, kindUse, step, p.settings)
	j.tgtKind, j.target, j.lastKind, j.saved, j.wa = msg.Kind, msg.ID, msg.Kind, true, wa
	j.fire = story.HasRetrigger(msg.Kind)
	j.ev, j.narr = msg.Kind == jobspec.KindEvent, story.IsNarrationKind(msg.Kind)
	if j.narr {
		g.narrSeq, g.dockSeq = j.seq, 0
	}
	wasBusy := g.busy()
	g.add(j)
	e.report(jobspec.ActUseAccept, e.jobFields(g, j))
	if !wasBusy {
		e.reportGameLife(observe.ActJobStart, observe.Fields{observe.FieldGame: g.id.String()})
	}
	e.start(j)
	return e.answer()
}

// removeChatRequest writes the removal under e.mu. The caller checked that request is in the
// active Swipe's chat while e.mu was held, and every engine write takes e.mu, so the store
// cannot lose it before this update.
func (e *Engine) removeChatRequest(ctx context.Context, g *gameState, msg jobspec.Message, r jobspec.Request, request jobspec.RequestID) jobspec.Reply {
	if err := e.update(ctx, g, func(tx jobspec.Tx) error {
		return tx.RemoveChatRequest(ctx, g.id, msg.ID, request)
	}); err != nil {
		return e.notSaved(r, err)
	}
	return e.answer()
}

// RemoveChatRequest removes a request and every later request of the active Swipe's chat (R21b).
func (e *Engine) RemoveChatRequest(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, request jobspec.RequestID) jobspec.Reply {
	const r = jobspec.RequestRewriteRemove
	if request == 0 {
		return e.invalid(r, noRequest)
	}
	g, _, msg, rep := e.idleLastMsg(ctx, ref, last, 0, false, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	found := false
	for _, req := range msg.Chat {
		if req.ID == request {
			found = true
			break
		}
	}
	if !found {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.ChatRemoveNotFound)
	}
	return e.removeChatRequest(ctx, g, msg, r, request)
}

// ClearChat removes every request of the active Swipe's chat through RemoveChatRequest (R21b).
func (e *Engine) ClearChat(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestRewriteClear
	g, _, msg, rep := e.idleLastMsg(ctx, ref, last, 0, false, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if len(msg.Chat) == 0 {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.ChatClearEmpty)
	}
	return e.removeChatRequest(ctx, g, msg, r, msg.Chat[0].ID)
}

// Edit saves new text of a Message (R26).
// It refuses empty or whitespace-only text, and editing the last Narration clears the dock so
// offered Options no longer reflect superseded story text (reporting ActEditClearDock).
func (e *Engine) Edit(ctx context.Context, ref jobspec.GameRef, message jobspec.MessageID, text string) jobspec.Reply {
	const r = jobspec.RequestEdit
	g, rep := e.idleLast(ctx, ref, message, 0, false, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if err := story.ValidateEditText(text); err != nil {
		return e.invalid(r, editEmpty)
	}
	msgs, err := e.store.Story(ctx, g.id)
	if err != nil {
		return e.notSaved(r, err)
	}
	msg, found := pick(msgs, message)
	if !found {
		return e.invalid(r, msgNotFound)
	}
	clearOptions := len(msgs) > 0 && msgs[len(msgs)-1].ID == msg.ID && story.IsNarrationKind(msg.Kind)
	if err := e.update(ctx, g, func(tx jobspec.Tx) error {
		if err := tx.Edit(ctx, g.id, message, text); err != nil {
			return err
		}
		if clearOptions {
			d, derr := tx.Dock(ctx, g.id)
			if derr != nil {
				return derr
			}
			return tx.SetDock(ctx, g.id, jobspec.Dock{Failure: d.Failure})
		}
		return nil
	}); err != nil {
		return e.notSaved(r, err)
	}
	if clearOptions {
		g.dockSeq = 0
		e.report(jobspec.ActEditClearDock, gameF(g))
	}
	return e.answer()
}

func (e *Engine) clearDock(ctx context.Context, g *gameState, r jobspec.Request, act string, extra observe.Fields, change func(jobspec.Tx) error) jobspec.Reply {
	var offers bool
	err := e.update(ctx, g, func(tx jobspec.Tx) error {
		if err := change(tx); err != nil {
			return err
		}
		if err := tx.SetFailure(ctx, g.id, nil); err != nil {
			return err
		}
		if err := tx.SetDock(ctx, g.id, jobspec.Dock{}); err != nil {
			return err
		}
		s, err := tx.Story(ctx, g.id)
		offers = err == nil && offersRetrigger(s)
		return err
	})
	if err != nil {
		return e.notSaved(r, err)
	}
	g.dockSeq = 0
	fields := observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldOffersRetrigger: offers}
	for k, v := range extra {
		fields[k] = v
	}
	e.report(act, fields)
	return e.answer()
}

// Delete deletes the last Message with the Rewrite chats of all its Swipes (R5a, R19, R21a, R35).
func (e *Engine) Delete(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestDelete
	g, story, _, rep := e.idleLastMsg(ctx, ref, last, 0, false, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if len(story) < 2 {
		return e.invalid(r, keepOpening)
	}
	return e.clearDock(ctx, g, r, jobspec.ActRemoveLastMessage, nil, func(tx jobspec.Tx) error { return tx.DeleteLast(ctx, g.id) })
}

// SwitchSwipe makes another Swipe of the last Message the active one (R19, R35).
func (e *Engine) SwitchSwipe(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, swipe int) jobspec.Reply {
	const r = jobspec.RequestSwipeSwitch
	g, _, msg, rep := e.idleLastMsg(ctx, ref, last, 0, false, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if msg.Swipes < 2 || swipe < 1 || swipe > msg.Swipes {
		return e.invalid(r, jobspec.LineNoSuchSwipe)
	}
	return e.clearDock(ctx, g, r, jobspec.ActSwipeSwitch, observe.Fields{jobspec.FieldSwipe: swipe},
		func(tx jobspec.Tx) error { return tx.SwitchSwipe(ctx, g.id, msg.ID, swipe) })
}

// ChangeRoom moves the last Message to a Room that the player chose (R25, R25a). It runs no model
// call and fires no Trigger, and it keeps the dock and the failure line.
func (e *Engine) ChangeRoom(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, choice rules.RoomChoice) jobspec.Reply {
	const r = jobspec.RequestChangeRoom
	g, _, _, rep := e.idleLastMsg(ctx, ref, last, 0, false, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if err := e.store.SetRoom(ctx, g.id, choice); err != nil {
		return e.notSaved(r, err)
	}
	e.bump()
	return e.answer()
}

// SaveGameSettings saves the settings of a stored Game, which need not be the active one (R26). A
// Job or a run that holds Send refuses it before any other check; a tail does not.
func (e *Engine) SaveGameSettings(ctx context.Context, game jobspec.GameID, displayName string, chosen story.GameSettings) jobspec.Reply {
	const r = jobspec.RequestSaveGameSettings
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return e.closedRefusal(r)
	}
	if g := e.games[game]; g != nil && g.sendHeld() {
		e.reportGameLife(observe.ActSaveSettingsRefused, observe.Fields{observe.FieldGame: game.String()})
		return e.busyRefusal(g, r)
	}
	name, ok := story.ParseDisplayName(displayName)
	if !ok {
		return e.invalid(r, emptyName)
	}
	if err := e.store.SaveSettings(ctx, game, name, chosen); err != nil {
		return e.notSaved(r, err)
	}
	e.bump()
	e.report(jobspec.ActSaveGameSettings, observe.Fields{jobspec.FieldGame: game.String(), jobspec.FieldToggle: chosen.OptionsAlwaysOn})
	e.reportGameLife(observe.ActSaveSettings, observe.Fields{observe.FieldGame: game.String()})
	return e.answer()
}

// StartAutoplay starts a run (R23). The Budget is checked before the busy check.
func (e *Engine) StartAutoplay(ctx context.Context, ref jobspec.GameRef, cycles *int) jobspec.Reply {
	const r = jobspec.RequestStartAutoplay
	n := jobspec.DefaultAutoplayRun
	if cycles != nil {
		n = *cycles
	}
	if n < minBudget || n > maxBudget {
		return e.invalid(r, badBudget)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	if _, rep := e.prepare(ctx, g, func(l *jobspec.FailureLine) jobspec.Reply { return e.accept500(ctx, g, l) }); rep != nil {
		return *rep
	}
	if err := e.update(ctx, g, func(tx jobspec.Tx) error { return tx.SetFailure(ctx, g.id, nil) }); err != nil {
		return e.notSaved(r, err)
	}
	rn := &run{budget: n}
	g.run = rn
	e.report(jobspec.ActStartRun, observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldBudget: n})
	e.spawn(func() { e.runStep(g, rn) })
	return e.answer()
}

func (e *Engine) answer() jobspec.Reply {
	return jobspec.Reply{Revision: e.revision()}
}

func (e *Engine) refuse(status int, reason jobspec.Reason, lines ...string) jobspec.Reply {
	return jobspec.Reply{Revision: e.revision(), Refusal: &jobspec.Refusal{Status: status, Reason: reason, Lines: lines}}
}

func (e *Engine) busyRefusal(g *gameState, r jobspec.Request) jobspec.Reply {
	e.report(jobspec.ActRefused, observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldRequest: string(r)})
	return e.refuse(409, jobspec.ReasonBusy, jobspec.BusyLead+words(r)+".", jobspec.BusyWait)
}

func (e *Engine) staleRefusal(game string, r jobspec.Request) jobspec.Reply {
	e.report(jobspec.ActStaleRefused, observe.Fields{jobspec.FieldGame: game})
	return e.refuse(409, jobspec.ReasonStaleGame, jobspec.StaleLead+words(r)+".", jobspec.StaleWhy)
}

func (e *Engine) lastChanged(r jobspec.Request) jobspec.Reply {
	return e.refuse(409, jobspec.ReasonLastChanged, jobspec.LastChangedLead+words(r)+".", jobspec.LastChangedWhy)
}

func (e *Engine) noMessage(r jobspec.Request) jobspec.Reply {
	return e.refuse(400, jobspec.ReasonNoMessage, capital(words(r))+jobspec.NoMessageTail)
}

func (e *Engine) invalid(r jobspec.Request, why string) jobspec.Reply {
	return e.refuse(400, jobspec.ReasonInvalid, capital(words(r))+": "+why)
}

// notSaved answers a write that failed: 400 for a value that cannot be saved, else 500 with the
// cause on the second line.
func (e *Engine) notSaved(r jobspec.Request, err error) jobspec.Reply {
	var invalid *jobspec.InvalidError
	if errors.As(err, &invalid) {
		return e.invalid(r, invalid.Why)
	}
	return e.refuse(500, jobspec.ReasonFailed, capital(words(r))+".", errText(err))
}

func (e *Engine) closedRefusal(r jobspec.Request) jobspec.Reply {
	return e.refuse(500, jobspec.ReasonFailed, capital(words(r))+": the engine is closed.")
}

func (e *Engine) accept500(ctx context.Context, g *gameState, line *jobspec.FailureLine) jobspec.Reply {
	if err := e.update(ctx, g, func(tx jobspec.Tx) error { return tx.SetFailure(ctx, g.id, line) }); err == nil {
		e.report(jobspec.ActAccept500, gameF(g))
	}
	return e.refuse(500, jobspec.ReasonFailed, line.Line)
}

func (e *Engine) useFails(ctx context.Context, g *gameState, line *jobspec.FailureLine) jobspec.Reply {
	_ = e.update(ctx, g, func(tx jobspec.Tx) error { return tx.SetFailure(ctx, g.id, line) })
	e.report(jobspec.ActUseAcceptFails, observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldKind: string(line.Kind)})
	return e.refuse(500, jobspec.ReasonFailed, line.Line)
}

func (e *Engine) stopFails(g *gameState, why string) jobspec.Reply {
	e.report(jobspec.ActStopFails, gameF(g))
	return e.refuse(500, jobspec.ReasonFailed, jobspec.StopNotDone, why)
}
