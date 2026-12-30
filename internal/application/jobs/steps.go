package jobs

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func (e *Engine) runJob(j *job) {
	defer j.cancel()
	for !e.protect(j) {
	}
	if j.run != nil {
		e.runStep(j.g, j.run)
	}
}

func (e *Engine) protect(j *job) (over bool) {
	defer func() {
		if p := recover(); p != nil {
			stack := debug.Stack()
			if c, ok := p.(carriedPanic); ok {
				p, stack = c.value, c.stack
			}
			e.panicked(j, p, stack)
			over = true
		}
	}()
	switch j.step {
	case jobspec.StepWrite:
		if j.kind == kindDraft {
			return e.stepDraft(j)
		}
		return e.stepWrite(j)
	case jobspec.StepQuantify:
		return e.stepQuantify(j)
	case jobspec.StepEvent:
		return e.stepEvent(j)
	case jobspec.StepOptions:
		return e.stepOptions(j)
	case jobspec.StepWriteAhead:
		return e.stepWriteAhead(j)
	}
	return true
}

func (e *Engine) lockLive(j *job) (live bool) {
	e.mu.Lock()
	defer func() {
		if !live {
			e.mu.Unlock()
		}
	}()
	if e.closed {
		return false
	}
	if j.dead {
		if !j.lateDone {
			j.lateDone = true
			e.log.Debug("late job answer dropped", "game", j.g.id.String(), "job", j.id, "step", string(j.step))
			e.report(jobspec.ActLateAnswer, observe.Fields{jobspec.FieldJob: j.id})
			e.reportGameLife(observe.ActDropLate, observe.Fields{observe.FieldGame: slotName(j.g).String()})
		}
		return false
	}
	return true
}

func (e *Engine) locked(j *job, f func()) bool {
	if !e.lockLive(j) {
		return false
	}
	defer e.mu.Unlock()
	f()
	return true
}

func mergeCallLogs(a, b jobspec.CallLog) jobspec.CallLog {
	if len(a.Messages) == 0 && len(b.Messages) == 0 {
		return jobspec.CallLog{Skip: a.Skip && b.Skip}
	}
	msgs := make([]story.LLMMessage, 0, len(a.Messages)+len(b.Messages))
	msgs = append(msgs, a.Messages...)
	msgs = append(msgs, b.Messages...)
	return jobspec.CallLog{Messages: msgs}
}

func (e *Engine) writeMemory(j *job, plan jobspec.MemoryPlan) (jobspec.MemoryWriteResult, bool, error) {
	call := jobspec.Call{
		Game: j.g.id, JobID: j.seq, Kind: jobspec.CallMemory,
		Messages: plan.Messages, Settings: j.settings, Writer: plan.Writer,
	}
	var (
		res jobspec.MemoryWriteResult
		log jobspec.CallLog
		err error
	)
	for try := range 2 {
		call.FinalAttempt = try == 1
		res, err = e.model.MemoryWriter(j.ctx, call)
		if try == 0 {
			log = res.Log
		} else {
			log = mergeCallLogs(log, res.Log)
		}
		if err == nil {
			res.Log = log
			return res, true, nil
		}
		var ce *jobspec.CallError
		if j.ctx.Err() != nil || (errors.As(err, &ce) && (ce.Failure == jobspec.CallMissingKey || ce.Transient)) {
			break
		}
	}
	return jobspec.MemoryWriteResult{Log: log}, false, err
}

func pick(story jobspec.Story, target jobspec.MessageID) (jobspec.Message, bool) {
	if target == 0 && len(story) > 0 {
		return story[len(story)-1], true
	}
	for _, m := range story {
		if m.ID == target {
			return m, true
		}
	}
	return jobspec.Message{}, false
}

func setDock(ctx context.Context, id jobspec.GameID, set []string, fail *failure.Failure) func(jobspec.Tx) error {
	return func(tx jobspec.Tx) error {
		return tx.SetDock(ctx, id, jobspec.Dock{Offered: set, Failure: fail})
	}
}

