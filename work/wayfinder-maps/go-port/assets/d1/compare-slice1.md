# Slice 1 to the target design: change list

Read-only comparison. Paths are short:

- `S1/` = `/workspace/chronicler-engine-go` (main, slice 1).
- `D1/` = `/workspace/worktrees/chronicler-engine-go/02-d1-interface` (fixed contract and suite).
- `B/` = `/workspace/worktrees/chronicler-engine-go/02-judge-opus` (design B, base of S1).
- `T:` = `/workspace/chronicler-engine/work/wayfinder-maps/go-port/assets/d1/target-design.md`.

Known from the files. Inferred judgements are marked `[inferred]`.

## 1. Slice 1 call sites of `busy.Registry`, `busy.Hold`, `job.Runner` and their types

### 1.1 Production code

| File:line | Slice 1 | Becomes against `jobspec.Engine` |
| --- | --- | --- |
| `S1/internal/application/busy/busy.go:19-45,60-315` | `ErrBusy`, `Step`, `Step.Label`, `Pending`, `State`, `Bumper`, `Registry`, `slot`, `Hold` and their 16 methods (`NewRegistry` :112, `OnWait` :74, `Of` :128, `Read` :142, `Accept` :152, `Reset` :175, `ResetAll` :184, `SetStep` :223, `SetPending` :227, `Release` :252, `End` :258, `Live` :280, `Do` :289, `Save` :293). | Deleted (`T:` §6). Their state is `B/internal/application/jobs/engine.go:85-114` (`gameState`) guarded by one engine lock; their reads are `D1/internal/application/jobspec/engine.go:225-232` (`Status`, `Failure`, `Dock`, `Pending`); their refusal is `D1/internal/application/jobspec/engine.go:98,115-118` (`Refusal`, `ReasonBusy`). |
| `S1/internal/application/job/job.go:26-46,54-248` | `Runner`, `New`, `Start` :54, `Done` :115, `Wait` :127, `Shutdown` :138, `Stop` :146, `end` :156, `run` :168, `steps` :180, `narrate` :213, `quantify` :228. | Deleted. `Start` becomes `Engine.Send` (`D1/.../jobspec/engine.go:173`); `Stop` becomes `Engine.Stop` (:210); `Shutdown` becomes `Engine.Close` (:245); `Done`/`Wait` have no contract method `[inferred]` — tests use `Reply` plus engine quiescence, and `Close` :245 ends work. Job steps are `B/internal/application/jobs/steps.go:13-665`. |
| `S1/internal/application/job/load.go:75,101,134` | `admit`, `load`, `quantifierInput` read Game, Persona, World, presets and settings. | Moved into the application-layer `jobspec.Model` adapter (section 2) and the first step of `B/internal/application/jobs/steps.go:201-259`. Reads that can fail now answer a Job that ends with the missing-data line, not an immediate 500 (`T:` §1; `D1/.../jobspec/ports.go:72-84`). |
| `S1/internal/adapters/http/server/action.go:15-19` | `Jobs` interface `{Start, Stop}`. | One `jobspec.Engine` field, `D1/internal/application/jobspec/engine.go:169-245`. |
| `S1/internal/adapters/http/server/action.go:29-61` | `action` calls `Start(game, command)` :44; maps `busy.ErrBusy` :49, `job.ErrEngineCommand` :51, `*job.NotAccepted` :54. | Parse a `jobspec.Action` and call `Engine.Send(ctx, GameRef, action)`; map `Reply.Refusal` by `Status`/`Reason` (`D1/.../jobspec/engine.go:115-129`). `ErrEngineCommand` and `NotAccepted` disappear: a blank typed Action is a Continue and is accepted (`T:` §5), and read failures are an Accept500 Job (`B/internal/application/jobs/lines.go:198-207`). |
| `S1/internal/adapters/http/server/server.go:73-74` | `/action/check` calls the same `s.action`. | Keeps calling the same Send adapter; there is no Text Check engine in S1 (`S1/internal/adapters/http/server/server.go:71-72`). |
| `S1/internal/adapters/http/server/action.go:64-72` | `reset` calls `Jobs.Stop` :65 and writes `reset` :71. | Call `Engine.Stop(ctx, gameRef)`, write the body from `Reply.Refusal` or the literal `reset` (`T:` §4; `D1/.../jobspec/engine.go:210`; `B/internal/application/jobs/games.go:11-45`). |
| `S1/internal/adapters/http/server/server.go:30,33` | `Deps.Ledger *revision.Ledger`, `Deps.Jobs Jobs`. | `Deps.Engine jobspec.Engine`; `/changes` reads `Engine.Revision()` (`D1/.../jobspec/engine.go:240`), `server` keeps a server id only for the stamp. |
| `S1/internal/adapters/http/server/server.go:78-80,117-126` | `/debug/is_busy` calls `Reader.IsBusy`. | Call `Engine.Status(ctx, game)` and write `Status.Busy` (`D1/.../jobspec/engine.go:225-232`). |
| `S1/internal/adapters/http/server/server.go:129-147,209-224` | `/screen` takes the stamp :133, renders parts :210-222; `send-control` uses `Reader.SendMode` :213, `status-display` uses `Reader.Status` :222. | Same stamp-then-data order (`T:` §3); parts read `Engine.Status`, `Engine.Failure`, `Engine.Dock`, `Engine.Pending`, `Engine.Health` (`D1/.../jobspec/engine.go:225-240`). `Status.SendHeld` replaces `SendMode` (`B/internal/application/jobs/queries.go:11-53`). |
| `S1/internal/adapters/http/server/server.go:111-118` | `/changes` writes `Ledger.Server()` and `Ledger.Revision()` (uint32). | Write the server id plus `uint64` `Engine.Revision()` (`D1/.../jobspec/engine.go:18`). |
| `S1/internal/adapters/http/server/games.go:11-14,23-47` | `Games` interface `{Active, Create}`; `createGame` :24. | `Engine.CreateGame` and `Engine.Active`/`Engine.SwitchGame` (`D1/.../jobspec/engine.go:219,242`). The New Game form is still a catalogue view until S13. |
| `S1/internal/application/views/views.go:31,34-35,84,204,234,280` | `Reader.busy *busy.Registry`; `Read` :84/:204, `Of` :234/:280. | The read model takes status/failure/pending/health from the Engine query methods instead of the Registry; the HTML builders in `S1/internal/adapters/http/render/` stay. |
| `S1/internal/bootstrap/bootstrap.go:73,79-86` | `App.Jobs *job.Runner`, `Close` calls `Shutdown`. | `App.Engine jobspec.Engine`, `Close` calls `Engine.Close` (`D1/.../jobspec/engine.go:245`). |
| `S1/internal/bootstrap/bootstrap.go:101,107,130,146,157` | `ledger := revision.New()` :101, `sqlitedb.Open(..., ledger.Bump)` :107, `busy.NewRegistry(ledger)` :130, `job.New(...)` :146, `server.Deps{Reader: views.NewReader(... registry), Jobs: jobs}` :157. | Build `jobspec.Deps{Store, Model, Clock, Observer}` (`D1/.../jobspec/ports.go:17-23`), `jobs.New` (`B/internal/application/jobs/engine.go:73`), application-layer Model (section 2), `observe.Nop` (`D1/internal/application/observe/observe.go:16-20`); hand one Engine to the adapter. The Store bump hook must not also move the engine revision (`T:` §3). |
| `S1/internal/adapters/http/render/render_test.go:208` | `busy.Narrating.Label()` as a fixture. | `jobspec.LabelNarration` (`D1/.../jobspec/engine.go:262`). |

