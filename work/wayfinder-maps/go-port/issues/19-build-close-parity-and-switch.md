# Build: parity close and the switch (S15)

Type: build
Status: claimed
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 13, 14, 15, 16, 17, 18

## Question

Does the Go version do what slice S15 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S15. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** Prove what the first slice did not prove, run the last test before the switch, and prepare the public repo.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **The last test** (plan, section 8, Question 7): no scenario skipped without an approved reason, the full gate green, a real-model session by the coordinator with evidence, and one session of about 30 minutes that the owner plays on Go.
- **Windows** (Question 6): the `.exe` with `harper-ls.exe` and the mock model.
- **Going public** (Question 4): `scripts/public_check.sh --history`. If it finds a private string, the public repo starts from one clean first commit. The private clone keeps its history.
- **Owner stops:** the approved skip reasons, his play session, and the moment of the switch.

## Done when

The done-when of block S15 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
