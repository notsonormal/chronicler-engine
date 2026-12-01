# Task: build the mutation command

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Build a `build.py` command that runs mutation testing in two forms: on the functions the branch changed (at review time), and over all production code (unattended, about once a month). It lists survivors for the author to fix or mark accepted. It never stops the build.

## Context

Owner decisions in [ticket 06](./06-grilling-mutation-testing-value.md) round 3 (2026-11-29): option C (review-time run on changed functions, plus a periodic full run), never a gate. The setup that worked for 22 hours is in [ticket 11](./11-research-full-mutation-run.md): a locked linked worktree, a `cargo` shim that holds the build slot per mutant, nextest over lib + `storage`, `bootstrap`, `http`, `llm`, `--fail-fast`, and a timeout long enough for slot waits. Coordinator decision: leave out code whose survivors are low value (`Debug` impls, log-only functions, the mock provider), about 30 % of ticket 11's survivors. The run rules come from ticket 07.

## Done when

- The changed-functions form lists the survivors of a branch against `main`; the full form reproduces ticket 11's counts within noise on the same commit.
- An accepted survivor is marked in the code or in one config file, with a reason.
- `AGENTS.md` and the guardrails doc name the command and say it is never a gate.

## Decided in the follow-up grilling (2026-11-29)

- The after-plan workflow runs the changed-functions form on every effort that touches production code in `src/`.
- Each survivor gets a test that catches it or an accepted mark with a reason; the workflow does not finish while a survivor has neither. The build never fails on it.
- The full run starts only when the owner asks; an agent starts it in a worktree.
- The run rules are [ticket 07](./07-grilling-mutation-shared-tree-safety.md)'s Answer. The worktree goes where `AGENTS.md` puts linked worktrees (`/workspace/worktrees/chronicler-engine/<name>`), not under `tmp/` as ticket 11's did.
- Coordinator: accepted survivors live in one config file with a reason per entry (no attribute, no new crate); runs leave out `Debug` impls, log-only functions and the mock provider.

## Decided in the second follow-up round (2026-11-29)

- Order of work: ticket 13, then this ticket, then tickets 14–18, which prove their tests with this command.
- Place in the after-plan workflow: after the code-review fixes; one run per effort over every production function the effort changed, also for an effort built in several slices (a survivor fix then lands in a follow-up commit).
- No limit on run length; the run goes on unattended while the other workflow steps run, and only the survivor fixes wait for it.
- A full run the owner asks for is handled like ticket 11: scouts sort the survivors, missing tests become task tickets, low-value survivors get accepted marks.
- Coordinator: a review-time run starts its worktree at the last commit and copies in only the effort's changed files; an effort that changes no production function gets no run.
- Builds (owner, option B, settling a conflict between "before the full build" and "in parallel"): the full build runs while the mutation run goes on; when survivors needed new tests, `python build.py --no-browser` runs once more at the end to check them.
- **known** The ticket 11 run left 9 game servers (`target/debug/chronicler_engine --world test … --port 30xx`) running from its worktree after it ended; a mutant can break a server's shutdown. The command must stop the servers its run started before it removes or reuses the worktree.

## Answer

Built 2026-11-29 in the worktree `mutation-command` (from `5527e684`). Not committed.

**The command.** `python build.py mutants start [--all]`, `mutants status` and `mutants stop` (`scripts/mutation.py`). `build.py` hands `mutants ...` to the script before its own parser, so the command writes no build log and no build-history row, and no gate step calls it.