### 1.2 Tests and test support

| File:line | Slice 1 | Becomes |
| --- | --- | --- |
| `S1/internal/testkit/harness/harness.go:58-59,117,125,129,150,192` | `App.Registry`, `App.Runner`, `busy.NewRegistry`, `job.New`, `Runner.Done`. | One `Engine` field; build with `jobs.New` and the test Store/Model; `Done` becomes a wait on `Reply`/`Close`. |
| `S1/internal/application/busy/busy_test.go:22-216` (8 tests) | Direct `Registry`/`Hold` tests, including `OnWait` :129 and per-Game write isolation :179-198. | Delete. The revision and busy-state scenarios move to `D1/internal/testkit/jobsends/revision.go:11-99`, `busy` scenarios in `D1/internal/testkit/jobsends/send.go:131-189`, Stop in `D1/internal/testkit/jobsends/stop.go`. |
| `S1/internal/application/job/job_test.go:36,74,77,105-113,118-412` (14 tests) | `Runner.Start/Done/Stop/Wait`, `Registry.Of`, `ErrBusy`, `ErrEngineCommand`. | Delete. `D1/internal/testkit/jobsuite/suite.go:24-28` runs the replacement scenarios; `D1/internal/testkit/jobkit/world.go` supplies the fake ports. |
| `S1/internal/application/views/views_test.go:26,37,83-92,133-134` | Fixture holds a `Registry`, `Accept`, `SetPending`, `SetStep`. | Keep the render assertions, feed them `Engine.Status`/`Pending` results `[inferred]`. |
| `S1/internal/adapters/http/server/server_test.go:47-65` | `a.Registry.Accept`, `SetStep`, `SetPending`, `Release`. | Start a real Job through the Engine, or seed the Engine's busy state through a test World. |
| `S1/internal/adapters/http/server/action_test.go:84` | `a.Runner.Wait`. | `Engine.Close` or a quiet wait; the behaviour stays as a server scenario. |
| `S1/internal/ordering/ordering_test.go:43-58,58-79` | `Registry.Accept`, `OnWait`, `hold.Save`, manual `Ledger.Bump` :30. | Keep the two ordering assertions against the engine's one lock and `Revision`; remove the Registry seam (`T:` §3). |
| `S1/internal/scenarios/dashboard/status_test.go:62,179` | `OnWait`, `Runner.Done`. | Engine queries and a quiet wait; the Failed-to-Busy assertion :41-85 is a jobsuite scenario (`D1/internal/testkit/jobsends/send.go:62-87`). |
| `S1/internal/scenarios/actions/delay_test.go:32` | `a.Runner.Done`. | Engine quiescence (section 6). |
| `S1/internal/scenarios/failure_display/timeout_test.go:20` | `<-a.Runner.Done` with a fake 180 s clock. | Timeout moves to the model adapter (`T:` §4, `D1/.../jobspec/ports.go:341-346`); rewrite against a timing Model fake. |
| `S1/internal/scenarios/changes/changes_test.go:37-41,59,69,96,107-111` | `Ledger.Server/Bump/Stamp`, `a.Games.Create`. | Engine `Revision` and `CreateGame`; keep the stamp-order assertions. |
| `S1/internal/scenarios/screen/screen_test.go:34-35` | `a.Ledger.Stamp`. | Engine revision plus server id. |
| `S1/internal/bootstrap/bootstrap_test.go:129` | `app.Jobs.Done`. | Engine quiescence. |

