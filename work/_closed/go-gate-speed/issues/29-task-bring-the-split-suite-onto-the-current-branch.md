# Task: bring the split browser suite onto the current branch

Type: task
Status: resolved
Blocked by: 08, 12

## Question

Does the split suite of [ticket 12](12-task-try-other-browser-tools-on-real-tests.md) (most tests on Lightpanda, the rest on Chromium) still save as much on the current `speed/integration`, and can a small set of tests win back the check that it loses?

## Context

- Read the map's [Notes](../map.md#notes) first. `speed/other-browser` started at `365572a`. Since then `speed/integration` got the Go-step cuts, the hold gates and a better benchmark (`1c9ac14`).
- What the split loses: on Lightpanda, a click does not prove that the control is uncovered and in its place. With inactive tabs left visible, 5 tests passed on Lightpanda and failed on Chromium [K, ticket 12].
- The owner has not ruled on Lightpanda yet (licence and coverage). So the switch to the split is one commit of its own, which a revert undoes.

## Steps

1. Merge `speed/integration` into `speed/other-browser`, and run the changed and new tests on Lightpanda.
2. **Win back the real clicks.** Tag the smallest set of existing tests that together click each main control of the page, so that they run on Chromium. Write no new spec scenario. Prove it with the visible-tabs fault, and with a fault that covers each main control with a transparent layer.
3. End a `lightpanda serve` process when its test run is killed. Make `scripts/gate_bench.py` remove its nonce file when it is stopped with SIGTERM.
4. Make the split the default of `tests/browser/run.py`, in a commit of its own. A missing binary stops the run with the install commands. It never falls back without a word. `CHRONICLER_BROWSER=chromium` runs every test on Chromium.
5. Measure the browser step and the full gate against `speed/integration`.

## Done when

The branch is pushed and ready to merge into `speed/integration`, 3 full split runs in a row pass, and the Answer follows the map's Answer rules, with the cost of the real-click set. Label: **coverage trade**.

## Answer

Claims: **[K]** known (a measurement file or a commit), **[I]** inferred, **[G]** guessed. `E` = `~/.local/share/chronicler-evidence/go-gate-speed/split-current/`.

### Verdict

**Keep. The split still saves as much as before, and a set of 19 tests wins back most of the lost click check.** Label: **coverage trade** (see "What is still lost"). The owner has not ruled on Lightpanda.

- Browser step: CPU 318.6 → 170.0 s (**−47 %**), wall 155.9 → 96.3 s [K, `E/final-b/`].
- Full gate: CPU 608.7 → 508.2 s, wall 285.4 → 250.4 s [K, `E/final-gate/`]. The wall difference is within the spread. See the note on gate CPU below.

### Branch

- `speed/other-browser`, pushed, tip **`6b90c6f`**, with `speed/integration` `7746636` merged [K]. `./scripts/public_check.sh`: `public_check: no finding` [K]. No frozen shared file changed [K].
- `2c37dcf` the real-click set. `0477f87` the split is the default (one commit; `git revert` of it applies cleanly and passes the guardrails [K]). `a5154b7` cleanup of killed runs. `8945937` the two Autoplay "takes clicks" tests run on Chromium. `6b90c6f` a fix in the benchmark's "worker imbalance" line, which read 37 s on a split run because Playwright starts new workers for the second project (1.2 s by slot).
- Step 1: the merged suite passed all 219 on the split with no further test change [K, `E/merge-split.log`].

### Times

Median (min–max), baseline and split in turn. Baseline = `7746636`, split = `be52798` (the tip differs only in the benchmark reporter).

| Run | Rounds | CPU-seconds | Wall s | Peak tree RSS MB |
|---|---|---|---|---|
| Browser step, baseline | 5 | 318.6 (316.6–331.7) | 155.9 (145.1–166.7) | 2268 (2237–2304) |
| Browser step, split | 5 | 170.0 (167.0–173.8) | 96.3 (94.5–100.5) | 2127 (2103–2168) |
| Gate, baseline | 3 | 608.7 (608.4–658.1) | 285.4 (285.1–346.5) | 2646 (2586–2775) |
| Gate, split | 4 | 508.2 (499.1–525.3) | 250.4 (242.7–275.3) | 2704 (2595–3003) |

| Difference at equal CPU use of others | CPU-seconds | Wall s |
|---|---|---|
| Browser step | −143.8 ± 3.7 | −47.5 ± 3.5 |
| Gate | −106.4 ± 15.6 | −36.4 ± 13.8 |

- **The gate CPU saving is too low in this table [I].** The tool reports the larger of two CPU measures. `rusage` misses Chromium's re-parented processes (about 125 s in a baseline browser step), and sampling misses short-lived compile processes (24–34 s in a split gate). The baseline gate took the sampled value and the split gate took `rusage`. The browser step inside the gate fell from 148.6 to 94.4 s of wall time [K], so the real gate CPU saving is likely 130–150 s [I].
- Gate round 3 of the baseline failed before the browser step and is in no statistic (see "Found on the way"). So the gate has 3 baseline rounds, not 4.

### The real-click set

19 tests have the tag constant `needsRealClicks`. Running them on Chromium instead of Lightpanda costs **+15.0 CPU-seconds** and +7.3 s of wall time (median of 3 paired rounds; +13.0 ± 0.6 CPU-s at equal load) [K, `E/finalset-cost/`]. That is at your limit of about 15.

