# Prompt System

`internal/application/prompt` is pure and does no I/O. `prompt.AssembleWithCut` builds the prompt of Narration, event Narration, Impersonate, Draft, Options and Objective check calls. The Quantifier and the Story memory writer each build their own prompt of two messages.

No outgoing model call holds a Markdown image: `calls.Recorder` removes images from the messages of every Role before it calls the provider.

Every character of an assembled prompt belongs to one `prompt.Part`, headings and XML wrappers included. The messages are built from the parts, so the two cannot drift.

## Layers

`prompt.AssembleWithCut` builds ten layers, which follow the Prompt Manager of SillyTavern. The messages go out in this order:

1. The `system` message: layer 0.
2. The first `user` message: layers 1 to 3 and, before any history cut, the keyed `<LoadedLore>` entries and `<ObjectiveStarted>` blocks of the opening. `<StartPremise>` of the active opening Swipe follows when it is not blank. After a history cut, `<StoryMemory>` and its `<LoadedLore>` block follow.
3. The history: one message for each kept entry, each followed by the `<LoadedLore>` blocks anchored at it.
4. The suffix: layers 5 to 9. It joins the last message when that is a `user` message, and is a `user` message of its own otherwise.

| Layer | Name | Content |
|---|---|---|
| 0 | System | `<Role>` and `<Instructions>` |
| 1 | Character Cards | `<CharacterCards>`: every always-on Character, with Secrets, example dialogue and relationships |
| 2 | Player | `<Persona>`. On Impersonate and Draft of an Input it holds only Secrets, relationships and example dialogue |
| 3 | World Info | `<WorldLore>`: the World name, the description and every always-on Lore entry |
| 4 | History | One message per entry, plus its `<LoadedLore>` blocks |
| 5 | Game State | `<GameState>`: the current Room |
| 6 | Characters Present | `<CharactersPresent>`: names in Character id order, or `nobody`. Omitted on Options, Impersonate and Draft of an Input |
| 7 | Author's Note, Objective and Nudge | `<AuthorsNote>`, then `<Objective>` (the `Direction` of each current Objective), then `<Nudge>` (one line for each due nudge Trigger) |
| — | Post-history splice | `<WritingStyle>` and `<OutputFormat>` of the preset |
| 8 | Player Input | `<PlayerInput>`. Omitted when blank or equal to the last kept entry |
| 9 | Guide | `<Guide>`, on a Guided Generation |

Every card list is in Character id order. An event Narration call has `<Event>`, with the Trigger direction, in place of layers 8 and 9. If the Trigger names a keyed Character who is not yet prompted, the call includes that Character card after history. A Draft call has `<Rewrite>`, with the current text and the chat, in place of layers 8 and 9. An Options call has an optional `<Direction>` and a closing line in place of them. An Objective check call ends with its `<ObjectiveCheck>` question. Narration, event Narration, Impersonate, Draft and Options calls carry one fixed sentence on dramatic irony near the end.

## Presets and Narrator Modes

Each Narrator Mode has a Mode default for each of the five preset kinds: System, Quantifier, Objective check, Impersonate and Options. A Game takes those defaults when it starts in a Mode or switches to it. A preset that a Mode uses must allow that Mode.

A World can name a System Prompt Preset in its `system_preset` field. When a Game takes its settings from that World in the World's own Narrator Mode, its System preset is the World's preset instead of the Mode default, while the other four presets still come from the Mode default. A World's preset must exist, be a System preset and allow the World's Narrator Mode. When the named preset is absent, the engine does not silently fall back: the New Game form shows "(missing) <id>" and starting the Game says the preset was not found.

## Prompt Blocks by Call

| Call | `<Objective>` | `<Nudge>` | Objective blocks in history | Start premise | Author's Note | Story frame and Writing style | Card & Player changes | History |
|---|---|---|---|---|---|---|---|---|
| Narration | Yes | Yes | Yes | Yes | Yes | Yes | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| event Narration | Yes | Yes | Yes | Yes | Yes | Yes | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Impersonate | No | No | No | Yes | Yes | Writing style only | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Draft of a Narration | Yes | Yes | Yes | Yes | Yes | Yes | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Draft of an Input | No | No | No | Yes | Yes | Writing style only | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Options | No | No | No | Yes | Yes | Writing style only | Card changes cut-gated; Player changes un-gated | Whole, with the cut capped at the Messages that Memory entries cover |
| Quantifier | No | No | No | When Message 1 is in `Recent` or is `Latest` | No | No | Applied, no cut gate | Up to 4 recent Messages and latest |
| Objective check | No | No | Yes | Yes | Yes | Story frame only | Card changes cut-gated; Player changes un-gated | Whole, with the cut capped at the Messages that Memory entries cover |
| Story memory writer | No | No | No | When `Leaving` holds Message 1 | No | Yes | Card changes cut-gated, asks for changes; Player changes un-gated | Leaving Messages only |

