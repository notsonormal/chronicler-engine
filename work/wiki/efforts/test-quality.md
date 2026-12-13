# Effort: test quality

Goal: tests that catch real faults, and tools that show where tests are missing.

## Where the work lives

- [Uncle Bob quality tools in build.py](../../_closed/unclebob-quality-tools/map.md): the open map (superseded on 2026-12-12: closed and moved to `work/_closed/`). It evaluates CRAP, mutation testing and structural duplicates, and builds the tools that earn a place.
- [CRAP reporting and mutation-testing pilot](../../_closed/crap-mutation-pilot/map.md): closed on 2026-10-25, not built. Its mutation ticket moved to the Uncle Bob map.
- [Test strategy execution](../../_closed/test-strategy-execution/map.md) and [Assign leftover HTTP tests to specs](../../_closed/http-test-spec-mapping/map.md): closed on 2026-10-25. [Issue 20](../../issues/pending/20-drain-requires-migration-quarantine.md) holds what remains.
- [Enforce the test-file-pairing guardrail](../../_closed/enforce-test-pairing/map.md): closed.
- [What Chronicler could take from AgNesse and Tear](../../wayfinder-maps/agnesse-and-tear/map.md): opened on 2026-12-11 at the owner's request. Research on AgNesse (agent-written acceptance tests, a FitNesse fork) and Tear (deterministic model-based and property tests for concurrency bugs). Tear also touches the [state charts](state-charts.md) effort.
- `tests/STRATEGY.md`: the test rules. `python build.py mutants`: the mutation command. [Mutation testing](../mutation-testing.md) holds its history and runs.

## Turning points

- 2026-11-28: no structural duplicate tool and no CRAP report. The jscpd summary was fixed instead, with a gate on new production clones (tickets [04](../../_closed/unclebob-quality-tools/issues/04-grilling-duplicate-report-value.md) and [05](../../_closed/unclebob-quality-tools/issues/05-grilling-crap-report-value.md)).
- 2026-11-29: mutation testing runs on demand and is never a gate ([ticket 06](../../_closed/unclebob-quality-tools/issues/06-grilling-mutation-testing-value.md)).
- 2026-12-04: spec tests are the main layer. A unit or storage test stays only for what spec tests miss ([ticket 25](../../_closed/unclebob-quality-tools/issues/25-grilling-act-on-redundant-tests.md)). On 2026-12-05, 919 non-spec tests were deleted under that rule ([ticket 29](../../_closed/unclebob-quality-tools/issues/29-task-apply-the-spec-first-test-rule.md)).
- 2026-12-12: the owner closed [Uncle Bob quality tools in build.py](../../_closed/unclebob-quality-tools/map.md) and moved it to `work/_closed/`, archiving its remaining open ticket ([ticket 12](../../_closed/unclebob-quality-tools/issues/12-grilling-migration-model.md)) with it.
