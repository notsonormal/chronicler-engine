# Task: fold browser tests that share setup into fewer tests

Type: task
Status: resolved
Blocked by: 01, 03

## Question

How much browser time does it save to fold tests that start the same way into one test with steps, so that one engine and one page serve several checks, with each check kept?

## Context

- Read the map's [Notes](../map.md#notes) first. The fixed cost per test was about 460 ms mean, about 50 s of wall time [K, [browser speed research](../../../wayfinder-maps/go-port/assets/browser-speed-research.md), at Go `dfdd654`]. Fewer tests remove that cost at its cause instead of hiding it (second opinion, pre-mortem, 2026-12-21).
- [Ticket 03](03-task-classify-the-browser-tests.md) groups the tests that share setup. Fold within one spec file first. Use Playwright's `test.step` so a failure still names the check, and keep each scenario tag (`internal/guardrails/speccov.go` reads the tags).
- Ticket 03's Comments: about 55–70 % of its 126 "safe to fold" tests really fold. A Mock script is fixed per engine process and read in order, so tests with different scripts cannot share an engine (unless [ticket 08](08-task-replace-mock-delays-with-hold-gates.md)'s control listener can also load a script). Tests with route fakes or open dialogs share the engine but need a new page. A serial block gives up parallelism across the 2 workers: measure that too.
- **Try copies as well as sharing** (owner, 2026-12-21). Folding makes tests run one after another on one engine, and a later check can then depend on what an earlier one left behind. The other way: build the shared start once, copy the SQLite file at that point, and let each test go on from its own copy with its own engine. That keeps the tests apart and keeps both workers busy, but it pays the engine start each time. Copy the database safely (for example `VACUUM INTO`), because a plain file copy of an open database can be torn. A copy cannot hold a running Job or an open dialog. Measure both ways on the same group of tests. [Ticket 23](23-task-start-browser-tests-from-prepared-state.md) uses the same copying for states that are made before the suite starts.
- This ticket owns the 7 `merge` rows of ticket 03's table.
- The trade: a failure in an early step hides the later checks of the same test, and a check may depend on state an earlier step left. Label it a **coverage trade** if any check now runs on a state that differs from its old fresh start; say which.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the test count before and after.

## Answer

**Drop (coordinator, 2026-12-23).** Folding would save about 3.5 to 4.4 s of wall time in practice: a pilot of 11 tests saved 0.5 ± 0.6 s, and only 55–70 % of the 74 tests are likely to fold [I]. That is under the limit of about 5 s. It is also a coverage trade: later checks would run on a state that earlier ones left, and a failed step hides the later ones. The copies of a database that the owner suggested do not help either: they save setup, not the engine start, and [ticket 23](23-task-start-browser-tests-from-prepared-state.md) shows that the setup is small now. They were not measured. Pilot branch: `speed/fold-pilot` (`3255b70`), not merged. The sizing and the pilot are in the Comments.

## Comments

### Sizing and pilot (the ticket stays open: the coordinator decides)

Per-test times: median of the 5 runs of `d1a3fbd` in `~/.local/share/chronicler-evidence/go-gate-speed/engine-start/final-merged/`. 219 tests on 2 workers, about 82 s and 173 CPU-s [K].

**Upper bound on paper.** All 44 setup groups fold: 145 tests go, 33.7 test-s of fixed cost, 16.9 s of wall. Folding only the tests with no UI setup that stay in the browser: 102 tests in 28 groups, 74 go, 16.9 test-s, **8.5 s** [I].

**Pilot.** Branch `speed/fold-pilot`, commit `3255b70`, pushed. 11 tests became 2 tests with `test.step` (all 7 of `slash_menu.spec.ts`, and scenarios 2, 3, 5 and 6 of `browser_screen.md`). 219 → 210 tests. No assertion removed. The two spec files passed 5 times in a row (`--repeat-each=5`, 100 passed), and all 16 benchmark runs passed. Public check: no finding.

4 clean rounds, A = `d1a3fbd`, B = pilot (`fold/pilot-clean/`):

| measure | A, median | B, median | B − A within each round | mean | at equal CPU use of others |
|---|---|---|---|---|---|
| wall s | 82.1 | 81.4 | −0.7, +1.3, −1.5, −1.0 | −0.5 ± 0.6 | −0.6 ± 0.6 |
| CPU s | 173.4 | 172.9 | +1.0, −2.7, −2.8, −0.9 | −1.4 ± 0.9 | −1.2 ± 0.9 |

