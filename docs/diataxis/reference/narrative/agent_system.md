---
diataxis: reference
title: Agent System
---

## Overview

An Agent implements one of the hook traits: `BeforeNarrationAgent`, `AfterNarrationAgent` or `EndOfJobAgent`. `AgentRunner` holds the optional Agents, which `AppSettings` names. The engine works with zero optional Agents.

Three Agents exist. The Quantifier (`QuantifierAgent`) finds the Characters present and any movement destination, and says whether the current Objective is done when it has a "done when" sentence. The Options agent (`OptionsGeneratorAgent`) writes the offered Options. The story memory writer (`StoryMemoryWriter`) writes the memory entries of the story memory. The story memory writer is always on. The wiring builds it next to the Narrator, outside `AppSettings`, and the Job holds it apart from `AgentRunner`.

## Hooks

Each Agent gives one kind of result, and each kind of result has one landing:

- **Before narration**: the story memory writer runs here. Its new memory entries and card changes show in the narrator call and save with the new Swipe in one transaction. The write ahead also runs the writer.
- **After narration**: the Quantifier runs here, after the text save and before the state update. It answers with a `QuantifierResult`, and the game rules apply it. The Quantifier sees all map Rooms and added Rooms (without Regions) beside all World Character ids. A runner with no after-narration Agent keeps the Room and the Characters present of the previous state.
- **End of the Job**: the Options agent runs here and answers with an `OfferedSet`. The hook holds at most one Agent. It runs at the two gated Options sites: after a Narration and on demand.

The Quantifier and the story memory writer are state writers. When one of them fails, the Job keeps its part of the previous state and continues.

## What an Agent gets

An Agent reads values, never storage: the input of its hook and the settings of its call. The step that calls the hook owns every read and write, so an Agent writes no game record. The `AgentSettings` give the preset text, the call settings, the Options count, and the Perspective, Tense and Author's Note of the Game. The calling step fills them from the Game, its preset and the Connection of the hook's slot. The instructions of the story memory writer are code, so it gets no preset.

Each Agent receives a different view of the World and its people. The story memory writer receives `<CharacterCards>` for every Character in the World (regardless of Lorebook mode) and the changeable `<Cards>` of every Character and the Persona. It also receives the cast names and the leaving Messages. The Quantifier receives `<PreviousCharactersPresent>` with who was present and each Character's updated `description`. It also receives `<available_character_ids>` and `<available_rooms>` without Regions, to track movement and presence. Options and the Quantifier receive the World cards with the Game's stored card changes applied.

The current Objective reaches the Quantifier and Options in `WorldView`. The Quantifier sees only its "done when" sentence. `build_system_prompt` generates that block after the data block. The block is absent for an Impersonate and for an Objective that a Trigger ends. Options sees the direction. The story memory writer sees none.

## Options

The offered set of the Options agent lives in the dock record of the Game, apart from the story. "Generate options after each narration" is a setting of the Game. A create copies it from the World, and a reset keeps it.

The system prompt of an Options call carries the Options preset and `<global_rules>`. Its user prompt opens with always-on `<CharacterCards>` (showing only always-on relationships), `<Persona>`, `<WorldLore>` (with always-on lore entries), and `<LoadedLore>` (loaded keyed Characters and lore entries with visible relationships). Next come `<CurrentRoom>`, names-only `<CharactersPresent>`, `<RecentHistory>`, `<AuthorsNote>`, and any `<Direction>` from `/options`. The dramatic-irony closing sentence and the closing question end the prompt. The Options user prompt also holds `<Objective>` after `<AuthorsNote>`. Of the three Agents, only the Options agent sees `<AuthorsNote>`, `<WorldLore>`, `<LoadedLore>`, and the Persona's own card.

## The second try

The three Agents call the model through `LlmCallRecorder::complete_and_read`, which gives each call one second try. It sends the same prompt once more when the call fails or when the parser of the Agent refuses the answer. Each try is stored as its own LLM message. When the parser refuses an answer, the LLM message of that try stores the parser's error. A refused answer counts as a failed call, so role health reports the Role as Degraded.

## Document References

- [`../../explanation/agent_system_design.md`](../../explanation/agent_system_design.md) — why the agent abstraction is shaped this way.