## 2. `jobspec.Model` against `ports.Model` + `prompt` + `quantifier` + `calls`

- `D1/internal/application/jobspec/ports.go:284-305` fixes six methods: `Narrator`, `Draft`, `Quantifier`, `Options`, `Trigger`, `MemoryWriter`. Slice 1 has no such port; `S1/internal/application/ports/model.go:40-53` is one generic `Complete`. `[known]`
- The application-layer `Model` sits in front of `ports.Model` (`T:` §4). It owns: key check and model selection (`S1/internal/application/calls/keys.go:22-39`), image removal and the single-user-message workaround (`S1/internal/application/calls/calls.go:76-79,196-210`), the HTTP client and timeout (`S1/internal/adapters/llm/`, `S1/internal/application/calls/calls.go:81-83`), answer cleaning :194-203, and the `ports.ModelError` mapping to `jobspec.CallFailure` (`S1/internal/application/calls/failure.go:11-51` vs `D1/internal/application/jobspec/ports.go:302-316`). `[inferred: the exact package name is new]`
- Narrator: use `S1/internal/application/job/load.go:30-65` and `input.narration` :40-65 to build a `prompt.Narration`, `prompt.Assemble` (`S1/internal/application/prompt/assemble.go:87`) with `prompt.BudgetOf` (`S1/internal/application/prompt/budget.go:23`), then `calls.Recorder.Complete` (`S1/internal/application/calls/calls.go:65`). Return the text, never build the failure line here. `[inferred]`
- Quantifier: use `quantifier.Input` and `Input.Messages` (`S1/internal/application/quantifier/prompt.go:15-45,90-97`), `prompt.ClampedMaxTokens` (`S1/internal/application/prompt/budget.go:66`), `calls.CompleteAndRead` (`S1/internal/application/calls/calls.go:118-145`) and the parser `quantifier.Read`/`process` (`S1/internal/application/quantifier/parse.go:70-102`, `quantifier.go:48-69`). Keep the room on a failed or cut answer (`S1/internal/application/quantifier/quantifier.go:38-46`). `[known from code]`
- Draft, Options, Trigger, MemoryWriter have no slice 1 implementation. Their prompts and readers are new application-layer code; S11/S12/S09 cover the later product parts. `[inferred]`
- `llm_messages`: slice 1 records inside `calls.Recorder.record` (`S1/internal/application/calls/calls.go:148-152`) with `Live func() bool` :50, called by `job.narrate` :220 and `quantifier.Run` :37; health is `ports.Calls.NewestPerRole` (`S1/internal/application/ports/ports.go:87`) rendered by `views.FailureBanner` (`S1/internal/application/views/views.go:236-257`). The target moves both to the Store: `engine.called` (`B/internal/application/jobs/engine.go:360-365`) and `Store.RecordCall` / `Store.NewestCalls` (`D1/internal/application/jobspec/ports.go:261-263`); engine health comes only from those newest calls (`T:` §3). `Live` and the in-memory health map (`B/internal/application/jobs/engine.go:59,368-375`; `queries.go:114-123`) go. `[known]`
- The typed `Call`: `D1/internal/application/jobspec/ports.go:284-287` currently holds `Game` and opaque `Input string`. `T:` §2 requires Game, the Message or Action it acts on, and the settings the Job started with. Replace `Input` with those fields in the same change that updates `B/internal/application/jobs/steps.go:108,212,286,340,420,478` and `D1/internal/testkit/jobkit/model.go` (which records `Call.Input`). This is one of the two allowed contract changes. `[known]`
- Prompt proof stays valid: it exercises `prompt.Assemble` directly (`S1/internal/promptproof/promptproof_test.go:51,102`) and the recorded prompt goes through the same layer after the move. `[inferred]`

