# Decide where a Trigger lives: in the World or on a Character

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Does a Trigger belong to the World, with a link to the Character its condition counts, or to the Character card as today? And what does a Character copy do with the Triggers that name that Character?

## Context

- **Why** (owner, 2026-12-16, in [what a copy carries](14-grilling-what-a-copy-carries.md), round 1, proposal 2). "A character would have the relationship, but the trigger is kind of a game mechanic." A Trigger that names a Room or a Character a World lacks makes no sense there, unlike a relationship, which is only inert.
- **Facts** (known, `2cab7b30`):
  - `CONTEXT.md` defines a Trigger as "a condition in a World", and `VISION.md` lists Triggers as part of a World. The code stores them on the card: `CharacterCard::triggers` (`src/domain/model/character.rs`), the `characters.triggers` column, and the Character data files.
  - A Trigger has a requirement (`Eq`, `Lt` or `Gte` against a threshold), a narration (name and direction), `repeat`, and an optional `room_id` (`src/domain/model/trigger.rs`). The requirement counts the visits of its own Character (`Encounter::times_met`).
  - `game_rules::evaluate_triggers` walks the Characters in id order and their Triggers in list order, and skips a Trigger whose Room is not the current Room (`src/domain/model/utils/game_rules.rs`).
  - A fired mark is stored per Character by the Trigger's position: `Encounter::trigger_fired: HashMap<usize, bool>`. The event record names `character_id` and `trigger_idx` (`event_record.rs`).
  - The seeded data has one Trigger: Gabriella's introduction (`Eq 0`, `entrance_hall`, not repeating).
- **Related.** [Find and build Worlds worth playing](../../new-worlds/map.md) wants a Scenario that sets up its own state, including its own Triggers and fired Triggers (its Notes, "Several Scenarios per World" and "Engine work goes to a new map"). Triggers in the World give that a home; this ticket does not design it.

## Open questions for the grilling

- Where a Trigger lives: on the World, on a Character, or on the World with a Character link.
- Whether a Trigger always names one Character, or may name none (a Room-only or time-only event) or several.
- What a Character copy does with the Triggers that name it.
- What this settles for [the stable Trigger id](02-grilling-a-stable-id-for-a-trigger.md) (unique per World instead of per Character?) and for the stored fired marks.
- Where the editor shows Triggers: on the World page or in a Character's card ([the prototype](05-prototype-place-and-layout-of-the-editor.md)).

## Output

The answer. It unblocks [02](02-grilling-a-stable-id-for-a-trigger.md), [05](05-prototype-place-and-layout-of-the-editor.md) and the build of the copy (map, Not yet specified).
