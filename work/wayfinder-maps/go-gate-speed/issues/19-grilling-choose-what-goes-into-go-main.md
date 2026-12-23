# Grilling: choose what goes into Go main

Type: grilling
Status: open
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 29

## Question

Which measured changes go into Go `main`, which coverage trades does the owner accept, and which changes wait for the switch?

## Context

- The coordinator brings the owner one table: each experiment, its saving, its label (same coverage or coverage trade, and what the trade loses), its risk, and the combined time on `speed/integration`.
- **Lightpanda: ruled, accepted** (owner, 2026-12-23), with its licence (AGPL-3.0, a test tool that we run and do not ship) and the lost check that a control is not covered ([ticket 12](12-task-try-other-browser-tools-on-real-tests.md)). All tests run on Chromium before each release. **The saving he was told is too old.** He accepted it on about 48 s per gate, measured before the 50 ms page refresh and the small pictures, which made Chromium cheaper too. One round at `a1c17af` gives 109 s against 139 s for the browser step, so about 30 s [K, one round, `final-proof/gates/`]. [Ticket 25](25-task-prove-the-chosen-set-together.md) measures it again. Tell him the new figure and ask whether his answer holds.
- **Reuse of a pass** ([ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md)): the gate skips the browser tests, the rapid suites and trace validation when they passed with the same inputs in the last 7 days. The trade: a skipped step finds no random failure and draws no new random cases, and an input that the key does not name would be missed. The owner asked on 2026-12-23 whether this means a fuller gate, such as one before each merge. The coordinator answered with one before each release, and told him that it goes ahead: `scripts/gate.sh --release` is on `speed/integration` (`206b768`). It reuses no pass and no cached Go test result, forces trace validation and runs every browser test on Chromium. Before a merge, a fuller gate would mostly repeat checks that passed on the same inputs. He sees it again with the final changes.
- **Coverage trades in the Go steps: ruled, none is taken** (owner, 2026-12-23). The race detector, lint of all Go code and the 100 random cases stay, and there is no second quick gate. Reasons: [our stance on the speed of the Go gate](../assets/gate-speed-stance.md).
- **Clicks on Chromium.** 52 tests run on Chromium and click the main controls. A click log at `d1a3fbd` found 18 smaller controls that only Lightpanda tests click, such as Test in the Connection dialog, Show changes in the Rewrite panel, the Add buttons for a Preset, and the Details of an error. The ideal fix is a run that records the clicked controls and fails when no Chromium test clicks one; it is not built.
- **Small test pictures** ([ticket 04](04-task-serve-tiny-test-images.md)): only one test draws a shipped picture, so a damaged one of the others would reach no browser test.
- Changes that edit `docs/specs/` or `assets/` wait for the switch (owner, 2026-12-21).
- Tickets that graduate from the map's Not yet specified section block this ticket too.

## Done when

The owner has ruled on each experiment, and the final build tickets are filed.
