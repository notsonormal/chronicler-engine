---
diataxis: explanation
title: Prompt System Design
---

## The roles of a prompt

OpenAI-compatible APIs expect the system role to carry instructions and the user role to carry context. So the preset's directives go to the system message, and the scene goes to user messages.

## Per-call card views

Narration, event Narration, Impersonate, Draft, Objective check, and Options calls all share `PromptAssembler`. Voices, relationships, secrets, and timeline cues then stay consistent across protagonist replies, offered Actions, and completion checks. Sharing that path also stops a loaded lore entry from sitting under a post-cut heading before a history cut drops its anchor Message.

Options and Objective check calls cap their history cut to Messages covered by stored memory entries and start no memory writer call. That keeps both calls fast at a history cut without leaving a gap in the story. Story memory writer calls read every World Character card whole so scenes leaving history track every participant across the World regardless of lorebook loading state.

## Prompt order for the provider cache

The history is the largest part of the prompt, and it grows with each Cycle. A provider caches the start of a prompt, up to the first change. So the parts before the history must stay the same from call to call, and the history start must stay still.

Every card list renders in Character id order. A random order breaks the cache at the first card. It also makes two runs of one setup differ in a part that no author chose. The Character id is unique and stable in a World, so it gives one order for every call.

The blocks that stay fixed during a story come before the history, including always-on `<CharacterCards>`, `<Persona>` and `<WorldLore>`. The blocks that follow the Room, `<GameState>` and the names in `<CharactersPresent>`, come after it. A Room change or a Character that enters or leaves then ends the cache after the history, without re-sending or moving the Character cards.

Keyed entries load inline at the introducing Message instead of Layer 1. Adding a mid-story card or lore entry to Layer 1 would break the entire prefix cache. Always-on Character cards list relationships only to always-on Characters. Loaded keyed Character cards list relationships only to always-on Characters and keyed Characters loaded earlier or in the same block. That keeps a late Character load from changing an earlier card block.

After a history cut, `<LoadedLore>` brings back entries named in `<Opening>`, visible memory entries, or active repeating Triggers right after `<StoryMemory>`. A cut already shifts the history start, so rebuilding this block costs no extra cache. Entries matched inside kept Messages anchor at the kept Message instead of before the cut. Entries re-triggered after leaving kept history anchor at the current Message. Both rules keep the prefix before that Message cached.

