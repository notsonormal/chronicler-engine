# Reading of designs A, B and C (Job and busy state)

I read the task and the three answers only. I ran nothing. Where I say "known" I saw it in the code. Where I say "inferred" I reasoned from the code. Names: A = `jobengine`, B = `jobs`, C = `jobbusy`.

Important first fact about C: its answer holds three versions of the code in one file (a first draft, a "corrected" `job.go`, and a "Final consolidated code" block). The final block is not complete (see section 3). I judge the final block and use the drafts only when I say so.

---

## 1. The core idea of each design

**A.** One engine mutex `e.mu` guards everything: the active-Game lookup, each Game's `gameRuntime` (map of live Jobs, `run` pointer, `narrSeq`, `dockSeq`, `givenBack`) and every Observer report. Accept, refuse and commit happen inside `e.locked(...)`, so two requests cannot both see an idle Game. Busy state is derived: `holdsSendLocked(j)` looks at the Job's `step`, `fail` and `kind`; there is no separate "front" and "tail" list. A Job is one goroutine. Each step does its Store reads and model call without the lock, then takes the lock, calls `checkLiveLocked`, commits with `Store.Update` and reports. Stop, reset and delete set `state = jobDead`, cancel the Job's context and remove it from `live`. A dead Job reports `LateAnswer` once and writes nothing. A run is a pointer; `runNext` acts only if `gr.run == r`. Failure line, dock and pending row are read from the Store or from live Jobs, not mirrored.

**B.** Two lock levels: `actMu` (every request that names a Game takes it first) and one `gameState.mu` per Game; the lock order is `actMu → gameState.mu → leaf`. A request runs `begin → busy check → last-Message check → own checks → prepare (reads) → open (one Update that clears the failure line plus the request's own writes) → report → start goroutine`. The busy state is `live []*job` plus `run`; `holdsSend(j)` is the model's predicate on `step`, `kind`, `fail`. Each Job step has three phases: calls without lock (model call bounded by a Clock timeout), `lockLive` (closed, or dead → report `LateAnswer` once), then commit and report under the lock. The Job's failure line is written in the same Update as its last write (`endJob`). Stop, reset and delete call `kill(g)`: mark Jobs `dead`, cancel, drop `live` and `run`. Reset also replaces the `gameState`. Stale Options answers use `narrSeq/dockSeq` stamps. A run is an object whose identity is checked in `runStep`.

**C.** Three locks: `activeMu`, a map lock `gmu`, and one `gameHub.mu` per Game. Each hub mirrors state in memory: `front`, `tails`, `gone` (set of ended Job IDs), `run`, `pendingText`, `givenBack`, `dock`, `failure`, `story`, `narrSeq`. A Job is a goroutine running a step machine (`stepOnce`), calling the model without the lock and committing under `h.mu`. Late answers: Stop, reset and delete put each Job's ID in `h.gone` and call `j.cancelStep()`; at each commit `goneUnderLock` reports `LateAnswer` and ends the step. A run is a loop goroutine (`startLoop`) that polls the hub and runs each Job inline. The shape is sound on paper, but the final code does not implement it consistently (see 3 and 4).

---

## 2. Where they differ

Verdict key: **simplest / least error-prone** is marked in bold.

