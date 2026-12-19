# Task: clean-room design of the Job and the busy state (D1)

Type: task
Status: claimed
Blocked by: 01

## Question

Does the Go version do what slice D1 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block D1. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The clean-room design of the Job, the busy state, the failure line and the failure messages, with Autoplay and Draft. Its spec is a TLA+ model in spec words plus the spec scenarios. Model 1 is part of the result.
- **Steps:** section 3.2, steps 1 to 9. **Judging:** section 3.4, design (a). **Seats:** section 3.5.
- **Owner stops** (section 3.6): the sign-off of the spec, one `/lplan` round on the gap list, the choice of the target design, and any TLC counterexample that shows a gap in the specs.
- **Done when:** TLC passes model 1; the leak check finds 0 Rust names in the spec, the model and the prompts; each design is scored by section 3.4; the owner chose the target design; the target design is a section of `docs/design.md` in the Go repo; the list of differences from the first slice (step 9) is in the Answer. It is the work of ticket 04.
- Do not run it at the same time as a slice that changes Job or storage code (section 3.1).

## Done when

The done-when of block D1 holds. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
