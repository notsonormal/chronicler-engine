# Build the card changes

Type: task (AFK)
Status: claimed
Blocked by: 03, 10

## Question

Build the card changes of one Game: the writer inside the memory writer's call at the history cut, their storage against the Character and the Swipe of that Game, and their read into the prompt.

## Context

- **Moved (owner, 2026-12-06).** This ticket was ticket 27 of [Long-term memory and state](../../../_closed/long-term-memory-and-state/map.md), which is closed. It was blocked there by [Measure the card change writer on a stored story](../../../_closed/long-term-memory-and-state/issues/24-card-change-writer-measure.md), which is resolved, and by the card structure build, which is [Build the card structure and the view of each call](10-task-build-card-structure.md) in this map. The wait for [Build the stored shape of the Swipe state and the Trigger ids](03-task-build-the-stored-shape-and-trigger-ids.md), stated below, is now on the `Blocked by:` line too.
- **The design** ([Decide what a card change of one Game holds and who writes it](../../../_closed/long-term-memory-and-state/issues/07-card-change.md), Answer). A change replaces a passage that is no longer true, or adds a relationship line. It holds role, situation, goals, relationship lines (the Persona included) and secrets, only from a scene she took part in. The author's text and every change stay in the version history of the card in that Game. A person's edit belongs to the Game.
- **The measurement and the owner's go** ([Measure the card change writer on a stored story](../../../_closed/long-term-memory-and-state/issues/24-card-change-writer-measure.md), Answer). The joint call, its faults, the facts the build needs beyond [Decide what a card change of one Game holds and who writes it](../../../_closed/long-term-memory-and-state/issues/07-card-change.md), and the hold-back rule for a change.
- **The card form** ([Build the card structure and the view of each call](10-task-build-card-structure.md)). It fixes the fields a change can replace, the `secrets` field and where the cards sit in each call. This build waits for it.
- **The write ahead** ([Write the story memory after the response](../../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md), Answer). The memory writer runs after the response, and an entry shows once its first Message has left the history.
- **The stored shape of a Game's cards.** [Characters and Personas in the dashboard](../map.md) decides that a Swipe state stores Character ids, not cards, and gives each Trigger a stable id. This build waits for [its build task](03-task-build-the-stored-shape-and-trigger-ids.md).
- **The tool.** [`card_changes.py`](../../../_closed/long-term-memory-and-state/assets/card_changes.py) and its tests in [`card-change-writer/`](../../../_closed/long-term-memory-and-state/assets/card-change-writer) hold the apply rules and the two-try rule as measured.
- **The view.** The view of the card changes in the dashboard is a separate prototype, with `/impeccable`.

## Output

The build, test first, with its check trial that reads the cards after each cut.

## Build notes

- **Prompt layout (parent approval, 2026-12-17): Option A.** Keep `<CharacterCards>` at the top of the memory writer's prompt (preserving the [card structure spec](10-task-build-card-structure.md) and the `story_memory` contract), and keep the `<Cards>` block (changeable fields only for Characters plus the Persona) above the card-change rules at the bottom, as in `card_changes_joint_v2.json`. Reason: keeps ticket 10's contract and keeps the writer on the measured prompt shape from ticket 24; cost is small and the check trial tests it.
- **Try-2 refusal in the joint call (parent approval, 2026-12-17).** When a card change fails validation on try 1, retry the joint call once. If try 2 still fails only on card changes while the memory `entries` are valid, keep the valid `entries`, drop `card_changes` (leaving cards unchanged), and record the refusal `error_message` on the try-2 `llm_messages` row.
- **Persona relationships (parent approval, 2026-12-17).** Render `Relationships:` on `<Persona>` blocks only when non-empty, leaving prompts byte-identical when empty.
- **Check trial (owner approval, 2026-12-17).** Ran the `100`-Cycle `redmist_julian` check trial against OpenCode Go (`deepseek-v4.1-flash`): see [the card changes trial report](../assets/card-changes-trial.md).
