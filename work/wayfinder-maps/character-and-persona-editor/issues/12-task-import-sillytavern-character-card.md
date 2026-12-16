# Import a SillyTavern character card in the dashboard

Type: task (AFK)
Status: resolved
Blocked by: 07

## Question

How does a player upload a SillyTavern PNG (or JSON) character card on the Worlds tab and import it as a Character of a chosen World?

## Context

- The owner confirmed in November 2026 that the Worlds tab should import a SillyTavern character card as a Character of a chosen World.
- Today only a standalone CLI script exists (`scripts/extract_sillytavern_png.py`), with no dashboard upload path.
- [Research the card formats of SillyTavern and Marinara Engine](07-research-card-formats-of-the-family.md) documents the exact PNG `tEXt` chunk (`chara` / V2 / V3) and JSON field mappings.
- This ticket reuses the Character creation storage path and portrait upload storage decided in [06](06-grilling-where-an-uploaded-portrait-lives.md) and the editor build tickets.

## Scope

1. Add a server-side parser for SillyTavern character cards (PNG embedded `chara`/`ccv3` JSON metadata plus direct JSON upload) based on the field mapping from [ticket 07](07-research-card-formats-of-the-family.md).
2. Extract the PNG image itself as the imported Character's portrait using the portrait storage rule from [ticket 06](06-grilling-where-an-uploaded-portrait-lives.md).
3. Add an import flow on the Worlds tab. Let the user pick a World, upload a SillyTavern card file, review mapped fields, and save.
4. Return clear validation errors for unsupported, corrupt, or oversized files and handle duplicate Character keys safely.
5. Add spec scenarios in `docs/specs/worlds.md` (or the Character editor spec) plus HTTP and browser tests covering a real PNG card fixture.

## Done when

- A player can upload a SillyTavern PNG card on the Worlds tab, pick a World, and save the Character with its portrait.
- Invalid or corrupt files fail with a clear user-facing message and leave the database unchanged.
- `python build.py --no-browser` and `python build.py browser` pass cleanly.

## Answer

Out of scope (owner, 2026-12-16). Characters and Personas are organised by World, and a card has no World, Rooms or Triggers, so the map drops card import and export. A copy between Worlds covers the need. See the map's Notes, "World first", and its Out of scope.
