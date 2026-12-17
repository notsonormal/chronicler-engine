# Close the rest of the storage seam finding

Type: task (AFK)
Status: open
Blocked by: —

## Question

Settle what [ticket 15](15-task-remove-the-backend-enum.md) left of the storage finding F5 (U26): a test fixture writes a Game row outside `Tx` through `StorageCall::SeedGameRow` (`src/test_support/fixtures.rs`), and `with_conn` and `Tx::write_game_row` are wider than they need to be.

## Context

- Finding in full: [the storage report](../assets/areas/storage.md) F5; ticket 15's Answer.
- Owner, 2026-12-17: taken here as a small task. If the fixture needs a write that `Tx` must not offer, say so and propose a verdict.
- Test code and visibility only; no change the player sees.
