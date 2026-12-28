# Game Lifecycle Specification (Model 3)

This model specifies the life of a Game across create, switch, delete, reset, Stop, and Save of Game settings, interleaved with Jobs running on any Game. It models at most one running Job holding each Game at a time (`busy` is a boolean and `jobGen` is a single counter per slot). It uses the terms of `CONTEXT.md`.

Source specs: `docs/specs/games.md`, `docs/specs/reset.md`, `docs/specs/actions.md` (Scenario 30).

## Rules

- **L1 (Active Game validity):** `active` is either empty (`NoGame`) or an existing Game (`exists[active]`).
- **L2 (Create):** Creating a Game adds an idle Game, increments its incarnation counter, makes it `active`, and advances `rev`. Existing Games and their Jobs continue undisturbed.
- **L3 (Switch):** Switching to a different existing Game moves `active` and advances `rev`. It is allowed while the previous active Game or target Game is busy, and it leaves every Game's busy state and running Job unchanged. Switching to the already-active Game is a no-op with no bump.
- **L4 (Delete):** Deleting a non-active existing Game succeeds even while a Job holds it: its running Job is killed (counted as a pending late answer), the Game is removed, the active Game stays unchanged and idle/busy as before, and `rev` advances. Deleting the active Game is refused (no change, no bump). Deleting an unknown Game is an idempotent no-op (no change, no bump).
- **L5 (Reset):** Resetting the active Game succeeds even while a Job holds it: its running Job is killed (counted as a pending late answer), the Game starts fresh with an incremented incarnation counter, keeps its Game settings, becomes idle, remains `active`, and `rev` advances. In `Trace.tla`, the replacement Game's new id takes over the slot.
- **L6 (Job lifecycle and late answers):** A Job starts on an existing idle Game holding Send (`busy = TRUE`, `sendHeld = TRUE`) and capturing that Game's incarnation (`jobGen = gen`). Entering the tail releases Send while keeping the Game busy (`busy = TRUE`, `sendHeld = FALSE`). A Job may commit only while its Game exists, is busy, and matches `jobGen = gen`. A Job killed by Stop, Reset, or Delete drops its late answer (`DropLate`) with no mutation to state or `rev`.
- **L7 (Save of Game settings):** Saving Game settings is allowed on an existing Game whenever Send is not held (idle or during a Job's tail) and advances `rev`. Saving while Send is held is refused (no change, no bump).
- **L8 (Stop):** Stop models stopping a busy active Game: it kills the running Job on the active Game, leaves every other Game's running Job undisturbed, and advances `rev`.
- **L9 (Monotonicity):** `rev` and every Game's incarnation counter `gen[g]` never decrease.
