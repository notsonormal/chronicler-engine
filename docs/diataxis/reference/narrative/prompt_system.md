---
diataxis: reference
title: Prompt System
---

## Overview

The engine builds a prompt for each Game Master, Objective check, and Options call from the Game's preset and current state. An Impersonate and a Draft of an Input use the impersonate preset. An Objective check call uses the objective_check preset. An Options call uses the options preset. Every other generation uses the system preset.

The call carries a list of prompt parts. Each prompt part has a role and a text, and it goes to the model as one chat message. The system part holds XML-sectioned instructions. The history goes as one prompt part for each entry. The user parts carry the XML-wrapped game data and the player's input or request. The Quantifier and the story memory writer build their own prompts, apart from this layered stack.

No prompt part holds a Markdown image. The LLM call recorder takes every image out of each prompt part before it sends the call, for every Role.

## Layered Prompt Architecture

The prompt is a sequence of ten layers mapped from SillyTavern's Prompt Manager.

A post-history splice of `<WritingStyle>` and `<OutputFormat>` sits between Layer 7 and Layer 8. It joins the last `user` message too.

Every Narration, Impersonate, Draft, and Options call that `PromptAssembler` builds carries a closing sentence on dramatic irony. On a Narration or Impersonate call, that sentence follows `<PlayerInput>` and `<Guide>`. On a Draft call, it sits before `<Rewrite>`. On an Options call, it sits after any `<Direction>` and before the Options closing request. On an Objective check call, `<ObjectiveCheck>` sits after the post-history splice in place of Layers 8 and 9 and that closing sentence.

Every card list renders in Character id order.

The layers sit in these prompt parts, in this order:

1. The system part holds Layer 0.
2. The first user part holds Layers 1 to 3. Before any history cut, it also holds keyed entries and `<ObjectiveStarted>` blocks anchored at opening. After a history cut, it holds `<StoryMemory>`, any post-cut `<LoadedLore>` block, and post-cut `<ObjectiveStarted>` blocks for `current` Objectives with keyed material.
3. One prompt part for each history entry holds Layer 4. Any keyed `<LoadedLore>` block and Objective lifecycle blocks (`<ObjectiveStarted>`, `<ObjectiveEnded>`) anchored at that Message sit right after it.
4. Layers 5 to 9 and the post-history splice join the last prompt part of the list when it is a `user` part. That part is the last history entry, or the first `user` part when no entry is kept. Otherwise they make one new final `user` part. So the end of the list never has two `user` parts in a row that the blocks made. The assembler does not merge entries of one role. A cut can leave an Input as the first history entry, next to the first `user` part.

