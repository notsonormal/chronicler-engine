# Task: cut the waits in the browser tests

Type: task
Status: resolved
Blocked by: 01

## Question

How much browser time is waiting that the tests do not need: poll intervals that are too long, fixed sleeps, long timeouts, and CSS animations or transitions that a test waits out?

## Context

- Read the map's [Notes](../map.md#notes) first.
- **The page's own refresh timer, first.** The page asks the engine for changes every `data-poll-ms` milliseconds. `assets/index.html` sets 1000, and `pollIntervalMs()` in `assets/dashboard-screen.js` reads the attribute again on each tick [K, Go `229f16a`]. 139 tests raise it to 600000 with `slowTheTimer` or install a fake clock. The other 80 tests (103.6 test-seconds) run at 1 s, so they wait up to 1 s for each change that the engine makes, such as the end of a played turn [K for the counts, by a text search; I for the wait]. Give those tests a short interval, such as 50 ms, from the test support code, with no change to `assets/`. Keep 1 s in a test that checks the timing or counts the requests.
  - Report the CPU-seconds too: a short interval sends more requests.
  - `slowTheTimer` sends the main page through `route.fetch` in Node. Check whether an init script can set the attribute for less.
- Step 3 of go-port [ticket 36](../../../wayfinder-maps/go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): the helpers in `tests/browser/support/screen.ts` use the default `expect.poll` backoff (100, 250, 500, 1000 ms). Try shorter intervals, such as 15, 30, 60, 120 ms.
- Also look for: `waitForTimeout` calls (3 at Go `346d68d`), waits that end on a timeout instead of a condition, and CSS animations or transitions in `assets/` that a test waits for. `assets/styles.css` already wraps its motion in `@media (prefers-reduced-motion: no-preference)` [K, Go `346d68d`], so Playwright's `reducedMotion: "reduce"` option may turn it off with no other change. If a test checks an animation, keep it for that test.
- Do not touch the mock `delay_ms` waits. [Ticket 08](08-task-replace-mock-delays-with-hold-gates.md) owns them.
- **The suite is split now** ([ticket 29](29-task-bring-the-split-suite-onto-the-current-branch.md)): most tests run on Lightpanda and the rest on Chromium. The browser step takes about 96 s and 170 CPU-seconds on a quiet machine [K], so measure against that. A helper must work on both browsers.
- Label: same coverage, unless turning off animations hides a check. Say which.
- `tsc --noEmit` reports one type error, at `dashboard_part2.spec.ts:522` [K, ticket 08]. Fix it here, because this ticket edits these files.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the gain of each kind of wait.

## Answer

**Keep.** The browser step takes 80.2 s instead of 94.7 s (medians, 5 rounds), and CPU-seconds do not change measurably. Label: **same coverage**: no assertion is removed or weakened.

Branch `speed/browser-waits` at `3c942d8`, pushed. It branches from `speed/integration` `3098432` and has `bcd7be9` merged in. Own diff: 11 files, +88 −17, all in `tests/browser/` and `ENVIRONMENT.md` [K]. Raw data: `~/.local/share/chronicler-evidence/go-gate-speed/browser-waits/` (`E/`).

### The final set against the branch point

`scripts/gate_bench.py`, scenario `browser`, A and B in turn, 5 rounds, all 10 runs passed [K, `E/final-tip`].

| | `3098432` | `3c942d8` | paired median B − A | at equal load B − A |
|---|---|---|---|---|
| wall s, median (range) | 94.7 (93.7–95.6) | 80.2 (79.2–80.9) | −14.7 | **−14.4 ± 1.5** |
| CPU-seconds | 170.2 (168.0–171.5) | 171.1 (169.6–172.9) | +0.6 | +4.5 ± 2.5 (noise) |
| tree RSS peak MB | 2118 | 2154 | | +36 (noise) |

The durations of the tests sum to 28.0 ± 3.4 s less [K].

### Each kind of wait

Times are B − A in seconds at equal load, ± standard error [K, the folder of each row].

