# Design: the Job and the busy state (package `jobs`)

## 1. Summary

The engine keeps a small **busy record** in memory for each Game: the live Jobs, the Autoplay run, two accept stamps for the dock, the given-back Action and a story-memory mark. Everything else stays in the Store: the story, the dock, the failure line, the chats and the settings.

The design uses two levels of locks:

- An engine lock `actMu` orders the active Game. Every request that names a Game takes it first.
- A per-Game mutex orders every step of that Game.

A request resolves its Game, checks staleness and the busy state, commits its writes in one `Store.Update`, reports to the Observer and starts the Job goroutine. All of this happens under both locks. Two requests that arrive together are therefore serialized: exactly one is accepted (R3).

A Job is a goroutine that walks the model's Steps: Write → Quantify → (Event → Quantify) → Options → WriteAhead. The work at each Step has a fixed order:

1. It makes the model call with no lock held, on the Job's own context, with a Clock timeout.
2. It takes the Game's lock and checks that the Job is still live.
3. It commits the Step's writes in one Update and reports the Step.

The Job writes its failure line only when it ends, in the same Update as its last write. This is the model's `FinishGame`.

**Send is held** while a live Job is at Write, Quantify or Event, or is an `/options` Job, or carries a failure. A tail Job without a failure does not hold Send. A Game is **busy** while it has a live Job or a run. These two predicates are the whole busy state. Status, the refusals and the controls are computed from them under the Game's lock.

A Stop, a reset or a Game delete marks the Jobs of that Game **dead** and cancels their contexts. When the goroutine of a dead Job next takes the lock, it reports `LateAnswer` once and exits without a write. A run is an object. A stopped run is a pointer that no longer matches `gameState.run`, so it can never touch a later run.

Late Options answers are dropped with the model's stamp rule: `narrSeq > s || dockSeq > s`.

## 2. The busy state

**What is held per Game** (`gameState`, guarded by `gameState.mu`):

| Field | Meaning |
|---|---|
| `live []*job` | the live Jobs of the Game in accept order (at most one holds Send, plus tails) |
| `run *run` | the Autoplay run that holds the Game (`budget`, `cycles`), or nil |
| `narrSeq` | stamp of the Job that saved the newest Narration (model `narr`) |
| `dockSeq` | stamp of the Job whose set the dock offers, 0 for none (model `dockSet`) |
| `givenBack` | the Action that the last failed or stopped Job did not save (model box `"sent"`) |
| `memCovered` | how many Messages the story memory covers (for the write ahead and the history cut) |
| `gone` | the Game was reset or deleted |

Each Job carries the model's job record: `step`, `kind`, `inp`, `fromBox`, `saved`, `narr`, `fail`, `run`, `wa`, `fire`, `ev` and `tgtKind`. It also carries a `dead` flag that only Stop, reset and delete set.

- `holdsSend(j)` is `step ∈ {Write, Quantify, Event} || kind == opts || fail != nil`. This is the model's `HoldsSend`.
- `sendHeld(g)` is "some live Job holds Send, or a run is on".
- `busy(g)` is "a live Job or a run".

**Who changes it.**

- Request handlers add Jobs and runs.
- Stop, Reset and RemoveGame kill Jobs and runs.
- A Job's own goroutine changes its own `step`, `fail`, `narr` and `saved`, and removes itself at its end.
- The run driver (`runStep`) adds the next Job of a run, or ends the run.

Each of these writers holds the Game's mutex. Status, Dock, Pending and the busy checks read under the same mutex. So no reader sees a half-done step, and a status read that races with an accept sees either the state before the accept or the state after it. It never answers "Ready" in between (R32).

**How a request learns its answer.** Every request that names a Game does the following in order:

1. Run the checks that come before the Game check. These are: no Message named (400); the Budget of a run (400); an empty Display name (400).
2. Lock `actMu` and read the active Game from the Store. With no active Game the answer is 400 "No active game" (R31b).
3. Resolve the `GameRef`. A Game other than the active one, or a header that names no Game, gets 409 "The active Game changed, so …" and the step `StaleRefused` (R31).
4. Lock the Game's mutex.
5. Run the busy check:
   - `Send` and `SaveGameSettings` are refused when `sendHeld`.
   - Every other story request is refused when `busy`.
   - Stop, Reset, SwitchGame, CreateGame and RemoveGame are never refused for busy.

   A refusal reports `Refused{game, request}` and answers 409 with the two lines. It writes nothing and does not move the revision.
6. Check the last Message (409 R25a). The checks are ordered so that "last Message changed" comes after the busy check.
7. Run the request's own checks (400).
8. Do the reads that a Job start needs. If one fails, the request answers 500. It writes the missing-data line and reports `Accept500` (or `UseAcceptFails` for a use).
9. Commit one Update. It clears the failure line (R35) and holds the request's own writes, for example the chat request of a Rewrite. Then add the Job to `live`, report the accept step, bump the revision and start the goroutine.

**Why "accepted" and "refused" are exact.** Steps 4 to 9 run under one mutex per Game, and the busy check reads the same in-memory record that step 9 changes. Two simultaneous Sends are therefore ordered. The second one sees `sendHeld` and gets the busy refusal. The Store sees one accept Update, and the story holds one Input and one Narration (R3).

Every request with a `GameRef` also holds `actMu`, so a Game switch or a reset cannot slip between the stale check and the accept. A Job goroutine never takes `actMu`. The lock order `actMu → gameState.mu → leaf locks` therefore has no cycle.

**The revision** is an atomic counter. It is bumped:

- after every committed Update;
- at every busy change: an accept, a step change, a Job's end, a Stop, a run start, a run end, a run release, a Game switch;
- when the "Writing the story memory…" label turns on or off.

Refusals, `StaleRefused`, `StopFails` and `LateAnswer` never bump it (R41–R43). Every Reply carries the value after the request's write.

## 3. The Job

A Job is `runJob`: a loop that calls `protect(j)` until the Job is over, and then gives control to the run driver if the Job belongs to a run. `protect` turns a panic into the end of the Job:

- at Write it reports `WriteFails{kind: Internal}`;
- elsewhere it reports `Panic`.

In both cases it writes the internal-error line with `lineSaved` and keeps what was saved before (R40).

Each Step has the same three phases:

1. **Calls without a lock.** Store reads and the model call run on the Job's context. The Clock bounds the call: when `Clock.After(callTimeout)` fires first, the call context is cancelled and the failure is the timeout line.
2. **Liveness check under the lock** (`lockLive`). If the engine is closed, the Job exits silently. If the Job is dead, it reports `LateAnswer` once and exits.
3. **Commit and report under the lock.** One Update holds the Step's writes, plus the failure line when the Step ends the Job. Then the in-memory state changes and the step is reported, still under the lock.

### 3.1 Narration Job (typed, Continue, `/guide`, run Continue, run Option)

| Step | What it does | Saves | Failure | Stop / reset |
|---|---|---|---|---|
| Write | reads the World; history cut if due ("Writing the story memory…", one memory call and one `SaveMemory` per chunk of 8 Messages); narrator call ("Generating narration…"); reads the start state; `SaveText(Input?, Narration)` in one Update | Input+Narration together (R5), dock emptied, `narrSeq = s`, `dockSeq = 0` | `WriteFails` with Call/Empty (Narrator Degraded), Room (`ErrNoRoom`), Missing (World, start state, story), Save (the Update failed). Nothing stored; Action given back when `fromBox` (R8, R28) | nothing of the Job; Action given back |
| Quantify | reads the story; Quantifier call; reads the saved state; Trigger call when the reading was usable; `SaveReading(msg, reading, fired)` | reading and event record | failed or unusable Quantifier → `QuantifyOk{degraded}`, no write, the Job goes on (R10). `ErrContradiction` → `QuantifyFails{Contradiction}`. A story or saved-state read → `QuantifyFails{Missing}`. Text stays (R9) | Input+Narration without room (R27) |
| Event | event narrator call; `AddEvent` | event Narration, `narrSeq = s`, dock emptied | `EventFails`: "The event narration failed.", the Narration stays, Retrigger is still offered (R11) | Narration without event |
| Quantify (event) | reads the event Narration; moves nobody, fires nothing | reading | as above | all three Messages |
| Options (toggle on) | Options call; `SetDock` unless the answer is late (R19a) | the set, or empty set + Options failure | `OptionsDone{ok:false}`, no failure line (R19), the run goes on (R23a) | the room is kept; dock unchanged |
| WriteAhead (when due and no failure) | memory writer, two tries; `SaveMemory` | memory entries | `WriteAheadDone{ok:false}`, Story memory Degraded, no line, the next Job starts again from `memCovered` (R39) | no entry of the held call |

`afterFront` chooses the tail exactly as the model does:

- Options when the Job saved a Narration and the toggle is on;
- otherwise WriteAhead when it is due and the Job has no failure;
- otherwise the end.

A Job with a failure keeps Send through its Options Step and never writes ahead (R12, R24). Its failure line is committed in the Update of its last step. While Send is held, the Status shows the step label. Afterwards it shows "failed" (R36).

The toggle is read once, at accept. The model reads it when the front Steps end, but a Save of the settings needs Send free. So no Save can fall between the accept and that moment, and the two readings agree. A Save during the tail does not change the Job (R26).

### 3.2 Impersonate Job

The Write step saves one `KindImpersonate` Input ("Writing an Impersonate Input…"). No Narration is saved, so the dock is not emptied (R19). The Quantifier may fire a Trigger, which answers the Input with an event Narration. As in the model, `EventOk` sets `narr`, so the Options Step then follows when the toggle is on.

A failure before the save stores nothing and gives the Action back. A contradiction after the save keeps the Input. This follows R9 and the model, against the words of R13 (see Questions).

### 3.3 Retry, Retrigger

**Retry** of a Narration or an Impersonate Input:

- Write ends with `AddSwipe` (the new Swipe is active, not analysed, and the dock is emptied for a Narration).
- It then runs Quantify, which can fire a Trigger, the Event step and Options.
- The opening Narration takes the same path (R16).

**Retry** of an event Narration starts at Event. It saves a new Swipe with `AddSwipe` and runs a Quantify that moves nobody. A failed event call keeps the earlier Swipes (R15).

**Retrigger** starts at Event and ends with `AddEvent`. Then a Quantify follows that moves nobody, then Options (R17). Its 400 checks run after the last-Message check: the last Message is a typed Input, the last Message is an event Narration, or the last Message has no event record.

### 3.4 `/options` Job

It starts at the Options Step and holds Send until it ends.

- It reads the settings first. A failure gives `OptionsMissing` with "…missing: the settings." (R18).
- An answer replaces the set (`dockSeq = s`).
- A failure keeps the old set, puts the Options failure in its place and gives the Action back without a failure line (R19, R28).

### 3.5 Panic, failure line lost

`endJob` commits the Step's writes together with `SetFailure(line)`. If that Update fails, it commits the Step's writes alone and reports `lineSaved: false`. The Game is then idle with no line (R38). The Action is still given back, because `finish` sets `givenBack` from the Job record whether or not the line was saved.

## 4. Late answers

Three mechanisms keep late work out of the Game.

1. **The dead flag.** A Stop, a reset or a Game delete runs `kill(g)` under the Game's lock. It sets `dead` on every live Job, cancels its context, frees the Game (`live = nil`, `run = nil`) and gives back an unsaved Action.

   The Job's goroutine checks `dead` under the same lock before every write. Every write of a Job happens after that check and inside the same critical section. So nothing a dead Job does can reach the Store:
   - no text and no reading;
   - no dock;
   - no memory entry;
   - no health move and no call record.

   It reports `LateAnswer` exactly once (R29, R43). This holds at every Step, including the write ahead and the memory chunks of the pre-call cut. The chunks that were committed before the Stop stay, as R20a and R27 ask.

2. **Game identity.** A reset makes a new `GameID` and a new `gameState`. The old state is marked `gone` and dropped from the map. A late answer has a pointer only to the old state, which is dead, so it cannot touch the new Game (R29, R30).

   A Game switch does not kill anything. The Job keeps writing to its own `GameID` (R30), and its Steps never read the active Game.

