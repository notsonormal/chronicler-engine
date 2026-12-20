# 1. Summary

The design uses one engine-wide mutex as both the active-Game order and the per-Game state order. Every Game has a small runtime record: its live Jobs, its Autoplay run, sequence numbers for late Options answers, and at most one one-shot given-back Action. Store remains the committed source of Game records, story, dock and Rewrite chats.

A request is accepted, refused or failed wholly under that lock. An accepted Job receives a unique `JobID`, its own cancelable context and the captured settings it started with. The request returns immediately; the Job runs in a goroutine. The Job moves through the model Steps from the spec, and each Step commits through one `Store.Update`, then updates runtime state, releases or holds Send, and reports one Observer step before the lock is released.

Stop, reset and removal mark Jobs dead and cancel them. A dead Job never commits a late answer: when its call returns it reports one `LateAnswer` and changes nothing. Sequence stamps on saved narrations and dock sets drop late Options answers. Autoplay runs are identified by a run pointer and checked against the Game’s current run before they start or release anything, so an old run cannot affect a newer one.

The engine never waits on wall time. Model calls and Store reads use Job contexts; `Clock` is used only for call-record timestamps. Panics inside Steps are recovered and become the spec’s internal-error failure line. `Close` cancels all work, suppresses Observer reports and waits for goroutines.

# 2. The busy state

Each `Game` has a `gameRuntime` protected by the engine mutex. It holds a map of live Jobs, the current Autoplay run pointer, `narrSeq` and `dockSeq` (Job sequence numbers used for stale Options checks), and `givenBack`.

A Job is live from acceptance until it finishes or is killed. Its `step` is `Write`, `Quantify`, `Event`, `Options` or `WriteAhead`. Send is held exactly when a live Job is a `/options` Job, has failed but not ended, or is at `Write`, `Quantify` or `Event`. A Job that succeeds past its front Steps into `Options` or `WriteAhead` is a tail Job and frees Send. A run holds both Busy and Send for its whole lifetime.

Every Game-bound request resolves its `GameRef` first after form-only checks: `NamesGame` must equal the Store’s active Game; `NamesNoGame` is always stale when there is an active Game; `NamesNothing` uses the active Game. With no active Game the request answers 400 with `No active game`. Stale requests report `StaleRefused` and write nothing. Then the request applies its busy rule: Actions and settings saves use Send-held; StartAutoplay, Retry, Retrigger, Rewrite, Another Draft, Draft Use, Draft Show, edits, deletes, swipes, Room changes, Retrigger and draft starts use Busy. Refusals happen under the same mutex and report `Refused` with the request name.

Because acceptance, the busy check, validation and addition of the new Job all happen under one mutex, two simultaneous Actions cannot both see an idle Game. The first installs a live Job at `Write` before releasing the lock; the second observes Send held and is refused. The same lock orders every Observer report with the Store commit that makes the change visible.

# 3. The Job

A Job carries its kind, Step, sequence number, Game, cancelable context, original Action (for pending and give-back), whether it writes ahead, whether it saved text, its failure line, its captured settings and target Message IDs.

**Narration Jobs (`Act`)**: `Write` reads settings and World, calls the Narrator, reads StartState after the call, then atomically saves Input plus Narration (for typed Actions) or Narration alone (Continue/Guide). A failure before this save stores nothing and gives the Action back. After the save, the Job reads the Story, calls the Quantifier, reads the saved state, optionally calls Trigger and commits the reading with `SaveReading`. If a Trigger fires, `Event` calls the Narrator again, appends the event Narration and empties the dock, then `Quantify` reads that event without allowing another Trigger. Success then goes to `Options` when the captured toggle is on, otherwise to `WriteAhead` if due. A failure after the save stores the text, writes the failure line, runs only the Options tail when the narration and toggle call for it, and never runs write ahead.

**Impersonate (`Imp`)**: `Write` calls the Narrator and saves one `KindImpersonate` Input. `Quantify` can fire a Trigger. Without a Trigger there is no Narration and the Job goes to `Options` only if an event Narration made one applicable, otherwise to `WriteAhead`. Failure before the save stores nothing and gives the Action back.

**Retry**: the `Write` Step calls the Narrator and uses `AddSwipe` on the captured last Message; an event Retry starts at `Event`, writes an event Swipe and then runs `Quantify` with `ev=true`, so nobody moves and no Trigger fires. Narration retries empty the dock and set the narration sequence. Event failures add no Swipe; an event call failure after a narration Retry saves keeps the Swipe and earlier reading.

**Retrigger**: starts at `Event`, appends an event Message with `AddEvent`, empties the dock, sets narration sequence and runs `Quantify` with `ev=true`.

**`/options`**: starts at `Options`, holds Send until it ends, reads settings (missing settings gives the exact missing-data line and no dock write), calls Options, and replaces the dock set or records the Options failure. A failed call keeps the previous offered set, sets the dock Failure, gives the `/options` Action back and does not write a Game failure line.

**Draft**: `Write` calls `Draft`; success stores the Draft in the last Rewrite chat request and ends, failure keeps the chat request and writes the failure line. No Options or write-ahead Step follows.

**Use Draft**: the Draft becomes a used active Swipe in the accepting Update. A typed Input starts no Job, clears nothing and changes no dock. Other kinds start at `Quantify` with `saved=true`; Narration/Event targets empty the dock and set the narration sequence, Impersonate targets leave the dock alone. The Job’s paths follow the target kind, including Options and write ahead when applicable.

A panic is recovered per Step. At `Write` it becomes `WriteFails` with `Internal`; at other Steps it becomes `Panic`. Saved text stays, the internal-error line is written, the Job ends immediately, Send is freed and a run is ended. A write-ahead failure after both memory-writer tries keeps the story, writes no failure line, only marks Story memory Degraded and lets the Job end.

# 4. Late answers

Every live Job has its own context and appears in its Game’s live map. Stop, reset, removal and removal of a Game mark every affected live Job `dead`, cancel it, and remove it from the live map before unlocking. The Job remains in memory only through its goroutine pointer.

Each model answer is followed by a locked check: if the Job is dead, the engine reports one `LateAnswer` and returns without calling Store, changing health, changing the dock, writing failure lines or moving the revision. If the engine is closing, it reports nothing. Thus a late Quantifier cannot write a Room or Characters, a late Options answer cannot set a dock or Options failure, and a late Draft cannot write a Draft, even after reset created a new Game.

Compensation for non-stopped overlap is separate. Saved narrations store their Job sequence in `narrSeq`; applied dock sets store theirs in `dockSet`. A non-`/options` Options answer is dropped when either sequence is greater than its Job’s sequence. If a newer Job was accepted but has not saved a narration yet, neither sequence is newer, so the answer still shows until that newer narration saves and empties the dock. `/options` answers are not stale-checked against newer work, matching the model: they hold Send until they finish, and their set updates the dock sequence when applied.

Stop that cannot read the dock reports `StopFails`, returns 500 with `StopNotDone`, changes no state and cancels no Job. The Job continues and saves its answer normally.

# 5. Autoplay and the Draft

An Autoplay run is a `runState` pointer stored in the Game runtime. It holds a budget, completed cycle count, a cancelable context and an `active` flag. Starting a run validates the budget before resolving or checking the Game, clears the Game failure line and installs a fresh run pointer.

A run starts one Job at a time through `runNext`. Under the lock it checks that the Game’s run is still this exact pointer and active and that no live Job remains. It reads the Story. If the last Message is `Input` or `Imp` it starts a Continue `Act` Job; otherwise it reads the Dock, and if options are offered starts an `Act` Job whose Input is the first offered Option; otherwise it starts an `Imp` Job. A missing record during this accept sets the missing-data line, ends the run and reports `RunAcceptFails`.

When a Job of a run finishes, `finishJobLocked` removes it and then examines the same run pointer. A Job with a failure line ends the run immediately by clearing the pointer and cancelling the run context. On success, an `Act` Job or an `Imp` Job that produced an event Narration increments the cycle count. If the budget is spent it clears the run and reports `RunRelease`; otherwise it schedules the next `runNext`. If an Impersonate produced no event, the cycle is not incremented and the next selection sees the `Imp` Message as an Input and starts a Continue.

Stop clears the run pointer and cancels its context. A previously scheduled `runNext` checks pointer identity and exits without starting or releasing a later run. A run survives Game switching because switching never touches its Game runtime; reset and removal kill its Jobs, clear its pointer and prevent any later work. Game switches, resets, removals and creates are serialized under the same active/Game lock.

The Rewrite chat lives in `Store.Story`: `Rewrite` commits `AddChatRequest` before starting the Draft Job; `StoreDraft` adds the Draft on success; deletion removes the last Message’s chat through `DeleteLast`; reset replaces the Game with fresh empty chats. The engine never caches chats, so a switch or process restart reads the right one. Draft requests after a later Message target a non-last ID and receive the last-Message-changed refusal.

# 6. The code

