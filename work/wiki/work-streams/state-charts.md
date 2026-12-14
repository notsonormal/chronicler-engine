# Work stream: state charts and state machines

Goal: keep the stateful parts of the engine (the gate, the Job, the Autoplay run, and the other implicit state machines) correct, using checked TLA+ models and generated diagrams where concurrency races live.

## Where the work lives

- [Turn state model](../../_closed/turn-state-model/map.md) (closed 2026-10-14; handed build to closed [platform choice](../../_closed/platform-choice/map.md), which ruled that an explicit state machine adds detection, not prevention).
- [The role of TLA+ models in this repo](../../_closed/statechart-models/map.md) (closed; built `.agents/skills/verify-gate/`, generated diagrams in `docs/diataxis/reference/diagrams/`, rewrote `docs/diataxis/reference/game_flow.md`; [trial log](../../_closed/statechart-models/assets/trial-log.md)).
- [The next state machines](../../_closed/state-machines-next/map.md) (closed 2026-12-12; catalogued 53 implicit state machines and handed turn/gate/browser work to [The turn flow](../../wayfinder-maps/turn-flow/map.md) — see [Turn flow and failure feedback](turn-flow.md) — plus one-off issues [83](../../issues/closed/83-chore-enforce-text-check-settings-and-fix-seed-default.md), [84](../../issues/pending/84-feature-validate-allowed-modes-and-mode-preset-slots.md), [85](../../issues/closed/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md), and [86](../../issues/pending/86-feature-server-state-proptests-and-return-to-added-rooms.md)).
- [Invariant audit](../../wayfinder-maps/invariant-audit/map.md) (open; owns gate findings among its 53 invariants; gate changes run a `verify-gate` maintain pass).
- Related stream and reports: [What Chronicler could take from AgNesse and Tear](../../wayfinder-maps/agnesse-and-tear/map.md) (Tear model-based testing) and [Audits](../reports/audits.md).

## Key context

- **Verification split by failure class (owner, 2026-12-12, [ticket 06](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md)):** use `verify-gate` (TLA+) for gate concurrency races, fast Rust `proptest` for pure server logic, and structural fixes plus targeted Playwright stub scenarios for the browser (writer-count thresholds, `verify-screen`, and the 14-machine Playwright sequence harness were dropped).
