# Decide what a delete does to a card that saved Games use

Type: grilling (HITL)
Status: resolved
Blocked by: 01, 02

## Question

What happens when a person deletes a Character or a Persona that saved Games use?

## Context

- **Scope** (owner, charting round 1, Q2). A person can delete Characters and Personas.
- **Facts** (known, tree `06375654`):
  - Every Game of a World can meet every Character of that World. So a Character belongs to all the Games of its World, not only to the Games where it was present.
  - A Persona is fixed for the life of its Game (`CONTEXT.md`, Persona). Each call reads the Persona by `persona_key` (`src/adapters/driven/storage/worlds.rs:99`).
  - The memory entries and the story text name Characters by name, and they stay after a delete.
  - The World delete exists (`POST /worlds/:key/delete`, `docs/specs/worlds.md`). It refuses while the World has Games (`EngineError::WorldHasGames`).
  - A deleted seeded record stays deleted after a restart ([08](08-task-a-deleted-seeded-record-stays-deleted.md)).
- **Scenarios to test the answer on:**
  - A person deletes a Character that is present in the current state of a running Game.
  - A person deletes a Character that one Game's card changes hold (when [Build the card changes](11-task-build-card-changes.md) exists).
  - A person deletes the Persona of a saved Game.
  - A person deletes a free Persona that Games of two Worlds use, or a World Persona (2026-12-16: a World delete already takes its World Personas, and refuses while the World has Games).
  - A Retry of an old turn that had the deleted Character present.

- **A Trigger never names a Character its World lacks** (owner, 2026-12-16, [where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 4). A Character delete either refuses while Triggers name her, or deletes those Triggers with her. Decide which here.

## Open questions for the grilling

- For a Character: refuse while the World has Games, allow it and drop the Character from every Game, or retire it (hidden from new Games and kept for saved ones).
- For a Persona: refuse while a Game uses it, or retire it.
- What the dashboard says before a delete that touches saved Games.

## Output

The answer. It feeds the build tickets of the editor (map, Not yet specified).

## Answer

Owner, 2026-12-16, an lplan in two rounds. Proposals 1, 2, 4, 5 and 6 accepted in round 1. Proposal 3 (delete her Triggers with her) was rejected; the owner's rule replaced it in round 2. Facts it rests on: after [the stored shape](01-grilling-stored-shape-of-the-swipe-state.md) a Swipe state holds Character ids and a reader skips a missing one (its Answer 4); each call loads the Persona by key, and a missing one fails every call (`require_persona`, known at `2cab7b30`).

1. **A Character delete works while her World has Games.** They go on without her: the narrator gets no card, the Quantifier cannot make her present, and a Retry of an old turn where she was present runs without her.
2. **A Persona delete is refused while any Game uses it,** World Persona or free. The message names those Games; the person deletes or resets them first.
3. **Her Triggers stay and never fire** (owner, round 2: "they should essentially be no-ops from the game perspective"). The game rules skip a Trigger whose Character the World lacks, and log why. The Triggers section of the World page flags it, as it flags a relationship with a missing Character, and `scripts/validate_data.py` warns about it in seed files. The same holds for a Trigger whose Room is missing. This amends [where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 4.
4. **A deleted Character key is never reused in its World.** A create or a copy treats it as taken and takes the `_2` suffix, using the deleted-key list of [08](08-task-a-deleted-seeded-record-stays-deleted.md). Otherwise a new Character would inherit the old one's presence and meetings in running Games, and her orphaned Triggers would wake.
5. **Other Characters keep their relationships with her,** flagged in the editor. Her card changes in each Game ([11](11-task-build-card-changes.md)) are deleted with her.
6. **The delete confirmation states the effect:** how many Games of the World go on without her, that her Triggers stay but no longer fire, and which Characters' relationships will name nobody. It counts the World's Games and does not read every Swipe state. [The prototype](05-prototype-place-and-layout-of-the-editor.md) lays it out.
