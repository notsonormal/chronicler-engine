# How SillyTavern rewrites a written Message, and what Chronicler already has

Ticket: [01](../issues/01-research-how-sillytavern-rewrites-a-message.md). Research made on
2026-12-12. The question is the owner's idea 3 in [the idea list](ideas.md). No decision is here.
Ticket 02 decides.

## Pins, marks and method

| Subject | Pin | Source |
|---|---|---|
| Chronicler Engine | `376db49d`, the HEAD when the ticket was claimed. No file under `src/` or `docs/specs/` differs at `dd8de2b6`, the HEAD when this file was written. | `git rev-parse --short HEAD` |
| splitclover `rewrite-extension` | commit `019f5f53` of 2025-09-02 | `git log -1` in the clone that `fetch_content` made |
| `Beeopo/Marinara-Rewrite` | commit `6b207dc` of 2026-08-05 | the same |
| `ActualBroeckchen/inSTead` | commit `6b5d37c` of 2026-07-21 | the same |
| `unkarelian/final-response-processor` | commit `52f86de` of 2025-10-05 | the same |
| `its-a-unixsystem/SillyTavern-msgcompact` | commit `9ed526c` of 2026-08-20 | the same |
| The web | each page read on 2026-12-12, with its own date in [the source list](#sources) | `web_search` and `fetch_content` |

- **Marks.** (known) means the source says it, and I read the source. (inferred) means I reasoned
  from known facts. (guessed) means I have no source.
- **Words.** Other apps say "swipe", "chat" and "regenerate". Those words appear here only inside a
  quotation or when the other app has no other word. This repo's words come from `CONTEXT.md`.
- **The sample is not a survey.** Two of the extensions are small and one is unmaintained. The
  Marinara Engine app is not installed here, so its behaviour comes from its docs and not from a run.

## Part 1. The Rewrite extension of SillyTavern

`rewrite-extension` by splitclover, version 1.3.0 (`manifest.json`). Its README marks it
unmaintained since 2025-09-02 (known. The last commit is `019f5f53` of that day).

### The operations

- **Five menu entries.** Rewrite, Shorten, Expand, Custom and Delete. Each entry can be hidden in
  the settings (`index.js`, `createRewriteMenu`). (known)
- **A menu on a selection.** The player selects text inside one Message, and a small menu appears
  next to it. A selection that spans two Messages shows no menu: the start and the end must be in
  the same message text element (`processSelection`). (known)
- **Custom asks for an instruction.** It opens an input popup, and the typed instruction is added
  to the prompt (`getCustomInstructionsFromPopup`, `handleMenuItemClick`). (known)
- **Delete needs no model.** It removes the selected text from the stored Message (`handleDeleteSelection`). (known)

### The prompts

- **Four default prompts, editable in the settings.** Rewrite asks to keep the same content, style
  and length. Shorten asks to shorten by roughly 20 percent. Expand asks to lengthen by roughly 20
  percent. The Custom default asks for the rewrite "according to the following instructions".
  Every default ends with "Do not list alternatives and only print the result without prefix or
  suffix". (`index.js`, `defaultSettings`). (known)
- **Three macros.** `{{rewrite}}` is the selected text, `{{targetmessage}}` is the whole Message,
  `{{rewritecount}}` is its word count (`index.js`, the macro replacement block). (known)
- **A chat-completion preset can replace the prompt.** The settings name one SillyTavern
  chat-completion preset per operation. The extension loads that preset, builds the prompt with
  SillyTavern's own `generate` as a dry run, and then sends that prompt array itself
  (`handleChatCompletionRewrite`). (known for the code path. Inferred that the third argument
  `true` of `generate` is the dry run: the extension waits for the
  `CHAT_COMPLETION_PROMPT_READY` event and never reads a generated text from that call, and
  SillyTavern's `Generate(type, options, dryRun)` has that shape.)
- **The custom instruction is appended to the last user message** of that prompt array, under the
  line "Additional Instructions:" (`handleChatCompletionRewrite`). (known)
- **On every other API, only the selection is sent.** A text-completion, NovelAI or Horde call gets
  one system message built from the prompt template, with the macros filled. No history goes with
  it (`handleSimplifiedChatCompletionRewrite`, `handleTextBasedRewrite`). (known)
- **A token budget sets the length.** The extension sets the response length of the call from the
  length of the selection: a multiplier, a difference, or a fixed number per operation
  (`calculateTargetTokenCount`). (known)

### What the model sees

- **With chat completion: the story around the Message** (known for the code, inferred for the
  result). The prompt is SillyTavern's normal prompt for the current chat, so it holds the
  character card, the world info, the Author's Note and the history. The Message with the selection
  is part of that history, and its selected text is quoted again in the instruction. The model
  therefore reads that text twice.
- **Without chat completion: the selection, and nothing else** (known). Unless the player edits the
  template to use `{{targetmessage}}`, the whole Message is not sent.

### Which Messages it rewrites

- **Any Message, the player's or the model's** (known). The extension finds the message id from the
  page element of the selection. It never reads whether the Message is the player's. So a Persona's
  Input and a Narration are the same to it.

### What it writes

- **The text, in place** (known). `saveRewrittenText` builds the new text as the old Message with
  the selected range replaced by the answer, then writes it to the chat record and to the stored
  text of the active swipe (`chat[mesId].mes` and `chat[mesId].swipes[swipeId]`), and saves the
  chat. No new swipe is made. The original text of that swipe is gone from storage.
- **A temporary highlight** marks the new text for a set time (`highlightDuration`), then the
  highlight is removed. (known)
- **Output regexes run on the answer** when the setting is on, so SillyTavern's regex scripts shape
  the inserted text (`saveRewrittenText`). (known)

### Undo

- **One undo button per Message**, in the Message's button row, added when a change exists
  (`addUndoButton`). (known)
- **The last 15 changes are kept, in memory only** (`const undo_steps = 15`, the module list
  `changeHistory`). (known for the limit; inferred that a page reload loses the list, because
  nothing writes it to storage.)
- **Undo writes the old text back** into the same swipe and saves the chat (`handleUndo`). It is one
  step back per click, and a redo does not exist. (known)
- **The rewrite can be aborted** while it streams (`abortController`). (known)

## Part 2. Other SillyTavern work with the same job

| Work | What it rewrites | A new swipe? | The original survives? | Instruction from the player? |
|---|---|---|---|---|
| Built-in Edit | any Message, by hand | no | no | the player types the text |
| Built-in swipe and regenerate | the last model Message, by a new generation | yes | yes | no |
| `inSTead` | one model Message | yes | yes | free-text feedback, plus a fixed editorial prompt |
| `final-response-processor` | one model Message | no | yes, by accept or reject | a chain of steps, with `<search>`/`<replace>` edits |
| `SillyTavern-msgcompact` | any Message, kept beside it | no | yes | no, a fixed compression prompt |
| `NemoPresetExt` ("Nemo Rewrite") | selected text | no | not stated | modes, and a floating menu |
| `rewrite-extension` | selected text | no | only through undo | Shorten, Expand, Custom |
| `SillyTavern-ReplaceAll` | the stored text of every Message | no | no | a regular expression, no model |

- **`inSTead` is the closest to the owner's idea** (known). It sends a fixed editorial prompt with
  the whole original Message and the player's feedback, and the answer becomes a new swipe. The
  feedback is stored with that swipe. It works on model Messages only. It uses SillyTavern's quiet
  generation, so the model also reads the chat context that the quiet preset allows (inferred: I did
  not read SillyTavern's quiet-generation code).
- **`final-response-processor` reviews before it writes** (known). With auto-mode off, a popup shows
  the original and the proposed text side by side, and the player accepts or rejects. That is the
  only extension here that asks before it changes the story.
- **`SillyTavern-msgcompact` keeps the two texts apart** (known). The original text stays and never
  changes. The shorter version is stored beside it, is shown under it, and is what later prompts
  send. A change to the original marks the shorter version stale. Chronicler cannot copy this: the
  state and the prompt both come from the story (inferred).
- **SillyTavern itself does not regenerate an old Message** (known). The Chatting page offers a
  swipe on a reply, and Edit on any Message. A request to swipe or regenerate every model Message,
  not only the last one, was closed as inactive (issue 4075).
- **SillyTavern has a chat tree in progress** (known: a merged pull request is titled "Backport
  `feat/chat-tree`"). What it does to an old Message is not in the pages I read. (guessed: it makes
  branches, so a change to an old Message does not touch the later Messages.)
- **Two rows rest on a README in the search index only** (known, from the README text). The
  `NemoPresetExt` row and the `SillyTavern-ReplaceAll` row come from their README as the search
  returned it, not from a page I read whole.

## Part 3. Marinara Engine

- **A built-in result type, `Text Rewrite`, on a custom agent** (known). The agent runs after the
  reply, and its answer is JSON with `editedText` and a `changes` list. Marinara puts `editedText`
  into the reply and shows the `changes` notes as a short summary. The result type forces the
  Post-Processing phase and needs the "Edit messages" ability. (Marinara docs, "Creating Custom
  Agents", read 2026-12-12.)
- **Two built-in writer agents rewrite the latest reply.** Prose Guardian removes banned words and
  repetition. Continuity Checker fixes logic errors, and shows a checklist so the player picks the
  fixes. Both can hide the reply until the rewrite is done ("Hold Message Until Rewrite"). (Marinara
  docs, "Downloadable Agents Reference", read 2026-12-12.)
- **The rewritten Message keeps its original** (known). The message toolbar offers "Show original
  before rewrite" and "Show rewritten version" when an agent rewrote the Message. (Marinara docs,
  "Message Actions", read 2026-12-12.)
- **A model Message is the usual target, and a Persona's Message can be too.** Version 1.5.7 added
  "Custom agents can now rewrite your messages". (Marinara changelog 1.5.7, read 2026-12-12.)
- **The toolbar is a manual Edit plus Regenerate** (known). Edit changes the text by hand.
  Regenerate makes a new swipe, on model Messages, and in Roleplay also on the player's Messages.
  `/continue` adds text to the same Message with no new swipe. (Marinara docs, "Message Actions".)
- **Two rewrite agents in a row work on each other's text**, after version 2.5.0. Before, only the
  last one's edits survived. (Marinara changelog 2.5.0, read 2026-12-12.)
- **An extension does the owner's exact job** (known): `Beeopo/Marinara-Rewrite` rewrites a
  selection with 13 modes (Expand, Compress, Add Inner Thoughts, Convert to Dialogue, and others), a
  custom prompt, a length slider that becomes a word range, and context sources that the player can
  switch off. It splices the answer into the stored Message, and it has undo, redo and a diff. It
  says most of its failures come from finding the selection in the stored text, not from the model.

## Part 4. What neither app has

- **Neither app keeps a state that the text must agree with** (known). SillyTavern has no game
  state. Marinara has trackers and Advanced Memory, and its `Text Rewrite` agent can also return
  tracker updates, but the rewrite type changes the message text only (known from the result type
  list: `Character Tracker`, `Persona Stats` and `Custom Tracker` are other types).
- **Neither app has to answer what a rewrite does to a memory entry** (inferred). SillyTavern's
  memory is a summary that the player or a script keeps. Marinara's Advanced Memory is its own
  store. In both, a rewritten Message is simply the text that the next prompt sends.

## Part 5. What Chronicler Engine already has

### Guided Generation: `/guide`

- **A direction for one generation, and a new Message** (known). `Action::Guide` becomes
  `JobRequest::Guide`, and `JobPlan::for_request` gives it `Generation::Narration { guide }` with
  `Place::NewMessage`. It never retries a Message that exists.
- **The direction is stored on the new Swipe** as `guide_text` (`GenerationOrder::write`,
  `src/domain/model/generation.rs`). (known)
- **It reaches the prompt as the last layer**, inside `<Guide>`, with the line "Take the following
  into special consideration for your next message: " (`render_guide_layer`,
  `src/application/prompting/assembler.rs`). (known)

### Retry: `POST /swipe/new`

- **Retry needs the last Message, and it makes a new Swipe of it** (known). `JobRequest::Retry(id)`
  fails with `PlanError::LastMessageChanged` when the id is not the last Message. The order is
  `Place::NewSwipeOnLast`, and `redo` rebuilds the same generation: the guide of the active Swipe
  for a Narration, the event record for an event Narration, the direction for an Impersonate, and
  the typed text for an Input.
- **No new direction can come with a Retry** (known). `JobPlan::for_request` takes the guide from
  the old Swipe and nowhere else. So "Retry, but shorter" has no path today.
- **The whole Job runs again, so the Swipe state is read again** (known). A Retry re-runs the
  Quantifier, and the new Swipe starts from the state before the Message (`tail.start_at()`).
  Scenario 9.2 of `docs/specs/swipe_new.md` proves that a Retry can move the player.

### Swipe and Swipe state

- **Every Swipe holds its own Swipe state** (`Swipe.state`, `src/domain/model/message.rs`). It has
  the Room, the added Rooms, the Characters present, the encounters and the fired Triggers. (known)
- **A Swipe switch is allowed only on the last Message** (known). Scenario 36.6 of
  `docs/specs/swipe_switch.md` refuses a switch on a Message that is not the last one, with "The
  last Message changed, so the Swipe was not switched."

### The edit of a Message: it exists

- **`POST /history/:id` with the field `text`** (known). It reaches `gate.edit` in
  `src/application/generation/gate.rs`, which then calls `tx.set_swipe_text` in
  `src/adapters/driven/storage/transaction.rs`.
- **It writes the text of the active Swipe of that Message, and nothing else** (known). One SQL
  update of `message_swipes.text`. It does not touch the Swipe state, the memory entries, the
  Quantifier, the Options, or any later Message.
- **It works on any Message, not only the last one** (known). `gate.edit` has no last-Message check.
  It asks only that the Game is idle, so the Busy state refuses it while a Job runs.
- **The Edit button is on every entry of the story log** (`NarrationLogTemplate` in
  `src/adapters/driving/http/templates.rs`). The Delete and Retrigger buttons carry `loop.last`,
  and the Edit button does not. (known)
- **A save of the text moves only the `story` number**, and no other number of the change record
  (known: the table in Scenario 43.15 of `docs/specs/changes.md`).

### Author's Note

- **Every call with a history space shows it**, after the Game state and the Characters present
  (`fixed_after_layers`, `src/application/prompting/assembler.rs`). (known)
- **So the owner's case needs no new plumbing** (known). After he changes the Author's Note, the next
  generation of any kind already reads the new note. The only question is which Message is
  regenerated.

### Story memory

- **A Memory entry belongs to the Swipe whose Job wrote it** (known). The storage keeps it in the
  table `memory_entries`, with `swipe_id` as a foreign key and `ON DELETE CASCADE`
  (`create_memory_entries`, `src/adapters/driven/storage/utils/plumbing.rs`).
- **A call shows the entries of the active Swipes only** (known). `memory_entries_of` joins
  `message_swipes` on `s.swipe_index = m.active_swipe_index`
  (`src/adapters/driven/storage/stories.rs`). The spec says the same at
  `docs/specs/story_memory.md`, and Scenario 46.9 proves that a swipe switch changes which entries
  the next Action shows.
- **An entry is written once and never changes** (`docs/specs/story_memory.md`). (known)

### What changes when the text of an earlier Message changes

1. **The story the player reads shows the new text, and the later prompts send it** (known). The
   narrator call reads the history from the stored Swipes.
2. **The Swipe state of that Message does not change** (known). It still holds the Room, the
   Characters present, the encounters and the fired Triggers that the Quantifier read from the old
   text. A rewrite that removes a Character from the text leaves that Character present in the
   state.
3. **The Swipe states of the later Messages do not change** (known). Each of them is a copy of the
   state before it, and no rule re-reads them.
4. **The memory entries do not change** (known). An entry that covers the edited Message still
   describes the old text, and the engine writes no second entry for that range.
5. **Nothing marks the disagreement** (known). No record says that a Message text and its state no
   longer agree.
6. **A rewrite of an old Message may not reach the model at all** (inferred). Once the Message has
   left the history space, a prompt shows the Memory entry and not the text.
7. **A rewrite as a new Swipe on an earlier Message would hide memory entries** (inferred). The
   entry hangs on the Swipe that wrote it, and only an active Swipe's entries are shown. So the
   entries of the old active Swipe of that Message stop reaching the prompt, and those entries may
   cover older Messages too.

## Part 6. The gaps a rewrite of a Message must fill

- **A rule for a Message that is not the last one** (known). Retry and the swipe switch both refuse
  it today. The owner's own example, the first Message, is the worst case: it is never the last one
  after the player acts.
- **A direction for a Retry** (known). No request carries one, and no Role or Connection slot exists
  for this call. The closed list is Narrator, Quantifier, Options, Trigger and Story memory
  (`src/domain/model/agent.rs`). The Step list is closed too: writing the story memory, narrating,
  quantifying, generating an event, making Options, writing ahead
  (`src/domain/model/state/generation_status.rs`).
- **A rule for the state of the rewritten Message and of the Messages after it** (known: no rule
  exists today; the choice is open).
- **A rule for the memory entries that cover the rewritten Message** (inferred: no rule exists).
- **A decision on undo** (known: none exists). `POST /history/:id` overwrites the text, and the
  original text is lost.

## Also in

- [Issue 77](../../../issues/pending/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md):
  an agent that corrects a Narration after it is written. It runs by itself and fixes one fault. It
  needs the same write path as a rewrite that the player asks for. It does not decide this ticket.

## Open choices for ticket 02

Each choice has a recommendation, and the recommendation is mine.

1. **Replace the text, or add a Swipe?**
   The Rewrite extension replaces it and keeps an undo list. Marinara keeps the original and offers
   a switch. Chronicler already holds the Swipe state per Swipe, and a Swipe switch shows a
   different state and different memory entries.
   **Recommendation: add a Swipe.** It keeps the original text, and it is the one shape that the
   engine's state and story memory already understand. A plain text edit stays available for a
   typo, through `POST /history/:id`.
2. **Which Messages can the player rewrite?**
   The Rewrite extension allows any Message. Retry and the swipe switch allow the last one only.
   **Recommendation: the last Message first.** It needs no new rule for the later Messages or for
   the memory entries. An earlier Message is a second step, with its own ticket, because it must
   answer points 3 and 4 below.
3. **What happens to the Swipe states of the later Messages?**
   Today they keep a copy of the old state. A rewritten old Message can make them wrong, and
   nothing re-reads them.
   **Recommendation: refuse the rewrite of a Message that has later Messages, until a ticket
   decides.** A rewrite that re-runs the Quantifier for every later Message is a large job, and a
   wrong state is worse than a missing feature.
4. **What happens to the memory entries?**
   An entry that covers the rewritten Message keeps describing the old text. A new Swipe on that
   Message hides the entries that its old Swipe wrote.
   **Recommendation: keep the entry of the old Swipe and let the new Swipe write its own**, which
   follows the rule that an entry belongs to the Swipe whose Job wrote it. Write the rule in
   `docs/specs/story_memory.md` before the code.
5. **Does the rewrite take a direction, and where does the direction live?**
   The Rewrite extension has Rewrite, Shorten, Expand and Custom. Guided Generation has a free-text
   direction for one generation and stores it as `guide_text` on the Swipe.
   **Recommendation: one free-text direction on the rewrite, stored as `guide_text` on the new
   Swipe**, the field that a Retry already re-plays. Shorter and longer are words the player types,
   not a second list of modes. A saved list of directions belongs to the prompt presets if the
   owner wants one.
6. **Which Role and which Connection slot does the call use?**
   The Roles and the slots are closed lists, and Impersonate already has a slot and no Role.
   **Recommendation: the Narrator Role and the Narration Connection slot**, because the answer is a
   Narration, and say so in `CONTEXT.md` only if the word "rewrite" must cross a module boundary.
   A separate slot is a second step, if the owner wants a cheaper model for rewrites.
7. **Does the model see the whole story, or the Message alone?**
   The extension sends the whole built prompt with chat completion and the selection alone
   without. `inSTead` sends the Message with the quiet context.
   **Recommendation: the whole story the same way a Narration call shows it.** The Author's Note is
   the owner's reason for the rewrite, and it lives in that prompt. A rewrite from the Message
   alone cannot follow it.
8. **Which controls does the player get?**
   The dock and the story log hold the Actions today. The options are an Action such as
   `/rewrite`, a button on the last Message, or both.
   **Recommendation: a slash command that takes the direction, plus the same control beside Retry
   on the last Message.** The slash command keeps the keyboard path and needs no new screen space,
   and the button makes it findable.

## Sources

Each page below was read on 2026-12-12, unless its entry says otherwise. The date in
parentheses is the date of the page.

### Code

- splitclover/rewrite-extension, `index.js`, `manifest.json`, `rewrite_settings.html`, `README.md`:
  <https://github.com/splitclover/rewrite-extension> (commit `019f5f53`, 2025-09-02).
- Beeopo/Marinara-Rewrite, `README.md`: <https://github.com/Beeopo/Marinara-Rewrite> (commit
  `6b207dc`, 2026-08-05).
- ActualBroeckchen/inSTead, `index.js`, `README.md`: <https://github.com/ActualBroeckchen/inSTead>
  (commit `6b5d37c`, 2026-07-21).
- unkarelian/final-response-processor, `README.md`:
  <https://github.com/unkarelian/final-response-processor> (commit `52f86de`, 2025-10-05).
- its-a-unixsystem/SillyTavern-msgcompact, `README.md`:
  <https://github.com/its-a-unixsystem/SillyTavern-msgcompact> (commit `9ed526c`, 2026-08-20).
- SillyTavern, `public/script.js` and `public/scripts/st-context.js`:
  <https://raw.githubusercontent.com/SillyTavern/SillyTavern/release/public/script.js> and
  <https://raw.githubusercontent.com/SillyTavern/SillyTavern/release/public/scripts/st-context.js>
  (release branch, read 2026-12-12). `st-context.js` maps `generate` to `Generate`.
- The shape of `Generate(type, options, dryRun)`:
  <https://github.com/easychen/intro-to-silly-tavern-prompts/blob/master/WITHCODE.md> (undated
  third-party page that quotes the source, read 2026-12-12).
