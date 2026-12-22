# Task: try other browser tools on real tests

Type: task
Status: resolved
Blocked by: 01, 02

## Question

Is any tool on the shortlist of ticket 02 clearly faster than Playwright with Chromium on a slice of the real tests, with the same checks?

## Context

- Read the map's [Notes](../map.md#notes) first, then the shortlist and the report of [ticket 02](02-research-survey-other-browser-engines-and-drivers.md).
- Pick one slice of about 20 tests that covers the hard features: routing, the fake clock, layout and scroll reads, keyboard input, Idiomorph morphs, and a test with more than one engine. `screen_more.spec.ts` plus a few image and scroll tests of `story_log.spec.ts` is a starting point.
- Port the slice to each shortlisted tool on its own branch. Run it, and compare with the same slice on Playwright with Chromium: wall time, CPU time, peak memory, and each check that the tool cannot make.
- A tool without layout can still win for part of the suite. If so, say which tests it could run.
- Ticket 02 shortlisted Lightpanda first and Obscura second, both behind the existing Playwright tests through `chromium.connectOverCDP`, so the port is a fixture change, not a rewrite. Then run all 219 tests on each engine, not only a slice, and list which pass, which fail and why. Its probe scripts and binaries are in `/tmp/research/browser-survey/`. It did not run the 24 layout tests on any engine; run them here. Two engines in one suite (Lightpanda for most tests, Chromium for layout) is a valid result.
- Do it in this order, and stop as soon as a step fails:
  1. Change the fixture for Lightpanda and run all 219 tests once. This is a check of what passes, not a timing run.
  2. On the tests that pass, compare the browser step's CPU-seconds with Chromium's. A 2-minute gate needs about 150 of the 508 CPU-seconds gone [I], so a tool that saves less than about 30 % of the browser step's 319 CPU-seconds does not earn a full port. Record the number and the reason.
  3. If the saving holds, fix the failing tests where the test relied on a Chromium detail, and keep Chromium for the tests that need real layout. Name each check that is lost.
  4. Try Obscura only if step 1 worked, because it uses the same fixture. The survey found it no faster than Chromium on the dashboard.
- Record each tool's licence and how the gate would install it. Lightpanda is AGPL-3.0; the owner rules on a test-only dependency in [ticket 19](19-grilling-choose-what-goes-into-go-main.md).

## Done when

Each port is on a pushed branch, and the Answer follows the map's Answer rules, with one row per tool, and the work a full port of the 219 tests would take.

## Answer

Claims: **[K]** known (a measurement file or a commit), **[I]** inferred, **[G]** guessed. Evidence folder `E` = `~/.local/share/chronicler-evidence/go-gate-speed/other-browser/`.

### Verdict

**Keep Lightpanda, as a split suite. It passes the 30 % stop rule. Drop Obscura.** The label is a **coverage trade** (see "Lost checks").

- On the 188 tests that both browsers passed, the browser step's CPU fell from 302 to 134 CPU-seconds (**−56 %**) [K, `E/common188/`].
- The whole suite, split (192 tests on Lightpanda, 27 on Chromium), fell from 348 to 176 CPU-seconds (**−49 %**, −172 s) and from 221 to 161 s of wall time [K, `E/split219-final/`].
- The gate would go from 508 to about 336 CPU-seconds, under the 360 that a 2-minute gate needs [I]. No 2-minute gate was measured.

| Tool | Tests passed, of 219 | Result |
|---|---|---|
| Chromium (baseline) | 219 [K, `E/final-chromium.log`] | the default, unchanged |
| Lightpanda 1.0.10 | 200; the other 19 are tagged `@chromium` [K, `E/final-lightpanda.log`] | keep, split |
| Split | 219 [K, `E/split-full-third.log`] | proposal |
| Obscura 0.2.9 | 52 [K, `E/first-obscura.log`] | drop, not timed |

### Branches

- `speed/other-browser`, pushed, tip **`d8e5660`**, from `365572a`. Commits `33405df`, `65cc095`, `e2de2c2`, `e966f83`, `d8e5660`. `./scripts/public_check.sh`: `public_check: no finding` [K]. `scripts/gate.sh` with `CHRONICLER_BROWSER=split`: passed, 219 browser tests [K, `E/gate-split.log`; not a timing run].
- `speed/other-browser-obscura`, pushed, tip `d5e0d92`.
- `speed/integration` has moved since. A trial merge conflicts in `ENVIRONMENT.md` and `scripts/gate_bench.py` [K]. The tests it added or changed have not run on Lightpanda.

### Times

Median (min–max). Rounds alternate A, B.

| Run | Tests | Rounds | CPU-seconds | Wall s | Peak tree RSS MB |
|---|---|---|---|---|---|
| Chromium | 188 shared | 3 (one with a random failure) | 307 (297–308) | 240 (226–245) | 2249 |
| Lightpanda | 188 shared | 3 | 134 (133–135) | 132 (129–135) | 1138 |
| Chromium | all 219 | 2 | 348 (340–357) | 221 (214–229) | 2297 |
| Split | all 219 | 2 | 176 (173–179) | 161 (145–177) | 2042 |

- In the split rounds both sides had the same load from other processes (286 and 285 CPU-s). In the 188 rounds Chromium had more (388 against 249), so read that −56 % as a bit high [I].
- CPU by program, split against Chromium: Chromium 257 → 39, Lightpanda 0 → 49, Node and the engine hardly change [K]. The Lightpanda process is in the measured tree.
- `gate_bench.py` got `--env-a`, `--env-b`, `--browser-arg` and a CPU-per-program table.

### Failures on Lightpanda, by cause

