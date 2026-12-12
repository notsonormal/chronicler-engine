# Grilling: which of the 86 delete verdicts should go, and does the storage-twin pattern need a rule?

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

[Ticket 20](./20-research-redundant-tests.md) gives 86 tests a delete verdict ([asset 20](../assets/20-redundant-tests.md)). Delete all of them, some groups, or none? 25 of them are storage unit tests with an identical `_sqlite` twin in `tests/storage/` or the same file: should a rule (tests/STRATEGY.md or a check) stop such twins coming back?

## Context

- The saving is small (about 4.1 s of summed test time, 4.7 % of the tests); the gain is less test code to maintain and read.
- Verdicts are candidates: mutants model small local breaks, and the browser, guardrails and architecture tiers were not in the run.

## Round 1 (2026-12-04, in the coordinator session)

- The owner challenged the 1,599 "outside the smallest set" keep verdicts: specs are mostly HTTP tests, and he could not see what mutation testing misses. A count showed that about 1,250 keep verdicts rested on a tier or tag rule or on a guess, not on a reading.
- A first-principles pass: run time is not the cost (4 s of 146 s summed); edit work is. An approximate count of test-function edits since 2026-10-01 put about 2,500 of about 2,850 on tests outside the smallest set. The only thing a dominated test can add is a check on something mutants never change (serde attributes, string literals, templates, data files, code whose mutants do not compile) or edge inputs.
- Matrix counts at `2c629fe0`: the 421 spec-scenario tests (all HTTP) catch 1,315 of 1,768 caught mutants. With them kept, only 129 other tests add a catch (117 unit, 7 storage, 3 boot, 2 HTTP); 1,275 non-spec tests add none. Only 66 spec tests catch something no other spec test catches; about 113 (greedy) catch all that the 421 catch.
- The owner added: a scenario can itself test nothing valid, and unit tests need not cover what spec tests cover.

## Answer (2026-12-04)

- Spec tests are the main layer. A unit or storage test stays only for what the spec tests miss: a mutant no spec test catches, or something mutants cannot see that no spec test checks (for example a stored format).
- Exception, kept by the owner: unit tests of a complex pure function whose edge inputs no spec scenario reaches (the property tests are the main case; ticket 24's 900-Message case is the example). Since there are few, `tests/STRATEGY.md` names each such function with its reason, instead of a general rule.
- Scenario validity is the owner's call, reviewed per spec file.
- Graduated: [28](./28-grilling-review-spec-scenarios.md) and [29](./29-task-apply-the-spec-first-test-rule.md). The 86 delete verdicts of [asset 20](../assets/20-redundant-tests.md) fold into 29.
