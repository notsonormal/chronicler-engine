# Task: cut the waits in the browser tests

Type: task
Status: claimed
Blocked by: 01

## Question

How much browser time is waiting that the tests do not need: poll intervals that are too long, fixed sleeps, long timeouts, and CSS animations or transitions that a test waits out?

## Context

- Read the map's [Notes](../map.md#notes) first.
- **The page's own refresh timer, first.** The page asks the engine for changes every `data-poll-ms` milliseconds. `assets/index.html` sets 1000, and `pollIntervalMs()` in `assets/dashboard-screen.js` reads the attribute again on each tick [K, Go `229f16a`]. 139 tests raise it to 600000 with `slowTheTimer` or install a fake clock. The other 80 tests (103.6 test-seconds) run at 1 s, so they wait up to 1 s for each change that the engine makes, such as the end of a played turn [K for the counts, by a text search; I for the wait]. Give those tests a short interval, such as 50 ms, from the test support code, with no change to `assets/`. Keep 1 s in a test that checks the timing or counts the requests.
  - Report the CPU-seconds too: a short interval sends more requests.
  - `slowTheTimer` sends the main page through `route.fetch` in Node. Check whether an init script can set the attribute for less.
- Step 3 of go-port [ticket 36](../../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): the helpers in `tests/browser/support/screen.ts` use the default `expect.poll` backoff (100, 250, 500, 1000 ms). Try shorter intervals, such as 15, 30, 60, 120 ms.
- Also look for: `waitForTimeout` calls (3 at Go `346d68d`), waits that end on a timeout instead of a condition, and CSS animations or transitions in `assets/` that a test waits for. `assets/styles.css` already wraps its motion in `@media (prefers-reduced-motion: no-preference)` [K, Go `346d68d`], so Playwright's `reducedMotion: "reduce"` option may turn it off with no other change. If a test checks an animation, keep it for that test.
- Do not touch the mock `delay_ms` waits. [Ticket 08](08-task-replace-mock-delays-with-hold-gates.md) owns them.
- **The suite is split now** ([ticket 29](29-task-bring-the-split-suite-onto-the-current-branch.md)): most tests run on Lightpanda and the rest on Chromium. The browser step takes about 96 s and 170 CPU-seconds on a quiet machine [K], so measure against that. A helper must work on both browsers.
- Label: same coverage, unless turning off animations hides a check. Say which.
- `tsc --noEmit` reports one type error, at `dashboard_part2.spec.ts:522` [K, ticket 08]. Fix it here, because this ticket edits these files.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the gain of each kind of wait.
