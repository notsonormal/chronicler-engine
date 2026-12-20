---
diataxis: explanation
title: Agent System Design
---

## The agent abstraction

The trait-plus-runner shape keeps the Job indifferent to which optional Agents exist. An added or removed optional Agent needs no edit of the Job.

## Per-agent Connections

The narration LLM call and the quantifier LLM call have different needs. Narration produces the prose the player reads and runs against a capable, often expensive model. The quantifier extracts structured facts (Characters detected, movement destination) from a fixed schema and runs against a cheaper, more predictable model. Routing both calls through the same connection would either under-spend on narration or overspend on the quantifier.

## The hooks

The after-narration and end-of-Job hooks separate what a generation's own result lands in (the Quantifier result that the game rules apply) from what outlives the generation (the offered set that the Options dock shows).

## The story memory writer

The before-narration hook exists for the story memory. The narrator call shows the memory entries of the Messages that left its history, so they must exist before the call. Most of them come from the write ahead of the Job before, while the player reads. So a Job whose narrator call makes a cut seldom waits for the writer. A plan cannot know the next Input, so the writer before the narrator call stays as the backup and writes what the plan missed.

The Narrator holds no storage, so it can neither read the earlier memory entries nor save the new ones. So the Job calls the writer and saves its entries. The writer has its own Role, so the role health shows a failed writer call as a story memory failure.

The story memory writer reads every World Character card (`<CharacterCards>` unfiltered by Lorebook mode) and the changeable `<Cards>`. It also reads the cast names, the Messages that leave, and only the last memory entry written before. Having every Character card lets the writer track participants, relationships, motives, and learned secrets across scenes leaving history. It does this even before a keyed Character enters the narrator prompt. Because it skips the rest of the story, its prompt stays compact inside any context window.

Updating cards inside the same cut call avoids a second pass over the leaving transcript. It also keeps each Character's role, scenario, secrets, and relationships consistent with the memory entries. Valid memory work must not stall behind a minor edit refusal.

The model names only where each scene starts. The engine sets where each scene ends, so the entries of one call cover its Messages with no gap and no overlap. A model that misjudges an end cannot leave a Message out of the story memory.

A failed call adds nothing, and the calls after it wait. Its Messages go to the next cut, so the entries keep covering the story with no gap and the earlier entries stay. The writer tries a failed call once more with the same prompt, as the Quantifier and the Options agent do. A provider error or a malformed answer is often a one-off, and a failed call costs the Messages a wait.

The wiring builds the story memory writer outside `AppSettings` because the seed of the agent configuration adds no entry to an existing database. A writer configured in `AppSettings` would leave every older database with no story memory.

## The Options view

The Options Agent reads the narrator's story through `PromptAssembler`: `<StoryMemory>`, kept history, `<GameState>`, active Character cards, lore entries, secrets, and the dramatic-irony closing line. Sharing that path keeps offered Actions faithful to the story's timeline and active lore without exposing unloaded keyed entries.

## The quantifier's role

The model reports which Characters are present now. The engine derives who entered and who left from a diff of the previous and current results. The Quantifier sees Rooms without Regions. Region membership comes from the map, or from the Room the Persona moved from when an added Room is created.

Presence detection and transition reasoning are different jobs. Presence detection is structured extraction over a fixed schema: the model names the Characters it can see in the scene. Transition reasoning would require the model to track prior state across calls and infer who moved since the last result. This is less reliable than a set diff. The engine computes that diff over two lists it already holds. Asking the model for the harder job would couple observation and inference in the same call.

## The done question in the Quantifier's prompt

When the current Objective has a "done when" sentence, the Quantifier answers one more field, `objective_done`. The question is generated into the Quantifier's System prompt, after its data block, and not stored in the preset. A World without Objectives then sends no extra words, and no stored preset needs a migration.

The question adds no call. The Quantifier already reads the new text of every Narration, and "has this sentence become true" is a small reading of the same text. A second call per Narration would cost a call for each Action of every Game that has an Objective.

The answer is read leniently. Only the JSON value `true` counts, and any other value reads as false. A wrong answer to this one question must never cost the Characters or the movement, which the game rules need.

A missing or failed Quantifier reads as false. An Objective with a "done when" then stays current. One that a Trigger ends still moves. The Quantifier is not asked about an Impersonate, because a player attempt is no outcome.

## Document References

- [`../reference/narrative/agent_system.md`](../reference/narrative/agent_system.md) — the hooks, the Agents and what each one gets.
- [`prompt_system_design.md`](prompt_system_design.md) — why Options shares the narrator's prompt path.
