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

// protect runs the current Step inside a panic guard (R40). It returns true when the Job is over.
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

// lockLive takes e.mu and reports whether j is still live. A dead Job reports LateAnswer once
// and changes nothing (R29). After Close it is silent.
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

// writeMemory calls the story memory writer with one retry (R39).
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
		if j.ctx.Err() != nil || (errors.As(err, &ce) && (ce.Failure == jobspec.CallMissingKey || ce.Failure == jobspec.CallRateLimited || ce.Failure == jobspec.CallEmpty || ce.Status == 503)) {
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

// memoryBefore asks the StoryMemory port for history cuts before a narrator or Draft call (R4,
// R20, R20a). It returns true when the Job is over.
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
			fl := callLine(err)
			return !e.locked(j, func() {
				e.called(j, jobspec.RoleStoryMemory, jobspec.CallLog{}, err)
				e.log.Warn("job step failed", "game", g.id.String(), "job", j.id, "step", string(j.step), "failure", string(fl.Kind), "error_line", fl.Line)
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
			if ok && writeRes.Chunk.LandAt == nil && (len(writeRes.Chunk.Entries) > 0 || len(writeRes.Chunk.CardChanges) > 0) {
				j.stagedMem = append(j.stagedMem, writeRes.Chunk)
			}
			if !ok {
				fl := callLine(callErr)
				if saveErr != nil {
					fl = saveLine(saveErr)
				}
				e.log.Warn("job step failed", "game", g.id.String(), "job", j.id, "step", string(j.step), "failure", string(fl.Kind), "error_line", fl.Line)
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
			over = e.failWrite(j, callLine(err))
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
		e.called(j, jobspec.RoleNarrator, res.Log, nil)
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
		return nil, tx.AddSwipe(ctx, id, j.target, j.stagedMem, res.World, res.Text)
	}
	return nil, nil
}

// stepDraft is the Write Step of a Draft Job (R20, R20a).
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
		e.called(j, jobspec.RoleNarrator, res.Log, err)
		if err != nil {
			over = e.failWrite(j, callLine(err))
			return
		}
		if uerr := e.update(e.root, g, func(tx jobspec.Tx) error { _, serr := tx.StoreDraft(e.root, g.id, j.target, res.Text); return serr }); uerr != nil {
			over = e.failWrite(j, saveLine(uerr))
			return
		}
		_, _ = e.endJob(j, nil)
		e.report(jobspec.ActWriteOk, observe.Fields{jobspec.FieldJob: j.id})
	})
	return over
}

func (e *Engine) writeFails(j *job, line *jobspec.FailureLine) bool {
	e.locked(j, func() { e.failWrite(j, line) })
	return true
}

func (e *Engine) failWrite(j *job, line *jobspec.FailureLine) bool {
	e.log.Error("job failed", "game", j.g.id.String(), "job", j.id, "step", string(j.step), "failure", string(line.Kind), "error_line", line.Line)
	j.memory = false
	j.fail = line
	saved, _ := e.endJob(j, nil)
	e.reportEnd(jobspec.ActWriteFails, j, line.Kind, saved)
	return true
}

