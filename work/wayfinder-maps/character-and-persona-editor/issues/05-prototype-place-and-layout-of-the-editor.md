# Prototype the place and the layout of the editor

Type: prototype (HITL)
Status: open
Blocked by: —

## Question

Where in the dashboard does a person edit a Character and a Persona, and how does the editor lay out the card, the relationships, the inventory, the Triggers and the portrait?

## Context

- **Decided** (owner, charting round 2, Q3). This prototype decides the place. It does not wait for [Decide the navigation and what a released player sees](../../dashboard-design/issues/09-navigation.md). One idea to test: Characters inside the World editor, Personas in a panel of their own.
- **The fields.** [Decide the structure of a Character card](../../long-term-memory-and-state/issues/10-card-structure.md) (Answer) holds the fields after [Build the card structure](../../long-term-memory-and-state/issues/26-build-card-structure.md): `description`, `personality`, `scenario`, `example_dialogue` and `secrets`, with `summary` removed. Read [the data schema](../../../../data/schemas/character.schema.json) for the Triggers, the relationships and the inventory.
- **The pattern.** The World editor opens in the edit dialog (`#edit-dialog-body`), and a save answers an empty 200 (`docs/specs/worlds.md`). Follow `docs/diataxis/explanation/dashboard_design.md` and `docs/diataxis/reference/frontend/dashboard.md`.
- **The portrait.** A person can upload a portrait or pick an image that exists (owner, charting round 2, Q2). [Where an uploaded portrait lives](06-grilling-where-an-uploaded-portrait-lives.md) decides the storage, and this prototype shows only the control.
- **Triggers.** They are part of the first build. A Trigger has a condition and a direction. Show how a person reads and edits them, and how a Trigger names a Room.
- Use `/impeccable`. The prototype markup is a sketch, not code to copy.

## Output

A prototype as a linked asset, and the owner's choices on it. The choices feed the build tickets of the editor (map, Not yet specified).