- `start` checks the forms, takes the run lock, prepares the worktree, lists the mutants and spawns a detached runner. Then it returns and prints where the results and the log are. A second `start` while a run is live prints "A mutation run is live" and exits 1.
- The changed form takes the diff from the merge-base with `main` (`--base <ref>`) to the caller's working tree, in `src/` only. Untracked files of `src/` go into that diff as new files. If no production file of `src/` changed (after the standing file exclusions), it prints "No run" and exits 0. It also warns when the caller has uncommitted changes in `tests/`, `data/`, `assets/` or the Cargo files, because the run does not copy them. The run tests every mutant of each function that a changed line touches (see *Fix round* below).
- `--all` checks out `--commit` (default `HEAD`) and changes nothing else. `--file <glob>` limits either form, and `--list` prints the mutants and starts nothing.
- The worktree is `/workspace/worktrees/chronicler-engine/mutants` (beside the other linked worktrees, from `install_git_hooks.worktrees_home`). `start` creates it on first use. Before each run, `start` kills any leftover process in it, checks out the run's commit with `--force`, runs `reset --hard` and `clean -ffdx`, and locks it with the reason `mutation run <id>`. There is no `git stash`. The changed form then copies the caller's uncommitted and untracked `src/` files, deletes the caller's deleted ones, and records each copied file with its SHA-256 in `run.json`, beside the commit and the merge-base.
- The runner seeds the worktree's cold target dir in the build slot. Then it runs cargo-mutants with the ticket 11 flags: `--in-place --test-tool nextest --no-shuffle`, `--lib` plus the `storage`, `bootstrap`, `http` and `llm` test binaries, `-- --fail-fast`, serial, the lld linker variable from `build.py`, and `--timeout 1800`. A generated `cargo` shim in the run folder takes the build slot for each heavy cargo call. It passes `metadata`, `mutants`, `locate-project`, `version`, `-V` and `fmt` straight to the real cargo, and logs each call's slot wait in `cargo.log`. Nothing goes under `tmp/`.
- When the run ends or is stopped, the runner kills every process whose working directory or executable lies in the worktree or its target dir. It spares the caller's own process chain and `sccache`. Then it resets the tree to the commit, unlocks it, writes `end.json` and keeps the newest 10 changed-form runs and the newest 3 full runs.
- `stop` sends SIGTERM to the runner. The runner stops cargo-mutants (SIGKILL to its process group after 60 s) and cleans up as above. `stop` waits until the run lock is free.
- `status` prints the form, commit, base, copied files, folders and progress. Once the run ends, it lists each survivor that no `[[accepted]]` entry matches (`file:line  function: mutation`), then the timeouts.

**Config.** `.config/mutation.toml`, read by `scripts/mutation_config.py`. cargo-mutants' own `.cargo/mutants.toml` was not used, because it has no field for a reason per entry, and the runs pass `--no-config`.

- `[[exclude]]` takes exactly one of `file` (a cargo-mutants glob), `function` (an exact name, escaped) or `function_pattern` (a regex). A function exclusion becomes an `--exclude-re` over the whole mutant name. It matches both `replace <fn> ... with ...` and `... in <fn>`, and not a longer name such as `log_cycles_total`.
- `[[accepted]]` takes `file`, `function` and `mutation` (the mutant name after `file:line:col:`), without a line. An accepted mutant is still tested and is only left out of the survivor list.
- An entry without a non-empty `reason`, an unknown key or table, or a bad regex stops the command with an error.
- The standing exclusions are `**/*_tests.rs`, `src/test_support/**`, both mock files, the `Debug` impls, the agent `name()` impls, and the log-only functions `ChangeCounters::log`, `AutoplayRun::log_cycles`, `Job::record_on_span`, `LlmCallRecorder::provider_label`, `JobWriter::job_id`, `next_request_id`, `warn_games_with_unknown_world` and `games_with_unknown_world`. The accepted list is empty.

**Results.** `~/.local/state/chronicler-mutants/runs/<id>/`. `$XDG_STATE_HOME` or `$CHRONICLER_MUTANTS_ROOT` moves it. The folder is on the same persistent disk as `/workspace`. Each run folder holds `run.json`, `end.json`, `run.log`, `cargo.log`, `changes.diff` (changed form only) and `mutants.out/`. The run lock is `mutants.lock` beside the worktree. `ENVIRONMENT.md` §Where things live and §Why the build works this way record this.

**Docs.** A new `AGENTS.md` command-table row. `guardrails.md`: an Overview sentence and the section *Mutation Testing (Never a Gate)*. The mutation steps in `simple-after-plan` (steps 5 and 8), `chronicler-after-plan-workflow` (steps 11 and 13) and `chronicler-after-plan-workflow-plus-review` (steps 13 and 14, after the review fixes, because that skill reviews after its build). Python tests: `scripts/tests/test_mutation.py` (diff and file selection against a temporary git repo, the mutant selection, the cargo-mutants command, the start refusal and the forms), `test_mutation_runs.py` (the run record, retention, the end state, the status text), `test_mutation_worktree.py` (the run lock), `test_mutation_config.py` (parsing, the reason check, the regex, the globs, accepted matching), and two new cases in `test_live_use.py`.

`scripts/live_use.py` gained `live_processes()` (pid, parent pid, working directory, executable), which the leftover-process kill uses.

### A. Changed form (`--base 8c055b4d`)

