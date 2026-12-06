# Research: which tests catch no mutant that another test does not also catch

Type: research (AFK)
Status: resolved
Blocked by: 14, 15, 16, 17, 18

## Question

Run every test against every caught mutant (no `--fail-fast`) and compute the smallest test set that catches the same mutants. Which tests fall outside it, and for each, is it safe to delete?

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md) rounds 2 and 3: run it after the missing tests are written, so new tests do not make the list stale. About two days of machine time (guessed). Mutants model small local breaks only, and the browser, guardrails and architecture tiers are not in the run, so the result lists deletion candidates, not deletions.

## Done when

- An asset lists the tests outside the smallest set, each with a keep or delete verdict and a reason.

## Plan (2026-12-03)

- Commit under test: `2c629fe0` (`long-term-memory-2`), which holds the tests of tickets 14-18 and ticket 24.
- Phase 1 (implementer `wf-20-matrix-run`): a hand run like ticket 11's, in its own locked worktree `mutants-matrix`, so the `build.py mutants` lock stays free for review-time runs. nextest runs without fail-fast; `assets/20-run/matrix.py` turns the per-mutant logs into `matrix.json` (every test, every mutant with its failing tests). Pilot on two files, then the full run, detached.
- Phase 2 (after the run): the smallest test set from the matrix, and a keep or delete verdict with a reason for each test outside it.
- 2026-12-03, phase 1 done (implementer session `0d25ba50-…`): the full run started detached at `2c629fe0`, 2,360 mutants, about 40-55 h estimated from a 21-mutant pilot. Baseline 1,825 tests in 51-58 s. The pilot's `tail.rs:71:20` mutant failed the same 3 tests by hand as in `matrix.json`. Run files and output: `~/.local/state/chronicler-mutants/matrix-20/full/out/`; scripts copied to [assets/20-run/](../assets/20-run/). Stop with `kill -TERM` on the cargo-mutants pid, then reset and unlock the worktree `mutants-matrix` (see `assets/20-run/run.sh`).
- 2026-12-04: the full run ended at 12:31 UTC after about 36 h. 2,360 mutants: 1,768 caught, 553 unviable, 38 missed, 1 timeout (`sections.rs:28:15`, `+=` to `*=` in `sanitize_for_prompt`). `matrix.json` is complete (0 not finished). Phase 2 started (strong implementer); a scout matches the 39 survivors and the timeout with ticket 11's sorting.

## Answer (2026-12-04)

Asset: [20-redundant-tests.md](../assets/20-redundant-tests.md) (strong implementer, phase 2); scripts and `verdicts.tsv` in [assets/20-run/](../assets/20-run/).

- At `2c629fe0`, a smallest set of 226 tests catches all 1,768 caught mutants, proved minimal (222 forced, 4 by branch-and-bound; 60 equally small choices). With every spec-scenario test kept, the smallest set is 550.
- Outside it: 1,599 tests (88 %): 152 catch no mutant, 1,006 are dominated by one other test, 441 are covered only jointly.
- After reading the test bodies: 86 delete verdicts (33 zero-catch, 53 dominated), about 4.1 s of 145.5 s summed test time. The main groups: 25 storage unit tests with an identical `_sqlite` twin, serde-derive and derived-trait re-tests of form and config structs, and near-copies in the same file. 1,513 keep verdicts; 536 of them inferred, not read one by one.
- The mutation data alone overstates redundancy: most tests outside the smallest set still guard what mutants cannot express (spec scenarios, serde attributes, HTTP contracts, edge cases).
- Side finding (scout): all 38 survivors are ticket-11 rows, none missing-test (15 low-value, 11 equivalent, 12 dead code); the one timeout is a hang that ticket 11 counted as caught.
- Graduated: [25](./25-grilling-act-on-redundant-tests.md), [26](./26-task-delete-dead-code-survivors.md), [27](./27-task-accept-known-survivors.md).

## Comments

- 2026-12-06: `assets/20-run/exclusions.py` calls `cargo_mutants_args()`, which the delete-field filter fix removed; run it at `2c629fe0`.
