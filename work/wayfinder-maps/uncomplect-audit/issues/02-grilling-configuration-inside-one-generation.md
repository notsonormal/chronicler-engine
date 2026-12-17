# Decide which configuration one generation uses

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

Inside one generation, must each Step read the newest configuration, or does the whole generation use the configuration that it started with (U17)?

Today each Step of a Job reads the settings and the World again (`world_bundle()` in `room_check`, `narrate`, `analyse`, `update_state` and `options_step` of `application/pipeline/job.rs`). Only `narrate` loads once, and it holds the story memory writer for that reason. A settings write has no busy check, so an edit during a Job gives one generation two configurations.

The owner answers in the Inbox thread "Uncomplect audit of the codebase: report is ready" (question `q-a82e8577`). Record the answer here.

## Context

- Scenario 6.4 of `docs/specs/actions.md` fixes only that the event Narration, which is a new generation, uses the preset that is active when it runs. Scenarios 20.8 and 20.14 of `docs/specs/settings.md` say that a Role change takes effect on the next request. Both choices satisfy them as written.
- The recommendation was one set of inputs for each generation.
- Overlap: gate-06 of invariant-audit ticket 03 ("A config change during a plain Job") is the same question for the Game config. Decide with that ticket's owner which one answers it.
- The answer unblocks [ticket 05](05-task-one-call-plan-for-each-model-call.md) and [ticket 08](08-task-one-set-of-inputs-for-each-generation.md).

## Answer

Resolved on 2026-12-16 (owner, in chat): **each Step reads the newest configuration, as today** (option A). U17 is accepted with a reason.

- The reason is the owner's earlier ruling "pass ids, load late" ([Sketch the new design next to today's code](../../../_closed/turn-state-model/issues/25-sketch-new-design-next-to-code.md), rule 7 of [the sketch](../../../_closed/turn-state-model/assets/sketch-25-new-design.md)): a copy that a Job keeps goes stale, and a preset change during the Job should reach the next call. The audit's recommendation (one set of inputs for each generation) would reverse that ruling, and the audit did not flag it.
- On the merits (owner): the window is one Job, there is one player, and an edit during a Job is rare and harmless. The cumbersome bundle was removed on purpose.
- Rejected: B (load once for each generation), which reverses rule 7. C (refuse settings, World and preset saves during a Job), which adds refusals across several write paths for a rare case.
- Effects: [ticket 08](08-task-one-set-of-inputs-for-each-generation.md) drops the one-load part and keeps the rule 8 part. [Ticket 05](05-task-one-call-plan-for-each-model-call.md) keeps U4 only as a cleanup, not as a race fix.
