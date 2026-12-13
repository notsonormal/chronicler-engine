# Trim duplicated unit tests, fix broken assertions, and share top fixtures

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Apply the unit-test wins (A1, A5, and the top two slices of B1) from [unit-tests-and-presets-audit.md](../assets/unit-tests-and-presets-audit.md).

## Context

- The audit classified all 418 unit tests in `src/**/*_tests.rs` against `tests/STRATEGY.md`.
- 31 unit tests (about 436 lines, plus about 90 lines of orphaned helpers) duplicate named `tests/http/` tests.
- Several unit tests cannot fail as named or test the wrong wire format (A5).
- Two large fixture blocks are copy-pasted byte-for-byte or hand-faked alongside `MockBackend` (B1 top slices).

## Scope

1. **A1 (delete 31 class-(d) unit tests):** remove the 31 clearly duplicated tests listed in [unit-tests-and-presets-audit.md](../assets/unit-tests-and-presets-audit.md) and their orphaned helpers. Keep the two borderline tests (`test_the_first_cut_has_no_previous_entry` and `test_a_system_part_that_cannot_fit_the_window_fails`). Run targeted mutation checks on `history_cut.rs` and `generation.rs` if practical, or verify every deleted test's covering `tests/http/` assertion.
2. **A5 (fix 2 broken tests, delete ~7 unfailing tests):**
   - Fix `agents/runner_tests.rs::test_runner_from_configs_keeps_one_agent_per_hook` to assert the actual count instead of `!is_empty()`.
   - Fix `http/utils/handler_helpers_tests.rs` to assert the `""` to `None` branch.
   - Delete the 4 JSON-decoded form tests in `history_tests.rs` and `actions_tests.rs`, the byte-identical SQLite duplicate in `storage/settings_tests.rs`, the 2 test-support tests in `storage/core_tests.rs`, and the assertion-free proptest in `game_rules_tests.rs`.
3. **B1 (top two fixture slices only):**
   - Share the duplicated `Fixture` and `preset()` builders between `assembler_tests.rs` and `narrator_tests.rs` in `src/test_support/`.
   - Replace the 4 hand-written `LlmProvider` fakes in `orchestration_tests.rs` with `MockBackend` or `ScriptedModel`.
   - Leave the remaining smaller local fixtures and `game_rules_tests.rs` (B2) alone.

## Done when

- All 31 duplicated tests, unfailing tests, and the two copied fixture blocks are cleaned up.
- `python build.py --no-browser` passes cleanly.

## Answer

Merged into `main` as `f594ddd0` (−780 net lines across 27 files). Unit tests dropped from 418 to 379 by removing 31 duplicated tests and 8 unfailing or wrong-format tests, fixing 2 assertions, and sharing `TestPromptScene` plus `ScriptedModel` fakes.
