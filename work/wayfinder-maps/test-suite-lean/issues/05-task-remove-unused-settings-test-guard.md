# Remove unused `SettingsTestGuard` locks

Type: task (AFK)
Status: resolved

## Question

Delete `SettingsTestGuard` (`tests/test_utils/settings_guard.rs`), its module export, and all ~115 unused acquisitions in `tests/http/`, while keeping `ApiKeyEnvGuard` intact wherever process environment variables are mutated.

## Context

- Takes over [`SettingsTestGuard` guards nothing](../../../issues/closed/49-chore-settings-test-guard-guards-nothing.md), closed into this map on 2026-12-13.
- Each HTTP test constructs its own isolated in-memory SQLite database (`empty_sqlite_storage`), and `nextest` runs each test in its own process, so the in-process static `Mutex` in `SettingsTestGuard` protects no shared state under `nextest` while needlessly serializing ~115 tests under plain `cargo test` and misleading readers.
- Verify no test in `tests/http/` actually mutates process-wide state without `ApiKeyEnvGuard` (notably `settings_connection_form.rs:815` and `failure_display.rs:717` already use `ApiKeyEnvGuard`).
- Run `/simple-after-plan` before reporting done.

## Done when

- `tests/test_utils/settings_guard.rs`, its module export, and every `SettingsTestGuard` call are removed.
- If any test fails under concurrent execution without the guard, it names and guards only the actual shared state.
- `python build.py clippy` and `python build.py integration` pass.

## Answer

Built on branch `test-suite-lean/05-remove-settings-test-guard` (`65b7c1e0`, `4aaf6ac0`) and merged to `main` at `260cb67b` on 2026-12-13 (worktree removed).

- **Changes (`65b7c1e0`):** Deleted `tests/test_utils/settings_guard.rs`, removed its exports in `tests/test_utils/mod.rs` and `tests/http/mod.rs`, and removed 9 imports and 115 `SettingsTestGuard::new()` acquisitions across 9 `tests/http/` files (`12 files changed, 150 deletions(-)`). Left `ApiKeyEnvGuard` untouched. Confirmed `rg "SettingsTestGuard|settings_guard|SETTINGS_TEST_LOCK" src tests docs scripts` returned zero matches.
- **`/simple-after-plan` verification:**
  - Comment cleanup (`4aaf6ac0`): deleted 11 comment blocks (18 lines) and shortened 2 blocks across 6 touched files (all verified under the KEEP test).
  - Code review (Standards + Spec): zero findings on both axes.
  - Full gate (`python build.py`, log `logs/build_20261213_181912_3920015.log`): passed (`260` guardrails, `993` integration / `3` skipped, `49` browser; working tree clean).