The Objective lifecycle stream follows the same append-only rule. `<ObjectiveStarted>` (carrying the Objective's keyed `material`) and `<ObjectiveEnded>` sit inline at the Message where each transition happens, rather than in a mutable layer above the history. Putting `material` in a mutable header would invalidate the whole prefix cache whenever an Objective starts or ends. Placing `<ObjectiveStarted>` and `<ObjectiveEnded>` at their transition Messages keeps every earlier history entry unchanged.

When a history cut drops the Message where an Objective started, `<ObjectiveStarted>` returns after `<StoryMemory>` and any post-cut `<LoadedLore>` only while that Objective stays `current` and has keyed `material`. Keeping it across the cut ensures long scenes still have their active background facts. Dropping it once the Objective ends stops finished beats from filling the post-cut block.

The history cut drops Messages in blocks. A cut that moved on every call would end the cache at the history. A cut in blocks holds the history start still between two cuts while the history space stays the same.

The history tags cost a little of the cache. `</ConversationHistory>` and `<LatestMessage>` move to a newer message on each call. So the cache ends at about the last two old messages. The engine accepts this cost to keep the Marinara Engine format.

The history space leaves out the `<PlayerInput>` layer and the Guide. The Input changes on every call, and the Guide shows only on a Guided Generation. A space that depended on them would move the history start on every call. A reserve for them keeps the history start still on an ordinary Input.

Reasoning counts against the output token limit, so one Max output tokens per Connection covers both reasoning and the answer. A call sends the smaller of that value and the room its prompt leaves. A Narration reserves at most a quarter of the window for its answer, so a small window keeps its story.

## The story memory before the history

The story memory stands before the history, after Layer 3 in the first `user` message. The memory entries only grow at a cut, and a cut already moves the history start. So between two cuts the cache still reaches the history.

The cut comes before the writer calls, and the narrator call renders with it. So the cut cannot measure the list that the narrator call shows, because the writer adds entries after the cut. The cut reserves a share of the history space instead.

The renderer drops the oldest memory entries until `<StoryMemory>` and any post-cut `<LoadedLore>` fit that share together. That budget also counts extra relationship lines unlocked on later kept cards, so memory-unlocked lore stays within the input limit. A call keeps no room while its history fits its space, even when entries were written ahead. So a short story keeps its whole history.

A call shows a memory entry only once the first Message of that entry leaves history. A writer card change likewise waits until its source Message leaves history. The write ahead writes both entries and card changes before their cut, and that plan can change. Showing either one early would shift the pre-history block one Job early and break the cached prefix. It would also repeat Messages that the history still holds. So written-ahead entries and card changes wait until their cut, which keeps pre-history cards stable between cuts.

## The history as chat messages

The engine follows Marinara Engine here. Each history entry is one chat message with a role. A Narration is the assistant's own turn, and an Input is the user's turn. The model then reads the story as a conversation that it already took part in.

A history in one text needs a label on each entry, such as `Narrator:` or the Persona name, because the entries share one message. The labels teach the model a format, and an output can copy it: an Input can write a whole `Narrator:` transcript. Chat messages need no label, so the engine expects fewer outputs of that kind.

The blocks that change after the history join the last history entry when that entry is a `user` message. Two `user` messages in a row can break the chat template of some models. So the engine adds no such pair at the end of the list. A cut can still leave an Input as the first kept entry, next to the first `user` message. The engine keeps that pair, so that each entry stays one chat message.

## The end of the last user message

The `<WritingStyle>` and `<OutputFormat>` sections come after the story data and before `<PlayerInput>`, in the last user message. LLMs show a strong recency bias, a property of current models: content closer to the generation point carries more weight. Prose constraints and structural rules get that weight at the end of the prompt. In the system message at the top, the same content carries less weight.

An empty block near the end of the prompt reads as an empty instruction at the point where the model starts to write. So `<PlayerInput>` and the Guide render only when they have content. `<PlayerInput>` also stays out when the last history entry is that Input, so the model does not read the Input twice.

## The Author's Note after the cards

The Author's Note changes the World for one Game, for example "nobody in this world can lie". It is a Game setting, not a preset or a World field. So the player can try a new change in each Game, without a copy of a preset or an edit of the World.

The Character cards above the history describe each Character as in the original World. The Author's Note must outweigh those cards. So the note stands after `<CharactersPresent>` and before `<WritingStyle>`, in the last user message. Recency gives it more weight there than in the system message or above the history.

A trial in issue 59 supports this place. It sent the same changes to the World in two places. As the note, 16 of 24 answers clearly showed the changed World. In the system preset, 8 of 24 did.

SillyTavern puts its Author's Note inside the history by default, at a depth of some messages from the end. The engine chose one fixed place after the history instead. A note inside the history moves to a newer message on each call, so the provider cache would end at it. After the history, the note stands in the part of the prompt that changes on every call, so it costs no cache. The history space counts the note, so an edit of its length can move the history start once.

The note is the player's own configuration, like a preset. So it renders template variables, and `sanitize_for_prompt` does not filter it.

## The Objectives after the Author's Note

A World can give the narrator the directions of its `current` Objectives, in World order. Each direction is pressure from the world and the Characters that steers the story towards its next beat. The `<Objective>` block stands after `<AuthorsNote>` in the same last user message. It stands there for the reason the note does: the Character cards above the history must not outweigh it. The note comes first, because the player's own change of the World outranks the author's plan for the story. The block is a fixed layer after the history, so it costs no cache and the history space counts it.

A direction can describe a later beat, so every call that reads `<Objective>` needs a warning not to run ahead of the story. The plan lead-in names no call, because a Rewrite of a Narration reads "the story above" too.

Only `current` directions show. Showing `waiting` directions would let the narrator hurry to them, and `done` or `skipped` Objectives are already over.

Three calls omit `<Objective>`. The story memory writer records what happened, and a plan in its prompt would read as a fact. An Impersonate writes what the Persona says or does next. A direction is pressure on the world, so it would turn the Persona into a tool of the plot. Objective check judges whether each askable Objective's `done_when` outcome has already happened. Including author directions would blur the line between planned beats and completed events.

A Draft of typed input omits `<Objective>` for the same reason as Impersonate, since it writes a player attempt. Options and a Rewrite of a Narration include it. They offer or write the next step of the story. Objective check shares the narrator's story prefix for provider prefix caching and places `<ObjectiveCheck>` at the end of the prompt after `<WritingStyle>` and `<OutputFormat>`.

Each direction is the author's data, so it renders template variables and `sanitize_for_prompt` leaves it untouched, like the note.

## The Nudges after the Objectives

A World pushes a story with three strengths. An Objective direction gives standing pressure for a whole part, a nudge offers one beat, and an event Narration plays a scene that must happen. The `<Nudge>` block stands right after `<Objective>` in the last user message. It outweighs the Character cards above the history while staying under the Author's Note and active Objective directions. Its fixed lead-in sentence asks the narrator to let Characters or the world bring the beat up while letting the player decline it. Putting `<Nudge>` in that fixed post-history layer costs no prefix cache, and the history space counts it.

Impersonate and a Draft of a typed Input omit `<Nudge>` for the same reason they omit `<Objective>`. Both write what the Persona says or tries, so plot pressure would turn the Persona into a tool of the plot. The story memory writer omits `<Nudge>` because it records what already happened, and Objective check omits `<Nudge>` so pending beats never read as completed events. Narration, event Narration, Options, and a Rewrite of a Narration receive due nudges because each shapes what the world and Characters bring up next. Like Objective directions, nudge text is author data, so it renders template variables and `sanitize_for_prompt` leaves it untouched.

## World Story frame and Writing style

Rules on how to narrate well stay shared in the System preset. Choices about story type and prose voice live on each World as Story frame and Writing style. One shared preset then serves Worlds with different tones. It forces no twists or dry humor onto a World where they clash.

`{{story_frame}}` carries its own lead-in line so an empty Story frame leaves neither a tag nor a dangling instruction. `{{writing_style}}` expands inside `<WritingStyle>` after perspective and tense. The World's voice then shares the post-history section with the other prose rules.

Every call that reads the story receives both fields unless a written reason excludes them. Narrator, Impersonate, Draft, Objective check, Options, and the story memory writer all receive them. Each call relies on its own role framing to stay inside its job.

The Quantifier is excluded. It reads the latest Message for movement and Characters present. Adding the narrator's broader context worsened its presence answers without helping movement.

Existing databases keep their stored preset copies with no migration. An edited copy keeps any old twist or voice line. A World's Story frame and Writing style add to those lines until the player edits the copy or starts a new database.

## Content labels

Each tag names the content of its region, so an author has an edit handle for each section. To change one aspect, an author edits the section that holds it, and the structure around it stays the same.

A tag that names the prompt as a whole, such as `<SystemPrompt>`, makes some reasoning models comment on the prompt in place of answering it. This is a property of current models.

## Document References

- [`../reference/narrative/prompt_system.md`](../reference/narrative/prompt_system.md) — reference description of the prompt-system machinery (the companion this doc explains).
