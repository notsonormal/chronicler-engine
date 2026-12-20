---
name: verify-gate
description: "Model-check the generation gate and generate its diagrams in docs/diataxis/reference/diagrams/. Use after a change to a file of src/application/generation/gate/, src/application/pipeline/job.rs, src/application/autoplay/driver.rs, src/application/games/{active.rs,catalogue.rs,view_query.rs}, or a gate spec scenario."
---

# Verify the gate

The gate lets one active Job or Autoplay run hold a Game, plus any earlier Jobs finishing post-Quantifier tail work (Options and story-memory write-ahead) after Send has been released (`send_free`). This skill checks a TLA+ model of the gate with TLC, in every order of its steps, up to small bounds.

**The property.** A stop, a reset or a delete ends the work of the Game at once. No later write of that work lands, and no later end of that work releases the work that came after it. While Send is free, a newer Job moves earlier post-Quantifier Jobs into the tail, and late Options never overwrite a newer Swipe's dock. Game settings stay locked throughout Autoplay and before Send frees.

**The harm when it breaks.** A stopped Job writes a Narration that the person threw away, the late end of an old Job frees the Game while the new one runs, late Options overwrite a newer Swipe's dock, status reads answer Idle during a transition from Failed to Busy, or a preset check lands against a stale Narrator Mode.

## When to use it

- A change touches a function that `coverage.toml` lists, or adds a function that reads or writes the busy state of a Game (`BusyRegistry`, `Holder`, `JobEntry`, `TailEntry`).
- A change alters a gate scenario in `docs/specs/` (`actions.md` 25-26 and 30, `autoplay.md` (every scenario), `browser_dashboard.md` 30, 31, 49 and 50, `dashboard.md` 4, 5, 8, 16, 20, 24 and 25, `games.md` 14, 16-20 and 49, `options.md` 6 and 25-27, `reset.md` 3, `rewrite.md` 29 and 30, `screen.md` 3, `story_memory.md` 11, 19, 23, 25 and 32-34, `swipe_switch.md` 5).
- The end of a `build.py` run shows `WARNING verify-gate: the TLA+ model may not match the code`. It names each listed function that differs from its hash in `coverage.toml`, has no hash, or is missing. The warning reads the files on disk, so uncommitted work counts. `python scripts/verify_coverage.py check` prints it alone. The hash ignores comments and the amount of whitespace outside literals, so a comment-only edit gives no warning. The agent that changed a listed function runs this skill, or `/maintain-formal-verification-skill`, before it ends its task. *A change the model does not describe* gives a shorter path.
- The end of a `build.py` run shows `WARNING verify-gate: N of M diagrams are older than their inputs`, or `the skill has no generated diagram`. Run `check.py`: it checks every config, then writes the diagrams (*The diagrams*). The warning `diagrams.toml cannot be read` names the error in the manifest: fix the manifest first.

## A change the model does not describe

A listed function can change in a way that the model has no step for. Examples are the values that `GameCatalogue::create_game` and `reset` put into the new Game. Read `model/VerifyGate.tla` and the action table of *The model*. Do not run `check.py` when the changed lines touch no modelled gate state or operation.

`check.py` checks the model, not the code, and the model did not change, so a pass proves nothing. Run `python scripts/verify_coverage.py record --function <name>` for each changed function. State in the report which lines changed and why the model has no step for them. When one changed line touches a modelled step, or you cannot tell, take the full path (*Update the model after a code change*).

## Run it

`check.py` checks the model, never the code. After a change to covered code, a pass proves nothing until you have brought the model in line with the code (*Update the model after a code change*). Do that first, then run the check.

From the repo root:

```bash
python3 .agents/skills/verify-gate/check.py             # every config, then the diagrams when an input changed
python3 .agents/skills/verify-gate/check.py --mutants   # every mutant
python3 .agents/skills/verify-gate/check.py --diagrams  # only the diagrams, with no config check
```