func (e *Engine) writeCall(j *job) jobspec.Call {
	c := jobspec.Call{
		Game: j.g.id, JobID: j.seq, Settings: j.settings,
		MemoryState: j.memState, StagedMemory: j.stagedMem,
	}
	switch j.kind {
	case kindImp:
		c.Kind, c.Action = jobspec.CallImpersonate, j.action
	case kindRetry:
		c.Kind, c.Message, c.MessageKind = jobspec.CallRetry, j.target, j.tgtKind
	case kindDraft:
		c.Kind, c.Message, c.MessageKind, c.DraftRequest = jobspec.CallDraft, j.target, j.tgtKind, j.action.Text
	case kindAct, kindOpts, kindRetrigger, kindUse:
		c.Kind, c.Action = jobspec.CallNarration, j.action
	}
	return c
}

func (e *Engine) memoryBefore(j *job) bool {
	if e.memory == nil {
		return false
	}
	g := j.g
	for {
		if e.root.Err() != nil {
			return true
		}
		story, err := e.store.Story(e.root, g.id)
		if err != nil {
			return e.writeFails(j, missingFrom(err, jobspec.RecordStory))
		}
		if e.root.Err() != nil {
			return true
		}
		plan, err := e.memory.Cut(e.root, e.writeCall(j), story)
		if err != nil {
			fl := stepLine(err)
			return !e.locked(j, func() {
				e.called(j, jobspec.RoleStoryMemory, jobspec.CallLog{}, err)
				e.warnStep(j, j.step, jobspec.RoleStoryMemory, fl)
				if j.memory {
					j.memory = false
					e.bump()
				}
			})
		}
		j.memState = plan.State
		cut := plan.Due && len(plan.Messages) > 0
		if !e.locked(j, func() {
			if cut != j.memory {
				j.memory = cut
				e.bump()
			}
		}) {
			return true
		}
		if !cut {
			return false
		}
		writeRes, ok, callErr := e.writeMemory(j, plan)
		if !e.locked(j, func() {
			e.called(j, jobspec.RoleStoryMemory, writeRes.Log, callErr)
			var saveErr error
			if ok {
				if saveErr = e.update(e.root, g, func(tx jobspec.Tx) error { return tx.SaveMemory(e.root, g.id, plan.Text, writeRes.Chunk) }); saveErr != nil {
					ok = false
				}
			}
			if ok && writeRes.Chunk.LandAt == nil && (len(writeRes.Chunk.Entries) > 0 || len(writeRes.Chunk.CardChanges) > 0 || len(writeRes.Chunk.HistoryCuts) > 0) {
				j.stagedMem = append(j.stagedMem, writeRes.Chunk)
			}
			if !ok {
				fl := stepLine(callErr)
				if saveErr != nil {
					fl = saveLine(saveErr)
				}
				e.warnStep(j, j.step, jobspec.RoleStoryMemory, fl)
				j.memory = false
				e.bump()
			}
		}) {
			return true
		}
		if !ok {
			return false
		}
	}
}

func textOrEmpty(text string, err error) error {
	if err == nil && strings.TrimSpace(text) == "" {
		return emptyAnswer()
	}
	return err
}

func (e *Engine) reportEnd(act string, j *job, kind jobspec.FailKind, saved bool) {
	f := observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldLineSaved: saved}
	if kind != "" {
		f[jobspec.FieldKind] = string(kind)
	}
	e.report(act, f)
}

