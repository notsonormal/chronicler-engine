# Build the Character editor: create, edit and delete

Type: build (AFK)
Status: open
Blocked by: 16, 17

## Question

Let a person create, edit and delete a Character of a World from the Worlds tab, in the tabbed editor dialog of [the prototype](05-prototype-place-and-layout-of-the-editor.md).

## Context

- **The dialog** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answers 2, 4, 5): tabs Card · Relationships & Inventory · Portrait · Triggers, one Save and one Cancel for all tabs. The key is read-only after create.
  - **Card:** name, key, `description`, `personality`, `scenario`, `example_dialogue`, `secrets`.
  - **Relationships & Inventory:** relationship rows (a Character select and a text, add and remove) and inventory rows. A relationship with a missing Character is kept and flagged.
  - **Portrait:** two optional slots, headshot and profile picture, each with "Pick existing" from the seed images under `data/images/`. The upload comes in [21](21-build-the-portrait-upload.md). The hint says that the portrait strip shows the headshot, else the profile picture.
  - **Triggers:** the Triggers of the World that name her, as links. A link is disabled while the form has unsaved changes, with the hint "Save or Cancel first". Without changes, it opens the Trigger's editor ([20](20-build-the-trigger-editor.md)). Until that ticket lands, the link selects the Trigger in the tree.
- **The refusals:** [what the editor refuses](16-grilling-what-the-editor-refuses.md).
- **An edit reaches every Game at its next call** (map Notes, "One truth for a card"). After [the stored shape](03-task-build-the-stored-shape-and-trigger-ids.md), a Swipe state holds Character ids and `WorldBundle::view` reads the card from the World. No Busy check, as for a World edit (map Notes, "An edit during a Job").
- **The delete** ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md)):
  - It works while the World has Games, and they go on without her.
  - Her Triggers stay and never fire. Other Characters keep their relationships with her, flagged.
  - Her card changes in each Game are deleted with her, if [Build the card changes](11-task-build-card-changes.md) has landed. Whichever of the two tickets lands second builds this.
  - Her key is never reused in the World: a create treats it as taken. `DeletedSeedKey::Character` (`src/adapters/driven/storage/deleted_seeds.rs`) holds the World and the key. Record every deleted Character there, not only a seeded one.
  - The confirmation states the effect: how many Games of the World go on without her, that her Triggers stay but no longer fire (named), and which relationships will name nobody. It counts the World's Games and does not read the Swipe states.
- **The form shape.** Relationships and inventory are lists. Today's forms post `application/x-www-form-urlencoded` through axum's `Form`, which takes no repeated keys. Choose the form shape with `/codebase-design` (for example indexed field names, or one JSON field written by the page).
- Use the World editor's layers as the pattern: storage, `WorldCatalogue`, the handlers, the edit dialog. A Character service or a widened catalogue is a `/codebase-design` choice.

## Outside checks of the map that this ticket builds

- **Check 1, for a Character:** browser checks of create, edit and delete.
- **Check 2:** an HTTP test (tier 1, `ScriptedModel`) in which an edit of a Character through the editor's route reaches the next narrator prompt of a running Game, and the prompt of a Retry too.

## Not in scope

- The upload ([21](21-build-the-portrait-upload.md)), the copy ([22](22-build-the-copy.md)), the Trigger editor ([20](20-build-the-trigger-editor.md)).

## Done when

- A person creates, edits and deletes a Character from the tree, and each change shows in the preview after the screen load.
- The delete confirmation states the three effects, and a deleted key cannot be used again in its World.
- A new spec, `docs/specs/characters.md`, holds the HTTP and browser scenarios, with tests, including outside checks 1 and 2.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
