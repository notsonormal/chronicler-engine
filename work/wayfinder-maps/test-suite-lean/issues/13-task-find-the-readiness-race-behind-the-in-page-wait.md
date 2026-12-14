# Find the readiness race behind the dropped in-page wait

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Why does `check_each_request_carries_the_game_the_page_shows` (tests/browser/stub/) fail about half the time when the page-open wait is one in-page script instead of `wait_for_story_log` plus `wait_for_screen_current`? Fix the cause, then try the in-page wait again.

## Context

- [Speed up the browser harness](12-task-speed-up-the-browser-harness.md), `## Answer`: the in-page wait cut the page-open wait from about 47 ms to about 20 ms per check (about 8 % of one batch), but the check's click on `.delete-btn` timed out after 30 s in 2 of 4 runs. It passed 6 of 6 runs with the old wait, so the change was reverted. The cause was not found.
- Inferred, not checked: a page or check that is ready by one wait's definition and not by the other's is a race a player could also hit.
- Decision behind it: answer 6 of [Decide browser harness trade-offs and `layout.rs`](02-grilling-browser-harness-and-layout.md) (each timing change kept only if measured).

## Done when

- The resolution names the cause, and the fix if the page or the check was wrong.
- The in-page wait is kept only if the check passes 10 of 10 runs and the stub tier is measured faster; otherwise the resolution says why not.
- `python build.py browser` passes.

## Answer

**Cause:** The race lives in the check (`tests/browser/stub/game_header.rs`), not in the page-open wait or production JS.

1. `run_checks` starts `check_each_request_carries_the_game_the_page_shows` with `StubActionOutcome::Pending`.
2. Submitting `#command-form` sends `POST /action/check`. The stub layer records `X-Chronicler-Game` before the handler runs (`tests/test_utils/stub_request_layers.rs`), and the handler sets `StubStatus::Pending` and bumps the revision (`tests/test_utils/stub_server.rs`).
3. On `htmx:afterRequest`, `assets/dashboard-screen.js` clears `dataset.revision` and calls `askNow()`, which fetches `/changes` and `/screen` and morphs `#story-log`.
4. `NarrationLogTemplate` (`src/adapters/driving/http/templates.rs`) renders `.delete-btn` on the last entry and then appends `<div class="pending-row" id="pending-row">` after the entry loop as the last child of `#story-log` (Scenario 30.35 of `docs/specs/browser_story_log.md` and Scenario 16.89 of `docs/specs/browser_dashboard.md`).
5. `check_each_request_carries_the_game_the_page_shows` polled the stub's recorded header and immediately clicked `"#story-log .log-entry:last-child .delete-btn"` (written before `#pending-row` existed). Whenever `/screen` morphed `#pending-row` into `#story-log` before Playwright resolved/clicked the selector, `#pending-row` became `:last-child`, `#story-log .log-entry:last-child .delete-btn` matched 0 elements (`#story-log .delete-btn` still matched 1 element), and `.click(None)` timed out at 30 s because the stub stays in `StubStatus::Pending`.
6. No production code is affected: `assets/` JS and CSS never select `.log-entry:last-child` (`assets/dashboard-story-log.js` indexes `.log-entry` elements directly).
7. Changing `show_stub` from ~47 ms to ~20 ms only shifted the request timing relative to the 100 ms `screenTick` and 25 ms `POLL_INTERVAL`; instrumented runs with the original `wait_for_story_log` + `wait_for_screen_current` wait also reproduced the exact same `#pending-row` timeout (1 of 4 runs failed identically).

**Fix:** In `tests/browser/stub/game_header.rs` (`check_each_request_carries_the_game_the_page_shows`), wait for `#pending-row` (`wait_until_visible(&page, "#pending-row", Duration::from_secs(5)).await`) followed by `wait_for_screen_current(&page).await` after `/action/check` arrives so the morph settles before clicking, and select `"#story-log .delete-btn"` (matching `tests/browser/rewrite.rs`, since `NarrationLogTemplate` renders `.delete-btn` only on the last entry).

**Re-try and measurement (10 of 10 runs, in-page wait vs original wait):**

- With the fix and a single in-page readiness wait in `SharedBrowser::show_stub`, `run_stub_batch_7` passed **10 of 10** runs (nextest durations `18.857s`–`31.263s`; `uptime` load `7.48, 9.80, 9.75` before to `6.57, 5.60, 7.04` after).
- Stub-tier wall time (`python build.py test-pattern run_stub_batch --test-target browser`, 8 batches, with the fix applied):
  - **Before** (original `wait_for_story_log` + `wait_for_screen_current`): `78.198 s` (load `6.78 -> 10.60`), `79.666 s` (load `10.60 -> 10.43`), `72.012 s` (load `8.28 -> 6.98`); `Build slot: free.` on all three.
  - **After** (single in-page wait): `87.363 s` (load `6.55 -> 8.92`, `Build slot: free.`), `102.076 s` (load `8.92 -> 11.84`, concurrent worktree builds), `90.816 s` (load `9.01 -> 9.40`, `Build slot: free.`).
- **Outcome:** The in-page wait was **reverted** because the stub tier did not measure faster (once `POLL_INTERVAL` is 25 ms and stub pages are reused, the two-check open wait is already fast and the in-page wait added ~10–15 s under comparable load). Only the `tests/browser/stub/game_header.rs` fix is kept.
- **Merge note:** `main@c24f2db2` (`pending-log-entries`) subsequently removed `#pending-row` and switched `check_each_request_carries_the_game_the_page_shows` to `StubStatus::Idle` + `load_screen_now`, so the merge dropped the `#pending-row` wait while keeping `#story-log .delete-btn`.
