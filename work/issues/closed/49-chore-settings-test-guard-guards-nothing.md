# SettingsTestGuard guards nothing

Source: the agent-text audit, 2026-12-04 ([results](../assets/agent-text-audit-2026-12-04/RESULTS.md)). The audit deleted the doc rule that asked for the guard, and left the code for this issue.

## The defect

`SettingsTestGuard` (`tests/test_utils/settings_guard.rs`) takes a lock on a private static `Mutex`, `SETTINGS_TEST_LOCK`. No other code takes that lock, and it guards no shared state:

- Each test app gets its own in-memory SQLite database (`empty_sqlite_storage` in `src/test_support/fixtures.rs`), so the settings of one test cannot reach another.
- `build.py` runs the tests through nextest, which runs each test in its own process. A static lock in one process cannot hold back a test in another, so the lock is never contended.
- No test under `tests/http/` changes an environment variable. The guard for API-key environment variables is a different one, `ApiKeyEnvGuard`, and only `src/bootstrap/wiring_tests.rs` takes it.

Eight files under `tests/http/` still take the guard, at about 120 places. `prompt_presets.rs` and `settings.rs` hold most of them. Each one tells a reader that the test needs to run alone, which is false.

## Done when

- `tests/test_utils/settings_guard.rs`, its module line and every use of `SettingsTestGuard` are gone.
- `python build.py integration` passes.
- If a test fails without the guard, the test names the shared state that it needs to protect, and gets a guard for that state only.

## Comments

- 2026-12-13, closed: consolidated into [Lean and fast integration and browser tests](../../wayfinder-maps/test-suite-lean/map.md), ticket [Remove unused `SettingsTestGuard` locks](../../wayfinder-maps/test-suite-lean/issues/05-task-remove-unused-settings-test-guard.md). The defect and "Done when" above carry over there.
