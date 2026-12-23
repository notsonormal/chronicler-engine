# Map: separate the decisions that the uncomplect audit found made twice

Labels: wayfinder:map
Status: open

## Destination

Each of the 29 findings of [the uncomplect audit](assets/REPORT.md) has a verdict, and the verdict is in place. A verdict is one of these: the move is done and fenced, the finding is accepted with a reason, it is rejected as a false finding, or another effort owns it. `python build.py` passes. Fresh agents that made no fix run the audit again and confirm the result ([ticket 14](issues/14-research-outside-check.md)).

## Notes

- **Charted 2026-11-28** (owner, two grilling rounds). Tickets 01 to 14. New tickets number from 15 (ticket 15 added 2026-12-16, ticket 16 to 20 on 2026-12-17, ticket 21 on 2026-12-18; next is 22).
- **Origin.** The `uncomplect` skill (`.agents/skills/uncomplect/SKILL.md`) audited the code at commit `e42069cf`, plus the uncommitted work in the model call path. The lead read the core. Four reviewers read one area each: [domain and config](assets/areas/domain-config.md), [storage](assets/areas/storage.md), [model calls](assets/areas/llm.md) and [HTTP](assets/areas/http.md). [The report](assets/REPORT.md) merges them into 29 findings, U1 to U29, in three groups. [The overlap check](assets/overlap.md) lists the open tickets in other efforts that touch each finding, and the earlier decisions that answer some of them.
- **Refresh** (2026-12-16). [The refresh](assets/refresh-2026-12-16.md) read each open finding again at HEAD (`d2813c07`) and gave the state of each overlapping ticket. Read it before you claim a ticket: the audit is from `e42069cf`.
- **Names.** A finding has an id `Uxx`. In text for the owner, give its name with its id, for example "the Connection read twice for one call (U4)". Use the terms of `CONTEXT.md`.
- **The tasks make things** (owner, round 1, Q1 Option B). Each task changes `src/`, `tests/`, `docs/specs/` or `docs/diataxis/` as its finding needs. If a fix is not local, the task stops and says so (root `AGENTS.md`: do not bolt on).
- **Scope** (owner, round 1, Q2 Option B). Group A (U1 to U10) and group B (U11 to U20) get one verdict for each finding. Group C (U21 to U29) gets one verdict for each batch: U22 and U23 go with the model call ticket, U25 has its own ticket, and U24, U27, U28 and U29 form one batch.
- **Ownership is not pinned yet** (owner, 2026-11-28). 23 findings also sit in open tickets of other efforts (invariant-audit, fable-audit, state-machines-next, weekly-retro-2026-11-04, and one-off issues in `work/issues/pending/`). This map does not decide now who owns each one. When a ticket of this map reaches a finding, it first reads the finding's rows in [the overlap check](assets/overlap.md). Then it takes the fix over, with a line in the other ticket, or it links the other ticket and stops. It always stops and asks when the other ticket holds an owner decision that is still open. Do not edit other maps before that point.
- **Earlier decisions** (owner, round 2, Q7 Option C). Six findings would reverse an earlier owner decision. Three of them go to [ticket 03](issues/03-grilling-reopen-three-earlier-decisions.md), because the audit shows that the reason for the decision does not hold today: U5, U7 and U26. The other three are out of scope (see below).
- **The uncommitted model-call work** (owner, round 1, Q5 Option B). 19 Rust files hold uncommitted changes (the single second-try loop, the reader refusals). The tickets that touch that code wait for [ticket 04](issues/04-task-the-uncommitted-model-call-work-lands.md).
- **Who decides** (owner, round 2, Q1 Option B). Three grilling tickets hold the owner's decisions: the small product choices (01), configuration inside one generation (02, answered through the Inbox), and the three earlier decisions (03). Every other ticket is a decide-and-do task.
- **When a task stops and asks** (owner, round 2, Q2 Option B). A task stops and asks the owner before each of these:
  - an "accept" verdict;
  - a change that the player sees, for example a new refusal or a boot that fails on data that exists today;
  - a change to stored data (a migration);
  - a change to a spec in `docs/specs/`.