| Design choice | A | B | C | Verdict |
|---|---|---|---|---|
| Lock shape | One global mutex for everything, including Store calls in `Status`, `Dock`, `Failure`, `Active`. | `actMu` + per-Game mutex + three leaf locks (`mapMu`, `healthMu`, `closeMu`). Store calls happen under `actMu` and the Game lock. | `activeMu` + `gmu` + per-hub mutex. `withGame(id, true, ...)` holds `activeMu` for the whole request. | **A** is simplest to reason about. **B** documents its order and has no cycle I can see. C is the only one that deadlocks (`Reset` takes `activeMu` again inside `withGame(...,true)`). A's cost: any slow Store call blocks every Game. B and C have the same cost for requests, since `actMu`/`activeMu` span the Store calls. |
| Where Job state lives | `job` struct with `state` (live/done/dead) in `gameRuntime.live`. | `job` struct with `dead`, `ended` flags in `gameState.live`. Job holds a pointer to its `gameState`. | `jobState` in `h.front` / `h.tails`; `gone` map by ID. `tails` is never filled after the accept (see 4). | **B**: the Job holds its Game pointer, so a reset cannot mix up Games. A is close. C has a redundant second place (`gone`) that can leak. |
| How the Store is used per step | Reads without lock, then one `Update` under lock. Failure line is a separate `SetFailure` Update (`trySetFailureLocked`). | Reads on `bg`; one `Update` per step; failure line goes in the same Update as the last write (`endJob`). | One `Update` per step; failure line separate (`endJobUnderLock`). Failure line, dock, story, pending also mirrored in memory. | **B**: one Update for last write + line matches the model's `FinishGame` and avoids a half state. **A** keeps no mirror, which is also good. C's mirrors are the main source of its bugs. |
| How Send frees early | Derived: `holdsSendLocked` reads `step`. No move between lists. | Derived: `holdsSend(j)` reads `step`, `kind`, `fail`. | Explicit `front`/`tails`, but the Job is put in `front` at accept and only removed at its end; `status()` tests `h.front != nil`. | **A** and **B** (derived). C is wrong in `status()`. |
| How a tail runs | Same goroutine continues to `Options` / `WriteAhead` steps. | Same. `afterFront` picks the tail. | Same goroutine. `afterFront`/`tailOptionsDue` pick it, but `toggleForTail` is never set (see 4). | **B**: `afterFront` is 15 lines and matches the model. |
| How Autoplay holds the Game | `gr.run` pointer; `busy`/`sendHeld` true while it is set. `runNext` runs under lock, started by `finishJobLocked`. `producedCycle` counts a cycle. | `g.run` object; `runStep` is called by the Job's goroutine at its end; identity checked; cycle counted from `lastKind`. | One loop goroutine per run polling every `waitTick = 1` (one nanosecond) through `Clock.After`. `cycles++` on any successful run Job. | **B** and **A** (no polling). C polls and can spin. |
| Draft Job | `kindDraft`, Write step only, finishes in `commitWriteOK`. Request added before the Job. Start state read before the chat is written. | `kindDraft`, `stepDraft`, with the pre-call memory cut. Same accept order. | `jkDraft`, finishes in `afterSave`. `DraftShow` and `DraftUse` both build a `newUseJob` Job (see 4). | **A** and **B** about equal. C wrong for Show/Use. |
| Revision counting | `e.rev` plain int under the global lock; bump at accept, first step, each step, end. | Atomic; bump after every committed Update and every busy change. | Atomic; `nextRev()` at selected points. | **A**: one lock, reply reads the same value. B can bump twice per step (allowed by R41). |
| Observer call | Under the global lock, same critical section as the commit. | Under actMu/game lock, after the commit. | Under hub lock, after the commit. | Same in all. All three risk a blocking or re-entrant Observer; none documents it. |
| Error handling | Many helper mappers (`mapRecordReadFailure`, `mapWriteStoreError`, ...). Accept-time Store errors mostly handled. Stop ignores the Update error (`_ =`). | Few line builders (`missingFrom`, `callLine`, `saveLine`). Store errors at accept → `accept500`. Panic → `protect`. | `lineFor` is a single builder, good. But errors are dropped in several places (`recordCall` result, `_ = lsaved`, `h.clearFailure()` is an empty function). | **B**: smallest set of helpers. |
| Goroutine lifetime and Close | `wg`; `Close` sets `closing`, kills Jobs, waits. `go e.runJob` / `go e.runNext` have no closed check, so a `Send` racing `Close` can call `wg.Add` after `wg.Wait`. | `spawn` takes `closeMu.RLock` and checks `closed` before `wg.Add`; Jobs have contexts under `root`. | `wg` + `closed` channel; `startLoop` and the Job goroutine call `wg.Add` without a closed check. `Close` is not safe against two callers. | **B**. |
| Model call timeout | None; relies on the Model to return `CallTimedOut` (A assumption 9). | `call()` bounds each call with `Clock.After(3 min)`. | None. | **B**. The Clock comment in the task says a design takes every wait from the Clock, so an engine timeout is expected (inferred). |
| Late-answer guard | `checkLiveLocked` at every commit. Records a call and moves health only after this check. | `lockLive` at every commit. Same. Store writes use a background context, so Stop cannot abort a write after the check. | `goneUnderLock` at commit, but `recordCall` runs before it, so a late answer still records a call and can move health. Between steps a Stop does not cancel the next call (see 3). | **B** and **A**. C breaks R29. |
| Pending row / given-back | Pending derived from the live Job; `giveBackLocked` from Job record. | `givenBack` set in `kill` and `finish`; Pending read from the Job. | `pendingText` mirror, never set in the final code; `givenBack` set in `stopUnderLock`. | **A** (derived, nothing to forget). |
| Accept code reuse | Every request repeats resolve/busy/last/read/update. `Retry`, `Retrigger`, `Rewrite`, `AnotherDraft`, `DraftShow`, `DraftUse` are 70–150 lines each. | `begin`, `prepare`, `open`, `lastIs`, `draftStart` shared; handlers are short. | `lastMessageRequest` and `storyWriteRequest` shared (good idea). | **B**; C's idea is as good but not finished. |
| Extra behaviour not in the spec | `usable := qerr == nil && reading.Room != ""` (own definition of "unusable"). | History cut with constants 24 / 8 / 8, `memCovered`, prompt strings in `job.input()` ("retry <id>"). | `maxSwipes = 5`; refuses `/options` on a story with only the opening. | **A** adds least. B adds most, and the spec puts the cut out of scope (§7). |

