# Map: Rewrite a Message

Labels: wayfinder:map
Status: open

## Destination

The player can rewrite the last Message by talking about it in the Rewrite panel, and use the Draft he likes as a new Swipe. The map closes when its three tickets are resolved. The owner must also have used the panel to refit an opening Narration to a new Author's Note.

## Notes

- **Origin.** [Decide how the player rewrites a written Message](../future-states/issues/02-decide-how-the-player-rewrites-a-message.md), ticket 02 of the future-states map. The owner made every decision below in one planning session on 2026-12-12. The design needs several steps, so it moved into a map of its own, as `docs/agents/issue-tracker.md` asks of a standing map.
- **The owner's use.** After he adds a new style or twist to the Author's Note, he rewrites the opening Narration to fit it. He also wants to shorten, lengthen, or rewrite any last Message from a typed request.
- **Why a conversation and not one request.** The owner sees the panel as a first step towards a wider discussion of changes to the whole story ([future-states idea 4](../future-states/assets/ideas.md)). That discussion is not built here.
- **Research.** [research-rewrite-a-message.md](../future-states/assets/research-rewrite-a-message.md): how the SillyTavern Rewrite extension, `inSTead` and Marinara Engine rewrite a Message, and which parts of Chronicler a rewrite touches.
- **Code facts the design rests on** (as of 2026-12-12):
  - The opening Narration is the World's text, not a model's (`opening_message`, `src/domain/model/utils/opening.rs`). A Retry of it writes a new opening and throws the World's text away.
  - A Retry writes a fresh text without seeing the old one. It takes the `/guide` direction from the active Swipe (`JobPlan::redo`, `src/domain/model/generation.rs`).
  - Retry and the Swipe arrows work on the last Message only (Scenario 36.6 of `docs/specs/swipe_switch.md`).
  - A memory entry belongs to the Swipe whose Job wrote it, in its own table (`memory_entries`, `src/adapters/driven/storage/utils/plumbing.rs`). Only the entries of active Swipes reach a prompt.
  - After a Narration, the Game rules can fire a Trigger, which adds an event Narration (`update_state`, `src/application/pipeline/job.rs`).
- **Planned words.** "Rewrite" and "Draft" go into `CONTEXT.md` with the first code that uses them, as its rule for planned terms asks. Until then they are defined here:
  - **Rewrite**: asking the narrator, in the Rewrite panel, for a new text of the last Message that keeps what happens in it.
  - **Draft**: a text that a Rewrite writes. It becomes a Swipe of the Message only when the player uses it.

## Decisions so far

- [Write the Rewrite spec](issues/01-task-write-the-rewrite-spec.md): the scenarios are in three files. These are [rewrite.md](assets/spec/rewrite.md) (section 47), [browser_rewrite.md](assets/spec/browser_rewrite.md) (section 48) and [story_memory-changes.md](assets/spec/story_memory-changes.md). A Swipe made from a Draft gets copies of the old Swipe's memory entries. The owner fixed the closing block's wording, and the panel's writing, failed and refused states. The two corrections below came from this ticket.

- [Prototype the look of the Rewrite panel](issues/04-prototype-the-look-of-the-rewrite-panel.md): the owner picked look A ("Chat"), at half the width. Drafts show plain text by default, with a "Show changes" toggle on each Draft. The real-rewrites probe also replaced the closing block's instruction with a middle-ground wording (S3). It keeps untouched text on small edits, and allows full rewrites for tone or style.

- [Build Drafts and the use of a Draft](issues/02-task-build-drafts-and-the-use-of-a-draft.md): built on 2026-12-13. The engine, storage migration, HTTP routes, `docs/specs/rewrite.md`, `CONTEXT.md` and `/verify-gate` are in place. `#rewrite-request` stays outside the `rewrite-panel` part so screen polls never erase typed text.

- [Build the Rewrite panel](issues/03-task-build-the-rewrite-panel.md): built on 2026-12-13. Look A ("Chat") runs in the Game tab with server-rendered word diffs, Stop during Draft Jobs, and `docs/specs/browser_rewrite.md` covered by Playwright tests.

