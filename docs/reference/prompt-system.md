# Prompt System

## Overview

`internal/application/prompt` is a pure package (no I/O, no clock) that builds prompts for Narration, event Narration, Impersonate, Draft, Options, and Objective check calls. An Impersonate or a Draft of an Input uses the `Impersonate` preset; an Options call uses the `Options` preset; an Objective check uses the `Objective check` preset; every other call uses the `System` preset.

The Quantifier (`quantifier.Input.Prompt`) and Story memory writer (`prompt.BuildStoryMemoryWriterPrompt`) construct their own two-message prompts outside `prompt.AssembleWithCut`.

No outgoing model call contains a Markdown image. `calls.Recorder.Complete` runs `prompt.RemoveImages` (and `prompt.RemoveImagesWithParts` when prompt part spans are tracked) on every Role's messages before calling the provider.

## Layered Prompt Architecture

`prompt.AssembleWithCut` builds ten layers mapped from SillyTavern's Prompt Manager, with a post-history splice of `<WritingStyle>` and `<OutputFormat>` before the input/guide/closing layers. Every card list renders in Character id order.

Narration, Impersonate, Draft, and Options calls all include the fixed dramatic-irony closing sentence: on Narration and Impersonate calls it follows `<PlayerInput>` and `<Guide>`; on Draft calls it precedes `<Rewrite>`; on Options calls it sits between `<Direction>` and the Options closing line.

Prompt messages are emitted in this order:

1. **System message**: Layer 0.
2. **First `user` message**: Layers 1–3. Before any history cut, it also holds keyed `<LoadedLore>` entries anchored at opening and, except on calls that speak for the player, any opening `<ObjectiveStarted>` blocks. When the active opening Swipe carries a non-blank Start premise, `<StartPremise>` sits next, right after opening Objective blocks and before `<StoryMemory>`. It is counted in `fixedTokens` and stays present on Retry or Draft of Message 1. After a history cut, `<StoryMemory>` and any post-cut `<LoadedLore>` block follow `<StartPremise>`.
3. **History messages**: one `ports.Message` per kept history entry (Layer 4), with any `<LoadedLore>` block anchored at that entry appended after it (placed on the `user` message when adjacent, or as a standalone `user` message when separating assistant messages).
4. **Suffix**: Layers 5–7, the post-history splice, and Layers 8–9 (or `<Rewrite>` / `<Direction>` + Options closing line). If the last kept message is a `user` message, the suffix appends to it; otherwise it forms one final `user` message.

| Layer | Name | Message | XML / Content |
|---|---|---|---|
| 0 | System | `system` | `<Role>` and `<Instructions>` (with built-in fallback role for empty `Options` presets) |
| 1 | Character Cards | first `user` | `<CharacterCards>` for every always-on Character (after active Card changes and Player changes), with Secrets, relationships to always-on Characters (and non-World partners such as the Persona), and example dialogue |
| 2 | Player | first `user` | `<Persona>` card (after active Card changes and Player changes). On Impersonate and Draft of an Input, `<Persona>` includes **only** non-empty `Secrets`, `Relationships`, and `ExampleDialogue` (omitted if all three are empty) |
| 3 | World Info | first `user` | `<WorldLore>` with World name, description, and every always-on Lore entry |
| 4 | History | one message per entry | Wrapped history entries plus per-entry `<LoadedLore>` blocks |
| 5 | Game State | last `user` | `<GameState>` current Room name and description |
| 6 | Characters Present | last `user` | `<CharactersPresent>` comma-separated names in Character id order, or `nobody`; omitted on Options, Impersonate, and a Draft of an Input |
| 7 | Author's Note, Objective & Nudge | last `user` | `<AuthorsNote>` and `<Objective>` (plan lead-in + the `Direction` of each current Objective, in World order), then `<Nudge>` (lead-in + one line per due nudge Trigger in World order, blank line between them). Each block is omitted when its text is absent; `<Objective>` and `<Nudge>` are omitted on Options, Impersonate, a Draft of an Input, and the Objective check |
| — | Post-history splice | last `user` | `<WritingStyle>` and `<OutputFormat>` from the preset |
| 8 | Player Input | last `user` | `<PlayerInput>` sanitized text; omitted when blank or identical to the last kept history entry |
| 9 | Guide | last `user` | `<Guide>` transient direction on Guided Generation; omitted on Impersonate, Draft, Options, or when blank |

On a Draft call, `<Rewrite>` (containing `<CurrentText>` and `<Chat>` with `<Request>`/`<Draft>` lines) replaces Layers 8 and 9. On an Options call, optional `<Direction>` (sanitized), the dramatic-irony sentence, and the Options closing line replace Layers 8 and 9. On an Objective check call, the `<ObjectiveCheck>` block (`objectivecheck.Question`) ends the prompt.

