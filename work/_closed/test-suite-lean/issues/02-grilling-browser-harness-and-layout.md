# Decide browser harness trade-offs and `layout.rs`

Type: grilling (HITL)
Status: resolved

## Question

Beyond zero-trade-off runner batching (covered in [Consolidate Tier-2 browser runners into balanced buckets](04-task-batch-tier-2-browser-runners.md)), which browser-harness speed trade-offs and `layout.rs` changes do we accept?

Specifically, settle:

1. **`assert_screen_converged()` (245 sweeps, 6–8+ HTTP fetches after every check):** Keep it mandatory on every check, skip it automatically on pure-CSS (`layout.rs`) and pure-JS checks (making it opt-in or tier-scoped), or make it lighter (skip the full `GET /` shell re-fetch and random `60–140 ms` retry sleep when the stub poll timer is paused)?
2. **Tier-3 full-stack isolation (18 tests, 5.69 s avg, 102.5 CPU-test-s):** After misplaced Tier-3 tests are cut/demoted, should the remaining Tier-3 journeys keep one fresh `TestServer` + Chromium per test, or share one `TestServer` + `SharedBrowser` per module (isolating via fresh `POST /games`)?
3. **`tests/browser/stub/layout.rs` (23 untagged CSS/computed-style checks, 35.6 s) and the 6 layout checks currently inside `browser_*.md`:** Keep all 29 layout checks in the default `browser` gate, trim them to high-value visual invariants (dropping low-signal CSS checks), or move layout checks into a separate opt-in step outside the default gate?
4. **Per-check stub overhead & timing cleanups to bundle in the graduated build ticket:**
   - Reusing one resettable `StubServer` per runner bucket (8 servers instead of 236 port-locked TCP binds/teardowns), and reusing or speeding up `open_page`.
   - Initializing `StubServer` with a paused poll interval (`data-poll-ms="3600000"`) so `start_current` skips `stop_page_timer`'s synchronous 100 ms sleep.
   - Making `wait_for_story_log` opt-in in `SharedBrowser::open_page` for checks that never inspect `#story-log`.
   - Replacing `failure_display.rs:988` (`16.43`, 5.65 s, 34 `load_screen_now` round-trips coupled to `data/settings.json`) with 1–2 representative longest-sentence checks per viewport.
   - Lowering `wait.rs` 200–500 ms poll intervals to 25–50 ms and replacing the 5 remaining `tokio::time::sleep` calls (`2,000 ms` total) with event/counter waits where kept.
   - Adding a `#[must_use]` / `Drop` guard on `StubRunner` (`tests/browser/stub/support.rs`) so omitting `runner.finish().await` in a `runners.rs` batch cannot silently drop caught check failures (surfaced in the retro of [ticket 04](04-task-batch-tier-2-browser-runners.md)).

## Context

- Read [integration and browser test review, 2026-12-13](../../../wiki/reports/test-suite-review-2026-12-13.md), `tests/browser/stub/support.rs`, `tests/test_utils/browser.rs`, `tests/test_utils/convergence.js`, `tests/test_utils/screen.rs`, `tests/test_utils/wait.rs`, and `tests/browser/stub/layout.rs`.
- Coordinate with [The turn flow](../../../wayfinder-maps/turn-flow/map.md) if `tests/browser/stub/failure_display.rs` or `action_controls.rs` is being edited concurrently.
- Use `/grilling`. The owner answers for themselves.

Done when each question has an owner answer under `## Answer` and the browser-harness build ticket is added to the map.

## Answer

Owner decisions on 2026-12-13 (an `/lplan` session), made on a phase measurement of `main@deea8b63` taken the same day by a scout in a scratch worktree, under load from two parallel builds. Data: `tmp/scratch-02-measure/` in the main checkout (`timing-canonical/{checks.log,batches.log,tier3.log}`, `report-tables.txt`).

**Measured.** Tier 2 (245 checks, 467.6 test-s): page open 62.5 % (`new_page` 24.0 %, `goto` 16.6 %, the first `count()` in `wait_for_story_log` 14.6 %, `wait_for_screen_current` 5.8 %), check body 27.3 %, `assert_screen_converged()` 8.1 % (1.2 iterations mean), `StubServer::start` 1.1 %, page close 1.0 %. Chromium launch 2.5 s and close 0.66 s per batch. `layout.rs` (23 checks, 35.1 test-s): page open 79.3 %, body 7.9 %, convergence 9.5 %. Tier 3 (38 tests, 390.9 test-s): body 39.5 %, server ready 26.4 % (wait until `/` answers 1.63 s mean, `inject_mock_connections` 1.08 s mean), Chromium launch 19.1 %, close 4.6 %, convergence 2.2 %; 31.6 % of tier 3 sat in poll sleeps. 16.43 (`failure_display.rs`) took 5.8 s, 4.5 s of it in its body. Tier 3 had grown from 18 to 38 tests, 20 of them in `tests/browser/rewrite.rs`.

1. **`assert_screen_converged()` stays mandatory and unchanged** on every check (8 % of tier 2).
2. **One page per stub batch, one `StubServer` per check.** Each check navigates the shared page to its own stub URL (its own port, so its own origin and `sessionStorage`); viewport and emulated media are reset between checks; a check that adds page-level listeners or routes keeps a fresh page. Kept only if measured faster.
3. **Tier 3 batches share one Chromium; each test keeps its own `TestServer`.** No engine sharing (Settings, Connections, role health and Autoplay runs are engine-wide).
4. **Mock connections are seeded into the DB file before the engine starts**, replacing the 4 HTTP calls of `inject_mock_connections`. `integration_test_standards.md` rule 2 becomes "seed before start, never while it runs".
5. **All 23 `layout.rs` checks stay in the default `browser` step**, untrimmed.
6. **Wait helpers poll at 25 ms** (not 100–500 ms), chiefly `wait_for_status_ready` and slow `wait_for_condition_async` callers. Also try one in-page wait after `goto` instead of `wait_for_story_log` + `wait_for_screen_current`, and drop the 100 ms `stop_page_timer` pause. Each timing change is kept only with a measured gain.
7. **16.43 checks the longest sentence of each failure kind per viewport**, not all 34; the scenario text in `browser_dashboard.md` changes to match, and the check stops depending on the connection count of `data/settings.json`.
8. **`StubRunner` gets a drop guard** that panics when it is dropped without `finish()`.
9. **One build ticket applies 2–4 and 6–8** with before/after measurement: [Speed up the browser harness](12-task-speed-up-the-browser-harness.md). The 20 Rewrite tier-3 tests are added to the scope of [Decide which browser scenarios to cut or re-tier](11-grilling-browser-suite-pruning.md). Estimated (inferred, sum of targeted phases): about 30 % fewer browser test-seconds, `browser` from ~200 s to ~140 s.
