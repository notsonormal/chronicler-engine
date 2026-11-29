# Task: write the missing tests for prompt fitting, the prompt cleaner and the game rule boundaries

Type: task (AFK)
Status: open
Blocked by: 19

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (26 survivors classed missing-test): `application/prompting/assembler.rs` (10), `token_budget.rs` (6), `builders/sections.rs` (6), `domain/model/history_cut.rs` (1), `trigger.rs` (1), `utils/game_rules.rs` (2). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. This area goes first. Most rows want property tests (proptest is a dependency): the prompt fits the input limit and keeping one more older entry would not; the brace scan matches a simple reference scan; the history cut and the Trigger count hold at their exact boundaries.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught.
- `python build.py --no-browser` passes.
