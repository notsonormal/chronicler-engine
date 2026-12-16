# Prototype the place and the layout of the editor

Type: prototype (HITL)
Status: open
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