The two files went from 12.4 to 10.8 test-s (−1.66). The paper figure for these tests was 1.61 test-s. A first set (`fold/pilot/`) ran beside heavy other work (one run at 110 s): −3.0 ± 0.8 s wall at equal load. That is more than the tests themselves can save, so I do not use it.

**Scaled to the 74 tests** (× 10.5, by fixed cost) [I]:

| count | all 74 go | 55–70 % fold, as the Comments of ticket 03 expect |
|---|---|---|
| test-seconds / 2 workers | 8.7 s | 4.8–6.1 s |
| measured CPU × 0.47 | 5.9 s | 3.3–4.2 s |
| measured wall | 6.3 ± 6.3 s | 3.5–4.4 s |

**Read.** At or above 5 s only if nearly every one of the 74 folds. My recommendation: drop it [I].

**What a full conversion also needs.** `internal/guardrails/speccov.go` reads a scenario tag only above a `test(`, so the pilot branch fails `TestEverySpecScenarioIsCoveredOrSkippedWithAReason` (15 problems). It must learn to read tags above `test.step`.

**Coverage trade: the checks that would run on a used state.** Today each starts on a new engine and page. After folding, each runs after the earlier tests of its group, and a failure in one step hides the later steps.

In the pilot: the slash menu scenarios 2–7 start on a page that already typed in the command box; scenarios 1–3 and 5–7 now keep the page's 1 s timer (scenario 4 needs it), not the 50 ms one; screen scenarios 5, 6 and 3 run after earlier asks, and 3 runs last because it leaves another server id.

All 74 (test lines at `d1a3fbd`, by file and setup group):

- `autoplay.spec.ts` `slow-held-narration`: 292 (after 224)
- `autoplay.spec.ts` `slow-timer-default`: 260 (after 152)
- `characters.spec.ts` `worlds-tab-fresh`: 141, 182, 220, 278 (after 31)
- `dashboard.spec.ts` `script:scripted-narration`: 23 (after 9)
- `dashboard_part1.spec.ts` `fresh-default`: 628, 814 (after 551)
- `dashboard_part1.spec.ts` `fresh-default+slow-timer`: 385, 419, 528, 844, 865, 933, 959 (after 170)
- `dashboard_part1.spec.ts` `script:scripted-narration+slow-timer`: 346, 602, 991 (after 217)
- `dashboard_part2.spec.ts` `fake-clock`: 803, 1412 (after 68)
- `dashboard_part2.spec.ts` `fresh-default`: 42, 1510 (after 27)
- `dashboard_part2.spec.ts` `fresh-slow-timer`: 668, 770, 1284 (after 315)
- `dashboard_part2.spec.ts` `scripted-narration-fast-poll`: 935, 979, 1604 (after 919)
- `dashboard_part2.spec.ts` `scripted-narration-slow-timer`: 1099, 1130, 1580 (after 1046)
- `games.spec.ts` `prepareData:mode-presets`: 726 (after 651)
- `games.spec.ts` `prepareData:trimmed-worlds`: 1094 (after 1042)
- `games.spec.ts` `seeded-2nd-game`: 800, 836, 864, 911 (after 270)
- `games.spec.ts` `seeded-50-saved`: 396, 428 (after 339)
- `screen.spec.ts` `fresh-default`: 82, 100, 134, 168, 191, 247, 661 (after 63)
- `screen.spec.ts` `second-connection-seeded`: 925, 967 (after 800)
- `screen_more.spec.ts` `fake-clock+slow-timer`: 647, 679, 753 (after 614)
- `screen_more.spec.ts` `slow-timer`: 100, 122, 168, 202, 386, 424, 474, 578 (after 78)
- `settings.spec.ts` `fresh-default`: 81 (after 31)
- `slash_menu.spec.ts` `ready-dashboard-fresh`: 64, 92, 118, 133, 146 (after 25)
- `story_log.spec.ts` `fresh-default`: 186, 662 (after 104)
- `story_log.spec.ts` `no-images`: 646 (after 413)
- `story_log.spec.ts` `scripted-narration`: 607, 1026 (after 587)
- `story_log.spec.ts` `scripted-narration+slow-timer`: 211 (after 121)
- `story_log.spec.ts` `slow-timer`: 337 (after 239)
- `worlds.spec.ts` `worlds-tab-fresh`: 205 (after 181)
