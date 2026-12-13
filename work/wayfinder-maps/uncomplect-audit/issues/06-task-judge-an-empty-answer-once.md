# Judge an empty answer once, before the record

Type: task (AFK)
Status: open
Blocked by: 01, 05

## Question

Make an answer that is empty after the markers are removed fail before the LLM message is saved, for every call (U6).

Today the Agents judge before the save (`complete_judged` in `application/llm_recorder.rs`). The narrator judges after the save (`application/narration/narrator.rs:153`), so an empty Narration is recorded as a success and the Narrator Role reads healthy while the Job fails. Use the words that ticket 01 chose.

## Context

- Finding in full: [the model call report](../assets/areas/llm.md) F2.
- Overlap: question 11 of state-machines-next ticket 06 ("is an empty Narration a healthy call?").
- Deletes: the narrator's empty-text branch, the empty branch of `MemoryEntriesAnswer::read`, `complete_checked`, and `GenerationFailureKind::EmptyText` if ticket 01 merges the words.
- Fence: a reader gets a text type that cannot be empty.

## Before any work

1. Read the finding again in the code, and record "holds" or "does not hold" under `## Answer`.
2. Read the finding's rows in [the overlap check](../assets/overlap.md). For each open ticket there, take the fix over (with a line in that ticket) or link it and stop. Stop and ask the owner when that ticket holds an open owner decision.
3. Follow the stop rule and the seven end items in the map's Notes.

## Comments

- 2026-12-12 (coordinator, charting [the turn-flow map](../../turn-flow/map.md)): whether an empty Narration counts as a Healthy call is question 7 of [Decide the boundary between Role health and failure feedback](../../turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md). This ticket keeps the code change (judge before the record). Coordinate the Role health outcome with that ticket.
