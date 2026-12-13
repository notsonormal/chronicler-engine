# Keep each story memory writer call inside its limit when one Message is long

Type: task (AFK, decide and do)
Status: open
Blocked by: 04

## Question

Make the doc comment of `LeavingMessages::writer_calls` true, or change it to the rule the code keeps. Then pin the rule with a test.

The doc comment (`src/domain/model/history_cut.rs:104-107`, at `8e1f2c77`) promises two things: the calls of one cut hold at most one history space, "so no call passes the window", and each call holds at most `call_limit` tokens "and at least one Message". `leading_within` (`history_cut.rs:139-148`) keeps the second half with `past.max(1)`. So one Message above the limit goes into a call alone, and the call passes the limit. The same happens with the history space (known).

- The call limit is `MEMORY_WRITER_CALL_TOKENS` = 4,000 tokens (`src/application/prompting/token_budget.rs:95`). At the estimate of 4 characters per token (`token_budget.rs:91`), that is about 16,000 characters.
- A Narration is bounded by the answer limit of its preset. A typed Player Input has no bound today.
- If one Message is larger than the window of the writer model, its call fails. `run_writer_calls` (`src/application/pipeline/job.rs:358`) ends the run at a failed call, and the next cut starts at the same uncovered Message. So the story memory would stop at that Message for good (inferred, not run).

The owner decided on 2026-11-29 that the engine refuses a typed Player Input above about 16,000 characters. That limit is in [ticket 04](04-task-size-limits-of-agent-calls.md), and this ticket waits for it. With it, only a Narration above the call limit can still break the rule. The candidate fixes:

1. Keep the lone long Message, and change the doc comment to say so. Add a test of the lone Message.
2. Tie the bounds: refuse a preset answer limit above the writer call limit, so no stored Message can pass it.
3. Make a failed writer call on a lone Message skip that Message, so the story memory does not stop. This leaves a gap in the memory entries, and `docs/specs/story_memory.md` says that the entries cover their Messages with no gap. If this is the choice, stop and ask the owner.

## Context

- Found by the ambition audit of 2026-11-28 as C6 (the call limit) and C8 (the history space). [The audit summary](../../../issues/assets/ambition-audit-2026-11-28/README.md), and `04-invariants/report.md` next to it, rows C6 and C8.
- Tests that fail today: `test_audit_c6_one_message_above_the_call_limit_goes_alone`, `test_audit_c8_one_message_above_the_space_leaves_in_one_cut` and the two properties `prop_audit_c6_a_writer_call_holds_at_most_the_call_limit` and `prop_audit_c8_the_calls_hold_at_most_one_space`, in `04-invariants/checks.patch` (in `src/domain/model/invariants_audit_tests.rs`). When every Message fits, the rule holds: 20,000 proptest cases, and a bounded Kani proof (C6r, C8r). So `past.max(1)` is the only cause. Place the tests under "The one rule" of `tests/STRATEGY.md`.
- The longest Message in the 13 recorded databases had 8,435 characters (audit, `sql/check_dbs.out`).
- The design of the writer belongs to [the long-term memory map](../../../_closed/long-term-memory-and-state/map.md). Do not change when the writer runs here. [Its ticket 21](../../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) moves the writer after the response.
- The six end conditions of the map Notes apply.

## Answer
