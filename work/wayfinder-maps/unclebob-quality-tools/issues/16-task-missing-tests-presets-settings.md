# Task: write the missing tests for presets, setting defaults and seeding

Type: task (AFK)
Status: open
Blocked by: —

## Question

Write the missing tests that [asset 11](../assets/11-full-mutation-run.md) lists for these files (15 survivors classed missing-test): `domain/model/utils/settings_defaults.rs` (7), `world_defaults.rs` (1), `settings.rs` (1), `prompt_preset.rs` (1), `bootstrap/run.rs` (2), `bootstrap/load.rs` (2), `application/games/catalogue.rs` (1). Each row of the asset says what the test must check and whether it is an example or a property test.

## Context

Owner decision in [ticket 06](./06-grilling-mutation-testing-value.md), round 3 (2026-11-29): write all 92 missing tests, as task tickets grouped by area. Includes: a preset used by the quantifier or impersonate slot cannot be deleted; boot seeding keeps a preset that has only `writing_style` or `output_format`; Character files next to a World are seeded.

## Done when

- Every missing-test row of these files has a test that kills its mutant, or a one-line reason in this ticket why the row was wrong.
- New tests follow `tests/STRATEGY.md`: no new test in a file on the legacy list of `tests/infrastructure/guardrails/unit_test_allowlist.rs`.
- Proof: the mutation command of [ticket 19](./19-task-build-mutation-command.md), run on these files, shows the rows caught. The tests can be written before ticket 19 lands (owner, 2026-11-29); the ticket resolves only after this proof.
- `python build.py --no-browser` passes.