3. **Stamps for Options.** Each accepted Job takes a monotone stamp `seq`.
   - Every Narration save sets `narrSeq = seq` and `dockSeq = 0`. This covers Write of an Action or a Retry of a Narration, EventOk, and the use of a Draft on a Narration or an event.
   - An applied Options answer sets `dockSeq = seq`.

   A tail's Options answer is applied only when `!(narrSeq > seq || dockSeq > seq)`.
   - A newer Job that was accepted but has not saved yet does not block it, so the answer shows (R19a).
   - A newer Narration or a newer `/options` set drops it. The answer is still reported as `OptionsDone`, and it still moves the Options health, because the Job is live (R29).

   A swipe switch and a delete of a Message set `dockSeq = 0`.

A stopped **run** is handled by identity. `runStep(g, r)` acts only when `g.run == r`. Suppose a Stop ends run A and the player then starts run B. The goroutine of A's last Job finds `g.run == B ≠ A` and does nothing. It cannot release B or start a Job in it (R23b).

## 5. Autoplay and the Draft

**The run.** `StartAutoplay` checks the Budget before anything else: `cycles` missing means 10, and outside 1..100 the answer is 400. Then it checks the stale Game and the busy state (refused when busy). It reads the Game, clears the failure line, sets `g.run = &run{budget}`, reports `StartRun` and spawns `runStep`.

`runStep` runs under the Game's lock and only when `g.run == r` and the Game has no live Job:

- When `cycles ≥ budget`, it reports `RunRelease` and sets `run = nil`.
- When it cannot read the story, the dock or the settings, it writes the missing-data line, reports `RunAcceptFails` and ends the run (R23a).
- Otherwise it chooses the next Job, as in the model's `RunNext`:
  - a Continue when the last Message is an Input or an Impersonate Input;
  - the first offered Option as a typed Action when the dock offers a set;
  - otherwise an Impersonate Job.

  It reports `RunNext` and starts the Job.

When a Job of the run ends, `finish` updates the run:

- With a failure, the run ends (`run = nil`) in the same step. The failure line stays.
- With no failure, the Cycle count rises when the last Message is a Narration or an event Narration.

The Job's goroutine then calls `runStep` again. The run holds the Game the whole time. `busy()` and `sendHeld()` are true while `g.run != nil`, also between two Jobs, so every story write is refused (R22). The Status shows "Autoplay: cycle n/B", with the Step label when a Job runs (R7, R23d).

A degraded Quantifier and a failed Options Step do not set `fail`, so the run goes on (R23a). A Game switch leaves the run alone. A reset or a delete kills it (R23c).

**The Draft Job.** It differs from a Narration Job in these ways:

| | Narration Job | Draft Job |
|---|---|---|
| Accept writes | clears the failure line | clears the failure line; a Rewrite also adds the chat request in the same Update |
| Accept reads | Game, settings, story | Game, settings, story, **and the start state** (a failure answers 500 before the chat gets a request, R20) |
| Steps | Write, Quantify, Event, Options, WriteAhead | Write only: history cut, then `Model.Draft` ("Writing a Draft…"), then `StoreDraft` |
| Changes the story | yes | never (R20) |
| Gives the Action back | when `fromBox` | never |
| Write ahead | when due | never |

An empty Draft is a `WriteFails{Empty}`. The request stays and no Draft is written. A Stop keeps the request, and the late answer writes nothing (R20a).

**Using a Draft** is a request, not a Job Step. In one Update it calls `Store.DraftUse`, which adds the Swipe, makes it active and marks the Draft used, and it clears the failure line, except on a typed Input. Then:

- **On a typed Input** the use reports `UseAccept{game}` and starts no Job. It keeps the failure line and the dock (R21).
- **Otherwise** it starts a `Use` Job at Quantify:
  - `fire` for a Narration or an Impersonate Input (the opening included, R16, R21);
  - `ev` for an event Narration (moves nobody);
  - `narr` (so the Options Step can follow) for a Narration or an event Narration.

A read failure before the save answers `UseAcceptFails` (Room or Missing). A failed save or a panic also answers `UseAcceptFails` (Internal). In each case the Draft stays unused.

Only the newest Draft of the last request can be used. This keeps the engine's chat equal to the model's per-Message chat state: `none`, `noDraft`, `draft`, `used`.

## 6. The code

The package is `internal/application/jobs`. I wrote no tests: a fake Store large enough to be useful would double the size. The code compiles against the interface package as given and uses only the standard library.

```go
// file: jobs/engine.go
// Package jobs runs the Job and holds the busy state of each Game. It implements
// jobspec.Engine; New is its jobspec.Constructor.
//
// Locks. e.actMu orders the active Game: every request that names a Game takes it first.
// gameState.mu orders the steps of one Game. e.mapMu, e.healthMu and e.closeMu are leaves.
// The order is actMu, then one gameState.mu, then a leaf. A Job goroutine takes only the lock
// of its own Game, and no lock is held during a model call.
package jobs

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

const (
	// callTimeout ends a model call that runs too long (R37, the timeout line).
	callTimeout = 3 * time.Minute
	// historyWindow is the number of newest Messages that a narrator or Draft call reads.
	// Older Messages must be in the story memory, so a cut writes them first (R4, R20).
	historyWindow = 24
	// memoryChunk is the most Messages that one story memory writer call covers.
	memoryChunk = 8
	// writeAheadAt is the number of Messages outside the story memory from which a Job
	// writes ahead (R4, step 7).
	writeAheadAt = 8
	minBudget    = 1
	maxBudget    = 100
)

// bg is the context of the Store calls of a Job. A Job's writes happen only after the Job
// was checked live under its lock, so they must not fail because a Stop cancelled the call.
var bg = context.Background()

var _ jobspec.Constructor = New

var allRoles = []jobspec.Role{
	jobspec.RoleNarrator, jobspec.RoleQuantifier, jobspec.RoleOptions,
	jobspec.RoleTrigger, jobspec.RoleStoryMemory,
}

type engine struct {
	store jobspec.Store
	model jobspec.Model
	clock jobspec.Clock
	obs   observe.Observer

	actMu sync.Mutex

	mapMu sync.Mutex
	games map[jobspec.GameID]*gameState

	healthMu sync.Mutex
	health   map[jobspec.Role]jobspec.Health

	rev atomic.Uint64
	seq atomic.Uint64

	closeMu sync.RWMutex
	closed  atomic.Bool
	root    context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// New makes an Engine from its ports.
func New(d jobspec.Deps) jobspec.Engine {
	obs := d.Observer
	if obs == nil {
		obs = observe.Nop{}
	}
	root, cancel := context.WithCancel(context.Background())
	e := &engine{
		store:  d.Store,
		model:  d.Model,
		clock:  d.Clock,
		obs:    obs,
		games:  map[jobspec.GameID]*gameState{},
		health: map[jobspec.Role]jobspec.Health{},
		root:   root,
		cancel: cancel,
	}
	for _, r := range allRoles {
		e.health[r] = jobspec.Healthy
	}
	return e
}

// gameState is the busy record of one Game. Every field is guarded by mu.
type gameState struct {
	mu   sync.Mutex
	id   jobspec.GameID
	gone bool
	// live holds the live Jobs in accept order: at most one holds Send, the others run a tail.
	live []*job
	// run is the Autoplay run that holds the Game, nil when none.
	run *run
	// narrSeq is the stamp of the Job that saved the newest Narration; dockSeq the stamp of
	// the Job whose set the dock offers, 0 for none (R19a).
	narrSeq uint64
	dockSeq uint64
	// givenBack is the Action that a failed or stopped Job did not save (R8, R28).
	givenBack *jobspec.Action
	// memCovered is the number of Messages that the story memory covers; -1 before the
	// first read of the story.
	memCovered int
}

// run is an Autoplay run. Its identity tells it from a later run of the same Game (R23b).
type run struct {
	budget int
	cycles int
}

func (g *gameState) add(j *job) { g.live = append(g.live, j) }

func (g *gameState) remove(j *job) {
	var kept []*job
	for _, x := range g.live {
		if x != j {
			kept = append(kept, x)
		}
	}
	g.live = kept
}

// front is the Job that holds Send, nil when none (R24).
func (g *gameState) front() *job {
	for _, j := range g.live {
		if j.holdsSend() {
			return j
		}
	}
	return nil
}

// tail is a Job that runs only its tail, nil when none.
func (g *gameState) tail() *job {
	for _, j := range g.live {
		if !j.holdsSend() {
			return j
		}
	}
	return nil
}

// sendHeld: a Job holds Send or a run holds the Game (R24, R26).
func (g *gameState) sendHeld() bool { return g.front() != nil || g.run != nil }

// busy: a Job or a run holds the Game (R22, R32a).
func (g *gameState) busy() bool { return len(g.live) > 0 || g.run != nil }

// writeAheadDue says whether a Job that leaves lenAfter Messages, the first changed one at
// index firstChanged, writes ahead after its Steps.
func (g *gameState) writeAheadDue(lenAfter, firstChanged int) bool {
	covered := min(max(g.memCovered, 0), firstChanged)
	return lenAfter-covered >= writeAheadAt
}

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

// job is one accepted Job. The fields above step are set before its goroutine starts. The
// Job's goroutine writes step to ended under the lock of its Game; Stop, a reset or a delete
// write dead under the same lock.
type job struct {
	id     string
	seq    uint64
	g      *gameState
	kind   jobKind
	action jobspec.Action
	run    *run

	inp       bool // a typed Input is saved with the Narration
	fromBox   bool // the Action came from the Action box and is given back
	tgtKind   jobspec.StoryKind
	target    jobspec.MessageID // the Message that a Retry, Retrigger, Draft or use works on
	targetIdx int
	fire      bool // a Trigger may fire
	ev        bool // the Quantifier reads an event Narration
	wa        bool // the Job writes ahead when it ends with no failure
	toggle    bool // "Generate options after each narration" at the accept

	step     jobspec.Step
	narr     bool
	saved    bool
	memory   bool // the story memory writer runs inside the Write Step
	lastKind jobspec.StoryKind
	fail     *jobspec.FailureLine
	fired    *jobspec.Fired
	ended    bool

	dead     bool
	lateDone bool

	ctx    context.Context
	cancel context.CancelFunc
}

func (j *job) holdsSend() bool {
	if j.kind == kindOpts || j.fail != nil {
		return true
	}
	switch j.step {
	case jobspec.StepWrite, jobspec.StepQuantify, jobspec.StepEvent:
		return true
	}
	return false
}

// label is the Step label of R7.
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

// input is what the narrator or Draft call is about. The prompt is the Model's (section 7).
func (j *job) input() string {
	switch j.kind {
	case kindImp:
		return strings.TrimSpace("/impersonate " + j.action.Text)
	case kindRetry:
		return "retry " + string(j.target)
	case kindAct:
		if j.action.Kind == jobspec.Guide {
			return "/guide " + j.action.Text
		}
	}
	return j.action.Text
}

// eventInput is the event record that the event narrator call writes from.
func (j *job) eventInput() string {
	if j.fired != nil {
		return j.fired.Text
	}
	return "event of " + string(j.target)
}

func (e *engine) state(id jobspec.GameID) *gameState {
	e.mapMu.Lock()
	defer e.mapMu.Unlock()
	g := e.games[id]
	if g == nil {
		g = &gameState{id: id, memCovered: -1}
		e.games[id] = g
	}
	return g
}

func (e *engine) lookup(id jobspec.GameID) *gameState {
	e.mapMu.Lock()
	defer e.mapMu.Unlock()
	return e.games[id]
}

func (e *engine) forget(g *gameState) {
	e.mapMu.Lock()
	defer e.mapMu.Unlock()
	if e.games[g.id] == g {
		delete(e.games, g.id)
	}
}

func (e *engine) bump() { e.rev.Add(1) }

func (e *engine) report(name string, f observe.Fields) { e.obs.Step(name, f) }

func gameF(g *gameState) observe.Fields {
	return observe.Fields{jobspec.FieldGame: string(g.id)}
}

func (e *engine) now() time.Time {
	if e.clock == nil {
		return time.Time{}
	}
	return e.clock.Now()
}

// makeJob makes a Job with a fresh stamp. The caller adds it to the Game after its accept
// commits.
func (e *engine) makeJob(g *gameState, kind jobKind, step jobspec.Step) *job {
	n := e.seq.Add(1)
	ctx, cancel := context.WithCancel(e.root)
	return &job{
		id: fmt.Sprintf("job-%d", n), seq: n, g: g, kind: kind, step: step,
		ctx: ctx, cancel: cancel,
	}
}

func (e *engine) start(j *job) { e.spawn(func() { e.runJob(j) }) }

func (e *engine) spawn(f func()) {
	e.closeMu.RLock()
	defer e.closeMu.RUnlock()
	if e.closed.Load() {
		return
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		f()
	}()
}

// Close ends the background work. It reports nothing and writes nothing.
func (e *engine) Close() {
	e.closeMu.Lock()
	e.closed.Store(true)
	e.closeMu.Unlock()
	e.cancel()
	e.wg.Wait()
}

// update commits one Update of the Game and raises the revision when it commits (R41).
func (e *engine) update(g *gameState, fn func(jobspec.Tx) error) error {
	if err := e.store.Update(bg, g.id, fn); err != nil {
		return err
	}
	e.bump()
	return nil
}

// called stores the record of a live call. Its failure never changes a line (R39).
func (e *engine) called(g *gameState, role jobspec.Role, err error) {
	rec := jobspec.CallRecord{Game: g.id, Role: role, At: e.now()}
	if err != nil {
		rec.Error = err.Error()
	}
	_ = e.store.RecordCall(bg, rec)
}

func (e *engine) setHealth(role jobspec.Role, ok bool) {
	e.healthMu.Lock()
	defer e.healthMu.Unlock()
	if ok {
		e.health[role] = jobspec.Healthy
	} else {
		e.health[role] = jobspec.Degraded
	}
}

// kill ends every Job and the run of the Game at once (R27, R29, R30). Under the Game's lock.
func (e *engine) kill(g *gameState) {
	for _, j := range g.live {
		j.dead = true
		j.cancel()
		if j.fromBox && !j.saved {
			a := j.action
			g.givenBack = &a
		}
	}
	g.live = nil
	g.run = nil
	e.bump()
}

// clampMemory: the story memory no longer covers the Message at idx, whose text changed.
func clampMemory(g *gameState, idx int) {
	if g.memCovered > idx {
		g.memCovered = idx
	}
}
```