`check.py` gets TLC and the JDK through `mise`, with the pins of `mise.toml`. Do not run it while a cargo build runs: one TLC run takes up to 2 GiB of memory. `pgrep -a cargo` shows a running build, and `free -g` shows the free memory. The TLC logs go to `tmp/verify-gate/`.

Each config prints one line, and a new break adds the line of its path. The exit code is 0 when every config gives its expected result:

| Line | Meaning |
|---|---|
| `jobs: holds (...)` | Every rule holds in every reachable state of the config. |
| `<config>: breaks: RULE (...)  (known)` | A known finding (see *Known findings*). It still breaks, as expected. |
| `<- not known: RULE` | A new break. Read it as the next section says. |
| `<- known, but holds now: RULE` | A known finding went away. Find the change that fixed it, and take it out of `known_breaks` in `coverage.toml`. |
| `error` | TLC did not finish: a parse error, a deadlock or an exception. The log in `tmp/verify-gate/` names it. |
| `  path to the break: tmp/verify-gate/paths/<config>/sequence-RULE.mmd` | The sequence diagram of the shortest path to a new break. |
| `  path to the break, as steps: tmp/verify-gate/paths/<config>/report.md` | A PROPERTY broke. `/statechart` draws a sequence diagram for an INVARIANT only, so `report.md` tells the path as steps. |
| `  no path to the break: see ...` | `/statechart` could not draw the path. The log that the line names gives the cause. Read the break from `tmp/verify-gate/<config>.out`. |
| `diagrams: current` or `diagrams: wrote N pages` | The last line of a run of every config. See *The diagrams*. |
| `diagrams: not written ...` | No page changed. After a config that breaks, this is expected. Otherwise, do step 6 of *Update the model after a code change*. |

Each mutant prints `caught`, or `holds` for a fix mutant. Read the mutants only when every config gives its expected result. While a config breaks, a mutant on that config can show `MISSED` because the same break comes first. When the configs pass, `MISSED` means that a rule cannot fail any more. Then the model or the rule is wrong.

## Read a break

For each new break, `check.py` runs the config through the `/statechart` skill with `model/VerifyGate.view.mjs` as the view, into `tmp/verify-gate/paths/<config>/`. `sequence-RULE.mmd` draws the shortest path to the break: each request, each hold of `GameWriter` and each model call, with the note `rule RULE breaks here` at the end. `report.md` tells the same path as plain steps. The path diagram goes with the report: into the trial log or a bug ticket, never into `docs/`. Then replay each step against the real code:

- **A step cannot happen in the code.** The model is wrong. For example, the model splits a step that the code does in one `BusyRegistry::hold`, or it allows a request that a route refuses. Fix the model and say what was wrong.
- **Every step can happen.** It is a bug in the code. Do not weaken the rule or the model until it passes, and do not change product code unless the person asks. Keep the model edit that shows the bug out of the skill folder: save it as a patch under `tmp/`, restore the model, and give the patch with the report. The model moves to the new code only when the person accepts the code change. Report the steps in the words of the code, the harm in one sentence, and the commit that brought it. A candidate tier-1 test is worth it only where a real route can force that order of steps.

`VerifyGate.view.mjs` merges TLC states into chart states. `/statechart` draws a config when TLC reaches at most 200,000 states and the view gives 500 chart states or fewer. Above that, it draws only the path to the break.

## Update the model after a code change

Write the update from the code, before you run the check. Do not shape it by what makes the check pass.