Caller: the worktree `fix-error-body-slice` at `371c8cc0`, clean. Its diff from `8c055b4d` also touches `arch-lint.toml`, `guardrails.md` and `chat_completions_tests.rs`. These are not production files, so its only production change is the `failure_body_head` fix of `38ae6aa8` in `response.rs`. The fix branch has no `mutants` subcommand, so the run was started with `python <mutation-command>/scripts/mutation.py start --base 8c055b4d` and the lld variable set by hand. That is the standalone route that the script docstring describes.

```
Started mutation run 20261129-225501-changed: 7 mutants, changed form, commit 371c8cc0.
(second start) A mutation run is live; `python build.py mutants status` shows it. Not started.   rc=1
...
Mutation run 20261129-225501-changed: finished
  Form: changed functions, commit 371c8cc08baf
  Base: 8c055b4d6384 (merge-base); copied files: 0, deleted: 0
  Progress: 7 of 7 mutants tested (caught 6, missed 0, unviable 1, timeout 0)
Survivors: 0
```

Outcomes: the six `failure_body_head` mutants (lines 131, 135 and 136: whole-body `String::new()` and `"xyzzy"`, `<=`→`>`, `delete !`, `-=`→`+=` and `-=`→`/=`) are caught. `handle_response -> Ok(Default::default())` is unviable. The 7 min run had a 117 s baseline build and a 76 s baseline test, and it waited 53 s for another agent's build slot. Afterwards the worktree entry had no `locked` line, `git status` was empty, and no process was left.

The no-run path: `python build.py mutants start --base HEAD` in `mutation-command` printed "No run: no production file under src/ changed since HEAD (5527e684)." and exited 0.

### B. Full form at `0c0a83d1`

**Count.** `mutants start --all --commit 0c0a83d1 --list` lists 2,384 mutants, against ticket 11's 2,455. Every listed name is in ticket 11's lists (0 new names). The 71 missing mutants are exactly the new exclusions:

| Exclusion | Mutants | Ticket 11 outcome |
|---|---|---|
| `src/adapters/driven/llm/providers/mock.rs` | 29 | 25 caught, 1 missed, 3 unviable |
| `src/adapters/driven/utils/mock.rs` | 16 | 8 caught, 8 missed |
| agent `name()` impls | 6 | 6 missed |
| `AutoplayRun::log_cycles` | 4 | 4 missed |
| `Debug` impls | 3 | 3 missed |
| `games_with_unknown_world` | 3 | 3 missed |
| `LlmCallRecorder::provider_label`, `JobWriter::job_id`, `ChangeCounters::log`, `next_request_id` | 2 each | missed |
| `Job::record_on_span`, `warn_games_with_unknown_world` | 1 each | missed |

That removes 35 of ticket 11's 166 survivors, not the 50 that asset 11 classed as low-value. The other 15 fall outside the three kinds that this ticket decided to exclude (Debug impls, log-only functions and the mock provider), so they stay in the run. They are: the `JobTasks` test watch, `PauseHandle::drop`, `ApplicationError::source`, `screen_part_names`, `template_failure_context` (error wording that no test reaches; it is not a log line, so the log-only exclusion does not cover it), the `build_app_graph_for_tests` field and `list_available_worlds`. Each one is now a candidate for a test or an `[[accepted]]` entry.

**Scaled-down run.** `python build.py mutants start --all --commit 0c0a83d1 --file src/domain/model/utils/world_defaults.rs --file src/domain/model/world.rs --file src/application/agents/quantifier/prompt.rs` (run `20261129-230242-all`, 23 min). These three small files had 6 survivors in ticket 11.

```
  Progress: 22 of 22 mutants tested (caught 16, missed 6, unviable 0, timeout 0)
Survivors: 6
  src/domain/model/world.rs:64  WorldManifest::default_scenario: replace WorldManifest::default_scenario -> Option<&StartingScenario> with None
  src/application/agents/quantifier/prompt.rs:35  QuantifierPromptBuilder<'a>::build_system_prompt: delete ! in QuantifierPromptBuilder<'a>::build_system_prompt
  src/domain/model/utils/world_defaults.rs:11  default_world_narrator_mode: replace default_world_narrator_mode -> NarratorMode with Default::default()
  src/domain/model/utils/world_defaults.rs:15  default_world_narrative_perspective: replace default_world_narrative_perspective -> NarrativePerspective with Default::default()
  src/domain/model/utils/world_defaults.rs:19  default_world_narrative_tense: replace default_world_narrative_tense -> NarrativeTense with Default::default()
  src/domain/model/utils/world_defaults.rs:23  default_options_always_on: replace default_options_always_on -> bool with true
```