## Prompt Parts

`prompt.AssembleWithCut` builds every prompt as an ordered list of `prompt.Part` items and joins each message's parts into `Built.Messages`. Because `Built.Messages` comes directly from that list, the parts and the assembled messages cannot drift. `Built.DroppedMemoryEntries` holds any `story.MemoryEntry` items that `renderStoryMemoryFitParts` dropped to fit `MemorySpace`, and `prompt.InspectWithCut` returns the full `Inspection` (including parts, token usage, overlaid card metadata, and overflow details even when the prompt overflows). `views.Reader.Context` turns that inspection into the read-only forecast served by `GET /screen?parts=context` on the dashboard's Context tab.

When a Swipe-writing call runs, `calls.Recorder` removes images (`prompt.RemoveImagesWithParts`) and records structural `story.PromptPartSpan` byte lengths alongside `RawRequest` (omitting `RawRequest` and `RawResponse` when Stop storing prompts is enabled) while linking the resulting Swipe to its `LLMMessageID`. `views.Reader.ContextSent` and `GET /screen?parts=context&context_mode=sent` slice `calls.SentParts(rawRequest)` against those spans to render the last prompt sent on the Context tab, marking persistent parts whose current next-prompt text differs as `Changed since call`.

No prompt text sits outside `Built.Parts`. Headings, XML wrappers, and separators belong to part texts, so summing character counts across parts equals the character count of every message and of the assembled prompt.

## Prompt Blocks by Call

| Call | `<Objective>` | `<Nudge>` | Objective blocks in history | Start premise | Author's Note | Story frame and Writing style | Card & Player changes | History |
|---|---|---|---|---|---|---|---|---|
| Narration | Yes | Yes | Yes | Yes | Yes | Yes | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| event Narration | Yes | Yes | Yes | Yes | Yes | Yes | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Impersonate | No | No | No | Yes | Yes | Writing style only | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Draft of a Narration | Yes | Yes | Yes | Yes | Yes | Yes | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Draft of an Input | No | No | No | Yes | Yes | Writing style only | Card changes cut-gated; Player changes un-gated | Whole, cut to fit |
| Options | No | No | No | Yes | Yes | Writing style only | Card changes cut-gated; Player changes un-gated | Capped at stored Memory (`FirstUncovered`) |
| Quantifier | No | No | No | When Message 1 is in `Recent` or is `Latest` | No | No | Applied, no cut gate | Up to 4 recent Messages and latest |
| Objective check | No | No | Yes | Yes | Yes | Story frame only | Card changes cut-gated; Player changes un-gated | Capped at stored Memory (`FirstUncovered`) |
| Story memory writer | No | No | No | When `Leaving` holds Message 1 | No | Yes | Card changes cut-gated, asks for changes; Player changes un-gated | Leaving Messages only |

The Story frame and Writing style column describes the built-in presets. In a call that renders a preset, a field appears only where the preset holds `{{story_frame}}` or `{{writing_style}}`. The built-in Options and Impersonate presets may use from `<StartPremise>` only what that note says the Persona knows.

Objective blocks in history are `<ObjectiveStarted>` and `<ObjectiveEnded>`. A cut-gated card change applies only after its source Message leaves kept history (`story.CardChangesShownBefore`).

## Lorebook and Loaded Entries

A World's Lorebook marks each Character and Lore entry as `always_on` or `keyed`. Characters absent from `Lorebook.CharacterModes` default to `always_on`. A keyed Character with no configured keys defaults to `world.DefaultCharacterKeys` (first word and full trimmed name, or full name alone when single-word). An always-on Character can have key words too: they load nothing.

The Quantifier reads the key words other than the Character's first name and full name (`Lorebook.CharacterTags`) as the `tags` of that Character in `<AvailableCharacterIds>`, so that it can recognise a Character whom the story only describes.

Matching (`Lorebook.MatchingKeyedEntries`) is case-insensitive, collapses whitespace runs, and requires non-alphanumeric word boundaries on both sides.

Keyed entries enter a Swipe state's `LoadedEntries` map (mapping entry key to anchor `MessageID`) from four sources:

- **Game start**: `story.NewOpening` anchors at Message `0` each keyed Character that is present, and the keyed entries that the opening text, the Start premise, or the `Direction` of a starting Objective names (and Scenario starting state initializes Rooms, Characters present, encounters, fired Triggers, and the state of each Objective).
- **Before narration / save**: `jobsteps.loadedForCall` scans typed Input, Guided Generation direction, or Impersonate direction against the Lorebook in memory for the prompt; `SaveText` and `AddSwipe` persist Guided Generation/Impersonate direction matches anchored at the preceding Message and saved text matches anchored at the new Message.
- **Generated text save**: `SaveText`, `AddSwipe`, `AddEvent`, and `DraftUse` scan the saved reply text and anchor matches at that Message.
- **Trigger evaluation**: `rules.Apply` loads every matching Trigger's keyed `Loads` and what the `Direction` of each newly current Objective names, without its `Material`. Repeating Triggers add their loads to `HeldByRepeatingTriggers` until a later evaluation no longer matches.

