# Build the Persona editor: create, edit and delete

Type: build (AFK)
Status: resolved
Blocked by: 16, 17, 18

## Question

Let a person create, edit and delete a World Persona from its World in the tree, and a free Persona from the "Free Personas" node.

## Context

- **The dialog** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 2): tabs Card · Inventory · Portrait. A Persona has no relationships and no Triggers. The Portrait tab is the Character's, from [18](18-build-the-character-editor.md). The key is read-only after create, and unique across all Personas (map Notes, "World first" 5).
- **The refusals:** [what the editor refuses](16-grilling-what-the-editor-refuses.md).
- **An edit reaches every Game at its next call,** its name too (map Notes, "One truth for a card"). Each call reads the Persona by `persona_key`, and the Game row holds no copy of the name after [the stored shape](03-task-build-the-stored-shape-and-trigger-ids.md).
- **The delete** ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 2): refused while any Game uses the Persona. The message names those Games, and the person deletes or resets them first. The same holds for a World Persona and a free one. A deleted seeded Persona stays deleted (`DeletedSeedKey::Persona`).
- Reuse the dialog, the form shape and the layers that [18](18-build-the-character-editor.md) chose.

## What already exists

- `Persona { card, world_key }` (`src/domain/model/character.rs`), `personas.world_id`, `seed_persona`, `list_personas`, `get_persona`, `require_persona` (`src/adapters/driven/storage/personas.rs`), `PersonaCatalogue` (`src/application/persona_catalogue.rs`).
- The New Game form lists the chosen World's Personas, then the free Personas ([13](13-build-world-personas.md)). A created Persona must appear there.

## Wiring

As in [18](18-build-the-character-editor.md): routes, a new `src/adapters/driving/http/personas/` module, and `PersonaCatalogue`, which holds only `list_personas` today. Storage has no create, update or delete for a Persona.

## Tests (`tests/STRATEGY.md`)

- Tier 1: each save, each refusal, the delete refusal with the Game names, and a created World Persona in the New Game form of its World only.
- Tier 3: outside check 1, with the convergence check.

## Failure modes

- **A create whose key any Persona holds,** World or free, answers 400 and writes nothing.
- **An edit or a delete of a Persona that another tab deleted** answers 404 and writes nothing.
- **A delete of a Persona that a Game uses** answers the refusal with the Game names. It counts by `games.persona_key`.
- **A World Persona whose World another tab deleted:** the cascade removed her, so the save answers 404.

## Not in scope

- Relationships or Triggers on a Persona: a Persona has none.
- A move of a Persona between a World and free. That is a copy ([22](22-build-the-copy.md)).
- The upload ([21](21-build-the-portrait-upload.md)).

## Outside check of the map that this ticket builds

- **Check 1, for a Persona:** browser checks of create, edit and delete.

## Done when

- The refusals of [what the editor refuses](16-grilling-what-the-editor-refuses.md), rules 1, 2, 4 and 7, hold for a Persona, each with a Tier 1 test. The New Game form labels each Persona as free or of the World. `scripts/validate_data.py` checks the rules on the seed Personas (rule 6).
- A person creates, edits and deletes a World Persona and a free Persona, and the New Game form offers a created one.
- A delete of a Persona that a Game uses is refused and names the Game.
- A new spec, `docs/specs/personas.md`, holds the HTTP and browser scenarios, with tests, including outside check 1.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Built create, edit, and delete for World Personas and Free Personas in the Worlds tree and preview pane (`src/adapters/driving/http/personas/`, `PersonaCatalogue`, `Storage::{create_persona, update_persona, delete_persona}`):

- **Design choices**: Generalized `CardEditActionsView` with `CardDeleteAction::{DialogGet, ConfirmPost}` so Persona delete uses `hx-post` + `hx-confirm` (matching World/Trigger delete) and returns `400` (`EngineError::PersonaHasGames`) listing Games using `games.persona_key` while keeping Character's impact dialog unchanged. Extracted `prepare_card_sheet` (`src/domain/model/utils/card_validation.rs`) so Personas enforce trimmed case-insensitive name uniqueness scoped to their place (same World or Free Personas) while Characters remain scoped to their World. Kept `<optgroup label="World Personas">` / `<optgroup label="Free Personas">` in the New Game form (`game_settings.rs`) and recorded updated `verify-gate` hashes on `GameCatalogue::{create_game, reset}` for the `MissingRecord::Persona(Option<String>)` payload update.
- **Reused and generalized pieces**: `prepare_card_sheet`, `MissingRecord::Persona(Option<String>)`, `ApplicationError::missing_world`, `Storage::insert_card_row`, `CardSheetForm`, `CardSheetFieldsTemplate`, `CardPortraitTabTemplate`, `CardPortraitSlotView::pair`, `render_card_dialog_form`, `dialog_open_error`, `answer_for_editor_error`, `CardEditActionsView`/`CardDeleteAction`, `assets/dashboard-card-editor.js`, `data-autokey-src`/`data-autokey`, `WorldsSelection`, and `scripts/validate_data.py::check_card_key_and_name`.
- **Specs and tests**: Added `docs/specs/personas.md` (Scenarios `53.1`–`53.8`, Tier 1 `tests/http/personas.rs`), `docs/specs/browser_personas.md` (Scenarios `54.1`–`54.2` Tier 2 `tests/browser/stub/personas.rs` and `54.3` Tier 3 `tests/browser/personas.rs`), `tests/storage/personas.rs` (atomic tombstone rollback), and `PersonaRuleTests` in `scripts/tests/test_validate_data.py`.