## 3. `jobspec.Store` against slice 1 storage

`D1/internal/application/jobspec/ports.go:200-281` has 28 methods: 5 `Reader`, 15 `Tx`, 8 `Store`.

Already present as slice 1 capabilities, needing only an adapter to jobspec types:

- `Game` — `S1/internal/adapters/storage/stories/stories.go:153`; `Story` — `Window` :213; `SetFailure` — `S1/internal/adapters/storage/stories/savetext.go:79`; `SaveText` — :34 (but it takes one `story.SavedText` with state, not a list of `StoryEntry`); `RecordCall` — :90; `NewestPerRole` — :104 (role map, not `jobspec.Role`); `Settings` — `S1/internal/adapters/storage/catalogue/catalogue.go:362` (one global Settings, not per Game); `Active`/`Create` — `games.Service.Active/Create` `S1/internal/application/games/games.go:37,64` and `stories.CreateGame` :101; atomic commit — `sqlitedb.Update` `S1/internal/adapters/storage/sqlitedb/sqlitedb.go:83`.
- Contracts that pin these: `S1/internal/testkit/storecontract/storecontract.go:108,243`, `S1/internal/testkit/memstore/memstore.go:100,202`.

Missing from slice 1 and belonging to ticket 03 / D2 (`work/wayfinder-maps/go-port/assets/port-plan.md:291-297`; ticket file `work/wayfinder-maps/go-port/issues/03-task-design-the-storage-shape.md`):

