# Remove the storage Backend enum

Type: task (AFK)
Status: claimed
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