Compared with `outcomes.json.gz` mutant by mutant: ticket 11 has 22 mutants in these files, and this run has 22. All 22 have the same name and the same outcome (16 caught, 6 missed).

**Accepted as the full-form proof (2026-11-29).** The "Done when" line asks for a full run that reproduces ticket 11's counts. The list diff above (same mutants, apart from the 71 the new exclusions remove) and this 22-mutant run (same outcomes) were accepted in its place, with no 22-hour run now. The first periodic full run compares its counts with ticket 11's.

### C. Stop test

The run was `python build.py mutants start --all --file src/domain/model/world.rs` (`20261129-233159-all`). `mutants stop` ran while the second mutant was under test.

```
== before stop (23:34:31)
Mutation run 20261129-233159-all: running
  Progress: 1 of 7 mutants tested (caught 0, missed 1, unviable 0, timeout 0)
locked mutation run 20261129-233159-all
mutated source in the worktree:
 src/domain/model/world.rs | 2 +-
processes in the worktree or its target dir:
  151494 cwd=.../mutants cargo-mutants mutants --no-config ...
  164798 cwd=.../mutants python .../scripts/mutation.py _cargo ...   (the slot shim)
  164802 cwd=.../mutants cargo-nextest nextest run --verbose ...
  164858 cwd=.../mutants cargo --color=auto test --no-run ...
== python build.py mutants stop
Stopping mutation run 20261129-233159-all (runner pid 151484)...
Mutation run 20261129-233159-all: stopped. The worktree /workspace/worktrees/chronicler-engine/mutants is clean and unlocked.
== after stop (23:34:32)
Mutation run 20261129-233159-all: stopped
worktree entry: worktree .../mutants, HEAD 5527e684..., detached   (no "locked" line)
git status --short --ignored of the worktree: (empty)
processes in the worktree or its target dir: (none)
cargo-mutants / runner / nextest left: none
```

An earlier stop during the baseline test (`20261129-233013-all`) ended the same way.

### D. Build

- `python build.py py-tests`: 736 tests OK, `logs/build_20261129_225753_4183966.log` (before the last two status tests were added). The gate below ran them all.
- `python build.py clippy`: OK, `logs/build_20261129_230247_12558.log`.
- `python build.py --no-browser` at the end: OK (Python tests, Vale, docs, work records, 251 guardrail and 1,765 integration tests), `logs/build_20261129_233447_165193.log`. After it, only `AGENTS.md` (the cost cell and the regenerated structure index that names the two new scripts) and this Answer changed. Neither is code, and `python -m unittest discover scripts/tests` passed again afterwards.

### E. Trees

The main checkout's `git status` lists only the other agents' changes: the issues 14–19, `assets/11-run/` and `21-grilling-unit-test-rule.md`. This work wrote nothing there. The worktree `mutation-command` lists every file changed by this ticket:

```
 M .agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md
 M .agents/skills/chronicler-after-plan-workflow/SKILL.md
 M .agents/skills/simple-after-plan/SKILL.md
 M AGENTS.md
 M ENVIRONMENT.md
 M build.py
 M docs/diataxis/reference/coding_standards/guardrails.md
 M scripts/live_use.py
 M scripts/tests/test_live_use.py
 M work/wayfinder-maps/unclebob-quality-tools/issues/19-task-build-mutation-command.md
?? .config/mutation.toml
?? scripts/mutation.py
?? scripts/mutation_config.py
?? scripts/tests/test_mutation.py
?? scripts/tests/test_mutation_config.py
```

### Fix round: whole changed functions

The first build passed `--in-diff` straight to the run. cargo-mutants 27.1.0 keeps a mutant only when its own span touches a changed line (`src/in_diff.rs` lines 117–138). So a one-line change left the other mutants of the same function untested, against the decision that the run covers the changed *functions*.

