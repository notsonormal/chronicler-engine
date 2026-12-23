# Make the World edit and the reset all or nothing

Type: task (AFK, decide and do)
Status: resolved
Blocked by: —

## Question

Make two writes all or nothing. Choose each fix under the enforcement order of the map Notes, and put it in place.

- **The World edit (storage-04).** `write_world` uses a transaction. `update_world` writes the `worlds` row and then the `maps` row on the bare connection (`src/adapters/driven/storage/worlds.rs:305-332`). A failed map write leaves the card and the map different. The fix is one transaction, as `write_world` does.
- **The reset (gate-07).** `replace` commits the create unit, removes the old holder, then runs the delete unit (`src/application/generation/gate.rs:606-616`). When the delete fails, the running Job is stopped by a reset that reported failure, and the new Game stays as an orphan. Its doc comment says that a failure leaves the old Game, its entry and the pointer as they were.
  A `Tx` is bound to one Game, so the create and the delete cannot share one transaction today. The candidate fixes: a transaction for two Games; or undo the create when the delete fails, and remove the old holder only after the delete commits.

## Context

- Findings in full: storage-04 in [the storage report](../assets/storage.md), gate-07 in [the gate report](../assets/gate.md). The coordinator confirmed both in the code.
- A transaction for two Games changes the shape of `Tx`. If that is not a local change, stop and say so (map Notes).
- `replace` is covered by `verify-gate`, so the task runs `/verify-gate` (map Notes).
- The test of each fix uses the injected failures of `src/adapters/driven/storage/write_guard.rs`.
- The six end conditions of the map Notes apply.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The World edit writes the card, the map and the Scenarios as one row in one update. The reset creates and deletes in one transaction, and stops the Job after the commit. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.

## Comments

- 2026-11-29 (ambition audit): **storage-04 has a test that fails today, and a fix.** They are in [issue 08](../../../issues/closed/08-bug-world-update-writes-the-map-outside-the-transaction.md), which is the same defect: `prop_a_failed_map_write_leaves_the_world_row_unchanged` and `03-bugs-to-properties/fix-08.patch` of [the ambition audit](../../../issues/assets/ambition-audit-2026-11-28/README.md). Whichever lands first, write one line in the other.
- 2026-12-15 (owner decision, merged from [issue 08](../../../issues/closed/08-bug-world-update-writes-the-map-outside-the-transaction.md), which is now closed): **the storage-04 half of this ticket is ready to build as written.**
  - Known at `cb364e75`: `Storage::update_world` (`src/adapters/driven/storage/worlds.rs:253-291`) runs `UPDATE worlds`, then `write_map_row` (`:287`), on the bare connection. `write_world` wraps both writes in one transaction. Both World routes call `update_world`: the detail save and the posture save, through `src/application/world_catalogue.rs`.
  - Impact (inferred): low. The map write must fail after the World write, for example on a full disk or a lock error. The call returns `Err`, and the `worlds` change number does not rise, so the dashboard does not reload the half-written World.
  - Done when: `update_world` writes the World row and the map row in one transaction. A test makes the map write fail through the write guard (a SQLite trigger also works) and finds the World row unchanged.
  - Audit material: `prop_a_failed_map_write_leaves_the_world_row_unchanged` and `03-bugs-to-properties/fix-08.patch` of [the ambition audit](../../../issues/assets/ambition-audit-2026-11-28/README.md). Shrunk counterexample: the World name is "Aaax", and "Aaa" was expected. The fix passed only together with `fix-15.patch` in one run, not alone.