func (e *Engine) stepWrite(j *job) bool {
	g := j.g
	if e.root.Err() != nil {
		return true
	}
	if err := e.store.Read(e.root, g.id, jobspec.RecordWorld); err != nil {
		if errors.Is(err, jobspec.ErrNoRoom) {
			return e.writeFails(j, startStateLine(err))
		}
		return e.writeFails(j, missingFrom(err, jobspec.RecordWorld))
	}
	if e.memoryBefore(j) {
		return true
	}
	res, err := e.model.Narrator(j.ctx, e.writeCall(j))
	if errors.Is(err, jobspec.ErrNoRoom) {
		return e.writeFails(j, startStateLine(err))
	}
	if err = textOrEmpty(res.Text, err); err != nil {
		over := true
		e.locked(j, func() {
			e.called(j, jobspec.RoleNarrator, res.Log, err)
			over = e.failWrite(j, stepLine(err))
		})
		return over
	}
	if e.root.Err() != nil {
		return true
	}
	if err := e.store.CheckActiveRoom(e.root, g.id, res.World); err != nil {
		return e.writeFails(j, startStateLine(err))
	}
	over := true
	e.locked(j, func() {
		res.Meta.LLMMessageID = e.called(j, jobspec.RoleNarrator, res.Log, nil)
		cutFloor := res.CutFloor
		if uerr := e.update(e.root, g, func(tx jobspec.Tx) error {
			ids, serr := saveWrite(e.root, tx, j, res)
			if serr == nil && cutFloor.UsePendingInput && len(ids) == 2 {
				cutFloor.Message = ids[0]
				cutFloor.UsePendingInput = false
			}
			return serr
		}); uerr != nil {
			over = e.failWrite(j, saveLine(uerr))
			return
		}
		j.cutFloor = cutFloor
		j.stagedMem = nil
		j.saved, j.memory = true, false
		switch j.kind {
		case kindAct:
			j.narr, j.lastKind = true, jobspec.KindNarration
		case kindImp:
			j.lastKind = jobspec.KindImpersonate
		case kindOpts, kindRetry, kindRetrigger, kindDraft, kindUse:
			j.narr = j.tgtKind == jobspec.KindNarration || j.tgtKind == story.MessageOpeningNarration
		}
		if j.narr {
			g.narrSeq, g.dockSeq = j.seq, 0
		}
		j.step, over = jobspec.StepQuantify, false
		e.report(jobspec.ActWriteOk, observe.Fields{jobspec.FieldJob: j.id})
	})
	return over
}

func saveWrite(ctx context.Context, tx jobspec.Tx, j *job, res jobspec.NarratorResult) ([]jobspec.MessageID, error) {
	id := j.g.id
	switch j.kind {
	case kindAct:
		var es []jobspec.StoryEntry
		if j.inp {
			es = append(es, jobspec.StoryEntry{Kind: jobspec.KindInput, Text: j.action.Text})
		}
		es = append(es, jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: res.Text})
		return tx.SaveText(ctx, id, res.Meta, j.stagedMem, res.World, es...)
	case kindImp:
		return tx.SaveText(ctx, id, res.Meta, j.stagedMem, res.World, jobspec.StoryEntry{Kind: jobspec.KindImpersonate, Text: res.Text})
	case kindOpts, kindRetry, kindRetrigger, kindDraft, kindUse:
		return nil, tx.AddSwipe(ctx, id, j.target, j.stagedMem, res.World, res.Text, res.Meta.LLMMessageID)
	}
	return nil, nil
}

func (e *Engine) stepDraft(j *job) bool {
	g := j.g
	if e.memoryBefore(j) {
		return true
	}
	res, err := e.model.Draft(j.ctx, e.writeCall(j))
	if errors.Is(err, jobspec.ErrNoRoom) {
		return e.writeFails(j, startStateLine(err))
	}
	err = textOrEmpty(res.Text, err)
	over := true
	e.locked(j, func() {
		llmMsgID := e.called(j, jobspec.RoleNarrator, res.Log, err)
		if err != nil {
			over = e.failWrite(j, stepLine(err))
			return
		}
		if uerr := e.update(e.root, g, func(tx jobspec.Tx) error {
			_, serr := tx.StoreDraft(e.root, g.id, j.target, res.Text, llmMsgID)
			return serr
		}); uerr != nil {
			over = e.failWrite(j, saveLine(uerr))
			return
		}
		e.endJob(j)
		e.report(jobspec.ActWriteOk, observe.Fields{jobspec.FieldJob: j.id})
	})
	return over
}

func (e *Engine) warnStep(j *job, step jobspec.Step, role jobspec.Role, line *jobspec.FailureLine) {
	e.log.Warn("job step failed", append([]any{"role", string(role)}, stepFields(j, step, line)...)...)
}