| kind | measured | rounds | wall | CPU | verdict |
|---|---|---|---|---|---|
| Refresh timer 1000 → 50 ms (`06195b7`) | `3098432` → `06195b7`, `E/k1-timer` | 3 (4 of A) | −11.3 ± 0.7 | −0.2 ± 1.8 | **keep** |
| Helper polls 15, 30, 60, 120 ms (`8cfd747`) | `22f8fae` → the same change, `E/k6-helpers` | 7 | −1.8 ± 0.4, all 7 rounds faster | +0.2 ± 1.3 | **keep** |
| Slash menu: no `networkidle` wait (`22f8fae`) | `06195b7` → `22f8fae`, `E/k3-fixed` | 3 | +2.4 ± 2.6 (not resolved) | +2.1 ± 1.8 | **keep**, on the tests' own times |
| Transitions off on Chromium | `E/k4-motion` | 3 | 0.0 ± 0.3 | −1.2 ± 2.3 | drop |
| `slowTheTimer` by init script instead of `route.fetch` | 30 page opens per mode, one full run, `E/init-script` | | about 12 ms per page on Lightpanda, none on Chromium | | drop |
| `waitForTimeout` (150, 100, 300 ms) | read | | | | keep the sleeps |

- **Slash menu.** Its 7 tests take 1.9 s instead of 5.3 s. That should be about 1.7 s of wall time on 2 workers [I], which the whole-run figure cannot show. The two variant runs that were 4–6 s slower were probably load: `22f8fae` ran at 80–82 s in the next three folders [I].
- **Polls.** Three earlier tries did not settle it: on the branch point without the short timer −1.5 ± 2.6 s (`E/k2-poll`), and with a second change to `openDashboard` −0.8 ± 0.4 s (`E/k5-poll-quiet`). That `openDashboard` change added 0.6 ± 0.2 s to the first loads, so it is not in the commit.
- **Transitions.** The 47 Chromium tests alone ran 2 s faster without them (35.3 → 33.3 s, 4 pairs), and Playwright's `reducedMotion` alone gained nothing. The whole split run does not move. I don't know why.
- **Sleeps and timeouts.** The three sleeps are windows for "nothing happens" checks. I found no other wait that ends on a timeout instead of a condition.
- **Type error** at `dashboard_part2.spec.ts:522`: fixed (`d473d37`), `tsc --noEmit` is clean.

### Which tests use which interval

Counted in one instrumented run of `3c942d8` [K]:

| interval | tests |
|---|---|
| ten minutes (`slowTheTimer`; 7 also use a fake clock) | 138 |
| 50 ms (new default) | 74 |
| 1000 ms as served (`keepTheTimer`) | 7: status display timing, hidden page (fake clock), and 5 that count requests |

Four of the counting tests passed at 50 ms too. They went back to 1 s because of the ticket's rule (`3c942d8`), which costs about 2.4 test-seconds [K]. `E/final` measured the tip before that commit: −18.7 ± 1.0 s at equal load, −16.1 s paired median.

### Proof runs on `3c942d8`

| run | result | load |
|---|---|---|
| 3 full split runs in a row | 219, 219, 219 passed | 3.3, 5.2, 5.1 |
| all on Chromium | 219 passed | 4.4 |
| `CHRONICLER_SLOW_ANSWERS="/=300"` | 218 passed, 1 failed (the known one, below) | 3.1 |
| `--repeat-each 5` over the changed tests, and one more | 70 + 5 passed | 2.4–6.7 |

Tests that changed only through a shared helper or the new default are covered by the full runs, not by the repeats.

### Every failure

| failure | load | cause |
|---|---|---|
| `status display updates during generation` with slow answers, on the tip and 3 of 3 times on `3098432` | 0.8–3.1 | The test allows 500 ms and the two answers take 600 ms [I]. It is older than this work |
| Branch point, `E/k2-poll` round 1: `options.spec.ts:119` and `prompt_presets.spec.ts:70` passed their 5 s limits; the run took 403 s | mean 30, max 63 | load [I] |
| Init-script variant (not committed): `games.spec.ts:428`, `screen_more.spec.ts:34`, `:544`, `:815`, `screen.spec.ts:967` | 7.6–8.8, then 3.6 | the variant: 15 of 15 fail with it and 15 of 15 pass without [K, `E/init-script/rerun-*.log`]. Mechanism not looked into |

Across 71 benchmark runs, only the loaded run failed (`gate_bench.py flakes`) [K].

### Things to know

- Dropped commits are saved as patches in `E/dropped/`; the init-script diff is `E/init-script/dropped.patch`.
- A command that hit its 20-minute limit left two engine processes running from the branch-point worktree for about 4 hours. They were idle. I killed them. I did not check whether the harness can prevent this.
- I once sent three benchmark commands at the same time. The 4 affected runs are in `E/k2-poll/runs-discarded-parallel.jsonl` and are in no figure.
