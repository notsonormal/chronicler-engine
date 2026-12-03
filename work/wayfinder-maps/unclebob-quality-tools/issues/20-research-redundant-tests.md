# Research: which tests catch no mutant that another test does not also catch

Type: research (AFK)
Status: claimed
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
