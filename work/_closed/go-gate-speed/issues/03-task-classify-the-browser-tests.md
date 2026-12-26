# Task: classify the 219 browser tests

Type: task
Status: resolved

## Question

Which of the 219 browser tests need a real browser, and which could run as Go HTTP tests or as Node unit tests of pure JavaScript, with the same checks?

## Context

- This is step 1 of the plan of go-port [ticket 38](../../../wayfinder-maps/go-port/issues/38-task-rebalance-browser-test-pyramid-after-switch.md), done now. The owner allowed experiment branches to edit the frozen shared files (map [Notes](../map.md#notes)), so the move can be tried before the switch in [ticket 13](13-task-move-server-only-browser-tests-out-of-the-browser.md).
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

## Answer

The table of all 219 tests is in [browser-test-classes.md](../assets/browser-test-classes.md): file, line, scenario, class, reason, seconds, setup group and UI setup, with the setup groups, the unsure calls and the readers' notes. Go `346d68d`.

**Seconds are `pending`.** Ticket 01 had written no per-test times (`~/.local/share/chronicler-evidence/go-gate-speed/` did not exist), and I did not run the suite. Every seconds cell is `pending`, so the browser time that each class removes is not summed yet. Join the table with the per-test times of ticket 01 on file and line to get it.

Counts per class [inferred: from reading the test bodies, nothing was run]:

| class | tests | of which unsure (`?`) | seconds |
|---|---|---|---|
| keep-browser | 209 | 20 | pending |
| go-http | 1 | 1 | pending |
| node-unit | 2 | 2 | pending |
| merge | 7 | 5 | pending |

- **Little moves out of Chromium.** Only 10 of 219 tests (4.6 %) are not `keep-browser`, and 7 of those 10 are `?`. Nearly every test checks what the page does: live morphs, focus, dialogs, held in-flight requests, `MutationObserver` counts, fake clocks, geometry. Go scenarios already cover the server half of many of them. This is smaller than the 61 % that go-port ticket 38 guessed for the five big files. Ticket 13 should expect a small saving from the class move.
- **`go-http`:** `dashboard_part2.spec.ts:1545` (scenario 69), unsure. `internal/scenarios/dashboard_controls_test.go:88` already asserts the busy fragment; only the Stop button `title` is missing there.
- **`node-unit`:** `slash_menu.spec.ts:48` (`slashMatchesFor`) and `triggers.spec.ts:88` (`slugKeyFromName`). Both are pure but sit in scripts without exports, so they need an extraction.
- **`merge`:** `dashboard_part1.spec.ts:85`, `dashboard_part2.spec.ts:868` and `:983`, `games.spec.ts:967`, `story_log.spec.ts:92` and `:484`, `personas.spec.ts:88`.
- **Possible `go-http` with a coverage trade (not counted above):** 20 `keep-browser ?` rows are mostly server HTML with a click path. Most have a Go scenario for the server half. The four rewrite panel tests (`rewrite.spec.ts:284`, `:344`, `:501`, `:619`) are the largest block. They are listed in the Findings of the assets file. At most 30 of 219 tests could leave Chromium if the owner accepts all of them.
- **UI setup (ticket 23):** 78 tests `yes`, 141 `no`. Seeding by POST, `prepareData` and sqlite does not count as UI setup. It is concentrated in `rewrite.spec.ts` (13 of 14), `dashboard_part2.spec.ts` (12), `story_log.spec.ts` and `screen_more.spec.ts`.
- **Setup groups (ticket 22):** 74 groups of one file and one start state. 44 of them hold two or more tests, and those hold 189 tests. 126 tests are both `UI setup: no` and in a group of two or more: the safest folds. Biggest groups: `screen_more.spec.ts` (15), `dashboard_part1.spec.ts` (10, 7, 6), `dashboard_part2.spec.ts` (10, 7), `screen.spec.ts` (10), `slash_menu.spec.ts` (7), `characters.spec.ts` (6). The labels were capped at about 8 per file, so some groups are loose (scripts differ in text or count inside them); read the test bodies before a fold.
- **Tests I was unsure of** (full list under Unsure in the assets file): `dashboard_part2.spec.ts:1545` (go-http), `:868` (merge), `:717`; `dashboard_part1.spec.ts:85` (merge), `:138`, `:187`; `dashboard.spec.ts:92`, `:106`; `swipes.spec.ts:4`; `llm_messages.spec.ts:83`; `options.spec.ts:38`, `:90`; `games.spec.ts:522`, `:967` (merge); `settings.spec.ts:129`; `screen.spec.ts:586`, `:994`; `rewrite.spec.ts:284`, `:344`, `:501`, `:619`, `:689`; `story_log.spec.ts:484` (merge); `personas.spec.ts:88` (merge); `characters.spec.ts:106`; `slash_menu.spec.ts:48` and `triggers.spec.ts:88` (node-unit); `prompt_presets.spec.ts:16`.
- **Checks on the tags:** I read the 25 tests of `characters`, `personas`, `worlds`, `slash_menu`, `prompt_presets` and `triggers` myself, and checked the one `go-http` tag against its Go scenario and the `?` rows against their reasons. I did not re-read the other 194 bodies; sub-agents classified them, and a wrong `go-http` is unlikely there because only one test has that tag.

## Comments

**2026-12-21, independent review of the classes** (a `reviewer` sub-agent, read-only, 25 random clean `keep-browser` rows and 5 fold groups):

- The full-move count holds: 1–2 of 25 rows leave Chromium entirely (4–8 %), in line with the table's 4.6 %. No reason in the table was wrong about the test body.
- But 5 of 25 (20 %, 95 % interval about 9–39 %) would shrink to a Go HTTP test plus one small browser check, because a named Go test already covers the server half: `dashboard_part2:928`, `options:64` (same argument as `dashboard_part2:1545`), `prompt_presets:68`, `triggers:12`, `worlds:18`. They cluster in the panel and editor files (`characters`, `games`, `llm_messages`, `options`, `personas`, `prompt_presets`, `room`, `settings`, `triggers`, `worlds`): 36 % there, 7 % elsewhere. Inferred over the table: about 24–38 tests could shrink. The saving comes from merging their small browser remainders into sibling tests, not from the move itself.
- Folds: about 55–70 % of the 126 "safe to fold" tests really fold (71 have no custom Mock script, no `prepareData` and no write call; inferred by a regex). A Mock script is fixed per engine process and read in order, so tests with different scripts cannot share an engine. Tests with `page.route` fakes or open dialogs need a new page, but can share the engine. A fold into a serial block gives up the 2-worker parallelism.

**2026-12-21, seconds filled in** (from the baseline of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md); test seconds, so divide by 2 workers for wall time): `keep-browser` 280.1 (its 20 unsure rows 27.7), `merge` 9.4, `node-unit` 2.2, `go-http` 0.7; total 292.3. The 10 tests that can leave Chromium are worth about 6 s of wall time at most, and the 20 unsure rows about 14 s more. The 78 tests with UI setup take 123.7.
