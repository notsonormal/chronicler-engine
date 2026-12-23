# Grilling: choose what goes into Go main

Type: grilling
Status: open
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 29

## Question

Which measured changes go into Go `main`, which coverage trades does the owner accept, and which changes wait for the switch?

## Context

- The coordinator brings the owner one table: each experiment, its saving, its label (same coverage or coverage trade, and what the trade loses), its risk, and the combined time on `speed/integration`.
- **Lightpanda** ([ticket 12](12-task-try-other-browser-tools-on-real-tests.md)) needs two rulings: its licence (AGPL-3.0, a test tool that we run and do not ship), and the lost check that a control is not covered. Offer a run of all tests on Chromium once a day or before a release as the counterweight.
- **Reuse of a pass** ([ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md)): the gate skips the browser tests, the rapid suites and trace validation when they passed with the same inputs in the last 7 days. The trade: a skipped step finds no random failure and draws no new random cases, and an input that the key does not name would be missed.
- **Coverage trades in the Go steps** are measured but not built (table in the Answer of [ticket 14](14-task-profile-and-cut-the-go-steps.md)): `-race` on fewer packages, lint only on changed packages, and 25 random cases per property test in place of 100. [Ticket 20](20-research-find-what-each-gate-step-has-caught.md) found no race report in three days. Bring them to the owner with the others, and file a build ticket for each one that he accepts.
- **Clicks on Chromium.** 52 tests run on Chromium and click the main controls. A click log at `d1a3fbd` found 18 smaller controls that only Lightpanda tests click, such as Test in the Connection dialog, Show changes in the Rewrite panel, the Add buttons for a Preset, and the Details of an error. The ideal fix is a run that records the clicked controls and fails when no Chromium test clicks one; it is not built.
- **Small test pictures** ([ticket 04](04-task-serve-tiny-test-images.md)): only one test draws a shipped picture, so a damaged one of the others would reach no browser test.
- Changes that edit `docs/specs/` or `assets/` wait for the switch (owner, 2026-12-21).
- Tickets that graduate from the map's Not yet specified section block this ticket too.

## Done when

The owner has ruled on each experiment, and the final build tickets are filed.
