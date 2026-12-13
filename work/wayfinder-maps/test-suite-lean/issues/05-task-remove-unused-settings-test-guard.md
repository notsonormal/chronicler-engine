# Remove unused `SettingsTestGuard` locks

Type: task (AFK)
Status: claimed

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
