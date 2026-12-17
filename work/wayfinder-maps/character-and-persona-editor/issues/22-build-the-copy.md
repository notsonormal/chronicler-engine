# Build the copy of a Character and a Persona

Type: build (AFK)
Status: resolved
Blocked by: 16, 18, 19

## Question

Build the Copy… control of the preview pane. A Character copies to another World. A Persona copies from a World to free, from free to a World, or to another World.

## Context

- **Decided** ([what a copy carries](14-grilling-what-a-copy-carries.md)):
  - A copy carries the whole author's card word for word, and never the card changes of a Game.
  - It keeps relationships with Characters the target lacks, flagged. A Character copy carries no Triggers ([where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 3).
  - It is refused when the target already has a card with that name.
  - It keeps its key if the key is free in the target, else it takes the first free suffix (`_2`, `_3`). A Persona copy always takes a suffix, because Persona keys are unique across all Personas. A deleted Character key counts as taken ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 4).
  - It shares the image files of its source.
  - After a copy, the dashboard selects the copy and opens its editor.
  - The targets are as in the Question. A copy never goes into its own place.
  - It changes nothing for a running Game.
- **The dialog** (shared by all layouts of [the prototype](05-prototype-place-and-layout-of-the-editor.md)): it asks only for the target, and lists only the allowed ones.

## Wiring

One copy route for each kind (for example `POST /characters/copy` and `POST /personas/copy`, named with the source and the target), on the handlers and services of [18](18-build-the-character-editor.md) and [19](19-build-the-persona-editor.md). The copy reads the source card and writes it through the create of the same service, so the create's checks hold for a copy too.

## Tests (`tests/STRATEGY.md`)

- Tier 1: each allowed target, the key rule, the name clash, and a running Game unchanged.
- Tier 3: one copy that opens the copy's editor, with the convergence check.

## Failure modes

- **A source or a target that another tab deleted** answers 404 and writes nothing.
- **A target that is not allowed** (its own place, from a stale page) answers 400.
- **A name clash** answers 400 with the target's name.

## Not in scope

- A copy of a Trigger, of a World, or of the card changes of a Game.
- A move: the source always stays.

## Done when

- A copy runs the same check as a create ([what the editor refuses](16-grilling-what-the-editor-refuses.md), rule 7), so a copy refuses what a create refuses.
- A Character and a Persona copy to each allowed target, and the copy's editor opens.
- A name clash is refused with a message that names the target, and the key suffix rule holds.
- Spec scenarios in `docs/specs/characters.md` and `personas.md`, with tests.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Built the Character and Persona copy on the editor services and handlers of tickets 18 and 19.

- **Application copy path**: `CopyPlace`, `CopyTarget`, `CopyContext`, `CopyKeyRule`, `choose_copy_key`, `persona_place_label`, and `FREE_TARGET_VALUE = "free"` in `src/application/utils/card_copy.rs`. `CharacterCatalogue::character_copy_context` / `copy_character` and `PersonaCatalogue::persona_copy_context` / `copy_persona` read the source card, replace its key, and write through the same `create_character_in` / `create_persona_in` path as create (no duplicated create checks), with `PortraitUploads::default()` so a copy shares the source's image path and stores no new upload.
- **Targets**: a Character copies to every World except its source World; a Persona copies from a World to Free Personas or another World, and from free to any World. The copy never enters its own place (400). A missing source or target answers 404. A copy carries the whole author's card, including Relationships (kept, and flagged when their Character is absent in the target); Triggers stay in the World because a Character copy carries none. Character copy keeps its key when free in the target, otherwise takes the first free `_2`, `_3`, ... suffix, and skips any candidate equal to a source Relationship's `with` key so the copied Relationship never names the copied card itself. Persona copy always suffixes because Persona keys are unique across all Personas. A suffixed key truncates its base to fit the 64-character key limit without a trailing `_` before the suffix. A same-place name clash and every create check are refused by the create path; a copy adds no World change and leaves a running Game unchanged.
- **HTTP and dialog**: `POST /characters/copy` and `POST /personas/copy` take urlencoded fields (`source_world_key`, `source_key`, `target_world_key`), with an omitted/empty `source_world_key` for a Free Persona and the `free` token for the Free Personas target. Invalid/refused copies answer 400 naming the rule or the clashing target; missing records answer 404. Success is an empty 200 with `X-Chronicler-Copy-Selection` and `X-Chronicler-Copy-Edit` naming the copy and its editor. Dialog fragments `GET /fragment/worlds/:world_key/characters/:key/copy`, `GET /fragment/worlds/:world_key/personas/:key/copy`, and `GET /fragment/personas/:key/copy` list only allowed targets, with `FREE_TARGET_VALUE = "free"` as the non-empty Free Personas option value (asked for in a one-World install), and `dashboard-dialog.js` handles the copy submission, selection, and opening the copy's editor.
- **Ticket 21 integration**: after merging the portrait upload ticket, a copied Character or Persona whose portrait names `/images/<hash>` passes the create's upload checks; the upload is shared, stays while either source or copy names it, and is deleted when the last card naming it is deleted.
- **Spec scenarios and tests**:
  - `docs/specs/characters.md` 51.15 (`test_character_copy_allowed_targets_key_rules_and_running_game_http`), 51.16 (`test_character_copy_refuses_own_world_content_clashes_missing_records_and_invalid_source_http`), 51.17 (`test_character_copy_suffix_fits_key_limit_and_skips_relationship_target_http`), 51.18 (`test_copying_a_character_shares_its_uploaded_portrait_until_both_are_deleted_http`).
  - `docs/specs/personas.md` 53.12 (`test_persona_copy_allowed_targets_key_rules_and_running_game_http`), 53.13 (`test_persona_copy_refuses_own_place_clashes_missing_records_and_invalid_source_http`), 53.14 (`test_persona_copy_dialog_in_one_world_offers_non_empty_free_target_http`).
  - `docs/specs/browser_personas.md` 54.4 (`check_copying_a_persona_selects_the_copy_and_opens_its_editor`, `tests/browser/personas.rs`).
  - Answer-word and HTML-form assertions: `tests/http/answer_words.rs`, `tests/http/screen.rs`.
