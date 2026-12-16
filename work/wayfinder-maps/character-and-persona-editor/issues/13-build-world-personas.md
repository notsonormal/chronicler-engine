# Build World Personas

Type: build (AFK)
Status: open
Blocked by: —

## Question

Build the two kinds of Persona: a World Persona belongs to one World, and a free Persona belongs to no World. Seed them, offer them in the New Game form, and delete World Personas with their World.

## Context

- **Decided** (owner, 2026-12-16, [the map's](../map.md) Notes, "World first" 1, 5 to 9):
  - A World Persona belongs to one World and ships with it. A free Persona belongs to no World and can play in any World.
  - A Persona key stays unique across all Personas. A Game row keeps only `persona_key`, as today.
  - World Personas ship as seed files under their World. **No data migration**: the owner resets the database after the build. If the schema version chain needs a step for the new column, add the step, but no step places existing Personas.
  - The New Game form lists the chosen World's Personas first, then the free Personas. A change of World refreshes the list.
  - A World delete takes its World Personas, as it takes its Characters. It still refuses while the World has Games.
- **Facts** (known, tree `d2c71358`):
  - `personas` has a global `UNIQUE` key and no World (`src/adapters/driven/storage/utils/schema.sql`). `characters` has `world_id ... ON DELETE CASCADE` and `UNIQUE(key, world_id)`: the pattern for the World column.
  - The seed reads `data/personas/*.json` (`seed_personas`, `src/bootstrap/load.rs`) and `data/characters/<world>/` for Characters. The three seeded Personas belong to Worlds by their text: `julian.json` to `redmist_estate`, `leon_blackwood.json` and `lenore_blackwood.json` to `death_flag`. No free Persona is seeded.
  - The New Game form builds one World list and one Persona list (`new_game_form`, `persona_choices`, `src/adapters/driving/http/games/handlers/games.rs`). `create_game` takes `world_key` and `persona_key`. `PersonaCatalogue::list_personas` lists every Persona.
  - Spec Scenario 27.6 (`docs/specs/browser_games.md`) keeps the chosen World and Persona through three loads of the New Game dialog. A refresh of the Persona list must keep it true.
  - [Keep a deleted seeded record deleted](08-task-a-deleted-seeded-record-stays-deleted.md) changes the same seed code. Whichever builds second keeps the other's behaviour.
- Use `/codebase-design` for where the World of a Persona lives in the domain type and in `PersonaCatalogue`.

## Done when

- Seed files under `data/personas/<world>/` make World Personas, and files directly in `data/personas/` make free Personas. The three seeded Personas move under their Worlds.
- The New Game form of a World offers that World's Personas, then the free Personas, and a change of World refreshes the list. A create that names a World Persona of another World answers 400 and writes nothing.
- A World delete removes its World Personas.
- Spec scenarios in `docs/specs/games.md`, `docs/specs/browser_games.md` and `docs/specs/worlds.md` cover the list, the refused create and the delete, with their tests.
- `CONTEXT.md` defines World Persona and free Persona, and the Persona entry no longer says "A Persona belongs to no World". `data/schemas/` and `docs/` name the new seed folder.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit. The Answer records that the owner reset the dev database.
