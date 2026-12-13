# Map: The turn flow

Labels: wayfinder:map
Status: open

## Destination

Build-included. One coherent player-turn lifecycle (Send → in-flight pending row and single-Job Stop → atomic Action+Narration save → early Send release across post-narration work → clean failure/Stop recovery and Rewrite seam) and a clean separation between per-turn failure notices and engine-wide Settings Role health—all built in code, backed by updated `docs/specs/` and `docs/diataxis/reference/`, passing browser tests and `/verify-gate`.

## Notes

- **Charted 2026-12-12** from [A failed turn gives the Action back to the Action input](../../issues/closed/58-feature-a-failed-turn-gives-the-action-back.md) and [The failure banner cannot be dismissed, and the Settings role rows repeat its story wording](../../issues/closed/57-bug-role-health-failures-stick-and-settings-uses-story-words.md), and the sweep of overlapping pending issues and maps. Ten one-off issues closed into this map: 02, 11, 15, 17, 18, 39, 50, 57, 58 and 66. Each ticket links the issues it took over.
- **Build included** (overrides the default wayfinder "plan, don't do"): decisions graduate into build tickets on this map, each verified with `python build.py` and `/verify-gate` where covered functions change (`src/application/generation/gate.rs`, `src/application/pipeline/job.rs`, `src/application/autoplay/driver.rs`, and the others that the `verify-gate` skill names).
- **Do not block future streaming (owner, 2026-12-12):** keep the in-flight pending row in memory and replaced whole when the committed Message lands, so streaming ([Stream the Narration to the screen](../../issues/pending/30-feature-stream-the-narration-to-the-screen.md)) can plug in later without changing the turn flow or the gate.
- **Boundaries with sibling maps:**
  - [The next state machines](../../_closed/state-machines-next/map.md) resolved its ticket [Decide the product behaviour, and review the dispositions that cost work](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md) and closed (2026-12-12). Its turn, gate, action-area and Role health work items graduated into this map: the client-state items (G1, G4, G8, G11, G15 and the `dashboard.md` update) into [Harden the action-area state and the failure-line writes](issues/04-task-harden-action-area-state-and-failure-writes.md), the gate races (B1, B12, G5) into [Extend `verify-gate` with the status read, the preset check and the draft Game](issues/05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md), N1 into ticket 02, and Q11 and Q12 into ticket 03. Its other work went to the one-off issues 83 to 86. Its verification strategy holds here: a race that shares gate state extends `verify-gate`; browser state gets targeted Playwright scenarios of the stub tier, with no `verify-screen` TLA+ model and no random-sequence harness.
  - [Dashboard design](../dashboard-design/map.md) keeps the visual direction, `DESIGN.md` and screenshot prototyping. This map owns the behavioural rules for the pending row, single-Job Stop and empty Send.
  - [Rewrite a Message](../rewrite/map.md) keeps its claimed ticket [Build Drafts and the use of a Draft](../rewrite/issues/02-task-build-drafts-and-the-use-of-a-draft.md) (last-Message Rewrite). This map coordinates only the unsent-Action seam.
  - [Invariant audit](../invariant-audit/map.md), [Fable audit](../fable-audit/map.md), [Uncomplect audit](../uncomplect-audit/map.md) and [Simplify](../simplify/map.md) keep their unrelated tickets. Their overlapping gate, failure-wording and Role health items coordinate with this map.
- **Skills & docs:** `/grilling`, `/domain-modeling`, `/verify-gate`, `/codebase-design`, `/simple-after-plan`; `VISION.md`, `CONTEXT.md`, `docs/diataxis/reference/game_flow.md`, `docs/diataxis/reference/frontend/dashboard.md`, `docs/specs/failure_display.md`.

## Decisions so far

- [Research the generation facts and the cost of an early Send](issues/01-research-generation-facts-and-early-send-cost.md) resolved: the facts, the fresh timings and the options for the pending row, the single-Job Stop, an early Send and the pending Input row are in [its asset](assets/01-generation-facts.md), ready for [Decide the turn lifecycle: atomic save, Stop and early Send](issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md).

## Not yet specified

- **Build tickets for the turn itself:** atomic turn save, early Send release, single-Job Stop, the panic failure line, and the `/verify-gate` update. They graduate after [Research the generation facts and the cost of an early Send](issues/01-research-generation-facts-and-early-send-cost.md) and [Decide the turn lifecycle: atomic save, Stop and early Send](issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md).
- **Build tickets for the client action area:** the pending row and the empty-Send label. They graduate after ticket 02. The `sendPending` count, `data-draft-game` and the other client-state fixes are in [Harden the action-area state and the failure-line writes](issues/04-task-harden-action-area-state-and-failure-writes.md).
- **Build tickets for Role health and failure feedback:** dismissible banner and turn notices, Settings row wording, the Game and the call kind of `llm_messages`, the record of an empty Narration, the health of a stopped call, and unified failure causes and remedies. They graduate after [Decide the boundary between Role health and failure feedback](issues/03-grilling-role-health-and-failure-feedback-boundary.md).
- **Retry and Rewrite consolidation** across [Build Drafts and the use of a Draft](../rewrite/issues/02-task-build-drafts-and-the-use-of-a-draft.md), [Allow Retry from any opening Swipe in the dashboard swipe controls](../../issues/pending/82-feature-retry-from-any-opening-swipe-in-dashboard.md) and [The notice for a cut Narration, and the Retry of the opening Narration](../fable-audit/issues/03-task-story-entries.md) (D9), once ticket 02 settles the unsent-Action seam.

## Out of scope

- **Narration streaming** ([Stream the Narration to the screen](../../issues/pending/30-feature-stream-the-narration-to-the-screen.md)): stays its own pending issue, guarded only by the pending-row rule in Notes.
- **Visual design, typography, colour and layout** ([Dashboard design](../dashboard-design/map.md)).
- **Unrelated implicit state machines** (`E1` migrations, `D4` Allowed Modes, `D3` mode presets, `D2` text check, `B4` encounters): stay in [The next state machines](../../_closed/state-machines-next/map.md).
- **Last-Message Rewrite implementation** ([Build Drafts and the use of a Draft](../rewrite/issues/02-task-build-drafts-and-the-use-of-a-draft.md)): already claimed there.
- **Per-tab Games** ([Open two Games in two browser tabs](../../issues/pending/01-per-tab-games.md)) and **the `autoplay_runs` history table** ([Keep a history of Autoplay runs](../../issues/pending/03-autoplay-runs-history-table.md)): remain separate pending issues.
