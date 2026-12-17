# Build the portrait upload

Type: build (AFK)
Status: open
Blocked by: 18

## Question

Let a person upload an image into a portrait slot of a Character or a Persona, and pick an uploaded image like a seed image.

## Context

- **Decided** ([the portrait upload](06-grilling-where-an-uploaded-portrait-lives.md)):
  1. Uploads live in the database, in an `images` table keyed by a hash of the content, served at `/images/<hash>`.
  2. An image field names a seed image by its path, as today, or an upload as `/images/<hash>`. "Pick existing" lists both kinds.
  3. PNG, JPEG and WebP up to 10 MB, with the type checked from the bytes. Everything else is refused, SVG and GIF included. No resize.
  4. Two optional slots, no crop.
  5. The upload goes with the card's Save. The editor previews the chosen file in the browser, and Cancel discards it. Nothing is stored before Save.
  6. An upload is deleted when the last card that names it changes away from it or is deleted, checked at each card save and delete. A seed image is never deleted.
- A copy shares its source's images ([what a copy carries](14-grilling-what-a-copy-carries.md), Answer 5), so rule 6 counts every card in every World and every Persona.
- **The form** becomes `multipart/form-data` for a card save. axum's `multipart` feature is off today (`Cargo.toml`). The page's single reader of answers (`docs/diataxis/explanation/dashboard_design.md`) must still read the answer.
- **A schema step** adds the `images` table (`MIGRATION_STEPS` in `src/adapters/driven/storage/utils/plumbing.rs`).

## Done when

- An upload in each slot of a Character and of a Persona saves, shows in the portrait strip of a Game, and survives a restart.
- A refused type or size answers 400 and stores nothing. Cancel stores nothing.
- An upload that no card names any more is gone after the save, and a shared one stays.
- Spec scenarios in `docs/specs/characters.md` and `personas.md`, with tests. A storage test covers the schema step.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