// stepFields gives the raw text of a storage failure only: the raw text of a model failure can
// hold story text.
func stepFields(j *job, step jobspec.Step, line *jobspec.FailureLine) []any {
	fields := []any{"game", j.g.id.String(), "job", j.id, "step", string(step), "failure", string(line.Kind), "error_line", line.Line}
	if line.Kind == jobspec.FailMissing || line.Kind == jobspec.FailSave {
		fields = append(fields, "error", line.Raw)
	}
	return fields
}

func (e *Engine) writeFails(j *job, line *jobspec.FailureLine) bool {
	e.locked(j, func() { e.failWrite(j, line) })
	return true
}

func (e *Engine) failWrite(j *job, line *jobspec.FailureLine) bool {
	e.log.Error("job failed", stepFields(j, j.step, line)...)
	j.memory = false
	j.fail = line
	saved := e.endJob(j)
	e.reportEnd(jobspec.ActWriteFails, j, line.Kind, saved)
	return true
}

func (e *Engine) stepQuantify(j *job) bool {
	g := j.g
	if e.root.Err() != nil {
		return true
	}
	story, err := e.store.Story(e.root, g.id)
	if err != nil {
		return e.quantifyFails(j, missingFrom(err, jobspec.RecordStory))
	}
	msg, found := pick(story, j.target)
	if !found {
		return e.quantifyFails(j, missingLine(jobspec.RecordStory, "the Message of the Job is not in the story"))
	}
	got := e.analyse(j.ctx, j, msg)
	if e.root.Err() != nil {
		return true
	}
	var unread *jobspec.ReadError
	if errors.As(got.readingErr, &unread) {
		return e.analysisFails(j, got, unread)
	}
	if err := e.store.Read(e.root, g.id, jobspec.RecordSavedState); err != nil {
		return e.analysisFails(j, got, err)
	}
	var tRes jobspec.TriggerResult
	var tErr error
	asked := j.fire && !j.ev
	if asked {
		if e.root.Err() != nil {
			return true
		}
		tc := jobspec.Call{Game: g.id, JobID: j.seq, Kind: jobspec.CallTrigger, Message: msg.ID, MessageKind: msg.Kind, Settings: j.settings, Reading: got.reading, CutFloor: j.cutFloor}
		tRes, tErr = e.model.Trigger(j.ctx, tc)
		if errors.As(tErr, &unread) {
			return e.analysisFails(j, got, unread)
		}
		if tErr != nil {
			tRes.Fired = nil
		}
	}
	over := true
	e.locked(j, func() {
		e.analysedLocked(j, got)
		if asked {
			e.called(j, jobspec.RoleTrigger, tRes.Log, tErr)
			if tErr != nil {
				e.warnQuantifyStep(j, jobspec.RoleTrigger, tErr)
			}
		}
		if uerr := e.update(e.root, g, func(tx jobspec.Tx) error {
			return tx.SaveQuantifierResult(e.root, g.id, msg.ID, got.reading, tRes.Fired, j.cutFloor)
		}); uerr != nil {
			over = e.quantifyFailsLocked(j, readingLine(uerr))
			return
		}
		fires := tRes.Fired != nil
		ended := false
		if fires {
			j.fired, j.step = tRes.Fired, jobspec.StepEvent
			e.bump()
		} else {
			ended, _ = e.afterFront(j)
		}
		e.report(jobspec.ActQuantifyOk, observe.Fields{
			jobspec.FieldJob: j.id, jobspec.FieldFires: fires,
			jobspec.FieldDegraded: got.readingErr != nil, jobspec.FieldCheckFailed: got.checkErr != nil,
		})
		over = ended
	})
	return over
}

func (e *Engine) analysisFails(j *job, got analysis, err error) bool {
	over := true
	e.locked(j, func() {
		e.analysedLocked(j, got)
		over = e.quantifyFailsLocked(j, missingFrom(err, jobspec.RecordSavedState))
	})
	return over
}

type analysis struct {
	reading    jobspec.QuantifierResult
	readingErr error
	check      jobspec.ObjectiveCheckResult
	checkErr   error
}

