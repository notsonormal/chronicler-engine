# Task: fix the browser tests that fail at random

Type: task
Status: claimed
Blocked by: 01

## Question

Why did `dashboard_part2.spec.ts:65` fail in 3 of the 6 baseline gate runs, and what makes it and the other tests that fail at random pass every time?

## Context

- Read the map's [Notes](../map.md#notes) first. A browser change counts only after 3 clean full runs in a row, so no browser experiment can be judged while a test fails in half of the gate runs. This ticket goes before them.
- The failure [K, `baseline-346d68d/runs/gate-baseline-2.log`, `-4.log`, `-6.log`]: line 101 waits 5 s for `#submit-btn` to be enabled, and reports `element(s) not found`. The button is absent, not disabled. It also failed in 1 of 9 runs of the browser step alone (`smoke`), so the gate makes it more likely but is not needed for it.
- A lead [guessed]: Stop replaces Send while a Job runs. The failed swap starts a screen load. If that load arrives while the Job still runs, the page shows Stop. The test has installed a fake clock and a slowed timer, so nothing loads the screen again. Prove or refute it before you change anything.
- In the more heavily loaded trial runs, `dashboard_part1.spec.ts:340`, `screen_more.spec.ts:749`, `games.spec.ts:268` and `dashboard_part2.spec.ts:450` failed once each [K, `baseline-346d68d/runs-v0-session-sampler`, `smoke`, `runs-v1-const-edit`]. `scripts/gate_bench.py flakes <folder>` on `speed/integration` (`229f16a`) prints the failure tally.
- For each test, decide whether the test or the product is wrong. A page that can stay without a Send button for a real player is a product bug: report it, and do not hide it in the test. Do not fix a flake with a longer timeout, a retry or a sleep.
- Label: same coverage.

## Done when

- Each of the five tests has a proven cause: a way to make it fail on demand, and the same way passing after the fix.
- The browser tests pass in 3 full gate runs in a row.
- The branch `speed/flakes` is pushed, and the Answer follows the map's Answer rules.