- `Reader.Read` and `Reader.Dock` (`D1/.../jobspec/ports.go:205-207`): no dock record read; `S1/internal/domain/story/` has no Dock type.
- Per-Game `Settings` :201; `Tx.SetDock` :228, `SaveReading` :221, `AddSwipe` :216, `AddEvent` :219, `SwitchSwipe` :232, `DeleteLast` :234, `DraftUse` :237, `AddChatRequest`/`StoreDraft` :240-241, `SaveMemory` :244, `SetSettings`/`Edit`/`SetRoom` :247-249.
- `Store.Update(ctx, id, Tx)` :258 (the current `sqlitedb.Update` is not Game-bound), `SetActive` :268, `Reset` :272, `Delete` :277. `NewestCalls` :263 maps to `NewestPerRole` with a new Role mapping.
- The `jobspec` types (`GameID`, `MessageID`, `Story`, `Draft`, `Dock`, `CallRecord`) are already fixed in `D1/internal/application/jobspec/engine.go:13-20` and `ports.go:64-196,188-195`; D2 owns their stored shape and the SQLite/memstore implementations.

In short: S1 can reuse the transaction primitive and the messages/calls/failure rows; every other Store method is new storage work from ticket 03, not work for the engine package. `[inferred judgement]`

## 4. Revision

- Slice 1 bumps in two places: `sqlitedb.Update` after COMMIT (`S1/internal/adapters/storage/sqlitedb/sqlitedb.go:32,83`; `S1/internal/bootstrap/bootstrap.go:107`) and `busy.Registry` on visible state changes (`S1/internal/application/busy/busy.go:233,261,298`); `games.setActive` also bumps (`S1/internal/application/games/games.go:37`). `revision.Ledger` is an atomic uint32 plus a random server id (`S1/internal/application/revision/revision.go:13-42`). The writer-then-bump rule is `S1/docs/design.md:96-100`.
- The target replaces this with one counter under the engine lock, moved after each commit and each busy-state change (`T:` §3). B's bumps are an atomic counter outside any single lock: `engine.rev` `B/internal/application/jobs/engine.go:62`, `bump` :300, `update` :351-357, `open` `requests.go:73-90`, `kill` `engine.go:379-391`, `runStep` `run.go:36,65,72`, `finish` `steps.go:629-647`.
- Change (corrected by the coordinator): keep the commit-hook bumps of `sqlitedb.Open` and memstore, so every writer moves the revision. Remove only the `busy.Registry` bumps. The engine bumps the same `Ledger` after its commits and its busy changes; two bumps for one change are allowed (R41). See `target-design.md` section 2.
- `/changes` (`S1/internal/adapters/http/server/server.go:111-118`) then returns server id + `uint64` Revision; the revision tests `S1/internal/scenarios/changes/changes_test.go:15-135` and `S1/internal/application/revision/revision_test.go:11-43` need rewiring.
- `/screen` still reads the stamp before the data (`S1/internal/adapters/http/server/server.go:133`) and `S1/internal/ordering/ordering_test.go:22-38` stays valid but against the engine counter (`T:` §3).

## 5. Contradictions in design B (`B/internal/application/jobs/`)

From `T:` §2:

1. Typed Call absent: `(*job).input` `engine.go:253-273` builds `"retry <id>"`, `"/impersonate "`, `"/guide "`, `eventInput` :268-273; `memoryInput` `steps.go:120-126`; calls with `Input` `steps.go:108,212,286,340,420,478`.
2. No story-memory port: constants `engine.go:24,27,29,32`; `gameState.memCovered` :110-112; `(*gameState).writeAheadDue` :160-163; `(*engine).memoryBefore` `steps.go:152-199`; `(*engine).stepWriteAhead` :536-577; `clampMemory` `engine.go:394-396`.

From `T:` §3:

