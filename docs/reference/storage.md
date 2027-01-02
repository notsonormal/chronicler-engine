# Storage Reference

Two stores implement `ports.Store`: SQLite (`internal/adapters/storage/sqlite`) and in-memory (`internal/adapters/storage/memstore`, for `browser` storage mode and tests). Both follow one contract, and `internal/testkit/storesuite` runs its scenarios against both. A store never repairs bad data and never puts defaults in place of a lost record: the read fails.

## Opening a SQLite database

- A database with a schema version (`PRAGMA user_version`) above the highest `Version` in `Migrations()` fails to open with `ErrSchemaTooNew`. The check comes before WAL mode is turned on, and the database does not change.
- `OpenSQLite` applies each migration in `Migrations()` whose `Version` is above `PRAGMA user_version`, in order and one transaction per step. If a migration fails, that step rolls back and `OpenSQLite` fails, while earlier steps that already committed remain committed. `OpenReadOnly` fails when `PRAGMA user_version` is below the newest `Version`.
- Invalid default Settings fail the open of a new database before the store creates or changes a file.
- One open store holds an exclusive `flock` on `<path>.lock`. A second open fails at once with `ErrDatabaseLocked`. `Close()` releases the lock and keeps the file, because a new file at that path would let two processes each hold a lock.
- A read-only open (`OpenReadOnly`) creates no directory and no database.

## Transactions and commit callbacks

- `Update`, `UpdateWorld` and `RevertWorld` run their callback in one transaction, and an error from it writes nothing. A panic in a callback also rolls back every write and leaves the store usable.
- `UpdateWorld` and `RevertWorld` change a World that is there, with its Characters and World Personas. Their callback gets them all, and the store writes only the records that the callback changed, in one transaction with the history. `UpdateWorld` records the history itself, so its callback sees none. The callback of `RevertWorld` gets the whole history, to take an earlier state from it. Free Personas have `SavePersona` and `DeletePersona`.
- The callback works only through its arguments. A call back into the store can deadlock.
- `OnCommit` runs after a commit that changed rows, outside the write lock, so it can read the store. Opening, migration and seeding do not call it.
- `OnStoryCommit` runs before `OnCommit`, and only for a write that can change the story log.

## Shipped data and user copies

Shipped Worlds, Characters, Personas and presets are read-only. A read gives the user copy if one exists, else the shipped entry. The first edit of a shipped World, Character or World Persona stores a user copy of that one record, which then hides later changes to the shipped files. The copy of a World is the whole World without its cards.

A **tombstone** is the persistent mark that a shipped World, Character or Persona was deleted. It hides the entry and reserves its key: a create or save with that key fails with `ErrKeyReserved`. A Character tombstone holds the World key and the Character id, so the id stays free in other Worlds. Deleting an entry that only the user made leaves no tombstone, and its key is free again.

`DeleteWorld` fails while a Game uses the World. It deletes the Characters and World Personas of the World. Free Personas stay.

`RevertWorld` is the only write that takes a deleted shipped card back: it removes the tombstone of a card that it writes. The card is then a user copy. `UpdateWorld` fails with `ErrKeyReserved` for such a card.

## World history

A store keeps the history of a World and decides nothing about it: `world.History` holds the rules for both stores.

- The newest Version is the World as it is now and has no record of its own. Each older Version, Undo step and Redo step holds only the records that differ from the state next to it.
- Version 1 is the World before its first edit. Version numbers only grow, so a number never names two Versions of one World.
- Undo and Redo are edits: they change the newest Version, or start a new one when the last edit is an hour old or more. A restore always starts a Version, and Undo takes it back. The list can then hold two Versions with the same content, because Undo of a restore brings the newest one back to the one before the restore.
- A restore of a Version that holds what the World holds now changes nothing.
- `DeleteWorld` deletes the history. `CreateWorld`, `ImportWorld` and a Game import that creates a World delete what a World with the same key left behind, as a shipped World can go away with an update. World files and Game files hold no history.
- A history row that does not decode fails an edit, Undo, Redo and a read of the history with a read error of the World, which changes nothing. `HasUndo` and `DeleteWorld` decode no row.

## Ids without foreign keys

A Memory entry, a Card change and a history cut belong to one Swipe, and a foreign key deletes them with it. Their other Message ids (the covered range, the source Message) have no foreign key on purpose.

## LLM messages

- An LLM message belongs to at most one Game. `ResetGame` moves the messages of the old Game to the new Game. `DeleteGame` deletes them with the Game.
- `PruneLLMMessages` keeps the newest messages of each Game, and of the group with no Game. It never deletes the newest message of each Role, because Role health comes from it.
- `PurgeLLMPrompts` removes prompts and replies and keeps the rows. SQLite then runs `VACUUM` and `wal_checkpoint(TRUNCATE)`, so the removed bytes leave the database file and its sidecar files.

## Uploaded images

An uploaded image is stored by the SHA-256 hash of its bytes and served at `/images/<hash>`, so one file uploaded twice is one image. Character cards, Persona cards and stored Worlds are its references, including Markdown image links in the World description and Scenario text. Story text does not count.

A card upload, a World file import and a Game file import pass each image through `catalogue.IntakeImage`, and the store keeps the bytes that the check returns. The check returns its own output unchanged, so an image keeps its hash through an export and an import.

Each Version and each Undo or Redo step is a reference too. A write that changes or deletes a card, a World or its history deletes, in the same transaction, the images that it stopped using and that have no other reference. Only those images are candidates. A new upload is stored by the write of the card that names it, in the same transaction, so a refused write leaves no image. Saving a free Persona and importing a World or a Game fail with `ErrUnknownImage` when a record they store names an image the store does not hold. An edit of a World fails only for such a reference that it adds: one that the World or its cards had before is never a reason. `RevertWorld` checks no reference. A snapshot restore does not check the references.

## In-memory storage

The in-memory store uses no file and no lock. In `browser` storage mode, each visitor has one store, and all stores share one read-only copy of the shipped data.

- With a byte cap, a write that grows the store past it first drops the oldest LLM messages, as far as `PruneLLMMessages` may drop them. Then it drops history: the oldest Versions of all Worlds, then the oldest Undo steps, then the oldest Redo steps. If it does not fit even then, it fails with `ErrStorageLimit` and changes nothing. The cap never refuses a write that does not grow the store.
- A snapshot holds the visitor's data, not the shipped data, and no LLM messages. A restore builds a new store and keeps every id. It leaves out the history of a World that is not there. It refuses a snapshot that breaks the rules of the store or the byte cap. Browser storage keeps the history compressed in the state, and reads it row by row up to the byte cap.

## Encryption at rest

When a sealer is configured, SQLite seals non-empty Connection API keys with the `enc:v1:` envelope and leaves empty keys empty. Plain unprefixed keys still open so existing databases migrate on the next save. Opening a database that holds `enc:v1:` keys without a matching sealer fails on open instead of returning ciphertext as an API key; offline read-only export skips API keys and opens without a sealer.

## Document References

- [Game Flow Reference](game-flow.md) — the Initial Game pointer and the lock order.