func (e *Engine) analyse(ctx context.Context, j *job, msg jobspec.Message) analysis {
	call := jobspec.Call{Game: j.g.id, JobID: j.seq, Kind: jobspec.CallQuantifier, Message: msg.ID, MessageKind: msg.Kind, Settings: j.settings}
	got := analysis{check: jobspec.ObjectiveCheckResult{Log: jobspec.CallLog{Skip: true}}}
	var checking sync.WaitGroup
	var checkPanic *carriedPanic
	// Wait for ObjectiveCheck even if Quantifier panics, and log a concurrent check panic since only one panic propagates.
	answered := false
	defer func() {
		checking.Wait()
		if !answered && checkPanic != nil {
			e.log.Error("the Objective check panicked as well", "game", j.g.id.String(), "job", j.id,
				"panic", fmt.Sprint(checkPanic.value), "stack", string(checkPanic.stack))
		}
	}()
	if msg.Kind != jobspec.KindImpersonate {
		asked := call
		asked.Kind = jobspec.CallObjectiveCheck
		checking.Go(func() {
			defer func() {
				if p := recover(); p != nil {
					checkPanic = &carriedPanic{value: p, stack: debug.Stack()}
				}
			}()
			got.check, got.checkErr = e.model.ObjectiveCheck(ctx, asked)
		})
	}
	got.reading, got.readingErr = e.model.Quantifier(ctx, call)
	answered = true
	checking.Wait()
	if checkPanic != nil {
		panic(*checkPanic)
	}
	if got.checkErr == nil {
		got.reading.Done = got.check.Done
	}
	return got
}

func (e *Engine) analysedLocked(j *job, got analysis) {
	e.called(j, jobspec.RoleQuantifier, got.reading.Log, got.readingErr)
	var unread *jobspec.ReadError
	if got.readingErr != nil && !errors.As(got.readingErr, &unread) {
		e.warnQuantifyStep(j, jobspec.RoleQuantifier, got.readingErr)
	}
	e.called(j, jobspec.RoleObjectiveCheck, got.check.Log, got.checkErr)
	if got.checkErr != nil {
		e.warnQuantifyStep(j, jobspec.RoleObjectiveCheck, got.checkErr)
	}
}

func (e *Engine) warnQuantifyStep(j *job, role jobspec.Role, err error) {
	e.warnStep(j, jobspec.StepQuantify, role, stepLine(err))
}

func (e *Engine) quantifyFails(j *job, line *jobspec.FailureLine) bool {
	over := true
	e.locked(j, func() { over = e.quantifyFailsLocked(j, line) })
	return over
}

func (e *Engine) quantifyFailsLocked(j *job, line *jobspec.FailureLine) bool {
	e.log.Error("job failed", stepFields(j, jobspec.StepQuantify, line)...)
	j.fail = line
	ended, saved := e.afterFront(j)
	e.reportEnd(jobspec.ActQuantifyFails, j, line.Kind, saved)
	return ended
}

func (e *Engine) stepEvent(j *job) bool {
	g := j.g
	kind := jobspec.CallEvent
	if j.fired == nil {
		kind = jobspec.CallRetrigger
	}
	call := jobspec.Call{Game: g.id, JobID: j.seq, Kind: kind, Message: j.target, MessageKind: j.tgtKind, Fired: j.fired, Settings: j.settings}
	res, callErr := e.model.Narrator(j.ctx, call)
	callErr = textOrEmpty(res.Text, callErr)
	over := true
	e.locked(j, func() {
		// Event calls from Model.Narrator count toward RoleTrigger health, not RoleNarrator.
		llmMsgID := e.called(j, jobspec.RoleTrigger, res.Log, callErr)
		var detail *jobspec.FailureLine
		swipe := j.kind == kindRetry && j.tgtKind == jobspec.KindEvent
		if callErr != nil {
			detail = stepLine(callErr)
		} else {
			err := e.update(e.root, g, func(tx jobspec.Tx) error {
				if swipe {
					return tx.AddSwipe(e.root, g.id, j.target, nil, res.World, res.Text, llmMsgID)
				}
				return tx.AddEvent(e.root, g.id, res.World, res.Text, llmMsgID)
			})
			if err == nil {
				j.cutFloor = res.CutFloor
				j.ev, j.narr, j.saved, j.lastKind = true, true, true, jobspec.KindEvent
				if !swipe {
					j.target = 0
				}
				g.narrSeq, g.dockSeq, j.step = j.seq, 0, jobspec.StepQuantify
				e.report(jobspec.ActEventOk, observe.Fields{jobspec.FieldJob: j.id})
				over = false
				return
			}
			detail = saveLine(err)
		}
		j.fail = lineFor(jobspec.FailEvent, jobspec.LineEventFailed, detail.Line+" "+detail.Raw)
		e.log.Error("job failed", stepFields(j, jobspec.StepEvent, j.fail)...)
		ended, saved := e.afterFront(j)
		e.reportEnd(jobspec.ActEventFails, j, "", saved)
		over = ended
	})
	return over
}

