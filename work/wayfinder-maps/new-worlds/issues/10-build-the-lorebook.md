# Build the lorebook

Type: build (AFK)
Status: claimed
Blocked by: 08

## Question

Build the lorebook that [ticket 08](08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) designed. Keyed Characters and lore entries load by key word or by a fired Trigger. A loaded entry goes into the story where it loads and stays there. After a history cut, it comes back if the kept story still names it. The Swipe state holds the list of loaded entries. A Trigger gets a list of entries to load, an optional event Narration, and a Region as its place. A Scenario lists the Triggers already fired at its start.

## Context

- **The plan** is [lorebook-build-plan.md](../assets/lorebook-build-plan.md). The owner's plan-review decisions of 2026-12-17 are its Section 6 and override the rest.
- **The design** is the Answer of ticket 08. Words are from `CONTEXT.md`.
- **It starts after two builds on [the Characters and Personas map](../../character-and-persona-editor/map.md)** that change the same code (owner's order, ticket 08, decision 9):
  - [Build the stored shape and the Trigger ids](../../character-and-persona-editor/issues/03-task-build-the-stored-shape-and-trigger-ids.md) moves Triggers to the World and gives each a key.
  - [Build the card structure and the view of each call](../../character-and-persona-editor/issues/10-task-build-card-structure.md) adds the card block and `secrets`.
  - Both were claimed on 2026-12-16. Write this ticket's survey of the code (what exists, the callers to update) when both are merged; written now, it would be stale.
- **Left to this build** (ticket 08, Answer): the file layout of lore entries and Character modes in a World; the text that marks a loaded entry in the story; whether the story memory writer, Impersonate and Options read loaded entries; the data checks; the form of the log for [ticket 09](09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md). The plan review asks the owner where a choice changes what the player gets.
- **Checks.** A change of the prompt assembly needs its seam cases. A change of `src/application/pipeline/job.rs` or `src/application/generation/gate.rs` runs `/verify-gate`. A trial with paid calls needs the owner's yes. The real check is play of The PK Girl World, which this map builds next.
- **Docs.** `CONTEXT.md` (Region, lore entry, keyed and always-on entries, key word), the World schema, the prompt docs, and Part 1 of [notes for writing a World](../assets/notes-for-writing-a-world.md).

## Output

The change on a branch, with tests, seam cases and docs, ready for the owner's approval to merge.
