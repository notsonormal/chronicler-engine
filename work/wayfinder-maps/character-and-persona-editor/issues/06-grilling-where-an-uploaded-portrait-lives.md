# Decide where an uploaded portrait lives

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Where does the engine keep a portrait that a person uploads, and what does it accept?

## Context

- **Decided** (owner, charting round 2, Q2). A person can upload a portrait, and can also pick an image that exists. The owner chose upload over the recommended pick-only.
- **Facts** (known, tree `06375654`):
  - A card holds `profile_image` and `headshot_image` as paths such as `data/images/carla.png` (`CharacterSheet`, `src/domain/model/character.rs`). The server serves the whole `data/` folder at `/data` (`src/adapters/driving/http/builders/router.rs`).
  - The database is the only source of truth at runtime, and runtime code reads no JSON file (`docs/diataxis/explanation/storage_design.md`). Nothing writes under `data/` at runtime today. Axum multipart is off (`Cargo.toml` enables only `ws`), and no route accepts a file upload.
  - [Choose the Portrait approach](../../character-art-from-code/issues/09-grill-choose-the-approach.md) is open. Its answer may change what a portrait is, for example an inline SVG from a text grid in place of a PNG.
- **A copy shares image files** (owner, 2026-12-16, [what a copy carries](14-grilling-what-a-copy-carries.md), 5). So an upload writes a new file and changes the path, never overwrites a file, and deletes a file only when no card names it.
- Read the state of the Portrait approach ticket before the grilling.

## Open questions for the grilling

- Where an uploaded image lives: a file that the server writes under `data/`, or a row in the database.
- Which formats and which size the engine accepts, and what it refuses.
- Whether an upload makes the headshot as a crop, or the person uploads both images.
- What happens to an image that no card names after an edit or a delete.

## Output

The answer. It feeds the build tickets of the editor (map, Not yet specified).
