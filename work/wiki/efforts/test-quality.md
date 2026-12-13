# Effort: test quality

Goal: tests that catch real faults, and tools that show where tests are missing.

## Where the work lives

- [Uncle Bob quality tools in build.py](../../_closed/unclebob-quality-tools/map.md): the open map (superseded on 2026-12-12: closed and moved to `work/_closed/`). It evaluates CRAP, mutation testing and structural duplicates, and builds the tools that earn a place.
- [CRAP reporting and mutation-testing pilot](../../_closed/crap-mutation-pilot/map.md): closed on 2026-10-25, not built. Its mutation ticket moved to the Uncle Bob map.
- [Test strategy execution](../../_closed/test-strategy-execution/map.md) and [Assign leftover HTTP tests to specs](../../_closed/http-test-spec-mapping/map.md): closed on 2026-10-25. [Issue 20](../../issues/closed/20-drain-requires-migration-quarantine.md) held what remained and was folded into [Lean and fast integration and browser tests](../../wayfinder-maps/test-suite-lean/map.md) on 2026-12-13.
- [Enforce the test-file-pairing guardrail](../../_closed/enforce-test-pairing/map.md): closed.
- [Lean and fast integration and browser tests](../../wayfinder-maps/test-suite-lean/map.md): build-included map charted on 2026-12-13 from the [2026-12-13 test review](../test-suite-review-2026-12-13.md). Covers revising the spec-to-test contract, browser harness speed, pruning `tests/browser/` and `tests/http/`, draining `requires_migration/` (issue 20), removing `SettingsTestGuard` (issue 49), and `build.py` single-tier compile / `clippy` slot fixes.
- [What Chronicler could take from AgNesse and Tear](../../wayfinder-maps/agnesse-and-tear/map.md): opened on 2026-12-11 at the owner's request. Research on AgNesse (agent-written acceptance tests, a FitNesse fork) and Tear (deterministic model-based and property tests for concurrency bugs). Tear also touches the [state charts](state-charts.md) effort.
- `tests/STRATEGY.md`: the test rules. `python build.py mutants`: the mutation command. [Mutation testing](../mutation-testing.md) holds its history and runs.

## Turning points

- 2026-11-28: no structural duplicate tool and no CRAP report. The jscpd summary was fixed instead, with a gate on new production clones (tickets [04](../../_closed/unclebob-quality-tools/issues/04-grilling-duplicate-report-value.md) and [05](../../_closed/unclebob-quality-tools/issues/05-grilling-crap-report-value.md)).
- 2026-11-29: mutation testing runs on demand and is never a gate ([ticket 06](../../_closed/unclebob-quality-tools/issues/06-grilling-mutation-testing-value.md)).
- 2026-12-04: spec tests are the main layer. A unit or storage test stays only for what spec tests miss ([ticket 25](../../_closed/unclebob-quality-tools/issues/25-grilling-act-on-redundant-tests.md)). On 2026-12-05, 919 non-spec tests were deleted under that rule ([ticket 29](../../_closed/unclebob-quality-tools/issues/29-task-apply-the-spec-first-test-rule.md)).
- 2026-12-12: the owner closed [Uncle Bob quality tools in build.py](../../_closed/unclebob-quality-tools/map.md) and moved it to `work/_closed/`, archiving its remaining open ticket ([ticket 12](../../_closed/unclebob-quality-tools/issues/12-grilling-migration-model.md)) with it.
- 2026-12-13: [Integration and browser test review](../test-suite-review-2026-12-13.md) at `chronicler-engine@1ba2812b` found 720 pinned spec scenarios (97.4 % 1:1 with tests), 71,577 LOC of test Rust (2.80× production `src/`), 7–9 misplaced Tier-3 browser tests, ~35–50 redundant Tier-2 checks, ~125–150 cuttable/mergeable HTTP tests (including 66 quarantined in `requires_migration/`), and a duplicate `Scenario 20.74` in `docs/specs/games.md`. The owner reaffirmed on 2026-12-13 that **spec tests stay the main layer** and **1 behaviour = 1 scenario = 1 test** stands (no swing back to Rust unit tests and no many-to-one tags): because `integration` runs in 21–30 s uncontended, effort goes to cross-route rules (testing shared status/refusal handling once), draining `requires_migration/`, and cutting **browser** runtime (200+ s) and `build.py` / `py-tests` overhead.
