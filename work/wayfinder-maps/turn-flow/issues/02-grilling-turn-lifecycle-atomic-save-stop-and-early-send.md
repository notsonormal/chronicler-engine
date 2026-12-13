# Decide the turn lifecycle: atomic save, Stop and early Send

Type: grilling (HITL)
Status: open
Blocked by: 01

## Question

What is the one lifecycle of a player turn, from Send to the saved Narration, and what does the player get back when it fails or is stopped?

1. **Atomic save and the Action given back** ([A failed turn gives the Action back to the Action input](../../../issues/closed/58-feature-a-failed-turn-gives-the-action-back.md)). Does a turn save the Action only together with its Narration? On failure or Stop, does the Action text go back into the Action input, and what if the input already holds new text?
2. **Single-Job Stop.** Does a single Job get a Stop on the screen, what does the status say after it (`StopLeavesIdle`, Scenario 39.17 of `docs/specs/dashboard.md`), and what does a stopped Narration leave (fable-audit D8 b, a Narration that a hard stop lost)?
3. **The panic failure line.** What the player sees after a Job panics, and whether it names the lost Action (rule 5 of [Decide the small product rules](../../invariant-audit/issues/03-grilling-small-product-rules.md), built by [Write a failure line when a Job panics](../../invariant-audit/issues/10-task-failure-line-after-a-panic.md)). Rule 1 of the same ticket (a config change during a plain Job) is a gate rule too; decide whether it moves here.
4. **Early Send release** ([Release Send when the Narration is saved](../../../issues/closed/39-question-release-send-when-the-narration-is-saved.md)). Keep the Game busy until the Quantifier, the Options and the story memory end, or free Send earlier. If earlier: what a Send during that span waits for, and what happens to the Options of the turn on screen.
5. **`/impersonate` and Autoplay.** A failure after `/impersonate` (the model wrote the Action), and a failure in an Autoplay run (no input to fill: does the run stop and store nothing for that Cycle?).
6. **Empty Send.** Does an empty Send ("continue") need a visible label (Game tab review, P2-5)?
7. **The unsent-Action Rewrite seam.** Where does the rewrite of a typed Action live once Retry no longer offers it: next to [Build Drafts and the use of a Draft](../../rewrite/issues/02-task-build-drafts-and-the-use-of-a-draft.md), or as its own action, and what becomes of `POST /swipe/new` (`docs/specs/swipe_new.md` Scenario 22.2)? Its name goes through `/domain-modeling`, with the `CONTEXT.md` entry for Retry.
8. **Failure cause and remedy wording.** One rule for a failure line that names its cause and a remedy, within the two-line, 240 px budget. It covers change 12 of [Engine fixes, second group](../../fable-audit/issues/06-task-engine-fixes-second-group.md) (C12: missing key, 401/403, 402, 429), the keyless first run of [Fix keyless first-run UX, README defaults, and Test Realm seed](../../simplify/issues/07-task-fix-keyless-first-run-ux-and-seed-defaults.md), and [The overflow guard asks for a one-token answer](../../../issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md).

## Context

- Read [Research the generation facts and the cost of an early Send](01-research-generation-facts-and-early-send-cost.md) first: it gives the options and their cost.
- Coordinate with [Decide the product behaviour, and review the dispositions that cost work](../../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md): B1 (the two-step status read), B2/N1 (the dock record), B12 (the config check outside the hold), G1 (the `sendPending` flag) and G5 (the action area). Its answers on those machines are inputs here; the work they graduate comes to this map.
- [Decide how a generation shows on the Game tab](../../dashboard-design/issues/06-show-a-generation.md) prototypes the look. This ticket decides the behaviour: the pending row, single-Job Stop and empty Send.
- Every answer that changes the gate runs `/verify-gate`. Every answer that changes what a player sees needs a scenario in `docs/specs/` (`failure_display.md`, `swipe_new.md`, `dashboard.md`, `autoplay.md`) and goes into the build ticket.
- Keep the pending-row rule of the map Notes: streaming must plug in later without a change of the turn flow.
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

Done when each question has an owner answer under `## Answer`, and the build tickets it graduates are on this map.
