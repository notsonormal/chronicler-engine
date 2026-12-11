# A migration bumps the schema version in ten test literals, and a missed one fails only in the gate

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Each new migration changes the latest schema version. The storage tests assert that version as a bare number, `assert_eq!(version, 35)`, in ten places across two files. An implementer that misses one learns it from a 5-minute gate. Should the tests assert `LATEST_VERSION` (or a helper) instead of the number?

## Context

Source: `/retro` 2026-12-09 of the issue 59 coordinator session `01a24bc7` (Author's Note), friction scan of its implementer `01a25c63-606f`.

- **known** On `main` at `a4b4dc5c`, `assert_eq!(version, 35)` stands at `src/adapters/driven/storage/settings_tests.rs:106` and at nine lines of `src/adapters/driven/storage/utils/plumbing_tests.rs` (72, 280, 466, 801, 819, 879, 893 and more). `plumbing.rs:105` already has `const LATEST_VERSION`, private to the module.
- **known** The implementer added migration v36. It grepped `tests/storage/*.rs scripts/` for `35` and fixed `plumbing_tests.rs`, but not `settings_tests.rs`. Its `--no-browser` gate (20:26) failed on `test_migration_v20_v21_reshapes_registry_and_backfills_flags` at `settings_tests.rs:106`. It fixed the line and ran `integration` again. Cost: about 7 minutes and two builds.
- **inferred** A test that checks "the migrations reach the latest version" does not need the number. A test that pins one migration step (`migrate_up_to(&conn, 29)`) does, and keeps its own literal.

- **known** Recurrence, 2026-12-10 (prompt-evals ticket 05, implementer `01a262d0-6eb1`). Migration 37 moved `assert_eq!(version, 36)` to 37 in 8 places in `plumbing_tests.rs` and 1 in `settings_tests.rs`. The implementer found all 9, so no gate failed, but the diff carries 9 edits that are only the version number.

## Options to decide

- **A.** Make `LATEST_VERSION` `pub(crate)` and assert it in every "migrated to the latest" test.
- **B.** A test helper `assert_at_latest_version(&conn)` in the storage test support.
- **C.** No change: a migration is rare, and the gate names the failing line.
