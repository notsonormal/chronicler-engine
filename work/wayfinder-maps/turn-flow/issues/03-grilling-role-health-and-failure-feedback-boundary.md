# Decide the boundary between Role health and failure feedback

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Where does a per-turn failure notice of a Game end, and where does the engine-wide Role health of the Settings tab begin? What does each say, and how does each clear?

1. **The banner** ([The failure banner cannot be dismissed, and the Settings role rows repeat its story wording](../../../issues/closed/57-bug-role-health-failures-stick-and-settings-uses-story-words.md)). Can the player dismiss it, and how long does a dismiss last: until a newer failed call (a watermark on the id of the newest failure), or until a load? Is it a filter of Role health, or a turn notice of the Game? Does `#failure-banner-unreachable` keep its live behaviour?
2. **Silent Quantifier failures.** How an unusable Quantifier answer shows on the Game tab (fable-audit D20, change 15 of [Engine fixes, second group](../../fable-audit/issues/06-task-engine-fixes-second-group.md)), when the call itself has no error.
3. **The Settings role rows.** Their words for a failed call (Connection, model, time, raw error behind Details, no story effect), and whether a row needs a `connection_id` (a migration).
4. **Clearing Degraded.** Can a row be cleared or acknowledged, given that a connection test records nothing and never moves Role health (Scenario 20.19 of `docs/specs/settings.md`)?
5. **Stopped calls** ([Give the Narrator's role health a right answer after a Stop](../../../issues/closed/02-narrator-role-health-after-a-stop.md)). Does the answer of a call that a Stop did not cancel count for Role health?
6. **The Game and the call kind of an LLM message** ([LLM messages know their Game](../../../issues/closed/66-feature-llm-messages-know-their-game.md)). Does the LLM Messages tab filter by Game, and does a row record the call kind (Narration, Impersonate, Options, Quantifier, story memory)?
7. **An empty Narration** saved as a Healthy call (state-machines-next B10/Q11, [Judge an empty answer once, before the record](../../uncomplect-audit/issues/06-task-judge-an-empty-answer-once.md)).
8. **A rare Role ages out** of the 1,000-row window and reads "No calls yet" (U5 of [Confirm or reopen three earlier decisions that the audit questions](../../uncomplect-audit/issues/03-grilling-reopen-three-earlier-decisions.md), state-machines-next B10/Q6).
9. **A failed call whose record does not save** only warns, so Role health never sees it (state-machines-next B10/Q12).

## Context

- Today (known, at `055aeb3c`): `failure_banner_html` and `role_health_cell` in `src/adapters/driving/http/builders/headers.rs` share `role_failure_sentence`. Role health is the newest LLM message of each Role (`GameViewQuery::role_health`). Specs: `docs/specs/failure_display.md` Scenarios 38.1 and 38.6; the "Role health" section of `docs/diataxis/reference/frontend/dashboard.md`.
- [Link each LLM message to its Game and keep 1,000](../../../issues/closed/80-feature-link-each-llm-message-to-its-game-and-keep-1000.md) already records the Game of each LLM message and keeps 1,000 rows.
- The B10 row of [the server Game state dispositions](../../../_closed/state-machines-next/assets/03-dispositions.md) holds Q6, Q11 and Q12 with their sources. Coordinate with [Decide the product behaviour, and review the dispositions that cost work](../../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md): if it answers them first, take its answers.
- The failure wording of the turn (cause and remedy) is decided in [Decide the turn lifecycle: atomic save, Stop and early Send](02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md). This ticket decides where each notice lives and how it clears.
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

Done when each question has an owner answer under `## Answer`, and the build tickets it graduates are on this map.