1. Read `git diff <sync_commit>.. -- <the paths in coverage.toml>` and each commit message. Look also for covered functions that moved, and for new functions that read or write `Holder`.
2. For each change, find its action in the table below. One action is one `BusyRegistry::hold` of the code, or one step outside every hold (a model call, a read). Where no model call sits between two holds of one Job, one action covers both. Keep `model/VerifyGate.tla` as pure TLA+ only (constants, variables, actions, invariants, and properties), and keep prose mappings, spec scenario IDs, rule summaries, and scope notes in `SKILL.md`.
3. Change a rule only when the spec promise changed on purpose. Update the `Rule` table in `SKILL.md` with the scenario IDs and a one-line description of what each rule checks. Keep retired wording in the trial log.
4. Run `check.py`. A new break after the update is either a bug in the new code or an error of the update: judge it as *Read a break* says. You cannot tell an intended change from a regression before that judgement. A `diagrams: not written` line belongs to step 6.
5. Run `check.py --mutants`. A new action or a new check of the code needs a mutant in `model/mutants.toml` that removes it and breaks a rule. When the update changes the text that a mutant replaces, write the mutant again, so that it still removes exactly one check of the new code.
6. Update the diagrams. A new action needs its words in `diagrams/sequence.view.mjs` (`message()`) and in each chart view whose axis it moves (`step()`, and `state()` when the action adds a value that the view reads). Run `check.py` again: it writes the diagrams when the configs pass. A scenario of `diagrams/scenarios.mjs` that the new model does not allow stops the diagrams. The log that the `diagrams: not written` line names gives the step. Write the scenario again from the new code.
7. Update `coverage.toml`: add, rename or remove the listed functions. Then run `python scripts/verify_coverage.py record`. It writes the hash of each listed function as it is on disk, so record only after steps 4 and 5 pass and the model describes every listed function. Then `build.py` shows no warning. Move `sync_commit` and `sync_date` only to a commit that holds the change. The warning does not read them: `/maintain-formal-verification-skill` reads `git diff <sync_commit>` to see the old code.

## The model

