# Enable SQLite WAL mode in `DbPool` so concurrent readers do not hit `database is locked`

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Enable SQLite WAL (`Write-Ahead Logging`) mode and an explicit busy timeout in `DbPool::new` (`src/adapters/driven/storage/db.rs`) so concurrent readers (`scripts/trial.py`, `sqlite3` inspection) and the running server do not block each other on whole-file `DELETE`-journal locks.

## Context

Source: `/retro` 2026-12-16 of the `character-and-persona-editor` batch (`91d5ab8e`, subagent `517307ec`, steps 117–148). Owner decision (2026-12-16): fix SQLite concurrency at the database layer with WAL mode rather than adding retry/timeout workarounds in `scripts/trial.py` or test-only JSON HTTP endpoints.

- **Known:** `src/adapters/driven/storage/db.rs:17-20` opens SQLite with no `journal_mode` pragma (default `DELETE` mode), so readers and writers contend on whole-file locks.
- **Known:** During the Ticket 10 100-Cycle check trial (`517307ec`), both the reference run (after 21 minutes of live calls) and the candidate run (on Cycle 1) crashed in `scripts/trial.py:247` (`rows()`) with `sqlite3.OperationalError: database is locked`. Switching both trial databases to `PRAGMA journal_mode = WAL` let both 100-Cycle runs complete cleanly in parallel with zero lock errors.
- **Note on tests & docs:** Check whether any test inspects sibling files in a temp DB folder (e.g., `tests/bootstrap/run_branches.rs` checks only `chronicler_*` prefixes, so `-wal`/`-shm` sidecars on `probe-copy.db` should be fine, and in-memory `:memory:` DBs report `memory` instead of `wal`). Update `docs/diataxis/reference/storage.md` / `docs/diataxis/explanation/storage_design.md` to note WAL mode and that copying a live `.db` snapshot requires stopping the server or checkpointing first.

## Done when

1. `DbPool::new` (`src/adapters/driven/storage/db.rs`) enables `PRAGMA journal_mode = WAL` (for file-backed DBs) and sets an explicit `busy_timeout` (e.g. `5000` ms or via `conn.busy_timeout(...)`).
2. A storage test (`tests/storage/` or `src/adapters/driven/storage/db_tests.rs`) verifies a file-backed `DbPool` opens in `wal` journal mode and allows a concurrent reader while a write transaction is active without returning `database is locked`.
3. `docs/diataxis/reference/storage.md` and `docs/diataxis/explanation/storage_design.md` document WAL mode and live-copy checkpointing cleanly.
4. `python build.py` passes and a `/code-review` passes with its findings fixed.