// stepQuantify reads the new text, saves the QuantifierResult and asks the Trigger (R4, R9, R10).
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
		if tErr != nil {
			tRes.Fired = nil
		}
	}
	over := true
	e.locked(j, func() {
		e.analysed(j, got)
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

// analysisFails ends the Step after its two calls, when a record cannot be read: both calls are
// recorded and nothing of their answers is saved (R9, R10a).
func (e *Engine) analysisFails(j *job, got analysis, err error) bool {
	over := true
	e.locked(j, func() {
		e.analysed(j, got)
		over = e.quantifyFailsLocked(j, missingFrom(err, jobspec.RecordSavedState))
	})
	return over
}

// analysis is what the two calls of the Quantify Step gave. reading carries the Objectives that
// the Objective check found done.
type analysis struct {
	reading    jobspec.QuantifierResult
	readingErr error
	check      jobspec.ObjectiveCheckResult
	checkErr   error
}

// analyse asks the Quantifier about the Message of the Job and, when it is a Narration, asks the
// Objective check at the same time. It returns when both calls have ended. The Quantifier runs on
// the goroutine of the Job, and the check on one of its own that only analyse waits for; neither
// reads or writes j or the engine. A panic of the check is raised again here, with its stack, so
// that the guard of the Step handles it like any other.
func (e *Engine) analyse(ctx context.Context, j *job, msg jobspec.Message) analysis {
	call := jobspec.Call{Game: j.g.id, JobID: j.seq, Kind: jobspec.CallQuantifier, Message: msg.ID, MessageKind: msg.Kind, Settings: j.settings}
	got := analysis{check: jobspec.ObjectiveCheckResult{Log: jobspec.CallLog{Skip: true}}}
	var checking sync.WaitGroup
	var checkPanic *carriedPanic
	// Also on a panic of the Quantifier, the Step does not end before the check. The guard of the
	// Step then sees only that panic, so a panic of the check is logged here.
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

// analysed records the two calls of the Quantify Step and logs what failed. Caller holds e.mu.
func (e *Engine) analysed(j *job, got analysis) {
	e.called(j, jobspec.RoleQuantifier, got.reading.Log, got.readingErr)
	var unread *jobspec.ReadError
	// A record that cannot be read is no failed call: the line of the Job reports it.
	if got.readingErr != nil && !errors.As(got.readingErr, &unread) {
		e.warnQuantifyStep(j, jobspec.RoleQuantifier, got.readingErr)
	}
	e.called(j, jobspec.RoleObjectiveCheck, got.check.Log, got.checkErr)
	if got.checkErr != nil {
		e.warnQuantifyStep(j, jobspec.RoleObjectiveCheck, got.checkErr)
	}
}

func (e *Engine) warnQuantifyStep(j *job, role jobspec.Role, err error) {
	fl := callLine(err)
	e.log.Warn("job step failed", "game", j.g.id.String(), "job", j.id, "step", string(jobspec.StepQuantify), "role", string(role), "failure", string(fl.Kind), "error_line", fl.Line)
}

func (e *Engine) quantifyFails(j *job, line *jobspec.FailureLine) bool {
	over := true
	e.locked(j, func() { over = e.quantifyFailsLocked(j, line) })
	return over
}

func (e *Engine) quantifyFailsLocked(j *job, line *jobspec.FailureLine) bool {
	e.log.Error("job failed", "game", j.g.id.String(), "job", j.id, "step", string(jobspec.StepQuantify), "failure", string(line.Kind), "error_line", line.Line)
	j.fail = line
	ended, saved := e.afterFront(j)
	e.reportEnd(jobspec.ActQuantifyFails, j, line.Kind, saved)
	return ended
}

// stepEvent writes the event Narration: a new Message, or a new Swipe of a Retry (R4, R11, R17, G28).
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
		// R11, R39, G28: every event call belongs to RoleTrigger, and save errors move no health.
		e.called(j, jobspec.RoleTrigger, res.Log, callErr)
		var detail string
		swipe := j.kind == kindRetry && j.tgtKind == jobspec.KindEvent
		if callErr != nil {
			detail = callLine(callErr).Line
		} else {
			err := e.update(e.root, g, func(tx jobspec.Tx) error {
				if swipe {
					return tx.AddSwipe(e.root, g.id, j.target, nil, res.World, res.Text)
				}
				return tx.AddEvent(e.root, g.id, res.World, res.Text)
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
			detail = saveLine(err).Line
		}
		j.fail = lineFor(jobspec.FailEvent, jobspec.LineEventFailed, detail)
		e.log.Error("job failed", "game", g.id.String(), "job", j.id, "step", string(jobspec.StepEvent), "failure", string(j.fail.Kind), "error_line", j.fail.Line)
		ended, saved := e.afterFront(j)
		e.reportEnd(jobspec.ActEventFails, j, "", saved)
		over = ended
	})
	return over
}

// stepOptions is the Options Step and the Step of an /options Job (R18, R19, R19a, R26).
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
			e.log.Error("job failed", "game", g.id.String(), "job", j.id, "step", string(jobspec.StepOptions), "failure", string(j.fail.Kind), "error_line", j.fail.Line)
			saved, _ := e.endJob(j, nil)
			e.reportEnd(jobspec.ActOptionsMissing, j, "", saved)
			return
		}
		e.called(j, jobspec.RoleOptions, res.Log, err)
		ok := err == nil
		failure := optionsFailureLine(err)
		if !ok {
			e.log.Warn("job step failed", "game", g.id.String(), "job", j.id, "step", string(jobspec.StepOptions), "failure", string(callLine(err).Kind), "error_line", failure.Line)
		}
		var write func(jobspec.Tx) error
		dockSeq := g.dockSeq
		switch {
		case j.kind == kindOpts && !ok:
			write = func(tx jobspec.Tx) error {
				d, derr := tx.Dock(e.root, g.id)
				if derr != nil {
					return derr
				}
				return tx.SetDock(e.root, g.id, jobspec.Dock{Offered: d.Offered, Failure: failure})
			}
		case j.kind != kindOpts && (g.narrSeq > j.seq || g.dockSeq > j.seq):
			// R19a: a newer Narration or a newer set drops the late answer.
		case ok:
			write, dockSeq = setDock(e.root, g.id, res.Items, nil), j.seq
		default:
			write, dockSeq = setDock(e.root, g.id, nil, failure), 0
		}
		saved := true
		if j.kind != kindOpts && j.wa && j.fail == nil {
			if write == nil || e.update(e.root, g, write) == nil {
				g.dockSeq = dockSeq
			}
			j.step, over = jobspec.StepWriteAhead, false
			e.bump()
		} else {
			var werr error
			saved, werr = e.endJob(j, write)
			if werr == nil {
				g.dockSeq = dockSeq
			}
		}
		e.report(jobspec.ActOptionsDone, observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldOK: ok, jobspec.FieldLineSaved: saved})
	})
	return over
}

