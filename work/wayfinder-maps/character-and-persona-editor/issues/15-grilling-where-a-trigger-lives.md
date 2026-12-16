# Decide where a Trigger lives: in the World or on a Character

Type: grilling (HITL)
Status: resolved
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

## Answer

Owner, 2026-12-16, an lplan of seven proposals, all accepted.

1. **Triggers belong to the World.** A World holds one list of Triggers. Each Trigger names the Character whose meetings its condition counts, and may name a Room as today. The Character card loses `triggers`. The seed files move the Triggers to `data/worlds/<key>/triggers.json`. Storage is a build choice with the same result; the lplan suggested a `triggers` JSON column on `worlds`, like `scenarios`.
2. **A Trigger names exactly one Character,** as today, so the move changes no behaviour. A Trigger with no Character (Room only) or with several is engine work for later, with the conditions that [Find and build Worlds worth playing](../../new-worlds/map.md) lists. **Taken up (2026-12-16):** [the new-worlds map, ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md), decision 22: a Trigger names a Character only when its condition counts meetings, may name a Region, and may only load entries. [The lorebook build](../../new-worlds/issues/10-build-the-lorebook.md) adds this, after ticket 03.
3. **A Character copy carries no Triggers.** The Triggers that name the source Character stay in the source World. This completes [what a copy carries](14-grilling-what-a-copy-carries.md).
4. **Superseded on 2026-12-16 by [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 3:** a Trigger may name a Character its World lacks; the game rules skip it, and the editor and `validate_data.py` flag it. Original: **A Trigger never names a Character its World lacks.** An absent Character's meeting count stays 0, so an `Eq 0` Trigger would fire for someone who does not exist. [Delete a card that saved Games use](04-grilling-delete-a-card-that-saved-games-use.md) decides how a Character delete keeps this rule: refuse while Triggers name her, or delete those Triggers with her.
5. **The editor shows Triggers in a Triggers section of the World page.** A Character's editor lists the Triggers that name her, as links. [The prototype](05-prototype-place-and-layout-of-the-editor.md) lays it out.
6. **Handed to [the stable Trigger id](02-grilling-a-stable-id-for-a-trigger.md) and [the stored shape build](03-task-build-the-stored-shape-and-trigger-ids.md):** a Trigger id is unique within its World; the fired marks leave the Character encounter and become one set of fired Trigger ids on the Swipe state; the event record names the Trigger by its id. Ticket 03 builds the move, the ids and the migration in one stage, which moves each Character's stored Triggers to her World. Ticket 02 still decides what the id is.
7. **Triggers of one Scenario are out of scope** for this map (map, Out of scope).

Facts this rests on (known, `2cab7b30`): `evaluate_triggers` (`src/domain/model/utils/game_rules.rs`) checks every Character of the World, present or not. Gabriella's one seeded Trigger fires the first time the player is in `entrance_hall` before meeting her, even when she is absent. Only the game rules, `generation.rs` (the fired mark), the event record and storage read Triggers.
