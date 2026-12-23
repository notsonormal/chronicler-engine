# The lib tests need dev-dependencies that Windows does not get

Source: the ambition audit of 2026-11-28, track 03 ([catalogue](../assets/ambition-audit-2026-11-28/03-bugs-to-properties/catalogue.md); [review](../assets/ambition-audit-2026-11-28/03-bugs-to-properties/review.md))

## The defect

`Cargo.toml:41` declares most dev-dependencies under `[target.'cfg(not(target_os = "windows"))'.dev-dependencies]`: `proptest`, `tempfile`, `tower`, `chrono` and others. The tests that use them have no Windows gate. For example, `src/domain/model/utils/mod.rs` compiles `game_rules_tests`, which uses `proptest`, for every target. So a Windows build of the lib tests cannot resolve `proptest` (inferred, never built on Windows).

The table came with the move of `chronicler_engine/` to the root (`d8644394`, 2026-08-11). `build.py` and `tests/test_utils/server.rs` have Windows code, so Windows is meant to work (inferred).

## Done when

- A decision: Windows runs the tests, or Windows only builds and runs the engine.
- If Windows runs the tests: the dev-dependencies that the tests use are declared for every target, and `cargo test --no-run` on Windows compiles.
- If not: `Cargo.toml` and `ENVIRONMENT.md` say so.

## Comments

- 2026-12-23: Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. It is about a Cargo table, and Go has no such split. Whether the Go tests must run on Windows stays a question of [go-port ticket 33](../../wayfinder-maps/go-port/issues/33-task-rule-the-inherited-defect-questions.md).