```go
// file: internal/application/jobengine/engine.go
package jobengine

import (
	"context"
	"fmt"
	"sync"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

var _ jobspec.Constructor = New
var _ jobspec.Engine = (*engine)(nil)

type jobKind int

const (
	kindAct jobKind = iota
	kindImp
	kindRetry
	kindRetrigger
	kindDraft
	kindUse
	kindOptions
)

type jobState int

const (
	jobLive jobState = iota
	jobDone
	jobDead
)

type runState struct {
	id     uint64
	game   jobspec.GameID
	budget int
	cycles int
	active bool
	ctx    context.Context
	cancel context.CancelFunc
}

type job struct {
	id     jobspec.JobID
	seq    uint64
	game   jobspec.GameID
	kind   jobKind
	step   jobspec.Step
	state  jobState
	ctx    context.Context
	cancel context.CancelFunc

	started bool
	fromBox bool
	action  jobspec.Action
	inp     bool
	wa      bool
	narr    bool
	fire    bool
	ev      bool
	saved   bool

	fail      *jobspec.FailureLine
	lineSaved bool
	text      string

	targetKind    jobspec.StoryKind
	targetMsg     jobspec.MessageID
	draftRequest  string
	settings      jobspec.Settings
	hasSettings   bool
	run           *runState
	producedCycle bool
	firedText     string
	lateReported  bool
}

type gameRuntime struct {
	live       map[jobspec.JobID]*job
	run        *runState
	narrSeq    uint64
	dockSeq    uint64
	givenBack  *jobspec.Action
}

type engine struct {
	deps jobspec.Deps
	obs  observe.Observer

	mu      sync.Mutex
	closing bool
	rev     uint64
	nextJob uint64
	nextRun uint64
	games   map[jobspec.GameID]*gameRuntime
	health  map[jobspec.Role]jobspec.Health
	wg      sync.WaitGroup
}

func New(deps jobspec.Deps) jobspec.Engine {
	obs := deps.Observer
	if obs == nil {
		obs = observe.Nop{}
	}
	e := &engine{
		deps:   deps,
		obs:    obs,
		games:  make(map[jobspec.GameID]*gameRuntime),
		health: make(map[jobspec.Role]jobspec.Health),
	}
	for _, r := range []jobspec.Role{
		jobspec.RoleNarrator,
		jobspec.RoleQuantifier,
		jobspec.RoleOptions,
		jobspec.RoleTrigger,
		jobspec.RoleStoryMemory,
	} {
		e.health[r] = jobspec.Healthy
	}
	return e
}

func (e *engine) locked(fn func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	fn()
}

func obsFields(kv ...any) observe.Fields {
	m := observe.Fields{}
	for i := 0; i+1 < len(kv); i += 2 {
		k, _ := kv[i].(string)
		m[k] = kv[i+1]
	}
	return m
}

func (e *engine) bumpRevLocked() {
	e.rev++
}

func (e *engine) rtLocked(id jobspec.GameID) *gameRuntime {
	gr := e.games[id]
	if gr == nil {
		gr = &gameRuntime{live: make(map[jobspec.JobID]*job)}
		e.games[id] = gr
	}
	return gr
}

func (e *engine) allocJobLocked() (jobspec.JobID, uint64) {
	e.nextJob++
	return jobspec.JobID(fmt.Sprintf("j%d", e.nextJob)), e.nextJob
}

func (e *engine) allocRunLocked() uint64 {
	e.nextRun++
	return e.nextRun
}

func (e *engine) holdsSendLocked(j *job) bool {
	if j == nil || j.state != jobLive {
		return false
	}
	if j.kind == kindOptions {
		return true
	}
	if j.fail != nil {
		return true
	}
	return j.step == jobspec.StepWrite ||
		j.step == jobspec.StepQuantify ||
		j.step == jobspec.StepEvent
}

func (e *engine) frontJobLocked(gid jobspec.GameID) *job {
	gr := e.games[gid]
	if gr == nil {
		return nil
	}
	for _, j := range gr.live {
		if e.holdsSendLocked(j) {
			return j
		}
	}
	return nil
}

func (e *engine) anyLiveJobLocked(gid jobspec.GameID) *job {
	gr := e.games[gid]
	if gr == nil {
		return nil
	}
	for _, j := range gr.live {
		if j.state == jobLive {
			return j
		}
	}
	return nil
}

func (e *engine) sendHeldLocked(gid jobspec.GameID) bool {
	gr := e.games[gid]
	if gr == nil {
		return false
	}
	if gr.run != nil && gr.run.active {
		return true
	}
	return e.frontJobLocked(gid) != nil
}

func (e *engine) busyLocked(gid jobspec.GameID) bool {
	gr := e.games[gid]
	if gr == nil {
		return false
	}
	if gr.run != nil && gr.run.active {
		return true
	}
	for _, j := range gr.live {
		if j.state == jobLive {
			return true
		}
	}
	return false
}

func (e *engine) stepLabel(j *job) string {
	switch j.step {
	case jobspec.StepWrite:
		switch j.kind {
		case kindDraft:
			return jobspec.LabelDraft
		case kindImp:
			return jobspec.LabelImpersonate
		case kindRetry:
			if j.targetKind == jobspec.KindImpersonate {
				return jobspec.LabelImpersonate
			}
			return jobspec.LabelNarration
		default:
			return jobspec.LabelNarration
		}
	case jobspec.StepQuantify:
		return jobspec.LabelQuantifier
	case jobspec.StepEvent:
		return jobspec.LabelEvent
	case jobspec.StepOptions:
		return jobspec.LabelOptions
	case jobspec.StepWriteAhead:
		return jobspec.LabelMemory
	default:
		return jobspec.LabelReady
	}
}

func (e *engine) Status(ctx context.Context, game jobspec.GameID) jobspec.Status {
	var out jobspec.Status
	e.locked(func() {
		active, ok, err := e.deps.Store.Active(ctx)
		if err != nil {
			out = jobspec.Status{
				State: jobspec.StatusFailed,
				Label: missingLineText(jobspec.RecordGame),
			}
			return
		}
		if !ok {
			out = jobspec.Status{
				State: jobspec.StatusIdle,
				Label: jobspec.LabelReady,
			}
			return
		}
		target := game
		if target == "" {
			target = active
		}
		gr := e.games[target]
		var run *runState
		if gr != nil && gr.run != nil && gr.run.active {
			run = gr.run
		}
		var front, any *job
		busy := false
		if gr != nil {
			for _, j := range gr.live {
				if j.state != jobLive {
					continue
				}
				busy = true
				if any == nil {
					any = j
				}
				if front == nil && e.holdsSendLocked(j) {
					front = j
				}
			}
		}
		if run != nil {
			busy = true
		}
		sendHeld := run != nil || front != nil
		gameRec, gerr := e.deps.Store.Game(ctx, target)
		if gerr != nil {
			step := jobspec.Step("")
			if front != nil {
				step = front.step
			} else if any != nil {
				step = any.step
			}
			out = jobspec.Status{
				State:    jobspec.StatusFailed,
				Label:    missingLineText(jobspec.RecordGame),
				Step:     step,
				Busy:     busy,
				SendHeld: sendHeld,
			}
			return
		}
		if run != nil {
			cycle := run.cycles + 1
			if cycle > run.budget {
				cycle = run.budget
			}
			if cycle < 1 {
				cycle = 1
			}
			base := fmt.Sprintf(jobspec.AutoplayLeadFormat, cycle, run.budget)
			label := base
			step := jobspec.Step("")
			var rj *job
			if gr != nil {
				for _, j := range gr.live {
					if j.state == jobLive && j.run == run {
						rj = j
						break
					}
				}
				if rj == nil {
					for _, j := range gr.live {
						if j.state == jobLive {
							rj = j
							break
						}
					}
				}
			}
			if rj != nil {
				label = base + " " + e.stepLabel(rj)
				step = rj.step
			}
			out = jobspec.Status{
				State:    jobspec.StatusAutoplay,
				Label:    label,
				Step:     step,
				Busy:     true,
				SendHeld: true,
			}
			return
		}
		if front != nil {
			out = jobspec.Status{
				State:    jobspec.StatusThinking,
				Label:    e.stepLabel(front),
				Step:     front.step,
				Busy:     true,
				SendHeld: true,
			}
			return
		}
		if gameRec.Failure != nil {
			step := jobspec.Step("")
			if any != nil {
				step = any.step
			}
			out = jobspec.Status{
				State:    jobspec.StatusFailed,
				Label:    gameRec.Failure.Text,
				Step:     step,
				Busy:     busy,
				SendHeld: false,
			}
			return
		}
		if any != nil {
			out = jobspec.Status{
				State:    jobspec.StatusThinking,
				Label:    e.stepLabel(any),
				Step:     any.step,
				Busy:     true,
				SendHeld: false,
			}
			return
		}
		out = jobspec.Status{
			State: jobspec.StatusIdle,
			Label: jobspec.LabelReady,
		}
	})
	return out
}

func (e *engine) Failure(ctx context.Context, game jobspec.GameID) (jobspec.FailureLine, bool) {
	var line jobspec.FailureLine
	var ok bool
	e.locked(func() {
		g, err := e.deps.Store.Game(ctx, game)
		if err == nil && g.Failure != nil {
			line = *g.Failure
			ok = true
		}
	})
	return line, ok
}

func (e *engine) Dock(ctx context.Context, game jobspec.GameID) jobspec.Dock {
	var out jobspec.Dock
	e.locked(func() {
		d, err := e.deps.Store.Dock(ctx, game)
		if err == nil {
			out = d
			if d.Offered != nil {
				out.Offered = append([]string(nil), d.Offered...)
			}
			if d.Failure != nil {
				f := *d.Failure
				out.Failure = &f
			}
		}
		out.Disabled = e.busyLocked(game)
	})
	return out
}

func (e *engine) Pending(ctx context.Context, game jobspec.GameID) (string, bool) {
	var text string
	var ok bool
	e.locked(func() {
		gr := e.games[game]
		if gr == nil {
			return
		}
		for _, j := range gr.live {
			if j.state == jobLive &&
				j.kind == kindAct &&
				j.inp && !j.saved &&
				e.holdsSendLocked(j) {
				text = j.action.Text
				ok = true
				return
			}
		}
	})
	return text, ok
}

func (e *engine) TakeGivenBack(ctx context.Context, game jobspec.GameID) (jobspec.Action, bool) {
	var a jobspec.Action
	var ok bool
	e.locked(func() {
		gr := e.games[game]
		if gr == nil || gr.givenBack == nil {
			return
		}
		a = *gr.givenBack
		gr.givenBack = nil
		ok = true
	})
	return a, ok
}

func (e *engine) Health(ctx context.Context) map[jobspec.Role]jobspec.Health {
	out := make(map[jobspec.Role]jobspec.Health, 5)
	e.locked(func() {
		for _, r := range []jobspec.Role{
			jobspec.RoleNarrator,
			jobspec.RoleQuantifier,
			jobspec.RoleOptions,
			jobspec.RoleTrigger,
			jobspec.RoleStoryMemory,
		} {
			h, ok := e.health[r]
			if !ok {
				h = jobspec.Healthy
			}
			out[r] = h
		}
	})
	return out
}

func (e *engine) Revision() jobspec.Revision {
	var r jobspec.Revision
	e.locked(func() {
		r = jobspec.Revision(e.rev)
	})
	return r
}

func (e *engine) Active(ctx context.Context) (jobspec.GameID, bool) {
	var id jobspec.GameID
	var ok bool
	e.locked(func() {
		active, has, err := e.deps.Store.Active(ctx)
		if err == nil && has {
			id = active
			ok = true
		}
	})
	return id, ok
}

func (e *engine) Close() {
	e.mu.Lock()
	if !e.closing {
		e.closing = true
		for _, gr := range e.games {
			if gr.run != nil {
				gr.run.active = false
				gr.run.cancel()
				gr.run = nil
			}
			for id, j := range gr.live {
				j.state = jobDead
				j.cancel()
				delete(gr.live, id)
			}
		}
	}
	e.mu.Unlock()
	e.wg.Wait()
}
```

```go
// file: internal/application/jobengine/failures.go
package jobengine

import (
	"context"
	"errors"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
)

const (
	lineUnnamed        = "The language model could not answer."
	lineEmpty          = "The language model returned an empty answer."
	lineUnreadable     = "The language model's answer could not be read."
	lineBudgetSpent    = "The language model spent its token budget before it answered."
	linePromptTooLong  = "The prompt is too long for the language model connection."
	lineMissingKey     = "The Narrator connection has no API key. Set the API key in Settings."
	lineRoom           = "The story refers to a Room that does not exist."
	lineSaveFailed     = "The story could not be saved."
	lineContradiction  = "The story state contradicts the World."
	lineOptionsDefault = "The options could not be generated."
	lineOptionsNoAgent = "The Options Agent is unavailable."
)

func missingLineText(rec jobspec.Record) string {
	return jobspec.LineMissingLead + "the " + string(rec) + "."
}

func rawError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func failureMissing(rec jobspec.Record, detail string) jobspec.FailureLine {
	return jobspec.FailureLine{
		Kind:    jobspec.FailMissing,
		Text:    missingLineText(rec),
		Details: detail,
	}
}

func failureRoom(detail string) jobspec.FailureLine {
	return jobspec.FailureLine{
		Kind:    jobspec.FailRoom,
		Text:    lineRoom,
		Details: detail,
	}
}

func failureSave(detail string) jobspec.FailureLine {
	return jobspec.FailureLine{
		Kind:    jobspec.FailSave,
		Text:    lineSaveFailed,
		Details: detail,
	}
}

func failureContradiction(detail string) jobspec.FailureLine {
	return jobspec.FailureLine{
		Kind:    jobspec.FailContradiction,
		Text:    lineContradiction,
		Details: detail,
	}
}

func failureInternal(detail string) jobspec.FailureLine {
	return jobspec.FailureLine{
		Kind:    jobspec.FailInternal,
		Text:    jobspec.LineInternal,
		Details: detail,
	}
}

func failureEmpty() jobspec.FailureLine {
	return jobspec.FailureLine{
		Kind:    jobspec.FailEmpty,
		Text:    lineEmpty,
		Details: "the model returned an empty answer",
	}
}

func failureEvent(err error) jobspec.FailureLine {
	detail := "empty answer"
	if err != nil {
		detail = err.Error()
	}
	return jobspec.FailureLine{
		Kind:    jobspec.FailEvent,
		Text:    jobspec.LineEventFailed,
		Details: detail,
	}
}

func failureOptions(err error, optionsJob bool) jobspec.FailureLine {
	text := lineOptionsDefault
	if optionsJob {
		text = lineOptionsNoAgent
	}
	return jobspec.FailureLine{
		Kind:    jobspec.FailCall,
		Text:    text,
		Details: rawError(err),
	}
}

func lineFromCallError(err error) (jobspec.FailureLine, jobspec.FailKind) {
	if err == nil {
		return jobspec.FailureLine{
			Kind: jobspec.FailCall,
			Text: lineUnnamed,
		}, jobspec.FailCall
	}
	var ce *jobspec.CallError
	if errors.As(err, &ce) {
		detail := ce.Detail
		if detail == "" {
			detail = ce.Error()
		}
		fail := ce.Failure
		switch {
		case ce.Status == 401 || ce.Status == 403 || fail == jobspec.CallKeyRefused:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    jobspec.LineKeyRefused,
				Details: detail,
			}, jobspec.FailCall
		case ce.Status == 402 || fail == jobspec.CallNoCredit:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    jobspec.LineNoCredit,
				Details: detail,
			}, jobspec.FailCall
		case ce.Status == 429 || fail == jobspec.CallRateLimited:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    jobspec.LineRateLimited,
				Details: detail,
			}, jobspec.FailCall
		case fail == jobspec.CallTimedOut:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    jobspec.LineTimeout,
				Details: detail,
			}, jobspec.FailCall
		case fail == jobspec.CallEmpty:
			return jobspec.FailureLine{
				Kind:    jobspec.FailEmpty,
				Text:    lineEmpty,
				Details: detail,
			}, jobspec.FailEmpty
		case fail == jobspec.CallUnreadable:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    lineUnreadable,
				Details: detail,
			}, jobspec.FailCall
		case fail == jobspec.CallBudgetSpent:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    lineBudgetSpent,
				Details: detail,
			}, jobspec.FailCall
		case fail == jobspec.CallPromptTooLong:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    linePromptTooLong,
				Details: detail,
			}, jobspec.FailCall
		case fail == jobspec.CallMissingKey:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    lineMissingKey,
				Details: detail,
			}, jobspec.FailCall
		default:
			return jobspec.FailureLine{
				Kind:    jobspec.FailCall,
				Text:    lineUnnamed,
				Details: detail,
			}, jobspec.FailCall
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return jobspec.FailureLine{
			Kind:    jobspec.FailCall,
			Text:    jobspec.LineTimeout,
			Details: err.Error(),
		}, jobspec.FailCall
	}
	return jobspec.FailureLine{
		Kind:    jobspec.FailCall,
		Text:    lineUnnamed,
		Details: err.Error(),
	}, jobspec.FailCall
}

func readErrorRecord(err error, fallback jobspec.Record) jobspec.Record {
	var re *jobspec.ReadError
	if errors.As(err, &re) && re.Record != "" {
		return re.Record
	}
	return fallback
}

func startStateFailureLine(err error) jobspec.FailureLine {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return failureRoom(rawError(err))
	}
	return failureMissing(readErrorRecord(err, jobspec.RecordStartState), rawError(err))
}

func mapRecordReadFailure(err error, fallback jobspec.Record, roomAsRoom bool) (jobspec.FailureLine, jobspec.FailKind) {
	if errors.Is(err, jobspec.ErrNoRoom) {
		if roomAsRoom {
			return failureRoom(rawError(err)), jobspec.FailRoom
		}
		return failureMissing(fallback, rawError(err)), jobspec.FailMissing
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) {
		return failureMissing(re.Record, rawError(err)), jobspec.FailMissing
	}
	return failureMissing(fallback, rawError(err)), jobspec.FailMissing
}

func mapStartStateFailure(err error) (jobspec.FailureLine, jobspec.FailKind) {
	return mapRecordReadFailure(err, jobspec.RecordStartState, true)
}

func mapWriteStoreError(err error) (jobspec.FailureLine, jobspec.FailKind) {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return failureRoom(rawError(err)), jobspec.FailRoom
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) {
		return failureMissing(re.Record, rawError(err)), jobspec.FailMissing
	}
	if errors.Is(err, jobspec.ErrContradiction) {
		return failureContradiction(rawError(err)), jobspec.FailContradiction
	}
	return failureSave(rawError(err)), jobspec.FailSave
}

func mapQuantifyStoreError(err error) (jobspec.FailureLine, jobspec.FailKind) {
	if errors.Is(err, jobspec.ErrContradiction) {
		return failureContradiction(rawError(err)), jobspec.FailContradiction
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) {
		return failureMissing(re.Record, rawError(err)), jobspec.FailMissing
	}
	return failureMissing(jobspec.RecordSavedState, rawError(err)), jobspec.FailMissing
}

func useFailureFromRead(err error) (jobspec.FailKind, jobspec.FailureLine) {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return jobspec.FailRoom, failureRoom(rawError(err))
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) {
		return jobspec.FailMissing, failureMissing(re.Record, rawError(err))
	}
	return jobspec.FailMissing, failureMissing(jobspec.RecordStartState, rawError(err))
}

func useFailureFromStore(err error) (jobspec.FailKind, jobspec.FailureLine) {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return jobspec.FailRoom, failureRoom(rawError(err))
	}
	var re *jobspec.ReadError
	if errors.As(err, &re) {
		return jobspec.FailMissing, failureMissing(re.Record, rawError(err))
	}
	return jobspec.FailInternal, failureInternal(rawError(err))
}

func triggerErrText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (e *engine) trySetFailureLocked(ctx context.Context, gid jobspec.GameID, line *jobspec.FailureLine) bool {
	err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
		return tx.SetFailure(ctx, gid, line)
	})
	return err == nil
}

func (e *engine) trySetFailureRecoverLocked(ctx context.Context, gid jobspec.GameID, line *jobspec.FailureLine) (saved bool) {
	defer func() {
		if recover() != nil {
			saved = false
		}
	}()
	return e.trySetFailureLocked(ctx, gid, line)
}

func (e *engine) setHealthLocked(role jobspec.Role, h jobspec.Health) {
	if e.health == nil {
		e.health = make(map[jobspec.Role]jobspec.Health)
	}
	e.health[role] = h
}

func (e *engine) clockNow() time.Time {
	if e.deps.Clock == nil {
		return time.Time{}
	}
	return e.deps.Clock.Now()
}

func (e *engine) recordCallLocked(ctx context.Context, game jobspec.GameID, role jobspec.Role, errText string) {
	rec := jobspec.CallRecord{
		Game: game,
		Role: role,
		At:   e.clockNow(),
	}
	if errText != "" {
		rec.Error = errText
	}
	_ = e.deps.Store.RecordCall(ctx, rec)
}
```

