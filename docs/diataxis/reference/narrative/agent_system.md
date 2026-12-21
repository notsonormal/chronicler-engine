---
diataxis: reference
title: Agent System
---

## Overview

An Agent implements one of the hook traits: `BeforeNarrationAgent`, `AfterNarrationAgent`, `ObjectiveCheckAgent`, or `EndOfJobAgent`. `AgentRunner` holds the optional Agents, which `AppSettings` names. The engine works with zero optional Agents.

Four Agents exist. The Quantifier (`QuantifierAgent`) finds the Characters present and any movement destination. The Objective check (`ObjectiveCheckRunnerAgent`) reads the narrator's story to judge whether each askable Objective on the active frontier has happened. The Options agent (`OptionsGeneratorAgent`) writes the offered Options.

The story memory writer (`StoryMemoryWriter`) writes the memory entries of the story memory. The story memory writer is always on. The wiring builds it next to the Narrator, outside `AppSettings`, and the Job holds it apart from `AgentRunner`.

## Hooks

Each Agent gives one kind of result, and each kind of result has one landing:

- **Before narration**: the story memory writer runs here. Its new memory entries and card changes show in the narrator call and save with the new Swipe in one transaction. The write ahead also runs the writer.
- **After narration**: the Quantifier runs here, after the text save and before the state update. After a Narration, an event Narration, or a Retrigger, the Objective check runs concurrently with the Quantifier whenever at least one Objective on the active frontier is askable. After an Impersonate, only the Quantifier runs. Both `QuantifierResult` and `ObjectiveCheckResult` go into one `game_rules::apply` call. The Quantifier sees all map Rooms and added Rooms (without Regions) beside all World Character ids. A runner with no after-narration Agent keeps the Room and the Characters present of the previous state, and a runner with no Objective check Agent keeps Objectives unchanged.
- **End of the Job**: the Options agent runs here and answers with an `OfferedSet`. The hook holds at most one Agent. It runs at the two gated Options sites: after a Narration and on demand.

The Quantifier, the Objective check, and the story memory writer are state writers. When one of them fails, the Job keeps its part of the previous state and continues.

## What an Agent gets

An Agent reads values, never storage: the input of its hook and the settings of its call. The step that calls the hook owns every read and write, so an Agent writes no game record. The Quantifier receives its preset text and call settings through `AgentSettings`. The Objective check receives the Game's Objective check preset, call settings, and the narrator's story values (`ObjectiveCheckHookInput`). The Options agent receives the Game's Options preset, call settings, and the narrator's story values. The instructions of the story memory writer are code, so it gets no preset.

Each Agent receives a different view of the World and its people. The story memory writer receives `<CharacterCards>` for every Character in the World (regardless of Lorebook mode), plus the changeable `<Cards>` of every Character and the Persona. It also receives the cast names, the leaving Messages, and the World's non-empty Story frame and Writing style.

The Quantifier receives `<PreviousCharactersPresent>` with who was present and each Character's updated `description`. It also receives `<AvailableCharacterIds>` and `<AvailableRooms>` without Regions, to track movement and presence. The Quantifier receives the World cards with the Game's stored card changes applied. Both the Objective check and the Options agent use `PromptAssembler` and the hold-back gate for memory entries and card changes.

Options receives the `current` Objectives in World order in its hook input and sees their directions. Objective check receives every `current` Objective with a non-blank `done_when` sentence and no `done_by` Trigger, in World order. It also receives a `waiting` Objective with non-empty `needs` and a `done_when` sentence without `done_by`. Every Objective that the `waiting` Objective needs must exist and be ended or `current` with `done_when` and no `done_by`. Objective check receives the World's Story frame and Writing style, `<AuthorsNote>`, `<WorldLore>`, `<LoadedLore>`, `<StoryMemory>`, and `<Persona>`, and omits `<Objective>` directions and `<Nudge>`. The Quantifier tracks only Characters present and movement. The story memory writer reads only cast and history context.

## Objective check

The Objective check uses an optional Connection slot (`objective_check_connection_id`) that falls back to the Quantifier Connection when unset. Its prompt is built through `PromptAssembler` with its own preset and `<ObjectiveCheck>` placed after the history, `<WritingStyle>`, and `<OutputFormat>`.

The Objective check asks for a JSON array of objects, one per listed Objective, holding `key`, `done`, and `quote`. Only JSON boolean `true` counts as done, and `quote` stores the sentence from the story that shows the outcome happened. A missing or blank `quote` still marks the Objective done.

A failed, cut-off, or overflowing Objective check call marks no Objectives done and leaves the Quantifier result and any `done_by` Trigger intact. An answer naming an unknown or already-ended Objective key is ignored with a warning.

## Options

The offered set of the Options agent lives in the dock record of the Game, apart from the story. "Generate options after each narration" is a setting of the Game. A create copies it from the World, and a reset keeps it.

An Options call builds its prompt through `PromptAssembler` from the same story values as the next Narration (see Prompt System). Of the four Agents, only the Objective check and Options agents see `<AuthorsNote>`, `<WorldLore>`, `<LoadedLore>`, `<StoryMemory>`, and the `<Persona>` card.

## The second try

The four Agents call the model through `LlmCallRecorder::complete_and_read`, which gives each call one second try. It sends the same prompt once more when the call fails or when the parser of the Agent refuses the answer. Each try is stored as its own LLM message. When the parser refuses an answer, the LLM message of that try stores the parser's error. A refused answer counts as a failed call, so role health reports the Role as Degraded.

## Document References

- [`../../explanation/agent_system_design.md`](../../explanation/agent_system_design.md) — why the agent abstraction is shaped this way.
- [`prompt_system.md`](prompt_system.md) — the `PromptAssembler` layers, fallback rules, and history cut for Objective check and Options calls.
