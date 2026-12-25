# Build: repair the Go tests that cannot fail

Type: build
Status: open
Blocked by: 28

## Question

Does a Go test fail when the behaviour in its name breaks, and does the scenario count include only tests that cover their whole scenario?

## Context

- **Why.** [the audit](../../../wiki/reports/test-and-trial-audit-2026-12-23.md) read 40 random Go tests. Three pass when their behaviour is broken, and each was proven with an edit in a copy. A fourth was proven outside the sample. The method and the edits are in `~/.local/share/chronicler-evidence/retro-issue-bucket/test-trial-audit-2026-12-23/value.md`.
- **Why after 28.** The catch-up rewrites scenario tests in the same files. Nothing here holds up the switch.
- **The four tests [K, still there at Go `ad4735d`]:**

  | Test | It still passes when |
  |---|---|
  | `TestOptionsCommandDispatchesAndRefusesBlankGuide` (`server/action_test.go`) | `/options` is read as typed text |
  | `TestRapidCutHistoryAndWriterCallsInvariants` (`story/history_cut_test.go`) | `WriterCalls` returns nothing |
  | `TestTheShellDefinesEachReferencedIconOnce` (`scenarios/dashboard_shell_test.go`) | the Games panel uses an icon that does not exist |
  | `TestNonNarrationCallsRecordNoUnpromptedEntries` (`scenarios/llm_messages_test.go`) | other calls are tracked too, because its data never holds a name that would show it |

- **`PARTIAL` comments [K].** 28 scenario tests carry one, and `internal/guardrails/speccov.go` counts them as full cover. Most speak of a "later slice", and all slices are built. Some are only old text, because the test loops over all routes. Others are real gaps.
- **Failed reads [K].** With a swallowed read error in `Reader.PromptPresets`, the scenario, view and HTTP tests passed. Rust once had this fault and added a guardrail for it (`e48fd389`). `TestAPartThatFailsToRenderFailsTheWholeScreenWithItsFailure` lists its reads by hand and leaves that part out.

## Plan

1. Repair the four tests. Prove each one: break the product, see it fail, undo the break.
2. Go through the `PARTIAL` comments. Delete the old text, and finish the test where a real gap is left. Then make `speccov` refuse a tagged test that says `PARTIAL`.
3. Replace the hand-kept list of failed reads with one test that goes over every screen part and every dialog, and makes each store read fail in turn (`harness.Faults`). When the page used that read, the answer must show the failure. New parts and reads join without an edit. Where a spec says that a failed read is allowed, the test names the scenario.
4. Try `check-blank` of the `errcheck` linter. Keep it if it finds real faults or needs few exceptions. Say the result in the Answer.
5. Delete the empty skip list (`internal/guardrails/skips.go`) and its code, if ticket 28 left it empty.

## Not in scope

- Whether the rest of the page stays up when one part fails. The spec says that the whole screen fails (`screen.md` Scenario 10), and an older owner decision says the opposite. The retro of 2026-12-22 asked the owner. Follow the spec, and check for his answer first.
- The rule of one test for each scenario, and mutation testing.

## Failure modes

- **The new test passes because no read failed.** It must count the reads that it broke, and fail when a part had none, unless the part needs no read.
- **A repaired test finds a product fault.** Fix it when it is small. If not, file it and name it in the Answer.

## Done when

1. Each of the four breaks, and the swallowed read of the Prompt Presets, makes a test fail. The Answer shows the failing line of each.
2. No `PARTIAL` is left in a tagged test, and a planted one fails the gate.
3. **Outside check:** a reviewer who did not write the change picks 20 other scenario tests at random, states the seed, and says how many could not fail. The Answer gives the count beside the 3 of 40 of the audit.
4. The full gate passes, and the owner has approved the merge.

## Comments

- 2026-12-25: a first list of more candidates exists from the catch-up: faults in the lines it changed that no test noticed. 24 of 83 were tried against all packages, and 10 passed. One looks like a real gap, by reading only: in `planWriteAheadCut` (`jobsteps/memory.go:238`), no test notices when the memory plan after a typed Input also adds the stand-in Input. The files `replant.out` and `grem-branch.out` are in `~/.local/share/chronicler-evidence/retro-issue-bucket/246/`. Finish the list with the tool of retro ticket [246](../../retro-issue-bucket/issues/246-build-planted-faults-in-go-without-a-hand-written-script.md), if it is built by then.
