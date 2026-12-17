# Close the rest of the storage seam finding

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Settle what [ticket 15](15-task-remove-the-backend-enum.md) left of the storage finding F5 (U26): a test fixture writes a Game row outside `Tx` through `StorageCall::SeedGameRow` (`src/test_support/fixtures.rs`), and `with_conn` and `Tx::write_game_row` are wider than they need to be.

## Context

- Finding in full: [the storage report](../assets/areas/storage.md) F5; ticket 15's Answer.
- Owner, 2026-12-17: taken here as a small task. If the fixture needs a write that `Tx` must not offer, say so and propose a verdict.
- Test code and visibility only; no change the player sees.

## Answer

Resolved on 2026-12-17, merged into main as `43deba97` (owner approved in chat); the full gate passed on the merged result.

- **Holds:** `fixtures.rs` wrote a Game row outside `Tx` through `StorageCall::SeedGameRow`, and an older helper wrote one with raw SQL.
- **Fix:** `seed_game_row` goes through `transaction_new_game`; `SeedGameRow`, `seed_default_game_row` and `sqlite_storage` are gone; `with_conn` and `with_conn_and_writes` are `pub(super)`; `Tx::write_game_row` is private.
- **Breaking test:** the guardrail `test support writes through the storage API` failed on the old code with three violations. It bans write routes (raw `INSERT`/`UPDATE`/`DELETE` SQL, `DbPool`, `.conn()`, `with_conn`, `write_game_row`) and allows read-only helpers such as `test_row_count`.
- **Fence:** the narrowed visibility, plus that guardrail.
