# Build the Character editor: create, edit and delete

Type: build (AFK)
Status: resolved
Blocked by: 16, 17

## Question

Let a person create, edit and delete a Character of a World from the Worlds tab, in the tabbed editor dialog of [the prototype](05-prototype-place-and-layout-of-the-editor.md).

## Context

- **The dialog** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answers 2, 4, 5): tabs Card · Relationships & Inventory · Portrait · Triggers, one Save and one Cancel for all tabs. The key is read-only after create.
  - **Card:** name, key, `description`, `personality`, `scenario`, `example_dialogue`, `secrets`.
  - **Relationships & Inventory:** relationship rows (a Character select and a text, add and remove) and inventory rows. A relationship with a missing Character is kept and flagged.
  - **Portrait:** two optional slots, headshot and profile picture, each with "Pick existing" from the seed images. These are the files under the `images/` folder of each seed directory, subfolders included (`data/images/death_flag/`). They are the same files that `mount_seed_image_routes` serves (`src/adapters/driving/http/utils/data_files.rs`), so a test run with `--seed-dir tests/data` lists `tests/data/images/`. The upload comes in [21](21-build-the-portrait-upload.md). The hint says that the portrait strip shows the headshot, else the profile picture.
  - **Triggers:** the Triggers of the World that name her, as plain text. See "Decided: no Trigger links in the editor" below.
- **The refusals:** [what the editor refuses](16-grilling-what-the-editor-refuses.md).
- **An edit reaches every Game at its next call** (map Notes, "One truth for a card"). After [the stored shape](03-task-build-the-stored-shape-and-trigger-ids.md), a Swipe state holds Character ids and `WorldBundle::view` reads the card from the World. No Busy check, as for a World edit (map Notes, "An edit during a Job").
- **The delete** ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md)):
  - It works while the World has Games, and they go on without her.
  - Her Triggers stay and never fire. Other Characters keep their relationships with her, flagged.
  - Her card changes in each Game are deleted with her, if [Build the card changes](11-task-build-card-changes.md) has landed. Whichever of the two tickets lands second builds this.
  - Her key is never reused in the World: a create checks `is_seed_deleted` and treats the key as taken. Record the delete with `DeletedSeedKey::Character` (`src/adapters/driven/storage/deleted_seeds.rs`) in the transaction of the delete. `delete_world` already records every deleted World this way, seeded or not (`worlds.rs:366-376`), so the table needs no rename.
  - The confirmation states the effect: how many Games of the World go on without her, that her Triggers stay but no longer fire (named), and which relationships will name nobody. It counts the World's Games and does not read the Swipe states. Move the count query of `delete_world` (`worlds.rs:354-360`) into one storage function, and call it from both.
- **The form shape.** Today's forms post `application/x-www-form-urlencoded` through axum's `Form`, which takes no repeated keys. The inventory is one item per line in a textarea, as the World's rules are (`global_rules_list`, `src/adapters/driving/http/worlds/handlers/worlds.rs`). The relationship rows need two fields each: choose their shape with `/codebase-design` (for example indexed field names, or one JSON field written by the page). Each field that a request can leave out gets `#[serde(default)]` (`CODING_STANDARDS.md`).
- **The dialog tabs** reuse the ARIA tab pattern of the Settings sub-tabs (`assets/dashboard-panels.js`), inside the dialog fragment.

## Decided: no Trigger links in the editor