func (e *Engine) stepOptions(j *job) bool {
	g := j.g
	call := jobspec.Call{Game: g.id, JobID: j.seq, Kind: jobspec.CallOptions, Action: j.action, Message: j.target, Settings: j.settings}
	res, err := e.model.Options(j.ctx, call)
	if err == nil && len(res.Items) == 0 {
		err = emptyAnswer()
	}
	over := true
	e.locked(j, func() {
		var re *jobspec.ReadError
		if j.kind == kindOpts && errors.As(err, &re) {
			j.fail = missingFrom(err, jobspec.RecordSettings)
			e.log.Error("job failed", stepFields(j, jobspec.StepOptions, j.fail)...)
			saved := e.endJob(j)
			e.reportEnd(jobspec.ActOptionsMissing, j, "", saved)
			return
		}
		e.called(j, jobspec.RoleOptions, res.Log, err)
		ok := err == nil
		failure := optionsFailureLine(err)
		if !ok {
			line := stepLine(err)
			line.Line = failure.Line
			e.warnStep(j, jobspec.StepOptions, jobspec.RoleOptions, line)
		}
		stale := j.kind != kindOpts && (g.narrSeq > j.seq || g.dockSeq > j.seq)
		if ok && !stale {
			if err := e.saveOptions(j, res.Items); err != nil {
				e.warnStep(j, jobspec.StepOptions, jobspec.RoleOptions, saveLine(err))
				ok, failure = false, optionsFailureLine(err)
			}
		}
		if !ok && !stale {
			if err := e.saveOptionsFailure(j, failure); err != nil {
				e.warnStep(j, jobspec.StepOptions, jobspec.RoleOptions, saveLine(err))
			}
		}
		saved := true
		if j.kind != kindOpts && j.wa && j.fail == nil {
			j.step, over = jobspec.StepWriteAhead, false
			e.bump()
		} else {
			saved = e.endJob(j)
		}
		e.report(jobspec.ActOptionsDone, observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldOK: ok, jobspec.FieldLineSaved: saved})
	})
	return over
}

func (e *Engine) saveOptions(j *job, items []string) error {
	if err := e.update(e.root, j.g, setDock(e.root, j.g.id, items, nil)); err != nil {
		return err
	}
	j.g.dockSeq = j.seq
	return nil
}

// saveOptionsFailure keeps the set that the dock offers after an `/options` Job, and empties it
// after a Narration (R19).
func (e *Engine) saveOptionsFailure(j *job, line *failure.Failure) error {
	if j.kind != kindOpts {
		if err := e.update(e.root, j.g, setDock(e.root, j.g.id, nil, line)); err != nil {
			return err
		}
		j.g.dockSeq = 0
		return nil
	}
	return e.update(e.root, j.g, func(tx jobspec.Tx) error {
		d, err := tx.Dock(e.root, j.g.id)
		if err != nil {
			return err
		}
		return tx.SetDock(e.root, j.g.id, jobspec.Dock{Offered: d.Offered, Failure: line})
	})
}