3. Five locks, not one: `engine.actMu/mapMu/healthMu/closeMu` `engine.go:54-65`, per-Game `gameState.mu` :87, `actMu` taken by every request (`requests.go:138,210,255,313,368,405,494,531,587,644,678,708`; `games.go:13,49,70,89,100`).
4. In-memory copies beyond the allowed set: `memCovered` `engine.go:110-112`, `health` :59 + `setHealth` :368-375, `Health` `queries.go:114-123`. The target allows live Jobs, run, two stamps and givenBack only (`gameState` :94-112).
5. Revision not under the engine lock: `rev atomic.Uint64` :62, `bump` :300, `update` :351-357, `open` `requests.go:73-90`, `kill` :379-391, `finish` `steps.go:647`.
6. Health from memory, not calls: `setHealth` :368-375; `Health` `queries.go:114-123`; `called` :360-365 writes before the commit and has no Store-backed read. Target §3 wants newest stored calls.
7. Job settings snapshot incomplete: `prepare` reads Settings `requests.go:46-65`, but the Job keeps only `toggle` :170 and `stepOptions` re-reads `Store.Settings` `steps.go:464-474`. Target §3: each step uses the settings the Job started with.
8. Observer contract is incomplete: `D1/internal/application/observe/observe.go:10-12` states only lock order, not "must not block and must not call the engine" (`T:` §3).

From `T:` §4:

9. Engine timeout: `callTimeout = 3 * time.Minute` `engine.go:24` and `(*engine).call` `steps.go:82-101` uses `clock.After`. Remove; the model adapter applies the Connection timeout.
10. Prompt text in the engine: `input` `engine.go:253-273`, `eventInput` :268-273, `memoryInput` `steps.go:120-126`, `emptyAnswer("the narrator"/"the Draft writer"/"the event narrator"/"the Options Agent")` `steps.go:216,290,424,482`.
11. Cut policy in the engine: constants `engine.go:27-32`, `memoryBefore` `steps.go:152-199`, `stepWriteAhead` :536-577. Must become the story-memory port of `T:` §2.
12. No application-layer Model: engine calls `jobspec.Model` directly (`steps.go:108,212,286,340,420,478`); `B/internal/bootstrap/bootstrap.go:146` still wires slice 1 `job.New`, not `jobs.New`.
13. Stop body: `games.go:11-45` returns a Reply with no body and `B/internal/adapters/http/server/action.go:71` writes `reset`; this part already matches `T:` §4.

From `T:` §5:

14. Blank typed Action refused: `Send` `requests.go:145-146` answers 400 `"The Action is empty."`; the target makes it a Continue.
15. Failure lines scattered: helpers `lines.go:68-115`, ad hoc lines `steps.go:216,259,489`, request lines `requests.go:144,146,157,282,444-461`. Target wants one builder from kind + words.
16. Keep, do not remove: one `kill` `engine.go:379-391` used by `games.go:41,60,120`; panic guard `steps.go:24-33` and `run.go:21-24`; `spawn` close check `engine.go:328-340` — these already match `T:` §3.

## 6. Slice 1 tests that break or duplicate `jobsuite`

