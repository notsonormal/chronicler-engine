# Task: classify the 219 browser tests

Type: task
Status: claimed

## Question

Which of the 219 browser tests need a real browser, and which could run as Go HTTP tests or as Node unit tests of pure JavaScript, with the same checks?

## Context

- This is step 1 of the plan of go-port [ticket 38](../../go-port/issues/38-task-rebalance-browser-test-pyramid-after-switch.md), done now. The owner allowed experiment branches to edit the frozen shared files (map [Notes](../map.md#notes)), so the move can be tried before the switch in [ticket 13](13-task-move-server-only-browser-tests-out-of-the-browser.md).
- 134 of the 219 tests sit in five files: `dashboard_part1.spec.ts` (33), `dashboard_part2.spec.ts` (34), `story_log.spec.ts` (23), `screen.spec.ts` (22) and `screen_more.spec.ts` (22) [K, Go `346d68d`].
- The Go scenario tests in `internal/scenarios/` run more than 600 scenarios in about 11 s [K, ticket 38 context]. `internal/guardrails/speccov.go` lets only files in `tests/browser/` tag a `browser_*.md` scenario.

## Steps

1. Read each browser test and its scenario in `docs/specs/browser_*.md`.
2. Tag each test with one class:
   - `keep-browser`: it needs real layout, focus or selection, scroll, Idiomorph morphing in a live page, dialogs, keyboard handling, timers in the page, or a full user flow across tabs.
   - `go-http`: it checks server HTML, headers, form handling or state that a Go test can check through HTTP.
   - `node-unit`: it checks pure JavaScript logic that can be moved out of `assets/dashboard-*.js` without layout.
   - `merge`: it checks the same thing as another test and can fold into it.
3. Give each tag a one-line reason, and give the test's measured time from the baseline of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md) when it is ready (otherwise from a single JSON-reporter run).
4. Sum the browser time that each class would remove.
5. For [ticket 22](22-task-fold-browser-tests-that-share-setup.md) and [ticket 23](23-task-start-browser-tests-from-prepared-state.md): give each test a setup group (tests in one spec file that start from the same state), and mark the tests whose body builds state through the UI before the step that the scenario is about (for example: create a Game and play two turns, then check the story log).

## Done when

The table is in `../assets/browser-test-classes.md` (one row per test: file, line, scenario, class, reason, seconds, setup group, UI setup yes or no), with the sums, and the Answer gives the sums per class.
