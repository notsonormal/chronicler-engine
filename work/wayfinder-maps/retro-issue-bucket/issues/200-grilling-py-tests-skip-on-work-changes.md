# `build.py` skips `py-tests` when `work/` changes, even though `scripts/tests/` reads `work/` assets

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Should `build.py` keep skipping `py-tests` on `work/`-only changes (relying on ticket 199's validator check or decoupling `scripts/tests/` from `work/`), or run `py-tests` when `work/` files move or change?

## Context

Source: `/retro` 2026-12-15 of the `retro-192-193` batch run (sessions `e15a8df2` and `6a31e443`).

- **Known:** `build.py:1232-1233,1304-1311` skips `py-tests` unless `build.py` or `scripts/` changed (`_PY_TEST_EXACT_PATHS = ("build.py",)`, `_PY_TEST_DIRS = ("scripts",)`).
- **Known:** Because `fcfb7922` (`7b17f560`) closed `prompt-evals` by moving files only under `work/`, its gate skipped `py-tests` and merged a broken `scripts/tests/test_eval_checkers.py:573` (`FileNotFoundError`) onto `main`.
- **Known:** `py-tests` takes ~67 s (`logs/build_20261215_232436_2443552.log`), and `work/` changes on almost every issue, map, or wiki commit.

## Options to decide

- **A.** Keep `py-tests` skipped on `work/`-only changes and rely on [ticket 199](./199-build-close-map-and-validator-check-scripts-work-paths.md) (`validate_work_records.py`, ~3 s, runs in every gate) to catch broken `work/` paths in `scripts/`.
- **B.** Also trigger `py-tests` in `build.py` when files under `work/wayfinder-maps/` or `work/_closed/` move or change.
- **C.** Stop `scripts/tests/` from reading `work/` assets directly (copy or own the test fixture inside `scripts/tests/`).
