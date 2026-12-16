# Build the stored shape of the Swipe state and the Trigger ids

Type: task (AFK)
Status: resolved
Blocked by: 01, 02

## Question

Build the answers of [Decide the stored shape of the Swipe state](01-grilling-stored-shape-of-the-swipe-state.md) and [Decide a stable id for a Trigger](02-grilling-a-stable-id-for-a-trigger.md), with one migration stage that reads every existing row.

## Context

- One stage, because both change what a saved Game holds of a Character (owner, charting round 2, Q1).
- Behaviour to keep: a database of today reads back with every Game; each Swipe keeps the Characters present of its own generation (no ghost state); the prompt lists the Characters present in id order with their card text.
- The fence from the uncomplect audit: a guardrail row that allows no `CharacterCard` under `src/domain/model/state/`.
- A migration is a new entry at the end of `MIGRATION_STEPS` (`src/adapters/driven/storage/utils/plumbing.rs`).
- [Build the card changes](11-task-build-card-changes.md) waits for this ticket.

- **The Trigger move builds here** (owner, 2026-12-16, [where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 6). The same migration stage moves each Character's stored Triggers to her World, with a link to her. The fired marks become a set of Trigger ids and the event record names a Trigger id. The Character card loses `triggers`; the seed files move them to `data/worlds/<key>/triggers.json`.

- **Saved Games are discarded** (owner, 2026-12-16, [the stored shape](01-grilling-stored-shape-of-the-swipe-state.md), Answer 1 and 2). One migration step deletes every Game and its Messages and moves the Triggers; everything else stays. The stored shape is the domain serde shape with Character ids and the glossary key names. `WorldBundle::view` turns ids into cards and skips a missing id with a warning. The Game row drops `persona_name`.

- **The Trigger key** (owner, 2026-12-16, [the stable id](02-grilling-a-stable-id-for-a-trigger.md), Answer). An author-written key, unique per World, fixed after creation. The migration keys moved Triggers from their names (`_2` on a clash) in today's firing order; the first match in the World list fires. Fired marks are a sorted set of keys; orphan marks are ignored. The event record holds the key, the repeat flag, the header name and the direction.

- **A Trigger whose Character or Room is missing never fires** (owner, 2026-12-16, [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 3). The game rules skip it and log why; today an `Eq 0` Trigger would fire for a Character the World lacks. `scripts/validate_data.py` warns about such a Trigger in a seed file. Add a unit test.

## Done when

- A Swipe state stores Character ids, and the Triggers have stable ids, as the two answers say.
- A storage test (`tests/storage/`, the driven-adapter tier) migrates a database at the version before the step, with a Game and a Character Trigger: the Game is gone, the Trigger is on its World with a link to its Character, and the Worlds, Characters and Personas stay.
- A unit test shows that the narrator prompt takes the card text of each Character present from the World, not from the Swipe state.
- The owner's dev database opens on the dev server after the migration, and a new Game plays one Action (outside check 3, as replaced on 2026-12-16). The Action is a paid call, so ask the owner first. Record the result in the Answer.
- The guardrail row is in place.
- `python build.py` passes, `/verify-gate` runs if a covered function changed, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Built on branch `character-and-persona-editor/03-stored-shape-and-trigger-ids`:

- **Swipe state stored shape and glossary keys (`01` Answers 2–4):** `SceneState` (`src/domain/model/state/scene_state.rs`) now stores Character ids (`characters_present: Vec<String>`) instead of `Vec<CharacterCard>`. Legacy serde aliases (`npcs_in_area`, `npc_encounter_log`, `trigger_context`, `npcs`, `npc_id`, `name`) were removed across `SceneState`, `SwipeState`, `EventRecord`, and `Trigger`. `WorldBundle::view` (`src/adapters/driven/storage/worlds.rs`) turns stored Character ids into present `CharacterCard`s in id order and warns and skips missing ids. Narrator prompt assembly (`job.rs` / `PromptAssembler`), Quantifier, Options, and sidebar headshots (`view_query.rs`) read Character cards from `WorldBundle::view`. Guardrail row 22 in `tests/infrastructure/guardrails/walker_rows.rs` forbids `CharacterCard` under `src/domain/model/state/`.
- **Persona name read from `personas` (`01` Answer 5):** Dropped `games.persona_name` from `schema.sql`, `NewGame`, and `Tx::write_game_row`. Game queries in `src/adapters/driven/storage/games.rs` join `personas` so Persona renames show on every Game immediately.
- **World-owned Triggers with stable keys and missing-target rule (`15`, `02`, and `04` Answer 3):** Moved Triggers from `CharacterCard` and `Encounter` onto `WorldCard.triggers` / `worlds.triggers`, keyed by an author-written `key` unique within its World and linked by `character_id`. Fired marks live in `SwipeState.fired_triggers` (`BTreeSet<String>`), where orphan keys are ignored, and `EventRecord` holds `{ trigger_key, repeat, header_name, direction }` so Retry and Retrigger run even after a Trigger is deleted. `game_rules::evaluate_triggers` walks `world.triggers` in list order, fires the first match, and skips with a warning any Trigger whose `character_id` is absent from `world.characters` or whose `room_id` is absent from `world.map`. Seed Triggers moved to `data/worlds/redmist_estate/triggers.json` (`gabriella_introduction`) and `tests/data/worlds/test/triggers.json`, with `data/schemas/triggers.schema.json` and `scripts/validate_data.py` checks (unique keys per World, no `triggers` on Character files, and warnings on missing Character or Room).
- **Migration step 49 (`LATEST_VERSION = 49`, renumbered from 48 after `add_prompt_preset_response_length` took 46 on `main`):** Added `src/adapters/driven/storage/utils/swipe_shape_and_triggers_migration.rs` to delete existing Games, Messages, and game-owned rows, drop `games.persona_name`, add `worlds.triggers`, move each Character's stored Triggers onto its World in `characters.key` order then list order with snake_case slugified keys (`_2` on World clash), and drop `characters.triggers`, keeping Worlds, Characters, Personas, `deleted_seeds`, prompt presets, and settings intact.
- **Verification and follow-up:** Added tests across `tests/storage/world_storage.rs`, `plumbing_tests.rs`, `src/application/pipeline/job_tests.rs`, `src/domain/model/utils/game_rules_tests.rs`, `src/bootstrap/load_tests.rs`, `tests/http/retrigger.rs` (Scenario `13.5`), `tests/http/swipe_new.rs` (Scenario `10.9`), `scripts/tests/test_validate_data.py`, and `tests/infrastructure/guardrails/walker_tests.rs`. Ran `/verify-gate` (`verify_coverage.py check`), fixed Slice-mode review findings, and passed the full `python build.py` gate. Outside check 3 (opening the owner's dev database on the dev server and running a paid Action) stays open for the owner after merge.
