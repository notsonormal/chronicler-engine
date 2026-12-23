# Decide how `plumbing_tests` prevents `schema.sql` vs `MIGRATION_STEPS` column-order drift

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

How should `plumbing_tests` guarantee that a fresh database from `schema.sql` and a database upgraded through `MIGRATION_STEPS` share the exact same tables and column order without relying on hand-written reverse-DDL helpers?

## Context

Source: `/retro` 2026-12-16 of the `character-and-persona-editor` batch (`91d5ab8e`, Spec reviewer `31fe3bf1` step 254, fixed in `06b12583` / `69aa713f`).

- **Known:** `src/adapters/driven/storage/utils/plumbing.rs` initializes new databases from `schema.sql` at `BASE_VERSION = 38` and then runs `MIGRATION_STEPS` (`39..LATEST_VERSION`), while `schema.sql` is edited in place to match `LATEST_VERSION`.
- **Known:** Because `plumbing_tests.rs` constructs pre-upgrade fixtures by running `schema.sql` and manually undoing recent columns (`prepare_v46_database`, `prepare_v48_database`, `prepare_v49_database`), Slice 1 (`6a19f7d1`) placed `personas.world_id` before `name` in `schema.sql` whereas migration 47 (`ALTER TABLE personas ADD COLUMN world_id`) appended it after `updated_at`. Four slice builds and reviews missed the column-order drift until integration Spec review caught it.

## Options

- **(A)** Freeze `schema.sql` at `BASE_VERSION` so every fresh database actually executes `MIGRATION_STEPS` and cannot drift from upgraded databases.
- **(B)** Keep `schema.sql` at `LATEST_VERSION` and store one frozen `v38` SQL fixture in `plumbing_tests.rs` so a single test checks `v38 -> LATEST_VERSION` column-for-column parity automatically on every migration.
- **(C)** Keep manual per-step `prepare_vNN_database` helpers and rely on review.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Fault absent: Go builds every database, new or old, from one list of migrations. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
