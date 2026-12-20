# `build.py` skips `py-tests` when `work/` changes, even though `scripts/tests/` reads `work/` assets

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `build.py` keep skipping `py-tests` when only non-`scripts/` files change (such as `work/`, `src/`, or `data/`), or should the gate either run the affected Python path checks or decouple `scripts/tests/` from external paths?

## Context

Source 1: `/retro` 2026-12-15 of the `retro-192-193` batch run (sessions `e15a8df2` and `6a31e443`).
Source 2: `/retro` 2026-12-20 of the `new-worlds/integration` demo-track batch (sessions `9c2dc486`, `0a21db24`, and `47b1b1a1`).

- **Known:** `build.py:1232-1233` and `build.py:1304-1311` skip `py-tests` unless `build.py` or `scripts/` changed (`_PY_TEST_EXACT_PATHS = ("build.py",)`, `_PY_TEST_DIRS = ("scripts",)`).
- **Known (incident 1, `work/`):** Because `fcfb7922` (`7b17f560`) closed `prompt-evals` by moving files only under `work/`, its gate skipped `py-tests` and merged a broken `scripts/tests/test_eval_checkers.py:573` (`FileNotFoundError`) onto `main`.
- **Known (incident 2, `src/`):** Ticket 27 (`d22c0115`, session `0a21db24`) deleted `src/application/agents/options/prompt.rs` and `src/application/agents/options/types.rs`. Its full gate skipped `py-tests` and passed, leaving `scripts/eval/request_staleness.py:47-57` pointing at the deleted files. The failure surfaced only in a later slice (session `47b1b1a1`) that touched `scripts/` and triggered `scripts/tests/test_eval_loop.py:1041-1046` (`RequestStalenessTests.test_every_call_kind_and_repo_case_set_maps_to_existing_paths`).
- **Known:** `py-tests` takes about 22 to 67 s (`logs/build_20261215_232436_2443552.log`, `logs/build_20261220_135950_92327.log`), while `src/` and `work/` change on most commits.

## Options to decide

- **A.** Keep `py-tests` skipped on non-`scripts/` changes, and run fast, dedicated path checks on every gate: [ticket 199](./199-build-close-map-and-validator-check-scripts-work-paths.md) for `work/` paths in `scripts/`, plus a cheap check of `scripts/eval/request_staleness.py` paths (`test_eval_loop.RequestStalenessTests`, under 1 s) whenever `src/` or `data/` changes.
- **B.** Trigger `py-tests` in `build.py` when files under `work/wayfinder-maps/`, `work/_closed/`, `src/`, or `data/` are deleted or renamed (git status `D` or `R`).
- **C.** Stop `scripts/tests/` from asserting on `work/` assets directly (copy fixtures into `scripts/tests/`), and run only the staleness path check when `src/` or `data/` deletes or renames a file.
