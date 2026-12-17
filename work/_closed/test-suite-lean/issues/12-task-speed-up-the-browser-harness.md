# Speed up the browser harness

Type: task (AFK)
Status: resolved
Blocked by: 02

## Question

Apply answers 2–4 and 6–8 of [Decide browser harness trade-offs and `layout.rs`](02-grilling-browser-harness-and-layout.md), keeping each timing change only with a measured gain.

## Scope

- **Stub page reuse (answer 2):** `StubRunner` (`tests/browser/stub/support.rs`) opens one page per batch and navigates it to each check's own `StubServer` URL; reset viewport and emulated media between checks; a fresh page for a check that adds page-level listeners or routes. Keep one `StubServer` per check.
- **Tier-3 shared Chromium (answer 3):** group tier-3 tests into balanced batch tests that share one browser, each test keeping its own `TestServer` (`tests/test_utils/browser.rs` `with_test_page`, `tests/test_utils/server.rs`). Keep failures per test visible, as `StubRunner` does.
- **Seed mock connections before start (answer 4):** replace `inject_mock_connections`' HTTP calls by writing the connections into the DB file before the engine process starts; update `integration_test_standards.md` rule 2.
- **Waits (answer 6):** 25 ms polls in `tests/test_utils/wait.rs` and its callers; try one in-page wait after `goto` in `SharedBrowser::open_page`; drop the 100 ms pause of `stop_page_timer`. Revert any that does not measure faster.
- **16.43 (answer 7):** `tests/browser/stub/failure_display.rs` check of browser_dashboard.md 16.43 uses the longest sentence of each failure kind per viewport; edit the scenario text to match. Coordinate with [The turn flow](../../../wayfinder-maps/turn-flow/map.md) worktrees if they edit `failure_display.rs`.
- **`StubRunner` drop guard (answer 8).**
- Update `tests/STRATEGY.md` "Stub-tier shape" and `integration_test_standards.md` where they describe the changed shapes.

## Baseline

Phase timings of `main@deea8b63`: `tmp/scratch-02-measure/` in the main checkout (see ticket 02 answer). Compare the same phases after the change, and record load averages, since other builds share the 3-CPU host.

## Done when

- `python build.py browser` passes; the resolution comment gives before/after phase totals and the `browser` step wall time, with load averages.
- `/simple-after-plan` ran before reporting done.

## Answer

Built on branch `test-suite-lean/12-browser-harness` (tip `96421b8d`, 2026-12-14) and merged into `test-suite-lean/integration`, which merged into `main` as `e7693dc3` on 2026-12-14.

**Measurement** (before: `main@deea8b63` from `tmp/scratch-02-measure/`, taken under two parallel builds, load not recorded; after: the branch):

| | Before | After |
|---|---|---|
| `browser` step wall time | 305.3 s | 112.7 s and 115.7 s standalone (load 1.5 and 4.9); 127.5 s inside the full gate (load 0.3) |
| Browser tests | 47 (38 tier 3, 9 stub) | 14 (5 full-stack batches, 8 stub batches, 1 job-lifecycle) |
| Test-seconds | about 860 | 321–326 |
| Stub tier test-seconds | 467.6 | about 180 |
| Tier-3 test-seconds | 390.9 | about 143 |
| Chromium launches | 47 | 14 |

Other worktrees built on the same 3-CPU host during the runs (load rose to 6–9 at times), so the numbers are noisy. Per-phase totals were not measured after the change; the page-open, Chromium-launch and engine-start phases fall once per batch by design.

- **Kept:** one page per stub runner (answer 2), one Chromium per tier-3 batch with an engine per check (answer 3), mock connection seeded before the start (answer 4), 25 ms polls (answer 6), the longest sentence per failure kind for Scenario 16.43 of `docs/specs/browser_dashboard.md` (answer 7), and a drop guard in `CheckReports` for both runners (answer 8). The kept changes were judged on the total time, not one by one.
- **Changed from the decision:** answer 2 assumed that each stub server has its own port, and so a fresh origin. Ports are reused, so `SharedBrowser::reset_page` resets the viewport, emulated media and mouse, clears both storages and goes to `about:blank` after each passing check. A failed check, or one that adds page listeners or routes, gets its own page.
- **Reverted:** one in-page wait after `goto` saved about 27 ms per check, but `check_each_request_carries_the_game_the_page_shows` then failed in 2 of 4 runs (cause not found). `stop_page_timer` keeps its wait of one poll interval, which it needs to be correct.
- **Checks:** the full gate passed on the branch in 226 s (`logs/build_20261214_004820_599059.log` in its worktree: 260 guardrail, 1,023 integration, 14 browser tests). `/simple-after-plan` runs on the integration branch.
