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

## Progress (handoff note, 2026-12-17)

- The build is complete on branch `new-worlds/integration` (pushed to `origin`). It holds Slice 1 `9f44c156`, Slice 2 `1f4275f3`, Slice 3 `8eb6d2b1`, the final-review fixes `0725372a`, and the comment cleanup `896fdb50`. The full gate passed at `896fdb50`.
- `main` moved again, with the gate split of issue 97 among other changes, so a second merge of `main` into the branch is in progress. When it is done and green, ask the owner for approval to merge into `main`. After the merge: set `Status: resolved`, rename the heading below to `## Answer`, add the map's Decisions-so-far line, and update the wiki page `work/wiki/work-streams/new-worlds.md`.

## Answer (draft, final once merged into main)

Built on `new-worlds/integration`, in three slices plus a final review pass, with the owner's plan-review decisions of 2026-12-17 ([the plan](../assets/lorebook-build-plan.md), Section 6).

- **World data.** An optional `lorebook.json` beside `world.json` holds the lore entries and each Character's mode and key words. A Character the lorebook does not list is always on. A keyed Character with no key words uses her first and full name. A Room belongs to a Region of the map, and an added Room joins the Region of the Room the Persona came from. A Trigger can load a list of entries, can name a Room or a Region, has an optional event Narration, and names a Character only to count meetings. A Scenario lists the Triggers already fired at its start. A keyed Character listed among a Scenario's starting Characters loads at the Opening. `validate_data.py` fails on broken references and warns on likely mistakes. Migration 52 adds the two new columns.
- **Loading.** An entry loads when a key word appears as a whole word in the Input, a steering text or a saved reply, or when a matching Trigger lists it. Every matching Trigger loads its list. Only one event Narration is written per Action. The Swipe state holds each loaded entry with the real Message id where it loaded, so a Retry, a Swipe switch or a deleted Message undoes the load. A Trigger re-anchors an entry only when the old anchor is outside the kept history.
- **Prompt.** A loaded entry goes into the Narrator's story right after its Message, in a `<LoadedLore>` block with the header `Added to the story here:`, and stays there. The start of the prompt stays byte-identical across turns. After a history cut, the entries that the Opening or the story memory names, or that a repeating Trigger holds, come back in one block headed `Still active from earlier in the story:`. An entry that the kept story, the Input or a steering text names comes back at that point. An always-on card lists relationships only to always-on Characters. A loaded keyed card lists them to always-on Characters and to the Characters loaded with or before her. Impersonate, a Draft of an Input, and Options read the same cards and lore as the Narrator. The Story memory writer still reads every card.
- **For ticket 09.** Each completed Narration and event Narration records the keyed entries that its text names but its prompt did not hold. The view of each call shows them as a count badge that is not an error. The engine also logs a `tracing` event.
- **Docs.** `CONTEXT.md` (Region, Lorebook, Lore entry), the schemas, the specs, the prompt, agent, storage and game-flow reference docs, and Part 1 of [notes for writing a World](../assets/notes-for-writing-a-world.md).
- **Checks.** Each slice had one review and passed the full gate. The whole branch had Standards, Spec and Documents reviews. The gate model check (`/verify-gate`) took the short path each time: no hold, transaction boundary or step order changed. No paid LLM calls were made. The real check is play of The PK Girl World ([ticket 11](11-build-write-the-pk-girl-world.md)).
