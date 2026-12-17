# Build the Worlds tab as a tree with a preview pane

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Replace the flat World list of the Worlds tab with layout B of [the prototype](05-prototype-place-and-layout-of-the-editor.md): a tree of Worlds beside a read-only preview pane. This ticket builds reading only. The card editors come in later tickets.

## Context

- **Decided** ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 1): a tree on the left lists each World with three groups, Characters, World Personas and Triggers, and a "Free Personas" node. "Create New World" sits at the top of the tree. The right pane shows a read-only preview of the selected item: a World, a group, a Character, a Persona or a Trigger. "Edit World" still opens today's World form in the dialog, and Delete keeps today's World delete. The open nodes and the selected item are view state: they survive a reload, like the Settings sub-tab.
- **The look:** [the prototype](../assets/editor-prototype/README.md), `?variant=B`. Its markup is a sketch, not code to copy. Its invented data is tagged "prototype data".
- **The preview content:**
  - A World: description, counts of Characters, World Personas, Triggers and Rooms, and its Games count.
  - A Character: portrait (the headshot, else the profile picture), card text, relationships, inventory, and the Triggers that name her, each a link that selects the Trigger in the tree. These links are the only way from a Character to her Triggers, because the editor lists them as text ([18](18-build-the-character-editor.md)).
  - A Persona: portrait, card text, inventory.
  - The Triggers group: the ordered list, each Trigger as a sentence ("When the player is in Entrance Hall and has met Gabriella 0 times → Gabriella Introduction, once"), with the note that the first match fires.
  - Flags: a Trigger whose Character or Room the World lacks shows "never fires", and a relationship with a missing Character is flagged ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answers 3 and 5).
- **How the screen keeps it current** (`docs/diataxis/explanation/dashboard_design.md`). The `worlds` part is rendered by the server at each screen load. The selection is view state that the browser owns. The precedent is the Games page: `dashboard-screen.js` keeps it in `sessionStorage` (`chronicle.gamesPage`, lines 65-77) and adds it to the screen load (`&games_page=`, lines 290-308). The server parses it in `screen.rs` (`games_page_named`) into `ScreenView::games_page`. The selection follows the same path, so the server renders the preview of the selected item in the part. The open nodes of the tree stay in the browser only: an open Details is view state that a load keeps, and `sessionStorage` keeps it over a reload.
- **The preview amends a design rule** (Plan review (2026-12-16, `/improve-ai-plan`, tree `c8efc14a`)). "A list sends short rows" says that the full item opens in the dialog. With B, the tree sends short rows, and the one selected item renders in full in the pane. Update that section and "View state and tabs" of `dashboard_design.md` in this ticket. The other way, a preview loaded by its own request outside the part, breaks "only a screen load writes a part" and goes stale after an edit.
- **Edit, Copy… and Delete in the pane header** show only for the World in this ticket. The card tickets add theirs.

## What already exists

- `WorldsPanelTemplate` and `WorldFormTemplate` (`src/adapters/driving/http/worlds/templates/worlds.rs`), the `worlds` part (`src/adapters/driving/http/screen/handlers/parts.rs:57`), `assets/worlds.css`.
- `Storage::list_characters(world_id)`, `list_personas` (a `Persona` carries `world_key`), the World's `triggers` (`WorldCard::triggers`, a JSON column of `worlds`), and the Rooms in the World's map.
- Specs: `docs/specs/worlds.md` (Feature 25) and `docs/specs/browser_worlds.md` (Feature 29). The World list scenarios (25.8, 25.13, 25.23) change with the list.
- `render_worlds_part` ignores its `ScreenView` today (`parts.rs:153`). The World list already counts the Games of each World (Scenario 25.8). The screen part table of the tests is `tests/test_utils/screen_part_table.rs`.
- The game rules already skip a Trigger whose Character or Room is missing, and log why (`evaluate_triggers`, `src/domain/model/utils/game_rules.rs:133`). The preview flag shows the same two cases.

## Tests (`tests/STRATEGY.md`)

- Tier 1 (`tests/http/`): the preview of each kind and the flags, by a screen load with a selection. A stale selection and a malformed one.
- Tier 2 (`tests/browser/stub/`): the open nodes and the selection survive a reload.
- Tier 3 (`tests/browser/`): the World create, edit and delete from the tree. The convergence check renders the part with the same selection.

## Failure modes

- **A stale selection** (another tab deleted the item): the pane shows its World, and the World's absence falls back to the first World. No error.
- **A malformed selection value** answers 400, as a bad `games_page` does.
- **No World at all:** the tree shows only "Create New World" and "Free Personas", and the pane shows an empty-state line.
- **A World with an empty group:** the group shows an empty-state line, not a missing node.
- **A large card:** only the selected item renders in full, so the part stays small with many Worlds.