---

## 3. Code quality

### A (`jobengine`: engine.go, failures.go, requests.go, autoplay.go, job.go)
- **Package shape.** Sensible split by role. One file `requests.go` is about 1400 lines. Names follow the spec (`gameRuntime`, `narrSeq`, `dockSeq`, `givenBack`, `runNext`, `RunRelease`).
- **Function size.** Large: `DraftUse` (about 150 lines), `commitOptionsResult` (about 140), `Status` (about 150), `commitWriteOK` (about 110). The `quantOutcome` struct has 17 fields. `Stop`, `Reset`, `RemoveGame` each repeat the same kill loop (3 copies of "set dead, cancel, delete from live, clear run").
- **Comments.** Almost none. Not a single doc comment on request methods.
- **Dead code.** `anyLiveJobLocked` looks unused; `lateReported` and `lineSaved` fields are set in several places. No placeholder code.
- **Concurrency.** Store calls under the global lock in `Status`, `Dock`, `Failure`, `Active`, so queries wait for any Update. `Update` runs with `j.ctx` under the lock; safe only because liveness is checked just before. `Stop` ignores the Update error and answers success after Jobs are killed. `wg.Add` vs `Close` race on `Send`. No unbounded channels. No lock held across a model call (checked).

### B (`jobs`: engine.go, lines.go, requests.go, games.go, steps.go, run.go, queries.go)
- **Package shape.** Best split. The package comment states the lock order. Names follow the spec (`gameState`, `holdsSend`, `afterFront`, `endJob`, `kill`, `lockLive`).
- **Function size.** Mostly under 60 lines. `stepOptions` (about 70) and `DraftUse` (about 90) are the largest.
- **Comments.** Good: each function cites its R-number and says why.
- **Dead or odd code.** `job.input()` builds prompt text inside the engine ("/impersonate ...", "retry <id>", "event of <id>"); the spec says prompts are the Model's. The history cut (`memoryBefore`, `clampMemory`, `memCovered`) is extra and its constants are invented. `bg` is a package-level background context.
- **Concurrency.** `actMu` is held across Store calls of one Game, so a slow Store blocks every other Game's requests (B says so in assumption 1). `call()` starts a timer goroutine that exits on `done`; no leak. No lock across a model call. `Store.Story(bg)` reads in steps are not cancellable by `Close`. Six mutexes in total is more than needed.

