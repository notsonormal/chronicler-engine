# Decide what a delete does to a card that saved Games use

Type: grilling (HITL)
Status: open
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
