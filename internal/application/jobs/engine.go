// Package jobs runs the Job and holds the busy state of each Game. It implements
// jobspec.Engine.
//
// One mutex (e.mu) guards all engine state of all Games. Model calls and step reads run without
// e.mu. Each step commit checks that its Job is live, runs Store.Update, reports to the Observer,
// and bumps the shared revision Ledger under e.mu. Every request that changes a saved Game also
// checks and writes under e.mu, so its checks and its write see one state.
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
)

const (
	minBudget = 1
	maxBudget = 100
)

var _ jobspec.Engine = (*Engine)(nil)

// Engine runs Jobs and holds the busy state of each Game.
type Engine struct {
	store   jobspec.Store
	model   jobspec.Model
	clock   jobspec.Clock
	memory  jobspec.StoryMemory
	ledger  *revision.Ledger
	obs     observe.Observer
	lifeObs observe.Observer
	holdRun func(jobspec.GameID) func(context.Context)
	log     *slog.Logger

	mu     sync.Mutex
	games  map[jobspec.GameID]*gameState
	seq    uint64
	closed bool

	root   context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// New makes an Engine from its ports.
func New(d jobspec.Deps) *Engine {
	obs := d.Observer
	if obs == nil {
		obs = observe.Nop{}
	}
	ledger := d.Ledger
	if ledger == nil {
		ledger = revision.New(nil)
	}
	log := d.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	root, cancel := context.WithCancel(context.Background())
	return &Engine{store: d.Store, model: d.Model, clock: d.Clock, memory: d.StoryMemory, ledger: ledger, obs: obs, log: log, holdRun: d.HoldRun, games: map[jobspec.GameID]*gameState{}, root: root, cancel: cancel}
}

// gameState holds only the in-memory busy state of one Game, guarded by e.mu.
type gameState struct {
	id        jobspec.GameID
	gone      bool
	resetInto *gameState // tracks the replacement slot after Reset so DropLate names it
	live      []*job     // in accept order: at most one holds Send, the others run a tail
	run       *run
	narrSeq   uint64 // stamp of the Job that saved the newest Narration (R19a)
	dockSeq   uint64 // stamp of the Job whose set the dock offers, 0 for none (R19a)
}

// run is an Autoplay run. Pointer identity distinguishes it from a later run on the same Game.
type run struct {
	budget int
	cycles int
}

func (g *gameState) add(j *job) { g.live = append(g.live, j) }

func (g *gameState) remove(j *job) {
	g.live = slices.DeleteFunc(g.live, func(x *job) bool { return x == j })
}

func (g *gameState) find(hold bool) *job {
	for _, j := range g.live {
		if j.holdsSend() == hold {
			return j
		}
	}
	return nil
}

func (g *gameState) front() *job    { return g.find(true) }
func (g *gameState) tail() *job     { return g.find(false) }
func (g *gameState) sendHeld() bool { return g.front() != nil || g.run != nil }
func (g *gameState) busy() bool     { return len(g.live) > 0 || g.run != nil }

type jobKind int

const (
	kindAct jobKind = iota
	kindImp
	kindOpts
	kindRetry
	kindRetrigger
	kindDraft
	kindUse
)

func (k jobKind) String() string {
	switch k {
	case kindAct:
		return "action"
	case kindImp:
		return "impersonate"
	case kindOpts:
		return "options"
	case kindRetry:
		return "retry"
	case kindRetrigger:
		return "retrigger"
	case kindDraft:
		return "draft"
	case kindUse:
		return "use"
	default:
		return "unknown"
	}
}

// job is one accepted Job. Immutable fields above step are set before its goroutine starts;
// step through lateDone are guarded by e.mu. cutFloor, memState, and stagedMem are owned by
// the single runJob goroutine.
type job struct {
	id         string
	seq        uint64
	g          *gameState
	kind       jobKind
	action     jobspec.Action
	run        *run
	settings   jobspec.Settings
	inp        bool
	tgtKind    jobspec.StoryKind
	target     jobspec.MessageID
	baseLastID jobspec.MessageID
	fire       bool
	ev         bool
	wa         bool
	step       jobspec.Step
	narr       bool
	saved      bool
	memory     bool
	lastKind   jobspec.StoryKind
	fail       *jobspec.FailureLine
	fired      *jobspec.Fired
	ended      bool
	dead       bool
	lateDone   bool
	ctx        context.Context
	cancel     context.CancelFunc

	// Owned by the single runJob goroutine.
	cutFloor  jobspec.CutFloor
	memState  any
	stagedMem []jobspec.MemoryChunk
}

func (j *job) holdsSend() bool {
	if j.kind == kindOpts || j.fail != nil {
		return true
	}
	switch j.step {
	case jobspec.StepWrite, jobspec.StepQuantify, jobspec.StepEvent:
		return true
	case jobspec.StepWriteAhead:
		// R24, G39: a Job whose last write is an Input never frees Send early.
		return !j.narr
	case jobspec.StepOptions:
		return false
	}
	return false
}

func (j *job) label() string {
	if j.memory {
		return jobspec.LabelMemory
	}
	switch j.step {
	case jobspec.StepWrite:
		switch {
		case j.kind == kindDraft:
			return jobspec.LabelDraft
		case j.kind == kindImp, j.kind == kindRetry && j.tgtKind == jobspec.KindImpersonate:
			return jobspec.LabelImpersonate
		}
		return jobspec.LabelNarration
	case jobspec.StepQuantify:
		return jobspec.LabelQuantifier
	case jobspec.StepEvent:
		return jobspec.LabelEvent
	case jobspec.StepOptions:
		return jobspec.LabelOptions
	case jobspec.StepWriteAhead:
		return jobspec.LabelMemory
	}
	return ""
}

// state returns the gameState for id, creating one if absent. Caller holds e.mu.
func (e *Engine) state(id jobspec.GameID) *gameState {
	g := e.games[id]
	if g == nil {
		g = &gameState{id: id}
		e.games[id] = g
	}
	return g
}

// forget deletes g from e.games when it is still the registered record. Caller holds e.mu.
func (e *Engine) forget(g *gameState) {
	if e.games[g.id] == g {
		delete(e.games, g.id)
	}
}

// bump moves the shared revision ledger. Caller holds e.mu.
func (e *Engine) bump() { e.ledger.BumpData() }

func (e *Engine) revision() jobspec.Revision { return jobspec.Revision(e.ledger.Revision()) }

func (e *Engine) report(name string, f observe.Fields) { e.obs.Step(name, f) }

// SetGameLifeObserver attaches an optional Model 3 observer for Game lifecycle traces.
func (e *Engine) SetGameLifeObserver(obs observe.Observer) {
	e.mu.Lock()
	e.lifeObs = obs
	e.mu.Unlock()
}

// reportGameLife emits one Model 3 step with the current ledger revision. Caller holds e.mu.
func (e *Engine) reportGameLife(step string, fields observe.Fields) {
	if e.lifeObs == nil {
		return
	}
	fields[observe.FieldRev] = e.ledger.Revision()
	e.lifeObs.Step(step, fields)
}

func slotName(g *gameState) jobspec.GameID {
	for g.resetInto != nil {
		g = g.resetInto
	}
	return g.id
}

func (e *Engine) start(j *job) {
	if !e.closed {
		e.log.Debug("job started", "game", j.g.id.String(), "job", j.id, "kind", j.kind.String())
	}
	e.spawn(func() { e.runJob(j) })
}
func gameF(g *gameState) observe.Fields {
	return observe.Fields{jobspec.FieldGame: g.id.String()}
}

func (e *Engine) now() time.Time {
	if e.clock == nil {
		return time.Time{}
	}
	return e.clock.Now()
}

func (e *Engine) makeJob(g *gameState, kind jobKind, step jobspec.Step, settings jobspec.Settings) *job {
	e.seq++
	ctx, cancel := context.WithCancel(e.root)
	return &job{id: fmt.Sprintf("job-%d", e.seq), seq: e.seq, g: g, kind: kind, step: step, settings: settings, ctx: ctx, cancel: cancel}
}

// spawn starts f unless the engine is already closed. Caller holds e.mu.
func (e *Engine) spawn(f func()) {
	if e.closed {
		return
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		f()
	}()
}

// Close ends background work without reporting or writing anything.
func (e *Engine) Close() {
	e.mu.Lock()
	e.closed = true
	e.cancel()
	e.mu.Unlock()
	e.wg.Wait()
}

func (e *Engine) update(ctx context.Context, g *gameState, fn func(jobspec.Tx) error) error {
	if err := e.store.Update(ctx, g.id, fn); err != nil {
		return err
	}
	e.bump()
	return nil
}

// called stores the record of a live model call. Its failure never changes a failure line (R39).
// Caller holds e.mu.
func (e *Engine) called(j *job, role jobspec.Role, log jobspec.CallLog, err error) {
	rec := jobspec.CallRecord{Game: j.g.id, JobID: j.seq, Role: role, At: e.now(), Log: log, Err: err}
	if err != nil {
		rec.Error = err.Error()
	}
	_ = e.store.RecordCall(e.root, rec)
}

// kill ends every Job and the run of g at once (R27, R29, R30). Caller holds e.mu.
func (e *Engine) kill(g *gameState, reason string) {
	count := len(g.live)
	for _, j := range g.live {
		j.dead = true
		j.cancel()
	}
	g.live = nil
	g.run = nil
	e.bump()
	if count > 0 {
		e.log.Info("job stopped", "game", g.id.String(), "count", count, "reason", reason)
	}
}

// writeAheadDue asks the StoryMemory port whether a write ahead is due. When the port returns
// an error, it returns true so stepWriteAhead records the failure against RoleStoryMemory.
func (e *Engine) writeAheadDue(ctx context.Context, game jobspec.GameID, story jobspec.Story, added, firstChanged int, settings jobspec.Settings) bool {
	if e.memory == nil {
		return false
	}
	due, err := e.memory.WriteAheadDue(ctx, game, story, added, firstChanged, settings)
	if err != nil {
		return true
	}
	return due
}
