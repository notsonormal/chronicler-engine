# Storage Reference

Two stores implement `ports.Store`: SQLite (`internal/adapters/storage/sqlite`) and in-memory (`internal/adapters/storage/memstore`, for `browser` storage mode and tests). Both follow one contract, and `internal/testkit/storesuite` runs its scenarios against both. A store never repairs bad data and never puts defaults in place of a lost record: the read fails.

## Opening a SQLite database

- A database with a schema version (`PRAGMA user_version`) above `len(Migrations())` fails to open with `ErrSchemaTooNew`. The check comes before WAL mode is turned on, and the database does not change.
- Invalid default Settings fail the open of a new database before the store creates or changes a file.
- One open store holds an exclusive `flock` on `<path>.lock`. A second open fails at once with `ErrDatabaseLocked`. `Close()` releases the lock and keeps the file, because a new file at that path would let two processes each hold a lock.
- A read-only open (`OpenReadOnly`) creates no directory and no database.

## Transactions and commit callbacks

- `Update` and `UpdateWorld` run their callback in one transaction, and an error from it writes nothing. A panic in an `Update` callback also rolls back every write.
- The callback works only through its arguments. A call back into the store can deadlock.
- `OnCommit` runs after a commit that changed rows, outside the write lock, so it can read the store. Opening, migration and seeding do not call it.
- `OnStoryCommit` runs before `OnCommit`, and only for a write that can change the story log.

## Shipped data and user copies

Shipped Worlds, Characters, Personas and presets are read-only. A read gives the user copy if one exists, else the shipped entry. The first edit of a shipped World stores a user copy of the whole World, which then hides later changes to the shipped files.

A **tombstone** is the persistent mark that a shipped World, Character or Persona was deleted. It hides the entry and reserves its key: a create or save with that key fails with `ErrKeyReserved`. A Character tombstone holds the World key and the Character id, so the id stays free in other Worlds. Deleting an entry that only the user made leaves no tombstone, and its key is free again.

`DeleteWorld` fails while a Game uses the World. It deletes the Characters and World Personas of the World. Free Personas stay.

## Ids without foreign keys

A Memory entry, a Card change and a history cut belong to one Swipe, and a foreign key deletes them with it. Their other Message ids (the covered range, the source Message) have no foreign key on purpose.

## LLM messages

- An LLM message belongs to at most one Game. `ResetGame` moves the messages of the old Game to the new Game. `DeleteGame` deletes them with the Game.
- `PruneLLMMessages` keeps the newest messages of each Game, and of the group with no Game. It never deletes the newest message of each Role, because Role health comes from it.
- `PurgeLLMPrompts` removes prompts and replies and keeps the rows. SQLite then runs `VACUUM` and `wal_checkpoint(TRUNCATE)`, so the removed bytes leave the database file and its sidecar files.

## Uploaded images

An uploaded image is stored by the SHA-256 hash of its bytes and served at `/images/<hash>`, so one file uploaded twice is one image. Character cards, Persona cards and stored Worlds are its references, including Markdown image links in the World description and Scenario text. Story text does not count.

A card upload, a World file import and a Game file import pass each image through `catalogue.IntakeImage`, and the store keeps the bytes that the check returns. The check returns its own output unchanged, so an image keeps its hash through an export and an import.

A write that changes or deletes a card or a World deletes, in the same transaction, the images that it stopped using and that have no other reference. Only those images are candidates, so a new upload stays until its card is saved. Saving a Character or Persona card, importing a World or a Game, and restoring a snapshot fail with `ErrUnknownImage` when a record they store names an image the store does not hold. A World edit is not checked.

## In-memory storage

The in-memory store uses no file and no lock. In `browser` storage mode, each visitor has one store, and all stores share one read-only copy of the shipped data.

- With a byte cap, a write that grows the store past it fails with `ErrStorageLimit` and changes nothing. The cap never refuses a write that does not grow the store.
- A snapshot holds the visitor's data, not the shipped data, and no LLM messages. A restore builds a new store and keeps every id. It refuses a snapshot that breaks the rules of the store or the byte cap.

## Encryption at rest

When a sealer is configured, SQLite seals non-empty Connection API keys with the `enc:v1:` envelope and leaves empty keys empty. Plain unprefixed keys still open so existing databases migrate on the next save. Opening a database that holds `enc:v1:` keys without a matching sealer fails on open instead of returning ciphertext as an API key; offline read-only export skips API keys and opens without a sealer.

## Document References

- [Game Flow Reference](game-flow.md) — the initial Game pointer and the lock order.
