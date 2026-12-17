# Give the story memory writer its own Step (rule 8)

Type: task (AFK)
Status: resolved
Blocked by: 02

## Question

Put the answer of ticket 02 in place in the Job (U17). With the recommended answer: one value with the settings, the presets, the World and the Game config, loaded at the start of each generation and borrowed by its Steps. The story records still load late, by id. Writing the story memory becomes its own Step.

## Context

- Today: `world_bundle()` is read in five Steps, and `hook_settings` reads the settings again. `narrate` calls two Roles (the story memory writer and the narrator), which breaks rule 8 of the accepted design (`work/_closed/turn-state-model/assets/sketch-25-new-design.md`). `write_story_memory` sets its Step label by hand.
- Overlap: gate-06 of invariant-audit ticket 03.
- Fence: the rule 7 row in `tests/infrastructure/guardrails/walker_rows.rs` keeps the story records and drops `WorldBundle`. A new row for rule 8 (one Role for each function in `job.rs`), and the rule 13 row sees the story memory writer. These two rows are the job part of U28.
- Run `/verify-gate` if a covered function changes.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Comments

- 2026-12-16 (coordinator, [ticket 02](02-grilling-configuration-inside-one-generation.md) resolved as "load late stands"): the one-load part of this ticket is dropped; do not add a `GenerationInputs` value and keep the rule 7 row as it is. What remains is the part that fits "load late": writing the story memory becomes its own Step (today `narrate_over_one_cut` calls the story memory writer and the narrator), and a new rule 8 row (each function in `job.rs` calls at most one LLM Role). U28's rule 13 part is already done (`8806d473`).

Merged into main on 2026-12-17 as `240f0539` (owner approved in chat), after the after-plan review; the full gate passed on the rebased commit. `generate` and `write_draft` run a `write_story_memory` Step before the narrator Step; a rule 8 guardrail row (each Job Step reaches one model Role) failed on the old code and passes now. Cost of "load late": each generation loads its narration inputs once for each of the two Steps.
