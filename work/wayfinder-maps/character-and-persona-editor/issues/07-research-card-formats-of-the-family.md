# Research the card formats of SillyTavern and Marinara Engine

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

What do the Character and Persona card formats of SillyTavern and Marinara Engine hold? Which of their fields map to the fields of a Chronicler card, and which have no home here?

## Context

- **Why** (owner, charting round 1, Q2). Import and export of cards are in the fog of this map. This research decides whether they graduate. Adding them widens the destination, so the owner decides.
- `VISION.md`: players of those apps should find the same kind of play here, with the same words.
- Chronicler card fields: `data/schemas/character.schema.json`, and the fields after [Build the card structure](10-task-build-card-structure.md) (`secrets` added, `summary` removed).
- Use primary sources: the format specs and the source code of the two apps. Use the `/research` skill. A clone for research goes in `/tmp/research/<name>/`.

## Output

An asset in `../assets/` with a summary of at most ten lines first, then:

- each format, its version and its fields, with a source link for each claim;
- a field map to the Chronicler card: same meaning, near meaning, no home;
- what an import would lose and what an export would lose;
- the formats that the two apps read and write (for example a PNG with embedded JSON).

## Answer

Out of scope (owner, 2026-12-16). Characters and Personas are organised by World, and a card has no World, Rooms or Triggers, so the map drops card import and export. A copy between Worlds covers the need. See the map's Notes, "World first", and its Out of scope.
