# Build: rework the first slice to the two designs (S1)

Type: build
Status: open
Blocked by: 02, 03

## Question

Does the Go version do what slice S1 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S1. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The first slice's Job, busy state, failure line and storage are rewritten to the target designs of tickets 02 and 03. Trace validation of model 1 runs in the gate.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **The D1 inputs (ticket 02):** the [target design](../assets/d1/target-design.md) of the Job and busy state, and the [compare with slice 1](../assets/d1/compare-slice1.md), whose section 7 is a suggested order of work. The code base is design B on Go branch `go-port/02-d1-judge-opus`. The contract, the suite, the trace model and the spec are in the Go repo's `main` since `9d3db7d`. Design B's branch is pushed to `origin`, so a fresh clone has it.
- **Checkpoint:** after this slice, run the measurement of section 4.4 and compare it with the 50 % stop numbers of section 4.2. Recount the lines (section 4.1).

## Done when

The done-when of block S1 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