```go
// file: jobs/lines.go
package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

// The failure lines whose words the design chooses (R37). No two are the same.
const (
	lineUnnamed       = "The language model call failed."
	lineEmpty         = "The language model gave an empty answer."
	lineUnreadable    = "The language model's answer could not be read."
	lineBudgetSpent   = "The language model spent its token budget before it wrote an answer."
	linePromptTooLong = "The prompt is too long for this connection."
	lineMissingKey    = "The Narrator connection has no API key. Add the key to that connection in Settings."
	lineRoom          = "The start state names a Room that is not in the World."
	lineSaveFailed    = "The story could not be saved."
	lineContradiction = "The new state contradicts the World."
	lineOptionsFailed = "The options could not be generated."
	lineDockUnread    = "The dock could not be read."
	lineNotSaved      = "The change could not be saved."
)

var requestWords = map[jobspec.Request]string{
	jobspec.RequestAction:           jobspec.WordsAction,
	jobspec.RequestRetry:            jobspec.WordsRetry,
	jobspec.RequestRetrigger:        "the Retrigger was not started",
	jobspec.RequestRewrite:          jobspec.WordsDraftStart,
	jobspec.RequestAnotherDraft:     jobspec.WordsDraftStart,
	jobspec.RequestDraftShow:        jobspec.WordsDraftShow,
	jobspec.RequestDraftUse:         jobspec.WordsDraftUse,
	jobspec.RequestEdit:             jobspec.WordsEdit,
	jobspec.RequestDelete:           "the Message was not deleted",
	jobspec.RequestSwipeSwitch:      "the swipe was not switched",
	jobspec.RequestChangeRoom:       jobspec.WordsChangeRoom,
	jobspec.RequestSaveGameSettings: jobspec.WordsSaveSettings,
	jobspec.RequestStartAutoplay:    "the Autoplay run was not started",
	jobspec.RequestStop:             "the Generation was not stopped",
	jobspec.RequestReset:            jobspec.WordsReset,
}

func words(r jobspec.Request) string {
	if w, ok := requestWords[r]; ok {
		return w
	}
	return "the request was not done"
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func missingLine(rec jobspec.Record, details string) *jobspec.FailureLine {
	return &jobspec.FailureLine{
		Kind:    jobspec.FailMissing,
		Text:    jobspec.LineMissingLead + "the " + string(rec) + ".",
		Details: details,
	}
}

// missingFrom is the missing-data line of a failed read; a ReadError names its record.
func missingFrom(err error, def jobspec.Record) *jobspec.FailureLine {
	rec := def
	var re *jobspec.ReadError
	if errors.As(err, &re) && re.Record != "" {
		rec = re.Record
	}
	return missingLine(rec, errText(err))
}

// startStateLine is the line of a failed read of the start state (R8).
func startStateLine(err error) *jobspec.FailureLine {
	if errors.Is(err, jobspec.ErrNoRoom) {
		return &jobspec.FailureLine{Kind: jobspec.FailRoom, Text: lineRoom, Details: errText(err)}
	}
	return missingFrom(err, jobspec.RecordStartState)
}

func saveLine(err error) *jobspec.FailureLine {
	return &jobspec.FailureLine{Kind: jobspec.FailSave, Text: lineSaveFailed, Details: errText(err)}
}

// readingLine is the line of a reading that cannot be saved after the text save (R9).
func readingLine(err error) *jobspec.FailureLine {
	if errors.Is(err, jobspec.ErrContradiction) {
		return &jobspec.FailureLine{Kind: jobspec.FailContradiction, Text: lineContradiction, Details: errText(err)}
	}
	return missingFrom(err, jobspec.RecordSavedState)
}

func internalLine(p any) *jobspec.FailureLine {
	return &jobspec.FailureLine{Kind: jobspec.FailInternal, Text: jobspec.LineInternal, Details: fmt.Sprint(p)}
}

func emptyAnswer(who string) error {
	return &jobspec.CallError{Failure: jobspec.CallEmpty, Detail: who + " answered with no text"}
}

// callLine is the line of a failed model call (R37). The raw text goes to Details only.
func callLine(err error, timedOut bool) *jobspec.FailureLine {
	l := &jobspec.FailureLine{Kind: jobspec.FailCall, Text: lineUnnamed, Details: errText(err)}
	if timedOut {
		l.Text = jobspec.LineTimeout
		return l
	}
	var ce *jobspec.CallError
	if !errors.As(err, &ce) {
		return l
	}
	switch ce.Failure {
	case jobspec.CallKeyRefused:
		l.Text = jobspec.LineKeyRefused
	case jobspec.CallNoCredit:
		l.Text = jobspec.LineNoCredit
	case jobspec.CallRateLimited:
		l.Text = jobspec.LineRateLimited
	case jobspec.CallTimedOut:
		l.Text = jobspec.LineTimeout
	case jobspec.CallEmpty:
		l.Kind, l.Text = jobspec.FailEmpty, lineEmpty
	case jobspec.CallUnreadable:
		l.Text = lineUnreadable
	case jobspec.CallBudgetSpent:
		l.Text = lineBudgetSpent
	case jobspec.CallPromptTooLong:
		l.Text = linePromptTooLong
	case jobspec.CallMissingKey:
		l.Text = lineMissingKey
	default:
		switch ce.Status {
		case 401, 403:
			l.Text = jobspec.LineKeyRefused
		case 402:
			l.Text = jobspec.LineNoCredit
		case 429:
			l.Text = jobspec.LineRateLimited
		}
	}
	return l
}

func (e *engine) answer() jobspec.Reply {
	return jobspec.Reply{Revision: jobspec.Revision(e.rev.Load())}
}

func (e *engine) refuse(status int, reason jobspec.Reason, lines ...string) jobspec.Reply {
	return jobspec.Reply{
		Revision: jobspec.Revision(e.rev.Load()),
		Refusal:  &jobspec.Refusal{Status: status, Reason: reason, Lines: lines},
	}
}

// busyRefusal is the 409 of R25. It writes nothing and does not move the revision.
func (e *engine) busyRefusal(g *gameState, r jobspec.Request) jobspec.Reply {
	e.report(jobspec.ActRefused, observe.Fields{jobspec.FieldGame: string(g.id), jobspec.FieldRequest: string(r)})
	return e.refuse(409, jobspec.ReasonBusy, jobspec.BusyLead+words(r)+".", jobspec.BusyWait)
}

// staleRefusal is the 409 of R31. The caller holds actMu.
func (e *engine) staleRefusal(game string, r jobspec.Request) jobspec.Reply {
	e.report(jobspec.ActStaleRefused, observe.Fields{jobspec.FieldGame: game})
	return e.refuse(409, jobspec.ReasonStaleGame, jobspec.StaleLead+words(r)+".", jobspec.StaleWhy)
}

func (e *engine) lastChanged(r jobspec.Request) jobspec.Reply {
	return e.refuse(409, jobspec.ReasonLastChanged, jobspec.LastChangedLead+words(r)+".", jobspec.LastChangedWhy)
}

func (e *engine) noMessage(r jobspec.Request) jobspec.Reply {
	return e.refuse(400, jobspec.ReasonNoMessage, capital(words(r))+jobspec.NoMessageTail)
}

func (e *engine) invalid(r jobspec.Request, why string) jobspec.Reply {
	return e.refuse(400, jobspec.ReasonInvalid, capital(words(r))+": "+why)
}

func (e *engine) notSaved(r jobspec.Request) jobspec.Reply {
	return e.refuse(500, jobspec.ReasonFailed, capital(words(r))+": "+lineNotSaved)
}

// accept500 is a request that cannot start its Job because a record cannot be read: 500 with
// the missing-data line, which the Game then shows (R37, last paragraph).
func (e *engine) accept500(ctx context.Context, g *gameState, line *jobspec.FailureLine) jobspec.Reply {
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error { return tx.SetFailure(ctx, g.id, line) })
	if err == nil {
		e.bump()
		e.report(jobspec.ActAccept500, gameF(g))
	}
	return e.refuse(500, jobspec.ReasonFailed, line.Text)
}

// useFails is a use of a Draft that fails before its save (R21).
func (e *engine) useFails(ctx context.Context, g *gameState, line *jobspec.FailureLine) jobspec.Reply {
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error { return tx.SetFailure(ctx, g.id, line) })
	if err == nil {
		e.bump()
	}
	e.report(jobspec.ActUseAcceptFails, observe.Fields{jobspec.FieldGame: string(g.id), jobspec.FieldKind: string(line.Kind)})
	return e.refuse(500, jobspec.ReasonFailed, line.Text)
}

// stopFails is the 500 of R27a: the Job goes on.
func (e *engine) stopFails(g *gameState, why string) jobspec.Reply {
	e.report(jobspec.ActStopFails, gameF(g))
	return e.refuse(500, jobspec.ReasonFailed, jobspec.StopNotDone, why)
}
```

