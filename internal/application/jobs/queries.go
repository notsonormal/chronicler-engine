package jobs

import (
	"context"
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

type liveGameSnap struct {
	hasFront       bool
	hasTail        bool
	hasRun         bool
	frontLabel     string
	tailLabel      string
	runLabel       string
	step           jobspec.Step
	lastJobEnd     jobspec.LastJobEnd
	busy           bool
	sendHeld       bool
	draft          bool
	pending        string
	hasPending     bool
	pendingAfterID jobspec.MessageID
}

// Caller holds e.mu.
func (e *Engine) liveSnapLocked(game jobspec.GameID) liveGameSnap {
	g := e.games[game]
	if g == nil {
		return liveGameSnap{}
	}
	front, tail, rn := g.front(), g.tail(), g.run
	snap := liveGameSnap{
		hasFront:   front != nil,
		hasTail:    tail != nil,
		hasRun:     rn != nil,
		lastJobEnd: g.lastJobEnd,
		busy:       g.busy(),
		sendHeld:   g.sendHeld(),
	}
	cur := front
	if cur == nil {
		cur = tail
	}
	if cur != nil {
		snap.step = cur.step
		snap.draft = cur.kind == kindDraft
	}
	if front != nil {
		snap.frontLabel = front.label()
		if front.kind == kindAct && front.inp && !front.saved {
			snap.pending = front.action.Text
			snap.hasPending = true
			snap.pendingAfterID = front.baseLastID
		}
	}
	if tail != nil {
		snap.tailLabel = tail.label()
	}
	if rn != nil {
		snap.runLabel = fmt.Sprintf(jobspec.AutoplayLeadFormat, min(rn.cycles+1, rn.budget), rn.budget)
		if cur != nil {
			snap.runLabel += " " + cur.label()
		}
	}
	return snap
}

func buildStatus(live liveGameSnap, line *jobspec.FailureLine, unread bool) jobspec.Status {
	st := jobspec.Status{
		Step:       live.step,
		LastJobEnd: live.lastJobEnd,
		Busy:       live.busy,
		SendHeld:   live.sendHeld,
		Draft:      live.draft,
	}
	switch {
	case unread:
		st.State, st.Label = jobspec.StatusFailed, line.Line
	case live.hasRun:
		st.State, st.Label = jobspec.StatusAutoplay, live.runLabel
	case live.hasFront:
		st.State, st.Label = jobspec.StatusThinking, live.frontLabel
	case line != nil:
		st.State, st.Label = jobspec.StatusFailed, line.Line
	case live.hasTail:
		st.State, st.Label = jobspec.StatusThinking, live.tailLabel
	default:
		st.State, st.Label = jobspec.StatusIdle, jobspec.LabelReady
	}
	return st
}

// Snapshot reads live engine state together with the Game failure line inside one e.mu hold
// (matching the engine's acyclic e.mu -> store -> ledger.mu lock order) so transitions such
// as Failed -> Busy can never render as Idle or mix pending rows with idle status.
func (e *Engine) Snapshot(ctx context.Context, game jobspec.GameID) jobspec.GameSnapshot {
	if game == 0 {
		return jobspec.GameSnapshot{
			Status: jobspec.Status{State: jobspec.StatusIdle, Label: jobspec.LabelReady},
		}
	}
	e.mu.Lock()
	live := e.liveSnapLocked(game)
	line, unread := e.failureOf(ctx, game)
	e.mu.Unlock()
	snap := jobspec.GameSnapshot{Status: buildStatus(live, line, unread)}
	if line != nil {
		snap.Failure, snap.HasFailure = *line, true
	}
	if !unread {
		// Clear pending when the Game read fails so a StatusFailed snapshot never carries a pending row.
		snap.Pending = live.pending
		snap.HasPending = live.hasPending
		snap.PendingAfterID = live.pendingAfterID
	}
	return snap
}

func (e *Engine) Status(ctx context.Context, game jobspec.GameID) jobspec.Status {
	if game == 0 {
		return jobspec.Status{State: jobspec.StatusIdle, Label: jobspec.LabelReady}
	}
	e.mu.Lock()
	live := e.liveSnapLocked(game)
	line, unread := e.failureOf(ctx, game)
	e.mu.Unlock()
	return buildStatus(live, line, unread)
}

func (e *Engine) Failure(ctx context.Context, game jobspec.GameID) (jobspec.FailureLine, bool) {
	line, _ := e.failureOf(ctx, game)
	if line == nil {
		return jobspec.FailureLine{}, false
	}
	return *line, true
}

// When the Game cannot be read, the failure line says so.
func (e *Engine) failureOf(ctx context.Context, game jobspec.GameID) (line *jobspec.FailureLine, unread bool) {
	rec, err := e.store.Game(ctx, game)
	if err != nil {
		return e.unreadLine(err, "game", game.String()), true
	}
	return rec.Failure, false
}

func (e *Engine) Pending(_ context.Context, game jobspec.GameID) (string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	g := e.games[game]
	if g == nil {
		return "", false
	}
	if j := g.front(); j != nil && j.kind == kindAct && j.inp && !j.saved {
		return j.action.Text, true
	}
	return "", false
}
