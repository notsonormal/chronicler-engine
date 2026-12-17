# Plan the history cut once for each Narration

Type: task (AFK)
Status: resolved
Blocked by: 08

## Question

Make the narrator call render with the cut that the Job planned, so the cut is computed once (U15).

Today `Narrator::plan_cut` and `Narrator::narrate` each compute the cut through `PromptAssembler::cut_prompt` (`application/prompting/assembler.rs`). The two agree only because the story memory reserve never reads the memory list. A comment and two tests hold that rule.

## Context

- Finding in full: [the model call report](../assets/areas/llm.md) F5.
- Build on the seam of [Build base story memory](../../../_closed/long-term-memory-and-state/issues/14-build-base-story-memory.md): the cut plan lives at `PromptAssembler::plan_cut`.
- Move: `plan_cut` returns a `PlannedCut` with private fields. `narrate` and `assemble` take it and only render.
- Blocked by ticket 08 because both change `Job::narrate`.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Answer

Resolved on 2026-12-16 as fixed elsewhere. U15 does not hold at HEAD: the history cut is planned once per Job through `PromptAssembler::reserve_cut` and `ReservedCut`, and `Narrator::narrate` takes the reserved cut. Built by `chronicler-engine@c6de5ec8` (issue 28, section 1) and renamed in `d30aa224`. No test or fence was added here; issue 28 owned them.