```go
// file: internal/application/jobengine/requests.go
package jobengine

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
)

func wordsFor(req jobspec.Request) string {
	switch req {
	case jobspec.RequestAction:
		return jobspec.WordsAction
	case jobspec.RequestRetry:
		return jobspec.WordsRetry
	case jobspec.RequestRewrite, jobspec.RequestAnotherDraft:
		return jobspec.WordsDraftStart
	case jobspec.RequestDraftShow:
		return jobspec.WordsDraftShow
	case jobspec.RequestDraftUse:
		return jobspec.WordsDraftUse
	case jobspec.RequestEdit:
		return jobspec.WordsEdit
	case jobspec.RequestSaveGameSettings:
		return jobspec.WordsSaveSettings
	case jobspec.RequestChangeRoom:
		return jobspec.WordsChangeRoom
	case jobspec.RequestReset:
		return jobspec.WordsReset
	case jobspec.RequestRetrigger:
		return "the Retrigger was not started"
	case jobspec.RequestStartAutoplay:
		return "the Autoplay run was not started"
	case jobspec.RequestDelete:
		return "the Message was not deleted"
	case jobspec.RequestSwipeSwitch:
		return "the Swipe was not switched"
	case jobspec.RequestStop:
		return "the Generation was not stopped"
	default:
		return "the request was not accepted"
	}
}

func (e *engine) refuseBusyLocked(gid jobspec.GameID, req jobspec.Request) jobspec.Reply {
	e.obs.Step(jobspec.ActRefused, obsFields(
		jobspec.FieldGame, string(gid),
		jobspec.FieldRequest, string(req),
	))
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 409,
			Reason: jobspec.ReasonBusy,
			Lines: []string{
				jobspec.BusyLead + wordsFor(req) + ".",
				jobspec.BusyWait,
			},
		},
	}
}

func (e *engine) staleReplyLocked(req jobspec.Request) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 409,
			Reason: jobspec.ReasonStaleGame,
			Lines: []string{
				jobspec.StaleLead + wordsFor(req) + ".",
				jobspec.StaleWhy,
			},
		},
	}
}

func (e *engine) lastChangedReplyLocked(req jobspec.Request) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 409,
			Reason: jobspec.ReasonLastChanged,
			Lines: []string{
				jobspec.LastChangedLead + wordsFor(req) + ".",
				jobspec.LastChangedWhy,
			},
		},
	}
}

func (e *engine) noMessageReplyLocked(req jobspec.Request) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 400,
			Reason: jobspec.ReasonNoMessage,
			Lines:  []string{wordsFor(req) + jobspec.NoMessageTail},
		},
	}
}

func (e *engine) invalidReplyLocked(line string) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 400,
			Reason: jobspec.ReasonInvalid,
			Lines:  []string{line},
		},
	}
}

func (e *engine) failedReplyLocked(line string) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 500,
			Reason: jobspec.ReasonFailed,
			Lines:  []string{line},
		},
	}
}

func (e *engine) acceptUpdateFailedLocked(err error) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 500,
			Reason: jobspec.ReasonFailed,
			Lines:  []string{failureSave(rawError(err)).Text},
		},
	}
}

func (e *engine) failRequestWithLineLocked(ctx context.Context, gid jobspec.GameID, line jobspec.FailureLine) jobspec.Reply {
	saved := e.trySetFailureLocked(ctx, gid, &line)
	if saved {
		e.bumpRevLocked()
	}
	return e.failedReplyLocked(line.Text)
}

func (e *engine) accept500Locked(ctx context.Context, gid jobspec.GameID, line jobspec.FailureLine) jobspec.Reply {
	saved := e.trySetFailureLocked(ctx, gid, &line)
	if saved {
		e.bumpRevLocked()
	}
	e.obs.Step(jobspec.ActAccept500, obsFields(jobspec.FieldGame, string(gid)))
	return e.failedReplyLocked(line.Text)
}

func (e *engine) resolveGameRefLocked(ctx context.Context, ref jobspec.GameRef, req jobspec.Request) (jobspec.GameID, *jobspec.Reply) {
	active, ok, err := e.deps.Store.Active(ctx)
	if err != nil {
		r := jobspec.Reply{
			Revision: jobspec.Revision(e.rev),
			Refusal: &jobspec.Refusal{
				Status: 500,
				Reason: jobspec.ReasonFailed,
				Lines:  []string{missingLineText(jobspec.RecordGame)},
			},
		}
		return "", &r
	}
	if !ok {
		r := jobspec.Reply{
			Revision: jobspec.Revision(e.rev),
			Refusal: &jobspec.Refusal{
				Status: 400,
				Reason: jobspec.ReasonNoGame,
				Lines:  []string{jobspec.NoActiveGame},
			},
		}
		return "", &r
	}
	switch ref.Kind {
	case jobspec.NamesGame:
		if ref.Game != active {
			e.obs.Step(jobspec.ActStaleRefused, obsFields(
				jobspec.FieldGame, string(ref.Game),
			))
			r := e.staleReplyLocked(req)
			return "", &r
		}
		return active, nil
	case jobspec.NamesNoGame:
		e.obs.Step(jobspec.ActStaleRefused, obsFields(
			jobspec.FieldGame, "",
		))
		r := e.staleReplyLocked(req)
		return "", &r
	default:
		return active, nil
	}
}

func (e *engine) readGameForRequestLocked(ctx context.Context, gid jobspec.GameID) (jobspec.Game, *jobspec.Reply) {
	g, err := e.deps.Store.Game(ctx, gid)
	if err != nil {
		line := failureMissing(readErrorRecord(err, jobspec.RecordGame), rawError(err))
		r := e.failRequestWithLineLocked(ctx, gid, line)
		return g, &r
	}
	return g, nil
}

func (e *engine) readStoryForRequestLocked(ctx context.Context, gid jobspec.GameID) (jobspec.Story, *jobspec.Reply) {
	st, err := e.deps.Store.Story(ctx, gid)
	if err != nil {
		line := failureMissing(readErrorRecord(err, jobspec.RecordStory), rawError(err))
		r := e.failRequestWithLineLocked(ctx, gid, line)
		return nil, &r
	}
	return st, nil
}

func (e *engine) Send(ctx context.Context, ref jobspec.GameRef, action jobspec.Action) jobspec.Reply {
	if action.Kind == jobspec.Typed && strings.TrimSpace(action.Text) == "" {
		action.Kind = jobspec.Continue
	}
	if action.Kind == jobspec.Continue {
		action.Text = ""
	}
	var reply jobspec.Reply
	e.locked(func() {
		reply = e.sendLocked(ctx, ref, action)
	})
	return reply
}

func (e *engine) sendLocked(ctx context.Context, ref jobspec.GameRef, action jobspec.Action) jobspec.Reply {
	switch action.Kind {
	case jobspec.Typed, jobspec.Continue, jobspec.Guide, jobspec.Impersonate, jobspec.Options:
	default:
		return e.invalidReplyLocked("The Action was not sent: The Action is not valid.")
	}

	gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestAction)
	if pr != nil {
		return *pr
	}
	if e.sendHeldLocked(gid) {
		return e.refuseBusyLocked(gid, jobspec.RequestAction)
	}
	if action.Kind == jobspec.Guide && strings.TrimSpace(action.Text) == "" {
		return e.invalidReplyLocked("The guide was not sent: The guide is empty.")
	}
	if action.Kind == jobspec.Options {
		st, err := e.deps.Store.Story(ctx, gid)
		if err != nil {
			line := failureMissing(readErrorRecord(err, jobspec.RecordStory), rawError(err))
			return e.failRequestWithLineLocked(ctx, gid, line)
		}
		if len(st) == 0 {
			return e.invalidReplyLocked("The options were not requested: The story has no text.")
		}
	}

	gameRec, gerr := e.deps.Store.Game(ctx, gid)
	if gerr != nil {
		line := failureMissing(readErrorRecord(gerr, jobspec.RecordGame), rawError(gerr))
		return e.accept500Locked(ctx, gid, line)
	}
	if action.Kind != jobspec.Options {
		if err := e.deps.Store.Read(ctx, gid, jobspec.RecordStartState); err != nil {
			if !errors.Is(err, jobspec.ErrNoRoom) {
				line := failureMissing(readErrorRecord(err, jobspec.RecordStartState), rawError(err))
				return e.accept500Locked(ctx, gid, line)
			}
		}
	}
	if gameRec.Failure != nil {
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			return tx.SetFailure(ctx, gid, nil)
		})
		if err != nil {
			return e.acceptUpdateFailedLocked(err)
		}
	}

	id, seq := e.allocJobLocked()
	jctx, cancel := context.WithCancel(context.Background())
	kind := kindAct
	step := jobspec.StepWrite
	inp := false
	wa := true
	fromBox := true
	fire := true
	switch action.Kind {
	case jobspec.Options:
		kind = kindOptions
		step = jobspec.StepOptions
		wa = false
		inp = false
		fire = false
	case jobspec.Impersonate:
		kind = kindImp
		fromBox = true
		inp = false
		fire = true
	case jobspec.Typed:
		kind = kindAct
		inp = true
		fromBox = true
		fire = true
	case jobspec.Guide:
		kind = kindAct
		inp = false
		fromBox = true
		fire = true
	case jobspec.Continue:
		kind = kindAct
		inp = false
		fromBox = false
		fire = true
	}
	j := &job{
		id:           id,
		seq:          seq,
		game:         gid,
		kind:         kind,
		step:         step,
		state:        jobLive,
		ctx:          jctx,
		cancel:       cancel,
		fromBox:      fromBox,
		action:       action,
		inp:          inp,
		wa:           wa,
		fire:         fire,
		targetKind:   jobspec.KindNarration,
		lineSaved:    true,
	}
	gr := e.rtLocked(gid)
	if action.Kind != jobspec.Continue {
		gr.givenBack = nil
	}
	gr.live[id] = j
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActSendAccept, obsFields(
		jobspec.FieldGame, string(gid),
		jobspec.FieldKind, string(action.Kind),
		jobspec.FieldJob, string(id),
		jobspec.FieldWriteAhead, j.wa,
	))
	e.wg.Add(1)
	go e.runJob(j)
	return jobspec.Reply{Revision: jobspec.Revision(e.rev)}
}

func (e *engine) Retry(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestRetry)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestRetry)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestRetry)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Retry was not started: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestRetry)
			return
		}
		if last.Kind == jobspec.KindInput {
			reply = e.invalidReplyLocked("The Retry was not started: The last Message has no Retry.")
			return
		}
		if last.Kind != jobspec.KindNarration &&
			last.Kind != jobspec.KindEvent &&
			last.Kind != jobspec.KindImpersonate {
			reply = e.invalidReplyLocked("The Retry was not started: The last Message has no Retry.")
			return
		}
		gameRec, pr := e.readGameForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if gameRec.Failure != nil {
			err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
				return tx.SetFailure(ctx, gid, nil)
			})
			if err != nil {
				reply = e.acceptUpdateFailedLocked(err)
				return
			}
		}

		id, seq := e.allocJobLocked()
		jctx, cancel := context.WithCancel(context.Background())
		step := jobspec.StepWrite
		fire := true
		ev := false
		if last.Kind == jobspec.KindEvent {
			step = jobspec.StepEvent
			fire = false
			ev = false
		}
		j := &job{
			id:         id,
			seq:        seq,
			game:       gid,
			kind:       kindRetry,
			step:       step,
			state:      jobLive,
			ctx:        jctx,
			cancel:     cancel,
			fromBox:    false,
			wa:         true,
			fire:       fire,
			ev:         ev,
			targetKind: last.Kind,
			targetMsg:  last.ID,
			lineSaved:  true,
		}
		gr := e.rtLocked(gid)
		gr.live[id] = j
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActRetryAccept, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldJob, string(id),
			jobspec.FieldWriteAhead, j.wa,
		))
		e.wg.Add(1)
		go e.runJob(j)
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) Retrigger(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestRetrigger)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestRetrigger)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestRetrigger)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Retrigger was not started: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestRetrigger)
			return
		}
		if !last.HasEvent || (last.Kind != jobspec.KindNarration && last.Kind != jobspec.KindImpersonate) {
			reply = e.invalidReplyLocked("The Retrigger was not started: The last Message has no event record.")
			return
		}
		gameRec, pr := e.readGameForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if gameRec.Failure != nil {
			err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
				return tx.SetFailure(ctx, gid, nil)
			})
			if err != nil {
				reply = e.acceptUpdateFailedLocked(err)
				return
			}
		}

		id, seq := e.allocJobLocked()
		jctx, cancel := context.WithCancel(context.Background())
		j := &job{
			id:          id,
			seq:         seq,
			game:        gid,
			kind:        kindRetrigger,
			step:        jobspec.StepEvent,
			state:       jobLive,
			ctx:         jctx,
			cancel:      cancel,
			wa:          true,
			fire:        false,
			ev:          true,
			targetKind:  last.Kind,
			targetMsg:   last.ID,
			lineSaved:   true,
		}
		gr := e.rtLocked(gid)
		gr.live[id] = j
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActRetriggerAccept, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldJob, string(id),
			jobspec.FieldWriteAhead, j.wa,
		))
		e.wg.Add(1)
		go e.runJob(j)
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) Rewrite(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID, request string) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestRewrite)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestRewrite)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestRewrite)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Draft was not started: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestRewrite)
			return
		}
		if strings.TrimSpace(request) == "" {
			reply = e.invalidReplyLocked(jobspec.DraftRequestEmpty)
			return
		}
		gameRec, pr := e.readGameForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if err := e.deps.Store.Read(ctx, gid, jobspec.RecordStartState); err != nil {
			line := startStateFailureLine(err)
			reply = e.failRequestWithLineLocked(ctx, gid, line)
			return
		}
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			if err := tx.AddChatRequest(ctx, gid, last.ID, request); err != nil {
				return err
			}
			if gameRec.Failure != nil {
				return tx.SetFailure(ctx, gid, nil)
			}
			return nil
		})
		if err != nil {
			reply = e.acceptUpdateFailedLocked(err)
			return
		}

		id, seq := e.allocJobLocked()
		jctx, cancel := context.WithCancel(context.Background())
		j := &job{
			id:           id,
			seq:          seq,
			game:         gid,
			kind:         kindDraft,
			step:         jobspec.StepWrite,
			state:        jobLive,
			ctx:          jctx,
			cancel:       cancel,
			targetMsg:    last.ID,
			draftRequest: request,
			lineSaved:    true,
		}
		gr := e.rtLocked(gid)
		gr.live[id] = j
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActDraftAccept, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldJob, string(id),
			jobspec.FieldAgain, false,
		))
		e.wg.Add(1)
		go e.runJob(j)
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) AnotherDraft(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestAnotherDraft)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestAnotherDraft)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestAnotherDraft)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Draft was not started: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestAnotherDraft)
			return
		}
		if len(last.Chat) == 0 {
			reply = e.invalidReplyLocked(jobspec.DraftNoRequest)
			return
		}
		gameRec, pr := e.readGameForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if err := e.deps.Store.Read(ctx, gid, jobspec.RecordStartState); err != nil {
			line := startStateFailureLine(err)
			reply = e.failRequestWithLineLocked(ctx, gid, line)
			return
		}
		if gameRec.Failure != nil {
			err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
				return tx.SetFailure(ctx, gid, nil)
			})
			if err != nil {
				reply = e.acceptUpdateFailedLocked(err)
				return
			}
		}
		lastReq := last.Chat[len(last.Chat)-1].Text
		id, seq := e.allocJobLocked()
		jctx, cancel := context.WithCancel(context.Background())
		j := &job{
			id:           id,
			seq:          seq,
			game:         gid,
			kind:         kindDraft,
			step:         jobspec.StepWrite,
			state:        jobLive,
			ctx:          jctx,
			cancel:       cancel,
			targetMsg:    last.ID,
			draftRequest: lastReq,
			lineSaved:    true,
		}
		gr := e.rtLocked(gid)
		gr.live[id] = j
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActDraftAccept, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldJob, string(id),
			jobspec.FieldAgain, true,
		))
		e.wg.Add(1)
		go e.runJob(j)
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) DraftShow(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID, draftID jobspec.DraftID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestDraftShow)
			return
		}
		if draftID == "" {
			reply = e.invalidReplyLocked(jobspec.DraftNotShown)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestDraftShow)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestDraftShow)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked(jobspec.DraftNotShown)
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestDraftShow)
			return
		}
		foundLast := false
		foundEarlier := false
		if len(last.Chat) > 0 {
			lastReq := last.Chat[len(last.Chat)-1]
			for _, d := range lastReq.Drafts {
				if d.ID == draftID {
					foundLast = true
					break
				}
			}
			if !foundLast {
				for i := 0; i < len(last.Chat)-1; i++ {
					for _, d := range last.Chat[i].Drafts {
						if d.ID == draftID {
							foundEarlier = true
							break
						}
					}
					if foundEarlier {
						break
					}
				}
			}
		}
		if foundLast {
			reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
			return
		}
		if foundEarlier {
			reply = e.invalidReplyLocked(jobspec.DraftOldRequest)
			return
		}
		reply = e.invalidReplyLocked(jobspec.DraftNotShown)
	})
	return reply
}

func (e *engine) recordUseFailureLocked(ctx context.Context, gid jobspec.GameID, kind jobspec.FailKind, line jobspec.FailureLine) jobspec.Reply {
	saved := e.trySetFailureRecoverLocked(ctx, gid, &line)
	if saved {
		e.bumpRevLocked()
	}
	e.obs.Step(jobspec.ActUseAcceptFails, obsFields(
		jobspec.FieldGame, string(gid),
		jobspec.FieldKind, string(kind),
	))
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev),
		Refusal: &jobspec.Refusal{
			Status: 500,
			Reason: jobspec.ReasonFailed,
			Lines:  []string{line.Text},
		},
	}
}

func (e *engine) recordUseFailure(ctx context.Context, gid jobspec.GameID, kind jobspec.FailKind, line jobspec.FailureLine) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		reply = e.recordUseFailureLocked(ctx, gid, kind, line)
	})
	return reply
}

func (e *engine) DraftUse(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID, draftID jobspec.DraftID) (reply jobspec.Reply) {
	var targetGame jobspec.GameID
	defer func() {
		if r := recover(); r != nil {
			if targetGame != "" {
				reply = e.recordUseFailure(ctx, targetGame, jobspec.FailInternal, failureInternal(fmt.Sprint(r)))
			} else {
				reply = jobspec.Reply{
					Revision: e.Revision(),
					Refusal: &jobspec.Refusal{
						Status: 500,
						Reason: jobspec.ReasonFailed,
						Lines:  []string{jobspec.LineInternal},
					},
				}
			}
		}
	}()
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestDraftUse)
			return
		}
		if draftID == "" {
			reply = e.invalidReplyLocked(jobspec.DraftNotUsed)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestDraftUse)
		if pr != nil {
			reply = *pr
			return
		}
		targetGame = gid
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestDraftUse)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked(jobspec.DraftNotUsed)
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestDraftUse)
			return
		}
		var found *jobspec.Draft
		for _, req := range last.Chat {
			for i := range req.Drafts {
				if req.Drafts[i].ID == draftID {
					d := req.Drafts[i]
					found = &d
					break
				}
			}
			if found != nil {
				break
			}
		}
		if found == nil {
			reply = e.invalidReplyLocked(jobspec.DraftNotUsed)
			return
		}
		if found.Used {
			reply = e.invalidReplyLocked(jobspec.DraftAlreadySwipe)
			return
		}
		if err := e.deps.Store.Read(ctx, gid, jobspec.RecordStartState); err != nil {
			kind, line := useFailureFromRead(err)
			reply = e.recordUseFailureLocked(ctx, gid, kind, line)
			return
		}

		isTypedInput := last.Kind == jobspec.KindInput
		isNarrLike := last.Kind == jobspec.KindNarration || last.Kind == jobspec.KindEvent
		var j *job
		if !isTypedInput {
			id, seq := e.allocJobLocked()
			jctx, cancel := context.WithCancel(context.Background())
			j = &job{
				id:         id,
				seq:        seq,
				game:       gid,
				kind:       kindUse,
				step:       jobspec.StepQuantify,
				state:      jobLive,
				ctx:        jctx,
				cancel:     cancel,
				wa:         true,
				saved:      true,
				text:       found.Text,
				targetKind: last.Kind,
				targetMsg:  last.ID,
				fire:       last.Kind == jobspec.KindNarration || last.Kind == jobspec.KindImpersonate,
				ev:         last.Kind == jobspec.KindEvent,
				narr:       isNarrLike,
				lineSaved:  true,
			}
		}
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			if err := tx.DraftUse(ctx, gid, last.ID, draftID); err != nil {
				return err
			}
			if isNarrLike {
				if err := tx.SetDock(ctx, gid, jobspec.Dock{}); err != nil {
					return err
				}
			}
			if !isTypedInput {
				if err := tx.SetFailure(ctx, gid, nil); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			if j != nil {
				j.cancel()
			}
			kind, line := useFailureFromStore(err)
			reply = e.recordUseFailureLocked(ctx, gid, kind, line)
			return
		}
		gr := e.rtLocked(gid)
		if isTypedInput {
			e.bumpRevLocked()
			e.obs.Step(jobspec.ActUseAccept, obsFields(jobspec.FieldGame, string(gid)))
			reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
			return
		}
		if isNarrLike {
			gr.narrSeq = j.seq
			gr.dockSeq = 0
		}
		gr.live[j.id] = j
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActUseAccept, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldJob, string(j.id),
			jobspec.FieldWriteAhead, j.wa,
		))
		e.wg.Add(1)
		go e.runJob(j)
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) Edit(ctx context.Context, ref jobspec.GameRef, message jobspec.MessageID, text string) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if message == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestEdit)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestEdit)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestEdit)
			return
		}
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			return tx.Edit(ctx, gid, message, text)
		})
		if err != nil {
			reply = e.failedReplyLocked(failureSave(rawError(err)).Text)
			return
		}
		e.bumpRevLocked()
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) Delete(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestDelete)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestDelete)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestDelete)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Message was not deleted: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestDelete)
			return
		}
		if len(story) <= 1 {
			reply = e.invalidReplyLocked("The Message was not deleted: The opening Narration cannot be deleted.")
			return
		}
		prev := story[len(story)-2]
		offers := prev.HasEvent && (prev.Kind == jobspec.KindNarration || prev.Kind == jobspec.KindImpersonate)
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			if err := tx.DeleteLast(ctx, gid); err != nil {
				return err
			}
			if err := tx.SetFailure(ctx, gid, nil); err != nil {
				return err
			}
			return tx.SetDock(ctx, gid, jobspec.Dock{})
		})
		if err != nil {
			reply = e.acceptUpdateFailedLocked(err)
			return
		}
		gr := e.rtLocked(gid)
		gr.dockSeq = 0
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActRemoveLastMessage, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldOffersRetrigger, offers,
		))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) SwitchSwipe(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID, swipe int) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestSwipeSwitch)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestSwipeSwitch)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestSwipeSwitch)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Swipe was not switched: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestSwipeSwitch)
			return
		}
		if swipe < 1 || swipe > last.Swipes {
			reply = e.invalidReplyLocked("The Swipe was not switched: No such Swipe.")
			return
		}
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			if err := tx.SwitchSwipe(ctx, gid, last.ID, swipe); err != nil {
				return err
			}
			if err := tx.SetFailure(ctx, gid, nil); err != nil {
				return err
			}
			return tx.SetDock(ctx, gid, jobspec.Dock{})
		})
		if err != nil {
			reply = e.acceptUpdateFailedLocked(err)
			return
		}
		gr := e.rtLocked(gid)
		gr.dockSeq = 0
		offers := false
		if st2, err := e.deps.Store.Story(ctx, gid); err == nil && len(st2) > 0 {
			m := st2[len(st2)-1]
			offers = m.HasEvent && (m.Kind == jobspec.KindNarration || m.Kind == jobspec.KindImpersonate)
		}
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActSwipeSwitch, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldOffersRetrigger, offers,
		))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) ChangeRoom(ctx context.Context, ref jobspec.GameRef, lastID jobspec.MessageID, room jobspec.RoomID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if lastID == "" {
			reply = e.noMessageReplyLocked(jobspec.RequestChangeRoom)
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestChangeRoom)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestChangeRoom)
			return
		}
		story, pr := e.readStoryForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if len(story) == 0 {
			reply = e.invalidReplyLocked("The Room was not changed: The story has no Messages.")
			return
		}
		last := story[len(story)-1]
		if last.ID != lastID {
			reply = e.lastChangedReplyLocked(jobspec.RequestChangeRoom)
			return
		}
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			return tx.SetRoom(ctx, gid, last.ID, room)
		})
		if err != nil {
			if errors.Is(err, jobspec.ErrNoRoom) {
				reply = e.invalidReplyLocked("The Room was not changed: The Room does not exist.")
				return
			}
			reply = e.failedReplyLocked(failureSave(rawError(err)).Text)
			return
		}
		e.bumpRevLocked()
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) SaveGameSettings(ctx context.Context, ref jobspec.GameRef, settings jobspec.Settings) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if strings.TrimSpace(settings.Name) == "" {
			reply = e.invalidReplyLocked("The Game settings were not saved: The Display name is empty.")
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestSaveGameSettings)
		if pr != nil {
			reply = *pr
			return
		}
		if e.sendHeldLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestSaveGameSettings)
			return
		}
		err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			return tx.SetSettings(ctx, gid, settings)
		})
		if err != nil {
			reply = e.acceptUpdateFailedLocked(err)
			return
		}
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActSaveGameSettings, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldToggle, settings.OptionsAfterNarration,
		))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) Stop(ctx context.Context, ref jobspec.GameRef) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestStop)
		if pr != nil {
			reply = *pr
			return
		}
		busy := e.busyLocked(gid)
		var dock jobspec.Dock
		dockRead := false
		if busy {
			d, err := e.deps.Store.Dock(ctx, gid)
			if err != nil {
				e.obs.Step(jobspec.ActStopFails, obsFields(jobspec.FieldGame, string(gid)))
				reply = jobspec.Reply{
					Revision: jobspec.Revision(e.rev),
					Refusal: &jobspec.Refusal{
						Status: 500,
						Reason: jobspec.ReasonFailed,
						Lines:  []string{jobspec.StopNotDone},
					},
				}
				return
			}
			dock = d
			dockRead = true
		} else {
			if d, err := e.deps.Store.Dock(ctx, gid); err == nil {
				dock = d
				dockRead = true
			}
		}
		if gr := e.games[gid]; gr != nil {
			for id, j := range gr.live {
				if j.state == jobLive {
					if j.fromBox && !j.saved {
						e.giveBackLocked(j)
					}
					j.state = jobDead
					j.cancel()
					delete(gr.live, id)
				}
			}
			if gr.run != nil {
				gr.run.active = false
				gr.run.cancel()
				gr.run = nil
			}
		}
		_ = e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
			if err := tx.SetFailure(ctx, gid, nil); err != nil {
				return err
			}
			if dockRead {
				if err := tx.SetDock(ctx, gid, jobspec.Dock{
					Offered: dock.Offered,
					Failure: nil,
				}); err != nil {
					return err
				}
			}
			return nil
		})
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActStop, obsFields(jobspec.FieldGame, string(gid)))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) Reset(ctx context.Context, ref jobspec.GameRef) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestReset)
		if pr != nil {
			reply = *pr
			return
		}
		newID, err := e.deps.Store.Reset(ctx, gid)
		if err != nil {
			var line jobspec.FailureLine
			var re *jobspec.ReadError
			if errors.As(err, &re) {
				line = failureMissing(re.Record, rawError(err))
			} else {
				line = failureSave(rawError(err))
			}
			reply = e.failedReplyLocked(line.Text)
			return
		}
		if gr := e.games[gid]; gr != nil {
			for id, j := range gr.live {
				if j.state == jobLive {
					j.state = jobDead
					j.cancel()
					delete(gr.live, id)
				}
			}
			if gr.run != nil {
				gr.run.active = false
				gr.run.cancel()
				gr.run = nil
			}
		}
		delete(e.games, gid)
		delete(e.games, newID)
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActResetGame, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldInto, string(newID),
		))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) SwitchGame(ctx context.Context, game jobspec.GameID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		if game == "" {
			reply = e.invalidReplyLocked("The active Game was not switched: The Game is not valid.")
			return
		}
		active, ok, err := e.deps.Store.Active(ctx)
		if err != nil {
			reply = e.failedReplyLocked(failureMissing(jobspec.RecordGame, rawError(err)).Text)
			return
		}
		if ok && active == game {
			reply = e.invalidReplyLocked("The active Game was not switched: The Game is already active.")
			return
		}
		if err := e.deps.Store.SetActive(ctx, game); err != nil {
			reply = e.failedReplyLocked(failureSave(rawError(err)).Text)
			return
		}
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActSwitchGame, obsFields(jobspec.FieldGame, string(game)))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) CreateGame(ctx context.Context) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		id, err := e.deps.Store.Create(ctx)
		if err != nil {
			reply = e.failedReplyLocked(failureSave(rawError(err)).Text)
			return
		}
		delete(e.games, id)
		e.bumpRevLocked()
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) RemoveGame(ctx context.Context, game jobspec.GameID) jobspec.Reply {
	var reply jobspec.Reply
	e.locked(func() {
		active, ok, err := e.deps.Store.Active(ctx)
		if err != nil {
			reply = e.failedReplyLocked(failureMissing(jobspec.RecordGame, rawError(err)).Text)
			return
		}
		if ok && active == game {
			name := ""
			if s, serr := e.deps.Store.Settings(ctx, game); serr == nil {
				name = s.Name
			}
			line := jobspec.DeleteActiveLead + name + jobspec.DeleteActiveTail
			reply = e.invalidReplyLocked(line)
			return
		}
		if err := e.deps.Store.Delete(ctx, game); err != nil {
			reply = e.failedReplyLocked(failureSave(rawError(err)).Text)
			return
		}
		if gr := e.games[game]; gr != nil {
			for id, j := range gr.live {
				if j.state == jobLive {
					j.state = jobDead
					j.cancel()
					delete(gr.live, id)
				}
			}
			if gr.run != nil {
				gr.run.active = false
				gr.run.cancel()
				gr.run = nil
			}
		}
		delete(e.games, game)
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActRemoveGame, obsFields(jobspec.FieldGame, string(game)))
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}
```

