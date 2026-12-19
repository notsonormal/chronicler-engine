# Task: clean-room design of the storage shape (D2)

Type: task
Status: open
Blocked by: 02

## Question

Does the Go version do what slice D2 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block D2. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** The clean-room design of storage: a database built from empty by fixed migrations, stored structs apart from domain types, shipped Worlds and presets read-only with the person's edits as copies.
- **Steps:** section 3.3, with steps 1, 3, 4, 5 and 6 of section 3.2. **Judging:** section 3.4, design (b). **Seats:** section 3.5.
- **Input from ticket 02:** what one Job saves in one step.
- **Also in this design:** the read-only `chronicler export` of a Game as JSON (slice T, plan Question 3). The export is a view of the storage shape, so this design fixes its format.
- **Done when:** the owner signed off the storage facts and answered the gap list; the target design is a section of `docs/design.md`; the list of differences from the first slice is in the Answer.

## Done when

The done-when of block D2 holds. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.
