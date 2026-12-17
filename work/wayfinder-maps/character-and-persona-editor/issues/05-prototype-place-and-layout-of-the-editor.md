# Prototype the place and the layout of the editor

Type: prototype (HITL)
Status: resolved
Blocked by: 15

## Question

How does a World's page lay out its Characters and its World Personas, how does the panel of free Personas look, where does the copy control sit, and how does the editor lay out the card, the relationships, the inventory, the Triggers and the portrait?

## Context

- **Narrowed** (owner, 2026-12-16, map Notes "World first"). The place is decided: the Worlds tab opens a World, and its page holds its Characters and World Personas. Free Personas have a panel of their own. There is no Character list outside a World. A copy control copies a Character to another World, and a Persona between a World and free ([what a copy carries](14-grilling-what-a-copy-carries.md)).
- **Decided** (owner, charting round 2, Q3). This prototype decides the place. It does not wait for [Decide the navigation and what a released player sees](../../dashboard-design/issues/09-navigation.md). One idea to test: Characters inside the World editor, Personas in a panel of their own.
- **The fields.** [Decide the structure of a Character card](../../../_closed/long-term-memory-and-state/issues/10-card-structure.md) (Answer) holds the fields after [Build the card structure](10-task-build-card-structure.md): `description`, `personality`, `scenario`, `example_dialogue` and `secrets`, with `summary` removed. Read [the data schema](../../../../data/schemas/character.schema.json) for the Triggers, the relationships and the inventory.
- **The pattern.** The World editor opens in the edit dialog (`#edit-dialog-body`), and a save answers an empty 200 (`docs/specs/worlds.md`). Follow `docs/diataxis/explanation/dashboard_design.md` and `docs/diataxis/reference/frontend/dashboard.md`.
- **The portrait.** A person can upload a portrait or pick an image that exists (owner, charting round 2, Q2). [Where an uploaded portrait lives](06-grilling-where-an-uploaded-portrait-lives.md) decides the storage, and this prototype shows only the control.
- **Triggers.** They are part of the first build. A Trigger has a condition and a direction. Show how a person reads and edits them, and how a Trigger names a Room.
- Use `/impeccable`. The prototype markup is a sketch, not code to copy.

- **Where Triggers show** (owner, 2026-12-16, [where a Trigger lives](15-grilling-where-a-trigger-lives.md), Answer 5). Triggers belong to the World: a Triggers section of the World page edits them, each naming one Character and maybe a Room. A Character's editor lists the Triggers that name her as links. This replaces "how the editor lays out ... the Triggers" in the Question.

- **Flags and the delete confirmation** (owner, 2026-12-16, [the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answers 3, 5, 6). The World's Triggers section flags a Trigger whose Character or Room is missing; a Character's editor flags a relationship with a missing Character. A Character delete confirmation says how many Games go on without her, that her Triggers stay but no longer fire, and which relationships will name nobody. A Persona delete that Games use is refused with their names.

- **The portrait slots** (owner, 2026-12-16, [the portrait upload](06-grilling-where-an-uploaded-portrait-lives.md), Answers 2, 4, 5). Two optional slots, headshot and profile picture, each with an upload or a pick from the existing images (seed and uploaded). A chosen file shows as a preview before Save; Cancel discards it.

## Output

A prototype as a linked asset, and the owner's choices on it. The choices feed the build tickets of the editor (map, Not yet specified).

## Answer

Owner, 2026-12-16. The prototype is [editor-prototype](../assets/editor-prototype/README.md): three layouts on real seed data, switchable by `?variant=A|B|C`, with invented data tagged "prototype data". Run `python3 work/wayfinder-maps/character-and-persona-editor/assets/editor-prototype/serve.py` and open the URL it prints. The owner chose **B, master-detail**, then accepted six proposals:

1. **The whole Worlds tab uses B.** A tree on the left lists each World with its Characters, World Personas and Triggers, and a "Free Personas" node. The right pane shows a read-only preview of the selected item with Edit, Copy… and Delete in its header. "Create New World" sits at the top of the tree. It replaces today's flat World list. "Edit World" still opens today's World form in the dialog. The open nodes and the selected item are view state and survive a reload, like the Settings sub-tab.
2. **The editor dialog has tabs.** A Character: Card · Relationships & Inventory · Portrait · Triggers. A Persona: Card · Inventory · Portrait. One Save and one Cancel cover every tab.
3. **The Triggers pane reorders with up and down arrows,** and says that the first matching Trigger fires. No drag.
4. **A Trigger link in the Character editor is disabled while the form has unsaved changes,** with the hint "Save or Cancel first". Without changes, it opens the Trigger's editor in the dialog. **Replaced on 2026-12-16** (owner, plan review of the build tickets): the editor's Triggers tab lists them as plain text with no links, because the links would add the page's first check of unsaved changes. See [18](18-build-the-character-editor.md).
5. **The Key field is read-only after create** in every editor (the prototype shows it editable by mistake).
6. **The prototype stays as this ticket's asset** until the editor's build tickets delete it.

Parts shared by all three layouts, and so kept as drawn: the Trigger editor (the condition reads "Fires when the player has met [Character] [exactly | fewer than | at least] [N] times", an optional Room, repeat, name, direction), the copy dialog (it asks only for the target), the delete confirmations, and the flags on a Trigger or a relationship that names a missing Character.

Not shown by the prototype (headless screenshots cannot): choosing a file from disk and its preview, and the stored `/images/<hash>` route. [The portrait upload](06-grilling-where-an-uploaded-portrait-lives.md) decides both.
