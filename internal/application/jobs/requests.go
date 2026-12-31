package jobs

import (
	"context"
	"errors"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (e *Engine) initialGame(ctx context.Context) (jobspec.GameID, bool, *jobspec.Reply) {
	id, ok, err := e.store.Initial(ctx)
	if err != nil {
		rep := e.unreadGame(err)
		return 0, false, &rep
	}
	return id, ok, nil
}

func (e *Engine) unreadGame(err error) jobspec.Reply {
	return e.refuse(500, jobspec.ReasonFailed, e.unreadLine(err).Line)
}

// unreadLine logs the cause, because not every answer that needs the Game shows its failure line.
func (e *Engine) unreadLine(err error, fields ...any) *jobspec.FailureLine {
	line := missingFrom(err, jobspec.RecordGame)
	e.log.Error("the Game could not be read", append(fields, "error", line.Raw)...)
	return line
}

func (e *Engine) begin(ctx context.Context, ref jobspec.GameRef, r jobspec.Request) (*gameState, *jobspec.Reply) {
	if e.closed {
		rep := e.closedRefusal(r)
		return nil, &rep
	}
	var target jobspec.GameID
	switch ref.Kind {
	case jobspec.NamesNothing:
		id, ok, rep := e.initialGame(ctx)
		if rep != nil {
			return nil, rep
		}
		if !ok {
			no := e.refuse(400, jobspec.ReasonNoGame, jobspec.NoActiveGame)
			return nil, &no
		}
		target = id
	case jobspec.NamesGame:
		ok, err := e.store.Exists(ctx, ref.Game)
		if err != nil {
			rep := e.unreadGame(err)
			return nil, &rep
		}
		if !ok {
			rep := e.staleRefusal(ref.Game.String(), r)
			return nil, &rep
		}
		target = ref.Game
	case jobspec.NamesNoGame:
		rep := e.staleRefusal("", r)
		return nil, &rep
	default:
		rep := e.staleRefusal("", r)
		return nil, &rep
	}
	return e.state(target), nil
}

func (e *Engine) idleGame(ctx context.Context, ref jobspec.GameRef, r jobspec.Request) (*gameState, *jobspec.Reply) {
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

func (e *Engine) idleLast(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID, needDraft bool, r jobspec.Request) (*gameState, *jobspec.Reply) {
	if last == 0 {
		rep := e.noMessage(r)
		return nil, &rep
	}
	if needDraft && draft == 0 {
		rep := e.invalid(r, noDraft)
		return nil, &rep
	}
	return e.idleGame(ctx, ref, r)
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

func (e *Engine) TriggerEvent(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, trigger ident.TriggerKey) jobspec.Reply {
	const r = jobspec.RequestTriggerEvent
	if last == 0 {
		return e.noMessage(r)
	}
	if strings.TrimSpace(string(trigger)) == "" {
		return e.invalid(r, noTrigger)
	}
	g, p, msg, rep := e.prepareLast(ctx, ref, last, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	if msg.Kind == jobspec.KindInput {
		return e.invalid(r, lastIsInput)
	}
	fired, err := e.store.ReadyEvent(ctx, g.id, msg.ID, trigger)
	if err != nil {
		var invalid *jobspec.InvalidError
		if errors.As(err, &invalid) {
			return e.invalid(r, invalid.Why)
		}
		return e.accept500(ctx, g, missingFrom(err, jobspec.RecordWorld))
	}
	j := e.makeJob(g, kindTriggerEvent, jobspec.StepEvent, p.settings)
	j.tgtKind, j.target, j.lastKind, j.ev, j.fired = msg.Kind, msg.ID, msg.Kind, true, fired
	j.wa = e.writeAheadDue(ctx, g.id, p.story, 1, len(p.story), p.settings)
	return e.acceptJob(ctx, g, j, r, jobspec.ActTriggerEventAccept, e.jobFields(g, j), p.story, nil)
}

func (e *Engine) Rewrite(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, request string) jobspec.Reply {
	return e.draftStart(ctx, ref, last, request, false)
}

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
		if errors.Is(err, errtext.ErrStorageLimit) {
			return e.storageLimitRefusal(r)
		}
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
	if err := e.update(ctx, g, func(tx jobspec.Tx) error {
		return tx.RemoveChatRequest(ctx, g.id, msg.ID, request)
	}); err != nil {
		return e.notSaved(r, err)
	}
	return e.answer()
}

// Editing the last Narration clears offered Options so they do not reflect superseded text.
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

func (e *Engine) SavePlayerChanges(ctx context.Context, ref jobspec.GameRef, edit jobspec.PlayerCardEdit) jobspec.Reply {
	return e.runIdleCardEdit(ctx, ref, jobspec.RequestSavePlayerChanges, func(id jobspec.GameID) (bool, error) {
		return e.store.SavePlayerChanges(ctx, id, edit)
	})
}

func (e *Engine) ResetPlayerField(ctx context.Context, ref jobspec.GameRef, reset jobspec.PlayerFieldReset) jobspec.Reply {
	return e.runIdleCardEdit(ctx, ref, jobspec.RequestResetPlayerField, func(id jobspec.GameID) (bool, error) {
		return e.store.ResetPlayerField(ctx, id, reset)
	})
}

func (e *Engine) SetCardChangeUndone(ctx context.Context, ref jobspec.GameRef, undo jobspec.CardChangeUndo) jobspec.Reply {
	return e.runIdleCardEdit(ctx, ref, jobspec.RequestUndoCardChange, func(id jobspec.GameID) (bool, error) {
		return true, e.store.SetCardChangeUndone(ctx, id, undo)
	})
}

func (e *Engine) runIdleCardEdit(
	ctx context.Context,
	ref jobspec.GameRef,
	r jobspec.Request,
	fn func(jobspec.GameID) (bool, error),
) jobspec.Reply {
	g, rep := e.idleGame(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer e.mu.Unlock()
	changed, err := fn(g.id)
	if err != nil {
		return e.notSaved(r, err)
	}
	if changed {
		e.bump()
	}
	return e.answer()
}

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

func (e *Engine) notSaved(r jobspec.Request, err error) jobspec.Reply {
	if errors.Is(err, errtext.ErrStorageLimit) {
		return e.storageLimitRefusal(r)
	}
	var conflict *jobspec.ConflictError
	if errors.As(err, &conflict) {
		return jobspec.Reply{
			Revision: e.revision(),
			Refusal: &jobspec.Refusal{
				Status:        409,
				Reason:        jobspec.ReasonConflict,
				Lines:         []string{capital(words(r)) + ": " + conflict.Why},
				CardConflicts: conflict.Conflicts,
			},
		}
	}
	var invalid *jobspec.InvalidError
	if errors.As(err, &invalid) {
		return e.invalid(r, invalid.Why)
	}
	return e.refuse(500, jobspec.ReasonFailed, capital(words(r))+".", errText(err))
}

func (e *Engine) storageLimitRefusal(r jobspec.Request) jobspec.Reply {
	return e.refuse(413, jobspec.ReasonStorageLimit, capital(words(r))+": Visitor storage limit reached.")
}

func (e *Engine) closedRefusal(r jobspec.Request) jobspec.Reply {
	return e.refuse(500, jobspec.ReasonFailed, capital(words(r))+": the engine is closed.")
}

func (e *Engine) accept500(ctx context.Context, g *gameState, line *jobspec.FailureLine) jobspec.Reply {
	if e.saveFailure(ctx, g, "", line) {
		e.report(jobspec.ActAccept500, gameF(g))
	}
	return e.refuse(500, jobspec.ReasonFailed, line.Line)
}

func (e *Engine) useFails(ctx context.Context, g *gameState, line *jobspec.FailureLine) jobspec.Reply {
	e.saveFailure(ctx, g, "", line)
	e.report(jobspec.ActUseAcceptFails, observe.Fields{jobspec.FieldGame: g.id.String(), jobspec.FieldKind: string(line.Kind)})
	return e.refuse(500, jobspec.ReasonFailed, line.Line)
}

func (e *Engine) stopFails(g *gameState, err error) jobspec.Reply {
	e.report(jobspec.ActStopFails, gameF(g))
	return e.refuse(500, jobspec.ReasonFailed, jobspec.StopNotDone, errText(err))
}