Now `start` lists with `--in-diff` once, only to find the touched functions (`--list --json` names each mutant's function). Then it selects every mutant of those functions with one anchored `--re` per function and file, plus `--file` for each file (`changed_function_args` in `scripts/mutation.py`). A mutant outside any function keeps its exact name. The standing exclusions still apply. `run.json` records the functions, and `--list` and `status` show them.

Proof:

- `test_mutation.py` `ChangedFunctionTests`: a touched mutant on line 12 of `LayerRenderer<'a>::cut_of` selects its mutants on lines 10, 12 and 17. It does not select `cut_of_all`, `cut_with_reserve` in the same file, or `cut_of` in another file.
- Proof A again with `--list` (`--base 8c055b4d` on `fix-error-body-slice`): 7 mutants before, 8 after. The changed functions are `failure_body_head` and `handle_response`. The added mutant is `src/adapters/driven/llm/transport/utils/response.rs:158:8: delete ! in handle_response`. After the list, the `mutants` worktree was clean and unlocked.

### Review round

The standards and spec reviews of the bundle found these. Each one is fixed:

| Finding | Fix |
|---|---|
| S1. A `src/` change that makes no mutant crashed: cargo-mutants prints nothing, and `json.loads("")` raised. | `list_mutants` gives no mutant for empty output. `start` prints "No run: the changes make no mutant." and exits 0. |
| S2. The run lock moved with the results root, but the worktree did not. | The lock is `mutants.lock` beside the worktree (`mutation_worktree.run_lock_path`). It holds the run folder of its run, so `stop` and `status` find the live run from any results root. |
| S3. A timeout of a full run needs `--all` to run again. | `guardrails.md` and the `status` text name both commands. |
| S4. Ten short runs could delete a day-long full run. | Each form keeps its own newest runs: 10 changed-form runs and 3 full runs. |
| T1. `_strings` | Now `_check_string_keys`. |
| T2. One word, `state`, for four things in the runner. | `RunnerSignals` holds the stop flag and the cargo-mutants process. The end state is `outcome`. |
| T3. The function of a listed mutant was read in three places. | `Mutant.from_cargo_mutants` reads it once. `Mutant` carries its full name, and the selection works on `Mutant` values. |
| T4. The signal-forward loop was written twice. | `on_stop_signals(handler)`. |
| T5. `live_processes` copied the `/proc` walk. | One `_process_entries` walk. The module docstring says what the module offers. |
| T6. The leftover kill call was written twice. | `_kill_worktree_leftovers(worktree, echo)`. |
| T7. The runner found the results root through `run_dir.parent.parent`. | `RunStore(root)` gives the run folders, the run ids and the removal of old runs. The runner gets the root and the run id. |
| T8. `build.py` changed folder twice, once with a dead `or`. | One `os.chdir` before the `mutants` dispatch. |
| T9. A top-level `import mutation` would break `build.py` on Windows once `fcntl` is a plain import. | `build.py` imports `mutation` only in the `mutants` branch. `mutation_worktree.py` imports `fcntl` plainly. |
| T10. `mutation.py` held six concerns in 801 lines. | Split into `mutation.py` (changes, selection, shim, commands), `mutation_runs.py` (run records, retention, status) and `mutation_worktree.py` (worktree, leftover kill, run lock), each with its own test file. `start` now calls `copy_caller_changes` and `select_mutants`. The selection is one `Selection` value. |

Two findings were rejected:

- String enums for the form, the end state and the outcome words. These values are stored in the JSON run records and compared in a few places. A type adds a conversion at every read and write for little gain.
- Renaming `rc`, `fd`, `cmd` and `fh`. These short names are idiomatic where they stand.

Proof:

- S1: `ListMutantsTests.test_a_selection_that_matches_nothing_lists_no_mutant`. A real `python build.py mutants start --base HEAD --list` on this worktree, with one comment line added to `src/domain/model/world.rs` and nothing else, printed "0 mutants" and "No run: the changes make no mutant." and exited 0. The comment was then removed.
- S2: `StartRefusalTests.test_a_second_start_with_another_results_root_is_refused`. A first run holds the lock of the worktree, named for a run under `root-a`. A `start` with `CHRONICLER_MUTANTS_ROOT=root-b` is refused with exit 1. It creates nothing under `root-b`, and the lock still names the first run.

### Coordinator change after the review (2026-11-30)

The default base of the changed form is `HEAD`, not `main`. On 2026-11-29 the working branch `long-term-memory-2` was 58 commits ahead of its merge-base with `main` (`4baba0a4`), so the review round's smoke run `mutants start --list` with no flag selected 177 changed functions and 480 mutants, several hours of machine time. Each ticket is built uncommitted in its own worktree, so `HEAD` is the review scope of the after-plan skills. A forgotten `--base` now gives "No run" instead of a long run. The skills say `--base <parent>` for committed work on a branch.