| Action | Code |
|---|---|
| `ClientLoadsScreen` | Screen poll reloads the dashboard shell, syncing `shownGame` to `active` |
| `ClientTypesDraft`, `ClientClearsDraft` | Player types into the Action box (`data-draft-game` pins `draftGame := shownGame`), then sends or clears it (`draftGame := 0`) |
| `YouStartAJob` | `GameWriter::accept` (from `Job::start`), gated by `refuse_stale_game`. `check_accept_slot` allows an idle Game, an active Job with `send_free`, or a Job holder with no un-freed active Job for Action, Guide, Impersonate, or Options. When an active Job runs in `send_free`, it moves into `tail` (`JobEntry::into_tail`). An incoming `Options` clears `can_write_options` on every `tail` entry. For a Draft Job, `accept_in_tx` saves the request in the same transaction. |
| `TheAcceptCannotRead` | `GameWriter::accept`, the `not_accepted_with_failure` branch |
| `YouStartAutoplay` | `GameWriter::reserve_for_autoplay` (from `AutoplayRun::start`), gated by `refuse_stale_game` and `require_idle` |
| `YouPressStop` | `GameWriter::stop`, gated by `refuse_stale_game`: reads the dock, removes the holder (both active Job and all `tail` entries, or Autoplay run), then clears the failure line and Options failure in one transaction |
| `YouReadStatus`, `TheStatusReadsFailLine` | `GameWriter::status` and `GameWriter::screen_snapshot` (via `GameViewQuery`) read the busy holder and `games.failure` in one `BusyRegistry::hold`. Active Jobs answer busy, while a tail-only holder surfaces any saved `games.failure` line before returning busy. `TheStatusReadsFailLine` models the unheld second-step read used by the B1 mutant. |
| `YouResetTheGame`, `TheResetMovesThePointer` | `GameCatalogue::reset`: `ActiveGame::lock` and active check, `GameWriter::replace`, then `PointerHold::set_new` |
| `YouCreateAGame`, `TheCreateMovesThePointer` | `GameCatalogue::create_game`: `ActiveGame::lock`, `GameWriter::create`, then `PointerHold::set_new` |
| `YouDeleteAGame`, `TheDeleteRemovesTheGame` | `GameCatalogue::delete_game`: `ActiveGame::lock` and active-pointer check, then `GameWriter::delete` |
| `YouSwitchTheGame`, `TheSwitchSetsThePointer` | `GameCatalogue::switch_game`: `ActiveGame::lock` and Game read, then `PointerHold::set` |
| `YouEditAMessage` | `GameWriter::edit` and `GameWriter::set_room`, each gated by `refuse_stale_game` and `require_idle` |
| `YouShowADraft` | `GameWriter::show_draft`, gated by `refuse_stale_game` and `require_idle` |
| `YouSwitchOrDeleteASwipe` | `GameWriter::switch_swipe` and `GameWriter::delete_last`, gated by `refuse_stale_game` and `require_idle`, with `clear_failure_and_put_dock` |
| `YouSaveTheGameSettings`, `TheConfigSaveLands` | `GameWriter::save_game_settings` (from `GameCatalogue::save_game_settings`): checks `!Holder::locks_game_settings()`, reads current Game, runs `check_presets`, and saves settings inside one `BusyRegistry::hold`. `TheConfigSaveLands` models the unheld read/write split used by the B12 mutant |
| `AJobStartsAGeneration` | `JobWriter::start_generation`, then `Job::run_step` (which calls `JobWriter::step`) before the writer or narrator call (plus the Draft room-check holds for a Draft Job) |
| `TheDraftMemoryWriterAnswers`, `TheDraftMemoryIsSaved` | Story-memory writer call of a Draft Job outside holds, then `JobWriter::save_memory_entries` under `hold_active` on the active Swipe of the last Message |
| `TheDraftCallAnswers`, `TheDraftCallFails` | `Narrator::narrate` with `Writing::Draft`, outside every hold |
| `TheDraftIsSaved` | `run_step` hold and `JobWriter::save_draft` at the end of `Job::write_draft` |
| `TheUsedDraftIsSaved` | `Job::save_used_draft` / `JobWriter::save_used_draft` under `hold_active`, with no model call |
| `TheMemoryWriterAnswers`, `TheMemoryWriterFails` | Story-memory writer call of `Job::run_writer_call` (one `Job::run_step` for each call, from `Job::run_writer_calls`) outside every hold |
| `TheNextMemoryCallStarts` | `Job::run_step(Step::WritingStoryMemory)` under `hold_active` before each later writer call |
| `TheNarrationStepReturns` | `Job::run_step(kind.step())` in `Job::generate` and `Job::write_draft`, around `Job::narrate` and `Job::narrate_draft`, under `hold_active` after writer calls, before the narrator call |
| `TheNarratorAnswers`, `TheNarratorFails` | Narrator call of `Job::call_narrator` (from `Job::narrate`), outside every hold |
| `TheTextIsSaved` | `JobWriter::save_text` (`write_new_message`, `write_new_swipe`) under `hold_active`, saving Input and Narration in one transaction |
| `TheAnalysisStarts`, `TheAnalysisAnswers` | `Job::run_step(Step::Quantifying)` under `hold_active`, then Quantifier call outside holds |
| `TheStateIsSaved` | `Job::update_state` and `JobWriter::save_state_update` under `hold_active`; a fired Trigger orders an event generation |
| `TheOptionsRunFollows`, `TheJobSkipsTheOptionsRun` | `OptionsRun::follows` and `JobWriter::release_send` (`send_free = TRUE`) at the end of active narration work in `Job::run_story`, gated on `failure.is_none()`, when a Narration saved and Options or write-ahead follows |
| `TheOptionsRunStarts`, `TheOptionsCallEnds`, `TheOptionsAreSaved` | `Job::options_step` (reading `tail.current_at()`), the Options call outside holds, and `JobWriter::save_options` under `hold_any` (dropped silently if `!can_write_options` or `tail.current_at() != target_at`) |
| `TheWriteAheadPlans` | `Job::write_ahead` and `Job::write_ahead_of_the_next_cut`: skips if `tail.current_at() != at` or nothing uncovered; otherwise runs first `Step::WritingAhead` hold |
| `TheWriteAheadCallAnswers`, `TheWriteAheadCallFails` | One story-memory writer call of write-ahead outside holds; failure ends write-ahead with no failure line |
| `TheWriteAheadIsSaved`, `TheWriteAheadSaveFails` | `JobWriter::save_memory_entries` under `hold_any`, filtering out entries whose message range is already covered across active Swipes so delayed tail writes still land once without duplicates; save failure ends write-ahead with no failure line |
| `TheNextWriteAheadCallStarts` | `Job::run_step(Step::WritingAhead)` under `hold_any` before each later write-ahead call |
| `TheFailureLineIsSaved` | `Job::end` and `JobWriter::save_failure` under `hold_any`: a Job in the tail writes its line too, and the line of an earlier Job stays when a newer Job ends (`failure_display.md` 26, 27) |
| `TheJobEnds` | `Drop for JobWriter`: clears `active` or removes from `tail`, freeing `send_free` if a tail remains while `active` drops, or removing the holder when both are empty |
| `TheRunAccepts` | `GameWriter::accept_for_autoplay` with `AutoplayRun::decide` and `plan_and_start`. After an Input the next Job is a Continue. After a Narration it is an Impersonate, or an Action that carries the first offered Option (`JobRequest::next_in_autoplay`); the model picks either (`pick`), since it holds no dock. |
| `TheRunSeesItsJobEnd` | The `JobEnd` that `Job::run_accepted` gives to `AutoplayRun::run_jobs` |
| `TheRunEnds` | `Drop for AutoplayRun` and `GameWriter::end_autoplay` |

