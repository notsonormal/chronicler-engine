---
diataxis: reference
title: Agent System
---

## Overview

An **agent** is any type implementing one of the hook traits: `BeforeNarrationAgent`,
`AfterNarrationAgent` or `EndOfJobAgent`. The Agent type in `AppSettings` gives the
hook of an optional Agent. Optional Agents are loaded from `AppSettings` at startup
and registered in `AgentRunner`. The engine works with **zero optional agents**.

Three agents exist. `QuantifierAgent` detects the Characters present in the
narration and any movement destination. The Options agent
(`options::agent::OptionsGeneratorAgent`) generates the offered options. The story
memory writer (`memory::StoryMemoryWriter`) writes the memory entries of the story memory. It is always
on: the wiring builds it next to the Narrator, outside `AppSettings`, and the Job
holds it apart from `AgentRunner`.

## Hooks

A **hook** is a fixed point in a Job where its Agents run, named by
its position. Each Agent gives one kind of result, and each kind of
result has one landing:

- **Before narration**: runs before the narrator call, only when Messages that no
  memory entry covers are outside the history space of that call. The story memory
  writer runs here and answers with new memory entries. The Job shows them in the
  narrator call and saves them with the new Swipe. The writer calls get the oldest
  of those Messages up to one history space, measured as the history cut measures
  them. The rest wait for the next cut. The Job splits these Messages into calls of
  at most `MEMORY_WRITER_CALL_TOKENS` of Messages each, and runs the calls one after the
  other. A failed call ends the run of calls. The Messages of the failed call and of
  the later calls wait for the next cut. These calls are the backup of the write
  ahead: they write only the Messages that it left uncovered.
- **After narration**: runs after the text save and before the state update.
  `AgentRunner::after_narration` runs the Agent and returns its `QuantifierResult`:
  the Characters present and the destination. The game rules apply it.
  `QuantifierAgent` runs here. A runner with no after-narration Agent leaves the Room
  and the Characters present of the previous state.
- **End of the Job**: runs once per Job, at the two gated Options sites (after a
  Narration and on demand). `AgentRunner::end_of_job` runs the Agent. The hook holds
  at most one Agent. The Options agent runs here and answers with an `OfferedSet`.

The write ahead is not a hook. It is the last part of a Job that saved a text with no
failure line. It runs the Agent of the before-narration hook for the cut that the next
narrator call is planned to make. It writes the Messages that the cut drops and
no memory entry covers. The Job saves the entries of each call at once, in the Swipe
of the last text it saved. The calls split and fail as before narration.

The Quantifier and the story memory writer are state writers. When a state writer fails, the Job keeps its part of the previous state and continues. The Quantifier part is the Swipe state. The story memory part is the earlier memory entries.

## What an Agent gets

An Agent reads values, never storage: the input of its hook and the settings of its call. The
step that calls the hook owns every read and write, so an Agent writes no game
record. The calling step fills the `AgentSettings` from the Game, its
preset and the Connection of the hook's slot. The instructions of the story memory writer are code, so it gets no preset.

## Per-Agent Connections

The wiring binds each agent to its recorder at startup, from the Agent's type.
The Quantifier uses the Quantifier slot. The Options agent uses the Options slot.
An empty Options slot uses the Narration Connection. The story memory writer uses the
Narration slot, and records its calls under its own Role.

## Options

Options are pre-written Actions that the engine offers while a Game is idle.
The offered set of the Options agent lives in the Game's dock record, apart from
the story. "Generate options after each narration" is a setting of the Game. A create
copies it from the World, and a reset keeps it. One agent and one offered set serve both narrator modes.

Of the three Agents, only the Options agent shows the Author's Note. In the user prompt of
the Options call, the `<AuthorsNote>` block follows the Room, the Characters present and
the recent history. The question that asks for the Options comes after it.

## Answer shapes

The prompt of each Agent asks the model for one of the shapes below.

- **Quantifier.** One JSON object. It carries `characters_present`, the list of Character ids, and `movement`, with the fields `type` and `destination`. The `destination` names the Room the player moves to. The `type` does not change the move.
- **Options.** One of three shapes: a `<suggestion>` tag for each option, a numbered list, or a `Suggestion N:` line for each option.
- **Story memory.** One JSON object with a list of memory entries. The engine sets each scene's range from the scene starts.

## The second try

The three Agents call the model through `LlmCallRecorder::complete_and_read`, which gives each call one second try. It sends the same prompt once more when the call fails or when the Agent's parser refuses the answer. Each try is stored as its own LLM message. A refused answer counts as a failed call, so role health reports the role as Degraded.

## Document References

- [`../../explanation/agent_system_design.md`](../../explanation/agent_system_design.md) — why the agent abstraction is shaped this way.
