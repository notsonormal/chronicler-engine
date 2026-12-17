# Build the portrait upload

Type: build (AFK)
Status: claimed
Blocked by: 18, 19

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
- **A schema step** adds the `images` table (`MIGRATION_STEPS` in `src/adapters/driven/storage/utils/plumbing.rs`). The last step today is version 51.
- **The body limit** (Plan review (2026-12-16, `/improve-ai-plan`, tree `c8efc14a`)). The router sets no body limit, so axum 0.7's default of 2 MB applies to `Multipart`. The seeded `gabriella.png` is 3.4 MB. Raise the limit with `DefaultBodyLimit` on the card save routes only, to just above 10 MB plus the form.
- **The image route.** `/images/<hash>` does not clash with the seed image routes, which mount under the seed directory (`/data/images`, `mount_seed_image_routes`). The portrait strip uses the image field as the `src` (`view_query.rs:133`), so an absolute `/images/<hash>` works there as is.

## Wiring

The card save routes of [18](18-build-the-character-editor.md) and [19](19-build-the-persona-editor.md) take `Multipart`. A `GET /images/:hash` route reads the `images` table through `Storage`. The image check (type from the bytes, size) sits in the application layer, so the handler only reads the parts.

## Failure modes

- **A body over the limit** answers 413. The page's reader shows it in the form like a 400.
- **A refused type** answers 400 in the form, and nothing is stored.
- **A Save that fails after the upload is read** (a refused name, a missing card): the image write and the card write are one transaction, so neither is stored.
- **A request for an unknown hash** answers 404.
- **The delete check of an unused upload** counts the image fields of every Character and every Persona in the same transaction as the card save or delete. If it fails, the save fails.

## Not in scope

- Room pictures, resizing, cropping.
- Deleting seed images.

## Done when

- An upload in each slot of a Character and of a Persona saves, shows in the portrait strip of a Game, and survives a restart.
- A refused type or size answers 400 and stores nothing. Cancel stores nothing.
- An upload that no card names any more is gone after the save, and a shared one stays.
- Spec scenarios in `docs/specs/characters.md` and `personas.md`, with tests. A storage test covers the schema step.
- `docs/diataxis/reference/storage.md` describes the `images` table.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