The Story frame and Writing style column describes the built-in presets. In a call that renders a preset, a field appears only where the preset holds `{{story_frame}}` or `{{writing_style}}`. The built-in Options and Impersonate presets may use from `<StartPremise>` only what that note says the Persona knows.

Objective blocks in history are `<ObjectiveStarted>` and `<ObjectiveEnded>`.

## Lorebook and Loaded Entries

A World's Lorebook marks each Character and Lore entry as `always_on` or `keyed`. A Character that it does not mark is `always_on`. A keyed Character with no configured keys has its first name and full name as keys. An always-on Character can have key words too: they load nothing. Matching ignores case and runs of whitespace, and matches whole words only. The Quantifier gets the other key words of a Character as its tags, so that it can recognise a Character whom the story only describes.

A loaded entry is anchored at one Message. The keyed entries of a Swipe state come from four sources:

- **Game start**: what `story.NewOpening` finds present or named, anchored at Message `0`.
- **The player's text**: a typed Input, a Guide direction or an Impersonate direction. A direction anchors at the Message before the new one.
- **A generated text**: the saved reply anchors at its own Message.
- **A Trigger or a new current Objective**: the `Loads` of the Trigger, or what the `Direction` of the Objective names, without its `Material`. A repeating Trigger holds its loads until it stops matching.

A key word never moves an existing anchor. A Trigger moves it to the current Message only when the old anchor has left the kept history and no repeating Trigger holds the entry.

`<LoadedLore>` puts keyed Character cards before Lore entries. An always-on Character card lists relationships only to always-on Characters and to partners outside the World, such as the Persona. A loaded keyed card also lists relationships to the keyed Characters loaded before it or in the same block. An entry renders after the Message that anchors it. After a history cut, an entry that the `<Opening>`, the Start premise, a shown Memory entry or a repeating Trigger holds moves up to follow `<StoryMemory>`. The other entries from before the cut follow the first kept Message that names them, or the last kept Message when only the Guide or Impersonate direction names them.

## Objective Blocks

The start and the end of each Objective stand in the history, after the Message at which it happened, so the text above a block never changes. Calls that speak for the player (Options, Impersonate and Draft of an Input) omit both blocks.

- `<ObjectiveStarted>` names the Objective and holds the keyed Lore entries of its `Material`, also without a key word that names them. A `Material` entry that is always on, or not in the Lorebook, adds nothing here.
- `<ObjectiveEnded>` names the Objective and its status, `done` or `skipped`. A start and an end at the same Message stand in that order.

A start at the start of the Game stands after `<WorldLore>` and the opening `<LoadedLore>`. After a history cut, a start before the kept history comes back only while the Objective is current and has keyed `Material`, and an end before the kept history is not shown. An entry that a block holds counts as prompted.

## History Cut and Story Memory

The history cut drops the oldest Messages in blocks when the history does not fit its space. That space is what the context window of the Connection leaves for it, capped by the Max history of the Connection. `<StoryMemory>` then stands in for them, with the `<Opening>` text and the Memory entries, oldest first.

**Hold-back gate.** A Memory entry is shown only when its first Message has left the kept history, and a Card change of the Story memory writer only when its source Message has left it. A Player change applies at once. A Player change covers the earlier Card changes of its field, and a later Card change applies on top of it.

Options and Objective check calls cut only Messages that a Memory entry covers, and start no Story memory writer.

## Sanitization

The server replaces `{{user}}` with the Persona name in the text that the player sends, before it stores it (`games.Service.ExpandUser`). In `<PlayerInput>`, `<Direction>` and a Rewrite `<Request>`, `prompt.SanitizeForPrompt` replaces every remaining `{{...}}` block with `[FILTERED]`. History entries, `<AuthorsNote>` and `<Objective>` are not sanitized. `<AuthorsNote>` and `<Objective>` expand template variables. Prompt assembly escapes XML angle brackets in text placed inside XML tags and double quotes in XML attributes, without altering stored story text.

## Document References

- [Prompt System Design](../explanation/prompt-system.md): the reasons for the order, the block cut and the hold-back gate.
