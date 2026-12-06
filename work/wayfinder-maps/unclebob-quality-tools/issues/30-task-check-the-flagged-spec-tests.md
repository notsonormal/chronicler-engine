# Task: check the 34 flagged spec tests

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Apply the spec-test half of [ticket 29](./29-task-apply-the-spec-first-test-rule.md) to the 34 spec tests that `assets/20-run/spec_first_flags.tsv` flags: 7 assert only a status code, 22 are twins within one spec file, 7 are twins across spec files.

## Context

- The three checks (owner, 2026-12-04, from [ticket 28](./28-grilling-review-spec-scenarios.md)): a spec test checks a result the player can see; it is not the same promise as another scenario with different values; it checks what the scenario claims, not only the status.
- A test that fails a check is fixed, or merged with its twin. A merge that removes a scenario changes the spec text, and waits for the owner before it lands. No spec item is dropped because the agent judges it unimportant.
- The flags were computed at `2c629fe0`; re-check each against the current tree.

## Done when

- A report lists each flagged test with its check result and the fix or merge, with its reason; scenario removals are listed for the owner, not applied.
- Fixes land with `python build.py --no-browser` passing and a mutation run on any changed production code.

## Answer

2026-12-06: of the 34 flagged tests, 26 pass the three checks and 8 got stronger assertions. No merge is proposed: each twin pair is the same refusal on two routes, or two refusals on one route, and the complete-specs rule of `tests/STRATEGY.md` counts those as separate promises. The owner approved two spec-text changes on 2026-12-05: six scenarios now state what their fixed tests check, and 12 exact-body sentences of `docs/specs/prompt_presets.md` now match the engine's text (21.25 was found in review, and its test moved from tag 21.26 to 21.25). No production code changed, so no mutation run was needed. Gate steps on base `cd2d40e3` pass (268 guardrail, 920 integration, 3 skipped); the work-record step fails only on a base wiki link to the deleted retro 126. Report: [asset 30](../assets/30-spec-test-checks.md).
