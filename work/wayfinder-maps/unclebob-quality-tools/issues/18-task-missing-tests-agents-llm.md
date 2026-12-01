# Task: write the missing tests for the Agents, the Narrator, the LLM transport and the failure texts

Type: task (AFK)
Status: open
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (19 survivors classed missing-test): `agents/quantifier/utils/parser.rs` (4), `agents/quantifier/prompt.rs` (1), `narration/narrator.rs` (4), `pipeline/job.rs` (1), `connection_test_service.rs` (1), `games/view_query.rs` (1), `llm/transport/utils/response.rs` (2), `error.rs` (3), `utils/harper.rs` (2). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. The `response.rs` byte-slice crash is fixed separately in [ticket 13](./13-task-fix-error-body-slice.md); its two rows here are the snippet-length tests.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.
