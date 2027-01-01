---
name: verify-models
description: "Verify TLA+ models (d1, screen, game_life) and modelled Go rules. Use when editing models/, changing jobs, revision, or games lifecycle rules, or inspecting TLC model-check failures."
---

# Verify TLA+ models

Three TLA+ models check the rules that unit tests rarely reach: interleavings across concurrent HTTP requests, background Jobs, Autoplay runs, stale tabs, and Game lifecycle changes. Sync commit: `b5e0aa7e`.

## Which check to run

- **Go-only edits (modelled rules unchanged):** need no extra check. The merge gate (`scripts/gate.py --merge`) runs the Go TLC trace tests against committed logs and engine-written traces; the `merge gate` check runs it on a pull request that changes a path the tests read. A local run reuses a cached pass (set `CHRONICLER_FORCE_TRACES=1` to rerun).
- **Model edits, or Go changes that alter modelled rules:**
  1. Update the affected model and its `spec.md` (`models/d1/spec.md`, `models/screen/spec.md`, or `models/game_life/spec.md`).
  2. Run `scripts/tla_verify.py` (fast default, ~2 minutes: checks `GameLife.cfg`, `ScreenSync.cfg`, and `models/d1/fast/*.cfg`, then runs the Go TLC trace tests; pass `d1`, `screen`, or `game_life` to check one model without trace tests).
  3. Regenerate `docs/diagrams/` with `python3 scripts/gen_diagrams.py`.
  4. Run `scripts/tla_verify.py --full` (about 10 minutes for all 12 exhaustive configs plus trace tests; pass `d1`, `screen`, or `game_life` to check only that model's exhaustive configs without trace tests) before merging changes to `.tla` definitions or `models/*/*.cfg`.
  5. Run `scripts/gate.py` before committing Go changes.

## Models, coverage, and bounds

### 1. Job, busy state, and failure line (`models/d1/JobBusy.tla`)

- **Spec and rules:** `models/d1/spec.md`, rules R1 to R43.
- **Proves:** Job step ordering, early Send release and Options dock tail fence (`LateOptionsDropped`), Autoplay run exclusivity, Stop of any Game (`StopLeavesIdle`, `StopGivesActionBack`), manual event triggers (`TriggerEvent`), Rewrite chats per Swipe and Draft use on Inputs vs. Narrations, Objective check health (`OnlyANarrationMovesTheCheck`), failure line lifecycle (`FailureClearedOnlyBy`), last-Job-ended mark (`FailedLineNeverMarkedDone`, `FailedJobNeverLeavesDone`, `StopMarksLastJobEnd`, `LastJobEndClearedOnlyBy`, `AcceptFailureMarksFailed`), Action box return, and per-Game isolation (`JobWritesOwnGameOnly`).
- **Covered files:**
  - `internal/application/jobs/` (`engine.go`, `requests.go`, `steps.go`, `run.go`, `games.go`, `queries.go`, `lines.go`)
  - `internal/application/jobspec/`
  - `internal/application/jobsteps/store.go`
  - `internal/adapters/http/server/` (`action.go`, `autoplay.go`, `games.go`, `history.go`, `rewrite.go`)
  - `internal/adapters/http/render/story_log.go`, `internal/adapters/http/render/templates/status.html`, and `assets/dashboard-action-area.js` (the last-Job-ended mark and the Action box return)
- **Bounds and assumptions:** At most 2 Games (`Games`, `JobGames`), bounded Jobs (`MaxJobs`), Messages (`MaxMsgs`), Swipes (`MaxSwipes`), and Autoplay `Budget` per run; each `.cfg` chooses its request kinds, faults, write-ahead choices, Options toggle, and Game changes. Concurrent request accept races (R3) are one atomic step in the model; every request names a Game (un-named requests under R31a are excluded); one Autoplay run flag per Game leaves stopped-run vs. new-run identity (R23b) to Go tests. The model keeps one state per Swipe for a Rewrite chat and has no remove action, so it does not check R21b. Default `scripts/tla_verify.py` runs `models/d1/fast/*.cfg`, checking the safety invariants and safety action properties under tight bounds. Liveness (`JobsEnd` in `live.cfg`, `RunEnds` in `runlive.cfg`) and larger bounds or combinations run under `--full` (every `models/d1/*.cfg` config except `Trace.cfg`).

### 2. Screen sync and revision ledger (`models/screen/ScreenSync.tla`)

- **Spec and rules:** `models/screen/spec.md`, rules S1 to S9.
- **Proves:** Revision ledger monotonicity, `GET /changes` boundedness, `GET /screen` stamp-before-data read order (`ScreenStampNotNewerThanData`), atomic live-state snapshot per response (`ScreenSnapshotConsistent`, `ScreenSnapshotLiveStateFrozen`), Initial Game validity (`InitialGameExists`), `X-Game` accuracy, stale `X-Chronicler-Game` 409 refusal, and dialog wait clearing only after a matching screen stamp.
- **Covered Go files:**
  - `internal/application/revision/revision.go`
  - `internal/application/observe/screen.go`
  - `internal/adapters/http/httpkit/httpkit.go`
  - `internal/adapters/http/server/server.go`
- **Bounds and assumptions:** `Games = {g1, g2}`, single concurrent `GET /screen` slot (`ScreenReqs = {r1}`), `MaxRev = 3`, `MaxVer = 2`, `BumpChoices = {1, 2}` (at most two revision bumps per committed visible change).

### 3. Game lifecycle (`models/game_life/GameLife.tla`)

- **Spec and rules:** `models/game_life/spec.md`, rules L1 to L9.
- **Proves:** Initial Game validity (`InitialGameValid`), Game create, switch, delete, reset, Stop leaving other Games' Jobs alone (`StopOnlyActive`), Game settings Save respecting `sendHeld`, incarnation monotonicity, and dropped late answers from killed Jobs (`DropLateNeverMutates`).
- **Covered Go files:**
  - `internal/application/games/` (`games.go`, `settings.go`)
  - `internal/application/jobs/games.go`
  - `internal/application/observe/gamelife.go`
  - `internal/adapters/http/server/games.go`
- **Bounds and assumptions:** `Games = {g1, g2}`, `MaxRev = 3`, `MaxGen = 2`, `MaxLate = 2`. Models at most one running Job per Game slot (`busy` boolean and `jobGen` counter per slot).

## Reading results, drift vs. bugs, and sync commit

- **Read results with `/statechart`:** Use `/statechart` to inspect state transitions and render any violated invariant as a short step-by-step path in plain words.
- **Tell drift from a bug:** Replay every counterexample step against the covered files.
  - If a step in the counterexample cannot happen in Go, or the code changed an intended rule, the model drifted. Update the `.tla` model and `spec.md` from the code (keeping invariants and properties intact), then rerun `scripts/tla_verify.py` and `python3 scripts/gen_diagrams.py`.
  - If every step can happen in Go, it is a code bug. Report or fix the Go code rather than weakening the model property.
- **Keep the sync commit current:** When you confirm that the models still describe the covered files (either while changing a modelled rule or during a `/maintain-formal-verification-skill` pass over `git log <sync commit>..HEAD -- <covered files>`), move the sync commit in this file forward to that verified commit.
