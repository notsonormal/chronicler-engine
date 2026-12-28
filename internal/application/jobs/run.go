package jobs

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
)

type runPlan struct {
	kind     jobKind
	action   jobspec.Action
	inp      bool
	wa       bool
	settings jobspec.Settings
}

// runGoesOn says whether rn still holds the Game and may start its next Job. It ends a run whose
// budget is spent. Caller holds e.mu.
func (e *Engine) runGoesOn(g *gameState, rn *run) bool {
	if e.closed || g.gone || g.run != rn || len(g.live) > 0 {
		return false
	}
	if rn.cycles >= rn.budget {
		g.run = nil
		e.bump()
		e.report(jobspec.ActRunRelease, gameF(g))
		return false
	}
	return true
}

// runStep accepts the next Job of a run or ends it (R23, R23a). It acts only while rn still
// holds the Game and no Job is live, so a stopped run never acts (R23b).
func (e *Engine) runStep(g *gameState, rn *run) {
	e.mu.Lock()
	goesOn := e.runGoesOn(g, rn)
	// Ask for the wait under the lock, so that a stopped or finished run takes no wait of a newer one.
	var wait func(context.Context)
	if goesOn && e.holdRun != nil {
		wait = e.holdRun(g.id)
	}
	e.mu.Unlock()
	if wait != nil {
		wait(e.root)
		e.mu.Lock()
		goesOn = e.runGoesOn(g, rn)
		e.mu.Unlock()
	}
	if !goesOn {
		return
	}

	plan, failLine := e.readRunPlan(g)

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || g.gone || g.run != rn || len(g.live) > 0 {
		return
	}
	if failLine != nil {
		e.runFails(g, failLine)
		return
	}
	j := e.makeJob(g, plan.kind, jobspec.StepWrite, plan.settings)
	j.action = plan.action
	j.inp = plan.inp
	j.wa = plan.wa
	j.run = rn
	j.fire = true
	j.tgtKind = jobspec.KindNarration
	g.add(j)
	e.bump()
	e.report(jobspec.ActRunNext, observe.Fields{
		jobspec.FieldGame: g.id.String(), jobspec.FieldJob: j.id, jobspec.FieldWriteAhead: j.wa,
	})
	e.start(j)
}

func (e *Engine) readRunPlan(g *gameState) (plan runPlan, failLine *jobspec.FailureLine) {
	defer func() {
		if p := recover(); p != nil {
			failLine = internalLine(p)
		}
	}()
	story, err := e.store.Story(e.root, g.id)
	if err != nil {
		return plan, missingFrom(err, jobspec.RecordStory)
	}
	if len(story) == 0 {
		return plan, missingLine(jobspec.RecordStory, "the story holds no Message")
	}
	if e.root.Err() != nil {
		return plan, nil
	}
	dock, err := e.store.Dock(e.root, g.id)
	if err != nil {
		return plan, missingFrom(err, jobspec.RecordDock)
	}
	if e.root.Err() != nil {
		return plan, nil
	}
	settings, err := e.store.Settings(e.root, g.id)
	if err != nil {
		return plan, missingFrom(err, jobspec.RecordGame)
	}
	if e.root.Err() != nil {
		return plan, nil
	}
	n := len(story)
	added := 1
	switch last := story[n-1]; {
	case last.Kind == jobspec.KindInput || last.Kind == jobspec.KindImpersonate:
		plan.kind = kindAct
		plan.action = jobspec.Action{Kind: jobspec.Continue}
	case len(dock.Offered) > 0:
		plan.kind = kindAct
		plan.action = jobspec.Action{Kind: jobspec.Typed, Text: dock.Offered[0]}
		plan.inp = true
		added = 2
	default:
		plan.kind = kindImp
		plan.action = jobspec.Action{Kind: jobspec.Impersonate}
	}
	plan.settings = settings
	plan.wa = e.writeAheadDue(e.root, g.id, story, added, n, settings)
	return plan, nil
}

// runFails ends the run whose accept cannot read a record, with that line (R23a). Caller holds e.mu.
func (e *Engine) runFails(g *gameState, line *jobspec.FailureLine) {
	e.log.Error("job failed", "game", g.id.String(), "job", "", "step", "accept", "failure", string(line.Kind), "error_line", line.Line)
	_ = e.update(e.root, g, func(tx jobspec.Tx) error { return tx.SetFailure(e.root, g.id, line) })
	g.run = nil
	e.bump()
	e.report(jobspec.ActRunAcceptFails, gameF(g))
}