```go
// file: internal/application/jobengine/autoplay.go
package jobengine

import (
	"context"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
)

func (e *engine) StartAutoplay(ctx context.Context, ref jobspec.GameRef, cycles *int) jobspec.Reply {
	budget := jobspec.DefaultAutoplayRun
	if cycles != nil {
		budget = *cycles
	}
	var reply jobspec.Reply
	e.locked(func() {
		if budget < 1 || budget > 100 {
			reply = e.invalidReplyLocked("The Autoplay run was not started: The number of cycles must be from 1 to 100.")
			return
		}
		gid, pr := e.resolveGameRefLocked(ctx, ref, jobspec.RequestStartAutoplay)
		if pr != nil {
			reply = *pr
			return
		}
		if e.busyLocked(gid) {
			reply = e.refuseBusyLocked(gid, jobspec.RequestStartAutoplay)
			return
		}
		gameRec, pr := e.readGameForRequestLocked(ctx, gid)
		if pr != nil {
			reply = *pr
			return
		}
		if gameRec.Failure != nil {
			err := e.deps.Store.Update(ctx, gid, func(tx jobspec.Tx) error {
				return tx.SetFailure(ctx, gid, nil)
			})
			if err != nil {
				reply = e.acceptUpdateFailedLocked(err)
				return
			}
		}
		rctx, rcancel := context.WithCancel(context.Background())
		r := &runState{
			id:     e.allocRunLocked(),
			game:   gid,
			budget: budget,
			cycles: 0,
			active: true,
			ctx:    rctx,
			cancel: rcancel,
		}
		gr := e.rtLocked(gid)
		gr.run = r
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActStartRun, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldBudget, budget,
		))
		e.wg.Add(1)
		go e.runNext(gid, r)
		reply = jobspec.Reply{Revision: jobspec.Revision(e.rev)}
	})
	return reply
}

func (e *engine) runNext(gid jobspec.GameID, r *runState) {
	defer e.wg.Done()
	e.locked(func() {
		if e.closing {
			return
		}
		gr := e.rtLocked(gid)
		if gr.run != r || !r.active {
			return
		}
		if len(gr.live) > 0 {
			return
		}
		if r.cycles >= r.budget {
			e.releaseRunLocked(gid, r)
			return
		}

		story, err := e.deps.Store.Story(r.ctx, gid)
		if err != nil {
			line := failureMissing(readErrorRecord(err, jobspec.RecordStory), rawError(err))
			e.finishRunAcceptFailLocked(gid, r, line)
			return
		}
		if len(story) == 0 {
			line := failureMissing(jobspec.RecordStory, "the story has no Messages")
			e.finishRunAcceptFailLocked(gid, r, line)
			return
		}
		last := story[len(story)-1]

		kind := kindAct
		inp := false
		action := jobspec.Action{Kind: jobspec.Continue}
		wa := true
		fire := true
		if last.Kind == jobspec.KindInput || last.Kind == jobspec.KindImpersonate {
			action = jobspec.Action{Kind: jobspec.Continue}
		} else {
			dock, derr := e.deps.Store.Dock(r.ctx, gid)
			if derr != nil {
				line := failureMissing(readErrorRecord(derr, jobspec.RecordDock), rawError(derr))
				e.finishRunAcceptFailLocked(gid, r, line)
				return
			}
			if len(dock.Offered) > 0 {
				action = jobspec.Action{Kind: jobspec.Typed, Text: dock.Offered[0]}
				inp = true
			} else {
				kind = kindImp
				action = jobspec.Action{Kind: jobspec.Impersonate}
				inp = false
			}
		}

		id, seq := e.allocJobLocked()
		jctx, cancel := context.WithCancel(context.Background())
		j := &job{
			id:         id,
			seq:        seq,
			game:       gid,
			kind:       kind,
			step:       jobspec.StepWrite,
			state:      jobLive,
			ctx:        jctx,
			cancel:     cancel,
			fromBox:    false,
			action:     action,
			inp:        inp,
			wa:         wa,
			fire:       fire,
			targetKind: jobspec.KindNarration,
			run:        r,
			lineSaved:  true,
		}
		gr.live[id] = j
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActRunNext, obsFields(
			jobspec.FieldGame, string(gid),
			jobspec.FieldJob, string(id),
			jobspec.FieldWriteAhead, wa,
		))
		e.wg.Add(1)
		go e.runJob(j)
	})
}

func (e *engine) finishRunAcceptFailLocked(gid jobspec.GameID, r *runState, line jobspec.FailureLine) {
	gr := e.rtLocked(gid)
	if gr.run != r || !r.active {
		return
	}
	_ = e.trySetFailureLocked(r.ctx, gid, &line)
	gr.run = nil
	r.active = false
	r.cancel()
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActRunAcceptFails, obsFields(jobspec.FieldGame, string(gid)))
}

func (e *engine) releaseRunLocked(gid jobspec.GameID, r *runState) {
	gr := e.rtLocked(gid)
	if gr.run != r || !r.active {
		return
	}
	gr.run = nil
	r.active = false
	r.cancel()
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActRunRelease, obsFields(jobspec.FieldGame, string(gid)))
}
```

