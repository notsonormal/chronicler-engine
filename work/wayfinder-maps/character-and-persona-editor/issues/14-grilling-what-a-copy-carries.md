# Decide what a copy of a Character or a Persona carries

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When a person copies a Character to another World, or a Persona between a World and free, what does the copy carry, and what does the engine change or drop?

## Context

- **Decided** (owner, 2026-12-16, [the map's](../map.md) Notes, "World first" 3 and 5). A copy is an independent record: an edit of one never changes the other. A Persona key is unique across all Personas, so a Persona copy needs a new key. A Character key is unique only inside its World.
- **Facts** (known, tree `d2c71358`):
  - A Trigger names at most one Room (`room_id`), and a relationship names a Character id in `with` (`src/domain/model/trigger.rs`, `src/domain/model/character.rs`). Both can point at things that the target World does not have. In the seeded data, every Character has relationships, and one Trigger names a Room: Gabriella's, `entrance_hall`.
  - A Persona card has no Triggers and no relationships (`PersonaCard`, and the three seed files), so a Persona copy carries only text, inventory and images.
  - A card holds `profile_image` and `headshot_image` as paths under `data/` (`CharacterSheet`). Death Flag keeps its images in `data/images/death_flag/`, and Redmist Estate keeps them directly in `data/images/`.
  - Card text uses `{{user}}` for the Persona, and the seeded text also names people and places of its World by name (Redmist Estate's text names Julian).
- **Scenarios to test the answer on:**
  - Gabriella is copied to Death Flag. Her Trigger names the Redmist Room `entrance_hall`, and her relationships name Jezebel, Carla and Lisette.
  - A Character is copied to a World that already has a Character with the same key.
  - Julian is copied to free, then into Death Flag.
  - A Persona is copied while a Game plays it.

## Open questions for the grilling

- What a copy does with a Trigger whose Room, or a relationship whose Character, the target World lacks: drop it, keep it and warn, or ask.
- How the copy gets its key and its name, and what happens on a clash.
- Whether the copy shares the portrait file or gets its own.
- Whether the copy opens in the editor at once.

## Output

The answer. It feeds the build of the copy (map, Not yet specified).

The plan review (2026-12-16) removed the wait for [Decide a stable id for a Trigger](02-grilling-a-stable-id-for-a-trigger.md). A copy is a new Character that no Game has met, so no fired mark or event record names its Triggers. A Trigger id that is unique per Character survives the copy unchanged. Only an id that is unique across the database would need a new id on a copy, and ticket 02 carries that constraint.
