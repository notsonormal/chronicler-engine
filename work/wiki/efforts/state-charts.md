# Effort: state charts and state machines

Goal: the stateful parts of the engine (the gate, the Job, the Autoplay run, and the other implicit state machines) are correct, and checked TLA+ models and generated diagrams describe them in place of prose.

## Where the work lives, in order

- [Turn state model](../../_closed/turn-state-model/map.md), closed 2026-10-14. It wrote the target design of the game-state lifecycle, and handed the build to the closed [platform choice](../../_closed/platform-choice/map.md) map. Platform choice ruled that an explicit state machine adds detection, not prevention.
- [The role of TLA+ models in this repo](../../_closed/statechart-models/map.md), closed. It built the `verify-gate` skill (`.agents/skills/verify-gate/`): a TLA+ model of the gate, the busy registry, the Job, the Autoplay run and the active pointer. It generated the gate diagrams into `docs/diataxis/reference/diagrams/`, and rewrote `docs/diataxis/reference/game_flow.md` around them. Its [trial log](../../_closed/statechart-models/assets/trial-log.md) gets a row on each maintain pass.
- [The next state machines](../../_closed/state-machines-next/map.md), closed 2026-12-12. It took over the other areas of the code: a catalogue of 53 implicit state machines, each to get a disposition (leave it, explicit in the code, model-based test, TLA+ model, or diagram). Its defects became one-off issues in `work/issues/`.
- [Invariant audit](../../wayfinder-maps/invariant-audit/map.md), open. It owns the gate findings among its 53 invariants. A gate change there runs a `verify-gate` maintain pass.

## Where it stood on 2026-12-05

- `verify-gate` had three trial log rows: 2026-11-05 (first run), 2026-11-08 (the active pointer fix) and 2026-12-05 (invariant-audit ticket 05, committed as `bad465e2`).
- The next state machines: tickets 01 to 04 were resolved. Ticket 05 (the dashboard) had been done on 2026-11-09 but still read `claimed`; on 2026-12-05 it was marked resolved. Ticket 06, the owner's grilling on the behaviour questions and the dispositions that cost work, was open and was the next step. The TLA+ extension of `verify-gate` for two races (B1, B12) waits for it.
- Of the 11 defect issues the next state machines filed, 4 were closed (07, 12, 13, 14) and 7 pending (05, 06, 09, 10, 11, 15, 16).
- Invariant audit: the gate ticket 05 was resolved. Tickets 08 (the create and delete races) and 13 (the gate locks group) were open.

## Updates after 2026-12-05

- **2026-12-12 (verified at `9eac382e`).** The 50-row retention half of `B10` (Role health) had been superseded by issue 80 (`c33a416a`: retention raised to 1,000 rows and per-Role lookup `newest_llm_message_of_role`), while `B10/Q11` (empty Narration saved as a healthy call) and `B10/Q12` (failed log save only warns) remained open. `B1` (two-step status read), `B12` (`check_presets` outside the hold) and `G1`/`G5` remained open waiting on ticket `06`.
- **2026-12-12 (consolidation into `turn-flow`).** The owner charted [The turn flow](../../wayfinder-maps/turn-flow/map.md) (see [Turn flow](turn-flow.md)) as a build-included map for the turn lifecycle, action area and Role health, rather than expanding `state-machines-next`.
- **2026-12-12 (`state-machines-next` closed).** Through `/lplan` and a first-principles review on [ticket 06](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md), the owner settled all open behaviour questions and dropped writer-count thresholds, `verify-screen`, and the 14-machine Playwright sequence harness. Verification now matches failure class: `verify-gate` (TLA+) for gate concurrency races (`B1`, `B12`, `G5`), fast Rust `proptest` for pure server logic (`B2`, `B4`), and explicit structural fixes (`G1` pure reducer, `G4` XHR hold) plus targeted Playwright stub scenarios for the browser. Unrelated server items went to pending issues [83](../../issues/pending/83-chore-enforce-text-check-settings-and-fix-seed-default.md), [84](../../issues/pending/84-feature-validate-allowed-modes-and-mode-preset-slots.md), [85](../../issues/pending/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md) and [86](../../issues/pending/86-feature-server-state-proptests-and-return-to-added-rooms.md); turn/gate/browser work graduated into `turn-flow` tickets `04` and `05`, and `state-machines-next` moved to `work/_closed/`.

