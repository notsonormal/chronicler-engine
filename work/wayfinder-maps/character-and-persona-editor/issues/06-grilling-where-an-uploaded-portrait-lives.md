# Decide where an uploaded portrait lives

Type: grilling (HITL)
Status: resolved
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

## Answer

Owner, 2026-12-16, an lplan of seven proposals, all accepted. Facts it rests on (known, `2cab7b30`): the dashboard shows one picture of a card, the headshot or else the profile picture, in the portrait strip (`view_query.rs`, `preferred_image`); the seeded pictures are PNGs up to 3.4 MB; the database lives in the git-ignored `db/`; [Choose the Portrait approach](../../character-art-from-code/issues/09-grill-choose-the-approach.md) is open and waits for nine tickets.

1. **Uploads live in the database,** in an `images` table keyed by the hash of the content, served at `/images/<hash>`. The database stays the one runtime truth, and a content key can never be overwritten, so a copy shares safely and the same upload is stored once.
2. **A card's image field names a seed image by its path, as today, or an upload as `/images/<hash>`.** The picker of existing images lists both. Seed images stay files under `data/`.
3. **PNG, JPEG and WebP, up to 10 MB,** with the type checked from the bytes. SVG, GIF and anything else are refused. No resize.
4. **Two optional slots, headshot and profile picture, with no crop.** The portrait strip keeps showing the headshot, else the profile picture.
5. **The upload goes with the card's Save** (multipart; axum's `multipart` feature is off today). The editor previews the file in the browser; Cancel discards it; nothing is stored before Save.
6. **An upload is deleted when the last card that names it changes away from it or is deleted,** checked at each card save and delete. Seed images are never deleted.
7. **It does not wait for the Portrait approach.** Art from code would add a kind of Portrait or fall back to these pictures, as that map's fog already says.

Room pictures stay out of scope. A Persona's images follow the same rules.
