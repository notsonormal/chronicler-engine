# Prompt System Design

## The roles of a prompt

OpenAI-compatible chat APIs expect the `system` role to carry instructions and the `user` role to carry context. The preset's core directives therefore go into the `system` message, and the scene state goes into `user` messages.

## Shared assembly for story calls

Every narrator-style call, including the Objective check, shares `prompt.AssembleWithCut` ([Prompt Blocks by Call](../reference/prompt-system.md#prompt-blocks-by-call)). Voices, relationships, Secrets, and memory rules then stay consistent across protagonist replies, Rewrites, and offered Actions. Sharing one path also keeps a loaded lore entry from sitting under a post-cut heading before a cut drops its anchor Message.

Options and Objective check cap their history cut at Messages already covered by stored Memory entries (`prompt.ReserveCutWithin`) and start no Story memory writer call. That keeps them fast without hiding an uncovered Message. Story memory writer calls build a separate prompt with every World Character card whole, so scenes leaving history track every participant regardless of Lorebook loading mode.

## Prompt order for the provider cache

History is the largest part of the prompt and grows with every Cycle. Providers cache the beginning of a prompt up to the first changed token. The blocks before history must therefore stay stable from call to call, and the history start must move rarely.

Every card list renders in Character id order. An unstable order would break the cache at the first card and make identical setups diverge for reasons no author chose. The Character id is unique and stable inside a World, giving one deterministic order on every call.

Blocks that stay fixed during a story—always-on `<CharacterCards>`, `<Persona>`, and `<WorldLore>`—sit before history. Blocks that change with the Room—`<GameState>` and `<CharactersPresent>`—sit after history. A Room change or a Character entering or leaving therefore invalidates only the suffix after history, never moving or resending the Character cards. A call that speaks for the player (Options, Impersonate, and a Draft of an Input) omits `<CharactersPresent>`: it lists real names, and in a trial Options then used the name of a Character whom the Persona had not met.

Keyed entries load inline at the Message that introduced them rather than in Layer 1. Inserting a mid-story card or lore entry into Layer 1 would break the entire prefix cache. Always-on Character cards list relationships only to always-on Characters (and the Persona). Loaded keyed Character cards list relationships only to always-on Characters and keyed Characters loaded earlier or in the same block. A late Character load therefore never rewrites an earlier card block.

After a history cut, a post-cut `<LoadedLore>` block restores entries named in `<Opening>`, visible Memory entries, or active repeating Triggers right after `<StoryMemory>`. Because a cut already moves the history start, rebuilding that block costs no extra cache. Pre-cut entries matched inside kept Messages anchor at the matching kept Message instead of before the cut, and entries re-triggered after leaving kept history anchor at the current Message. Both rules preserve the cached prefix before that Message.

The history cut drops Messages in blocks down to 75 percent of the History space (`story.KeptAfterCutPercent`) whenever kept Messages exceed the History space. Dropping one Message per call would invalidate the cache at the start of history on every generation; block cuts hold the history start still between cuts.

The history wrapper tags cost a small amount of cache: `</ConversationHistory>` and `<LatestMessage>` shift forward to a newer Message on each call, ending the cache roughly two Messages from the tail. The engine accepts that cost to retain the Marinara Engine format.

The cut calculation leaves out `<PlayerInput>` and `<Guide>`. The player's Input changes on every call, and `<Guide>` appears only on Guided Generations. Including them in the cut size would shift the history start on ordinary Inputs.

Reasoning tokens count against the output token limit, so one Max output tokens value per Connection covers both reasoning and answer text. Each call sends the smaller of that value and the room left in the context window. A Narration reserves at most one quarter of the context window for its answer so small windows still keep room for story history.

## Story memory before history

`<StoryMemory>` sits before history, after Layer 3 (and any `<StartPremise>`) in the first `user` message. A Scenario's `<StartPremise>` stands outside `<StoryMemory>` and `<Opening>`. `<Opening>` holds only what the player read, while `<StartPremise>` holds what only the models see. Keeping `<StartPremise>` in the shared prompt lets the built-in Options and Impersonate presets use what that note says the Persona knows while treating the rest as narrator reference only. Storing the Start premise on the opening Swipe outside history keeps it present on a Retry or Draft of Message 1. Placing `<StartPremise>` before `<StoryMemory>` keeps it right beside Message 1 before a cut and right beside `<Opening>` after a cut. Counting it as fixed prompt overhead stops the story memory budget from trimming it away, and keyed entries named only in `<StartPremise>` stay loaded across cuts because the premise itself stays in the prompt alongside `<Opening>`. Memory entries grow only at history cuts, which already shift the history start, so between cuts the cache still reaches into history.

Because the cut runs before the writer calls, it cannot measure entries the writer has not produced yet. When a cut drops Messages, the cut reserves half of the unreserved History space for `<StoryMemory>` and post-cut `<LoadedLore>`. The renderer drops the oldest Memory entries until `<StoryMemory>`, post-cut `<LoadedLore>`, and any extra relationship lines unlocked on later kept cards all fit within that share. While history fits without any drop, no space is reserved—even if entries were written ahead—so short stories keep their full history.

A Memory entry is shown only after its first Message leaves kept history (`story.MemoryEntriesShownBefore`). A Story memory writer Card change obeys the same hold-back gate (`story.CardChangesShownBefore`), waiting until its source Message leaves kept history. Write ahead writes entries and Card changes early, and its plan can differ from the next actual Input. Showing either early would shift the pre-history prefix one Job early, break the provider cache, and duplicate Messages still present in history.

## History as chat messages

Each history entry is one chat message carrying its role: a Narration or event Narration is an `assistant` message, and an Input is a `user` message. The model reads the story as a conversation it already participated in.

Putting history into one flat text block would require speaker labels such as `Narrator:` or a Persona name on every entry. Those labels teach the model a transcript format that answers can accidentally echo. Separate chat messages need no speaker labels, reducing label-echo mistakes.

Post-history blocks join the last history entry whenever that entry is a `user` message. Two consecutive `user` messages can break the chat templates of some models, so the engine avoids creating such a pair at the end of the prompt. A history cut can still leave an Input as the first kept entry immediately after the first `user` context message; the engine keeps that pair so every history entry stays its own chat message.

## End of the last user message

`<WritingStyle>` and `<OutputFormat>` sit after the story data and before `<PlayerInput>` in the last `user` message. Current LLMs exhibit strong recency bias: instructions close to the generation point carry more weight than instructions far away in the `system` message.

An empty block near the end of the prompt reads like an empty instruction right before generation. `<PlayerInput>`, `<Guide>`, and `<Direction>` therefore render only when non-blank. `<PlayerInput>` is also omitted when the last history entry already holds that exact Input text, preventing the model from reading the Input twice.

## Author's Note after the cards

The Author's Note alters the World for a single Game (for example, "nobody in this world can lie"). It is a Game setting rather than a preset or World field so players can experiment per Game without duplicating presets or editing Worlds.

Character cards above history describe Characters as authored in the World. For the Author's Note to outweigh those cards, `<AuthorsNote>` sits after `<GameState>` and before `<WritingStyle>` in the last `user` message, where recency gives it greater weight than in the `system` message or above history. A controlled trial comparing the same World changes in both positions confirmed this effect: placed as the Author's Note, 16 of 24 responses clearly reflected the change, compared with 8 of 24 in the system preset.

SillyTavern places its Author's Note inside history at a fixed depth from the end, which shifts on every call and breaks provider caching at that depth. Placing it in the post-history suffix costs no cache because that suffix already changes on every call. The History space counts the note, so changing its length can move the history start once.

Because the Author's Note is player configuration rather than untrusted story input, it expands template variables and bypasses `prompt.SanitizeForPrompt`.

## Objective after the Author's Note

A World can supply Objectives that need each other, and each one whose needs have ended is current, so several can be current at once. A direction is pressure from the World and Characters toward the next beat. `<Objective>` sits immediately after `<AuthorsNote>` in the last `user` message so Character cards above history do not outweigh it, while the player's Author's Note still outranks the author's plan. Because it sits in the post-history suffix, it costs no prefix cache, and the History space accounts for it.

A direction may describe a later beat, so `<Objective>` carries a fixed lead-in telling the model that the event has not happened unless the story above shows it. That wording avoids naming a specific call kind because a Rewrite of a Narration reads the same lead-in.

Only current Objective directions appear, in World order. Waiting Objectives would make the narrator rush ahead; done or skipped ones are over. A call that speaks for the player (Options, Impersonate, and a Draft of an Input) omits `<Objective>`, `<Nudge>`, `<ObjectiveStarted>`, and `<ObjectiveEnded>`. Reading the author's plan or nudges there would give the Persona knowledge the Persona cannot have and turn the Persona into a tool of the plot. The Quantifier gets no Objective data, so planning prose does not add noise to spatial extraction. The Story memory writer omits Objectives so plans never read as facts. The [Prompt Blocks by Call](../reference/prompt-system.md#prompt-blocks-by-call) table lists the calls that receive each Objective block.

Because Objective directions are author data, they expand template variables and bypass `prompt.SanitizeForPrompt`.

## World Story frame and Writing style

Rules on how to narrate well stay shared in the System preset, and the built-in ones ask for a plain narrator. A World's Story frame sets the type of story. Its Writing style is for a World that wants another voice, and can stay empty. One shared preset then serves Worlds with different tones and forces no twists or dry humor onto a World where they clash.

Every call that reads the story receives both fields unless a reason excludes it, as the [Prompt Blocks by Call](../reference/prompt-system.md#prompt-blocks-by-call) table shows. The built-in Options and Impersonate presets get only the Writing style, because the Story frame can name what the player has not met yet. The Objective check gets the Story frame only: it writes no prose, so a voice cannot help it judge an outcome. The Quantifier gets neither, because broader narrative direction does not help its extraction of movement and Characters present.

## Content labels

Each XML tag labels one region of content so authors have a clear handle for editing a single section without disturbing the surrounding structure. The engine avoids wrapping the entire prompt in a single meta-tag such as `<SystemPrompt>` because reasoning models sometimes comment on the prompt structure instead of answering in character.

## Related Documents

- [Prompt System Reference](../reference/prompt-system.md) — Exact layers, per-call blocks, Lorebook rules, history cutting, sanitization, templates, and preset limits.
- [Narration System Reference](../reference/narration-system.md) — Connection slots, model port, Narrator Mode, and Objective call matrix.
- [Agent System Design](agent-system.md) — Why the Quantifier and Story memory writer use separate compact prompts.
