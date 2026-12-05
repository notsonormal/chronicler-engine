# Task: check the 34 flagged spec tests

Type: task (AFK)
Status: open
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