Key-word scans never overwrite an existing anchor (`RecordIfAbsent`). Trigger loads keep an anchor that is still inside kept history or already held by a repeating Trigger across a cut; when an anchor is older than the cut floor (`keptHistoryFloor`) and not already held, the Trigger re-anchors it at the current Message.

`<LoadedLore>` renders keyed Character cards before Lore entries, each sorted by `LoadedEntryKey.Compare`. Always-on Character cards show relationships only to always-on Characters (and non-World partners like the Persona). Loaded keyed Character cards show relationships only to always-on Characters and keyed Characters loaded earlier or in the same block.

Before any history cut (`keptFrom == 0`), pre-opening entries render in `<LoadedLore>` right after `<WorldLore>`, and later entries render after their anchor Message. After a history cut, `postCutKeys` places entries matched in `<Opening>`, `StartPremise`, visible Memory entries, or `HeldByRepeatingTriggers` in `<LoadedLore>` right after `<StoryMemory>`. Remaining pre-cut entries render after the first kept Message that matches them, or after the last kept Message if matched by active steering text (`Guide` or `Impersonate` action).

## Objective Blocks

`prompt/objective_stream.go` places the start and the end of each Objective in the history, as `<LoadedLore>` is placed, so the text above a block never changes. Calls that speak for the player (Options, Impersonate, and a Draft of an Input) omit `<ObjectiveStarted>` and `<ObjectiveEnded>`. For all other calls, a block stands after the Message at which the Objective started or ended:

- `<ObjectiveStarted>` names the Objective and holds the keyed Lore entries of its `Material`, whether or not a key word names them. A `Material` entry that is always on, or not in the Lorebook, adds nothing here.
- `<ObjectiveEnded>` names the Objective and its status, `done` or `skipped`. A start and an end at the same Message stand in that order.

Before any history cut, a start at the start of the Game stands after `<WorldLore>` and the opening `<LoadedLore>`. After a cut, a start before the kept history comes back, under "Still active from earlier in the story", only while the Objective is current and has keyed `Material`; an end before the kept history is not shown. A keyed entry that a block holds counts as prompted, so a reply that names it is not recorded as naming an unprompted entry.

## History Formatting and Cuts

Each kept history entry is one chat message with no speaker label: Narration and event Narration use `assistant`, Input uses `user`, and legacy `System` uses `system`.

Wrapper tags frame kept history:

- `<ConversationHistory>` opens the first kept entry.
- `</ConversationHistory>` closes the second-to-last kept entry.
- `<LatestMessage>` and `</LatestMessage>` wrap the last kept entry.

A single kept entry gets only `<LatestMessage>` tags. When history is empty, the first `user` message carries `(No history yet - this is the start of the conversation)`; when Messages exist and none fit, it carries `(History truncated to fit context window)`.

`story.CutHistory` walks estimated entry token counts (4 runes per token rounded up, plus 4-token message overhead) in order. Whenever kept tokens exceed `HistorySpace`, it drops the oldest Messages down to 75% (`story.KeptAfterCutPercent`) of `HistorySpace`. `DropUntilFits` then binary-searches forward if rendered overhead (such as `<LoadedLore>` blocks) still exceeds `Budget.InputLimit()`.

`Budget.InputLimit()` subtracts a 256-token safety margin and `min(MaxOutput, MaxContext/4)` from `MaxContext`, with a floor of 512 tokens. `Budget.HistorySpace()` subtracts `systemTokens`, `fixedUserTokens`, and a reserve of `min(1024, MaxContext/8)`, then caps the result at `MaxHistory`.

`story.WriterCalls` batches uncovered dropped Messages into writer calls up to `prompt.MemoryWriterCallTokens` (`4000`) tokens each, capping one cut's total at `HistorySpace()`. A single Message larger than the limit is sent alone so Story memory never stalls.

## Story Memory and Card Changes

When a cut drops Messages (`len(unreserved.cut.Blocks()) > 0`), `ReserveCut` allocates half of the unreserved `HistorySpace` as `MemorySpace` (clamped to remaining room inside `InputLimit()`). `<StoryMemory>` contains `<Opening>` (first Message text) and `<MemoryEntries>` (oldest first). Oldest Memory entries drop until `<StoryMemory>`, post-cut `<LoadedLore>`, and any extra relationship-line tokens unlocked on later kept cards (`extraPartnerDeltaTokens`) fit within `MemorySpace`.

