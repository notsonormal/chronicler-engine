# Task: write the spec-first test rule, name its exceptions, and delete the tests it rules out

Type: task (AFK)
Status: open
Blocked by: —

## Question

Apply [ticket 25](./25-grilling-act-on-redundant-tests.md)'s answer: write the rule into `tests/STRATEGY.md` with each exception named, then delete the unit, storage and untagged HTTP tests that add nothing beyond the spec tests.

## Context

- Candidates at `2c629fe0`: the 1,275 non-spec tests outside `cover_with_tags_extra` in `assets/20-run/cover.json`, plus the 86 delete verdicts of [asset 20](../assets/20-redundant-tests.md) (some overlap).
- A candidate stays when it checks something mutants cannot see that no spec test checks (serde attributes and stored formats, string literals, data files), or when it tests a named exception: a complex pure function whose edge inputs no spec scenario reaches.
- Scenario deletions of [ticket 28](./28-grilling-review-spec-scenarios.md) can change which unit tests are needed; re-derive the candidate list from a fresh limited run, not from the old matrix, for any file 28 has touched.

- Spec tests too ([ticket 28](./28-grilling-review-spec-scenarios.md), owner 2026-12-04): each spec test is checked for three things: it checks a result the player can see, not an internal detail; it is not the same promise as another scenario with different values; it checks what the scenario claims, not only the status. A test that fails is fixed, or merged with its twin. A merge that removes a scenario changes the spec text too, and goes in the report for the owner before it lands. No spec item is dropped because the agent judges it unimportant.
- A removed test needs no replacement when another kept test catches its mutants. When a batch's mutation run shows a new survivor, it gets one of the outcomes of `guardrails.md` §Mutation Testing: another kept test catches it, its code is deleted (behaviour nobody needs), an `[[accepted]]` entry with its reason, or a new unit test (only when the behaviour is still wanted and the removed test was a poor way to check it, as for the named exceptions). Only 66 spec tests catch a mutant no other spec test catches, at `2c629fe0`.

## Done when

- The report lists each spec-test merge or fix with its reason; scenario removals wait for the owner.
- `tests/STRATEGY.md` states the rule and lists each exception function with its reason, in a few lines.
- A script check first: for each candidate, the literal values it asserts that no spec test asserts; those candidates are read before any verdict.
- Deletions land in batches by production file. Each batch has a `python build.py mutants start --all --file <its production files>` run with no new survivor, and `python build.py --no-browser` passes.
