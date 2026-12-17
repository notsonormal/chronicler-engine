# Mutation testing

Mutation testing changes production code one small step at a time (a mutant) and runs the tests against each change. A mutant that no test catches is a survivor. This page collects the history of mutation testing in this repo: the decisions, the runs and their numbers, the frictions, and what was still open on 2026-12-06. All claims about code are as of `cd2d40e3` unless they name another commit.

Related: [Effort: test quality](../work-streams/test-quality.md), the [Uncle Bob quality tools map](../../_closed/unclebob-quality-tools/map.md), and `docs/diataxis/reference/coding_standards/guardrails.md` §Mutation Testing (the rules for an agent that runs it).

Not this page: `/verify-gate` also has "mutants" (`check.py --mutants`, `.agents/skills/verify-gate/model/mutants.toml`). Those are changes to the TLA+ model of the gate, not cargo-mutants.

## Decisions in force on 2026-12-06

Each of these is the latest dated decision found; none was found superseded.

- **On demand, never a gate.** On 2026-11-29 the owner decided that mutation testing runs only on demand, and that a survivor never fails a build ([ticket 06](../../_closed/unclebob-quality-tools/issues/06-grilling-mutation-testing-value.md)). As of `cd2d40e3`, `AGENTS.md` and `guardrails.md` say the same.
- **A full run only when the owner asks.** A scoped run (`--all --file` or `--all --function`) needs no permission (`AGENTS.md`, `guardrails.md`, as of `cd2d40e3`).
- **The engine is cargo-mutants** (ticket 06, 2026-11-29), after [ticket 03](../../_closed/unclebob-quality-tools/issues/03-research-mutation-engines.md) compared it with a hand-made driver over `build.py test-pattern`.
- **Always a locked linked worktree, never the shared checkout.** On 2026-11-29 [ticket 07](../../_closed/unclebob-quality-tools/issues/07-grilling-mutation-shared-tree-safety.md) decided: one locked linked worktree, each result names its commit, a dead run is reset in its worktree, and `git stash` is never used. The cause was three hand-run checks that went wrong (see Timeline, 2026-10-22 and 2026-11-08).
- **A run tests a snapshot commit.** On 2026-12-05 the run started to test a snapshot commit of every non-ignored file of the caller's working tree (`736af23b`, retro 132). `--commit <sha>` overrides it.
- **Survivors: a test or an accepted entry with a reason.** A survivor gets a test, or an `[[accepted]]` entry with a reason in `.config/mutation.toml`. An effort may commit before its run ends; the tests and entries land in a follow-up commit (`c394407b`, 2026-12-05; `guardrails.md`).
- **After-plan skills.** On 2026-12-05 the owner removed the mutation run from `/simple-after-plan`, because two efforts blocked each other on the one run (`a7a55f76`, [retro 143](../../wayfinder-maps/retro-issue-bucket/map.md#wont-do)). The run then stayed in `/chronicler-after-plan-workflow` and its `-plus-review` variant until the owner deleted both on 2026-12-17. Since then, `/drift-check` offers one mutation run per window, and the owner starts it.

## Where the tool is described

The code is the source of truth for how the tool works: the docstrings of `scripts/mutation.py`, `scripts/mutation_worktree.py` and `scripts/mutation_runs.py`, the entries of `.config/mutation.toml`, and `python build.py mutants start --help`. Three gotchas as of `cd2d40e3` that a reader of those files can miss:

- `build.py` hands `mutants …` to `scripts/mutation.py` before its own parser. A run writes no `Full build log:` line; its logs are in its run folder under `~/.local/state/chronicler-mutants/runs/` (or `$CHRONICLER_MUTANTS_ROOT`).
- Runs pass `--no-config`. A `.cargo/mutants.toml` would be ignored; `.config/mutation.toml` is the only config.
- The 1,800 s timeouts are long on purpose: early timeouts were waits for the build slot, not hangs (`ENVIRONMENT.md`).

## Timeline

- 2026-10-22: two hand-run mutation checks on branch `autoplay-engine` went wrong. One reported a stale green result; the other overwrote `Tx::set_game_config` and rewrote it from memory (ticket 03, citing sessions `4e7d7150` and `ccfcc177`).
- 2026-10-25: the [CRAP and mutation pilot map](../../_closed/crap-mutation-pilot/map.md) closed, not built. Its mutation work moved to the new Uncle Bob quality tools map, which allows a tool only after a value decision on real output.
- 2026-11-08: two agents hand-wrote mutants into `gate.rs` in the shared checkout without the build slot ([retro 23](../../wayfinder-maps/retro-issue-bucket/issues/23-unconditional-mutation-check.md)).
- 2026-11-10: the fable audit ran cargo-mutants 27.1.0 on 12 files, unit tests only (`work/wayfinder-maps/fable-audit/assets/development-environment.md` §5). 22 survivors led to [fable-audit ticket 07](../../wayfinder-maps/fable-audit/issues/07-task-pin-what-the-mutation-run-missed.md) on 2026-11-22.
- 2026-11-28: ticket 03 compared the engines on `parser.rs` and `gate.rs`. It found that cargo-mutants names no commit in its output and leaves a mutant in place after `SIGKILL`. The owner then refused a value judgement from two files and asked for a full run first (ticket 06, round 1).
- 2026-11-29: the full run of [ticket 11](../../_closed/unclebob-quality-tools/issues/11-research-full-mutation-run.md) ended after 22 hours. Reading one survivor found a real panic at `response.rs:149`. All 92 missing tests were ordered written.
- 2026-12-01: [ticket 19](../../_closed/unclebob-quality-tools/issues/19-task-build-mutation-command.md) landed the command as `03af198d`. On 2026-11-30 the default base of the changed form had moved from `main` to `HEAD`.
- 2026-12-02: `--function` landed (`e2c6b811`). Tickets 14–18 wrote the missing tests, each proved by a scoped run; no production defect was found.
- 2026-12-04: [ticket 20](../../_closed/unclebob-quality-tools/issues/20-research-redundant-tests.md) built a kill matrix of tests against mutants at `2c629fe0` to find redundant tests. It fed tickets 25 and 29 (spec tests first; 919 non-spec tests deleted on 2026-12-05, `d259b339`).
- 2026-12-05: tickets 26 and 27 landed as `21ee22a1`: 12 dead-code survivors deleted, and the first exclude and accepted entries. `--list` during a live run landed the same day (`1f779cf0`, merged `c9e10c70`), beside the snapshot and after-plan decisions above.
- 2026-12-06: the test run of a mutant left the build slot (`e312467a`, [issue 54](../../issues/closed/54-test-runs-leave-the-build-slot.md)). The `cargo` shim turns a mutant's build into `cargo nextest list` under the slot. The test run then reuses the built binaries with `--binaries-metadata` outside the slot, so it cannot compile. A scoped run of 4 mutants (`20261206-124202-all`) ended normally while a second process held the slot during its test runs.
- 2026-12-06: cargo-mutants 27.1.0 was found to skip `--re` and `--exclude-re` for "delete field" mutants (its `visit_expr_struct` does not call `allows_mutant`). So `--function` runs tested up to 16 such mutants from all production code, and name exclusions such as `build_app_graph_for_tests` did not remove them. `0c410dfb` (branch `mutants-delete-field-filter`) applies the name rules in `scripts/mutation.py` to a listing and runs the selection as files plus an `--iterate` list of the mutants to leave out. `start --all --function MemoryEntries::shown_before --list` went from 20 mutants to 4, and a full listing lost only the excluded `build_app_graph_for_tests` mutant (2,365 to 2,364).
- 2026-12-06: upstream had already fixed the bug ([issue 632](https://github.com/sourcefrog/cargo-mutants/issues/632), PR 634, commit `b00aff0` on 2026-10-08), but no release held it; it was listed under "Unreleased" in their `NEWS.md`. After a release that holds it, the `--iterate` workaround can go; the check that cargo-mutants lists exactly the selection, and the widening to whole functions, stay useful.

## Runs and their numbers

| Date | Run | Mutants | Caught | Missed | Unviable | Timeout | Source |
|---|---|---|---|---|---|---|---|
| 2026-11-10 | fable audit, 12 files, unit tests only, 125 min | 218 | 168 | 22 | 28 | 0 | `fable-audit/assets/development-environment.md` §5 |
| 2026-11-28 | ticket 03, `parser.rs` and `gate.rs` | 106 | 60 | 6 | 40 | 0 | ticket 03 |
| 2026-11-29 | ticket 11, all production code, 22 h | 2,455 | 1,714 | 166 | 575 | 2 | `unclebob-quality-tools/assets/11-full-mutation-run.md` |
| 2026-12-01 | ticket 14 proof | 319 | 289 | 2 | 28 | 0 | ticket 14 |
| 2026-12-04 | ticket 20 kill matrix at `2c629fe0` | 2,360 | 1,768 | 38 | 553 | 1 | `unclebob-quality-tools/assets/20-redundant-tests.md` |

Smaller proof runs for tickets 16–19, 24 and 26 are in their tickets. In ticket 11, survivors were 8.8 % of viable mutants against 95.2 % line coverage. The two ticket 11 timeouts were caught on a re-run at 1,800 s. On 2026-12-06 eleven run folders were on disk under `~/.local/state/chronicler-mutants/runs/`.

The ticket 11 survivors went four ways: 92 missing-test rows to tickets 14–18 (tests written), 12 dead-code rows to ticket 26 (code deleted), low-value and equivalent rows to ticket 27 (exclude or accepted entries), and redundant-test verdicts to tickets 25 and 29.

The full-run counts of different commits (2,455 at ticket 11, 2,384 listed at `0c0a83d1` in ticket 19, 2,360 at `2c629fe0`) each belong to their own code and exclusions, so they show no trend.

## Frictions seen

- **The build slot.** The ticket 11 run took the slot once per mutant. Other builds waited up to 1,171 s ([retro 129](../../wayfinder-maps/retro-issue-bucket/map.md#decisions-so-far)). The same waits made the timeout move from 600 s to 1,800 s.
- **One run at a time.** On 2026-12-05 an agent found another session's run live and started none; its effort ended with no run (retro 143). This led to the after-plan change above.
- **Where a mutant's time goes.** On 2026-12-06 the `cargo.log` of three runs (`20261205-014601-all`, `20261205-110132-all`, `20261205-210944-all`) showed a median of 13–19 s to build a mutant and 10–12 s to test it. Waits for the build slot were 15–25 % of each run, because the run takes the slot twice per mutant. The same day the owner questioned whether a run needs the slot at all, and whether one slot for the whole machine is the right shape; `oom_kill` stood at 26 even with the slot. [Issue 53](../../issues/closed/53-measure-build-memory-before-reshaping-the-build-slot.md) measured memory per step and the `mold` linker on 2026-12-06: a test run needs about a tenth of a rebuild's memory, two rebuilds at once fit in memory but give no speed on 3 CPUs, and mold saves nothing over lld, which the run already uses. The owner said the 26 `oom_kill` events came from pi instances left open by how he connected to the machine, a cause since solved. He chose to take test runs out of the slot ([issue 54](../../issues/closed/54-test-runs-leave-the-build-slot.md)), to serve the slot in order ([issue 55](../../issues/closed/55-the-build-slot-serves-its-waiters-in-order.md)) and to study fewer tests per mutant ([issue 56](../../issues/closed/56-run-fewer-tests-per-mutant.md)).
- **Fewer tests per mutant: rejected.** On 2026-12-06 [issue 56](../../issues/closed/56-run-fewer-tests-per-mutant.md) found that choosing test binaries per file would save only 4–6 % of a full run, and would make false survivors when its mapping goes stale. The same study found that in real runs a mutant's rebuild (12–19 s) outweighs its test run (13.4 s median when a test fails early). Only dropping the `llm` binary, which catches nothing because its tests are ignored, was kept for later.
- **Unviable mutants.** About a quarter of all mutants do not compile (23 % in ticket 11 and in ticket 20; 43 % of `gate.rs` in ticket 03). That run time buys nothing.
- **Leftover processes.** The ticket 11 run left 9 game servers running. Ticket 19 added the cleanup on end or stop.
- **Snapshot races.** Git's racy index once made a snapshot hold committed content instead of an in-place edit ([retro 139](../../wayfinder-maps/retro-issue-bucket/map.md#decisions-so-far)). `cd2d40e3` fixed a same-second edit case.

## Open on 2026-12-06

- [Fable-audit ticket 07](../../wayfinder-maps/fable-audit/issues/07-task-pin-what-the-mutation-run-missed.md), open. Its change 1, deleting `extract_json_from_code_fence`, was not built: ticket 18 kept the function and covered it with a test instead, and as of `cd2d40e3` it was still in `src/application/agents/quantifier/utils/parser.rs`. The ticket needs a decision on whether change 1 still applies.
- [Retro 143](../../wayfinder-maps/retro-issue-bucket/map.md#wont-do), closed as Won't do on 2026-12-15: `start` is refused while another run is live, and the two after-plan skills that keep the run have no branch for that refusal (the owner chose no queue and no skill line). Its context paragraph about `--list` was overtaken by `1f779cf0`.
- Issues 54 (in progress) and 55 (ready), from the measurement of 2026-12-06 above. Issue 56 closed the same day, not built. Retro 129 was resolved by issue 55.
- [Retro 139](../../wayfinder-maps/retro-issue-bucket/map.md#decisions-so-far), closed (fixed in `cd2d40e3`), and [retro 23](../../wayfinder-maps/retro-issue-bucket/issues/23-unconditional-mutation-check.md), open.
- Uncle Bob tickets 30 and 31, claimed, each proved with scoped mutation runs.

## Records that disagree

These were found on 2026-12-06. The sources were left as written.

- Ticket 27's answer records 3 exclude and 17 accepted entries. `.config/mutation.toml` at `cd2d40e3` held 17 and 22, because later work added entries.
- The map's summary of tickets 14–18 says the only survivor was an equivalent `if`, now deleted. Ticket 14's own proof reports 2 missed.
- The map dates the command to 2026-11-30. Ticket 19 says it was built on 2026-11-29, and git commits it on 2026-12-01 (`03af198d`).
