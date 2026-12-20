# Build: Settings, providers and LLM messages (S4)

Type: build
Status: claimed
Blocked by: 04, 06

## Question

Does the Go version do what slice S4 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S4. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **Checkpoint:** after this slice, run the measurement of section 4.4 against the 75 % stop number of section 4.2.

## Done when

The done-when of block S4 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
