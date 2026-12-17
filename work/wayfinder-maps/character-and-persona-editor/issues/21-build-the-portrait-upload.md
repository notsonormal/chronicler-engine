# Build the portrait upload

Type: build (AFK)
Status: resolved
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

## Answer

Built the portrait upload for Characters and Personas. The `images` table is schema step 54 (`create_images_table` in `src/adapters/driven/storage/utils/plumbing.rs`). A card's image field names an upload as `/images/<hash>`, where the hash is the SHA-256 of the bytes in lower-case hex.

- **Where the parts live.**
  - `src/adapters/driving/http/builders/card_submission.rs` is the one reader of a card form's multipart parts. Text fields fill the form, and `headshot_upload` and `profile_upload` fill `PortraitUploads`.
  - `src/application/portrait_upload.rs` checks size (10 MB) and type (PNG, JPEG, WebP, from the bytes) and builds the `StoredImage` rows.
  - `Storage::{create,update}_{character,persona}` write the new rows and the card in one transaction.
  - `ImageCatalogue` and `GET /images/:hash` (`src/adapters/driving/http/images/`) serve a row with a long-lived cache header. The picker lists the uploads after the seed images.
- **Delete check.** `Storage::delete_unused_images_in` runs in the transaction of each card save and delete and of a World delete. It counts the image fields of every Character in every World and every Persona, so a copy that shares its source's images (ticket 22) keeps them.
- **Choices where the ticket was open.**
  - The body limit is 21 MB (`2 × 10 MB + 1 MB`), set with `DefaultBodyLimit` on the six card save routes only. A single image over 10 MB but under the limit gets a 400, and a body over the limit gets a 413. `AnswerOutcome::TooLarge` (`answer_words.rs`) carries the 413, and the page's reader shows it like a 400, so the reader needed no change.
  - A file in a slot overrides the hidden field of that slot. The editor script clears the file input when a person picks an existing image or clicks Remove.
  - An empty file part with an empty file name (a slot with no file) means "no file". An empty file with a name is refused as a wrong type.
  - A save is refused with a 400 when an image field names an upload that has no row, inside the save transaction. That covers a made-up path and an upload that a delete removed while the editor was open.
  - The picker's `SeedImage` is renamed `PickableImage`. The HTTP tests post card saves as multipart through `post_card_form`. Two limits are known: I did not test in a real browser how a very large upload shows (a 413 against a connection reset), and the sweeps in `screen.rs` and `answer_words.rs` still post empty urlencoded bodies to the card save routes.
- **Specs and tests.**
  - `docs/specs/characters.md` 51.10 to 51.14 and `docs/specs/personas.md` 53.9 to 53.11, in `tests/http/portrait_uploads.rs`.
  - `docs/specs/browser_characters.md` 52.6, a stub browser check of the file preview (`tests/browser/stub/characters.rs`).
  - `tests/storage/images.rs` (restart, atomicity, the shared delete check, an unstored upload) and `test_migration_54_creates_images_table_matching_fresh_schema`.
  - `docs/diataxis/reference/storage.md` describes the `images` table.
