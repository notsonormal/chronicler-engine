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
  - How The PK Girl uses all of this, from [the dossier](../assets/pk-girl-dossier.md) and the areas that ticket 07 names.
- **Ticket 07 and this ticket inform each other.** Ticket 07 names the areas, the Characters of each area and what each act holds. This ticket designs the mechanism. Either can run first.

## Grilling notes

**Round 1 (owner, 2026-12-16, an lplan of ten proposals).**

Accepted:
- **2. A Region is an area:** a group of Rooms that shares lore and Characters. One level, no areas inside areas. A Room the Quantifier adds joins the Region the Persona was in. `CONTEXT.md` gets "Region" with the build.
- **6. The World says how each of its Characters loads,** next to its Triggers. The card holds only who she is. Lore entries live in the World. Key words default to her first name and full name.
- **7. Rooms: no change.** The narrator sees only the current Room. The Quantifier keeps seeing every Room name. A Room the Persona may not enter yet is a locked Room of [the optional game rules map](../../game-rules/map.md).
- **8. A Scenario lists the Triggers already fired at its start.** Its reason in round 1 was story spans, which round 2 reopens.
- **9. Build order:** Trigger keys ([Characters and Personas, ticket 03](../../character-and-persona-editor/issues/03-task-build-the-stored-shape-and-trigger-ids.md)), then the card block ([ticket 10](../../character-and-persona-editor/issues/10-task-build-card-structure.md), held), then the lorebook, then The PK Girl World. The lorebook does not wait for [the keyed-mode probe](../../character-and-persona-editor/issues/09-prototype-keyed-mode-probe.md); play of The PK Girl checks the same questions.
- **10. Secrets** live in a Character's `secrets` field, or in a lore entry for a secret of a place or of the story. A Trigger's direction stages the moment it comes out.

The owner's notes on the open proposals:
- **1 (one loading rule).** Laurie is always on and knows R.O.S.A., so R.O.S.A. must be in the prompt whenever she is. SillyTavern loads an entry that another loaded entry names (recursion), and R.O.S.A. leads to Octal, then to Katryn. The story should know more than the player; that is normal. Do not overthink it. Because of the cache, a loaded entry should be added into the story at the point it loads ("this entry was added, so now the story knows it"), not into a block at the start.
- **3 (story points as fired Triggers, "from" and "until").** Not sure. When a Trigger fires, its event Narration writes what happened into the story, and the story memory keeps it. That is story, not lore: "Laurie is taken" needs no lore entry.
- **4 (Region key words load a place just before).** Not sure. A Character introduced by an event needs her card in the prompt before the event Narration is written; lore entries likewise. Perhaps Triggers that introduce lore entries. Or: when a Narration names something that has a lore entry not in the prompt, rewrite the Narration with that entry, using the Rewrite that already exists.
- **5 (lift the hold on the card block).** Asked what the card block is.

**Round 2 (owner, 2026-12-16, six proposals, numbered 11 to 16).**

Accepted:
- **13. No story spans.** What happened is story, and the history and the story memory carry it. An entry has no "from" and no "until". Decision 8 keeps its place for a new reason: a Scenario that starts later lists the earlier one-time Triggers as fired, so that they do not fire again.
- **16. Lift the hold on [ticket 10](../../character-and-persona-editor/issues/10-task-build-card-structure.md) and build the card block before the lorebook.**

The owner's notes on the open proposals:
- **11 (a loaded entry goes into the story and stays until the history cut).** After a cut, always-on Characters come back. A secondary Character comes back only if what stays still refers to her: if the kept Messages say "met with Katryn" and her card is gone, "Katryn" means nothing to the model and it makes things up.
- **12 (chaining with no limit).** Not that far: Laurie names R.O.S.A., R.O.S.A. names Octal, Octal names five more, and the whole cast loads, because every entry of a story names the others. SillyTavern limits the depth. Laurie loads R.O.S.A.; R.O.S.A. loads Octal only once the story itself names R.O.S.A.; Octal loads Katryn only once the story names Octal.
- **14 (a Trigger loads its Character and what its direction names).** A Trigger that loads entries is useful: a Region loads lore entries and Characters, and a Trigger could too; a Region is an automatic Trigger. A direction's words are not enough: if Katryn's event has her talk about Octal and Octal is not loaded, the event Narration makes things up. So a Trigger may load a Character and several lore entries, then write its event.
- **15 (check after writing, and Rewrite once).** Better to avoid a Rewrite. A Rewrite needs its own prompt and its own detection, a key word can match where the entry makes no sense, and the Rewrite may change a little, everything or nothing.

**Round 3 (owner, 2026-12-16, proposals 17 to 20).**

- **The owner's rule for this design.** Keep the logic simple, even if it is not exactly what he wants, and change it after play. He is brainstorming: a rule that sounds right when he says it can become a jumbled mess in the code. Play may show that chaining is wanted, or not. Some needs are met by marking an entry always on, such as R.O.S.A.
- **18 (chaining one step).** Too complex for now, by the rule above.
- **19 (a list of entries on each Region and each Trigger).** Find the simplest way in code to load story elements. Keep the rules in the World's configuration, not in fixed levels of the engine: a Trigger can load entries based on a Region, so a Region needs no loading rule of its own.
- **20 (no automatic Rewrite in the first build).** The fix gets its own ticket so that it is not lost: [ticket 09](09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md). He thinks a fix is almost certainly needed, and wonders whether it is a use of Jev. The first build logs each case.
- **17 (what comes back after a history cut).** No comment.

## Output

The design, written under `## Answer`, detailed enough to write the build ticket for the lorebook.