The mutex of `ActiveGame` is the outer lock of a switch, a delete, a create and a reset (`pointerBy`, `TakePointer`, `DropPointer`). Each of these requests is two actions, so that a mutant can take the lock away and show the order of steps that the lock prevents.

Pre-Quantifier writes go through `OwnActive(j)` (`JobWriter::hold_active`), and post-Quantifier `options` and `write_ahead` writes go through `OwnAny(j)` (`JobWriter::hold_any`). The ghost variables (`cut`, `cutRuns`, `late`, `storyBusy`, `settingsRun`, `settingsActive`, `badAccept`, `deletedActive`, `badStatus`, `badConfig`, `wrongGame`, `staleOpt`) exist solely for invariants and properties.

| Rule | Spec scenarios | Checks | Mutant that breaks it |
|---|---|---|---|
| `OneJob` | actions.md 26 | At most one active non-tail Job holds a Game at any time | `accept-without-busy-check` |
| `NoConcurrentNarration` | actions.md 30 and options.md 25 | Two Jobs never run active narration steps at once, and `send_free` never opens during an active narration pc | `release-send-too-early` |
| `SendFreeNoFailure` | options.md 27 | A plain Job never enters `send_free` while holding a failure line (such as a failed Trigger event Narration) | `release-send-after-event-failure` |
| `BusyRefusesStory` | actions.md 30, screen.md 3 and 17, rewrite.md I.5, and story_memory.md 19 | Story mutations requiring idle (`edit`, `show_draft`, `switch_swipe`, `delete_last`) and idle-only Job kinds are refused while busy (including `send_free` and tail) | `edit-without-busy-check`, `swipe-switch-without-busy-check`, `show-draft-without-busy-check` |
| `StopLeavesIdle` | dashboard.md 4, 16; options.md 6 | Pressing Stop always leaves the Game idle with no failure line and no Options failure | `stop-keeps-the-run`, `idle-stop-keeps-failure-line` |
| `StopNoFailureLine` | dashboard.md 4 | No failure line of a stopped Job survives Stop on an existing Game | `stop-keeps-failure-line` |
| `StopClearsOptionsFailure` | options.md 6 | No Options failure of a stopped Job survives Stop on an existing Game | `stop-keeps-options-failure` |
| `ActionSavedWhole` | dashboard.md 5, 20 | The first generation of an Action saves its Input and Narration in one atomic step | `action-saved-at-the-start` |
| `SwipeClearsFailures` | swipe_switch.md 5 | Switching or deleting a Swipe clears both the failure line and the Options failure | `swipe-switch-keeps-failure-line`, `swipe-switch-keeps-options-failure` |
| `StoppedJobWritesNothing` | dashboard.md 4, 5; reset.md 3; rewrite.md 29, 30; story_memory.md 32 | A stopped, reset, or deleted Job lands no later write | `job-writer-without-id-check`, `reset-keeps-the-holder`, `write-ahead-save-without-id-check`, `draft-save-without-id-check`, `draft-memory-save-without-id-check`, `used-draft-save-without-id-check` |
| `NextJobKeepsHolder` | dashboard.md 5; story_memory.md 33, 34 | Dropping a live or cut Job never evicts a newer active Job or a live tail Job still in flight | `job-drop-without-id-check`, `write-ahead-dropped-when-send-accepts` |
| `RunHoldsItsGame` | autoplay.md 19, 29 | An unstopped Autoplay run keeps its holder on its Game between Jobs until it ends | `job-drop-removes-the-run`, `run-end-without-run-check` |
| `StoppedRunStartsNoJob` | autoplay.md 8, 28 | A cut Autoplay run never starts another Job | `accept-without-run-check` |
| `RunRefusesGameSettings` | autoplay.md 14 | Saving Game settings never lands while Autoplay holds the Game | `settings-write-during-a-run` |
| `ActiveJobRefusesGameSettings` | actions.md 30 and autoplay.md 14 | Saving Game settings never lands while a plain Job runs before Send frees (`!sendFree`), and succeeds once Send is free | `settings-write-during-active-job` |
| `RunEndReasons` | autoplay.md (every scenario); story_memory.md 11, 23 | Autoplay ends with `"stopped"` only if cut, and `"jobFailed"` only when a narrator call failed | `moved-job-ends-as-failure`, `memory-writer-failure-fails-the-job`, `write-ahead-call-failure-fails-the-job`, `write-ahead-save-failure-fails-the-job`, `write-ahead-read-failure-fails-the-job` |
| `BudgetBound` | autoplay.md 1 | An Autoplay run never exceeds its cycle budget | `budget-checked-too-late` |
| `RunFailureLineStays` | autoplay.md 4, 25 | A failed Autoplay run leaves its failure line visible until reset or cleared | `not-accepted-without-failure-line` |
| `RunEndsIdle` | autoplay.md 1 | When an unstopped Autoplay run reaches over, its Game is idle | `run-end-keeps-the-holder` |
| `WriteAheadAfterNoFailure` | story_memory.md 25 | A Job with a failure line never enters the write-ahead steps | `write-ahead-after-a-failure-line` |
| `DeleteNotActive` | games.md 17 | Deleting the active Game is refused | `delete-without-the-pointer-lock`, `switch-without-the-pointer-lock` |
| `DraftJobKeepsRequest` | rewrite.md 27, 29 | An accepted Draft Job keeps its rewrite request on the Game until deleted | `accept-saves-no-draft-request` |
| `ActiveExists` | games.md 13, 17 | Outside an in-flight reset pointer swap, the active Game pointer always points to an existing Game | `reset-without-the-pointer-lock`, `create-without-the-pointer-lock`, `switch-without-the-pointer-lock` |
| `StatusReadConsistent` | dashboard.md 16, 24, 25; actions.md 26 | A status read never answers Idle across a Failed-to-Busy transition and never masks a failure line behind a tail-only holder | `two-step-status-read`, `status-masks-failed-behind-tail` |
| `ConfigCheckMatchesWrite` | games.md 49; autoplay.md 32 | Game settings writes check Narrator Mode and presets against the same Game state committed under the hold | `preset-check-outside-hold` |
| `NamedGameMatchesActive` | browser_dashboard.md 30, 31, 49, 50 | Requests bound to a Game header are refused when they name a non-active Game and never execute against an unnamed Game | `request-without-active-game-check` |
| `DockMatchesCurrentSwipe` | options.md 25, 26 | Late Options from an earlier tail Job are dropped once a newer Swipe or on-demand Options request supersedes them | `options-without-tail-fence`, `options-without-canopt-check` |