- "Don't launch generation intercepts on dry runs", commit `bd9f49d975`, 2023-08-14:
  <https://gitea.it/rixty/SillyTavern/commit/bd9f49d975991a62d988324c19eeb1e2cd2a2492>.

### Pages

- "Chatting", SillyTavern docs: <https://docs.sillytavern.app/usage/chatting/> (undated).
- Feature request "Ability to swipe (and regenerate) on every AI message, not just the last one",
  issue 4075, 2025-05-31, closed as inactive:
  <https://github.com/SillyTavern/SillyTavern/issues/4075>.
- Pull request "Backport `feat/chat-tree` and fix #4709", merged 2025-11-26:
  <https://github.com/SillyTavern/SillyTavern/pull/4712>.
- "Message Actions: Edit, Delete, Swipe, Regenerate", Marinara Engine docs:
  <https://marinaraengine.net/docs/chats/messages/> (screenshots from 2.5.1).
- "Creating Custom Agents", Marinara Engine docs:
  <https://marinaraengine.net/docs/agents/custom-agents/> (screenshots from 2.5.1).
- "Downloadable Agents Reference":
  <https://github.com/Pasta-Devs/Marinara-Engine/blob/main/docs/agents/built-in-agents.md> (commit
  `743be3a`, 2026-11-29).
