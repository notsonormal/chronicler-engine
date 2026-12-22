# Task: fix the browser tests that fail at random

Type: task
Status: resolved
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

## Answer

`speed/flakes` at `6d6f7ca` (from `speed/integration` `97a5683`), pushed, not merged. Label: **same coverage**. Verdict: keep. Only `tests/browser/` changed. `public_check.sh`: no finding [K].

All five tests were wrong; none of the five failures is a product bug. Each went on before the page or the test had what it checked. Two product bugs showed up in other tests (below).

Evidence is in `~/.local/share/chronicler-evidence/go-gate-speed/flakes/`. `inject-five.py` applies one fault per test. On the old tests 5 of 5 fail (`before-five.log`), on `6d6f7ca` 5 of 5 pass with the same faults (`after-five.log`) [K].

| Test | Cause | Fault that fails it | Fix |
|---|---|---|---|
| `dashboard_part2:65` | The only load after the failed swap can find the Job still running, so the server renders Stop. The timer is stopped, so nothing loads again. The ticket's lead holds. | Narration delayed 1 s | Poll until the Job has ended |
| `dashboard_part1:340` | The same: entries are expected with no further load | Second narration delayed 1 s | The same |
| `dashboard_part2:450` | "Ready" is also true before the send has its answer. The load of that answer then takes the one-shot 500, and the next load clears the notice. | Answer of the send 800 ms late, test held 1.5 s | `pollUntilReady` now also waits until `#action-area` is `idle` |
| `games:268` | `recordScreenLoads` listed a load only after its body reached the test, and the test reads the list at once | Recorder 500 ms late | A load is listed when the page sends it |
| `screen_more:749` | The installed clock runs with real time, so the test's 300 ms silence limit also covers the real `GET /changes` | `/changes` delayed 600 ms | `stopClock`: the limit runs out only when the test moves the clock |

Same patterns in other tests, each failed under a fault on the old tests and fixed [K: `sweep-A` to `sweep-D` logs, one `after-C-options.log` run]:

- Job still running, no further load: `dashboard_part2` "a load error of the new-options form..." and "a game switch resets the announcement memories...".
- Next step before the send has its answer: `dashboard_part1` "status-display changes..." and "a new narration..."; `dashboard_part2` "a single job's stop..." and "a game switch..."; `options.spec.ts` scenarios 1, 2 and 4 (scenario 3 got the same wait, as a precaution).
- 300 ms limit on a running clock: `screen_more` scenarios 40, 41 and 42.
- Late recorder: `screen_more` "a tab change during a load...", `screen.spec.ts` "a load keeps the engaged state..." and "a load keeps the notice of a request".

Gate runs, 3 in a row on `6d6f7ca`, 219 tests each, no failure (`gate-1.log` to `gate-3.log`) [K]:

| Run | Browser step | Gate |
|---|---|---|
| 1 | 145 s | passed in 254 s |
| 2 | 144 s | passed in 177 s |
| 3 | 146 s | passed in 180 s |

These are not timing runs: other agents used the machine, and no saving is claimed.

### Product bugs (not fixed, now [issue 112](../../../issues/pending/112-bug-a-late-answer-gives-back-a-sent-action-and-keeps-the-games-tab-open.md))

`product-bugs-probe.spec.ts` shows both with only one answer 2.5 s late [K, `product-bugs-probe.log`].

1. **A sent action comes back into the input after it succeeded, so Enter sends it twice.** Steps: send an action over a connection that delays the answer of `POST /action/check` until the screen's 1 s refresh already shows the reply. `rememberUnsavedAction` (`assets/dashboard-action-area.js`) then reads the last entry id from a screen that already has the reply, so it decides the Job had no effect. The confirm of a text-check preview calls the same function [I]. With a real language model the answer must be later than the whole narration, so this is rare [I].
2. **Switch on the Games tab leaves the player on the Games tab.** Same delay on `POST /games/{id}/switch`. A refresh redraws the list and removes the clicked button, so the `htmx:afterRequest` listener in `assets/dashboard-panels.js` never gets the event.

### Not fixed

These failed only under an injected delay, never in a saved run [K]:

- Product bug 1: `dashboard_part1` "a confirmed preview consumes the command text", `options.spec.ts` scenario 5.
- A fixed window in a mock delay (needs a hold gate, [ticket 08](08-task-replace-mock-delays-with-hold-gates.md)): `dashboard_part2` "a switch to another game keeps the unsaved action..." (800 ms), "a /options action is given back..." (500 ms); `screen_more` "the action input clears..." (1.5 s).
- `dashboard.spec.ts` scenario 1: the 500 ms is what its spec asks.
- `games.spec.ts` page tests: an 800 ms delay on every POST makes their seeding pass the 30 s test limit.
- `rewrite.spec.ts` "each control of the panel shows its refusal...": cause not proven. Guess: the panel's control is pressed before its last request has its answer.
