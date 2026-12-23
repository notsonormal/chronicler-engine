# Task: replace the mock reply delays with hold gates

Type: task
Status: resolved
Blocked by: 01

## Question

Does it cut the browser step, and remove timing flakes, to hold a mock reply until the test releases it, instead of letting the mock wait a fixed `delay_ms`?

## Context

- Read the map's [Notes](../map.md#notes) first.
- The plan is go-port [ticket 37](../../../wayfinder-maps/go-port/issues/37-build-replace-browser-mock-delays-with-gates.md). Follow its design (a `"hold"` field in the mock script, `mock.Model`'s existing gate, a loopback control listener that `bootstrap` starts only when a mock script is set, no route on the main HTTP server), its failure modes and its unit tests. Use this map's branch and Answer rules instead of its merge step.
- The waits are about 25 s of test time [K, ticket 37 context]: two `rewrite.spec.ts` tests alone wait 11.8 s.
- This ticket changes Go code in `internal/adapters/llm/mock/` and `internal/bootstrap/`, so `scripts/gate.sh` runs trace validation. It must pass.
- Three tests still depend on a fixed delay window, so they can fail on a slow machine: `dashboard_part2` "a switch to another game keeps the unsaved action..." (800 ms) and "a /options action is given back..." (500 ms), and `screen_more` "the action input clears..." (1.5 s) [K, [ticket 24](24-task-fix-the-browser-tests-that-fail-at-random.md)]. Give them a hold first.
- If it is cheap, let the control listener also delay the engine's HTTP answers by path. Ticket 24 had to patch `server.go` by hand to make tests fail on demand. With such a switch, one browser run with slow answers finds timing mistakes that 20 normal runs can miss. Its fault scripts are in `~/.local/share/chronicler-evidence/go-gate-speed/flakes/`.
- Label: same coverage. The busy-state checks stay.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the times of the two `rewrite.spec.ts` tests before and after.

## Answer

**Verdict: keep. Label: same coverage.** Branch `speed/hold-gates` at Go `0a7155c` (pushed, not merged), baseline `speed/integration` `b083bc5`. All raw data is in `~/.local/share/chronicler-evidence/go-gate-speed/hold-gates/`.

It removes the fixed windows and about 26 s of summed test time [K]. The saving in browser-step wall time is **not resolved**: the outside load was too high and changed too much.

**Coordinator, 2026-12-22:** merged into `speed/integration` at `85c71f1`. With the CPU use of other processes taken out, the browser step is 8.8 s shorter, with a standard error of 4.2 s (`gate_bench.py report` at `1c9ac14`). A correction by the total CPU of others, not its rate, gives 4.4 s with 2.8 s [I]. Both are about 2 standard errors, so a saving is likely and not proven. The merge stands on the removed time windows and on the slow-answer switch, which is useful for [ticket 25](25-task-prove-the-chosen-set-together.md).

**Design** [K]. `"hold": true` in the mock script; `mock.Model.Release(ctx, kind)` lets the oldest held call of that kind answer, and first waits for the call if it has not arrived. `bootstrap.Run` opens the loopback listener only with a mock script and logs its address; the main server has no route for it. This differs from the go-port 37 plan: no labels, no pre-made channel per reply, no `/wait` endpoint (the release includes the wait), no second environment variable, and `Run` closes the listener, not `App.Close` (`Build` alone opens none).

**Slow answers** [K]. Built: `POST /delay?path=&ms=` and `CHRONICLER_SLOW_ANSWERS="/screen=300,/action=800"`. The main server's code is unchanged; `bootstrap` wraps its handler.

### Times (`scripts/gate_bench.py run --scenario browser`, `bench/runs.jsonl`, `per-run.txt`)

| median (min–max) | baseline, 5 runs | branch, 4 runs |
|---|---|---|
| browser step wall, s | 210.5 (155.2–235.7) | 187.8 (149.8–229.2) |
| browser step CPU-s | 338.4 (314.4–360.5) | 337.9 (317.7–361.0) |
| 11 converted tests, summed, s | 49.0 (43.1–54.8) | 22.5 (18.1–25.7) |
| `rewrite.spec.ts:117`, s | 12.6 (10.4–13.3) | 3.3 (1.6–5.3) |
| `rewrite.spec.ts:504` (was 501), s | 4.0 (3.6–4.4) | 1.8 (1.3–2.4) |

| A, B round | wall A / B, s | CPU-s A / B | others' CPU-s A / B |
|---|---|---|---|
| 1 | 155.3 / 199.3 | 314 / 343 | 83 / 227 |
| 2 | 155.2 / 149.8 | 317 / 318 | 84 / 99 |
| 3 | 213.2 / 176.2 | 360 / 333 | 248 / 168 |
| 4 | 210.5 / cut off | 338 / – | 270 / – |
| 5 | 235.7 / 229.2 | 358 / 361 | 345 / 319 |

The branch run of round 4 was cut off by the agent's 1200 s tool limit while it shared the machine; no test had failed. About 13 s of wall saving was expected (26 s on 2 workers) [I]. The one quiet pair (round 2) shows 5 s: there the other 208 tests summed 15 s more than in the baseline. Why is unknown; my guess is that the old waits left CPU for the other worker. CPU-seconds do not change [K].

### Converted tests (only `release` lines added)

| test | busy-state check that it keeps |
|---|---|
| `dashboard` pending Input row | pending row shows the Action and is the last row |
| `dashboard_part1` stop replaces send | Stop shown, Send gone, More actions disabled with its title, same form |
| `dashboard_part2` typed text stays after a failed job | Stop shown, input empty, then the player types |
| `dashboard_part2` failed `/impersonate` | Stop shown, no pending row |
| `dashboard_part2` switch to another game (was 800 ms) | input empty, Stop shown after the switch back |
| `dashboard_part2` `/options` given back (was 500 ms and 1.5 s) | Stop shown, input empty, for both held calls |
| `rewrite` panel locks its controls | request box read-only, Send, Use this and arrows disabled, pending line in view, for all 3 held Drafts |
| `rewrite` Use this | "Quantifying…" with the new text and counter 2 / 2 |
| `screen_more` input clears (was 1.5 s) | pending row shown, sent text and then typed text stay |
| `story_log` memory line | 3 entries and no memory line before; line shown, followed and in view during |
| `story_log` pending input row | pending row last, below the newest entry, in view, log follows |

No finite `delay_ms` is left: all the others are 60 s and no test waits for them [K, grep].

### Proof

- **Deliberate faults** [K, `faults.py`, `faults.log`, on `e99f713`, throwaway worktree]: 11 product faults, one per converted test; all 11 tests failed. Examples: Use this not disabled while writing, no story memory line, no follow of the pending row, typed text overwritten, no Action given back.
- **Forgotten release** [K, `never-released.log`]: a test that waits for the end fails after 5.9 s, one that ends while held after 0.9 s, both with `the test never released these held replies of its script: 1 narration`. A release with no call fails after 5 s with `no held narration call arrived`.
- **Flakes** [K]: 9 benchmark runs plus the gate's browser step, 0 failures (`gate_bench.py flakes`). The branch passed 219/219 in 5 full runs; the first 3 were in a row. Retries stay at 0; no sleep or longer timeout in any test.
- **Full gate** on `0a7155c` [K, `full-gate.log`]: `==> trace validation` … `<== trace validation: 118 s` (10 `trace accepted` lines), `219 passed (2.2m)`, `gate passed in 464 s`. `public_check.sh`: `public_check: no finding`.
- **Diff**: 15 files, +573 −26.

### Slow-answer run (`CHRONICLER_SLOW_ANSWERS="/=300"`, `slow-300.log`, on `e99f713`)

217 passed, 2 failed, 661 s [K]. Neither is a converted test, and neither is fixed here.

- `dashboard.spec.ts:7` "status display updates during generation": it gives the status 500 ms to change. A test timing limit [I].
- `autoplay.spec.ts:258` "a start that the busy Game refuses reports in the notice": the Details popover stays hidden after the click. **Possible product bug** [G]: `assets/dashboard-errors.js:368` closes every error popover on any scroll, so a late log scroll can close the one the player just opened.
