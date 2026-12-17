# Implement the spec-to-test contract

Type: task (AFK)
Status: resolved
Blocked by: 01

## Question

Make the contract settled in [Decide the spec-to-test contract](01-grilling-spec-to-test-contract.md) (answers 1, 4, 7, 8, 9, 11, 12) true in the checker, the rule docs and the specs, so that later pruning tickets work against enforced rules.

## Scope

- `scripts/validate_feature_spec.py` (with tests in `scripts/tests/`):
  - fail when a scenario has more than one tagged test, or a test carries more than one tag (answer 1);
  - fail when one spec file declares the same scenario number twice (answer 8);
  - fail when a `Scenario N.N` / `SCENARIO N.N` mention in `tests/` or `docs/specs/` has no spec file name on the same line (answer 11). Headings in `docs/specs/` are exempt.
- Renumber the second `Scenario 20.74` in `docs/specs/games.md` (the World option of the New Game form) and its tag in `tests/http/games_fragment.rs`. Fix `tests/browser/prompt_presets.rs:8`.
- Merge the tests of, or split the scenario of, each of the 20 scenarios with more than one test listed in answer 1 of ticket 01. Prefer merging into one test when the tests check one rule; split the scenario when they check different rules (answer 4).
- `tests/STRATEGY.md`: replace "Complete specs" with the shared-rule wording (answer 2: route-specific responses per route, shared mechanisms as a Property of the owning spec plus one sweep scenario checked against the router); add the granularity rule (answer 4), the removal rule (answer 7), the per-file numbering and reference rules (answers 8, 11, 12), the one-test rule (answer 1), and clippy dead-code as the check for `run_checks` wiring (answer 9 — confirm it by removing one call locally and running `python build.py clippy`).
- `docs/diataxis/reference/coding_standards/integration_test_standards.md`: align only where it restates these rules.
- Do not delete per-route repeats here; that is [Delete HTTP repeats of the shared rules](09-task-http-shared-rule-cleanup.md).
- Coordinate with [The turn flow](../../../wayfinder-maps/turn-flow/map.md) if it is editing `tests/browser/stub/failure_display.rs`, `action_controls.rs` or `tests/http/failure_display.rs` at the same time.

## Done when

- `python scripts/validate_feature_spec.py` passes with the new checks, and each new check has a failing and a passing case in `scripts/tests/`.
- `python build.py clippy` and `python build.py --no-browser` pass; `python build.py browser` passes if any browser test changed.
- `/simple-after-plan` ran before reporting done.

## Answer

Built on branch `test-suite-lean/08-spec-contract` (tip `65e617a8`, 2026-12-14) and merged into `test-suite-lean/integration`, which merged into `main` as `e7693dc3` on 2026-12-14.

- **New checks in `scripts/validate_feature_spec.py`,** each with a failing and a passing case in `scripts/tests/test_validate_feature_spec.py`: a scenario with more than one tagged test, a test with more than one tag, a number declared twice in one spec file, and a `Scenario N.N` / `Scenarios N.N` mention in `tests/` or `docs/specs/` with no existing spec file name on its line.
- **One test per scenario:** 16 of the 20 scenarios with several tests got one merged test (the old bodies became untagged `assert_*` helpers; no assertion dropped). Four browser scenarios were split instead, because their checks could not share one page or setup: 42.12 and 42.13 of `docs/specs/browser_autoplay.md`, and 16.98–16.100 of `docs/specs/browser_dashboard.md`. The split of the old 16.73 into 16.73 and 16.99 goes against answer 3 and is handed to [Decide which browser scenarios to cut or re-tier](11-grilling-browser-suite-pruning.md). 25.5, 41.9 and 21.25 were merged although they state several rules; their split is handed to [Delete HTTP repeats of the shared rules](09-task-http-shared-rule-cleanup.md).
- **Numbers and references:** the second 20.74 of `docs/specs/games.md` became 20.78; the reference check found 15 more mentions with no spec file, now fixed. The new numbers skip 42.11 and 16.95–16.97, which the `turn-flow` branches declare.
- **`tests/STRATEGY.md`:** the shared-rule, granularity, removal, one-test, numbering and reference rules. The answer-3 rule for client failure reports waits for ticket 11.
- **Runner wiring:** the build removed one `run_checks` call and ran `python build.py clippy`, which failed with "function `run_checks` is never used". So no new check was added.
- **Checks:** the full gate passed on the branch (`logs/build_20261214_000235_528817.log` in its worktree: 260 guardrail, 1,003 integration, 45 browser tests). `/simple-after-plan` ran on the branch and runs again on the integration branch.