```go
// file: jobs/requests.go
package jobs

import (
	"context"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

// begin resolves the Game of a request (R31, R31a, R31b). The caller holds actMu. On success
// the Game's lock is taken and the caller lets it go.
func (e *engine) begin(ctx context.Context, ref jobspec.GameRef, r jobspec.Request) (*gameState, *jobspec.Reply) {
	active, ok, err := e.store.Active(ctx)
	if err != nil {
		rep := e.refuse(500, jobspec.ReasonFailed, missingLine(jobspec.RecordGame, errText(err)).Text)
		return nil, &rep
	}
	if !ok {
		rep := e.refuse(400, jobspec.ReasonNoGame, jobspec.NoActiveGame)
		return nil, &rep
	}
	switch ref.Kind {
	case jobspec.NamesNothing:
	case jobspec.NamesGame:
		if ref.Game != active {
			rep := e.staleRefusal(string(ref.Game), r)
			return nil, &rep
		}
	default:
		rep := e.staleRefusal("", r)
		return nil, &rep
	}
	g := e.state(active)
	g.mu.Lock()
	return g, nil
}

type prepared struct {
	game     jobspec.Game
	settings jobspec.Settings
	story    jobspec.Story
}

// prepare reads what the accept of a Job needs. A read that fails answers with fail.
func (e *engine) prepare(ctx context.Context, g *gameState, fail func(*jobspec.FailureLine) jobspec.Reply) (prepared, *jobspec.Reply) {
	var p prepared
	var err error
	if p.game, err = e.store.Game(ctx, g.id); err != nil {
		rep := fail(missingFrom(err, jobspec.RecordGame))
		return p, &rep
	}
	if p.settings, err = e.store.Settings(ctx, g.id); err != nil {
		rep := fail(missingFrom(err, jobspec.RecordSettings))
		return p, &rep
	}
	if p.story, err = e.store.Story(ctx, g.id); err != nil {
		rep := fail(missingFrom(err, jobspec.RecordStory))
		return p, &rep
	}
	if g.memCovered < 0 {
		g.memCovered = len(p.story)
	}
	return p, nil
}

func (e *engine) fail500(ctx context.Context, g *gameState) func(*jobspec.FailureLine) jobspec.Reply {
	return func(l *jobspec.FailureLine) jobspec.Reply { return e.accept500(ctx, g, l) }
}

// open commits the accept of a Job: one Update clears the failure line (R35) with the
// request's own writes. The Job then joins the Game.
func (e *engine) open(ctx context.Context, g *gameState, j *job, extra func(jobspec.Tx) error) error {
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error {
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
		return err
	}
	e.bump()
	g.add(j)
	return nil
}

func (e *engine) readStory(ctx context.Context, g *gameState) (jobspec.Story, *jobspec.Reply) {
	s, err := e.store.Story(ctx, g.id)
	if err != nil {
		rep := e.refuse(500, jobspec.ReasonFailed, missingFrom(err, jobspec.RecordStory).Text)
		return nil, &rep
	}
	return s, nil
}

// lastIs checks that the request names the last Message (R25a).
func (e *engine) lastIs(story jobspec.Story, id jobspec.MessageID, r jobspec.Request) (jobspec.Message, *jobspec.Reply) {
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
	return m.HasEvent && (m.Kind == jobspec.KindNarration || m.Kind == jobspec.KindImpersonate)
}

func (e *engine) reportJob(name string, g *gameState, j *job) {
	e.report(name, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldJob: j.id, jobspec.FieldWriteAhead: j.wa,
	})
}

// Send sends an Action (R1, R3, R5, R6, R13, R18, R24, R26).
func (e *engine) Send(ctx context.Context, ref jobspec.GameRef, a jobspec.Action) jobspec.Reply {
	const r = jobspec.RequestAction
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.sendHeld() {
		return e.busyRefusal(g, r)
	}
	blank := strings.TrimSpace(a.Text) == ""
	added := 1
	switch a.Kind {
	case jobspec.Typed:
		if blank {
			return e.invalid(r, "The Action is empty.")
		}
		added = 2
	case jobspec.Guide:
		if blank {
			return e.invalid(r, "A /guide Action needs a text.")
		}
	case jobspec.Continue:
		a.Text = ""
	case jobspec.Impersonate:
	case jobspec.Options:
		added = 0
	default:
		return e.invalid(r, "The Action has an unknown kind.")
	}
	p, rep := e.prepare(ctx, g, e.fail500(ctx, g))
	if rep != nil {
		return *rep
	}
	if len(p.story) == 0 {
		return e.invalid(r, "The story has no text yet.")
	}
	var j *job
	switch a.Kind {
	case jobspec.Options:
		j = e.makeJob(g, kindOpts, jobspec.StepOptions)
	case jobspec.Impersonate:
		j = e.makeJob(g, kindImp, jobspec.StepWrite)
	default:
		j = e.makeJob(g, kindAct, jobspec.StepWrite)
	}
	j.action = a
	j.inp = a.Kind == jobspec.Typed
	j.fromBox = a.Kind != jobspec.Continue
	j.fire = a.Kind != jobspec.Options
	j.toggle = p.settings.OptionsAfterNarration
	j.tgtKind = jobspec.KindNarration
	if a.Kind != jobspec.Options {
		j.wa = g.writeAheadDue(len(p.story)+added, len(p.story))
	}
	if err := e.open(ctx, g, j, nil); err != nil {
		return e.notSaved(r)
	}
	e.report(jobspec.ActSendAccept, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldKind: string(a.Kind),
		jobspec.FieldJob: j.id, jobspec.FieldWriteAhead: j.wa,
	})
	e.start(j)
	return e.answer()
}

// Retry redoes the last Message as a new Swipe (R14, R15, R16).
func (e *engine) Retry(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestRetry
	if last == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	p, rep := e.prepare(ctx, g, e.fail500(ctx, g))
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(p.story, last, r)
	if rep != nil {
		return *rep
	}
	if msg.Kind == jobspec.KindInput {
		return e.invalid(r, "A typed Input has no Retry.")
	}
	step := jobspec.StepWrite
	if msg.Kind == jobspec.KindEvent {
		step = jobspec.StepEvent
	}
	n := len(p.story)
	j := e.makeJob(g, kindRetry, step)
	j.tgtKind, j.target, j.targetIdx, j.lastKind = msg.Kind, msg.ID, n-1, msg.Kind
	j.fire = msg.Kind == jobspec.KindNarration || msg.Kind == jobspec.KindImpersonate
	j.toggle = p.settings.OptionsAfterNarration
	j.wa = g.writeAheadDue(n, n-1)
	if err := e.open(ctx, g, j, nil); err != nil {
		return e.notSaved(r)
	}
	e.reportJob(jobspec.ActRetryAccept, g, j)
	e.start(j)
	return e.answer()
}

// Retrigger writes the event Narration of the last Narration again (R17).
func (e *engine) Retrigger(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestRetrigger
	if last == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	p, rep := e.prepare(ctx, g, e.fail500(ctx, g))
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(p.story, last, r)
	if rep != nil {
		return *rep
	}
	switch {
	case msg.Kind == jobspec.KindInput:
		return e.invalid(r, "The last Message is a typed Input.")
	case msg.Kind == jobspec.KindEvent:
		return e.invalid(r, "The last Message is an event Narration.")
	case !offersRetrigger(p.story):
		return e.invalid(r, "The Game has no event record.")
	}
	n := len(p.story)
	j := e.makeJob(g, kindRetrigger, jobspec.StepEvent)
	j.tgtKind, j.target, j.targetIdx, j.lastKind = msg.Kind, msg.ID, n-1, msg.Kind
	j.ev = true
	j.toggle = p.settings.OptionsAfterNarration
	j.wa = g.writeAheadDue(n+1, n)
	if err := e.open(ctx, g, j, nil); err != nil {
		return e.notSaved(r)
	}
	e.reportJob(jobspec.ActRetriggerAccept, g, j)
	e.start(j)
	return e.answer()
}

// Rewrite starts a Draft Job with a request of the player (R20, R20b).
func (e *engine) Rewrite(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, request string) jobspec.Reply {
	return e.draftStart(ctx, ref, last, request, false)
}

// AnotherDraft starts a Draft Job for the last request of the chat (R20, R20b).
func (e *engine) AnotherDraft(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID) jobspec.Reply {
	return e.draftStart(ctx, ref, last, "", true)
}

func (e *engine) draftStart(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, request string, again bool) jobspec.Reply {
	r := jobspec.RequestRewrite
	if again {
		r = jobspec.RequestAnotherDraft
	}
	if last == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	p, rep := e.prepare(ctx, g, e.fail500(ctx, g))
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(p.story, last, r)
	if rep != nil {
		return *rep
	}
	if again {
		if len(msg.Chat) == 0 {
			return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftNoRequest)
		}
		request = msg.Chat[len(msg.Chat)-1].Text
	} else if strings.TrimSpace(request) == "" {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftRequestEmpty)
	}
	if err := e.store.Read(ctx, g.id, jobspec.RecordStartState); err != nil {
		return e.accept500(ctx, g, missingFrom(err, jobspec.RecordStartState))
	}
	j := e.makeJob(g, kindDraft, jobspec.StepWrite)
	j.tgtKind, j.target, j.targetIdx, j.lastKind = msg.Kind, msg.ID, len(p.story)-1, msg.Kind
	j.action = jobspec.Action{Text: request}
	var extra func(jobspec.Tx) error
	if !again {
		extra = func(tx jobspec.Tx) error { return tx.AddChatRequest(ctx, g.id, msg.ID, request) }
	}
	if err := e.open(ctx, g, j, extra); err != nil {
		return e.notSaved(r)
	}
	e.report(jobspec.ActDraftAccept, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldJob: j.id, jobspec.FieldAgain: again,
	})
	e.start(j)
	return e.answer()
}

// DraftShow shows a Draft of the last request (R20b). It changes nothing the model holds.
func (e *engine) DraftShow(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID) jobspec.Reply {
	const r = jobspec.RequestDraftShow
	if last == "" {
		return e.noMessage(r)
	}
	if draft == "" {
		return e.invalid(r, "The request names no Draft.")
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	story, rep := e.readStory(ctx, g)
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(story, last, r)
	if rep != nil {
		return *rep
	}
	ri, _, found := findDraft(msg.Chat, draft)
	if !found {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftNotShown)
	}
	if ri != len(msg.Chat)-1 {
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DraftOldRequest)
	}
	return e.answer()
}

// DraftUse makes the Draft a Swipe at once and, except on a typed Input, starts a Job (R21).
func (e *engine) DraftUse(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, draft jobspec.DraftID) (reply jobspec.Reply) {
	const r = jobspec.RequestDraftUse
	if last == "" {
		return e.noMessage(r)
	}
	if draft == "" {
		return e.invalid(r, "The request names no Draft.")
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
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
	if ri != len(msg.Chat)-1 || di != len(msg.Chat[ri].Drafts)-1 {
		return e.invalid(r, "Only the newest Draft of the last request can be used.")
	}
	onInput := msg.Kind == jobspec.KindInput
	if !onInput {
		if err := e.store.Read(ctx, g.id, jobspec.RecordStartState); err != nil {
			return fail(startStateLine(err))
		}
	}
	n := len(p.story)
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error {
		if err := tx.DraftUse(ctx, g.id, msg.ID, draft); err != nil {
			return err
		}
		if onInput {
			return nil
		}
		return tx.SetFailure(ctx, g.id, nil)
	})
	if err != nil {
		return fail(&jobspec.FailureLine{Kind: jobspec.FailInternal, Text: lineSaveFailed, Details: errText(err)})
	}
	accepted = true
	e.bump()
	wa := g.writeAheadDue(n, n-1)
	clampMemory(g, n-1)
	if onInput {
		e.report(jobspec.ActUseAccept, gameF(g))
		return e.answer()
	}
	j := e.makeJob(g, kindUse, jobspec.StepQuantify)
	j.tgtKind, j.target, j.targetIdx, j.lastKind = msg.Kind, msg.ID, n-1, msg.Kind
	j.fire = msg.Kind == jobspec.KindNarration || msg.Kind == jobspec.KindImpersonate
	j.ev = msg.Kind == jobspec.KindEvent
	j.narr = msg.Kind == jobspec.KindNarration || msg.Kind == jobspec.KindEvent
	j.saved = true
	j.toggle = p.settings.OptionsAfterNarration
	j.wa = wa
	if j.narr {
		g.narrSeq, g.dockSeq = j.seq, 0
	}
	g.add(j)
	e.reportJob(jobspec.ActUseAccept, g, j)
	e.start(j)
	return e.answer()
}

// Edit saves new text of a Message (R26). Not a model action.
func (e *engine) Edit(ctx context.Context, ref jobspec.GameRef, message jobspec.MessageID, text string) jobspec.Reply {
	const r = jobspec.RequestEdit
	if message == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	story, rep := e.readStory(ctx, g)
	if rep != nil {
		return *rep
	}
	idx := -1
	for i, m := range story {
		if m.ID == message {
			idx = i
		}
	}
	if idx < 0 {
		return e.invalid(r, "Message not found.")
	}
	if err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error { return tx.Edit(ctx, g.id, message, text) }); err != nil {
		return e.notSaved(r)
	}
	e.bump()
	clampMemory(g, idx)
	return e.answer()
}

// Delete deletes the last Message with its Rewrite chat (R5a, R19, R21a, R35).
func (e *engine) Delete(ctx context.Context, ref jobspec.GameR
```go
ef, last jobspec.MessageID) jobspec.Reply {
	const r = jobspec.RequestDelete
	if last == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	story, rep := e.readStory(ctx, g)
	if rep != nil {
		return *rep
	}
	if _, rep := e.lastIs(story, last, r); rep != nil {
		return *rep
	}
	if len(story) < 2 {
		return e.invalid(r, "The opening Narration cannot be deleted.")
	}
	var offers bool
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error {
		if err := tx.DeleteLast(ctx, g.id); err != nil {
			return err
		}
		if err := tx.SetFailure(ctx, g.id, nil); err != nil {
			return err
		}
		if err := tx.SetDock(ctx, g.id, jobspec.Dock{}); err != nil {
			return err
		}
		s, err := tx.Story(ctx, g.id)
		if err != nil {
			return err
		}
		offers = offersRetrigger(s)
		return nil
	})
	if err != nil {
		return e.notSaved(r)
	}
	e.bump()
	g.dockSeq = 0
	clampMemory(g, len(story)-1)
	e.report(jobspec.ActRemoveLastMessage, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldOffersRetrigger: offers,
	})
	return e.answer()
}