```go
// file: internal/application/jobengine/job.go
package jobengine

import (
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
)

func (e *engine) runJob(j *job) {
	defer e.wg.Done()
	for {
		var step jobspec.Step
		proceed := false
		e.locked(func() {
			if e.closing {
				if j.state == jobLive {
					j.state = jobDone
				}
				return
			}
			if j.state == jobDead {
				e.reportLateLocked(j)
				return
			}
			if j.state != jobLive {
				return
			}
			if !j.started {
				j.started = true
				e.bumpRevLocked()
			}
			step = j.step
			proceed = true
		})
		if !proceed {
			return
		}

		var pan any
		func() {
			defer func() {
				if r := recover(); r != nil {
					pan = r
				}
			}()
			switch step {
			case jobspec.StepWrite:
				e.runWrite(j)
			case jobspec.StepQuantify:
				e.runQuantify(j)
			case jobspec.StepEvent:
				e.runEvent(j)
			case jobspec.StepOptions:
				e.runOptions(j)
			case jobspec.StepWriteAhead:
				e.runWriteAhead(j)
			default:
				panic(fmt.Sprintf("unknown step %q", step))
			}
		}()
		if pan != nil {
			e.handleJobPanic(j, step, pan)
			return
		}

		var st jobState
		e.locked(func() {
			st = j.state
		})
		if st == jobDead {
			e.reportLate(j)
			return
		}
		if st != jobLive {
			return
		}
	}
}

func (e *engine) checkLiveLocked(j *job) bool {
	if e.closing {
		if j.state == jobLive {
			j.state = jobDone
		}
		return false
	}
	if j.state != jobLive {
		if j.state == jobDead {
			e.reportLateLocked(j)
		}
		return false
	}
	return true
}

func (e *engine) reportLate(j *job) {
	e.locked(func() {
		e.reportLateLocked(j)
	})
}

func (e *engine) reportLateLocked(j *job) {
	if e.closing {
		return
	}
	if j.state != jobDead || j.lateReported {
		return
	}
	j.lateReported = true
	e.obs.Step(jobspec.ActLateAnswer, obsFields(jobspec.FieldJob, string(j.id)))
}

func (e *engine) giveBackLocked(j *job) {
	if !j.fromBox || j.saved {
		return
	}
	gr := e.rtLocked(j.game)
	if gr.givenBack != nil {
		return
	}
	a := j.action
	gr.givenBack = &a
}

func (e *engine) finishJobLocked(j *job) {
	if j.state != jobLive {
		return
	}
	j.state = jobDone
	if gr := e.games[j.game]; gr != nil {
		delete(gr.live, j.id)
	}
	e.bumpRevLocked()

	if j.run == nil {
		return
	}
	gr := e.games[j.game]
	if gr == nil || gr.run != j.run || !j.run.active {
		return
	}
	r := j.run
	if j.fail != nil {
		gr.run = nil
		r.active = false
		r.cancel()
		e.bumpRevLocked()
		return
	}
	if j.producedCycle {
		r.cycles++
	}
	if r.cycles >= r.budget {
		e.releaseRunLocked(j.game, r)
		return
	}
	e.wg.Add(1)
	go e.runNext(j.game, r)
}

func (e *engine) handleJobPanic(j *job, step jobspec.Step, panVal any) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		line := failureInternal(fmt.Sprint(panVal))
		saved := e.trySetFailureRecoverLocked(j.ctx, j.game, &line)
		j.lineSaved = saved
		j.fail = &line
		if j.fromBox && !j.saved {
			e.giveBackLocked(j)
		}
		fields := obsFields(jobspec.FieldJob, string(j.id))
		if !saved {
			fields[jobspec.FieldLineSaved] = false
		}
		e.bumpRevLocked()
		if step == jobspec.StepWrite {
			fields[jobspec.FieldKind] = string(jobspec.FailInternal)
			e.obs.Step(jobspec.ActWriteFails, fields)
		} else {
			e.obs.Step(jobspec.ActPanic, fields)
		}
		e.finishJobLocked(j)
	})
}

func narratorInput(j *job) string {
	switch j.kind {
	case kindAct, kindImp:
		return j.action.Text
	default:
		return ""
	}
}

func (e *engine) runWrite(j *job) {
	if j.kind == kindDraft {
		text, err := e.deps.Model.Draft(j.ctx, jobspec.Call{
			Game:  j.game,
			Input: j.draftRequest,
		})
		if err != nil {
			line, fk := lineFromCallError(err)
			e.commitWriteFailure(j, line, fk, -1, true, err.Error())
			return
		}
		if text == "" {
			e.commitWriteFailure(j, failureEmpty(), jobspec.FailEmpty, -1, true, "empty answer")
			return
		}
		e.commitWriteOK(j, text, jobspec.Settings{})
		return
	}

	settings, err := e.deps.Store.Settings(j.ctx, j.game)
	if err != nil {
		line := failureMissing(readErrorRecord(err, jobspec.RecordSettings), rawError(err))
		e.commitWriteFailure(j, line, jobspec.FailMissing, 0, false, "")
		return
	}
	if err := e.deps.Store.Read(j.ctx, j.game, jobspec.RecordWorld); err != nil {
		line, fk := mapRecordReadFailure(err, jobspec.RecordWorld, true)
		e.commitWriteFailure(j, line, fk, 0, false, "")
		return
	}

	text, err := e.deps.Model.Narrator(j.ctx, jobspec.Call{
		Game:  j.game,
		Input: narratorInput(j),
	})
	if err != nil {
		line, fk := lineFromCallError(err)
		e.commitWriteFailure(j, line, fk, -1, true, err.Error())
		return
	}
	if text == "" {
		e.commitWriteFailure(j, failureEmpty(), jobspec.FailEmpty, -1, true, "empty answer")
		return
	}
	if err := e.deps.Store.Read(j.ctx, j.game, jobspec.RecordStartState); err != nil {
		line, fk := mapStartStateFailure(err)
		e.commitWriteFailure(j, line, fk, 1, true, "")
		return
	}
	e.commitWriteOK(j, text, settings)
}

func (e *engine) commitWriteFailure(j *job, line jobspec.FailureLine, fk jobspec.FailKind, healthAction int, record bool, recErr string) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		e.failWriteLocked(j, line, fk, healthAction, record, recErr)
	})
}

func (e *engine) failWriteLocked(j *job, line jobspec.FailureLine, fk jobspec.FailKind, healthAction int, record bool, recErr string) {
	saved := e.trySetFailureLocked(j.ctx, j.game, &line)
	if healthAction < 0 {
		e.setHealthLocked(jobspec.RoleNarrator, jobspec.Degraded)
	} else if healthAction > 0 {
		e.setHealthLocked(jobspec.RoleNarrator, jobspec.Healthy)
	}
	if record {
		e.recordCallLocked(j.ctx, j.game, jobspec.RoleNarrator, recErr)
	}
	j.lineSaved = saved
	j.fail = &line
	if j.fromBox && !j.saved {
		e.giveBackLocked(j)
	}
	fields := obsFields(
		jobspec.FieldJob, string(j.id),
		jobspec.FieldKind, string(fk),
	)
	if !saved {
		fields[jobspec.FieldLineSaved] = false
	}
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActWriteFails, fields)
	e.finishJobLocked(j)
}

func (e *engine) commitWriteOK(j *job, text string, settings jobspec.Settings) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		var updateErr error
		switch j.kind {
		case kindAct:
			entries := make([]jobspec.StoryEntry, 0, 2)
			if j.inp {
				entries = append(entries, jobspec.StoryEntry{
					Kind: jobspec.KindInput,
					Text: j.action.Text,
				})
			}
			entries = append(entries, jobspec.StoryEntry{
				Kind: jobspec.KindNarration,
				Text: text,
			})
			updateErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				if err := tx.SaveText(j.ctx, j.game, entries...); err != nil {
					return err
				}
				return tx.SetDock(j.ctx, j.game, jobspec.Dock{})
			})
		case kindImp:
			updateErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				return tx.SaveText(j.ctx, j.game, jobspec.StoryEntry{
					Kind: jobspec.KindImpersonate,
					Text: text,
				})
			})
		case kindRetry:
			updateErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				if err := tx.AddSwipe(j.ctx, j.game, j.targetMsg, text); err != nil {
					return err
				}
				if j.targetKind == jobspec.KindNarration {
					return tx.SetDock(j.ctx, j.game, jobspec.Dock{})
				}
				return nil
			})
		case kindDraft:
			updateErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				_, err := tx.StoreDraft(j.ctx, j.game, j.targetMsg, text)
				return err
			})
		default:
			updateErr = fmt.Errorf("unexpected write job kind")
		}
		if updateErr != nil {
			line, fk := mapWriteStoreError(updateErr)
			e.failWriteLocked(j, line, fk, 1, true, "")
			return
		}

		j.settings = settings
		j.hasSettings = true
		j.saved = true
		j.text = text
		e.setHealthLocked(jobspec.RoleNarrator, jobspec.Healthy)
		e.recordCallLocked(j.ctx, j.game, jobspec.RoleNarrator, "")

		switch j.kind {
		case kindAct:
			j.narr = true
			j.step = jobspec.StepQuantify
			j.producedCycle = true
			gr := e.rtLocked(j.game)
			gr.narrSeq = j.seq
			gr.dockSeq = 0
		case kindImp:
			j.narr = false
			j.step = jobspec.StepQuantify
		case kindRetry:
			if j.targetKind == jobspec.KindNarration {
				j.narr = true
				j.producedCycle = true
				gr := e.rtLocked(j.game)
				gr.narrSeq = j.seq
				gr.dockSeq = 0
			} else {
				j.narr = false
			}
			j.step = jobspec.StepQuantify
		}
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActWriteOk, obsFields(jobspec.FieldJob, string(j.id)))
		if j.kind == kindDraft {
			e.finishJobLocked(j)
		}
	})
}

type quantOutcome struct {
	settings          jobspec.Settings
	settingsKnown     bool
	preFailure        *jobspec.FailureLine
	preKind           jobspec.FailKind
	qCalled           bool
	qErr              error
	qRecErr           string
	usable            bool
	savedStateFailure *jobspec.FailureLine
	lastID            jobspec.MessageID
	reading           jobspec.Reading
	triggerCalled     bool
	triggerErr        error
	fires             bool
	fired             *jobspec.Fired
}

func (e *engine) runQuantify(j *job) {
	settings := j.settings
	settingsKnown := j.hasSettings
	if !settingsKnown {
		s, err := e.deps.Store.Settings(j.ctx, j.game)
		if err != nil {
			line := failureMissing(readErrorRecord(err, jobspec.RecordSettings), rawError(err))
			qc := quantOutcome{
				preFailure: &line,
				preKind:    jobspec.FailMissing,
			}
			e.commitQuantify(j, qc)
			return
		}
		settings = s
		settingsKnown = true
	}

	story, err := e.deps.Store.Story(j.ctx, j.game)
	if err != nil {
		line := failureMissing(readErrorRecord(err, jobspec.RecordStory), rawError(err))
		qc := quantOutcome{
			settings:      settings,
			settingsKnown: true,
			preFailure:    &line,
			preKind:       jobspec.FailMissing,
		}
		e.commitQuantify(j, qc)
		return
	}
	if len(story) == 0 {
		line := failureMissing(jobspec.RecordStory, "the story has no Messages")
		qc := quantOutcome{
			settings:      settings,
			settingsKnown: true,
			preFailure:    &line,
			preKind:       jobspec.FailMissing,
		}
		e.commitQuantify(j, qc)
		return
	}
	lastID := story[len(story)-1].ID

	reading, qerr := e.deps.Model.Quantifier(j.ctx, jobspec.Call{
		Game:  j.game,
		Input: j.text,
	})
	usable := qerr == nil && reading.Room != ""

	var savedFailure *jobspec.FailureLine
	if err := e.deps.Store.Read(j.ctx, j.game, jobspec.RecordSavedState); err != nil {
		line := failureMissing(readErrorRecord(err, jobspec.RecordSavedState), rawError(err))
		savedFailure = &line
	}

	qc := quantOutcome{
		settings:          settings,
		settingsKnown:     settingsKnown,
		qCalled:           true,
		qErr:              qerr,
		usable:            usable,
		savedStateFailure: savedFailure,
		lastID:            lastID,
		reading:           reading,
	}
	if qerr != nil {
		qc.qRecErr = qerr.Error()
	} else if !usable {
		qc.qRecErr = "unusable reading"
	}

	if savedFailure == nil && usable && j.ctx.Err() == nil && j.fire && !j.ev {
		fired, terr := e.deps.Model.Trigger(j.ctx, jobspec.Call{
			Game:  j.game,
			Input: j.text,
		})
		qc.triggerCalled = true
		qc.triggerErr = terr
		if terr == nil && fired != nil {
			qc.fired = fired
			qc.fires = true
		}
	}
	e.commitQuantify(j, qc)
}

func (e *engine) commitQuantify(j *job, qc quantOutcome) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		if qc.settingsKnown {
			j.settings = qc.settings
			j.hasSettings = true
		}
		if qc.preFailure != nil {
			e.failQuantifyLocked(j, *qc.preFailure, qc.preKind, qc.settings, qc.settingsKnown)
			return
		}

		e.recordCallLocked(j.ctx, j.game, jobspec.RoleQuantifier, qc.qRecErr)
		if qc.savedStateFailure != nil {
			e.failQuantifyLocked(j, *qc.savedStateFailure, jobspec.FailMissing, qc.settings, qc.settingsKnown)
			return
		}
		if !qc.usable {
			e.setHealthLocked(jobspec.RoleQuantifier, jobspec.Degraded)
			e.quantifyOkTransitionLocked(j, qc.settings, false, true)
			return
		}

		var fired *jobspec.Fired
		if qc.fires && qc.fired != nil {
			fired = qc.fired
		}
		errUpd := e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
			return tx.SaveReading(j.ctx, j.game, qc.lastID, qc.reading, fired)
		})
		if qc.triggerCalled {
			e.recordCallLocked(j.ctx, j.game, jobspec.RoleTrigger, triggerErrText(qc.triggerErr))
			if qc.triggerErr != nil {
				e.setHealthLocked(jobspec.RoleTrigger, jobspec.Degraded)
			} else {
				e.setHealthLocked(jobspec.RoleTrigger, jobspec.Healthy)
			}
		}
		if errUpd != nil {
			line, fk := mapQuantifyStoreError(errUpd)
			e.failQuantifyLocked(j, line, fk, qc.settings, qc.settingsKnown)
			return
		}

		e.setHealthLocked(jobspec.RoleQuantifier, jobspec.Healthy)
		if qc.fires && qc.fired != nil {
			j.firedText = qc.fired.Text
		}
		e.quantifyOkTransitionLocked(j, qc.settings, qc.fires, false)
	})
}

func (e *engine) failQuantifyLocked(j *job, line jobspec.FailureLine, fk jobspec.FailKind, settings jobspec.Settings, settingsKnown bool) {
	saved := e.trySetFailureLocked(j.ctx, j.game, &line)
	j.lineSaved = saved
	j.fail = &line
	done := true
	if j.narr && settingsKnown && settings.OptionsAfterNarration {
		j.step = jobspec.StepOptions
		done = false
	}
	fields := obsFields(
		jobspec.FieldJob, string(j.id),
		jobspec.FieldKind, string(fk),
	)
	if !saved {
		fields[jobspec.FieldLineSaved] = false
	}
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActQuantifyFails, fields)
	if done {
		e.finishJobLocked(j)
	}
}

func (e *engine) quantifyOkTransitionLocked(j *job, settings jobspec.Settings, fires, degraded bool) {
	done := false
	if fires {
		j.step = jobspec.StepEvent
	} else if j.narr && settings.OptionsAfterNarration {
		j.step = jobspec.StepOptions
	} else if j.wa {
		j.step = jobspec.StepWriteAhead
	} else {
		done = true
	}
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActQuantifyOk, obsFields(
		jobspec.FieldJob, string(j.id),
		jobspec.FieldFires, fires,
		jobspec.FieldDegraded, degraded,
	))
	if done {
		e.finishJobLocked(j)
	}
}

func (e *engine) runEvent(j *job) {
	settings := j.settings
	settingsKnown := j.hasSettings
	if !settingsKnown {
		s, err := e.deps.Store.Settings(j.ctx, j.game)
		if err != nil {
			line := failureMissing(readErrorRecord(err, jobspec.RecordSettings), rawError(err))
			e.commitEventFailure(j, line, jobspec.Settings{}, false, 0, false, "")
			return
		}
		settings = s
		settingsKnown = true
	}

	text, err := e.deps.Model.Narrator(j.ctx, jobspec.Call{
		Game:  j.game,
		Input: j.firedText,
	})
	if err != nil {
		e.commitEventFailure(j, failureEvent(err), settings, settingsKnown, -1, true, err.Error())
		return
	}
	if text == "" {
		e.commitEventFailure(j, failureEvent(nil), settings, settingsKnown, -1, true, "empty answer")
		return
	}
	e.commitEventOK(j, text, settings, settingsKnown)
}

func (e *engine) commitEventFailure(j *job, line jobspec.FailureLine, settings jobspec.Settings, settingsKnown bool, healthAction int, record bool, recErr string) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		e.failEventLocked(j, line, settings, settingsKnown, healthAction, record, recErr)
	})
}

func (e *engine) failEventLocked(j *job, line jobspec.FailureLine, settings jobspec.Settings, settingsKnown bool, healthAction int, record bool, recErr string) {
	saved := e.trySetFailureLocked(j.ctx, j.game, &line)
	if settingsKnown {
		j.settings = settings
		j.hasSettings = true
	}
	if healthAction < 0 {
		e.setHealthLocked(jobspec.RoleNarrator, jobspec.Degraded)
	} else if healthAction > 0 {
		e.setHealthLocked(jobspec.RoleNarrator, jobspec.Healthy)
	}
	if record {
		e.recordCallLocked(j.ctx, j.game, jobspec.RoleNarrator, recErr)
	}
	j.lineSaved = saved
	j.fail = &line
	if j.fromBox && !j.saved {
		e.giveBackLocked(j)
	}
	done := true
	if j.narr && settingsKnown && settings.OptionsAfterNarration {
		j.step = jobspec.StepOptions
		done = false
	}
	fields := obsFields(jobspec.FieldJob, string(j.id))
	if !saved {
		fields[jobspec.FieldLineSaved] = false
	}
	e.bumpRevLocked()
	e.obs.Step(jobspec.ActEventFails, fields)
	if done {
		e.finishJobLocked(j)
	}
}

func (e *engine) commitEventOK(j *job, text string, settings jobspec.Settings, settingsKnown bool) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		var updateErr error
		if j.kind == kindRetry && j.targetKind == jobspec.KindEvent {
			updateErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				if err := tx.AddSwipe(j.ctx, j.game, j.targetMsg, text); err != nil {
					return err
				}
				return tx.SetDock(j.ctx, j.game, jobspec.Dock{})
			})
		} else {
			updateErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				if err := tx.AddEvent(j.ctx, j.game, text); err != nil {
					return err
				}
				return tx.SetDock(j.ctx, j.game, jobspec.Dock{})
			})
		}
		if updateErr != nil {
			line, _ := mapWriteStoreError(updateErr)
			e.failEventLocked(j, line, settings, settingsKnown, 1, true, "")
			return
		}
		if settingsKnown {
			j.settings = settings
			j.hasSettings = true
		}
		j.saved = true
		j.text = text
		j.narr = true
		j.ev = true
		j.step = jobspec.StepQuantify
		j.producedCycle = true
		gr := e.rtLocked(j.game)
		gr.narrSeq = j.seq
		gr.dockSeq = 0
		e.setHealthLocked(jobspec.RoleNarrator, jobspec.Healthy)
		e.recordCallLocked(j.ctx, j.game, jobspec.RoleNarrator, "")
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActEventOk, obsFields(jobspec.FieldJob, string(j.id)))
	})
}

func (e *engine) runOptions(j *job) {
	if j.kind == kindOptions {
		if _, err := e.deps.Store.Settings(j.ctx, j.game); err != nil {
			line := failureMissing(jobspec.RecordSettings, rawError(err))
			e.commitOptionsMissing(j, line)
			return
		}
		offered, callErr := e.deps.Model.Options(j.ctx, jobspec.Call{
			Game:  j.game,
			Input: "",
		})
		e.commitOptionsResult(j, offered, callErr, true, jobspec.Settings{}, false)
		return
	}
	offered, callErr := e.deps.Model.Options(j.ctx, jobspec.Call{
		Game:  j.game,
		Input: j.text,
	})
	e.commitOptionsResult(j, offered, callErr, false, j.settings, j.hasSettings)
}

func (e *engine) commitOptionsMissing(j *job, line jobspec.FailureLine) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		saved := e.trySetFailureLocked(j.ctx, j.game, &line)
		j.lineSaved = saved
		j.fail = &line
		if j.fromBox && !j.saved {
			e.giveBackLocked(j)
		}
		fields := obsFields(jobspec.FieldJob, string(j.id))
		if !saved {
			fields[jobspec.FieldLineSaved] = false
		}
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActOptionsMissing, fields)
		e.finishJobLocked(j)
	})
}

func (e *engine) commitOptionsResult(j *job, offered []string, callErr error, isOpts bool, settings jobspec.Settings, settingsKnown bool) {
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		if !isOpts && settingsKnown {
			j.settings = settings
			j.hasSettings = true
		}
		gr := e.rtLocked(j.game)

		if isOpts {
			ok := callErr == nil
			if callErr == nil {
				updErr := e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
					return tx.SetDock(j.ctx, j.game, jobspec.Dock{
						Offered: offered,
						Failure: nil,
					})
				})
				if updErr != nil {
					fl := failureOptions(updErr, true)
					var cur jobspec.Dock
					if d, derr := e.deps.Store.Dock(j.ctx, j.game); derr == nil {
						cur = d
					}
					_ = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
						return tx.SetDock(j.ctx, j.game, jobspec.Dock{
							Offered: cur.Offered,
							Failure: &fl,
						})
					})
					ok = false
					callErr = updErr
				} else {
					gr.dockSeq = j.seq
				}
			} else {
				fl := failureOptions(callErr, true)
				var cur jobspec.Dock
				if d, derr := e.deps.Store.Dock(j.ctx, j.game); derr == nil {
					cur = d
				}
				_ = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
					return tx.SetDock(j.ctx, j.game, jobspec.Dock{
						Offered: cur.Offered,
						Failure: &fl,
					})
				})
			}
			if ok {
				e.setHealthLocked(jobspec.RoleOptions, jobspec.Healthy)
			} else {
				e.setHealthLocked(jobspec.RoleOptions, jobspec.Degraded)
			}
			recErr := ""
			if callErr != nil {
				recErr = callErr.Error()
			}
			e.recordCallLocked(j.ctx, j.game, jobspec.RoleOptions, recErr)
			if !ok && j.fromBox && !j.saved {
				e.giveBackLocked(j)
			}
			e.bumpRevLocked()
			e.obs.Step(jobspec.ActOptionsDone, obsFields(
				jobspec.FieldJob, string(j.id),
				jobspec.FieldOK, ok,
			))
			e.finishJobLocked(j)
			return
		}

		callSucceeded := callErr == nil
		ok := callSucceeded
		stale := gr.narrSeq > j.seq || gr.dockSeq > j.seq
		if !stale {
			if callSucceeded {
				updErr := e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
					return tx.SetDock(j.ctx, j.game, jobspec.Dock{
						Offered: offered,
						Failure: nil,
					})
				})
				if updErr == nil {
					gr.dockSeq = j.seq
				} else {
					fl := failureOptions(updErr, false)
					_ = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
						return tx.SetDock(j.ctx, j.game, jobspec.Dock{
							Offered: nil,
							Failure: &fl,
						})
					})
					gr.dockSeq = 0
					ok = false
					callErr = updErr
				}
			} else {
				fl := failureOptions(callErr, false)
				_ = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
					return tx.SetDock(j.ctx, j.game, jobspec.Dock{
						Offered: nil,
						Failure: &fl,
					})
				})
				gr.dockSeq = 0
			}
		}
		if ok {
			e.setHealthLocked(jobspec.RoleOptions, jobspec.Healthy)
		} else {
			e.setHealthLocked(jobspec.RoleOptions, jobspec.Degraded)
		}
		recErr := ""
		if callErr != nil {
			recErr = callErr.Error()
		}
		e.recordCallLocked(j.ctx, j.game, jobspec.RoleOptions, recErr)

		done := true
		if j.wa && j.fail == nil {
			j.step = jobspec.StepWriteAhead
			done = false
		}
		fields := obsFields(
			jobspec.FieldJob, string(j.id),
			jobspec.FieldOK, ok,
		)
		if j.fail != nil && !j.lineSaved {
			fields[jobspec.FieldLineSaved] = false
		}
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActOptionsDone, fields)
		if done {
			e.finishJobLocked(j)
		}
	})
}

func (e *engine) stillLive(j *job) bool {
	live := false
	e.locked(func() {
		if e.closing {
			return
		}
		if j.state == jobLive {
			live = true
			return
		}
		if j.state == jobDead {
			e.reportLateLocked(j)
		}
	})
	return live
}

func (e *engine) runWriteAhead(j *job) {
	err1 := e.deps.Model.MemoryWriter(j.ctx, jobspec.Call{
		Game:  j.game,
		Input: j.text,
	})
	writerOK := err1 == nil
	writerErr := err1
	if !writerOK {
		if !e.stillLive(j) {
			return
		}
		err2 := e.deps.Model.MemoryWriter(j.ctx, jobspec.Call{
			Game:  j.game,
			Input: j.text,
		})
		writerOK = err2 == nil
		writerErr = err2
	}
	e.locked(func() {
		if !e.checkLiveLocked(j) {
			return
		}
		ok := writerOK
		var saveErr error
		if ok {
			saveErr = e.deps.Store.Update(j.ctx, j.game, func(tx jobspec.Tx) error {
				return tx.SaveMemory(j.ctx, j.game, j.text)
			})
			if saveErr != nil {
				ok = false
			}
		}
		if ok {
			e.setHealthLocked(jobspec.RoleStoryMemory, jobspec.Healthy)
		} else {
			e.setHealthLocked(jobspec.RoleStoryMemory, jobspec.Degraded)
		}
		recErr := ""
		if !ok {
			if writerErr != nil {
				recErr = writerErr.Error()
			} else if saveErr != nil {
				recErr = saveErr.Error()
			} else {
				recErr = "memory writer failed"
			}
		}
		e.recordCallLocked(j.ctx, j.game, jobspec.RoleStoryMemory, recErr)
		e.bumpRevLocked()
		e.obs.Step(jobspec.ActWriteAheadDone, obsFields(
			jobspec.FieldJob, string(j.id),
			jobspec.FieldOK, ok,
		))
		e.finishJobLocked(j)
	})
}
```

