# A passing `py-tests` run still prints script paths, request lines and `ResourceWarning`s

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can the Python tests that still print into a passing `py-tests` run capture their output, and can the quiet test cover the whole suite?

## Context

Source: `/retro` 2026-12-15 of the `retro-fixes-1215` batch run (coordinator session and its sub-agents). The reviewer of slice a (build ticket 188, which made the named error lines quiet) ran `python -m unittest discover scripts/tests` and found more output.

- **Known (re-run 2026-12-15 on the integration branch):** the run prints `ResourceWarning: unclosed database in <sqlite3.Connection ...>` for `scripts/trial.py:244`. The reviewer also saw `work/issues/ready/07-fix-it.md` and `work/issues/closed/107-big.md` (printed by `move_issue` in `scripts/tests/test_move_issue.py`), twelve `  POST /connections/set-narrator -> 200` lines and two `Wrote /tmp/.../compare.md` lines (`scripts/trial.py`, `scripts/tests/test_trial.py`).
- **Known:** `scripts/tests/test_py_tests_quiet.py` re-runs five named modules, so a new noisy module passes it. It adds about 3 s to `py-tests`.
- Build ticket 188 named only validator, `argparse`, `FAIL:` and `Asset not found` lines, so these were out of its scope.

## Done when

1. A passing `python build.py py-tests` prints no `ResourceWarning`, no path of a `move_issue` run, no `POST … ->` line and no `Wrote …` line. The tests that provoke them capture the output (`contextlib.redirect_stdout`, or close the database).
2. The quiet test covers every module of `scripts/tests/` (one discovery run), or is dropped for a cheaper guard that fails on a new noisy module.