## Not in scope

- Create, edit, delete or copy of a Character, a Persona or a Trigger.
- A change to the World form itself.

## Done when

- The Worlds tab shows the tree and the preview pane on the seeded data, with every preview kind above.
- The selection and the open nodes survive a screen load, a tab change and a reload.
- The World create, edit and delete work from the tree as they work today.
- `dashboard_design.md` and `docs/diataxis/reference/frontend/dashboard.md` describe the tree and the preview.
- Spec scenarios in `docs/specs/worlds.md` and `browser_worlds.md` cover the tree, the preview and the flags, with tests. The convergence check passes.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

The Worlds tab now renders layout B of the prototype: a tree of Worlds (with Characters, World Personas, and Triggers) and Free Personas on the left, beside a read-only preview pane on the right.

- **What was built:**
  - `WorldDetails` and `WorldCatalogue::list_world_details` fetch each World's map and Characters alongside Personas and Game counts.
  - `WorldsSelection` (`src/adapters/driving/http/worlds/selection.rs`) owns both encoding and parsing of the `worlds_selection` screen query parameter (`world:<key>`, groups, Character, World Persona, Trigger, `free`, and `free:persona:<key>`).
  - `WorldsPanelTemplate` (`src/adapters/driving/http/worlds/templates/worlds.rs`) renders the tree with short rows and renders only the resolved selection in full in the preview pane (World overview with `Edit World` and `Delete`, group lists, ordered Trigger sentences with `"The first matching Trigger in this order fires."`, Character/Persona cards with portraits and Trigger links, and single Trigger details), plus `"never fires"` and `"names nobody"` flags.
  - `assets/dashboard-screen.js` and `assets/dashboard-panels.js` keep the opaque `worlds_selection` (`chronicle.worldsSelection`) and `<details data-tree-node data-keep="open">` open-node map (`chronicle.worldsOpenNodes`) in `sessionStorage` across screen loads, tab changes, and reloads, while `tests/test_utils/convergence.js` passes `&worlds_selection=` when diffing the `worlds` part.
  - `docs/diataxis/explanation/dashboard_design.md`, `docs/diataxis/reference/frontend/dashboard.md`, `docs/specs/screen.md`, and `docs/specs/browser_screen.md` document the tree, preview, selection, and view-state rules.

- **Choices made where the ticket was open:**
  1. **Selection parameter and percent-encoding:** Named the query parameter `worlds_selection` (`chronicle.worldsSelection`, `<html data-worlds-selection>`), with `WorldsSelection` as the sole encoder/decoder in `selection.rs`. Each key segment is RFC 3986 percent-encoded when building a value and percent-decoded when parsing, so keys containing `:` or `%` round-trip cleanly without breaking `:` segment splitting; JS treats the selection value as opaque, and descendant buttons inside `.world-pane` carry `data-worlds-parent-node` so `dashboard-panels.js` opens the parent `<details>` node without parsing `worlds_selection`.
  2. **Tree `<details>` structure:** Placed `<button data-worlds-sel>` as a sibling before `<details data-tree-node data-keep="open">` with `<summary>` positioned at the left chevron (`26px` wide), avoiding nested interactive controls inside `<summary>` while preserving native `<details>` open state across morphs.
  3. **Sorting, counts, and portraits:** Characters and Personas inside each group sort by name ignoring case (tie-break by key), Triggers keep their list order, World preview uses `CONTEXT.md` capitalization (`1 Game` / `N Games`), and card previews display both `Profile picture` and `Headshot` figures while tree thumbnails use headshot-else-profile.
  4. **In-scope actions:** Kept only `Create New World` at the top of the tree and `Edit World` / `Delete` on the World preview header; omitted `New`, `Edit`, `Copy…`, and `Delete` controls for Characters, Personas, and Triggers.
  5. **Stub server split:** Extracted World stub fixtures and handlers into `tests/test_utils/stub_server/worlds.rs` to keep `tests/test_utils/stub_server.rs` below the 2000-line file-length guardrail.

- **Spec scenarios:**
  - `docs/specs/worlds.md`: updated `25.8`, `25.13`, and `25.23`; added `25.37` (every preview kind; first numbered `25.32`, renumbered when `main`'s lorebook scenario took that number), `25.33` (missing Character/Room Trigger and relationship flags), `25.34` (stale selection fallback and empty Worlds empty state), `25.35` (malformed `worlds_selection` 400), and `25.36` (keys containing `:` percent-encoded and selectable).
  - `docs/specs/browser_worlds.md`: added `29.8` (tier-2 persistence of selection, Trigger link navigation, and open/collapsed nodes across loads, tab switches, and reloads), `29.9` (tier-2 stale-answer drop on selection click during an in-flight load), and `29.10` (tier-3 Create, Edit, and Delete World from the tree with convergence check).