- `internal/application/busy/busy_test.go`: whole file. Direct `Registry`/`Hold` API is gone; its 8 tests duplicate `D1/internal/testkit/jobsends/{send,stop,revision,health}.go`.
- `internal/application/job/job_test.go`: whole file. `Runner` API is gone; its 14 tests duplicate `D1/internal/testkit/jobsends/send.go:11-189` and `jobflows/`.
- `internal/application/views/views_test.go`: fixture :26-42 and busy-manipulation tests :80-97, :123-145 break; render-only tests :45-59, :99-121 stay.
- `internal/adapters/http/server/server_test.go`: `TestABusyGameShowsStopAndThePendingRow` :44-67 breaks on `Registry.Accept` and duplicates pending-row scenarios; the other 8 tests stay with a new Engine fixture.
- `internal/adapters/http/server/action_test.go`: `TestStopAnswersResetAndFreesTheGame` :69-87 uses `a.Runner.Wait`; keep the HTTP assertions, rewire the wait. :15-29 and :32-39 duplicate `stale_page_is_refused` (`D1/internal/testkit/jobsends/send.go:224-249`) but test the adapter, so keep them `[inferred]`.
- `internal/ordering/ordering_test.go`: both tests :22-38, :40-82 use `Registry` seams; the stamp-order rule stays, the pending/save atomicity test duplicates `D1/internal/testkit/jobsends/revision.go` and `jobkit` Store trace checks.
- `internal/scenarios/actions/delay_test.go`: :15-38 uses `Runner.Done`; keep the HTTP assertion, change the wait.
- `internal/scenarios/dashboard/status_test.go`: :41-85 and :154-190 use `Registry.OnWait` and `Runner.Done`; both duplicate `jobsends/send.go:62-87` and `jobsends/stop.go`. :17-39 and :87-152 need new wiring, not deletion.
- `internal/scenarios/failure_display/timeout_test.go`: whole file breaks because the engine timer goes (`T:` §4); the timeout line is covered by `jobsuite` R37 and by a Model-fake HTTP test.
- `internal/scenarios/failure_display/health_test.go`: :165-186 uses `a.Done`; the four health scenarios duplicate `D1/internal/testkit/jobsends/health.go:11-63`. Keep only browser/banner-HTML parts.
- `internal/scenarios/changes/changes_test.go`: `Ledger.Server/Bump/Stamp` :37-41, :59, :69, `a.Games.Create` :107 break; duplicate `D1/internal/testkit/jobsends/revision.go`.
- `internal/scenarios/screen/screen_test.go`: :34-35 uses `a.Ledger.Stamp`; rewire, keep the rest.
- `internal/bootstrap/bootstrap_test.go`: :129 `app.Jobs.Done` breaks; the rest of the boot test stays.
- Keep unchanged: `internal/promptproof/promptproof_test.go:51,102`, `internal/scenarios/dashboard/shell_test.go`, `internal/scenarios/story_log/story_log_test.go`, `internal/scenarios/games/*`, `internal/adapters/http/render/*`, `internal/adapters/http/markdown/*`, `internal/testkit/storecontract/*` (retargeted to the D2 Store).

## 7. Suggested order of work for S1 (each step keeps the build green)

1. Land the fixed contract and suite from `02-d1-interface` unchanged: `jobspec/`, `observe/`, `jobkit/`, `jobsuite/`, `models/d1/`, `scripts/judge_d1.sh`. No production code imports them yet, so nothing breaks.
2. Make the two contract changes from `T:` §2 in one step: typed `Call` (`D1/internal/application/jobspec/ports.go:284-287`) and the story-memory port. Update every current reader in `D1/internal/testkit/jobkit/model.go` and the judge harness at the same time; run the self-check.
3. Copy `B/internal/application/jobs/` into the S1 branch. Add `var _ jobspec.Constructor = New` (`B/internal/application/jobs/engine.go:72`) but do not run `jobsuite.Run` yet; keep the old server wiring until step 6. Fix the typed-Call and story-memory call sites from section 5.
4. Apply the section 5 changes to `jobs`: one engine lock, no engine timeout, no prompt text or cut constants, health from `Store.NewestCalls`, one revision counter, settings snapshot, blank typed Action, one failure-line builder.
5. Add the application-layer `Model` (section 2) in front of `ports.Model`; use the D2 Store once ticket 03 lands. Keep `promptproof` green.
6. Switch the HTTP adapter in one commit: `server.Deps` takes one `jobspec.Engine`; Send, Stop, CreateGame, `/changes`, `/screen`, `/debug/is_busy`; Stop writes `reset`. Update `harness.New` in the same commit so all scenario tests compile.
7. Rewire `bootstrap.Build/wire/Close` to `jobs.New`, the D2 Store, the application Model and `observe.Nop`; delete `busy/` and `job/` and the old `views.Reader` Registry argument. Keep the one shared `revision.Ledger` and the Store commit hook that bumps it; the engine bumps it too (`target-design.md` section 2). Remove only the bumps of `busy.Registry`, which goes.
8. Run `jobsuite.Run(t, New)` with TLC and `-race`; delete `busy_test.go` and `job_test.go`, retarget the section 6 tests, drop the duplicates, keep the HTTP/browser and prompt scenarios.
9. Replace `S1/docs/design.md:94-115` with the target design without the letters, then run the full gate.

Ideal fix: the same order, with ticket 03's Store landing before step 5 so no production adapter ever carries unfinished Store methods.
