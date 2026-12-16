# Build World Personas

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Build the two kinds of Persona: a World Persona belongs to one World, and a free Persona belongs to no World. Seed them, offer them in the New Game form, and delete World Personas with their World.

## Context

- **Decided** (owner, 2026-12-16, [the map's](../map.md) Notes, "World first" 1, 5 to 9):
  - A World Persona belongs to one World and ships with it. A free Persona belongs to no World and can play in any World.
  - A Persona key stays unique across all Personas. A Game row keeps only `persona_key`, as today.
  - World Personas ship as seed files under their World. **No data migration**: the owner resets the database after the build.
  - The New Game form lists the chosen World's Personas first, then the free Personas. A change of World refreshes the list.
  - A World delete takes its World Personas, as it takes its Characters. It still refuses while the World has Games.
- **Settled by the plan review** (2026-12-16, same-result choices, so no owner decision):
  - **A schema step, not a data migration.** A new database runs `schema.sql` at `BASE_VERSION` 38 and then every `MIGRATION_STEPS` entry (`src/adapters/driven/storage/utils/plumbing.rs`). So the new column needs step 46: `ALTER TABLE personas ADD COLUMN world_id INTEGER REFERENCES worlds(id) ON DELETE CASCADE` (SQLite allows a foreign key on an added column when its default is NULL). The step moves no row. A database that is not reset keeps its three Personas free and still works. The other way, a raise of `BASE_VERSION` that folds steps 39 to 45 into `schema.sql`, is a bigger change that the goal does not need.
  - **World Personas seed inside the World seed.** `seed_world` (`src/bootstrap/load.rs`) already reads `data/characters/<group>/` after the World exists, with its `world_id`. It reads `data/personas/<world key>/` the same way. `seed_personas` keeps reading only the files directly in `data/personas/`; it already skips folders, because a folder has no `.json` extension. With [Keep a deleted seeded record deleted](08-task-a-deleted-seeded-record-stays-deleted.md), a deleted World is not seeded again, so its World Personas do not come back either.
  - **The folder is the World key,** not the manifest's `characters_dir`. In both seeded Worlds, the two have the same value.
  - **The New Game form filters in the browser.** The World select already carries `data-description` and `data-settings` per option, and `fillWorldDefaults` (`assets/dashboard-game-settings.js`) applies them on a change. Each Persona option carries `data-world` (empty for a free Persona), and the same change handler hides the Personas of other Worlds. If the chosen Persona is hidden, the handler chooses the first visible one. This keeps spec Scenario 27.6 (`docs/specs/browser_games.md`) true: the selects stay the same elements. The list uses one `<optgroup>` for the World's Personas and one for "Free Personas".
  - **The create refuses a mismatch on the server.** `GameCatalogue::create_game` (`src/application/games/catalogue.rs:43`) checks that the Persona is free or belongs to `world_key`. If not, it returns `ApplicationError::invalid` (400) and writes nothing. `GameCatalogue::reset` (`:198`) reuses the Game's own pair, so it needs no check.
  - **The domain type.** Use `/codebase-design`. The seed files do not name a World; the folder does. So the World is not a serde field of `PersonaCard` read from a file. The candidates: storage returns the World key beside the card, or `PersonaCatalogue` gets one query that returns the New Game list for every World.

## What already exists

- `characters.world_id ... ON DELETE CASCADE` and `PRAGMA foreign_keys = ON` (`src/adapters/driven/storage/db.rs:19`). `delete_world` deletes only the `worlds` row, and the cascade does the rest. So World Personas need only the column.
- `seed_world` reads the Characters of a World. `seed_persona`, `list_personas`, `get_persona` and `require_persona` are in `src/adapters/driven/storage/personas.rs`. `PersonaCatalogue::list_personas` has one caller, `persona_choices` (`src/adapters/driving/http/games/handlers/games.rs:102`).
- `PersonaChoiceView` and the New Game template are in `src/adapters/driving/http/games/templates/game_settings.rs`.

## Blast radius (callers to update)

- `scripts/eval/case_builders.py:93`, `persona_name`: reads `data/personas/<key>.json`. After the move, it must find the key in a World folder too.
- `scripts/validate_data.py:115` and `:210`: these glob `personas/*.json`, so World Personas would go unchecked. Glob `personas/**/*.json`, and check that each folder names a World.
- `src/bootstrap/run.rs:95-97`: the boot makes a Game from `--world` (default `redmist_estate`, with a fallback to the first World) and `--persona` (default `julian`). It falls back to a Persona that fits the World (Comments, owner's answer).
- `src/bootstrap/run_tests.rs:57`, `src/bootstrap/load_tests.rs` (the seed tests) and `tests/test_utils/server.rs:297` (`--persona`).
- `tests/data/personas/test_player.json` stays a free Persona, so existing tests keep their Persona. Add one World Persona under `tests/data/personas/test/` for the new scenarios.
- `docs/diataxis/reference/storage.md` (the `personas` table) and `CONTEXT.md` (Persona).

## Failure modes

- **A folder under `data/personas/` that names no World.** Nothing reads it, so it fails silently. `seed_personas` logs a warning for each such folder, and `validate_data.py` fails on it.
- **A World Persona whose key a free Persona already holds,** or that another World holds. The seed skips it, as it skips any key that exists today, and logs which file it skipped.
- **A create that names a World Persona of another World,** for example from a stale form or a hand-made request. The server answers 400 and writes nothing.
- **A World whose Persona list is empty** (no World Persona and no free Persona). The form shows today's empty-state text for that World, and the create button cannot post.
- **A database that is not reset.** Its seeded Personas stay free, and every one is offered in every World until the owner resets it. This needs no code; the owner chose the reset.

## Not in scope

- An editor, a copy or a delete for a single Persona: other tickets of this map.
- A Persona World shown in the Game settings form of an existing Game.
- Moving the World Persona folder into `data/worlds/<world>/`.

## Done when

- Seed files under `data/personas/<world key>/` make World Personas, and files directly in `data/personas/` make free Personas. `julian.json` moves under `redmist_estate/`, and `leon_blackwood.json` and `lenore_blackwood.json` move under `death_flag/`.
- The New Game form of a World offers that World's Personas, then the free Personas, and a change of World refreshes the list. A create that names a World Persona of another World answers 400 and writes nothing.
- A World delete removes its World Personas.
- Spec scenarios cover the list, the refused create and the delete, each with a test at the tier that sees it: tier 1 for the create and the delete (`docs/specs/games.md`, `docs/specs/worlds.md`), and tier 2 or 3 for the browser filter (`docs/specs/browser_games.md`). A storage test pins the cascade, if no spec test sees it.
- The callers under "Blast radius" are updated, and the boot falls back to a Persona that fits the World, with a test.
- `CONTEXT.md` defines World Persona and free Persona, and the Persona entry no longer says "A Persona belongs to no World".
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit. The Answer records that the owner reset the dev database.

## Comments

**The boot Game (owner, 2026-12-16, plan review Q1, option A).** When `--persona` does not fit the boot World (`src/bootstrap/run.rs:95-97`), the boot logs a warning and uses that World's first World Persona, or else the first free Persona, as it already falls back to the first World for an unknown `--world`. It stops only when the World has no Persona to offer. Rejected: stop the boot with an error (B), and skip the check at boot (C), which would make the mix the owner ruled out. Add a bootstrap test (`src/bootstrap/run_tests.rs`) for the fallback.

## Answer

World Personas and free Personas now work across storage, seeding, boot fallback, server create validation, and the New Game form.

- **Interface choice**: `PersonaCard` stays the JSON card value without a World field, while `Persona { card, world_key }` in `src/domain/model/character.rs` carries World ownership and provides `belongs_to_world`, `fits_world`, and `is_free` across storage and application code. `GameSettingsFormKind::New` holds a built `PersonaPickerView` directly so neither `New` nor `Edit` carries unused Persona picker state.
- **Storage and seeding**: Migration step 47 (renumbered from 46 after `add_prompt_preset_response_length` took 46 on `main`) adds `world_id` on `personas` with `ON DELETE CASCADE`. `seed_world` seeds `data/personas/<world key>/` alongside Characters, while `seed_personas` seeds free Personas directly in `data/personas/`, warns on unknown World subfolders, and logs duplicate-key skips. Shipped Personas moved to `data/personas/redmist_estate/` and `data/personas/death_flag/`, and `tests/data/personas/test/test_resident.json` tests World Personas.
- **Boot, server validation, and New Game form**: `resolve_boot_persona` warns on a missing or wrong-World `--persona` and falls back to the boot World's first World Persona, else the first free Persona, stopping only when none fits. `GameCatalogue::create_game` refuses a mismatched World Persona with HTTP 400 (`ApplicationError::invalid`), `fillWorldDefaults` dynamically filters `"World Personas"` and `"Free Personas"` `<optgroup>`s by `data-world` and toggles the empty state, and `validate_data.py` plus `case_builders.py` follow the folder rule.
- **Specs, docs, and verification**: Added tier 1 and browser specs/tests (`20.82`–`20.84`, `25.30`, `27.31`–`27.32`), bootstrap/unit/storage tests, `CONTEXT.md` and Diataxis updates, and `coverage.toml` hashes. The full gate (`python build.py`, `logs/build_20261216_172505_51880.log`) passed: `guardrails` (262 passed), `integration` (1004 passed, 2 LLM tests skipped), `browser` (14 passed), `py-tests`, `validate-data`, `validate-docs`, `validate-work-records`, `vale`, and `duplicates`.
- **Owner follow-up**: The owner dev-database reset takes place after merge to `main`.