// stepWriteAhead writes the story memory after the Job's Steps (R4, R39).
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
					e.log.Warn("job step failed", "game", g.id.String(), "job", j.id, "step", string(jobspec.StepWriteAhead), "failure", string(fl.Kind), "error_line", fl.Line)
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
				fl := callLine(err)
				if !e.locked(j, func() {
					e.called(j, jobspec.RoleStoryMemory, jobspec.CallLog{}, err)
					e.log.Warn("job step failed", "game", g.id.String(), "job", j.id, "step", string(jobspec.StepWriteAhead), "failure", string(fl.Kind), "error_line", fl.Line)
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
					fl := callLine(callErr)
					if saveErr != nil {
						fl = saveLine(saveErr)
					}
					e.log.Warn("job step failed", "game", g.id.String(), "job", j.id, "step", string(jobspec.StepWriteAhead), "failure", string(fl.Kind), "error_line", fl.Line)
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
		_, _ = e.endJob(j, nil)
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
		saved, _ := e.endJob(j, nil)
		return true, saved
	}
	e.bump()
	if !j.holdsSend() {
		e.reportGameLife(observe.ActJobReleaseSend, observe.Fields{observe.FieldGame: j.g.id.String()})
	}
	return false, true
}

func (e *Engine) endJob(j *job, write func(jobspec.Tx) error) (lineSaved bool, writeErr error) {
	g, line := j.g, j.fail
	lineSaved = true
	if write != nil || line != nil {
		err := e.update(e.root, g, func(tx jobspec.Tx) error {
			if write != nil {
				if err := write(tx); err != nil {
					return err
				}
			}
			if line != nil {
				l := *line
				return tx.SetFailure(e.root, g.id, &l)
			}
			return nil
		})
		if err != nil && line == nil {
			writeErr = err
		} else if err != nil {
			lineSaved = false
			if write != nil {
				writeErr = e.update(e.root, g, write)
			}
		}
	}
	e.finish(j)
	return lineSaved, writeErr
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

// carriedPanic is a panic of another goroutine of a Step, raised again on the goroutine of the
// Job with the stack of the place where it happened.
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
		saved, _ := e.endJob(j, nil)
		if step == jobspec.StepWrite {
			e.reportEnd(jobspec.ActWriteFails, j, jobspec.FailInternal, saved)
			return
		}
		e.reportEnd(jobspec.ActPanic, j, "", saved)
	})
}