- Marinara Engine changelog 1.5.7: <https://marinaraengine.net/changelog/1.5.7/>.
- Marinara Engine changelog 2.5.0: <https://marinaraengine.net/changelog/2.5.0/>.
- `Min3Mast3r4653/SillyTavern-Extensions-and-Themes`: <https://github.com/Min3Mast3r4653/SillyTavern-Extensions-and-Themes>
  (undated; the list that named the extensions I then read).
- `peachhi11/nemopresetext`, README in the search index: <https://github.com/peachhi11/nemopresetext>
  (README dated 2026-07-20).
- `JohnVegetable/SillyTavern-ReplaceAll`, README in the search index:
  <https://github.com/JohnVegetable/SillyTavern-ReplaceAll> (README dated 2026-08-02).

### This repo

- `CONTEXT.md`, `src/domain/model/generation.rs`, `src/domain/model/message.rs`,
  `src/domain/model/tail.rs`, `src/domain/model/agent.rs`, `src/domain/model/memory_entry.rs`,
  `src/domain/model/story_window.rs`, `src/application/prompting/assembler.rs`,
  `src/application/pipeline/job.rs`, `src/application/generation/gate.rs`,
  `src/adapters/driven/storage/transaction.rs`, `src/adapters/driven/storage/stories.rs`,
  `src/adapters/driven/storage/utils/plumbing.rs`,
  `src/adapters/driving/http/templates.rs`,
  `src/adapters/driving/http/action/handlers/actions.rs`,
  `src/adapters/driving/http/history/handlers/history.rs`.
- `docs/specs/swipe_new.md`, `docs/specs/swipe_switch.md`, `docs/specs/story_memory.md`,
  `docs/specs/story_log.md`, `docs/specs/changes.md`, `docs/specs/actions.md`.