The first run fetched no style sheets (Lightpanda's default): 48 failed, and the passes meant little. With `--load-resources stylesheet` and `image`, 31 failed [K, `E/css-lightpanda.json`]:

| Cause | Tests | What happened |
|---|---|---|
| Missing feature: a JavaScript dialog cannot be held open | 13 | fixed: `support/dialogs.ts` sets the answer before the dialog opens; the message is still checked |
| Approximate layout (size, place, scroll, "outside of the viewport") | 11 (12 fail at the tip) | stay on Chromium |
| Missing feature: `::before`/`::after` styles | 3 | stay on Chromium |
| Missing feature: `:placeholder-shown` | 3 | stay on Chromium |
| Missing feature: a form reset does not clear a file input | 1 | stays on Chromium |

Repeat runs then found failures that come from timing:

- Test assumption: two helpers or tests did not wait long enough (`pollUntilReady` went on before the send had its answer; a `screen.spec` count took in a cancelled edit's load). Fixed with stricter waits.
- Browser timing: htmx binds a swapped part 20 ms after it shows it, and Lightpanda clicks within that time. The fixture sets `defaultSettleDelay = 0` on Lightpanda only.

27 tests are tagged `@chromium`: 19 fail on Lightpanda, and 8 pass there but read layout, so a pass could be empty. `support/chromium.ts` gives the reason for each tag.

Obscura: 167 failed, 131 of them with `route.fetch: Timeout` and 8 in `clock.install` [K, `E/first-obscura.json`]. The suite needs both.

### Deliberate faults

14 faults, one at a time, never committed. Chromium ran all 219 tests; Lightpanda then ran the tests that failed on Chromium. The counts are "tests that failed on Chromium / of those, failed on Lightpanda too". [K, `E/faults/`, run before the last commits]

| Fault | Untagged tests | `@chromium` tests |
|---|---|---|
| F01 message info covers the entry's buttons | 39 / 39 | 4 / 4 |
| F02 Edit and Reset take no clicks | 22 / 22 | 2 / 2 |
| F03 error Details popover never shows | 7 / 7 | 1 / 1 |
| F04 Option buttons invisible | 5 / 5 | – |
| F05 buttons stay clickable while generating | 3 / 3 | – |
| **F06 inactive tabs stay visible** | **11 / 6** | 5 / 5 |
| F07 an open edit does not lock the log | 8 / 8 | – |
| F08 focus is not restored after a load | 1 / 1 | – |
| F10 ArrowRight does not move the editor tab | – | 2 / 2 |
| F11 server: Move up is never disabled | – | 1 / 1 |
| F12 server: Reset asks for no confirmation | 1 / 1 | – |
| F13 the story log does not scroll | – | 1 / 1 |
| F14 Escape does not close an error popover | 2 / 2 | 1 / 1 |
| F15 both send icons show | – | 2 / 2 |

**The most important finding: under F06, 5 tests pass on Lightpanda and fail on Chromium** (four in `autoplay.spec.ts`, one in `dashboard_part2.spec.ts`). In Chromium another element then covers the menu item, and the click fails; in Lightpanda it does not [K for the results, I for the reason]. In the split suite the other 11 tests still fail, so the gate would still be red. Every one of the 14 faults fails at least one test of the split suite.

### Lost checks

- On the 192 Lightpanda tests, a click no longer proves that real layout leaves the control uncovered and in place. Lightpanda does notice some covering (F01).
- Those tests also see no `::before`, `::after` or `:placeholder-shown` rule [I].
- Those tests run with htmx's settle delay at 0.
- No assertion was removed or weakened.

### Flakes

At `d8e5660`: 3 full split runs in a row and one split gate passed. One `--repeat-each 3` run had 1 failure in 657 (`dashboard_part1.spec.ts:56`, the error popover did not show); 60 repeats of that test and 6 of its file passed. **Cause not known** [K]. Earlier repeat runs found the timing failures above, so expect that more exist [G]. The proving ticket's 20 gate runs are needed.

### Licence and install

- Lightpanda 1.0.10, **AGPL-3.0**, a test-only binary that is run and not linked. Release file `lightpanda-x86_64-linux` of `github.com/lightpanda-io/browser`, tag `1.0.10`, SHA-256 `72b2d02b9deddbd168e9aef5ee57636fd016585413d26f6d5846d48944343e82`. The commands are in the Go repo's `ENVIRONMENT.md`. The tests take it from `CHRONICLER_LIGHTPANDA`, else from `PATH`. The owner rules on it in [ticket 19](19-grilling-choose-what-goes-into-go-main.md).
- Obscura 0.2.9, Apache-2.0, release archive of `github.com/h4ckf0r0day/obscura`. Not installed by the gate.

### Work left for a full port

The port of the 219 tests is done on the branch. Left [G, about an hour with the gate runs]: merge with the current `speed/integration` and run the new tests on Lightpanda; make `scripts/gate.sh` set `CHRONICLER_BROWSER=split`; install the binary where the gate runs; and stop a `lightpanda serve` that stays behind when a test run is killed (seen once).

Proposal: merge the split suite as it is. Ideal fix: split each mixed `@chromium` test into a behaviour test that runs on Lightpanda and a layout test on Chromium, and add one Chromium test that clicks each main control, to win back the covered-click check. The diff size and the frozen spec scenarios stop it now; the proposal is a step toward it.

### What this means for other tickets

With the split, Node and the engine are about 80 of the 176 CPU-seconds, Lightpanda 49 and Chromium 39 [K]. So ideas that cut Chromium's cost per test are worth much less now [I]. Waits and test bodies still set the wall time [I].
