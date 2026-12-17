# Build the Trigger editor: create, edit, delete and reorder

Type: build (AFK)
Status: resolved
Blocked by: 16, 17

## Question

Let a person create, edit, delete and reorder the Triggers of a World from the Triggers group of the tree.

## Context

- **The editor** (the dialog shared by all three layouts of [the prototype](05-prototype-place-and-layout-of-the-editor.md)):
  - The name (`narration.name`), and a key that the editor fills from the name on create. The key is read-only after create.
  - The condition as one sentence: "Fires when the player has met [Character] [exactly | fewer than | at least] [N] times", which writes `character_id` and `requirement` (`operator` is `Eq`, `Lt` or `Gte`, and `threshold`).
  - An optional Room select from the World's map.
  - A repeat checkbox.
  - The direction (`narration.narration_prompt`).
- **The rules** ([the Trigger id](02-grilling-a-stable-id-for-a-trigger.md), [where a Trigger lives](15-grilling-where-a-trigger-lives.md), [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md)):
  - A key is unique within its World and fixed after creation.
  - An edit never resets a fired mark. A removed Trigger's marks are ignored, and a Retry of its event Narration runs from the stored record.
  - The first matching Trigger in the World's list fires, so the order matters.
  - A Trigger whose Character or Room the World lacks is kept, never fires, and is flagged.
- **Reorder** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 3): up and down arrows on each row of the Triggers pane, no drag. A move is a save.
- **The refusals:** [what the editor refuses](16-grilling-what-the-editor-refuses.md).

## What already exists

- `WorldCard::triggers` (a JSON column `worlds.triggers`, written by `update_world`), the Trigger type (`src/domain/model/trigger.rs`) and its evaluation in `src/domain/model/utils/game_rules.rs`. The World form keeps the Triggers when it saves (`update_world_handler` changes only its own fields of the stored card).
- A Trigger save needs no new storage write: it reads the World, changes its `triggers` list, and calls `update_world`. Each call reads the Triggers from `WorldBundle`, so an edit reaches the next call of every Game.
- The skip of a Trigger with a missing Character or Room exists (`evaluate_triggers`, `game_rules.rs:133`).

## Wiring

Routes for create, update, delete and move under the World (for example `/worlds/:key/triggers/...`), handlers in a new `src/adapters/driving/http/triggers/` module, and a method on `WorldCatalogue`. A move request names the Trigger key and the direction, so a stale page moves the Trigger it showed ("A request names what its control showed", `dashboard_design.md`).

## Tests (`tests/STRATEGY.md`)

- Tier 1: each save, each refusal, a move, and the two rule tests in Done when.
- Tier 3: a create, an edit, a move and a delete, with the convergence check.

## Failure modes

- **A create whose key the World holds** answers 400 and writes nothing.
- **An edit, a delete or a move of a Trigger that another tab deleted** answers 404 and writes nothing.
- **A move up of the first Trigger, or down of the last:** the arrow is disabled, and the server answers 400 if it gets the request.
- **A Character or Room select that names one deleted since the dialog opened:** the save keeps it, and the pane flags it (decided).

## Not in scope

- New kinds of condition: a Trigger with no Character, or with several ([where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 2).
- Triggers of one Scenario (map, Out of scope).

## Done when

- The refusals of [what the editor refuses](16-grilling-what-the-editor-refuses.md), rules 2, 4, 5 and 7, hold for a Trigger, each with a Tier 1 test. `scripts/validate_data.py` checks them in seed `triggers.json` files (rule 6).
- A person creates, edits, deletes and reorders Triggers, and the order shows in the preview.
- A test shows that an edited one-time Trigger that a Game already fired does not fire again there, and that a moved Trigger changes which one fires.
- A new spec, `docs/specs/triggers.md`, holds the scenarios, with tests.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Built the Trigger editor across domain validation, `WorldCatalogue`, HTTP handlers, Askama templates, dashboard auto-key JavaScript, seed validation, and end-to-end tests.

- **Domain and application**: added Trigger key and field validation in `src/domain/model/trigger.rs` and `MissingRecord::Trigger` in `src/application/errors.rs`. Added `get_world_details`, `create_trigger`, `update_trigger`, `delete_trigger`, and `move_trigger` on `WorldCatalogue` (`src/application/world_catalogue.rs`).
- **404 rule and shared helper**: an editor write whose path names a gone record (the World or the Trigger, create included) answers `404`. Extracted `answer_for_editor_error` in `src/adapters/driving/http/utils/error.rs` to map `Refusal::NotFound` to `404` while keeping `answer_for_error` unchanged. Documented the rule in `src/adapters/driving/http/utils/answer_words.rs` and `docs/diataxis/reference/frontend/dashboard.md`.
- **HTTP and UI**: added `src/adapters/driving/http/triggers/` with dialog openers (`GET /fragment/worlds/:key/triggers/new`, `GET /fragment/worlds/:key/triggers/:trigger_key/edit`) and POST handlers (`create`, `update`, `delete`, `move`). Added `TriggerFormTemplate` with the inline condition sentence, Room optgroups, repeat checkbox, narration direction, and missing Character/Room warning banner. Added preview action buttons and move arrows in `src/adapters/driving/http/worlds/templates/worlds.rs`.
- **Choices made**:
  - Allowed `Eq 0` and `Gte 0` while refusing `Lt 0` across `Trigger::validate_fields` and `scripts/validate_data.py`.
  - Normalized dialog auto-keys with NFKD accent stripping, leading non-letter trimming, a 64-character cap without trailing underscores, and manual-edit latch in `assets/dashboard-panels.js`.
  - Kept the Trigger order-stable on edit without resetting fired marks, and disabled out-of-bounds move arrows while refusing out-of-bounds POST moves with `400`.
- **Specs and tests**: added `docs/specs/triggers.md` (`51.1`–`51.8`, tested in `tests/http/triggers.rs`), `docs/specs/browser_triggers.md` (`52.1` in `tests/browser/triggers.rs`, `52.2` in `tests/browser/stub/worlds.rs`), and unit checks in `scripts/tests/test_validate_data.py`.