Only entries whose `FirstMessageID` is strictly less than the first kept Message id render (`story.MemoryEntriesShownBefore`). Writer Card changes follow the same gate (`story.CardChangesShownBefore` checks `SourceMessageID < cut`), and undone Card changes are skipped. Player changes have no cut gate and apply immediately alongside active Card changes in chronological order via `story.OverlayCards` (where each Player change covers earlier Card changes on that field, and later Card changes apply on top). Options and Objective check calls use `ReserveCutWithin` capped at `story.FirstUncovered` so they never drop uncovered Messages or invoke the Story memory writer.

## Section Definitions

| Section | Source | XML Tag | Message role |
|---|---|---|---|
| **Role** | Preset `Role` | `<Role>` | `system` |
| **Instructions** | Preset `Instructions` | `<Instructions>` | `system` |
| **Writing Style** | Preset `WritingStyle` | `<WritingStyle>` | `user` (post-history splice) |
| **World Writing Style** | World `WritingStyle` | `<WorldWritingStyle>` inside `<WritingStyle>` | `user` (post-history splice) |
| **Story Frame** | World `StoryFrame` | `<StoryFrame>` inside `<Instructions>` | `system` |
| **Output Format** | Preset `OutputFormat` | `<OutputFormat>` | `user` (post-history splice) |

## Single-User-Message Mode and Sanitization

When a Connection enables `SingleUserMessage`, `llm.WithWorkarounds` merges all prompt messages into one `user` message before sending: `system` messages get `[SYSTEM]`, `assistant` messages get `[ASSISTANT]`, `user` messages have no header, and empty messages are skipped.

On HTTP ingress (`action`, `action/check`, `history/{id}`, `rewrite`), `games.Service.ExpandUser` replaces `{{user}}` with that Game's Persona name. Inside `<PlayerInput>`, `<Direction>`, and Rewrite `<Request>`, `prompt.SanitizeForPrompt` replaces every remaining non-empty `{{...}}` block with `[FILTERED]`. History entries, `<AuthorsNote>`, and `<Objective>` are not sanitized; `<AuthorsNote>` and `<Objective>` expand template variables.

## Template Variables

`preset.Vars.Render` expands the World blocks first and renders their text like preset text, then fills the base variables. A non-empty Story frame becomes a lead-in line and `<StoryFrame>` block; a non-empty Writing style becomes `<WorldWritingStyle>`. An empty or blank World field expands to nothing and removes a standalone placeholder line and the blank line after it, leaving no tag, lead-in, or extra blank line:

| Variable | Value |
|---|---|
| `{{user}}` | Persona name (or `Player` when blank in Story memory) |
| `{{persona_description}}` | Persona `Description` |
| `{{persona_personality}}` | Persona `Personality` |
| `{{persona_background}}` | Persona `Scenario` |
| `{{narrative_perspective}}` | Game `Perspective` (`second` or `third`, default `third`) |
| `{{narrative_tense}}` | Game `Tense` (`present` or `past`, default `past`) |
| `{{option_count}}` | Options preset `OptionCount` (default `3`) |
| `{{response_length}}` | System preset `ResponseLength` text (`Flexible`, `Short`, `Moderate`, `Long`) |
| `{{story_frame}}` | World `StoryFrame` block (`Follow this World's story frame:` and `<StoryFrame>`) or nothing |
| `{{writing_style}}` | World `WritingStyle` block (`<WorldWritingStyle>`) or nothing |

## Prompt Presets and Token Limits

`internal/domain/preset` defines five preset types: `System`, `Quantifier`, `ObjectiveCheck`, `Impersonate`, and `Options`. Built-in presets are read-only; duplicates are editable. `Preset.Validate` requires at least one allowed mode (`novel` or `interactive_fiction`), rejects `ResponseLength` on non-`System` presets, requires `OptionCount >= 1` only on `Options` presets, and rejects `GenerationParameters.Custom` keys that collide with engine-owned keys (`model`, `messages`, `stream`, `max_tokens`) or typed fields (`temperature`, `top_p`).

Every call computes its **Output token limit** as `min(MaxOutputTokens, remainingContextRoom)`. Narration calls reserve up to `MaxContext / 4` via `Budget.InputLimit()` and fail with `*prompt.OverflowError` if the system prompt or trimmed prompt leaves no positive room. Fixed-prompt calls (Quantifier, Story memory writer) use `prompt.ClampedMaxTokens`.

## Related Documents

- [Prompt System Design](../explanation/prompt-system.md) — Rationale for caching order, block cuts, recency placement, and hold-back gates.
- [Narration System Reference](narration-system.md) — Connection slots, model transport, Narrator Mode, and Objective call matrix.
- [Agent System Reference](agent-system.md) — Quantifier, Objective check, Options, and Story memory writer prompt summaries.
