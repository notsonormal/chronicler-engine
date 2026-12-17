# Build the Trigger editor: create, edit, delete and reorder

Type: build (AFK)
Status: open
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
- **The link from a Character's editor** ([18](18-build-the-character-editor.md)) opens this editor in the dialog.

## What already exists

- `WorldCard::triggers` (a JSON column `worlds.triggers`, written by `update_world`), the Trigger type (`src/domain/model/trigger.rs`) and its evaluation in `src/domain/model/utils/game_rules.rs`. The World form keeps the Triggers when it saves.

## Done when

- A person creates, edits, deletes and reorders Triggers, and the order shows in the preview.
- A test shows that an edited one-time Trigger that a Game already fired does not fire again there, and that a moved Trigger changes which one fires.
- A new spec, `docs/specs/triggers.md`, holds the scenarios, with tests.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
