# Skip `py-tests` and `pi-tests` in the gate when their files did not change, and hoist `LiveUse.read()`

Type: task (AFK)
Status: resolved
Blocked by: 03

## Question

Implement the owner's 2026-12-13 Option A decision so normal Rust/HTML/JS/docs builds stop paying 31–99 s for developer-tooling tests when no tooling files changed, and stop `scripts/remove_worktrees.py` from rescanning `/proc` inside its loops:

1. **Auto-skip `py-tests` in the gate when no Python tooling changed:** In `build.py` (full gate and `--no-browser`), check changed files across uncommitted/untracked changes (`git status --porcelain`) plus commits on the branch relative to `main` (`git diff --name-only main...HEAD`, when not on `main`). Skip `py-tests` with a clear one-line report-only note (e.g. `skipped: no build.py or scripts/ changes`) unless `build.py` or anything under `scripts/` changed. If `git` fails for any reason, fail safe and run `py-tests`. Calling `python build.py py-tests` directly always runs unconditionally.
2. **Auto-skip `pi-tests` in the gate when `.pi/` did not change:** Apply the same fail-safe changed-files check for `pi-tests` against `.pi/`. Calling `python build.py pi-tests` directly always runs unconditionally.
3. **Hoist `LiveUse.read()` in `scripts/remove_worktrees.py`:** Move `LiveUse.read()` (`scripts/remove_worktrees.py:345,387,400`) once before the worktree/target loops in `main()` so gate step 2 (`Removing safe worktrees...`) scans `/proc/*/cwd` and `/proc/*/fd/*` once instead of up to 16 times per run.
4. **Tests & docs:** Add unit tests in `scripts/tests/` covering both the changed-files skip/run/fail-safe branches in `build.py` and the hoisted `LiveUse.read()` call count in `test_remove_worktrees.py`. Update `ENVIRONMENT.md` or `build.py --help` text where it describes `py-tests` / `pi-tests` in the gate.

## Context

- Blocked by [ticket 03](03-task-build-py-compile-slot-and-py-tests.md) because both edit `build.py`.
- Profiled on 2026-12-13 ([integration and browser test review, 2026-12-13](../../../wiki/reports/test-suite-review-2026-12-13.md)): `scripts/tests/` holds 1,107 tests across 40 files (30.6 s uncontended, 94–102 s under host load), led by `test_machine_slot.py` (11.1 s / 19.2 s) and `test_remove_worktrees.py` (8.1 s / 45.6 s).
- Owner decision (2026-12-13): these are developer/CI tooling tests, not Chronicler Engine product tests, and should not run on every normal build; Option A (auto-skip unless changed) was chosen over Option B (on-demand only) so script edits are still caught automatically by the gate before merge.
- Run `/simple-after-plan` before reporting done.

## Done when

- On a branch with no `build.py` / `scripts/` changes, `python build.py --no-browser` skips `py-tests` (`0 s`) and logs why; on a branch touching `build.py` or `scripts/`, the gate runs `py-tests` automatically.
- Same behaviour for `pi-tests` against `.pi/`.
- `python build.py py-tests` and `python build.py pi-tests` always run unconditionally when invoked directly.
- `scripts/remove_worktrees.py` calls `LiveUse.read()` once per `main()` run instead of inside loops.
- Unit tests cover the new skip/run/fail-safe logic and `LiveUse.read()` hoisting, and `python build.py py-tests` plus the full gate pass.

## Answer

Merged to `main` at `de4045dd` (2026-12-13, commits `1865e11f` and `2fab1550` from branch `test-suite-lean/07-skip-py-pi-tests`):

1. **Auto-skip `py-tests` and `pi-tests` in the gate (`build.py`):** Added `_git_output`, `_parse_porcelain_z`, `_changed_files`, `_any_path_matches`, and `_gate_check_step`. Gate runs (`python build.py`, `--no-browser`, `--coverage`) check `git status --porcelain -z` (handling leading spaces and both paths of `R`/`C` entries) plus `git diff --name-only --no-renames -z main...HEAD` when `HEAD` is not `main`. `py-tests` skips with `Skipping Python tests (no build.py or scripts/ changes; run 'python build.py py-tests')` unless `build.py` or `scripts/` changed, and `pi-tests` skips with `Skipping pi extension tests (no .pi/ changes; run 'python build.py pi-tests')` unless `.pi/` changed. Any `git` failure fails safe and runs both suites. Direct `python build.py py-tests` and `python build.py pi-tests` always run unconditionally.
2. **Hoisted `LiveUse.read()` (`scripts/remove_worktrees.py`):** Called `live = LiveUse.read()` once before the worktree and target loops in `main()` and passed `live` to `refusal(...)` and both `prune_target(...)` call sites, cutting `remove-worktrees` in the gate to `2.93–3.25 s`.
3. **Tests and docs:** Added skip/run/fail-safe, porcelain, rename, and branch-diff unit tests in `scripts/tests/test_build_cli_gate.py`, added `test_live_use_read_is_called_once_across_worktrees_and_targets` in `scripts/tests/test_remove_worktrees.py`, updated `build.py` module docstring and `--help` text, and added the rationale and 2026-12-13 timing measurement to `ENVIRONMENT.md`.

### Verification logs

- **Full gate (`python build.py`, commit `2fab1550`):** `logs/build_20261213_194329_36121.log` — 19/19 steps passed (`Total: 339.52s`): `remove-worktrees` `3.25 s`, `py-tests` ran automatically (`37.64 s`, 1,133 passed) because `build.py`/`scripts/` changed, `pi-tests` skipped in `0 s` with note, `guardrails` `260 passed`, `integration` `1,006 passed`, `browser` `26 passed`.
- **Direct unconditional runs:** `python build.py pi-tests` (`logs/build_20261213_192536_4165744.log`, `1.57 s`) and `python build.py py-tests` (`logs/build_20261213_192645_4174398.log`, `43.19 s`, 1,133 passed).