# 7. Requirement trace

| Requirement | Design section | Function(s) | Forced / free |
|---|---|---|---|
| R1 | 1, 3, 5 | `Send`, `Retry`, `Retrigger`, `Rewrite`, `AnotherDraft`, `DraftUse`, `runNext` | forced |
| R2 | 1, 4, 6 | `runJob`, `finishJobLocked`, `handleJobPanic`, `Stop`, `Reset`, `RemoveGame` | forced |
| R3 | 2 | `sendLocked` and all accept methods under `locked` | forced |
| R4 | 3 | `runWrite`, `runQuantify`, `runEvent`, `runOptions`, `runWriteAhead` | forced |
| R5 | 3, 6 | `commitWriteOK` (`SaveText` one Update), `Pending` | forced |
| R5a | 6 | `Delete` | forced |
| R6 | 6 | `sendLocked` blank Guide check | forced |
| R7 | 2, 6 | `Status`, `stepLabel` | forced |
| R8 | 3 | `failWriteLocked`, `runWrite`, `commitWriteOK` rollback | forced |
| R9 | 3 | `failQuantifyLocked`, `commitQuantify`, `runQuantify` reads | forced |
| R10 | 3, 6 | `runQuantify`, `commitQuantify` degraded branch | forced |
| R11 | 3 | `failEventLocked`, `runEvent`, `commitEventOK` | forced |
| R12 | 3 | `failQuantifyLocked`, `failEventLocked`, `commitOptionsResult` | forced |
| R13 | 3 | `commitWriteOK` `KindImpersonate`, `runQuantify`, `runEvent` | forced |
| R14 | 3 | `Retry`, `commitWriteOK`, `commitEventOK`, `commitQuantify` | forced |
| R15 | 3 | `failWriteLocked`, `failEventLocked`, `commitWriteOK` | forced |
| R16 | 3 | `Retry`, `commitWriteOK`, `commitQuantify` | forced |
| R17 | 3 | `Retrigger`, `commitEventOK`, `failEventLocked` | free (write-ahead due chosen true) |
| R18 | 3, 6 | `sendLocked`, `runOptions`, `commitOptionsMissing` | free (error-text wording) |
| R19 | 3, 6 | dock writes in `commitWriteOK`, `commitEventOK`, `commitOptionsResult`, `DraftUse`, `Stop`, `Delete`, `SwitchSwipe` | forced |
| R19a | 4, 6 | `commitOptionsResult` stale check, `narrSeq`/`dockSeq` | forced |
| R20 | 3, 5 | `Rewrite`, `runWrite`, `commitWriteOK` StoreDraft | free (pre-cut memory omitted) |
| R20a | 3, 4, 5 | `Rewrite`, `Stop`, `reportLateLocked`, dead Job checks | free (pre-cut memory omitted) |
| R20b | 6 | `Rewrite`, `AnotherDraft`, `DraftShow`, `DraftUse` validations | forced |
| R21 | 3, 6 | `DraftUse`, `commitQuantify`, `commitOptionsResult`, `runWriteAhead` | forced |
| R21a | 5 | `Rewrite`, `AnotherDraft`, `Delete`, Store chat methods | forced |
| R22 | 2, 5 | `busyLocked`, `sendHeldLocked`, request busy checks | forced |
| R23 | 5, 6 | `StartAutoplay`, `runNext`, `finishJobLocked` | forced |
| R23a | 5 | `finishJobLocked`, `finishRunAcceptFailLocked` | forced |
| R23b | 4, 5 | `Stop`, `runNext` pointer/active checks, `finishJobLocked` | forced |
| R23c | 5, 6 | `SwitchGame`, `Reset`, `RemoveGame`, `runNext` | forced |
| R23d | 2, 6 | `Status`, `stepLabel` | forced |
| R24 | 2, 3 | `holdsSendLocked`, `sendHeldLocked`, Step transitions | forced |
| R25 | 2, 6 | `refuseBusyLocked`, `wordsFor`, request checks | free (non-table words) |
| R25a | 6 | `lastChangedReplyLocked`, `noMessageReplyLocked` | forced |
| R26 | 2, 6 | busy checks in every request method | forced |
| R27 | 4, 6 | `Stop`, dead-Job cancellation and stores | forced |
| R27a | 4, 6 | `Stop` Dock read error, `reportLateLocked` | forced |
| R28 | 2, 3, 6 | `giveBackLocked`, `TakeGivenBack`, `Stop`, failure handlers | free (box-text handled by page) |
| R29 | 4 | dead checks in every commit, `reportLateLocked` | forced |
| R30 | 1, 4, 5 | per-Job `game`, `Reset`, `RemoveGame`, `SwitchGame` | forced |
| R31 | 2, 6 | `resolveGameRefLocked`, `staleReplyLocked` | forced |
| R31a | 2, 6 | `resolveGameRefLocked` `NamesNothing` | forced |
| R31b | 2, 6 | `resolveGameRefLocked` no active | forced |
| R32 | 2, 6 | `Status` precedence | forced |
| R32a | 2, 6 | `Status.Busy`, `Status.Step` | forced |
| R33 | 2, 6 | `Status` fields and `holdsSendLocked` | forced |
| R33a | 2, 6 | `Dock.Disabled`, `Busy`, Step labels | forced |
| R34 | 6 | `Game.Failure` via `SetFailure`, `Failure` | forced |
| R35 | 6 | failure-clear writes in accepts, `Stop`, `Delete`, `SwitchSwipe`; `Reset`/`RemoveGame` | forced |
| R36 | 2, 3 | `Status` Front precedence, immediate stored failure line | forced |
| R37 | 6 | `lineFromCallError`, `failureMissing`, design line builders | free (unfixed words) |
| R38 | 3, 6 | `trySetFailureLocked`, `failWriteLocked`, `lineSaved` | forced |
| R39 | 3, 6 | `setHealthLocked`, role updates, `recordCallLocked`, `runWriteAhead` | free (connection/model unavailable) |
| R40 | 3, 6 | `runJob` recover, `handleJobPanic`, `finishJobLocked` | forced |
| R41 | 6 | `bumpRevLocked` at accepts, steps, ends, run events | free (exact count not fixed) |
| R42 | 6 | every reply uses `Revision(e.rev)` | forced |
| R43 | 4 | `reportLateLocked` and refusals do not bump | forced |

