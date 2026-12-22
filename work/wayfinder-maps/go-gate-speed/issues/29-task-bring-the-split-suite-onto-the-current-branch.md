# Task: bring the split browser suite onto the current branch

Type: task
Status: claimed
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
