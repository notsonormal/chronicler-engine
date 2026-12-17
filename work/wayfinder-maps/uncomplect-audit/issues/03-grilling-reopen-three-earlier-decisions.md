# Confirm or reopen three earlier decisions that the audit questions

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

For each of these, does the earlier decision stand, or does the owner reopen it?

1. **Role health and the 50-row log (U5).** The owner decided on 2026-10-31 that the LLM log stays a debug record of 50 rows. New evidence: role health (`application/games/view_query.rs:249`) reads those 50 rows for all Roles together. A Role that runs rarely (Trigger, Story memory) loses its newest attempt after 50 later calls, and then reads "no calls". The comment in `role_health` says the opposite.
2. **The second try (U7).** [Retry frame and refusal cause](../../../_closed/long-term-memory-and-state/issues/20-retry-frame-and-refusal-cause.md) decided one more try "when the call fails or its reader refuses". New evidence: `complete_read_tried_twice` (`application/llm_recorder.rs:76`) also tries again after a failed record write of a good answer, a configuration error, an HTTP 4xx answer and `AnswerTooLong`. Is a narrower rule a reopening, or only a reading of the old one?
3. **The backend enum (U26).** [The storage seam of the rebuild](../../../_closed/platform-choice/issues/11-decide-storage-seam-of-rebuild.md) decided to keep the `Backend` enum, with a SQLite arm and an in-memory arm. New evidence: no in-memory backend exists. `Backend` has one variant and 41 one-arm matches, and test failure injection is a second variant around it.

## Context

- Findings in full: U5 in [the report](../assets/REPORT.md), U7 in [the model call report](../assets/areas/llm.md) (F3), U26 in [the storage report](../assets/areas/storage.md) (F5).
- U5 also sits in state-machines-next ticket 06 (questions 6, 11 and 12 of B10).
- The answer graduates one task for each decision that is reopened. A reopened U7 unblocks [ticket 07](07-task-narrow-the-second-try.md).

## Comments

- 2026-12-12 (coordinator, charting [the turn-flow map](../../turn-flow/map.md)): question 1 (U5, a rare Role ages out of the LLM log, now 1,000 rows) is also question 8 of [Decide the boundary between Role health and failure feedback](../../turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md), which decides the boundary between Role health and failure feedback. Answer it once and link the answer from the other ticket.
- 2026-12-13 (coordinator, [turn-flow ticket 03](../../turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md) resolved): the owner answered question 1 (U5) there, as its question 8. The earlier decision of a debug log stands (now 1,000 rows, global), and the prune in `save_llm_message` protects each Role's newest row (`AND id NOT IN (SELECT MAX(id) FROM llm_messages GROUP BY agent_name)`), with no migration. [Turn-flow ticket 09](../../turn-flow/issues/09-task-dismissible-banner-settings-role-rows-and-health-guards.md) builds it. Questions 2 (U7) and 3 (U26) stay open here; status unchanged.
- 2026-12-16 (coordinator, refresh at HEAD): U5 does not hold at HEAD (`c33a416a`, `0d038a66`). U7 and U26 still hold as described. Only questions 2 and 3 remain.
- 2026-12-16 (owner, in chat): question 2 (U7) — the earlier decision stands. Any error of an Agent call gets the second try, as today (option A). The cost (a wasted paid call and a longer wait after a save failure, a refused key, no credit, a configuration error or a too-long answer) is accepted because those cases are rare and the rule stays the simplest. U7 is accepted; [ticket 07](07-task-narrow-the-second-try.md) is not needed. Question 3 (U26) stays open.

## Answer

Resolved on 2026-12-16 (owner, in chat).

1. **U5**: no decision needed. Fixed elsewhere: Role health reads each Role's newest row, and the log keeps it (`c33a416a`, `0d038a66`; answered as question 8 of turn-flow ticket 03).
2. **U7**: the earlier decision stands. Any error of an Agent call gets one second try (option A). U7 is accepted; [ticket 07](07-task-narrow-the-second-try.md) is closed without a change.
3. **U26**: reopened. The reason of R1 in [The storage seam of the rebuild](../../../_closed/platform-choice/issues/11-decide-storage-seam-of-rebuild.md) (2026-10-16: "the in-memory backend is the second adapter") ended on 2026-10-21, when `19d1968e` (ticket 29) deleted the in-memory adapter. The owner chose option B: remove the `Backend` enum; `Storage` holds the `DbPool` directly, and the test failure injection becomes an optional field, not a second variant. Graduates [ticket 15](15-task-remove-the-backend-enum.md).
