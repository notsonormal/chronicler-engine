# Agent System Design

## Why Agents stay separate from the Job

The Job engine (`jobs.Engine`) depends on the `jobspec.Model` port rather than on concrete Agent types. Each Agent runs at a fixed Hook and returns one kind of result without reading or writing storage itself. Adding, disabling, or replacing an optional Agent therefore needs no change to Job scheduling, locking, or retry logic.

## Per-slot Connections

Narration, Impersonate, Quantifier, Objective check, and Options calls have different cost and quality trade-offs. Narration writes the prose the player reads, so it usually runs on a capable model, and Impersonate and Options share that Connection slot by default. The Quantifier extracts structured facts against a fixed JSON schema, so it fits a cheaper, more predictable model.

Keeping five Connection slots (`Narration`, `Quantifier`, optional `Objective check`, optional `Impersonate`, and optional `Options`) avoids paying prose prices for extraction or weakening prose with a tiny extraction model. Leaving the `Impersonate` or `Options` slot empty reuses the `Narration` Connection without extra setup, and an empty `Objective check` slot reuses the `Quantifier` Connection, because both extract facts.

## The Hooks

The before-narration, after-narration, and end-of-Job Hooks separate three different lifetimes of state:

- Running the Story memory writer before narration ensures memory entries exist before the narrator prompt reads them.
- Running the Quantifier and the Objective check after the text save feeds structured observations and done Objectives into pure Game rules (`rules.Apply`) before the Job decides whether an event Narration fires.
- Running the Options Agent at the end of the Job updates the dock without holding up Send or risking story state changes if Options fails.

## The Story memory writer

The narrator prompt includes memory entries for Messages that left its history window, so those entries must exist before the narrator call runs. Most of them come from the **write ahead** at the end of the previous Job, while the player reads. A Job that makes a history cut therefore seldom waits for the writer. Because write ahead cannot know the player's next typed Input, the before-narration Hook remains as a backup that writes whatever the plan missed.

The Narrator holds no storage handle, so it can neither read prior memory entries nor save new ones. The Job calls the Story memory writer and commits the resulting Memory entries and Card changes through `Store.Update`. Giving the writer its own Role (`failure.StoryMemory`) ensures failed writer calls appear as Story memory degradation rather than Narration failures.

The writer receives every World Character card unfiltered by Lorebook mode, the cast names, the leaving Messages, and only the latest Memory entry ([Prompt Blocks by Call](../reference/prompt-system.md#prompt-blocks-by-call)). Sending all Character cards lets the writer track participants, relationships, motives, and secrets across scenes leaving history—even for keyed Characters not yet loaded in the narrator prompt. Omitting the rest of the story keeps the writer prompt compact inside small context windows.

The writer only records what happened, so its calls turn reasoning off: reasoning would spend the output token limit that the large Character card prompt leaves.

Updating cards inside the same cut call avoids a second pass over the leaving transcript and keeps each Character's role, scenario, secrets, and relationships consistent with the Memory entries written from that scene. On the final retry attempt, if scene entries validate cleanly and only card changes fail validation, the writer drops the refused card changes and keeps the valid scene entries. Valid memory progression therefore never stalls behind a minor card-edit refusal.

The model names only where each scene starts (`from`). The engine computes where each scene ends (`to`), so the entries of one call always cover its Messages in order with no gap and no overlap. A model that misjudges a scene boundary cannot silently drop a Message from Story memory.

A failed writer call saves nothing, and later calls wait for its Messages in the next cut. The writer keeps one outer retry with the same prompt for malformed JSON and card refusals, skipping that outer retry when the API key is missing, the Job context is canceled, or the inner call already exhausted its transient retries.

The Story memory writer is wired directly in `jobs.Engine` and `jobsteps.Steps` outside `settings.Agents`. Existing databases seeded before a setting entry existed keep Story memory enabled automatically.

## The Objective check

Whether an outcome has happened is a judgement over the story, not an extraction from the newest text, so it has its own call. The check reads the prompt that the narrator would read next, so it sees what the narrator saw, the history cut included. The question names each Objective by key and `done_when` and never by `direction`, so the wish of the author cannot pass as proof.

The check runs beside the Quantifier so that the player waits for the slower of the two calls, not for both. Neither needs the other's answer. One Step applies both answers to the Game rules at once, so a Trigger reads the Objectives as the check left them.

## The Quantifier

The Quantifier answers two extraction questions over the newest text: which Characters are present, and where the Persona moved (with a description, a Region and the Room it joins if the place is new). The Region decides which Region-scoped Triggers apply in a new place. It is asked nothing about Objectives.

Presence detection and transition reasoning are separate problems. Presence detection is extraction over a fixed schema: name the Characters visible in the scene. Inferring who entered and who left would require the model to track prior state across calls, which is less reliable than a set diff over two lists the engine already holds. The Game rules compute `CurrentlyMeeting` and `TimesMet` transitions deterministically from the previous and current presence lists.

The Quantifier omits World lore, Story frame and Writing style, Story memory, and full history; the [Prompt Blocks by Call](../reference/prompt-system.md#prompt-blocks-by-call) table lists what it keeps. That narrow prompt keeps spatial extraction cheap and focused.

## Related Documents

- [Agent System Reference](../reference/agent-system.md) — Hooks, Agents, inputs, retries, and Options behavior.
- [Prompt System Design](prompt-system.md) — Why prompt layers and history cuts are shaped for caching and recency.