Owner, 2026-12-16, after the plan review. This replaces [the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 4. The Triggers tab lists the Triggers that name her as plain text, with the line "Edit them in the World's Triggers group". It has no links. So the page needs no check of unsaved changes ("A draft lives outside the screen", `dashboard_design.md`), and the dialog never switches to another editor. The preview pane of [17](17-build-the-worlds-tab-tree.md) keeps the Triggers that name her as links into the tree.

## What already exists

- Storage has only `list_characters` and `seed_character` (`src/adapters/driven/storage/characters.rs`). `seed_character` is `INSERT OR IGNORE`, so a create needs its own insert that fails on a taken key. Get, update and delete are new, each with a `StorageCall` variant (`src/adapters/driven/storage/core.rs`).
- The World editor's layers are the pattern: storage, `WorldCatalogue` (`src/application/world_catalogue.rs`), the handlers and templates in `src/adapters/driving/http/worlds/`, the edit dialog.
- After [the stored shape](03-task-build-the-stored-shape-and-trigger-ids.md), each call reads the cards through `WorldBundle` (`src/adapters/driven/storage/worlds.rs`), so an edit needs no write to a Game.

## Wiring

The routes in `src/adapters/driving/http/builders/router.rs` call handlers in a new `src/adapters/driving/http/characters/` module (the shape of `worlds/`). The handlers call an application service on `AppState` beside `WorldCatalogue`, which calls `Storage`. A `CharacterCatalogue` or a widened `WorldCatalogue` is a `/codebase-design` choice. The route list `docs/diataxis/reference/http_routes.md` is generated by the full gate.

## Tests (`tests/STRATEGY.md`)

- Tier 1: each save, each refusal ([16](16-grilling-what-the-editor-refuses.md)), the delete with its confirmation text, and outside check 2.
- Tier 2: the tabs, and the add and remove of rows.
- Tier 3: outside check 1, with the convergence check.
- Driven-adapter (`tests/storage/`): only a stored fact that no spec test asserts.

## Failure modes

- **A create with a taken or deleted key** answers 400 and writes nothing.
- **An edit or a delete of a Character that another tab deleted** answers 404 with her name, and writes nothing.
- **A malformed relationship field** answers 400 in the form, and writes nothing.
- **A delete during a Job** of her World: the running call already holds its `WorldBundle`, and the next call runs without her. No Busy check (map Notes).
- **A delete fails half-way:** the delete row and the deleted key are one transaction, so neither is written.

## Outside checks of the map that this ticket builds

- **Check 1, for a Character:** browser checks of create, edit and delete.
- **Check 2:** an HTTP test (tier 1, `ScriptedModel`) in which an edit of a Character through the editor's route reaches the next narrator prompt of a running Game, and the prompt of a Retry too.

## Not in scope

- The upload ([21](21-build-the-portrait-upload.md)), the copy ([22](22-build-the-copy.md)), the Trigger editor ([20](20-build-the-trigger-editor.md)).

## Done when

- The refusals of [what the editor refuses](16-grilling-what-the-editor-refuses.md), rules 1 to 4 and 7, hold for a Character, each with a Tier 1 test. `scripts/validate_data.py` checks rules 1 to 4 on the seed Characters (rule 6).
- A person creates, edits and deletes a Character from the tree, and each change shows in the preview after the screen load.
- The delete confirmation states the three effects, and a deleted key cannot be used again in its World.
- A new spec, `docs/specs/characters.md`, holds the HTTP and browser scenarios, with tests, including outside checks 1 and 2.
- `docs/diataxis/reference/storage.md` and `docs/diataxis/reference/frontend/dashboard.md` describe the change.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Built Character create, edit, and delete from the Worlds tab tree and preview pane.

- **Service and storage (`CharacterCatalogue`, `Storage`):** Added `CharacterCatalogue` (`src/application/character_catalogue.rs`) beside `WorldCatalogue` and `PersonaCatalogue`, keeping Triggers (`WorldCatalogue`) and Characters decoupled and providing a shared pattern for Persona editing. Shared card validation helpers (`is_valid_card_key`, `validate_card_key`, `validate_card_name`, `ensure_unique_card_name`, `clean_inventory`, `parse_relationships_json`, `validate_and_clean_relationships`) sit in `src/domain/model/utils/card_validation.rs`. Added `get_character`, `create_character`, `update_character`, transactional `delete_character` (recording `DeletedSeedKey::Character` atomically), and shared `count_world_games_in` / `count_world_games` in storage.
- **HTTP and dialog UI:** Added `src/adapters/driving/http/characters/` with GET and POST routes for create, edit, and delete confirmation. Forms post scalar fields with `#[serde(default)]`, a newline-separated inventory textarea, hidden portrait inputs, and a `relationships_json` field maintained by `assets/dashboard-card-editor.js`. Forms use `novalidate` so hidden-tab invalid inputs reach the server and render 400 errors in `.inline-error-slot`. Refused writes use `answer_for_editor_error` so a missing World or deleted Character answers 404. Extracted reusable `CardPortraitSlotView` and `dialog_form_actions` in `src/adapters/driving/http/builders/forms.rs`. Reuses shared auto-key (`data-autokey-src` and `data-autokey`) in `assets/dashboard-panels.js`. The Triggers tab renders Trigger names as plain text with `"Edit them in the World's Triggers group."` and no links.
- **Data validator and specs:** Extended `scripts/validate_data.py` with `check_world_characters` and `check_character_relationships` for rules 1 to 4 plus tests in `scripts/tests/test_validate_data.py`. Added Scenarios 51.1 to 51.9 in `docs/specs/characters.md` (including Outside Check 2 proving both Action and subsequent Retry prompts pick up live edits), Scenarios 52.1 to 52.5 in `docs/specs/browser_characters.md` (including Outside Check 1 end-to-end tree create, portrait pick, edit, and delete), and an atomic delete rollback test in `tests/storage/characters.rs`.
