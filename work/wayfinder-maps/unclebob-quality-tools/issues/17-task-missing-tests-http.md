# Task: write the missing tests for the HTTP forms, picker lists and headers

Type: task (AFK)
Status: open
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (21 survivors classed missing-test): `http/view_models.rs` (7), `worlds/handlers/worlds.rs` (6), `builders/headers.rs` (2), `utils/fragment.rs` (2), `prompt_presets/handlers` and `templates` (2), `settings/handlers/settings.rs` (1), `utils/answer_words.rs` (1). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. Includes the Connection and preset picker lists, the Connection `max_tokens_ceiling` kept on edit, World rules and room images on the World form, and a one-mode preset create.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.
