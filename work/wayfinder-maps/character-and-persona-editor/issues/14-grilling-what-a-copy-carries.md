# Decide what a copy of a Character or a Persona carries

Type: grilling (HITL)
Status: resolved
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

## Answer

Owner, 2026-12-16, an lplan in two rounds. Proposals 1 and 3 to 8 accepted in round 1. Proposal 2 was split in round 2 after the owner's pushback, and its two parts were accepted.

1. **A copy carries the whole author's card, word for word**: the name, every text field, the inventory, the relationships and both image paths. It never carries the card changes of one Game, and the engine does not rewrite the text for the new World.
2. **Relationships.** A copy keeps a relationship whose Character the target World lacks, and the editor flags it. At runtime it never reaches the prompt (`render_present_relationships` filters on the Characters in the area, known at `2cab7b30`), and it works again if that Character is copied too.
3. **A name clash refuses the copy.** The target is the World for a Character, and the World's Personas or the free Personas for a Persona. The message names the card that holds the name.
4. **The key.** The copy keeps its key when the key is free in the target, else it takes the first free `_2`, `_3` suffix. A Persona key is unique across all Personas, so a Persona copy always takes a suffix (`julian` becomes `julian_2`). The person never types a key.
5. **Images are shared.** The copy names the same image paths. So [Decide where an uploaded portrait lives](06-grilling-where-an-uploaded-portrait-lives.md) must keep this rule: an upload writes a new file and changes the path, never overwrites a file, and deletes a file only when no card names it.
6. **After a copy, the dashboard opens the copy's editor** on the target World's page, or in the free Personas panel.
7. **Targets.** A Character copies to any other World. A Persona copies from a World to free, from free to a World, or to another World. Nothing copies into its own World or into the free Personas it is already in.
8. **A copy changes nothing for a running Game**, including one that plays the source Persona or meets the source Character. The Game keeps the source key. A copy is a new card that no Game has met, so it carries no fired marks and needs no new Trigger ids.

**Triggers: handed to [Decide where a Trigger lives](15-grilling-where-a-trigger-lives.md).** The owner said a Trigger is a game mechanic, not part of a Character, and may belong to the World with a link to a Character. `CONTEXT.md` (Trigger: "a condition in a World") and `VISION.md` already say so; the code stores Triggers on the card. What a Character copy does with the Triggers that name it is decided there. If Triggers move to the World, a Character copy carries none (guessed).
