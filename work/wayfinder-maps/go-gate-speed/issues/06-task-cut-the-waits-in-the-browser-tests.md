# Task: cut the waits in the browser tests

Type: task
Status: open
Blocked by: 01

## Question

How much browser time is waiting that the tests do not need: poll intervals that are too long, fixed sleeps, long timeouts, and CSS animations or transitions that a test waits out?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Step 3 of go-port [ticket 36](../../go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): the helpers in `tests/browser/support/screen.ts` use the default `expect.poll` backoff (100, 250, 500, 1000 ms). Try shorter intervals, such as 15, 30, 60, 120 ms.
- Also look for: `waitForTimeout` calls (3 at Go `346d68d`), waits that end on a timeout instead of a condition, and CSS animations or transitions in `assets/` that a test waits for. `assets/styles.css` already wraps its motion in `@media (prefers-reduced-motion: no-preference)` [K, Go `346d68d`], so Playwright's `reducedMotion: "reduce"` option may turn it off with no other change. If a test checks an animation, keep it for that test.
- Do not touch the mock `delay_ms` waits. [Ticket 08](08-task-replace-mock-delays-with-hold-gates.md) owns them.
- Label: same coverage, unless turning off animations hides a check. Say which.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the gain of each kind of wait.
