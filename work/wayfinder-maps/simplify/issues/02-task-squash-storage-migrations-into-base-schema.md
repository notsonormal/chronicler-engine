# Squash storage migrations into one base schema

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Consolidate the 25 historical migration steps (versions 9 through 38) in `src/adapters/driven/storage/utils/plumbing.rs` into one base schema at version 38. Keep the `MIGRATION_STEPS` and `PRAGMA user_version` structure so future steps can still be appended and squashed again later.

## Context

- `src/adapters/driven/storage/utils/plumbing.rs` (1,046 lines) plus `plumbing_tests.rs` (1,130 lines) replay 25 historical steps (`v9` to `v38`) on every fresh database, including creating and dropping retired tables and wiping Games in v30.
- The owner decided that updates may discard saved Games, so keeping full upgrade paths from v9 to v37 earns nothing.
- Existing v38 databases (`db/eval08_*.db` and manual-play DBs) already report `PRAGMA user_version = 38`, so starting the squashed base schema at version 38 keeps them working unchanged.
- `scripts/tests/test_trial.py` parses SQL literals out of `plumbing.rs` to build its in-memory SQLite fixture, and `src/adapters/driven/storage/settings_tests.rs` holds one old `user_version = 19` migration test.

## Scope

1. Replace the `v9..v38` steps in `src/adapters/driven/storage/utils/plumbing.rs` with one base step at version 38 (`create_initial_schema`, using either a `schema.sql` file via `include_str!` or SQL statements in `plumbing.rs`). Verify that the resulting table, column, constraint, and index definitions match the current v38 schema exactly.
2. Keep `MigrationStep`, `MIGRATION_STEPS`, the compile-time version-order check, `run_migrations`, and `migrate_up_to` so future steps (`39`, `40`, and so on) append the same way and can be squashed again whenever the list grows.
3. Guard against stale pre-base databases (`0 < version && version < BASE_VERSION`). Return a clear error instead of running `CREATE TABLE IF NOT EXISTS` and silently bumping `user_version` to 38 on an incompatible schema.
4. Remove the obsolete `v9..v37` helper functions and their tests in `plumbing_tests.rs`, plus the v19 migration test in `src/adapters/driven/storage/settings_tests.rs`. Keep focused tests for fresh schema creation, idempotency on an existing v38 DB, and rejection of pre-base versions.
5. Update `scripts/tests/test_trial.py` (and `scripts/mutation_config.py` if affected) so its SQLite fixture reads the squashed base schema cleanly without relying on historical step order.
6. Update `docs/diataxis/reference/storage.md` and `docs/diataxis/explanation/storage_design.md` to document the squashed-base plus incremental-step approach.

## Done when

- A fresh database created by the squashed base schema has the exact same `sqlite_master` tables, columns, foreign keys, and indexes as today's v9..v38 migration chain.
- Existing v38 databases open without error and stay at `user_version = 38`.
- Opening a database with `0 < user_version < 38` returns a clear error.
- `python build.py --no-browser` passes cleanly (including `scripts/tests/test_trial.py`).

## Answer

Resolved 2026-12-13 in `2cd5dc79`. Squashed steps v9 through v38 into `schema.sql` at `BASE_VERSION = 38`, kept `MIGRATION_STEPS`, and refused pre-base databases with a clear error. Full `python build.py` passed.
