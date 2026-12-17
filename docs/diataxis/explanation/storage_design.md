---
diataxis: explanation
title: Storage and Bootstrap Design
---

## The storage struct and its test decorator

`Storage` is one concrete struct, and every public method dispatches through one wrapper that resolves the backend. The `Test` decorator wraps the real backend and short-circuits only the methods that a test names. Every other call runs the production code path. Tests get deterministic failure injection with no per-trait mock struct.

A `Storage` holds no Game, so each caller names the Game it reads or writes. A Job therefore cannot write to a Game that a switch made active while the Job ran.

## One database file shared with external readers

The server shares its database file with `scripts/trial.py` and `sqlite3` inspection while it runs. A rollback-journal database locks the whole file, so a writer blocks a reader until the write ends. WAL journal mode lets a reader see the last committed state while a writer holds a transaction. The busy timeout makes a writer wait for a short lock instead of failing at once. This keeps the trial script and the server on one file without retry logic of their own.

The cost is the `-wal` and `-shm` sidecar files and a copy rule for a live database. A file copy that reads only the `.db` file can miss the committed rows in the `-wal` file.

## The change revision in the storage layer

Every save of data passes the one wrapper that dispatches a `Storage` method, or the commit of a transaction. The revision rises at those two points. So the LLM message recorder, Settings, prompt presets and Worlds raise it with no code of their own. One exhaustive map says which `StorageCall` writes. So the build stops a new call that does not say whether it writes, before the screen can go stale.

The revision is a counter, not a date, so it does not depend on the system clock. The revision lives in the storage adapter, because the storage adapter may not depend on the application layer.

## One base schema and few migration steps

An engine update can discard the saved Games, so an upgrade path from each old version earns nothing. A squash therefore folds the migration steps into the base schema. Checking the version at open turns a database from an older or newer schema version into one clear startup error instead of late SQL failures.

## The database as the sole source of truth at runtime

The engine reads seed JSON files once, at boot, and reads only the database after that. A runtime card carries no file pointer, so runtime code has no path back to the files. Code that reads a JSON file at runtime has crossed the bootstrap boundary.

A malformed `data/settings.json` stops the boot. The engine does not start with a half-read configuration.

## The seeding contract

Each property of seeding supports a development workflow:

- **Idempotent.** A re-run over a seeded database writes nothing new, so the engine can restart without a rebuild of the world catalogue.
- **Delete-preserving.** Boot seeding skips any key in `deleted_seeds` while accepting new seed files. Dashboard deletes leave JSON seed files untouched on disk, so the database tracks deleted keys instead. Leaving `deleted_seeds` intact on World creation ensures a deleted World's seed Characters and World Personas stay absent on restart.
- **Startup-blocking.** A partial seed has broken foreign-key edges, so the server binds only after seeding completes.
- **Non-fatal on a corrupt file.** A typo in one Character's file stops only that Character. The rest of the world stays playable, and the warning is in the log.

Worlds and maps seed before Characters and World Personas. Each Character or World Persona row references the numeric id of its world row.

## Transactions

Sequential statements allow a crash between two statements, which leaves a text with no state, or a state with no text. The transaction closes that gap. The Swipe holds its own Swipe state, so the common write is one Swipe row. A write that needs more than one row (create, a text save, a swipe switch, a delete) writes them in one transaction.

The dock record is a table of its own, so a Game settings Save writes only the `games` row while post-Quantifier Options write `game_docks` once Send opens.

`GameWriter` decides what a transaction holds, because it knows the request and checks the job id in the same hold. `Storage` supplies the mechanism and knows nothing of Jobs. A reader of a `Tx` method sees one record write, and a reader of `GameWriter` sees which records change together.

Every test that uses `Storage` runs on SQLite. A rollback and a failure in the middle of a transaction are properties of the real backend, and a fake would only mimic them.

The seed flow writes outside `GameWriter`. It runs at startup, not on a user request, and no concurrent reader exists then.

## The paired read helpers

`get_*` and `require_*` let the storage interface tell the caller which meaning of "missing" applies. A listing or an existence check treats absence as a valid state. A request that cannot proceed without the row gets a typed not-found error in place of an empty result that each caller would interpret.

Characters have no required-read helper, because the domain reads Characters as the roster of a world.

## Messages and Swipes

LLM narration is non-deterministic. The same input can give a strong paragraph on one run and a flat one on the next. Each Retry therefore adds a new `Swipe` to the same `Message` and keeps the previous one. A Retry costs a fresh LLM call, and the prior generation is not lost.

### Per-swipe state binding

Narration changes state: the Quantifier detects Characters and movement, and the game rules update the scene and the encounters. Two narrations of one input therefore leave two different game states. Each Swipe keeps the Swipe state of its own generation, so the text on screen and the world state always come from the same generation. A text-only swipe would show the text of one generation over the state of another: a "ghost state".

The current state is the Swipe state of the active Swipe of the last Message. A swipe switch and a delete change the current state by changing which Swipe is active. Nothing is copied or restored.

A Swipe state stores the ids of the Characters present. Each call resolves those ids against the World, so Character updates reach existing Games directly.

### Memory entries beside the Swipe state

The memory entries of the story memory form a list that grows with the story. The entries sit in their own table, tied to one Swipe. A Swipe state is copied into every new Swipe, and a Swipe made from a Draft also gets copies of the old Swipe's entries. The same rule that picks the current state also picks the entries. A swipe switch, a Retry or a delete changes the active Swipes, and the prompt shows the entries of the active Swipes only. The database cascade removes the entries of a deleted Swipe together with it.

### Two writes to one Swipe state

The story log shows a new text as soon as the narrator call returns, and the analysis follows a few seconds later. The Job therefore saves the text with its pre-analysis state first, and writes the analysed state after. The pre-analysis state is the start state of the generation, and it stays true until the analysis lands.

### Last-message-only swiping

Each Message depends on the state of the Message before it. That state is the Characters that one narration's Quantifier detected, and the Trigger that one event header recorded. A swipe on an earlier Message would rewind the state that every later Message was built on, so those Messages could not stand.

## Document References

- [Storage](../reference/storage.md) — the storage contract, the records of a Game and the deleted-seed invariants.
- [Startup and Bootstrap](../reference/startup.md) — the bootstrap boundary and the seeding order.
