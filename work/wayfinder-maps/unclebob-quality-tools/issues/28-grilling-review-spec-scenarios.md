# Grilling: which spec scenarios test behaviour that matters?

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

For each spec file under `docs/specs/`, which scenarios state behaviour the owner cares about, and which go or merge? Should the spec-tag rule of `scripts/validate_feature_spec.py` change with it (for example, one test may carry several scenario tags)?

## Context

- Decided in [ticket 25](./25-grilling-act-on-redundant-tests.md): spec tests are the main test layer, so a scenario that tests nothing valid costs the most.
- Matrix at `2c629fe0` (`matrix.json`, see [ticket 20](./20-research-redundant-tests.md)): 66 of 421 spec tests catch a mutant no other spec test catches; about 300 add no catch beyond other scenarios. Review those first, one spec file per round. A redundant scenario is not proof of an invalid one: only the owner judges validity.

## Answer (2026-12-04): out of scope

- The owner rejected the grilling: he cannot judge from reading tests whether a scenario "matters". The coordinator's first replacement (an agent checks each scenario for a source sentence in `docs/specs/`) was circular, the owner pointed out: every HTTP scenario outside `requires_migration/` was written together with its spec item.
- Two questions were inside this ticket. (1) Is the test a good test of its spec item: does it check a result the player can see, is it distinct from other scenarios, does it check what it claims? An agent can judge that; it moved to [ticket 29](./29-task-apply-the-spec-first-test-rule.md). (2) Is the spec item a promise worth making? That is a product question about `docs/specs/`, beyond this map's destination; it would start from what the owner wants the game to do (for example `/vision`), not from the tests.