TLC stops at the first break, so each mutant names the rules that can break first. A rule that breaks only behind another rule uses `without` in `mutants.toml`.

## Scope

| Config | Scope |
|---|---|
| `jobs` | 1 Game, 2 plain Jobs (`Action` or `Options`), stop, reset, status reads, the story writes, the Game settings write |
| `drafts` | 1 Game, 2 plain Jobs (`Action`, Draft Job or use of a Draft), stop, reset, status reads, and the story writes and show of a Draft |
| `runs` | 1 Game, 1 run with a budget of 2 cycles, stop, status reads, the story writes, the Game settings write |
| `two-runs` | 1 Game, 2 runs with a budget of 1 cycle, stop |
| `run-and-jobs` | 1 Game, 1 run and plain Jobs, 2 Jobs in all, stop, status reads, the story writes, the Game settings write |
| `games` | 2 Games, 1 plain Job, `shownGame`/`draftGame` drift, reset, delete, switch of the active Game |
| `games-run` | 2 Games, 1 run, `shownGame`/`draftGame` drift, reset, delete, switch of the active Game |
| `delete-race` | 2 Games and no Job: delete, switch, create, reset, each under the outer lock |

The model leaves out:

- Storage faults. The `Err(refused)` arm of `Job::end`, where `JobWriter::save_failure` fails with an error other than `EntryMoved`, is out of the model. That is a storage fault, not a gate order. `TheFailureLineIsSaved` always saves the line of an owning Job. Adding this branch would break `RunFailureLineStays` (`failure_display.md` 18 pins the branch). The write ahead is the one exception: `Job::write_ahead` turns a failed save of its memory entries into no failure, so `TheWriteAheadSaveFails` is in the model. A failed `JobWriter::save_memory_entries` of a Draft Job ends it with a failure line, and the model leaves that out too.
- The stop whose dock read fails (`dashboard.md` 8). `GameWriter::stop` reads the dock before it removes the holder, so the failed branch changes nothing. No rule checks that order.
- That a Job writes only to its own Game (`games.md` 14). Each Job keeps its Game id from its accept, so the model holds this by construction.
- That a reset acts on the Game of its request only while that Game is active (`reset.md` I.1). `YouResetTheGame` reads `active` under the outer lock (`LET g == active`), so it holds by construction.
- That a stopped Job makes no further model call. `TheNextMemoryCallStarts`, `TheNarrationStepReturns` and `TheNextWriteAheadCallStarts` end a Job that a stop cut during a story-memory writer call before its next model call, and every later write checks the Job id.
- That a Job always ends (`actions.md` I.1). TLC checks that no state is stuck, though no liveness rule checks termination.
- Story text content and swipe indices beyond per-Job staleness flags (`optStale`, `textStale`) and last Message kind (`"narr"` or `"input"`).
- Individual preset ids, Perspective, Tense, and Author's Note inside Game settings: `gameMode` (`"if"` or `"novel"`) models the Narrator Mode check for `ConfigCheckMatchesWrite`, while `SettingsLocked` models the active-Job and Autoplay settings lock (`ActiveJobRefusesGameSettings`, `RunRefusesGameSettings`).
- Game settings route `/games/:id/settings` stale-Game checks: that route takes the Game id in the URL path rather than `refuse_stale_game` middleware, so `YouSaveTheGameSettings` acts directly on `g \in exists`.
- The Draft Job of `POST /rewrite/new-draft`. It saves no request and is otherwise identical to the Draft Job of `POST /rewrite`.
- That a stop keeps the memory entries that a Draft Job saved before it (`story_memory.md` 32): `TheDraftMemoryIsSaved` writes them inside one hold before the stop, and no stop/reset/delete deletes memory entries.
- That a Draft Job writes no Message, no Swipe and no dock record (`rewrite.md` I.2).
- The skipped Quantifier of a used Draft of a typed Input (`GenerationOrder::is_analysed`).
- A restart of the server. The busy registry lives in memory only, so a restart loses every holder (`Status::Idle` when idle and no failure line).
- Job panic recovery. A panic of any step, in the tail too, unwinds into `Job::run_story` or `Job::run`, which writes `GenerationFailureKind::Other` through `TheFailureLineIsSaved -> TheJobEnds` (`failure_display.md` 19); the text that the Job saved before the panic stays. The model reaches `endfail` only after a failed narrator call, which never frees Send, so no Job of the tail ends with a line there. A failure in the tail (a storage fault or a panic) is the same storage-fault gap as above, and no rule can tell `hold_any` from `hold_active` in `TheFailureLineIsSaved`.
- The Game settings of a Job. `GameWriter::plan_and_start` reads the whole `GameSettings` of the Game at the accept, inside the hold, and gives it to the Job with its plan (`JobPlan::for_request` keeps the toggle in `OptionsRun`, `Off` or `AfterNarration`). Every later step of the Job reads that snapshot, so a Save of the Game settings after Send frees changes nothing in it (`options.md` 31). The model keeps no settings value. It lets an `after` Job run Options always, which includes every run that the toggle allows.
- That a used Draft of a typed Input keeps the failure line (`GameWriter::accept_in_tx`, `JobPlan::starts_no_generation`, `failure_display.md` 27, `rewrite.md` 46). `YouStartAJob` clears the line for every kind, which leaves out a state the code keeps. That Job holds the Game until its write ahead ends, as any Job does.
- Recording `llm_messages` for Role health. `LlmCallRecorder` checks `GameWriter::is_job_live` and saves via `GameWriter::record_if_job_live`, reusing `Holder::has_job` to drop late `llm_messages` rows for stopped, reset, or deleted Jobs while live tail Jobs keep recording.

