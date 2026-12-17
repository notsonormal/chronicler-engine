# Build the Worlds tab as a tree with a preview pane

Type: build (AFK)
Status: open
Blocked by: —

## Question

Replace the flat World list of the Worlds tab with layout B of [the prototype](05-prototype-place-and-layout-of-the-editor.md): a tree of Worlds beside a read-only preview pane. This ticket builds reading only. The card editors come in later tickets.

## Context

- **Decided** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 1): a tree on the left lists each World with three groups, Characters, World Personas and Triggers, and a "Free Personas" node. "Create New World" sits at the top of the tree. The right pane shows a read-only preview of the selected item: a World, a group, a Character, a Persona or a Trigger. "Edit World" still opens today's World form in the dialog, and Delete keeps today's World delete. The open nodes and the selected item are view state: they survive a reload, like the Settings sub-tab.
- **The look:** [the prototype](../assets/editor-prototype/README.md), `?variant=B`. Its markup is a sketch, not code to copy. Its invented data is tagged "prototype data".
- **The preview content:**
  - A World: description, counts of Characters, World Personas, Triggers and Rooms, and its Games count.
  - A Character: portrait (the headshot, else the profile picture), card text, relationships, inventory, and the Triggers that name her.
  - A Persona: portrait, card text, inventory.
  - The Triggers group: the ordered list, each Trigger as a sentence ("When the player is in Entrance Hall and has met Gabriella 0 times → Gabriella Introduction, once"), with the note that the first match fires.
  - Flags: a Trigger whose Character or Room the World lacks shows "never fires", and a relationship with a missing Character is flagged ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answers 3 and 5).
- **How the screen keeps it current** (`docs/diataxis/explanation/dashboard_design.md`). The `worlds` part is rendered by the server at each screen load. The selection is view state that the browser owns. The precedent is the Games page: `dashboard-screen.js` keeps it in `sessionStorage` (`chronicle.gamesPage`) and sends it with the screen load, so the server renders the pane for it. A selection that no longer exists (a deleted Character) falls back to its World.
- **Edit, Copy… and Delete in the pane header** show only for the World in this ticket. The card tickets add theirs.

## What already exists

- `WorldsPanelTemplate` and `WorldFormTemplate` (`src/adapters/driving/http/worlds/templates/worlds.rs`), the `worlds` part (`src/adapters/driving/http/screen/handlers/parts.rs:57`), `assets/worlds.css`.
- `Storage::list_characters(world_id)`, `list_personas` (a `Persona` carries `world_key`), the World's `triggers` (`WorldCard::triggers`, a JSON column of `worlds`), and the Rooms in the World's map.
- Specs: `docs/specs/worlds.md` (Feature 25) and `docs/specs/browser_worlds.md` (Feature 29). The World list scenarios (25.8, 25.13, 25.23) change with the list.

## Not in scope

- Create, edit, delete or copy of a Character, a Persona or a Trigger.
- A change to the World form itself.

## Done when

- The Worlds tab shows the tree and the preview pane on the seeded data, with every preview kind above.
- The selection and the open nodes survive a screen load, a tab change and a reload.
- The World create, edit and delete work from the tree as they work today.
- Spec scenarios in `docs/specs/worlds.md` and `browser_worlds.md` cover the tree, the preview and the flags, with tests. The convergence check passes.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
