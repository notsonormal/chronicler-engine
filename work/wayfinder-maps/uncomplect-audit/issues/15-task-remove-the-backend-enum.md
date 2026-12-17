# Remove the storage Backend enum

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Remove the one-variant `Backend` enum (U26), as the owner decided in [ticket 03](03-grilling-reopen-three-earlier-decisions.md) (question 3). `Storage` holds the `DbPool` directly. The test failure injection (`BackendKind::Test`, `#[cfg(feature = "testing")]`) becomes an optional field on `Storage`, not a second variant around the backend. The one-arm matches go (43 `Backend::Sqlite` and 9 `BackendKind::` at `ea47e2db`).

## Context

- Finding in full: [the storage report](../assets/areas/storage.md) F5. State at HEAD: [the refresh](../assets/refresh-2026-12-16.md), ticket 03 row.
- Code: `src/adapters/driven/storage/core.rs` (`Backend`, `BackendKind`, `WriteOverrides`), and every `match` on them under `src/adapters/driven/storage/`.
- A refactor: no change the player sees, no stored-data change, no spec change. If one appears, stop and ask (map Notes).
- Fence: the type itself (no enum is left to grow an arm). If a `[TRIVIAL_ENUM]` marker or a guardrail lists `Backend`, update it.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md).
3. Follow the stop rule and the seven end items in the map's Notes.

## Answer

Resolved on 2026-12-17, merged into main as `8e6cbad4` (owner approved in chat).

1. **Holds** at `ea47e2db`: `enum Backend` had one variant (`core.rs:25`), `BackendKind` wrapped it (`core.rs:136`), and `WriteOverrides` mirrored it (`core.rs:147`).
2. **Test:** a pure type removal, so no test can fail before it. The existing failure-injection tests cover every path and pass: `tests/storage/changes.rs` (`with_test_failures`), `tests/http/settings.rs` (`with_failure`), `tests/http/games_settings.rs` (`TxWrite`), `tests/http/screen_load.rs` (`add_failure`).
3. **verify-gate:** no covered function changed its holds; hashes recorded where a line moved.
4. **Build:** the full gate passed after the rebase onto `84188703` (`logs/build_20261217_121621_3778848.log` in the worktree).
5. **Review:** document review and the two `/code-review` passes; eight valid findings fixed (doc leftovers; one `TestFailureHandle` with private fields), four rejected with reasons. Comment-fixer pass applied.
6. **One commit:** `8e6cbad4`.
7. **Fence:** the type itself; no enum is left to grow an arm.

Also: the outer `Mutex<BackendKind>` is gone; each call and transaction holds the `DbPool` connection lock for its whole body, and the revision bump stays under it. A planted test failure now returns before the connection lock (test builds only).

Left out of F5 (fog on the map): `StorageCall::SeedGameRow`, through which `fixtures.rs` writes a Game row outside `Tx`, and the visibility of `with_conn` and `Tx::write_game_row`.
