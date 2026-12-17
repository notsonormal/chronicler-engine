# Work stream: test quality

Goal: keep tests that catch real faults, and tools that show where tests are missing.

## Where the work lives

- Closed map: [Lean and fast integration and browser tests](../../_closed/test-suite-lean/map.md) (2026-12-13 to 2026-12-17; shared speed scope with [Build and test speed](build-and-test-speed.md)).
- Open map: [What Chronicler could take from AgNesse and Tear](../../wayfinder-maps/agnesse-and-tear/map.md) (Tear also touches [State charts and state machines](state-charts.md)).
- Closed maps: [Uncle Bob quality tools in build.py](../../_closed/unclebob-quality-tools/map.md) (closed 2026-12-12), [CRAP reporting and mutation-testing pilot](../../_closed/crap-mutation-pilot/map.md), [Test strategy execution](../../_closed/test-strategy-execution/map.md), [Assign leftover HTTP tests to specs](../../_closed/http-test-spec-mapping/map.md), and [Enforce the test-file-pairing guardrail](../../_closed/enforce-test-pairing/map.md).
- Related issues and docs: [20](../../issues/closed/20-drain-requires-migration-quarantine.md) (folded into `test-suite-lean`), `tests/STRATEGY.md`, and `python build.py mutants`.
- Reports: [Integration and browser test review, 2026-12-13](../reports/test-suite-review-2026-12-13.md), [Mutation testing](../reports/mutation-testing.md), [Oversight check, 2026-12-12](../reports/oversight-check-2026-12-12.md), and [Audits](../reports/audits.md).

## Key context

- **Spec tests remain the primary layer (2026-12-04, reaffirmed 2026-12-13):** `1 behaviour = 1 scenario = 1 test` stands (`validate_feature_spec.py`), with shared cross-route rules tested once in `screen.md` sweeps; unit or storage tests stay only for what spec tests miss.
- **Quality tools policy (2026-11-28 / 2026-11-29):** mutation testing (`cargo-mutants`) runs on demand and never gates a build; structural duplicate checks gate only new production clones, with no CRAP report.