The model keeps the branch of `accept_for_autoplay` that answers `NotAccepted::StillThinking`, where the run's own Job is in flight. TLC never reaches it because `AutoplayRun::run_jobs` waits for its Job to finish before calling `accept_for_autoplay`.

## The diagrams

`check.py` generates the pages of `docs/diataxis/reference/diagrams/` from the model, one page each. `diagrams/diagrams.toml` lists them:

- **A state chart for each `[[chart]]` in `diagrams/diagrams.toml`**: give each chart one axis using the config and view listed there; the first line of the config, `\* Scope: ...`, goes on the page.
- **A sequence diagram for each scenario of `diagrams/scenarios.mjs`.** A scenario is a named order of actions. TLC takes those steps and checks every INVARIANT of `diagrams/scenarios.cfg` in each state, so a diagram cannot show an order that the model does not allow. Each scenario names the rule that it shows (`rule`), states that rule in words for the page (`says`), and names its spec scenario (`spec`).

`check.py` writes the pages only when every config gives its expected result, and only when an input changed. The inputs are `model/*.tla`, every file in `diagrams/`, `check.py` and the scripts of `/statechart`. Each page carries the hash of the inputs in its marker line. `scripts/verify_coverage.py` warns at the end of every `build.py` run when a page carries an older hash. `--diagrams` checks no config: use it only when the model did not change.

## Known findings

No config breaks at the code of today, so `known_breaks` in `coverage.toml` is empty.

The trial log (`work/_closed/statechart-models/assets/trial-log.md`) keeps the past findings and their fixes.