The decisions below are all from the owner, 2026-12-12.

**What a Rewrite is**

- A Rewrite starts from the Message's current text. It keeps what happens and changes how it is told. It is a new action beside Retry. A Retry with a direction was rejected: it cannot shorten or lengthen a text, and on the opening Narration it throws away the World's text.
- Only the last Message can be rewritten. This covers the opening Narration before the first Action, and the latest Message at any time. An earlier Message would need rules for the Messages after it and for its memory entries.
- Narrations and Inputs can be rewritten. A Rewrite of a Narration uses the Narration Connection slot, and a Rewrite of an Input uses the Impersonate slot, as their Retries do.
- The model sees the whole story as a Narration call shows it. That is the Game's preset, the Author's Note, the Characters and the history before the Message. A Draft of a Narration uses the System preset, and a Draft of an Input uses the Impersonate preset. The System preset forbids the narrator to write the player's actions (corrected by ticket 01). A closing block holds the Message's current text and the chat so far. Its wording is fixed in code, as the `<Guide>` block's is. The opening Narration does not appear twice: the story memory block already shows it.
- Every request is free text, and a request is required. There are no fixed choices such as Shorter or Longer.

**The Rewrite panel**

- A Rewrite button on the last Message opens the Rewrite panel. There is no slash command: the owner finds slash commands awkward for actions he uses often.
- While the panel is open, it takes the place of the picture sidebar (the Room picture and the Character portraits). The story log and the panel share the width. Closing the panel brings the sidebar back.
- The panel is a small chat. It opens with the Message's current text. The player types a request, and the model answers with a Draft. A comment asks for a new Draft that revises the last one.
- Only the last Draft has Swipe arrows, which give another Draft from the same point. This is the rule of the story log, where only the last Message has them. Every Draft has a "Use this" button.
- Drafts stay in the panel. Only a Draft that the player uses becomes a Swipe of the Message, so the original text stays as a Swipe. The pencil edit stays for typos.

**Jobs**

- Writing a Draft is a Job. While it runs, the Game is busy: the status line shows it, Stop works, and the player cannot send an Action.
- Using a Draft works like a Retry whose text is already written. The Draft becomes the active Swipe at once. Then the Quantifier and the Game rules run, while the Game is busy. Then new Options are made, if Options are on and the Message is a Narration. A used Draft of an Input leaves the Options as they are, as a Retry of an Input does (corrected by ticket 01). The owner's reason: the Quantifier does not hold up the rewrite on screen. It only stops the next Action for a moment.
- A Draft used on a typed Input skips the Quantifier, as the Retry of a typed Input does. A Draft used on an Impersonate Input runs it.
- If the Game rules fire a Trigger, an event Narration follows. The Message is then no longer the last one, so the panel says so and writes no more Drafts.
- The panel stays open after a Draft is used, and marks that Draft.
- A Swipe made from a Draft copies the `/guide` direction, or the Impersonate direction, of the Swipe it came from. A Retry then behaves as it does on the original Swipe. The requests in the chat never reach a Retry.

**Storage**

- The chat has its own table, with one row for each request or Draft, linked to the Message. Deleting the Message deletes its chat. The Message and its Swipes get no new fields: the owner does not want the Message to become a document store.

**Scope**

- The panel is built for one Message now. The chat is linked to the Message it is about. A later discussion of the whole story may link a chat to something else and reuse the panel.

## Not yet specified

- **The phone layout.** Desktop comes first, as for the rest of the dashboard.

## Out of scope

- A Rewrite of a Message that is not the last one.
- The pencil edit's silent mismatch: an edit changes the text, but not the Room, the Characters present or the memory entries. This is a separate question (owner, 2026-12-12).
- A review or discussion of the whole story: [future-states idea 4](../future-states/assets/ideas.md).
- Fixed requests such as Shorter and Longer, and a prompt preset for the closing block. These are for later, if the owner types the same requests often.