func (e *Engine) stepWriteAhead(j *job) bool {
	g := j.g
	ok := true
	if e.memory != nil {
		var memState any
		for {
			if e.root.Err() != nil {
				return true
			}
			story, err := e.store.Story(e.root, g.id)
			if err != nil {
				ok = false
				fl := missingFrom(err, jobspec.RecordStory)
				if !e.locked(j, func() {
					e.warnStep(j, jobspec.StepWriteAhead, jobspec.RoleStoryMemory, fl)
				}) {
					return true
				}
				break
			}
			if e.root.Err() != nil {
				return true
			}
			call := jobspec.Call{Game: g.id, JobID: j.seq, Kind: jobspec.CallMemory, Settings: j.settings, MemoryState: memState}
			plan, err := e.memory.WriteAhead(e.root, call, story)
			if err != nil {
				ok = false
				fl := stepLine(err)
				if !e.locked(j, func() {
					e.called(j, jobspec.RoleStoryMemory, jobspec.CallLog{}, err)
					e.warnStep(j, jobspec.StepWriteAhead, jobspec.RoleStoryMemory, fl)
				}) {
					return true
				}
				break
			}
			memState = plan.State
			if !plan.Due || len(plan.Messages) == 0 {
				break
			}
			writeRes, chunkOK, callErr := e.writeMemory(j, plan)
			if !e.locked(j, func() {
				e.called(j, jobspec.RoleStoryMemory, writeRes.Log, callErr)
				var saveErr error
				if chunkOK {
					if saveErr = e.update(e.root, g, func(tx jobspec.Tx) error { return tx.SaveMemory(e.root, g.id, plan.Text, writeRes.Chunk) }); saveErr != nil {
						chunkOK = false
					}
				}
				if !chunkOK {
					fl := stepLine(callErr)
					if saveErr != nil {
						fl = saveLine(saveErr)
					}
					e.warnStep(j, jobspec.StepWriteAhead, jobspec.RoleStoryMemory, fl)
				}
			}) {
				return true
			}
			if !chunkOK {
				ok = false
				break
			}
		}
	}
	e.locked(j, func() {
		e.endJob(j)
		e.report(jobspec.ActWriteAheadDone, observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldOK: ok, jobspec.FieldLineSaved: true})
	})
	return true
}

func (e *Engine) afterFront(j *job) (bool, bool) {
	switch {
	case j.narr && j.settings.OptionsAfterNarration:
		j.step = jobspec.StepOptions
	case j.wa && j.fail == nil:
		j.step = jobspec.StepWriteAhead
	default:
		saved := e.endJob(j)
		return true, saved
	}
	e.bump()
	if !j.holdsSend() {
		e.reportGameLife(observe.ActJobReleaseSend, observe.Fields{observe.FieldGame: j.g.id.String()})
	}
	return false, true
}

// endJob reports whether the failure line, if there is one, could be saved.
func (e *Engine) endJob(j *job) bool {
	saved := true
	if j.fail != nil {
		line := *j.fail
		if err := e.update(e.root, j.g, func(tx jobspec.Tx) error { return tx.SetFailure(e.root, j.g.id, &line) }); err != nil {
			e.log.Warn("the failure line could not be saved", "game", j.g.id.String(), "job", j.id, "error", err)
			saved = false
		}
	}
	e.finish(j)
	return saved
}

func (e *Engine) finish(j *job) {
	g := j.g
	j.ended, j.memory = true, false
	g.remove(j)
	if rn := j.run; rn != nil && g.run == rn {
		if j.fail != nil {
			g.run = nil
		} else if story.IsNarrationKind(j.lastKind) {
			rn.cycles++
		}
	}
	e.bump()
	e.log.Debug("job finished", "game", g.id.String(), "job", j.id, "kind", j.kind.String())
	if !g.busy() {
		e.reportGameLife(observe.ActJobCommit, observe.Fields{observe.FieldGame: g.id.String()})
	}
}

type carriedPanic struct {
	value any
	stack []byte
}

func (e *Engine) panicked(j *job, p any, stack []byte) {
	e.locked(j, func() {
		if j.ended {
			return
		}
		j.fail = internalLine(p)
		step := j.step
		e.log.Error("job panicked", "game", j.g.id.String(), "job", j.id, "step", string(step), "panic", fmt.Sprint(p), "stack", string(stack))
		saved := e.endJob(j)
		if step == jobspec.StepWrite {
			e.reportEnd(jobspec.ActWriteFails, j, jobspec.FailInternal, saved)
			return
		}
		e.reportEnd(jobspec.ActPanic, j, "", saved)
	})
}