| Layer | Name | SillyTavern Equivalent | Prompt part | Content |
|-------|------|----------------------|------|---------|
| 0 | System | Main Prompt | `system` | XML-wrapped `<Role>` and `<Instructions>` from the call's preset (system, objective_check, impersonate, or options, with the built-in fallback when an options preset holds no text), plus `<GlobalRules>` injected from `world.json`. `{{story_frame}}` expands inside `<Instructions>` to a lead-in line and `<StoryFrame>` when set |
| 1 | Character Cards | Character Description | first `user` | `<CharacterCards>` cards for every always-on Character (after active card changes), including secrets, relationships to always-on Characters, and example dialogue |
| 2 | Player | Persona Description | first `user` | `<Persona>` Persona card (after active card changes), including `secrets`, `relationships` when non-empty, and `example_dialogue` when set. On an Impersonate generation and a Draft of an Input, `<Persona>` holds **only** non-empty `secrets`, `relationships`, and `example_dialogue` (because the impersonate preset supplies the rest) and is omitted when all three are empty |
| 3 | World Info | World Info / Lorebook | first `user` | `<WorldLore>` world name, world description, and every always-on lore entry |
| 4 | History | Chat History | one prompt part for each entry | The conversation history, wrapped and cut as the History section says, with `<LoadedLore>`, `<ObjectiveStarted>`, and `<ObjectiveEnded>` blocks anchored after matching Messages |
| 5 | Game State | Context | last `user` | `<GameState>` current room name and description |
| 6 | Characters Present | Character Description | last `user` | `<CharactersPresent>` comma-separated names of the Characters in the current Room, in id order, or `nobody` |
| 7 | Author's Note | Author's Note | last `user` | `<AuthorsNote>` (the Author's Note), `<Objective>` (a plan lead-in and `current` Objective directions in World order), and `<Nudge>` (a lead-in for optional world beats and each due nudge). Each block is left out when blank. `<Objective>` and `<Nudge>` show on Narration, event Narration, Options, and Draft of a Narration calls. Impersonate, Draft of an Input, Objective check, and the Quantifier leave both blocks out |
| 8 | User Input | User Message | last `user` | `<PlayerInput>` sanitized current player input. Left out when it is blank, or when its text is the last history entry already |
| 9 | Guide | — | last `user` | Transient guide text on a Guided Generation. Left out otherwise, or when it is blank |

The narrator makes the `<PlayerInput>` layer from the kind of the generation (see Narration System). On a Draft call, a `<Rewrite>` layer takes the place of Layers 8 and 9. On an Options call, any `<Direction>` from `/options`, the dramatic-irony sentence, and the Options closing request take the place of Layers 8 and 9. On an Objective check call, `<ObjectiveCheck>` takes the place of Layers 8 and 9. It lists each askable Objective on the active frontier.

## Lorebook and Loaded Entries

A World's Lorebook assigns each Character and each lore entry one loading mode: always on or keyed. A Character omitted from the Lorebook defaults to always on. A keyed Character with empty key words defaults to her first name and full name, or her full name alone when it is one word.

Key words match case-insensitively as whole words, collapsing whitespace runs in multi-word keys and requiring non-alphanumeric characters at both ends.

Keyed entries enter a Game's Swipe state from four sources:

- At Game start, any keyed Character in a Scenario's starting cast and any keyed entry named in its opening text load at opening.
- Before a call, the narrator scans a typed Input, a Guided Generation direction, or an Impersonate direction at the last history Message (or opening when empty). When saving, typed Input matches anchor at their new Message, whereas Guided Generation and Impersonate direction matches anchor at the preceding Message.
- When saving a generated Message or Swipe, `JobWriter` scans the saved reply text and anchors its matches at that reply's Message.
- When game rules evaluate Triggers after the Quantifier, every matching Trigger loads its keyed entries into the Swipe state at the analysed Message. Repeating Triggers hold their loaded entries until a later evaluation no longer matches them.

Key-word scans keep any existing anchor unchanged. A Trigger load keeps an anchor that lies inside the kept history. It also keeps an anchor already held by a repeating Trigger across a history cut. When an entry's existing anchor lies outside the kept history, a firing one-shot Trigger re-anchors it at the analysed Message. A repeating Trigger entering a hold does the same.

Loaded keyed entries render inside `<LoadedLore>` blocks with a short lead-in line. Within each block, keyed Character cards precede lore entries in id or key order. Always-on Character cards list relationships only to always-on Characters. A line toward the Persona, which a card change can add, stays on the card because the Persona has no keyed mode. Loaded keyed Character cards list relationships only to always-on Characters and keyed Characters loaded before or in the same block.

Before any history cut, entries anchored before the first kept Message appear in a `<LoadedLore>` block after `<WorldLore>`, with no `<StoryMemory>` block. Entries anchored at or after the first kept Message appear in a `<LoadedLore>` block after their anchor Message.

After a history cut, pre-cut entries appear in a post-cut `<LoadedLore>` block right after `<StoryMemory>`. They appear there when `<Opening>`, a visible memory entry, or a matching repeating Trigger names or holds them. Another pre-cut entry can match a kept Message or active steering text. That entry renders in a `<LoadedLore>` block after the first matching kept Message or the last kept Message. Pre-cut entries that match none of these stay out of that prompt.

## Objective Lifecycle Stream

Objective starts and ends render as append-only blocks in the history stream, in World Objective order. When an Objective becomes `current` at a Message, `<ObjectiveStarted>` appends at that Message with the Objective key and any keyed lore entries in its `material`. When an Objective ends (`done` or `skipped`) at a Message, `<ObjectiveEnded>` appends at that Message with the Objective key and its end status. When one Objective ends at a Message and another starts there, `<ObjectiveEnded>` sits before `<ObjectiveStarted>`. When the same Objective starts and ends at one Message, `<ObjectiveStarted>` sits before `<ObjectiveEnded>`.

When a history cut drops the Message where a `current` Objective started and that Objective has keyed `material`, `<ObjectiveStarted>` returns after `<StoryMemory>` and any post-cut `<LoadedLore>` block. Once an Objective ends, a history cut drops its `<ObjectiveStarted>` block. Objective `material` renders only inside `<ObjectiveStarted>` and never enters loaded entries or `<LoadedLore>`.

## History

Each history entry is one prompt part, as in Marinara Engine. A Narration and an event Narration are `assistant` parts. An Input is a `user` part. A System entry is a `system` part. The text of an entry has no label: no `Narrator:`, no Persona name and no `System:` in front of it.

Tags wrap the entries:

- `<ConversationHistory>` opens at the start of the first history entry.
- `</ConversationHistory>` closes at the end of the second-to-last history entry.
- `<LatestMessage>` and `</LatestMessage>` wrap the last history entry.

A history of one entry has the last-message tags only. The tags are not stored. Each call builds them again, so the tags move on the next call.

The last history entry of an Input answer is the Input itself. So the assembler leaves out `<PlayerInput>` when its text is that entry. An Impersonate direction and an event continuation are not history entries, so they keep their block.

An empty history has no message. A marker inside `<ConversationHistory>` in the first `user` message then says that the history is empty.

The history cut drops whole Messages from the front of the history, in blocks. The cut walks the history from its first Message. It drops the oldest Messages when the kept Messages pass the history space, the tokens the history may fill. Between two cuts the history start stays where it is, while the history space stays the same.

The history space is the smaller of two sizes: the history size of the Connection (`max_history_tokens`) and the free space in the window. The free space is the input limit, less every part of the prompt except the `<PlayerInput>` layer, the Guide and the story memory (see Story memory). A reserve for the Input and the Guide also comes off. A Connection with no history size uses `DEFAULT_MAX_HISTORY_TOKENS`. The input limit depends on the window of the Connection and on the room that the call reserves for its answer (see Prompt Presets).

When Messages exist and the cut keeps none, a marker inside `<ConversationHistory>` in the first `user` message says that the history is cut.

## Story memory

The `<StoryMemory>` block holds the story memory of the call. It follows Layer 3 in the first `user` part, so it stands before the first history entry and before any post-cut `<LoadedLore>` block. `<Opening>` holds the first Message of the story, and `<MemoryEntries>` holds the memory entries of the Messages that left the history.

Once the history passes its space, a share of the history space holds `<StoryMemory>` and any post-cut `<LoadedLore>` block. That share also covers extra relationship lines added by memory-unlocked keyed Characters on later in-history cards. Oldest memory entries drop first until the combined layers fit that share, while `<Opening>` stays whole. Card changes share the same hold-back gate across `<CharacterCards>`, `<Persona>`, and Persona template variables. Only the memory writer writes card changes today, and a writer change takes effect once its source Message leaves kept history. Options and Objective check calls start no story memory writer call, and each caps its history cut to Messages that stored memory entries already cover.

## Section Definitions

| Section | Source | XML Tag | System / User |
|---------|--------|---------|---------------|
| **Role** | Preset `role` field | `<Role>` | System |
| **Instructions** | Preset `instructions` field | `<Instructions>` | System |
| **Writing Style** | Preset `writing_style` field | `<WritingStyle>` | User (post-history splice). The built-in System presets ask for a plain narrator here. `{{writing_style}}` expands after that to `<WorldWritingStyle>` when the World sets one. The built-in Objective check preset leaves it out |
| **Global Rules** | `world.json` `global_rules` array | `<GlobalRules>` | System |
| **Output Format** | Preset `output_format` field | `<OutputFormat>` | User (post-history splice) |

## Single-User-Message Mode

Some local/quantized models ignore or poorly handle the `system` role. Each connection carries a `single_user_message` toggle that merges every message of the call into one `user` message. A `system` part gets the header `[SYSTEM]` and an `assistant` part gets the header `[ASSISTANT]`. A `user` part has no header. An empty part is left out.

## Prompt Injection Sanitization

When player text enters the engine (a free-text Action, `/guide`, `/impersonate`, an `/options` direction, a Rewrite request, or a Message edit), the engine replaces `{{user}}` with the active Game's Persona name before text checking, storage, or prompting.

For `<PlayerInput>`, `<Request>`, and `<Direction>`, prompt sanitization replaces every remaining non-empty `{{…}}` pattern with `[FILTERED]`. History entries go to the model unchanged, except that their images come out (see Overview). When the history cut keeps the current Input as the last history entry, the Narration call has no `<PlayerInput>` layer. The filter does not touch that Input.

## Context Templates

The template engine substitutes template variables into author-controlled text at render time. They hold the player persona's fields, the Game's Perspective and Tense, and the World's Story frame and Writing style. Narrator calls also fill the System preset's narration length rule, and Options calls fill the option count.

An empty Story frame or Writing style expands to nothing and leaves no tag, no lead-in line, and no extra blank line.

In Narration, event Narration, Draft, Impersonate, Objective check, and Options calls, `PromptAssembler` renders preset fields, Author's Note, and each Objective material entry. It also renders World, lore entry, Room, Persona, Character, and rule text. Narration, event Narration, Draft of a Narration, and Options also render each Objective direction and due Trigger nudge. Objective check renders each askable Objective's `done_when` sentence and omits Objective directions and Trigger nudges.

The story memory writer and the Quantifier build prompts outside `PromptAssembler`. The story memory writer fills Persona name, Story frame, and Writing style into its Character cards and World guidance. The Quantifier fills Persona fields into its preset text and present Characters' descriptions. It uses third person and past tense, omitting Story frame and Writing style.

## Prompt Presets

The prompt system stores presets of five types: system (the narrator voice), quantifier, objective_check, impersonate and options. A built-in preset is read-only, and a copy of it is editable. Each Game references one preset per type. `PromptPresetService` gives the preset of a Game to the Narrator and to each hook, and every call reads the referenced preset fresh from storage. `PromptPreset::validate` refuses a preset that breaks the rules below. A save and the seed at startup both call it.

A preset carries its generation parameters: the samplers `temperature` and `top_p`, and a free object `custom` for other samplers. `custom` cannot set a key that the engine owns or that the preset has a field for, and the refusal names the key. A key that the engine writes in the request replaces the same key of `custom`.

The output token limit of a call is the value that the call sends as `max_tokens`. Each call type starts from the Max output tokens of its Connection. Those calls are the narrator, the Quantifier, the Objective check, the Options agent, and the story memory writer.

A call never asks for more than the room that its prompt leaves in the window.

A Narration reserves room for its answer before it fills the history: the smaller of Max output tokens and a quarter of the window.

An Options preset can set `option_count`, the number of Options. The count must be at least 1, and no other preset type can set it. The count fills the `{{option_count}}` placeholder and caps the Options that the parser keeps. An Options preset with no count uses `DEFAULT_OPTION_COUNT`.

Only a System preset can set `response_length`, the narration length rule. The rule fills the `{{response_length}}` placeholder in author-controlled text. When `response_length` is unset, it defaults to `Flexible`.

## Document References

- [`../../explanation/prompt_system_design.md`](../../explanation/prompt_system_design.md) — why the prompt system is shaped this way: system/user separation, per-call card views, the history cut, and the layer order for the provider cache.
- [`narration_system.md`](narration_system.md) — the prompt rules of each kind of generation.