# 8. Assumptions

1. **Unfixed failure words.** For R37 lines whose words are the design’s, I chose distinct short lines and kept raw errors in `FailureLine.Details`. `CallError.Status` takes precedence over `Failure` for 401/403, 402 and 429.
2. **Missing-key connection name.** `Call` has no Connection name. The missing-key line names the “Narrator connection” and says to set the key in Settings; the actual connection remains unavailable.
3. **Record wording.** Missing-record lines use `LineMissingLead + "the " + Record + "."` as the comment on `LineMissingLead` specifies.
4. **History cut and pre-call memory writer.** No port says when history must be cut. I therefore model the write-ahead Step only; pre-call memory writing before a Narrator or Draft call is omitted. This is out of the model’s scope, but it means R20a’s “Stop during story memory writer of a Draft Job” has no separate pre-call path in this implementation.
5. **Write-ahead due policy.** I choose `writeAhead=true` for story-writing Jobs allowed by the model (Action, Impersonate, Retry, Retrigger, Use) and false for Draft and `/options`. This lets the model’s `WaChoices=BOOLEAN` hold; Draft and `/options` follow the model’s fixed false.
6. **Options Agent missing.** There is no sentinel error for “no Options Agent”. Any `Options` error is treated as a failure; for an `/options` Job its dock line says the agent is unavailable and preserves the previous set, while a Narration Options failure says the options could not be generated.
7. **Story has no text for `/options`.** `Story` messages carry no text field. R18’s “no text” check is therefore `len(Story)==0`; an empty text inside an existing opening Narration cannot be detected.
8. **Model call text for retries/retriggers.** The interface does not expose the authored opening text, stored event record text or active Swipe text through `Model.Call` in a separate getter. Retry Narrator calls use an empty `Input`; event Retry/Retrigger calls use `firedText` when available, otherwise empty. The Model port is expected to read the Game/story it needs.
9. **Timeout.** No timeout duration is in `Deps`. The engine does not create its own timer; it relies on the Model adapter to return `CallTimedOut` or a deadline error. `Clock` is used only for call-record timestamps, never for waiting.
10. **Given-back Action and box text.** The engine has no typing or Action-box API. It stores at most one given-back Action per Game, returns it once through `TakeGivenBack`, and lets the page drop it if its box is non-empty. A new accepted box-using Action clears any older given-back Action. Continue and run Actions are never marked from the box.
11. **Stale page identity.** The engine checks the active Game against the request’s `GameRef` and handles `NamesNoGame` as stale when an active Game exists. It does not know which page sent a switch/create/reset; page-local staleness until the next load belongs to the transport/harness.
12. **Stop body.** `Reply` has no body field for Stop’s “reset”. An accepted Stop returns an accepted `Reply`; the transport must render “reset”.
13. **Impersonate as Input for Autoplay.** I follow the model: a `KindImpersonate` Message counts with `KindInput` when choosing a Continue, and a run continuation after an Impersonate without an event starts a Continue.
14. **Draft Show busy state.** The R26 table omits Draft Show, but Engine documents it as accepted when idle and R25 gives it busy words. I refuse it while Busy (including tails).
15. **Revision count.** The spec requires rising revisions, not a specific number per request. I bump once on each accepted write/accept and on each Job step transition/end/run event, and never on refusals or late answers.
16. **Trigger errors.** A Trigger call error marks Trigger Degraded and does not fail the Job; the reading still commits without a fired event. This follows R39 and the absence of Trigger-Role steps in the model.
17. **Options test for `callErr == nil` with empty slice.** An empty slice with no error is treated as a successful empty offered set. “No Options Agent” must arrive as an error from the Model port.