- **The end of a task** (owner, round 2, Q3 Option A). All seven must be true:
  1. The finding is read again in the code and recorded as "holds" or "does not hold".
  2. A test tries to break the rule. It fails before the fix and passes after it. Where no seam exists, the task says so.
  3. `/verify-gate` runs when a function in `.agents/skills/verify-gate/coverage.toml` changed.
  4. `python build.py` passes.
  5. A `/code-review` runs on the change, and its findings are fixed.
  6. One commit for each task, after the owner approves it.
  7. The fence of the finding is in place, in this order of preference: a type or API, a guardrail row or an arch-lint rule, a written rule. Or the task says why none fits.
- **Order** (owner, round 2, Q5 Option A). The report's five stages: small fixes, the model call, the inputs of a generation, refusals and answers, the stored shape. A ticket with no blocker can run in a parallel session.
- **The outside check** (owner, round 1, Q4 Option C). The breaking test of each task (end item 2), and [ticket 14](issues/14-research-outside-check.md) at the end.
- **Skills:** `/uncomplect` for each verdict. `/grilling` and `/domain-modeling` for the grilling tickets. `/verify-gate` for a gate change. `/code-review` at the end of each task.

## Decisions so far

- [Give the stored Swipe state its own shape](issues/13-task-a-storage-shape-for-the-swipe-state.md) (U20) — moved on 2026-12-05 (owner) to [Characters and Personas in the dashboard](../character-and-persona-editor/map.md), which decides the stored shape before it builds an editor of Characters.
- [Read the busy state once for each screen load](issues/11-task-one-busy-read-for-each-screen-load.md) (U25) and the class and words of a failure answer (U10) — resolved on 2026-12-13 via [simplify ticket 14](../../_closed/simplify/issues/14-task-single-screen-busy-read-and-error-answers.md) (`be062578`).

- [Commit or drop the uncommitted model-call work](issues/04-task-the-uncommitted-model-call-work-lands.md) — committed on 2026-11-28 as `1fa05a1c` by long-term-memory-and-state ticket 20; nothing is left uncommitted.

- [Plan the history cut once](issues/09-task-plan-the-history-cut-once.md) (U15) — fixed elsewhere: issue 28 plans the cut once per Job (`c6de5ec8`).
- Three findings fixed by other efforts before they got a ticket here (checked 2026-12-16): the change numbers (U16, `92e4d77c`), the default scenario (U9, `f97e39a3`), and Role health and the log size (U5, `0d038a66`). Their notes are in tickets [01](issues/01-grilling-three-product-choices.md) and [03](issues/03-grilling-reopen-three-earlier-decisions.md).

- [Decide three product choices](issues/01-grilling-three-product-choices.md) — one line for every empty answer, "The language model gave an empty answer." (U6); U16 and U9 were already fixed elsewhere.

- [Decide which configuration one generation uses](issues/02-grilling-configuration-inside-one-generation.md) (U17) — each Step reads the newest configuration, as today: the owner's "load late" rule stands, so U17 is accepted. Ticket 08 keeps only the rule 8 part; ticket 05 keeps U4 as a cleanup.

- [Narrow the second try](issues/07-task-narrow-the-second-try.md) (U7) — not needed: the owner kept "any error gets one second try" (ticket 03, question 2); U7 is accepted.

- [Confirm or reopen three earlier decisions](issues/03-grilling-reopen-three-earlier-decisions.md) — U5 fixed elsewhere; U7 kept (any error gets one second try); U26 reopened: remove the `Backend` enum, because the in-memory adapter that justified it was deleted on 2026-10-21 ([ticket 15](issues/15-task-remove-the-backend-enum.md)).

- [Take the rules of the last Message from the Tail](issues/10-task-last-message-rules-from-the-tail.md) (U14) — merged as `8db07fc8`: the domain `Tail` decides every last-Message rule; the template reads flags only.

- [Remove the storage Backend enum](issues/15-task-remove-the-backend-enum.md) (U26) — merged as `8e6cbad4`: `Storage` holds the `DbPool`; test failure injection is a `cfg(testing)` field.

- [Settle the batch of small findings](issues/12-task-small-findings-batch.md) (U24, U27, U28, U29) — merged as `8941dd13`: `GenerationStatus` leaves the domain; one error-disclosure template and text-check options from `TextCheckMode::ALL`, with guardrails; one `Json<T>` decoder for stored JSON columns.

