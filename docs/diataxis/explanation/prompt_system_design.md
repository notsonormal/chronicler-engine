---
diataxis: explanation
title: Prompt System Design
---

## The roles of a prompt

OpenAI-compatible APIs expect the system role to carry instructions and the user role to carry context. So the preset's directives go to the system message, and the scene goes to user messages.

## Per-call card views

Narration, event Narration and story memory calls receive every World Character card whole before the history. Placing every card above the history gives the model consistent voices, relationships and secrets across scenes. Impersonate and Options hide other Characters' cards so the player voice cannot act on motives or secrets it never learned. Instead, both calls see the World rules, the story and present names. Options receives the full `<Persona>` card, while Impersonate uses the impersonate preset plus the Persona's non-empty `secrets`, `relationships`, and `example_dialogue`.

## Prompt order for the provider cache

The history is the largest part of the prompt, and it grows with each Cycle. A provider caches the start of a prompt, up to the first change. So the parts before the history must stay the same from call to call, and the history start must stay still.

Every card list renders in Character id order. A random order breaks the cache at the first card. It also makes two runs of one setup differ in a part that no author chose. The Character id is unique and stable in a World, so it gives one order for every call.

The blocks that stay the same during a story come before the history, including `<CharacterCards>`, `<Persona>` and `<WorldLore>`. The blocks that follow the Room, `<GameState>` and the names in `<CharactersPresent>`, come after it. A Room change or a Character that enters or leaves then ends the cache after the history, without re-sending or moving the Character cards.

The history cut drops Messages in blocks. A cut that moved on every call would end the cache at the history. A cut in blocks holds the history start still between two cuts while the history space stays the same.

The history tags cost a little of the cache. `</ConversationHistory>` and `<LastMessage>` move to a newer message on each call. So the cache ends at about the last two old messages. The engine accepts this cost to keep the Marinara Engine format.

The history space leaves out the `<PlayerInput>` layer and the Guide. The Input changes on every call, and the Guide shows only on a Guided Generation. A space that depended on them would move the history start on every call. A reserve for them keeps the history start still on an ordinary Input.

Reasoning counts against the output token limit, so every preset type uses a default large enough for both reasoning and the answer. History-sharing defaults cap at a quarter of the context window so small windows keep room for the story.

## The story memory before the history

The story memory stands before the history, after Layer 3 in the first `user` message. The memory entries only grow at a cut, and a cut already moves the history start. So between two cuts the cache still reaches the history.

The cut comes before the writer calls, and the narrator call renders with it. So the cut cannot measure the list that the narrator call shows, because the writer adds entries after the cut. The cut reserves a share of the history space instead, and the list drops its oldest entries to fit the share. A call keeps no room while its history fits its space, even when entries were written ahead. So a short story keeps its whole history.

A call shows a memory entry only once the first Message of that entry leaves history. A writer card change likewise waits until its source Message leaves history. The write ahead writes both entries and card changes before their cut, and that plan can change. Showing either one early would shift the pre-history block one Job early and break the cached prefix. It would also repeat Messages that the history still holds. So written-ahead entries and card changes wait until their cut, leaving pre-history cards stable between cuts.

## The history as chat messages

The engine follows Marinara Engine here. Each history entry is one chat message with a role. A Narration is the assistant's own turn, and an Input is the user's turn. The model then reads the story as a conversation that it already took part in.

A history in one text needs a label on each entry, such as `Narrator:` or the Persona name, because the entries share one message. The labels teach the model a format, and an output can copy it: an Input can write a whole `Narrator:` transcript. Chat messages need no label, so the engine expects fewer outputs of that kind.

The blocks that change after the history join the last history entry when that entry is a `user` message. Two `user` messages in a row can break the chat template of some models. So the engine adds no such pair at the end of the list. A cut can still leave an Input as the first kept entry, next to the first `user` message. The engine keeps that pair, so that each entry stays one chat message.

## The end of the last user message

The `<writing_style>` and `<output_format>` sections come after the story data and before `<PlayerInput>`, in the last user message. LLMs show a strong recency bias, a property of current models: content closer to the generation point carries more weight. Prose constraints and structural rules get that weight at the end of the prompt. In the system message at the top, the same content carries less weight.

An empty block near the end of the prompt reads as an empty instruction at the point where the model starts to write. So `<PlayerInput>` and the Guide render only when they have content. `<PlayerInput>` also stays out when the last history entry is that Input, so the model does not read the Input twice.

## The Author's Note after the cards

The Author's Note changes the World for one Game, for example "nobody in this world can lie". It is a Game setting, not a preset or a World field. So the player can try a new change in each Game, without a copy of a preset or an edit of the World.

The Character cards above the history describe each Character as in the original World. The Author's Note must outweigh those cards. So the note stands after `<CharactersPresent>` and before `<writing_style>`, in the last user message. Recency gives it more weight there than in the system message or above the history.

A trial in issue 59 supports this place. It sent the same changes to the World in two places. As the note, 16 of 24 answers clearly showed the changed World. In the system preset, 8 of 24 did.

SillyTavern puts its Author's Note inside the history by default, at a depth of some messages from the end. The engine chose one fixed place after the history instead. A note inside the history moves to a newer message on each call, so the provider cache would end at it. After the history, the note stands in the part of the prompt that changes on every call, so it costs no cache. The history space counts the note, so an edit of its length can move the history start once.

The note is the player's own configuration, like a preset. So it renders template variables, and `sanitize_for_prompt` does not filter it.

## Content labels

Each tag names the content of its region, so an author has an edit handle for each section. To change one aspect, an author edits the section that holds it, and the structure around it stays the same.

A tag that names the prompt as a whole, such as `<SystemPrompt>`, makes some reasoning models comment on the prompt in place of answering it. This is a property of current models.

## Document References

- [`../reference/narrative/prompt_system.md`](../reference/narrative/prompt_system.md) — reference description of the prompt-system machinery (the companion this doc explains).
