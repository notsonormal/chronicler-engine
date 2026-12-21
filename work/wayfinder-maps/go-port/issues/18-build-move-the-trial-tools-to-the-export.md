# Build: the trial and eval tools read a Game through the export (T)

Type: build
Status: claimed
Blocked by: 03, 11

## Question

Does the Go version do what slice T of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block T. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The tools in this repo (`scripts/trial.py`, `scripts/blind_playtest.py`, `scripts/eval/`) read a Game through `chronicler export` instead of the Rust tables.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- The Python changes are in this repo. Before the switch, the tools must still work against the Rust server too, because the owner plays and trials on Rust until then.

## Done when

The done-when of block T and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
