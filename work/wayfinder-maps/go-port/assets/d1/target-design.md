# Target design of the Job and the busy state

Port plan section 3.2, step 8. This design comes from the three judged designs (`judging/README.md`), the blind reading (`judging/reading-blind.md`) and the Rust answers to the gaps (`gap-scout.md`, `gap-scout-2.md`). The letters A, B and C are those of the reading: A is DeepSeek, B is Opus, C is GLM.

It replaces section 7 of the Go repo's `docs/design.md` in slice S1, without this paragraph and without the letters.

## 1. The base

S1 starts from the code of design B (package `jobs`), and changes it as this document says. It does not start from the slice 1 packages `busy` and `job`, and it does not start from design A.

- B is first in the reading. Its accept path is the shortest, its functions are small, and each function cites its requirement.
- B is 2,209 lines. A is 3,221 lines with the same behaviour, because each request repeats the whole accept.
- B fails three scenarios. All three answer 500 at the accept where the spec wants a Job that ends with the missing-data line (R9, R18). The fix is local: those reads move from `prepare` into the first step.
- A passes all 137 scenarios. Its best parts move into B (section 3).

## 2. The contract stays

`internal/application/jobspec` stays the contract of the engine. The HTTP adapter and the test suite import it, never the implementation. The package `jobsuite`, with `rapid` sequences and trace validation by TLC, becomes the permanent test suite of the engine. Each test of a scenario keeps its `SCENARIO` tag.

Two changes to the contract:

- **`Call` carries what the call is about, not a text.** Today `Call` is a Game and an opaque `Input` string, and B builds prompt text such as `"retry <id>"` inside the engine. The new `Call` names the Game, the Message or Action it acts on, and the settings that the Job started with. The text of a prompt is never built in the engine (spec section 7).
- **A story-memory port.** The engine asks it two questions: is a write ahead due after this step, and must the history be cut before this call. Rust decides both from the cut of the next call (`gap-scout-2.md`, rows 2 and 3). B's own cut with its invented constants goes.

## 3. The shape

**One engine lock.** One mutex guards all engine state of all Games. This is A's choice. B has an "active" lock, a lock per Game and three small locks, and its "active" lock spans the Store calls anyway, so its extra locks buy nothing.

- A model call never runs under the lock.
- The reads of a step run without the lock.
- The commit of a step runs under the lock: check that the Job is live, `Store.Update`, report to the observer, bump the revision. These four are one atomic act, so a late answer cannot write and no other request can see a half state.
- Cost: a slow disk blocks every Game for the time of one write. Chronicler has one player and one SQLite writer, so this costs nothing that the database does not cost already.

**What lives in memory.** For each Game: the live Jobs, the Autoplay run, the two stamps of the Options (`narrSeq`, `dockSeq`) and the Action given back. Nothing else. The failure line, the dock and the story are read from the Store. The pending row is read from the live Job. Whether Send is held is computed from the step of each live Job (`holdsSend`). C kept copies of these in memory, and each copy was a bug.

**The accept.** Every request takes the same path, from B: `begin` (resolve the Game, refuse a stale Game or a busy Game, in the order of R25), the request's own checks, `prepare` (the reads, and the snapshot of the Game settings), `open` (one `Update` that clears the failure line when the Job starts a generation and writes what the request writes), report, then `spawn`. The requests that act on the last Message share one helper, from C's `lastMessageRequest`.

**The Job.** One goroutine runs one Job, step by step.

1. The call runs without the lock.
2. `lockLive` takes the lock. If the Job is dead, it reports `LateAnswer` once and stops.
3. The step commits and reports under the lock.

The last write of a Job and its failure line go in one `Update` (B's `endJob`). Each step runs inside a panic guard that writes the internal-error line, in the tail too (R40, failure_display 27). A Job keeps the settings it started with for every step (options 31).

**One `kill`.** Stop, Reset and the removal of a Game call one function. It marks the Jobs of the Game dead, cancels their context, drops the run, and keeps the Action to give back. A copies this loop three times.

**Autoplay.** A run is an object on its Game. When a Job of the run ends, its goroutine starts the next Job under the lock, if the run is still the Game's run. Nothing polls. C polled every nanosecond.

**The revision** is a plain counter under the engine lock. It moves after each commit and after each change of the busy state. The screen rule stays: a writer makes its change visible, then bumps.

**Role health** is read from the stored calls, the newest one of each Role, so it survives a restart (C's choice, and Rust's: `gap-scout-2.md` row 16). A call is stored only after `lockLive`, so a late answer moves no health (R29).

**The observer** is called under the lock, after the commit. The `observe` package states that an observer must not block and must not call the engine.

**Close.** `spawn` checks under the lock that the engine is not closed before it adds to the wait group (B). A starts goroutines that can race `Close`.

## 4. What the engine does not do

- **No timeout.** The adapter of the model applies the timeout of the Connection, 180 s by default, and answers `CallTimedOut`, as Rust does (`gap-scout-2.md` row 8). B's 3-minute timer in the engine goes.
- **No prompt text, no history cut, no Swipe limit.** A port answers each one (section 2).
- **No body of the Stop answer.** The HTTP adapter writes `reset` (R27, `gap-scout-2.md` row 9).

The implementation of the engine's `Model` port sits in the application layer, in front of `ports.Model`. It reads the Store, assembles the prompt with the `prompt` package, calls the model and parses the answer (the Quantifier parser of slice 1). The prompt proof of slice 1 stays valid through it.

## 5. Small rules

- A blank typed Action is a Continue (glossary). B answers 400.
- One builder writes every failure line, from the kind of the failure and its words (C's `lineFor`, with B's few line helpers).

## 6. What S1 must prove

- All scenarios of `jobsuite` pass, 0 logs refused by TLC, 0 race reports, random runs pass.
- The slice 1 scenarios of the HTTP and browser tests still pass against the new engine.
- The prompt proof passes.
- The packages `busy` and `job` of slice 1 are gone.
- Every rule of `spec.md` has a test or a written reason why not.