| Test | Main controls it clicks |
|---|---|
| autoplay: a run starts with the default budget | tabs Game and Games, Autoplay Stop, More actions, Autoplay menu entry and Start, Game settings, dialog close |
| autoplay: takes clicks while Checking; while a preview shows | More actions, Autoplay menu entry and Start |
| characters: create, edit, delete a Character | tab Worlds, World Save, tree entry and open, Character New/Edit/Delete/Save, card tabs, delete confirm |
| dashboard_part1: a confirmed preview consumes the command | preview Send Original, Send with edits, Cancel |
| dashboard_part1: a check request shows Send as busy | Send |
| dashboard_part2: a pending state ends at once when the engine does not take its request | new options, entry Retry and new Swipe |
| dashboard_part2: dismissing a role's failure line | tabs Settings and Games, Game Switch/Delete/Reset |
| llm_messages: the Game filter | tab LLM Messages |
| options: Edit fills the input | option edit-before-send |
| options: Use sends the raw text | option pick |
| prompt_presets: duplicate, edit, save | tab Prompt Presets, Preset Edit/Duplicate/Save |
| rewrite: the close control | entry Rewrite, Rewrite close |
| rewrite: each control shows its refusal | Draft previous/next, new Draft, Use this |
| rewrite: a Retry, Swipe switch or edit keeps the panel | entry Edit, Save, Swipe previous/next |
| room: create a Room from the last Message | entry Room, Room Save |
| screen: a request asks at once when it ends | Stop, entry Delete |
| settings: Add and Edit open the connection form | Connection Add and Edit |
| worlds: create, edit, delete a World | World New/Edit/Delete/Save |

The other `@chromium` tests add 18 controls (Cancel on an entry, Persona and Trigger actions, the other menu entries, Text Check subtab, Game Rename, Try again).

### The two faults on the split suite

| Fault (never committed) | Result |
|---|---|
| A transparent layer over one control at a time, 87 controls listed | All 71 controls that a `@chromium` test clicks were noticed: 108 of 108 (control, test) pairs failed and named the layer [K, `E/faults/cover-plan.tsv`]. Run on the Chromium tests only, up to 3 per control |
| Inactive tabs stay visible | 23 of 219 failed (8 Chromium, 15 Lightpanda). With every test on Chromium, 16 failed [K, `E/faults/f06-split-final.json`, `f06-chromium.json`] |

4 tests fail under the visible-tabs fault on Chromium and pass in the split [K]:
- `autoplay.spec.ts`: "the status display shows the progress of the run", "a start that the busy Game refuses"
- `dashboard_part2.spec.ts`: "a pending state ends when the screen shows the answer of its request"
- `settings.spec.ts`: "a degraded Settings role row shows the failed call time" (a `toBeVisible` check, not a click)

The first three fail on Chromium because the tab bar takes their click.

### What is still lost

- On the 173 Lightpanda tests, a click does not prove that the control is uncovered. 8 controls are clicked only there: Rewrite "Show changes", Connection row Test and dialog Test, Preset Add and dialog Add, Game New and Start New Game, the Games page buttons.
- No browser test clicks these 8, in the baseline too: Connections subtab, Rewrite Send, Connection Delete and dialog Save, Preset View, Delete and "make mode default", LLM message Open.
- On Lightpanda, `toBeVisible` can pass on an element that has no size on the real screen [I, from the Settings test above].
- Lightpanda tests run with htmx's settle delay at 0, and see no `::before`/`::after` or `:placeholder-shown` styles.

### Flakes and timing

- Clean full split runs in a row: 5 browser steps, 4 gates and 1 check run, all with 219 passed [K]. `gate_bench.py flakes` over the split-current runs: 16 browser-only and 7 gate runs reached the browser tests, 0 with a failed test.
- **`dashboard_part1.spec.ts` "a status error after confirming a preview" still fails at random on Lightpanda: 7 of 300 repeats (2.3 %)** [K, `E/scroll-lightpanda-300.log`]. It is the page bug that you named. In all 7 the story log scrolled 0–1 ms after the click on the toggle and closed the detail; in the 293 passes the scroll came first. On Chromium, 0 failures in 40; the click came at least 13 ms after the scroll. So expect about 1 in 40 split runs to fail on it [I; the rate under a full run is not measured]. I did not change the page or the test.
- With `CHRONICLER_SLOW_ANSWERS="/=300"`: 218 passed, 1 failed, `dashboard.spec.ts:8` (its 500 ms limit, which its spec asks for) [K, `E/slow.json`]. `autoplay.spec.ts:258` did not fail in that run.

### Install and the switch

- Lightpanda 1.0.10 is at `~/.local/bin/lightpanda`, checked with the SHA-256 from `ENVIRONMENT.md`.
- `run.py` holds the default, the binary lookup and the install commands, and `gate_reuse.py` uses them. Proof: the same binary is skipped, a replaced binary makes the step run, a missing one stops the run with the commands [K, `E/reuse-proof.log`].
- A missing binary never falls back. `CHRONICLER_BROWSER=chromium` runs every test on Chromium.
- A `lightpanda serve` process now dies with its worker (`setpriv --pdeathsig`). `gate_bench.py` stopped with SIGTERM ends its run and removes its nonce file. After SIGKILL the file stays.

### Found on the way

- **`speed/integration` can hang.** Baseline gate round 3 (`7746636`) hit Go's 10-minute limit in `TestRapidSwipeAndStoryEditSequenceInvariants`: it waited in `WaitLate(1)` (`invariants_swipes_rapid_test.go:281`) and the late answer never came. Seen once; cause and rate not known [K, `E/final-gate/gate-base-3.log`].