// SwitchSwipe makes another Swipe of the last Message the active one (R19, R35).
func (e *engine) SwitchSwipe(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, swipe int) jobspec.Reply {
	const r = jobspec.RequestSwipeSwitch
	if last == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	story, rep := e.readStory(ctx, g)
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(story, last, r)
	if rep != nil {
		return *rep
	}
	if msg.Swipes < 2 || swipe < 1 || swipe > msg.Swipes {
		return e.invalid(r, "The Message has no such Swipe.")
	}
	var offers bool
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error {
		if err := tx.SwitchSwipe(ctx, g.id, msg.ID, swipe); err != nil {
			return err
		}
		if err := tx.SetFailure(ctx, g.id, nil); err != nil {
			return err
		}
		if err := tx.SetDock(ctx, g.id, jobspec.Dock{}); err != nil {
			return err
		}
		s, err := tx.Story(ctx, g.id)
		if err != nil {
			return err
		}
		offers = offersRetrigger(s)
		return nil
	})
	if err != nil {
		return e.notSaved(r)
	}
	e.bump()
	g.dockSeq = 0
	clampMemory(g, len(story)-1)
	e.report(jobspec.ActSwipeSwitch, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldOffersRetrigger: offers,
	})
	return e.answer()
}

// ChangeRoom moves the last Message to a Room (R25, R25a). Not a model action.
func (e *engine) ChangeRoom(ctx context.Context, ref jobspec.GameRef, last jobspec.MessageID, room jobspec.RoomID) jobspec.Reply {
	const r = jobspec.RequestChangeRoom
	if last == "" {
		return e.noMessage(r)
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	story, rep := e.readStory(ctx, g)
	if rep != nil {
		return *rep
	}
	msg, rep := e.lastIs(story, last, r)
	if rep != nil {
		return *rep
	}
	if room == "" {
		return e.invalid(r, "The request names no Room.")
	}
	if err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error { return tx.SetRoom(ctx, g.id, msg.ID, room) }); err != nil {
		return e.notSaved(r)
	}
	e.bump()
	return e.answer()
}

// SaveGameSettings saves the Game settings (R26). Accepted while a tail runs.
func (e *engine) SaveGameSettings(ctx context.Context, ref jobspec.GameRef, settings jobspec.Settings) jobspec.Reply {
	const r = jobspec.RequestSaveGameSettings
	if strings.TrimSpace(settings.Name) == "" {
		return e.invalid(r, "The Display name is empty.")
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.sendHeld() {
		return e.busyRefusal(g, r)
	}
	if err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error { return tx.SetSettings(ctx, g.id, settings) }); err != nil {
		return e.notSaved(r)
	}
	e.bump()
	e.report(jobspec.ActSaveGameSettings, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldToggle: settings.OptionsAfterNarration,
	})
	return e.answer()
}

// StartAutoplay starts a run (R23). The Budget is checked before the busy check.
func (e *engine) StartAutoplay(ctx context.Context, ref jobspec.GameRef, cycles *int) jobspec.Reply {
	const r = jobspec.RequestStartAutoplay
	n := jobspec.DefaultAutoplayRun
	if cycles != nil {
		n = *cycles
	}
	if n < minBudget || n > maxBudget {
		return e.invalid(r, "The number of cycles must be a whole number from 1 to 100.")
	}
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	if g.busy() {
		return e.busyRefusal(g, r)
	}
	if _, rep := e.prepare(ctx, g, e.fail500(ctx, g)); rep != nil {
		return *rep
	}
	if err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error { return tx.SetFailure(ctx, g.id, nil) }); err != nil {
		return e.notSaved(r)
	}
	rn := &run{budget: n}
	g.run = rn
	e.bump()
	e.report(jobspec.ActStartRun, observe.Fields{jobspec.FieldGame: string(g.id), jobspec.FieldBudget: n})
	e.spawn(func() { e.runStep(g, rn) })
	return e.answer()
}
```

```go
// file: jobs/games.go
package jobs