### C (`jobbusy`: engine.go, job.go, hub.go, lines.go)
- **Package shape.** Reasonable file idea, but the answer shows placeholder files (`job_fields.go`, `jobstate_fields.go`) that it then says to delete, a `Delete` that returns `.dummy()` in the first draft, a `sortHooks()` function "to keep imports honest", `reportNothing()`, an empty `clearFailure()`, and `draftNotFoundTail` with two identical branches.
- **The answer is not one coherent program.** Three versions of the code are present; the prose says "Given the sheer number of small consistency fixes, the final code I hand in is the consolidated version". The final block still has these problems (known by reading):
  - `startJob` is called in `sendAccepted` and `lastMessageRequest` but is not defined in the final block (only `startJobUnderLock` exists in the first draft).
  - `hub.go` uses `sync.Mutex` and has no `sync` import; `lines.go` uses `context`, `errors`, `strconv`, `atomic` and the answer admits the imports are missing.
  - `jobspec.Message` has no `Text` field (see the task's `Message` type), but the final code uses `j.retryOf.Text`, `lm.Text`. `re.Detail()` is called on `ReadError`, which has no such method.
  - `jobCounter` / `newJobID` are declared twice.
- **Concurrency risks.**
  - **Deadlock:** `Reset` runs inside `withGame(id, true, ...)`, which already holds `activeMu`, then calls `e.activeMu.Lock()` again. A plain `sync.Mutex` blocks forever.
  - **Nil call:** `stopUnderLock` calls `j.cancelStep()` with no nil check. `cancelStep` is nil whenever no step call is in flight, so a Stop between steps panics. It is also read without `cancelMu`.
  - **Missed cancellation:** Stop only calls `cancelStep`, never `j.cancel`. A Job between two steps keeps running its next step's Store reads and model call.
  - **Polling:** the run loop waits with `waitTick = 1` (one nanosecond), so it spins on a real Clock and may never be durably blocked under `synctest`.
  - `gone` entries are removed only when the Job reaches a check; a Job that never reaches one leaks its entry.

---

## 4. Spec fidelity by reading

Only things I can see in the code. Tests will show more.

### A
- **R37 / timeout line.** No call timeout. The engine never produces `LineTimeout` by itself (assumption 9). Task's Clock comment says waits come from the Clock.
- **R4, R20, R20a, R27 table (memory writer before a call).** Not implemented (assumption 4). The spec puts the cut out of scope (§7), so this is a small miss.
- **R14 / R17.** Narrator input for Retry and event Retry is empty (`narratorInput` returns "" for non-Act kinds). The Model gets no target. Raised by A itself (assumption 8).
- **R10.** "Unusable" is defined as `reading.Room == ""` (`runQuantify`). The spec says "unusable text"; the Room test is A's own rule and could degrade a good reading (inferred; I do not know the `Reading` type).
- **R27.** `Stop` kills Jobs first, then `_ = Store.Update(...)` for the failure line and dock; if that fails the player sees success but the line stays.
- **R29/R30 after reset.** `Reset` deletes the old runtime map entry; late Jobs still hold their `job.game` and are dead, so safe. No visible gap.
- **R25/R26, settings save.** Name check before the busy check (follows R25; R26 text says the opposite, see gap 19).
- No other misses seen. Revision at "Job reaches its first Step" is bumped (`started`).

### B
- **R6 / glossary "an empty Action is a Continue".** `Send` answers 400 for a blank typed Action (`e.invalid(r, "The Action is empty.")`). §7 puts the text check out of scope, so this is allowed but differs from A.
- **R20, §7.** Implements the history cut with invented constants and in-memory `memCovered`. It is out of scope; after a restart `memCovered` restarts at the story length (assumption 5), so write-ahead "due" is wrong after restart (B admits this).
- **Prompts in the engine.** `job.input()` builds strings. Out of scope in §7 ("the writing of the prompts"); a test that checks `Call.Input` could fail either way.
- **R21.** Only the newest, unused Draft can be used (assumption 10). R20b does not say this. A request to use an older Draft of the last request answers 400 here.
- **R39.** Health is in memory only. A restart resets it; R39 says health covers every Game (see gap 16).
- **R41.** Bumps after every Update; allowed.
- No visible deadlock or missing function. B is the only design that checks `NamesNoGame` and `NamesNothing` separately in `begin` and returns `NoActiveGame` before the stale test, which matches R31b.

### C
- **R21 / R20b.** `DraftUse` never calls `tx.DraftUse`. `saveWrite` for `jkUse` returns nil, so no Swipe is made and the Draft is not marked used. `DraftShow` also builds a Use Job through `newUseJob(... show)`, so "show" would start a Job.
- **R4, R12, R19.** `toggleForTail` is declared and read in `tailOptionsDue` but never set. The Options tail after a Narration never runs. The toggle is also never loaded from the Store (`h.toggle` is set only in `SaveGameSettings`).
- **R24, R32, R36.** `status()` tests `h.front != nil` and answers `SendHeld: true`. The Job stays in `front` through its tail, and `tails` is never filled after the accept (`commitJob` runs once at accept). So during a clean tail the status shows Send held. Also, a run Job has `kind = jkRunJob` so `narrSwipeSource()` is false and `callInput()` returns "" (the first Option text is never sent to the narrator).
- **R5a.** `Delete` refuses when `len(h.story) <= 1`, but `h.story` is filled only by `refreshStory` after a Delete or swipe switch. On a normal Game it is empty, so the first Delete is always refused as "opening Narration cannot be deleted".
- **R23, `storyLast()`.** The run picks its next Job from `h.story`, which is not updated when Jobs save text. The run decision is wrong after the first Job.
- **R25a.** `Edit` passes `message` as `last`, so an Edit of any earlier Message answers "last Message changed". R25a does not list Edit.
- **R29.** In `stepWrite` and the other steps, `e.recordCall(...)` runs before the `ctx.Err()` / `goneUnderLock` check. A late answer of a stopped Job records a call and can move a Role's health (health comes from `NewestCalls`).
- **R27.** `Stop` does not clear the failure line in the Store (it only clears the mirror). Likewise `clearFailure()` is empty, so R35 ("a new accept clears the line") never reaches the Store. R34: `Failure()` reads the mirror, not the Store.
- **R27a.** `Stop` reads the dock even when idle, so an idle Game with an unreadable dock refuses Stop.
- **R14.** `maxSwipes = 5` is invented and refuses a Retry with 400 (gap 15).
- **R18.** `/options` is refused for a story with only the opening (`len(story) <= 1`): a fresh Game cannot offer Options (gap 4).
- **R37 / timeout.** No timeout.
- **Reset deadlock** (section 3) means R21a/R29/R30 on Reset cannot work.

---

## 5. Merged gap list

Each row: the point, the R-numbers, what each design chose, and whether the spec answers it. Rows 1–18 were raised by a design. Row 19 I found myself.

| # | Point | R | A | B | C | Spec answers? |
|---|---|---|---|---|---|---|
| 1 | A failed Impersonate Job: "stores nothing" (R13, R23a) or keeps the Input when the Quantifier fails after the save (R9 and the model)? | R9, R13, R23a | Keeps text after save (Job description), not raised | Raised; follows the model: "stores nothing" only before the save | Keeps text, not raised | **No.** The spec contradicts itself (R13 line 180 and line 249 vs R9 line 161). |
| 2 | When is a write ahead "due"? | R4, R13, R17, R21, R23 | Always for model-allowed Jobs (Q9, A5) | Threshold: 8 Messages outside memory (Q6, A3) | Always except `/options` and Draft (A3) | **No.** No rule port, the model leaves `wa` free. |
| 3 | When must the history be cut (pre-call memory writer)? | R4, R20, R20a, R27 table | Skipped (Q1) | Invented window 24, chunk 8 (A4) | Skipped (A4) | **No.** §7 puts the cut out of scope but R20, R27 table name it. |
| 4 | What is "a story with no text" for `/options`? Message has no text field. | R18 | `len(story)==0` (Q6) | `len(story)==0` (Q4) | `len(story)<=1`, only the opening (Q1) | **No.** R5a says the opening exists always, so the case cannot arise except by a broken Store. |
| 5 | Where does the Connection name for the missing-key line come from? `CallError` has no connection. | R37 table | Generic "Narrator connection" (Q2) | Same (Q5) | Not raised | **No.** Table line 383 says "naming the Connection" but the port gives none. |
| 6 | How is "no Options Agent" told from other Options failures, and is an empty set a failure? | R18, R19 | Any error is failure; empty set with no error = empty success (Q3, A17) | Empty answer = failure (A9) | Empty = failure; uses `CallMissingKey` for the text | **No.** `CallMissingKey` exists (line 2284) but is described for a connection without a key. |
| 7 | What goes into `Call.Input` for Retry, Retrigger and event calls? Message has no text. | R4, R14, R17 | Empty (Q4, A8) | Id strings and pseudo prompts (A6) | Uses `Message.Text`, which does not exist | **No.** §7 says prompts are out of scope; `Call` has only `Game` and `Input`. |
| 8 | Who enforces the model-call timeout and how long is it? | R37 | Nobody (Q5, A9) | Engine, 3 min on the Clock (A15) | Not raised | **Partly.** The Clock comment (line 2309) implies the engine times out; no duration is given. |
| 9 | What does an accepted Stop return? `Reply` has no body for "reset". | R27 | Transport writes "reset" (Q7, A12) | Same (Q3) | Not raised | **No.** R27 gives the body; the `Reply` type cannot carry it. |
| 10 | A Rewrite or Draft accept whose start state is unreadable: 500, line, no chat request. The model has no action for it. | R20, R37 | Reuses `Accept500`-style reply | Raised; reuses `Accept500` (Q2, A11) | Reuses accept failure | **Behaviour: yes** (R20 line 217). **Model: no action.** |
| 11 | A failed Trigger call: no fire, Role Degraded, Job goes on? | R10, R39 | Yes (A16) | Yes (A8) | Yes (A5, Q2) | **Partly.** R39 says the Trigger Role is Degraded; it does not say the Job continues. All three chose the same. |
| 12 | Kind of a `SaveReading` storage error that is not a contradiction. | R9, R40 | `mapQuantifyStoreError` | Not raised | Internal/Panic (A7, Q3) | **No.** |
| 13 | Does a failed save in the Event step degrade the Narrator, as the model has it? | R11, R39 | Not raised | Raised; follows model (Q9) | Not raised | **No.** |
| 14 | Autoplay label between two Jobs: which cycle number? | R23d | Clamped `min(cycles+1, budget)` | Not raised | Raised; same clamp (A8, Q4) | **No.** R23d says "labels of R7" only. |
| 15 | Is there a maximum number of Swipes? | R14 | Not raised | Not raised | Invented `maxSwipes = 5` (A, Q5) | **No.** Spec is silent. |
| 16 | Does role health persist across processes? | R39 | In memory | In memory (Q8, A14) | From Store `NewestCalls` (persists) | **No.** R41 only says the revision restarts. |
| 17 | May an older unused Draft of the last request be used? | R20b, R21 | Not raised | Only the newest (A10) | Any Draft (`findDraft`) | **No.** R20b lists the refusals; this case is not among them. |
| 18 | Stop on an idle Game whose dock cannot be read. | R27, R27a | Proceeds (dock read only when busy) | Proceeds (A16) | Refuses with 500 | **Partly.** R27a speaks of a Job that goes on; idle is not stated. |
| 19 | (Found by me, not raised) Settings save while a run holds the Game: name check first (R25 line 271) or busy refusal "before its preset checks" (R26 line 299)? | R25, R26 | Name check first | Name check first | Busy first | **No.** R25 and R26 contradict each other. |

### Appendix: raised points that the spec already answers

| Point | Designs | Answer in the spec |
|---|---|---|
| Is a blank typed Action a Continue or a 400? | A converts to Continue; B and C answer 400 | Glossary line 75: "An empty Action is a Continue". §7: the text check of the Action is out of scope. |
| Draft Show while a clean tail runs | A (Q8), A14 refuse during tails | R25 gives words for show; R26 omits it; the task's `Engine` comment says "accepted when idle", and idle excludes tails. |
| Can an Edit target any Message? | B (A13); C refuses a non-last Edit | R25a lists the requests on the last Message; Edit is not in the list. |
| Toggle read at accept or at the end of the front steps | B (A2) | R26 line 299: the Job reads the settings it started with. |
| Stale page after a switch, create or reset the page sent | A (A11) | R31 last sentences: the page becomes stale until its next load; the engine only checks the header. |
| Stale check for `SaveGameSettings` (model lacks PageReq) | B (Q7) | R31: every Game-bound request carries the Game. |
| Where the given-back Action goes and what happens with typed text | A (A10) | R28: the page keeps the box; the engine gives the Action back. |
| How many times to raise the revision | A (A15) | R41 lists the changes; no exact count is needed. |
| Locking design (one lock or many) | B (A1) | §7: "the order of mutual exclusion in the engine" is out of scope. |
| Run Continue after an Impersonate Input | A (A13) | R13: an Impersonate Job "writes an Input"; R23 line 239: Continue when the last Message is an Input. |
| Slash commands arrive as Action kinds | C (A1) | `ActionKind` in the task's interface (lines 1549–1556). |
| Degraded Quantifier saves no reading | B (A7), C (A6) | R10: "gives the prior Character set". |

---

## 6. Ranking

1. **B** — the best base. Short shared accept path (`begin`/`prepare`/`open`), per-Game locks with a written lock order, a Clock timeout, one Update for last write plus failure line, safe `spawn`/`Close`, derived `holdsSend`, per-Job Game pointer. Weaknesses: `actMu` spans Store calls, extra out-of-scope history cut and prompt strings, six mutexes, in-memory health.
2. **A** — complete and easy to reason about (one lock, nothing mirrored, Pending and Send derived). Weak on size and repetition, no timeout, no comments, kill loop copied three times, `Stop` ignores an Update error, `wg.Add` vs `Close` race.
3. **C** — not a working design as delivered: three code versions, missing `startJob`, a deadlock in `Reset`, a nil call in `stopUnderLock`, an Options tail that never runs, `tails` that is never used, no `DraftUse` call, no Store failure clear, late answers that still record calls. The ideas (shared last-Message accept, `lineFor`) are fine.

**Parts of the losers worth taking into a target design**
- From **A**: one lock for requests and Job commits as the starting point; no mirrored state (failure line, dock, pending row read from the Store or the live Job); `Pending` from the live Job; the run as a pointer with `producedCycle` counting; blank typed Action treated as Continue (glossary line 75).
- From **C**: `lastMessageRequest` / `storyWriteRequest` as the one shape for "act on the last Message" (B's `draftStart` does half of it); `Health` read from `Store.NewestCalls` so health survives restart; a single `lineFor` builder for failure lines; a per-step cancel hook (but cancel the Job context too).
- From **B** (to keep): `begin/prepare/open`, `lockLive`, `endJob` with the line in the same Update, `kill` with the given-back Action, stamp rule for Options, `spawn` with the close check, Clock timeout. Drop the history cut and the prompt strings until the spec brings them in scope.
