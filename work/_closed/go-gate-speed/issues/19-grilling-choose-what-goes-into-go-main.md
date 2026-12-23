# Grilling: choose what goes into Go main

Type: grilling
Status: resolved
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 29

## Question

Which measured changes go into Go `main`, which coverage trades does the owner accept, and which changes wait for the switch?

## Context

- The coordinator brings the owner one table: each experiment, its saving, its label (same coverage or coverage trade, and what the trade loses), its risk, and the combined time on `speed/integration`.
- **Lightpanda: ruled, accepted** (owner, 2026-12-23), with its licence (AGPL-3.0, a test tool that we run and do not ship) and the lost check that a control is not covered ([ticket 12](12-task-try-other-browser-tools-on-real-tests.md)). All tests run on Chromium before each release. He accepted it on about 48 s per gate, a figure from before the 50 ms page refresh and the small pictures. Measured again at `a1c17af` over 8 rounds, it saves 40 s of the browser step at the median and 83 CPU-seconds ([ticket 25](25-task-prove-the-chosen-set-together.md)). That is close to the old figure, so his ruling stands and he is told the new one.
- **Reuse of a pass** ([ticket 17](17-task-reuse-a-pass-for-unchanged-inputs.md)): the gate skips the browser tests, the rapid suites and trace validation when they passed with the same inputs in the last 7 days. The trade: a skipped step finds no random failure and draws no new random cases, and an input that the key does not name would be missed. The owner asked on 2026-12-23 whether this means a fuller gate, such as one before each merge. The coordinator answered with one before each release, and told him that it goes ahead: `scripts/gate.sh --release` is on `speed/integration` (`206b768`). It reuses no pass and no cached Go test result, forces trace validation and runs every browser test on Chromium. Before a merge, a fuller gate would mostly repeat checks that passed on the same inputs. He sees it again with the final changes.
- **Coverage trades in the Go steps: ruled, none is taken** (owner, 2026-12-23). The race detector, lint of all Go code and the 100 random cases stay, and there is no second quick gate. Reasons: [our stance on the speed of the Go gate](../assets/gate-speed-stance.md).
- **Clicks on Chromium.** 52 tests run on Chromium and click the main controls. A click log at `d1a3fbd` found 18 smaller controls that only Lightpanda tests click, such as Test in the Connection dialog, Show changes in the Rewrite panel, the Add buttons for a Preset, and the Details of an error. The ideal fix is a run that records the clicked controls and fails when no Chromium test clicks one; it is not built.
- **Small test pictures** ([ticket 04](04-task-serve-tiny-test-images.md)): only one test draws a shipped picture, so a damaged one of the others would reach no browser test.
- Changes that edit `docs/specs/` or `assets/` wait for the switch (owner, 2026-12-21).
- Tickets that graduate from the map's Not yet specified section block this ticket too.

## Done when

The owner has ruled on each experiment, and the final build tickets are filed.

## Answer

**The owner approved the whole set on 2026-12-23 ("Okay, let's merge"), and it is on Go `main` as `62054df`.** The merged files are the same as the tested commit `1565752`. The gate also passed in the main checkout before the push: 261 s on a busy machine, all 219 browser tests.

| Item | Ruling |
|---|---|
| The changes with the same coverage: Go steps, hold gates, shorter waits, small pictures, fewer Java starts, random failures fixed | In |
| Most browser tests on Lightpanda (167 of 219) | In, accepted earlier on 2026-12-23 |
| A slow step is skipped when it passed with the same inputs in the last 7 days | In. The question for the merge named what it loses: it finds no random failure, and it misses a change in an input that the gate does not track |
| `scripts/gate.sh --release`: no stored pass, trace validation, all browser tests on Chromium | In. Run it before each release |
| Fewer race, lint or random-case checks, and a second quick gate | Out |

No build ticket is needed, because nothing in the set edits a frozen shared file. Two things are left, each with an owner:

- Browser tests that need no browser move to Go tests after the switch: [go-port ticket 39](../../../wayfinder-maps/go-port/issues/39-task-move-browser-tests-that-need-no-browser-into-go-tests.md).
- 18 smaller controls are clicked only on Lightpanda. A check that a Chromium test clicks every control is not built: [issue 116](../../../issues/pending/116-task-go-tests-miss-three-faults-and-hang-on-a-fourth.md).
