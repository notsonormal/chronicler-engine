# Speed up the browser harness

Type: task (AFK)
Status: claimed
Blocked by: 02

## Question

Apply answers 2–4 and 6–8 of [Decide browser harness trade-offs and `layout.rs`](02-grilling-browser-harness-and-layout.md), keeping each timing change only with a measured gain.

## Scope

- **Stub page reuse (answer 2):** `StubRunner` (`tests/browser/stub/support.rs`) opens one page per batch and navigates it to each check's own `StubServer` URL; reset viewport and emulated media between checks; a fresh page for a check that adds page-level listeners or routes. Keep one `StubServer` per check.
- **Tier-3 shared Chromium (answer 3):** group tier-3 tests into balanced batch tests that share one browser, each test keeping its own `TestServer` (`tests/test_utils/browser.rs` `with_test_page`, `tests/test_utils/server.rs`). Keep failures per test visible, as `StubRunner` does.
- **Seed mock connections before start (answer 4):** replace `inject_mock_connections`' HTTP calls by writing the connections into the DB file before the engine process starts; update `integration_test_standards.md` rule 2.
- **Waits (answer 6):** 25 ms polls in `tests/test_utils/wait.rs` and its callers; try one in-page wait after `goto` in `SharedBrowser::open_page`; drop the 100 ms pause of `stop_page_timer`. Revert any that does not measure faster.
- **16.43 (answer 7):** `tests/browser/stub/failure_display.rs` check of browser_dashboard.md 16.43 uses the longest sentence of each failure kind per viewport; edit the scenario text to match. Coordinate with [The turn flow](../../turn-flow/map.md) worktrees if they edit `failure_display.rs`.
- **`StubRunner` drop guard (answer 8).**
- Update `tests/STRATEGY.md` "Stub-tier shape" and `integration_test_standards.md` where they describe the changed shapes.

## Baseline

Phase timings of `main@deea8b63`: `tmp/scratch-02-measure/` in the main checkout (see ticket 02 answer). Compare the same phases after the change, and record load averages, since other builds share the 3-CPU host.

## Done when

- `python build.py browser` passes; the resolution comment gives before/after phase totals and the `browser` step wall time, with load averages.
- `/simple-after-plan` ran before reporting done.
