# Game Lifecycle Specification (Model 3)

This model specifies the life of a Game across create, switch, delete, reset, Stop, and Save of Game settings, interleaved with Jobs running on any Game. Each browser tab plays its own named Game; the stored `active` pointer stays only as the Initial Game for tabs that name none. It models at most one running Job holding each Game at a time (`busy` is a boolean and `jobGen` is a single counter per slot). It uses the terms of `CONTEXT.md`.

Source specs: `docs/specs/games.md`, `docs/specs/reset.md`, `docs/specs/actions.md` (Scenario 30).

## Rules

- **L1 (Initial Game validity):** `active` is either empty (`NoGame`) or an existing Game (`exists[active]`).
- **L2 (Create):** Creating a Game adds an idle Game, increments its incarnation counter, sets `active` to the new Game, and advances `rev`. Existing Games and their Jobs continue undisturbed.
- **L3 (Switch):** Switching to an existing Game `g` updates `active` to `g` and advances `rev`. It is allowed while any Game is busy, and it leaves every Game's busy state and running Job unchanged.
- **L4 (Delete):** Deleting any existing Game succeeds even while a Job holds it (and even when it was the stored Initial Game `active`): its running Job is killed (counted as a pending late answer), the Game is removed, `active` clears to `NoGame` if it pointed to the deleted Game, other Games stay unchanged, and `rev` advances. Deleting the Game open in the requesting tab is refused (no change, no bump). Deleting an unknown Game is an idempotent no-op (no change, no bump).
- **L5 (Reset):** Resetting any existing Game succeeds even while a Job holds it: its running Job is killed (counted as a pending late answer), the Game starts fresh with an incremented incarnation counter, keeps its Game settings, becomes idle, sets `active` to the reset Game when `active` was `NoGame` (otherwise leaving `active` unchanged), and `rev` advances. In `Trace.tla`, the replacement Game's new id takes over the slot.
- **L6 (Job lifecycle and late answers):** A Job starts on an existing idle Game holding Send (`busy = TRUE`, `sendHeld = TRUE`) and capturing that Game's incarnation (`jobGen = gen`). Entering the tail releases Send while keeping the Game busy (`busy = TRUE`, `sendHeld = FALSE`). A Job may commit only while its Game exists, is busy, and matches `jobGen = gen`. A Job killed by Stop, Reset, or Delete drops its late answer (`DropLate`) with no mutation to state or `rev`.
- **L7 (Save of Game settings):** Saving Game settings is allowed on an existing Game whenever Send is not held (idle or during a Job's tail) and advances `rev`. Saving while Send is held is refused (no change, no bump).
- **L8 (Stop):** Stop acts on its target Game `g`: it kills the running Job on `g`, leaves every other Game's running Job undisturbed, and advances `rev`.
- **L9 (Monotonicity):** `rev` and every Game's incarnation counter `gen[g]` never decrease.