# 9. Questions for the owner

1. **How does the engine learn that history must be cut?** This matters for R4’s pre-Narrator memory Step and R20a’s pre-Draft writer: without a port saying “cut due now”, the engine cannot know when to call `MemoryWriter` before a model call. If nobody answers, I keep the current behavior: no pre-call writer; write-ahead only.
2. **Where do the Connection name and model name of the newest call attempt come from?** `Call` and `CallRecord` currently have no input carrying them, so the missing-key line can only say “the Narrator connection” and `CallRecord.Connection`/`Model` are empty. If nobody answers, I keep the static connection wording and empty call-record fields.
3. **How should the engine distinguish a missing Options Agent from an ordinary Options failure?** There is no sentinel error in the fixed package. I currently treat every `Model.Options` error as failure; `/options` says the agent is unavailable and preserves the previous set. If nobody answers, that mapping stays.
4. **How should retries and retriggers obtain the authored opening text or stored event record text?** The fixed `Call` carries only `Input` and `Game`; Store’s Message has no text. If nobody answers, I pass empty `Input` and rely on the Model adapter to read the Game’s active Swipe/event record.
5. **Should the engine enforce a model-call timeout itself?** No timeout duration is in `Deps`, and `Clock` exists but no duration is specified. If nobody answers, I keep relying on the Model adapter to return `CallTimedOut`, and use `Clock` only for `CallRecord.At`.
6. **How should the engine check R18’s “story with no text”?** `Story` exposes kinds, Swipes, chats and event flags, but no Message text. If nobody answers, I check only `len(Story)==0`; a stored empty narration text cannot be detected through this interface.
7. **What should the API do for an accepted Stop that must return the body `reset`?** `Reply` has only `Revision` and `Refusal`. If nobody answers, I leave the accepted `Reply` as is and assume the transport writes `reset`.
8. **Should Draft Show be accepted during a clean tail?** The [Request table] of R26 omits it, while the busy words and the Engine comment suggest it is an idle operation. I currently refuse it whenever Busy, including clean tails. If nobody answers, that refusal stays.
9. **When is a write ahead “due”?** The interface has no rule port. I currently run it for all model-allowed story-writing Jobs and not for Draft or `/options`. If nobody answers, this policy stays.
