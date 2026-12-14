# Drain and delete `tests/http/requires_migration/`

Type: task (AFK)
Status: claimed
Blocked by: 01

## Question

Drain all 66 quarantined tests in `tests/http/requires_migration/` under the spec-to-test contract settled in [Decide the spec-to-test contract](01-grilling-spec-to-test-contract.md), migrate the few unique assertions to their proper homes, and delete the quarantine folder, exemption, and pin.

## Context

- Takes over [Drain the `requires_migration/` quarantine](../../../issues/closed/20-drain-requires-migration-quarantine.md), closed into this map on 2026-12-13.
- Read [integration and browser test review, 2026-12-13](../../../wiki/test-suite-review-2026-12-13.md) and [`29-requires-migration-vs-specs.md`](../../../_closed/unclebob-quality-tools/assets/29-requires-migration-vs-specs.md) before touching any file.
- At `chronicler-engine@1ba2812b`, ~53 of the 66 tests (1,966 LOC, 11.8 CPU-test-s) duplicated existing tagged spec tests, and `text_check.rs:28` held the only `sleep` loop in `tests/http/`.
- Unique coverage to preserve (placed per the rules settled in [ticket 01](01-grilling-spec-to-test-contract.md)):
  1. **Critical XSS check:** `fragment.rs:337` (`test_list_games_fragment_escapes_html`) — the only HTTP test asserting `<script>` escaping of `Game` Display names in `GET /screen?parts=games` (`integration_test_standards.md` §7 forbids deleting without replacement).
  2. **3 unique mutant-catchers in `worlds_fragment_handlers.rs`:** `L51` (`GET /fragment/worlds/new`), `L395` (preserve `default_scenario_id`), and `L427` (clear `default_scenario_id` when removed).
  3. **`single_user_message` HTTP coverage:** `connections.rs:276,302,328` (fold into `settings_connection_form.rs` or confirm covered by `settings_tests.rs` + `chat_completions_tests.rs` per ticket 01's rule).
  4. **Check `server_impl_wiring.rs` (2 TCP bind tests):** move to `tests/bootstrap/` or drop if redundant with `tests/bootstrap/run_branches.rs`.
  5. **Check `core.rs:14` (`/reset` 500 on `GetGame`) and `text_check.rs:44,72` (`/action/check` disabled/empty):** keep only if not covered by existing error/text-check tests under ticket 01's rules.
- Run `/simple-after-plan` before reporting done.

## Done when

- `tests/http/requires_migration/` and `mod requires_migration;` are deleted.
- `TAG_EXEMPT_DIRS`, `REQUIRES_MIGRATION_TEST_COUNT`, and its check in `scripts/validate_feature_spec.py` are removed, along with the quarantine row and pin rule in `tests/STRATEGY.md`.
- All preserved unique checks (especially the XSS check) live in their new homes and pass.
- `python scripts/validate_feature_spec.py`, `python build.py clippy`, and `python build.py integration` pass.
