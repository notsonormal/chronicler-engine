# `move_issue.py` finds an issue only in the status folders

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `find_issue` in `scripts/move_issue.py` search only the status folders, so that a file in `work/issues/assets/` never blocks a status move?

## Context

Source: `/retro` 2026-12-18 of the issue 100 session (main checkout session `01a28511-…`).

- **known** `find_issue` globs `work/issues/*/{number}-*.md` (`scripts/move_issue.py:40`), so it also matches `work/issues/assets/`. Its docstring says "in any status folder", and the module already imports `STATUS_FOLDERS` from `work_records`.
- **known** In the session, the research report `work/issues/assets/100-token-limits-research.md` made `python scripts/move_issue.py 100 in-progress` fail with "issue 100: expected one file, found work/issues/assets/100-token-limits-research.md, work/issues/pending/100-…". The agent moved the report into `work/issues/assets/100-output-room/` to go on.
- **inferred** The folder-per-issue convention for assets stays right. The script should not depend on it.

## Done when

1. `find_issue` searches only the folders in `STATUS_FOLDERS`.
2. A test in `scripts/tests/` puts a `<number>-*.md` file in `work/issues/assets/` and finds the issue.
3. `python build.py clippy` and the Python tests pass.
