# Grilling: how lore, Characters and Rooms enter the prompt, by word, place and story point

Type: grilling
Status: claimed
Blocked by: 06

## Question

What does Chronicler's lorebook hold, and when does each part of a World enter the prompt? Extend the design of 2026-12-05, which loads only by word, to loading by place and by story point, so that a World with several areas and many secondary Characters can work. The PK Girl is the case.

## Context

- Read [the map](../map.md) first: its Notes "The lorebook", "A lorebook design exists" and "Engine work". Words are from `CONTEXT.md`. Use `/grilling` and `/domain-modeling`.
- **The owner's description (2026-12-16).** A lorebook holds information that enters the prompt only when it is relevant, for two reasons: the context size, and what the story needs now. The third act's information is not needed in the fourth.
  - **By place.** Information about a place enters when the Persona is in that place, or just before. When the Persona enters a new area, the Characters who belong there should already be in the context, so that the narrator knows them when they appear. Before that, they stay out. In The PK Girl, the information, the secondary Characters and the Rooms of R.O.S.A.'s base should not enter until the Persona goes there.
  - **Secondary Characters.** A World with many secondary Characters needs lorebook behaviour to bring each one into the story when needed.
  - **Events.** Triggers or events could bring a Character into the story at the right point, even before the Persona has met her.
  - **Rooms.** The Rooms of an area follow the same principle.
- **The design to start from (known, decided by the owner on 2026-12-05).** The Answer of [Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md). In short: two modes, always on and keyed. A keyed Character or lore entry enters only when one of its keys appears as a whole word in the Input or the last 2 Messages. A keyed Character stays while present and for 4 Messages after the story last names her. Always-on text that names a keyed Character loads her. A Trigger loads its Character for its event Narration. The form of a lore entry was fixed there; its build waits "when the world facts are decided or a World needs one". The card's `secrets` field (from [Decide the structure of a Character card](../../../_closed/long-term-memory-and-state/issues/10-card-structure.md)) is always seen by the narrator, under "Secrets (dramatic irony)". None of this is built (known: no keys and no `secrets` in `data/schemas/character.schema.json` at `35dc7ebd`).
- **Related tickets on other maps. The design must agree with them.**
  - [Probe the keyed mode of a Character](../../character-and-persona-editor/issues/09-prototype-keyed-mode-probe.md): it stays on its map (owner, 2026-12-16), and its result feeds this design.
  - [Build the card structure and the view of each call](../../character-and-persona-editor/issues/10-task-build-card-structure.md): it adds `secrets`. It has been on hold since 2026-12-05.
  - [Decide where a Trigger lives](../../character-and-persona-editor/issues/15-grilling-where-a-trigger-lives.md): it moves Triggers from the Character card to the World.
  - [The optional game rules map](../../game-rules/map.md): its "one format for when and then" covers conditions for Triggers, endings and meters. A condition on place or story point here must fit that format.
- **What the engine does today (known, [notes for writing a World](../assets/notes-for-writing-a-world.md), Part 1).** Every Character's name and summary line enter every narrator call (`<KnownCharacters>`). Only the current Room's description reaches the narrator, but the Quantifier sees every Room name on every call. A Region reaches no model call. Room exits are unused. A Trigger fires on the number of times the Persona has met one Character, sometimes in one Room.
- **Questions to settle** (the order may change with the owner's answers):
  - What can load an entry: a word, a place (a Room or an area), a story point (a Trigger fired, an act), or a mix.
  - What an area is: a Region with its own lore, Characters and Rooms, or something else. This would give Regions a job.
  - What "just before a place" means: the next area, a Room the Persona is heading to, or an event.
  - What a story point is, and how an event brings a Character in before the Persona meets her.
  - What the Quantifier and the other calls see of Rooms and Characters outside the current area.
  - Where lore entries live in the data files.
  - How The PK Girl uses all of this, from the dossier `assets/pk-girl-dossier.md` (written by ticket 06) and the areas that ticket 07 names.
- **Ticket 07 and this ticket inform each other.** Ticket 07 names the areas, the Characters of each area and what each act holds. This ticket designs the mechanism. Either can run first.

## Output

The design, written under `## Answer`, detailed enough to write the build ticket for the lorebook.