- [Give the story memory writer its own Step (rule 8)](issues/08-task-one-set-of-inputs-for-each-generation.md) (U28 rule 8) — merged as `240f0539`: each Job Step reaches one model Role, with a guardrail row.

- [One call plan for each model call](issues/05-task-one-call-plan-for-each-model-call.md) (U4, U23) — merged as `1c90fc58`: each call carries its Connection; a typed Role across the recorder and the port.

- [One home for the check-or-send rule](issues/18-task-one-home-for-the-check-or-send-rule.md) (U19) — merged as `ad31a09d`: `ActionCheck` decides, the handler acts; a `{{user}}` bug fixed; Scenarios 6.9 to 6.11.

- [Judge an empty answer once](issues/06-task-judge-an-empty-answer-once.md) (U6) — merged as `dd4aa597`: `NonEmptyText` before any reader; one line for both empty cases.
- [Close the rest of the storage seam](issues/19-task-the-rest-of-the-storage-seam.md) (U26, F5) — merged as `43deba97`: fixtures write through `Tx`; narrower connection helpers.
- [A failed read shows as a failure](issues/17-task-a-failed-read-shows-as-a-failure.md) (U8) — merged as `e48fd389`: Prompt Presets and New Game answer 500; Scenario 20.86.

- [Model workarounds behind one seam for each Connection](issues/16-task-model-workarounds-behind-one-connection-seam.md) (U22, R10) — merged as `f35ddd01`: `ProviderWithWorkarounds`; token estimate and parser forms stay; issue 102 for one answer format.

- [Name a token budget spent on reasoning](issues/20-task-name-a-budget-spent-on-reasoning.md) — merged as `b75f7a83`: the line explains and gives no order; inline-thinking detection dropped for ticket 21.

- [Remove the Gemma thinking workarounds](issues/21-task-remove-the-gemma-thinking-workarounds.md) — merged as `9ad8dbc8`: inline-thinking handling and shipped Gemma Connections gone (owner: no handling for untested cases).

- **Closed on 2026-12-23 (owner), from the retro of 2026-12-22.** Only in the Rust version, which the Go port replaces: [14](issues/14-research-outside-check.md). With 14 closed, the check by fresh agents that the Destination asks for does not happen, and no ticket of this map is open. Each ticket's Answer has the reason.

## Not yet specified

- On 2026-12-17 the owner settled the findings that had no ticket: U8, U19 and the rest of F5 became tickets 17, 18 and 19 here; U11 went to fable-audit ticket 02 and issue 84; U12 and U13 went to invariant-audit ticket 11. Nothing else is in the fog.

## Out of scope

- **The edit rules in the HTTP handlers (U11).** Handed off on 2026-12-17 (owner): change 2 of [fable-audit ticket 02](../fable-audit/issues/02-task-engine-fixes.md) and [issue 84](../../issues/pending/84-feature-validate-allowed-modes-and-mode-preset-slots.md) own it.
- **The rules of a Message left to the callers of `Tx` (U12), and the kind of a Message stored three times (U13).** Handed off on 2026-12-17 (owner): [invariant-audit ticket 11](../invariant-audit/issues/11-grilling-story-record-writes.md) (storage-01, storage-02, story-04) owns them, with its open story-write design decision.
- **A ban on clock reads in the domain (U1, the fence only).** The owner measured this ban and did not adopt it: [Confirm the recommendations](../../_closed/hex-comparison/issues/16-grilling-confirm-the-recommendations.md) (hex-comparison, C-31). The fix of U1 itself is still in scope.
- **The Quantifier fallback written twice (U18).** The `Low` reading that keeps the Characters present is the accepted path: [Keep the state when a state writer fails](../../_closed/prompt-flexibility/issues/23-keep-state-when-a-writer-fails.md), and D20 of [fable-audit's decisions](../fable-audit/decisions.md).
- **The three hook traits with one implementation each (U21).** The traits are a design preference: [Confirm the recommendations](../../_closed/hex-comparison/issues/16-grilling-confirm-the-recommendations.md) (hex-comparison, C-30).