import (
	"context"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

// Stop ends every Job and the run of the active Game at once (R27, R27a, R29).
func (e *engine) Stop(ctx context.Context, ref jobspec.GameRef) jobspec.Reply {
	const r = jobspec.RequestStop
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	busy := g.busy()
	dock, derr := e.store.Dock(ctx, g.id)
	if derr != nil && busy {
		return e.stopFails(g, lineDockUnread)
	}
	err := e.store.Update(ctx, g.id, func(tx jobspec.Tx) error {
		if err := tx.SetFailure(ctx, g.id, nil); err != nil {
			return err
		}
		if derr == nil {
			// R19: the dock shows the previous set again, with no Options failure.
			return tx.SetDock(ctx, g.id, jobspec.Dock{Offered: dock.Offered})
		}
		return nil
	})
	if err != nil {
		if busy {
			return e.stopFails(g, lineNotSaved)
		}
		return e.refuse(500, jobspec.ReasonFailed, jobspec.StopNotDone, lineNotSaved)
	}
	e.kill(g)
	e.report(jobspec.ActStop, gameF(g))
	return e.answer()
}

// Reset makes a new Game of the active Game (R21a, R29, R30).
func (e *engine) Reset(ctx context.Context, ref jobspec.GameRef) jobspec.Reply {
	const r = jobspec.RequestReset
	e.actMu.Lock()
	defer e.actMu.Unlock()
	g, rep := e.begin(ctx, ref, r)
	if rep != nil {
		return *rep
	}
	defer g.mu.Unlock()
	into, err := e.store.Reset(ctx, g.id)
	if err != nil {
		return e.refuse(500, jobspec.ReasonFailed, capital(words(r))+": "+lineNotSaved)
	}
	e.kill(g)
	g.gone = true
	e.forget(g)
	e.state(into)
	e.report(jobspec.ActResetGame, observe.Fields{jobspec.FieldGame: string(g.id), jobspec.FieldInto: string(into)})
	return e.answer()
}

// SwitchGame makes another stored Game the active Game. Jobs go on (R23c, R30).
func (e *engine) SwitchGame(ctx context.Context, game jobspec.GameID) jobspec.Reply {
	e.actMu.Lock()
	defer e.actMu.Unlock()
	active, ok, err := e.store.Active(ctx)
	if err != nil {
		return e.refuse(500, jobspec.ReasonFailed, missingLine(jobspec.RecordGame, errText(err)).Text)
	}
	if ok && game == active {
		return e.answer()
	}
	if err := e.store.SetActive(ctx, game); err != nil {
		return e.refuse(400, jobspec.ReasonInvalid, "The Game was not switched: The Game is not stored.")
	}
	e.bump()
	e.report(jobspec.ActSwitchGame, observe.Fields{jobspec.FieldGame: string(game)})
	return e.answer()
}

// CreateGame makes a new Game the active Game. The model holds no create.
func (e *engine) CreateGame(ctx context.Context) jobspec.Reply {
	e.actMu.Lock()
	defer e.actMu.Unlock()
	if _, err := e.store.Create(ctx); err != nil {
		return e.refuse(500, jobspec.ReasonFailed, "The Game was not created: "+lineNotSaved)
	}
	e.bump()
	return e.answer()
}

// RemoveGame deletes a stored Game that is not active; its Jobs and run end (R26, R30).
func (e *engine) RemoveGame(ctx context.Context, game jobspec.GameID) jobspec.Reply {
	e.actMu.Lock()
	defer e.actMu.Unlock()
	active, ok, err := e.store.Active(ctx)
	if err != nil {
		return e.refuse(500, jobspec.ReasonFailed, missingLine(jobspec.RecordGame, errText(err)).Text)
	}
	if ok && game == active {
		name := string(game)
		if s, err := e.store.Settings(ctx, game); err == nil && s.Name != "" {
			name = s.Name
		}
		return e.refuse(400, jobspec.ReasonInvalid, jobspec.DeleteActiveLead+name+jobspec.DeleteActiveTail)
	}
	g := e.state(game)
	g.mu.Lock()
	defer g.mu.Unlock()
	if err := e.store.Delete(ctx, game); err != nil {
		e.forget(g)
		return e.refuse(400, jobspec.ReasonInvalid, "The Game was not deleted: The Game is not stored.")
	}
	e.kill(g)
	g.gone = true
	e.forget(g)
	e.report(jobspec.ActRemoveGame, observe.Fields{jobspec.FieldGame: string(game)})
	return e.answer()
}
```

```go
// file: jobs/steps.go
package jobs

import (
	"context"
	"strings"
	"sync/atomic"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

// runJob walks the Steps of a Job until it is over, then lets its run go on.
func (e *engine) runJob(j *job) {
	defer j.cancel()
	for !e.protect(j) {
	}
	if j.run != nil {
		e.runStep(j.g, j.run)
	}
}

// protect runs the current Step. A panic ends the Job with the internal-error line (R40).
// It answers true when the Job is over.
func (e *engine) protect(j *job) (over bool) {
	defer func() {
		if p := recover(); p != nil {
			e.panicked(j, p)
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

// lockLive takes the lock of the Job's Game and answers true when the Job is live. A dead
// Job reports its late answer once and changes nothing (R29). After Close it is silent.
func (e *engine) lockLive(j *job) (live bool) {
	j.g.mu.Lock()
	defer func() {
		if !live {
			j.g.mu.Unlock()
		}
	}()
	if e.closed.Load() {
		return false
	}
	if j.dead {
		if !j.lateDone {
			j.lateDone = true
			e.report(jobspec.ActLateAnswer, observe.Fields{jobspec.FieldJob: j.id})
		}
		return false
	}
	return true
}

// locked runs f under the lock of a live Job's Game. It answers false when the Job is not live.
func (e *engine) locked(j *job, f func()) bool {
	if !e.lockLive(j) {
		return false
	}
	defer j.g.mu.Unlock()
	f()
	return true
}

// call makes one model call on the Job's context, bounded by the Clock (R37, the timeout).
func (e *engine) call(j *job, f func(context.Context) error) (timedOut bool, err error) {
	ctx, cancel := context.WithCancel(j.ctx)
	defer cancel()
	var late atomic.Bool
	if e.clock != nil {
		done := make(chan struct{})
		defer close(done)
		timer := e.clock.After(callTimeout)
		go func() {
			select {
			case <-timer:
				late.Store(true)
				cancel()
			case <-done:
			}
		}()
	}
	err = f(ctx)
	return err != nil && late.Load(), err
}

// writeMemory calls the story memory writer, with a second try (R39).
func (e *engine) writeMemory(j *job, input string) (bool, error) {
	var err error
	for try := 0; try < 2; try++ {
		_, err = e.call(j, func(ctx context.Context) error {
			return e.model.MemoryWriter(ctx, jobspec.Call{Game: j.g.id, Input: input})
		})
		if err == nil {
			return true, nil
		}
		if j.ctx.Err() != nil {
			break
		}
	}
	return false, err
}

func memoryInput(msgs []jobspec.Message) string {
	ids := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = string(m.ID)
	}
	return strings.Join(ids, " ")
}

func pick(story jobspec.Story, target jobspec.MessageID) (jobspec.Message, bool) {
	if target == "" {
		if len(story) == 0 {
			return jobspec.Message{}, false
		}
		return story[len(story)-1], true
	}
	for _, m := range story {
		if m.ID == target {
			return m, true
		}
	}
	return jobspec.Message{}, false
}

func setDock(id jobspec.GameID, set []string, failure *jobspec.FailureLine) func(jobspec.Tx) error {
	return func(tx jobspec.Tx) error {
		return tx.SetDock(bg, id, jobspec.Dock{Offered: set, Failure: failure})
	}
}

// memoryBefore writes the story memory for the Messages that the history cut drops, one
// chunk per call, before a narrator or Draft call (R4, R20, R20a). It answers true when the
// Job is over. A writer that fails on both tries leaves the cut undone and the Job goes on.
func (e *engine) memoryBefore(j *job) bool {
	g := j.g
	for {
		story, err := e.store.Story(bg, g.id)
		if err != nil {
			return e.writeFails(j, missingFrom(err, jobspec.RecordStory))
		}
		var from, to int
		cut := false
		if !e.locked(j, func() {
			from = min(max(g.memCovered, 0), len(story))
			to = min(len(story)-historyWindow, from+memoryChunk)
			cut = to > from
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
		input := memoryInput(story[from:to])
		ok, callErr := e.writeMemory(j, input)
		if !e.locked(j, func() {
			e.called(g, jobspec.RoleStoryMemory, callErr)
			if ok {
				if err := e.update(g, func(tx jobspec.Tx) error { return tx.SaveMemory(bg, g.id, input) }); err != nil {
					ok = false
				}
			}
			e.setHealth(jobspec.RoleStoryMemory, ok)
			if ok {
				g.memCovered = max(g.memCovered, to)
			} else {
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

// stepWrite is the Write Step of a Narration, an Impersonate Input or a Retry (R4, R5, R8).
func (e *engine) stepWrite(j *job) bool {
	g := j.g
	if err := e.store.Read(bg, g.id, jobspec.RecordWorld); err != nil {
		return e.writeFails(j, missingFrom(err, jobspec.RecordWorld))
	}
	if e.memoryBefore(j) {
		return true
	}
	var text string
	timedOut, err := e.call(j, func(ctx context.Context) error {
		var cerr error
		text, cerr = e.model.Narrator(ctx, jobspec.Call{Game: g.id, Input: j.input()})
		return cerr
	})
	if err == nil && strings.TrimSpace(text) == "" {
		err = emptyAnswer("the narrator")
	}
	if err != nil {
		over := true
		e.locked(j, func() {
			e.called(g, jobspec.RoleNarrator, err)
			e.setHealth(jobspec.RoleNarrator, false)
			over = e.failWrite(j, callLine(err, timedOut))
		})
		return over
	}
	if err := e.store.Read(bg, g.id, jobspec.RecordStartState); err != nil {
		return e.writeFails(j, startStateLine(err))
	}
	over := true
	e.locked(j, func() {
		e.called(g, jobspec.RoleNarrator, nil)
		e.setHealth(jobspec.RoleNarrator, true)
		if uerr := e.update(g, func(tx jobspec.Tx) error { return saveWrite(tx, j, text) }); uerr != nil {
			over = e.failWrite(j, saveLine(uerr))
			return
		}
		j.saved = true
		j.memory = false
		switch j.kind {
		case kindAct:
			j.narr, j.lastKind = true, jobspec.KindNarration
		case kindImp:
			j.lastKind = jobspec.KindImpersonate
		default:
			j.narr = j.tgtKind == jobspec.KindNarration
			clampMemory(g, j.targetIdx)
		}
		if j.narr {
			g.narrSeq, g.dockSeq = j.seq, 0
		}
		j.step = jobspec.StepQuantify
		e.report(jobspec.ActWriteOk, observe.Fields{jobspec.FieldJob: j.id})
		over = false
	})
	return over
}

// saveWrite is the text save: both Messages or neither (R5), or the new Swipe of a Retry.
func saveWrite(tx jobspec.Tx, j *job, text string) error {
	id := j.g.id
	switch j.kind {
	case kindAct:
		var es []jobspec.StoryEntry
		if j.inp {
			es = append(es, jobspec.StoryEntry{Kind: jobspec.KindInput, Text: j.action.Text})
		}
		es = append(es, jobspec.StoryEntry{Kind: jobspec.KindNarration, Text: text})
		return tx.SaveText(bg, id, es...)
	case kindImp:
		return tx.SaveText(bg, id, jobspec.StoryEntry{Kind: jobspec.KindImpersonate, Text: text})
	default:
		return tx.AddSwipe(bg, id, j.target, text)
	}
}

// stepDraft is the Write Step of a Draft Job (R20, R20a).
func (e *engine) stepDraft(j *job) bool {
	g := j.g
	if e.memoryBefore(j) {
		return true
	}
	var text string
	timedOut, err := e.call(j, func(ctx context.Context) error {
		var cerr error
		text, cerr = e.model.Draft(ctx, jobspec.Call{Game: g.id, Input: j.action.Text})
		return cerr
	})
	if err == nil && strings.TrimSpace(text) == "" {
		err = emptyAnswer("the Draft writer")
	}
	over := true
	e.locked(j, func() {
		e.called(g, jobspec.RoleNarrator, err)
		e.setHealth(jobspec.RoleNarrator, err == nil)
		if err != nil {
			over = e.failWrite(j, callLine(err, timedOut))
			return
		}
		if uerr := e.update(g, func(tx jobspec.Tx) error {
			_, serr := tx.StoreDraft(bg, g.id, j.target, text)
			return serr
		}); uerr != nil {
			over = e.failWrite(j, saveLine(uerr))
			return
		}
		e.endJob(j, nil)
		e.report(jobspec.ActWriteOk, observe.Fields{jobspec.FieldJob: j.id})
	})
	return over
}

func (e *engine) writeFails(j *job, line *jobspec.FailureLine) bool {
	e.locked(j, func() { e.failWrite(j, line) })
	return true
}

// failWrite ends a Job whose Write Step failed: nothing of it is stored (R8). Under the lock.
func (e *engine) failWrite(j *job, line *jobspec.FailureLine) bool {
	j.memory = false
	j.fail = line
	saved, _ := e.endJob(j, nil)
	e.report(jobspec.ActWriteFails, observe.Fields{
		jobspec.FieldJob: j.id, jobspec.FieldKind: string(line.Kind), jobspec.FieldLineSaved: saved,
	})
	return true
}

// stepQuantify reads the new text, saves the reading and asks the Trigger (R4, R9, R10).
func (e *engine) stepQuantify(j *job) bool {
	g := j.g
	story, err := e.store.Story(bg, g.id)
	if err != nil {
		return e.quantifyFails(j, missingFrom(err, jobspec.RecordStory))
	}
	msg, found := pick(story, j.target)
	if !found {
		return e.quantifyFails(j, missingLine(jobspec.RecordStory, "the Message of the Job is not in the story"))
	}
	c := jobspec.Call{Game: g.id, Input: string(msg.ID)}
	var reading jobspec.Reading
	_, qErr := e.call(j, func(ctx context.Context) error {
		var cerr error
		reading, cerr = e.model.Quantifier(ctx, c)
		return cerr
	})
	degraded := qErr != nil
	if err := e.store.Read(bg, g.id, jobspec.RecordSavedState); err != nil {
		return e.quantifyFails(j, missingFrom(err, jobspec.RecordSavedState))
	}
	var fired *jobspec.Fired
	var tErr error
	asked := !degraded && j.fire && !j.ev
	if asked {
		_, tErr = e.call(j, func(ctx context.Context) error {
			var cerr error
			fired, cerr = e.model.Trigger(ctx, c)
			return cerr
		})
		if tErr != nil {
			fired = nil
		}
	}
	over := true
	e.locked(j, func() {
		e.called(g, jobspec.RoleQuantifier, qErr)
		if asked {
			e.called(g, jobspec.RoleTrigger, tErr)
			e.setHealth(jobspec.RoleTrigger, tErr == nil)
		}
		if !degraded {
			uerr := e.update(g, func(tx jobspec.Tx) error {
				return tx.SaveReading(bg, g.id, msg.ID, reading, fired)
			})
			if uerr != nil {
				over = e.quantifyFailsLocked(j, readingLine(uerr))
				return
			}
		}
		e.setHealth(jobspec.RoleQuantifier, !degraded)
		fires := fired != nil
		ended := false
		if fires {
			j.fired = fired
			j.step = jobspec.StepEvent
			e.bump()
		} else {
			ended, _ = e.afterFront(j)
		}
		e.report(jobspec.ActQuantifyOk, observe.Fields{
			jobspec.FieldJob: j.id, jobspec.FieldFires: fires, jobspec.FieldDegraded: degraded,
		})
		over = ended
	})
	return over
}

func (e *engine) quantifyFails(j *job, line *jobspec.FailureLine) bool {
	over := true
	e.locked(j, func() { over = e.quantifyFailsLocked(j, line) })
	return over
}

// quantifyFailsLocked: the text stays, the Job keeps its line and Send through its tail (R9, R12).
func (e *engine) quantifyFailsLocked(j *job, line *jobspec.FailureLine) bool {
	j.fail = line
	ended, saved := e.afterFront(j)
	e.report(jobspec.ActQuantifyFails, observe.Fields{
		jobspec.FieldJob: j.id, jobspec.FieldKind: string(line.Kind), jobspec.FieldLineSaved: saved,
	})
	return ended
}

// stepEvent writes the event Narration: a new Message, or a new Swipe of a Retry (R4, R11, R17).
func (e *engine) stepEvent(j *job) bool {
	g := j.g
	var text string
	_, err := e.call(j, func(ctx context.Context) error {
		var cerr error
		text, cerr = e.model.Narrator(ctx, jobspec.Call{Game: g.id, Input: j.eventInput()})
		return cerr
	})
	if err == nil && strings.TrimSpace(text) == "" {
		err = emptyAnswer("the event narrator")
	}
	over := true
	e.locked(j, func() {
		e.called(g, jobspec.RoleNarrator, err)
		swipe := j.kind == kindRetry && j.tgtKind == jobspec.KindEvent
		if err == nil {
			err = e.update(g, func(tx jobspec.Tx) error {
				if swipe {
					return tx.AddSwipe(bg, g.id, j.target, text)
				}
				return tx.AddEvent(bg, g.id, text)
			})
		}
		e.setHealth(jobspec.RoleNarrator, err == nil)
		if err == nil {
			j.ev, j.narr, j.saved = true, true, true
			j.lastKind = jobspec.KindEvent
			if swipe {
				clampMemory(g, j.targetIdx)
			} else {
				j.target = ""
			}
			g.narrSeq, g.dockSeq = j.seq, 0
			j.step = jobspec.StepQuantify
			e.report(jobspec.ActEventOk, observe.Fields{jobspec.FieldJob: j.id})
			over = false
			return
		}
		j.fail = &jobspec.FailureLine{Kind: jobspec.FailEvent, Text: jobspec.LineEventFailed, Details: errText(err)}
		ended, saved := e.afterFront(j)
		e.report(jobspec.ActEventFails, observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldLineSaved: saved})
		over = ended
	})
	return over
}

// stepOptions is the Options Step and the Step of an /options Job (R18, R19, R19a).
func (e *engine) stepOptions(j *job) bool {
	g := j.g
	if j.kind == kindOpts {
		if _, err := e.store.Settings(bg, g.id); err != nil {
			line := missingFrom(err, jobspec.RecordSettings)
			e.locked(j, func() {
				j.fail = line
				saved, _ := e.endJob(j, nil)
				e.report(jobspec.ActOptionsMissing, observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldLineSaved: saved})
			})
			return true
		}
	}
	var set []string
	_, err := e.call(j, func(ctx context.Context) error {
		var cerr error
		set, cerr = e.model.Options(ctx, jobspec.Call{Game: g.id, Input: j.action.Text})
		return cerr
	})
	if err == nil && len(set) == 0 {
		err = emptyAnswer("the Options Agent")
	}
	over := true
	e.locked(j, func() {
		e.called(g, jobspec.RoleOptions, err)
		ok := err == nil
		e.setHealth(jobspec.RoleOptions, ok)
		failure := &jobspec.FailureLine{Kind: jobspec.FailCall, Text: lineOptionsFailed, Details: errText(err)}
		var write func(jobspec.Tx) error
		dockSeq := g.dockSeq
		switch {
		case j.kind == kindOpts && ok:
			write, dockSeq = setDock(g.id, set, nil), j.seq
		case j.kind == kindOpts:
			write = func(tx jobspec.Tx) error {
				d, derr := tx.Dock(bg, g.id)
				if derr != nil {
					return derr
				}
				return tx.SetDock(bg, g.id, jobspec.Dock{Offered: d.Offered, Failure: failure})
			}
			a := j.action
			g.givenBack = &a // R28: the Action comes back
		case g.narrSeq > j.seq || g.dockSeq > j.seq:
			// R19a: a newer Narration or a newer set: the answer is dropped.
		case ok:
			write, dockSeq = setDock(g.id, set, nil), j.seq
		default:
			write, dockSeq = setDock(g.id, nil, failure), 0
		}
		if j.kind != kindOpts && j.wa && j.fail == nil {
			if write == nil || e.update(g, write) == nil {
				g.dockSeq = dockSeq
			}
			j.step = jobspec.StepWriteAhead
			e.bump()
			e.report(jobspec.ActOptionsDone, observe.Fields{
				jobspec.FieldJob: j.id, jobspec.FieldOK: ok, jobspec.FieldLineSaved: true,
			})
			over = false
			return
		}
		saved, werr := e.endJob(j, write)
		if werr == nil {
			g.dockSeq = dockSeq
		}
		e.report(jobspec.ActOptionsDone, observe.Fields{
			jobspec.FieldJob: j.id, jobspec.FieldOK: ok, jobspec.FieldLineSaved: saved,
		})
	})
	return over
}

// stepWriteAhead writes the story memory after the Job's Steps (R4, R39).
func (e *engine) stepWriteAhead(j *job) bool {
	g := j.g
	from := 0
	if !e.locked(j, func() { from = max(g.memCovered, 0) }) {
		return true
	}
	story, err := e.store.Story(bg, g.id)
	ok := err == nil
	to := from
	input := ""
	asked := false
	var callErr error
	if ok {
		from = min(from, len(story))
		to = len(story)
		if to > from {
			input = memoryInput(story[from:to])
			asked = true
			ok, callErr = e.writeMemory(j, input)
		}
	}
	e.locked(j, func() {
		if asked {
			e.called(g, jobspec.RoleStoryMemory, callErr)
		}
		if ok && to > from {
			if uerr := e.update(g, func(tx jobspec.Tx) error { return tx.SaveMemory(bg, g.id, input) }); uerr != nil {
				ok = false
			}
		}
		if ok {
			g.memCovered = max(g.memCovered, to)
		}
		e.setHealth(jobspec.RoleStoryMemory, ok)
		e.endJob(j, nil)
		e.report(jobspec.ActWriteAheadDone, observe.Fields{
			jobspec.FieldJob: j.id, jobspec.FieldOK: ok, jobspec.FieldLineSaved: true,
		})
	})
	return true
}

// afterFront chooses the tail of a Job or ends it (the model's AfterFront). Under the lock.
func (e *engine) afterFront(j *job) (ended, lineSaved bool) {
	switch {
	case j.narr && j.toggle:
		j.step = jobspec.StepOptions
	case j.wa && j.fail == nil:
		j.step = jobspec.StepWriteAhead
	default:
		saved, _ := e.endJob(j, nil)
		return true, saved
	}
	e.bump()
	return false, true
}

// endJob ends a live Job under its lock: one Update holds the last writes of its Step and its
// failure line (the model's FinishGame). When that Update fails, the writes are committed
// alone and the line is lost (R38). It answers whether the line is saved.
func (e *engine) endJob(j *job, write func(jobspec.Tx) error) (lineSaved bool, writeErr error) {
	g := j.g
	line := j.fail
	lineSaved = true
	if write != nil || line != nil {
		err := e.update(g, func(tx jobspec.Tx) error {
			if write != nil {
				if err := write(tx); err != nil {
					return err
				}
			}
			if line != nil {
				l := *line
				return tx.SetFailure(bg, g.id, &l)
			}
			return nil
		})
		if err != nil {
			if line == nil {
				writeErr = err
			} else {
				lineSaved = false
				if write != nil {
					writeErr = e.update(g, write)
				}
			}
		}
	}
	e.finish(j)
	return lineSaved, writeErr
}

// finish takes the Job off its Game, gives its Action back and moves its run.
func (e *engine) finish(j *job) {
	g := j.g
	j.ended = true
	j.memory = false
	g.remove(j)
	if j.fail != nil && j.fromBox && !j.saved {
		a := j.action
		g.givenBack = &a
	}
	if rn := j.run; rn != nil && g.run == rn {
		if j.fail != nil {
			g.run = nil
		} else if j.lastKind == jobspec.KindNarration || j.lastKind == jobspec.KindEvent {
			rn.cycles++
		}
	}
	e.bump()
}

// panicked ends a Job that panicked (R40): WriteFails Internal at Write, Panic elsewhere.
func (e *engine) panicked(j *job, p any) {
	e.locked(j, func() {
		if j.ended {
			return
		}
		j.fail = internalLine(p)
		step := j.step
		saved, _ := e.endJob(j, nil)
		if step == jobspec.StepWrite {
			e.report(jobspec.ActWriteFails, observe.Fields{
				jobspec.FieldJob: j.id, jobspec.FieldKind: string(jobspec.FailInternal), jobspec.FieldLineSaved: saved,
			})
			return
		}
		e.report(jobspec.ActPanic, observe.Fields{jobspec.FieldJob: j.id, jobspec.FieldLineSaved: saved})
	})
}
```

```go
// file: jobs/run.go
package jobs

import (
	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

// runStep is the accept of the next Job of a run, or its end (R23, R23a). It acts only while
// rn is the run that holds the Game and no Job is live, so a stopped run never acts (R23b).
func (e *engine) runStep(g *gameState, rn *run) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if e.closed.Load() || g.gone || g.run != rn || len(g.live) > 0 {
		return
	}
	defer func() {
		if p := recover(); p != nil && g.run == rn && len(g.live) == 0 {
			e.runFails(g, internalLine(p))
		}
	}()
	if rn.cycles >= rn.budget {
		g.run = nil
		e.bump()
		e.report(jobspec.ActRunRelease, gameF(g))
		return
	}
	story, err := e.store.Story(bg, g.id)
	if err != nil {
		e.runFails(g, missingFrom(err, jobspec.RecordStory))
		return
	}
	if len(story) == 0 {
		e.runFails(g, missingLine(jobspec.RecordStory, "the story holds no Message"))
		return
	}
	dock, err := e.store.Dock(bg, g.id)
	if err != nil {
		e.runFails(g, missingFrom(err, jobspec.RecordGame))
		return
	}
	settings, err := e.store.Settings(bg, g.id)
	if err != nil {
		e.runFails(g, missingFrom(err, jobspec.RecordSettings))
		return
	}
	if g.memCovered < 0 {
		g.memCovered = len(story)
	}
	n := len(story)
	var j *job
	switch last := story[n-1]; {
	case last.Kind == jobspec.KindInput || last.Kind == jobspec.KindImpersonate:
		j = e.makeJob(g, kindAct, jobspec.StepWrite)
		j.action = jobspec.Action{Kind: jobspec.Continue}
		j.wa = g.writeAheadDue(n+1, n)
	case len(dock.Offered) > 0:
		j = e.makeJob(g, kindAct, jobspec.StepWrite)
		j.action = jobspec.Action{Kind: jobspec.Typed, Text: dock.Offered[0]}
		j.inp = true
		j.wa = g.writeAheadDue(n+2, n)
	default:
		j = e.makeJob(g, kindImp, jobspec.StepWrite)
		j.action = jobspec.Action{Kind: jobspec.Impersonate}
		j.wa = g.writeAheadDue(n+1, n)
	}
	j.run = rn
	j.fire = true
	j.tgtKind = jobspec.KindNarration
	j.toggle = settings.OptionsAfterNarration
	g.add(j)
	e.bump()
	e.report(jobspec.ActRunNext, observe.Fields{
		jobspec.FieldGame: string(g.id), jobspec.FieldJob: j.id, jobspec.FieldWriteAhead: j.wa,
	})
	e.start(j)
}

// runFails ends the run whose accept cannot read a record, with that line (R23a).
func (e *engine) runFails(g *gameState, line *jobspec.FailureLine) {
	_ = e.update(g, func(tx jobspec.Tx) error { return tx.SetFailure(bg, g.id, line) })
	g.run = nil
	e.bump()
	e.report(jobspec.ActRunAcceptFails, gameF(g))
}
```

```go
// file: jobs/queries.go
package jobs

import (
	"context"
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/application/jobspec"
)

// Status is the status display of the Game (R7, R32, R32a, R33, R36).
func (e *engine) Status(ctx context.Context, game jobspec.GameID) jobspec.Status {
	ready := jobspec.Status{State: jobspec.StatusIdle, Label: jobspec.LabelReady}
	if game == "" {
		return ready
	}
	var st jobspec.Status
	var front, tail *job
	var rn *run
	if g := e.lookup(game); g != nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		front, tail, rn = g.front(), g.tail(), g.run
		st.Busy, st.SendHeld = g.busy(), g.sendHeld()
	}
	rec, err := e.store.Game(ctx, game)
	cur := front
	if cur == nil {
		cur = tail
	}
	if cur != nil {
		st.Step = cur.step
	}
	switch {
	case err != nil:
		st.State, st.Label = jobspec.StatusFailed, missingLine(jobspec.RecordGame, "").Text
	case rn != nil:
		st.State = jobspec.StatusAutoplay
		st.Label = fmt.Sprintf(jobspec.AutoplayLeadFormat, min(rn.cycles+1, rn.budget), rn.budget)
		if cur != nil {
			st.Label += " " + cur.label()
		}
	case front != nil:
		st.State, st.Label = jobspec.StatusThinking, front.label()
	case rec.Failure != nil:
		st.State, st.Label = jobspec.StatusFailed, rec.Failure.Text
	case tail != nil:
		st.State, st.Label = jobspec.StatusThinking, tail.label()
	default:
		st.State, st.Label = jobspec.StatusIdle, jobspec.LabelReady
	}
	return st
}

// Failure is the stored failure line of the Game (R34).
func (e *engine) Failure(ctx context.Context, game jobspec.GameID) (jobspec.FailureLine, bool) {
	if g := e.lookup(game); g != nil {
		g.mu.Lock()
		defer g.mu.Unlock()
	}
	rec, err := e.store.Game(ctx, game)
	if err != nil || rec.Failure == nil {
		return jobspec.FailureLine{}, false
	}
	return *rec.Failure, true
}

// Dock is the dock of the Game; its controls are disabled while the Game is busy (R19, R33a).
func (e *engine) Dock(ctx context.Context, game jobspec.GameID) jobspec.Dock {
	busy := false
	if g := e.lookup(game); g != nil {
		g.mu.Lock()
		defer g.mu.Unlock()
		busy = g.busy()
	}
	d, err := e.store.Dock(ctx, game)
	if err != nil {
		return jobspec.Dock{Disabled: busy}
	}
	d.Disabled = busy
	return d
}

// Pending is the typed Input of the pending row (R5).
func (e *engine) Pending(ctx context.Context, game jobspec.GameID) (string, bool) {
	g := e.lookup(game)
	if g == nil {
		return "", false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if j := g.front(); j != nil && j.kind == kindAct && j.inp && !j.saved {
		return j.action.Text, true
	}
	return "", false
}

// TakeGivenBack gives once the Action that the last Job of the Game did not save (R8, R28).
func (e *engine) TakeGivenBack(ctx context.Context, game jobspec.GameID) (jobspec.Action, bool) {
	g := e.lookup(game)
	if g == nil {
		return jobspec.Action{}, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.givenBack == nil {
		return jobspec.Action{}, false
	}
	a := *g.givenBack
	g.givenBack = nil
	return a, true
}

// Health is the health of each Role, for every Game (R39).
func (e *engine) Health(ctx context.Context) map[jobspec.Role]jobspec.Health {
	e.healthMu.Lock()
	defer e.healthMu.Unlock()
	out := make(map[jobspec.Role]jobspec.Health, len(e.health))
	for r, h := range e.health {
		out[r] = h
	}
	return out
}

// Revision is the current revision (R41).
func (e *engine) Revision() jobspec.Revision { return jobspec.Revision(e.rev.Load()) }

// Active is the active Game.
func (e *engine) Active(ctx context.Context) (jobspec.GameID, bool) {
	id, ok, err := e.store.Active(ctx)
	if err != nil {
		return "", false
	}
	return id, ok
}
```

## 7. Requirement trace

| Req | Design section | Function(s) | Forced/free |
|---|---|---|---|
| R1 | §2, §3 | `Send`, `Retry`, `Retrigger`, `draftStart`, `DraftUse`, `runStep` | forced |
| R2 | §3, §4 | `runJob`, `endJob`, `call` (Clock timeout), `kill` | free (timeout and cancel chosen) |
| R3 | §2 | `begin` + `gameState.mu`, `sendHeld` | free (locks chosen) |
| R4 | §3.1 | `stepWrite`, `memoryBefore`, `stepQuantify`, `stepEvent`, `stepOptions`, `stepWriteAhead`, `afterFront` | forced |
| R5 | §3.1 | `saveWrite` (one `SaveText`), `Pending` | forced |
| R5a | §2 | `Delete` (`len(story) < 2`) | forced |
| R6 | §2 | `Send` (blank Guide) | forced |
| R7 | §2, §5 | `job.label`, `Status` | forced |
| R8 | §3.1 | `stepWrite`, `failWrite`, `finish` (`givenBack`) | forced |
| R9 | §3.1 | `stepQuantify`, `readingLine`, `quantifyFailsLocked` | forced |
| R10 | §3.1 | `stepQuantify` (degraded path) | free (no Trigger on degraded) |
| R11 | §3.1 | `stepEvent` | forced |
| R12 | §3.1 | `holdsSend` (`fail != nil`), `afterFront` | forced |
| R13 | §3.2 | `stepWrite` (kindImp), `stepEvent` | forced (see the conflict in §9) |
| R14 | §3.3 | `Retry`, `stepWrite`, `stepEvent` (swipe) | forced |
| R15 | §3.3 | `failWrite`, `stepEvent` | forced |
| R16 | §3.3 | `Retry` (`fire` for the opening) | forced |
| R17 | §3.3 | `Retrigger`, `stepEvent`, `stepQuantify` (ev) | forced |
| R18 | §3.4 | `Send` (Options), `stepOptions` (`OptionsMissing`) | forced |
| R19 | §3, §4 | `stepOptions`, `Stop`, `Delete`, `SwitchSwipe`, `Dock` | forced |
| R19a | §4 | `stepOptions` (stamp check) | free (stamps) |
| R20 | §5 | `draftStart`, `stepDraft`, `memoryBefore` | forced |
| R20a | §4, §5 | `kill`, `memoryBefore` (per-chunk commits) | forced |
| R20b | §2, §5 | `draftStart`, `DraftShow`, `DraftUse` | forced |
| R21 | §5 | `DraftUse`, `stepQuantify` | forced (newest-Draft rule free) |
| R21a | §2 | `Delete` (Store `DeleteLast`), `Reset`, `lastIs` | forced |
| R22 | §5 | `busy`, `sendHeld` (run) | forced |
| R23 | §5 | `StartAutoplay`, `runStep` | forced |
| R23a | §5 | `finish` (run off on fail), `runFails` | forced |
| R23b | §4, §5 | `run` identity in `runStep` | free |
| R23c | §5 | `SwitchGame` (no kill), `Reset` / `RemoveGame` (`kill`) | forced |
| R23d | §5 | `Status` (autoplay label) | forced |
| R24 | §2, §3 | `holdsSend`, `afterFront` | forced |
| R25 | §2 | `busyRefusal`, `requestWords` | forced (unlisted words free) |
| R25a | §2 | `lastIs`, `noMessage` | forced |
| R26 | §2 | `sendHeld` vs `busy` per request, `RemoveGame` | forced |
| R27 | §4 | `Stop`, `kill` | forced |
| R27a | §4 | `Stop` → `stopFails` | forced |
| R28 | §3, §4 | `finish`, `kill`, `stepOptions`, `TakeGivenBack` | forced (page keeps the box) |
| R29 | §4 | `lockLive`, `kill`, `Reset` | free (dead flag + cancel) |
| R30 | §4 | Job holds `*gameState`; `Reset`, `RemoveGame` | forced |
| R31 | §2 | `begin`, `staleRefusal` | forced |
| R31a | §2 | `begin` (`NamesNothing`) | forced |
| R31b | §2 | `begin` | forced |
| R32 | §2 | `Status` | forced |
| R32a | §2 | `Status.Busy`, `Status.Step` | forced |
| R33 | §2 | `Status.SendHeld`, `Busy` | forced (UI is the page's) |
| R33a | §2 | `Dock.Disabled`, `job.label` (memory) | forced |
| R34 | §3.5 | `endJob`, `accept500`, `Failure` | forced |
| R35 | §2, §4 | `open`, `StartAutoplay`, `Stop`, `SwitchSwipe`, `Delete`, `Reset` | forced |
| R36 | §3.1 | `Status` (front before failure) | forced |
| R37 | §3 | `callLine`, `missingFrom`, `startStateLine`, `accept500` | free (design's words) |
| R38 | §3.5 | `endJob` (`lineSaved=false`) | forced |
| R39 | §3 | `setHealth`, `called`, `writeMemory`, `stepWriteAhead` | free (in-memory health) |
| R40 | §3.5 | `protect`, `panicked` | forced |
| R41 | §2 | `bump` (every commit and busy change) | free |
| R42 | §2 | `answer`, `refuse` | forced |
| R43 | §2, §4 | `lockLive` (no bump), refusals | forced |

## 8. Assumptions

1. **One engine lock plus one lock per Game.** All requests that name a Game are serialized by `actMu`. This is simpler and exact. The cost is that a slow `Store` call of one Game delays requests of other Games. Queries and Job steps do not take `actMu`.
2. **The toggle is read at accept.** This equals the model's reading when the front Steps end, because no Save can be accepted while Send is held.
3. **Write ahead is due** when at least 8 Messages, counted after the Job's save, are outside the story memory (`writeAheadAt`). A Swipe change makes its Message uncovered again, so "the writer sees the Draft" (R21). The spec leaves "due" open. A threshold keeps `writeAhead = false` in short runs, which is valid in both `WaChoices` configurations.
4. **The history cut**: a narrator or Draft call reads the newest 24 Messages. When older Messages are not covered, the cut writes them first, in chunks of 8, each chunk committed by its own Update. A chunk that fails twice degrades the Story memory Role, and the Job goes on without the cut. Story memory is not model state, so these extra Updates are not model actions.
5. **`memCovered` lives in memory.** It is initialized to the story length the first time the engine sees a Game, which assumes that the earlier memory is complete. After a restart, the next cut or write ahead may therefore be late.
6. **Prompts are passed by reference.** `Message` has no text, and the event record is not readable from the Store. So `Call.Input` holds the Action text, the Message IDs, or the `Fired` text when this Job's Trigger produced it. The Model adapter builds the prompt (spec §7).
7. **A degraded Quantifier saves no reading and asks no Trigger.** "The prior Character set" stays, and the model allows `fires = false` with `degraded`.
8. **A failed Trigger call fires nothing** and degrades the Trigger Role. The Job goes on.
9. **An Options answer with no option is a failure** (an empty answer). This keeps "the dock offers Options" equal to the model's `dockSet ≠ 0`. Without it, the run's choice of the next Job could diverge from the model.
10. **Only the newest, unused Draft of the last request can be used.** This mirrors the model's chat state `draft`. Using an older Draft answers 400 with a line of my words.
11. **Retry, Retrigger, Draft and Start-run reuse `Accept500`** when a read at accept fails. It is the only model action that writes the missing-data line without a Job, and its precondition (`~SendHeld`) holds.
12. **A failed Store commit of a Draft use** reports `UseAcceptFails` with kind Internal and the save-failed text. The model allows only Room, Missing and Internal.
13. **An Edit may target any Message**: R25a does not list Edit. An Edit clears no line (R35).
14. **Health lives in memory** and starts Healthy. Call records go to the Store for the banner's Details.
15. **The call timeout is 3 minutes**, measured on the Clock.
16. **A Stop of an idle Game whose dock cannot be read** still clears the line and reports `Stop`. The model has `StopFails` only for a busy Game.
17. **I took no design from another chat product.** The "Swipe" vocabulary is the spec's. The stamp rule is the model's.

## 9. Questions for the owner

1. **R13 and R23a against R9 and the model.** R13 says "A failed Impersonate Job stores nothing and gives its Action back", and R23a repeats it. The model and R9 keep the Input of an Impersonate whose Quantify step fails after the save, and do not give the Action back. *Why it matters:* this decides what the story holds after a contradiction. *Default:* follow the model; "stores nothing" applies only to failures before the save.
2. **R20: a Draft request whose start state cannot be read.** The spec asks for 500, the line, and no request in the chat. The model has no action for it. *Default:* report `Accept500`, as I did. Please confirm that the trace checker accepts it for non-Send requests, or add a model action.
3. **R27: the answer of a Stop is "reset".** `Reply` has no success body. *Default:* the transport writes "reset" for a Stop with a nil `Refusal`.
4. **R18: "A story with no text answers 400".** Every story holds its opening (R5a), so this can arise only from a defective Store. *Default:* 400 when `Story` is empty. Was "no text" meant to cover "only the opening"?
5. **The missing-key line "naming the Connection".** `CallError` carries no connection name. *Default:* a generic "Narrator connection" line. Should `CallError` carry the Connection?
6. **When is a write ahead due?** The spec never says. *Default:* the threshold of Assumption 3. A scenario that expects a write ahead after every Job would need `writeAheadAt = 1`.
7. **`SaveGameSettings` in the model lacks `PageReq`.** The engine refuses a stale page, which the model allows as `StaleRefused`. *Default:* keep R31 for Save as well.
8. **Should Role health persist across server processes** (R39 "covers every Game")? *Default:* in memory, rebuilt by the next calls.
9. **A narrator-call save failure in the Event step.** The model degrades the Narrator for any `EventFails`, including a failed save. *Default:* follow the model, as the code does. A Store error then marks the Narrator Degraded, which the banner reports. Should a save failure leave the Narrator Healthy?
