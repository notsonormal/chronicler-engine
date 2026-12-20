# Task: design and write the storage layer of an interactive fiction engine, in Go

You are a software designer and a Go programmer. After this task text come two parts:

1. a behaviour spec, in plain words;
2. a Go package of interfaces, plain data types, errors, and export wire structs (`internal/application/storespec`). It fixes what your storage implementation offers (`storespec.Design`, `storespec.Store`, `storespec.GameTx`) and its `GameExport` JSON format.

The spec describes the persistent storage of an interactive fiction engine: schema migrations, a file-backed SQLite store with an exclusive OS file lock, an in-memory store with the same behaviour, a read-only overlay of shipped resources with user copies and tombstones, atomic Game transactions, Rewrite chats, Story memory, Card changes, LLM message history with Role health preservation, reference-counted uploaded images, and read-only JSON export. Design that layer from these two parts alone, then write it.

## What you have

- The two parts below, and nothing else. You have no tools, no files and no other context.
- If you take a SQLite or Go storage pattern from another project, name the project and the idea in your Assumptions.
- You cannot ask questions during this task. Write them down in your output (section 9).

## The rules

- Meet every requirement `S1` to `S34` of the spec (and respect section 10, Not in scope).
- Do not change `internal/application/storespec`. Put your root package at `internal/adapters/storage/<name>` (with optional sub-packages under `internal/adapters/storage/<name>/...`). Your code implements `storespec.Store` and `storespec.GameTx`, and exports the exact function `func Design() storespec.Design` in that root package. If the contract stops you from meeting a requirement, say so in your Questions and write the nearest code that compiles.
- Use Go 1.27. The Go module is `github.com/notsonormal/chronicler-engine-go`. The target judge OS is Linux. Use only the Go standard library, `internal/application/storespec`, and `modernc.org/sqlite` v1.64.0 (pure-Go SQLite, no CGO). Do not add any other third-party library, and do not import `golang.org/x/sys/unix` directly.
- Import `modernc.org/sqlite` as `_ "modernc.org/sqlite"` and open SQLite with `sql.Open("sqlite", dsn)`. Keep `modernc.org/sqlite` isolated to your SQLite adapter package under `internal/adapters/storage/`. Per-connection pragmas (`foreign_keys=ON`, `synchronous=NORMAL`, `busy_timeout=5000`) must apply to every connection in the pool (for example via `modernc.org/sqlite`'s `_pragma=` DSN query parameters with URI-safe path encoding, or a custom driver connector). Write transactions must use `BEGIN IMMEDIATE` (for example via `_txlock=immediate` on the writer DSN or pinning a `*sql.Conn`).
- Keep stored row structs strictly private inside your adapter packages and separate from `storespec` types; do not put `db:` or `sql:` tags on `storespec` types.
- Keep each Go package under 2,000 production lines (split cleanly into sub-packages if needed, for example a shared/schema package and adapter packages).
- Both `OpenSQLite` and `OpenMemory` must be safe for concurrent callers under `go test -race`.
- For `OpenSQLite`, acquire an exclusive non-blocking lock on a sibling `<path>.lock` file using `syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)` (not `fcntl` `F_SETLK`, which is per-process and fails same-process contention), before opening SQLite, so a second concurrent open fails immediately with `storespec.ErrDatabaseLocked`. Release it by closing the file descriptor in `Close()` without unlinking `<path>.lock`.
- Take every timestamp from `Options.Clock` (defaulting nil to `time.Now().UTC()`), never directly from `time.Now()`.
- Leave no leaked goroutines, open handles, or held file locks after `Close()`.
- Do not add features that the spec does not ask for. If you think one is necessary, put it in your Questions.
- If two requirements disagree, say so. Do not drop either one without a word.
- Do not ask about a point that the spec already states.

## Output

Write one Markdown document with these sections, in this order.

1. **Summary.** The main ideas of the design, in at most 300 words.
2. **Schema and migrations.** Every table, primary key, foreign key, uniqueness and check constraint, and index; how `Migrations()` applies them with `PRAGMA user_version`; SQLite pragmas, writer/reader handles, and the OS file lock.
3. **Shipped overlay, user copies and tombstones.** How reads resolve user copies over shipped resources, how tombstones hide deleted shipped Worlds, Characters and Personas across restarts and reserve their keys, how World updates preserve Triggers, Lorebook and Objectives, how built-in presets stay read-only, and how boot Settings initialization works.
4. **Transactions, concurrency and commit callbacks.** How `Update` and Store-level mutations guarantee atomicity (`BEGIN IMMEDIATE` on SQLite, serialization in memory), how the read pool interacts with the writer, when `Options.OnCommit` runs, and how the design stays race-free under `go test -race`.
5. **Story invariants, Rewrite chats, memory, images and export.** How contiguous Swipe indexing and active Swipe bounds are enforced, how `UseDraft` copies memory entries and card changes except those covering the target Message, how `PruneLLMMessages` preserves the newest call per Role across all Games, how portrait reference-counted cleanup avoids racing with `PutImage`, and how `ExportGame` builds a consistent JSON snapshot without API keys.
6. **The code.** The Go source of every file, each in its own fenced block that starts with a line `// file: <path>`. Paths start with `internal/adapters/storage/<name>/` (your chosen root package name under `internal/adapters/storage/`, exporting `func Design() storespec.Design`). Include your own tests if you write any; they are not required.
7. **Requirement trace.** A table with one row for each requirement `S1` to `S34`: the section of your design and the function that meets it, and "forced" (the requirement leaves you one choice) or "free" (you chose among two or more options that meet it).
8. **Assumptions.** Each point where the spec is silent or unclear and you made a choice, with your reason.
9. **Questions for the owner.** For each question: why it matters, and the answer that you would take if nobody answers.

Make the design part as long as it must be. A length of 3,000 to 6,000 words before the code is a good target. Write all the code: no "the rest is similar" and no placeholders.

The two parts follow.

---

# Part 1: Storage specification

# Spec D2: storage, migrations, shipped overlay and export

Version 1. Written for a blind design: you get this spec and the fixed contract package `internal/application/storespec`. Nothing else describes today's engine.

## 0. About this spec

This spec states what callers and players can observe about the persistent storage of Chronicler Engine: opening and migrating a database, running an in-memory store with the same rules, overlaying user edits on read-only shipped data, keeping Games and their stories consistent under concurrency, storing model call records and uploaded portraits, and exporting one Game as JSON. This spec does not choose SQLite table names, column names, or internal stored structs. You choose the schema.

- A **requirement** has the form `S<n>`.
- Where a requirement names a contract error (for example `ErrInUse`), a type (for example `GameExport`), or a method (for example `UseDraft`), it names the symbol exported by `internal/application/storespec`.
- The word **scenario** in lower case means a test case; **Scenario** with a capital S means the starting state of a new Game in a World.
- **Game settings live on the Game record**, so an unreadable or missing Game or its settings returns `*ReadError{Record: RecordGame}`, whereas a missing app-wide Settings record returns `*ReadError{Record: RecordSettings}`.

### Words

Use these words with these meanings (the project glossary).

| Word | Meaning |
|---|---|
| Game | One play of a World by one Persona, with its own story. It has a stable generated name and a Display name. |
| Display name | The name of a Game that the player sees and can change, distinct from its stable generated name. |
| Game settings | The settings stored on one Game: its Narrator Mode, Perspective, Tense, four prompt presets, "Generate options after each narration", and Author's Note. |
| Author's Note | A lasting direction written by the player for one Game, outside the story. |
| World | A static authored template with its map of Regions and Rooms, Characters, Triggers, Lorebook, Scenarios and Objectives. Many Games can share one World. |
| Scenario | A starting state of a new Game in a World, with starting Room, opening text, Characters present, already-fired Triggers and starting Objective. |
| Objective | One step in a World's ordered list of story steps. One Objective is current in a Game. |
| Region | A named area of a World's map that groups Rooms. |
| Room | A place on a World's map, or an added Room created during a Game. |
| Lorebook | World data holding lore entries and each Character's loading mode and key words. |
| Lore entry | A named piece of World lore loaded always-on or by key word or Trigger. |
| Persona | The protagonist played in a Game, fixed for the Game's life. Either a World Persona (belongs to one World) or a Free Persona (belongs to no World). |
| Character | A person in a World whom the player does not play. |
| Message | One item of a Game's story. Every Message belongs to one Game and has one or more Swipes. |
| Swipe | One text of a Message with its own Swipe state. Swipes are indexed `0..n-1`; exactly one is active. |
| Swipe state | The Game state carried by one Swipe: Room, added Rooms, player-chosen flag, Characters present, encounters, fired Triggers, loaded entries anchored to Messages, and Objective progress. |
| Rewrite chat | At most one per Message: ordered player Rewrite requests and their Drafts. |
| Draft | A Rewrite text that becomes a Swipe only when the player uses it. |
| Memory entry | One immutable Story memory record describing a range of Messages, owned by one Swipe. |
| Card change | One lasting edit to a Character or Persona card in one Game, either owned by a Swipe (written by the memory writer) or unowned (written by the player). |
| Event record | The fired Trigger key, header name and direction attached to an event Narration Swipe. |
| Options | Pre-written Actions offered in the Game's dock, or an Options failure line shown in their place. |
| Connection | A named way to reach one model provider with its address, model, limits and optional API key. |
| Connection slot | Names the Connection for Narration, Quantifier, Impersonate or Options. Narration and Quantifier are required; empty Impersonate or Options uses Narration. |
| Mode default | The four prompt presets that a new Game takes for a Narrator Mode, or that a mode switch copies. |
| Role | A kind of model call with cross-Game health: Narrator, Quantifier, Options, Trigger or Story memory. |
| LLM message | The stored record of one model call, linked to at most one Game. |
| Tombstone | A persistent marker recording that a shipped World, Character or Persona was deleted, keeping it hidden across restarts and reserving its key. |

## 1. Opening, migrations, file lock and commit callbacks

**S1. Design entry points and options.** A storage implementation exports a `storespec.Design` containing `OpenSQLite(ctx, path, opts)`, `OpenMemory(opts)` and `Migrations()`. `Migrations()` returns an ordered, fresh copy each call of `Migration{Version, Name, SQL}` with contiguous versions `1..N` and no gaps. Each `Migration.SQL` contains DDL statements only (no `BEGIN` or `COMMIT`; the runner wraps each migration step in a transaction). `Options.Clock` is a `func() time.Time`; a nil `Options.Clock` defaults to `func() time.Time { return time.Now().UTC() }`. A nil `Options.OnCommit` is a no-op. All incoming non-zero timestamps (`Clock()`, `NewMessage.Timestamp`, `LLMMessage.At`) are normalized with `.UTC()`, stored and round-tripped with full nanosecond precision.

**S2. Building SQLite from empty and rejecting newer schemas.** `OpenSQLite` opens or creates the database at `path` and checks `PRAGMA user_version` **before** enabling `PRAGMA journal_mode=wal`. If the database already has `PRAGMA user_version > len(Migrations())`, `OpenSQLite` closes its handles, releases the file lock, and returns an error matching `ErrSchemaTooNew` without altering the database or creating `-wal`/`-shm` sidecar files. Otherwise it enables WAL mode and brings an empty database (`PRAGMA user_version = 0`) to version `N` by applying each migration from `Migrations()` in ascending order, or when `0 < user_version < len(Migrations())` applies only migrations with `Version > user_version`, recording each step's `Version` in SQLite `PRAGMA user_version` as that step commits.

**S3. SQLite durability and concurrency settings.** After passing the `PRAGMA user_version` check of S2, `OpenSQLite` enables WAL mode (`journal_mode=wal`). Per-connection pragmas (`foreign_keys=ON`, `synchronous=NORMAL`, `busy_timeout=5000`) apply to every connection in both writer and reader pools. Writes execute through a single writer handle using `BEGIN IMMEDIATE` transactions, while reads may use a separate read pool. Both `OpenSQLite` and `OpenMemory` are safe for concurrent callers under `go test -race`.

**S4. One store per database file.** `OpenSQLite` rejects empty or `":memory:"` paths with `ErrInvalidInput`. Opening a file-backed SQLite store acquires an exclusive, non-blocking `flock` lock on a sibling `<path>.lock` file before opening SQLite. A second concurrent `OpenSQLite` on the same database path (within the same process or from another process) fails immediately with `ErrDatabaseLocked` without waiting for `busy_timeout` and without modifying the database. Calling `Close()` is idempotent, releases all database handles, and closes the lock file descriptor without unlinking `<path>.lock` so a subsequent `OpenSQLite` on that path succeeds. In-memory stores take no file lock.

**S5. Commit callback.** `Options.OnCommit` runs after every committed write performed through a `Store` method or `Update` call after `OpenSQLite` or `OpenMemory` returns, with these exact counts:
- `Update(ctx, gameID, fn)` returning `nil`: fires once if `fn` called at least one mutating `GameTx` method, and 0 times if `fn` was read-only.
- `DeleteGame(ctx, missingID)` returning `nil` idempotently: 0 times.
- `PruneLLMMessages` deleting `0` rows: 0 times.
- `PutImage` for an already-stored `Hash`: 0 times (1 time when newly inserted).
- All other successful mutating `Store` methods: 1 time.

It never runs on reads, failed writes, rolled-back transactions, or during initial open migrations and boot seeding. It runs after the database write transaction has already committed (outside the write hold), so a callback can safely read from the store.

**S6. Atomic transactions and callback rule.** `Update(ctx, gameID, fn)` runs all reads and writes inside `fn(GameTx)` as a single atomic transaction scoped to `gameID`. Returning a non-nil error (or panicking) rolls back every write in that transaction; a panic is re-panicked after rollback. Callers must not call back into `Store` from inside `fn`. Every Store-level write method (`CreateGame`, `ResetGame`, `DeleteGame`, `SaveWorld`, `SaveTriggers`, `SaveLorebook`, `SaveObjectives`, `DeleteWorld`, `SaveCharacter`, `DeleteCharacter`, `SavePersona`, `DeletePersona`, `SavePreset`, `DeletePreset`, `SaveSettings`, `DeleteConnection`, `SetModeDefault`, `SetActiveGame`, `RecordCall`, `PruneLLMMessages`, `PutImage`) is itself a single atomic transaction. If `gameID` does not exist, `Update` returns `*ReadError{Record: RecordGame, Err: ErrNotFound}` without invoking `fn`.

**S7. In-memory parity.** `OpenMemory(opts)` provides the exact same behavior, error values, validation, tombstone semantics, transactional rollback, `OnCommit` firing, concurrency safety, and `GameExport` output as `OpenSQLite`, without requiring disk I/O or a file lock.

**S8. Stored representation separation.** Implementations keep stored row structs strictly private to the storage package and convert explicitly to and from `storespec` types. No `storespec` type is tagged with SQL or database tags.

## 2. Shipped resources, user copies and tombstones

**S9. Read-only shipped overlay.** `Options.Shipped` carries read-only shipped `Worlds` (each with its `Map`, `Scenarios`, `Triggers`, `Lorebook` and `Objectives`), `Characters` (scoped by `WorldKey`), `Personas` (World Personas with non-empty `WorldKey` and Free Personas with empty `WorldKey`), `Presets` (all built-in with `IsDefault: true`), and `DefaultSettings`. Shipped data is never mutated in place. Reads resolve as follows:
- If a stored user copy exists for the key (and is not tombstoned), return the user copy.
- Otherwise, if a shipped entry exists and no tombstone hides it, return the shipped entry (deep-copied so caller mutations cannot corrupt shipped data).
- Otherwise, return `*ReadError` wrapping `ErrNotFound` with the matching `Record`: `World` uses `RecordWorld`, `Character` uses `RecordCharacter`, `Persona` uses `RecordPersona`, `Preset` uses `RecordPreset`, and `Settings` uses `RecordSettings`.

For Game-scoped reads (`Game`, `Story`, `Dock`, `RewriteChats`, `MemoryEntries`, `CardChanges`, `ExportGame`), a missing `gameID` returns `*ReadError{Record: RecordGame, Err: ErrNotFound}`; corrupt Story, Swipe or Swipe state data returns `*ReadError{Record: RecordStory, ...}`, and a corrupt Dock returns `*ReadError{Record: RecordDock, ...}`. `Characters(ctx, worldKey)` returns `*ReadError{Record: RecordWorld, Err: ErrNotFound}` if `worldKey` is missing or tombstoned; otherwise it returns the visible Characters of `worldKey` sorted by `ID` ascending (a non-nil empty slice if none).

List methods (`Worlds`, `Characters`, `Personas`, `Presets`) return visible entries in deterministic ascending key/ID order (`Key` or `ID`).

**S10. Tombstones and reserved keys.** Deleting a shipped World, Character or Persona records a persistent tombstone that survives restarts and keeps that resource hidden from reads and lists. Character tombstones are scoped by `(WorldKey, CharacterID)`, so deleting a Character in one World never reserves that ID in another World. Creating or saving a World, Character or Persona (or calling `SaveTriggers`, `SaveLorebook`, or `SaveObjectives`) with a key hidden by a tombstone fails with `ErrKeyReserved`. Deleting a user-only (non-shipped) World, Character or Persona leaves no tombstone, so its key may be reused later.

**S11. Editing Worlds, Triggers, Lorebook and Objectives.**
- `SaveWorld(ctx, meta)` rejects empty `meta.Key` with `ErrInvalidInput` and atomically creates or updates the World's metadata, `Scenarios` and `Map` in one transaction without overwriting its `Triggers`, `Lorebook` or `Objectives`.
- When `SaveWorld` creates the first user copy of a shipped World, it seeds that user copy's `Triggers`, `Lorebook` and `Objectives` from the shipped World inside the same transaction. For a brand-new non-shipped World, `Triggers`, `Lorebook` and `Objectives` start empty.
- `SaveTriggers`, `SaveLorebook` and `SaveObjectives` each atomically replace only their own portion of the World. If the target World is shipped and has no user copy yet, they materialize the user copy first in the same transaction by copying `WorldMeta` (`Map`, `Scenarios`, etc.) and the other two sections from `Options.Shipped`. If the World is tombstoned, return `ErrKeyReserved`; if missing, return `*ReadError{Record: RecordWorld, Err: ErrNotFound}`.

**S12. Deleting a World.** `DeleteWorld(ctx, key)` fails with `ErrInUse` if any Game uses `key`. If no visible World has `key`, it returns `ErrNotFound`. Otherwise, in one atomic transaction, it removes any user copy of the World (and records a tombstone if `key` is shipped), removes all stored Characters and World Personas whose `WorldKey` equals `key`, and records tombstones for every shipped Character and every shipped World Persona belonging to `key` (whether or not a user copy was stored), leaves all Free Personas intact, and garbage-collects any uploaded portraits that were referenced by the deleted cards and now have zero remaining card references (see S32).

**S13. Saving and deleting Characters.**
- `SaveCharacter(ctx, c)` rejects empty `c.WorldKey` or empty `c.ID` with `ErrInvalidInput`, requires a visible World for `c.WorldKey` (`ErrNotFound` if missing, `ErrKeyReserved` if tombstoned), rejects a tombstoned shipped Character key with `ErrKeyReserved`, checks that any `/images/<hash>` portrait reference exists in storage (`ErrUnknownImage`), atomically stores the user copy, and garbage-collects any previously referenced uploaded portrait of that card that now has zero remaining references.
- `DeleteCharacter(ctx, worldKey, id)` returns `ErrNotFound` if no visible Character matches. Otherwise it removes any user copy, records a tombstone if shipped, leaves Games, Triggers and other Characters' static relationships untouched, and garbage-collects unreferenced portraits from the deleted card.

**S14. Saving and deleting Personas.**
- `SavePersona(ctx, p)` rejects empty `p.Key` with `ErrInvalidInput`, requires a visible World when `p.WorldKey != ""` (`ErrNotFound` if missing, `ErrKeyReserved` if tombstoned), rejects a tombstoned shipped Persona key with `ErrKeyReserved`, checks any `/images/<hash>` portrait reference (`ErrUnknownImage`), atomically saves the user copy, and garbage-collects unreferenced portraits from its previous stored copy.
- `DeletePersona(ctx, key)` fails with `ErrInUse` if any Game uses `key`. If no visible Persona has `key`, it returns `ErrNotFound`. Otherwise it removes any user copy, records a tombstone if shipped, and garbage-collects unreferenced portraits from the deleted card.

**S15. Built-in and custom prompt presets.** All shipped presets have `IsDefault: true` and cannot be edited or deleted: `SavePreset` checks `ErrReadOnly` **before** `ErrInvalidInput`, so `p.IsDefault == true` or a `p.ID` belonging to a shipped preset fails with `ErrReadOnly`, and `DeletePreset` on a shipped preset ID fails with `ErrReadOnly`. Custom presets are stored with `IsDefault: false`; `SavePreset` then validates non-empty `ID`, valid `Kind`, non-empty `AllowedModes` with every element a valid `NarratorMode`, and valid `ResponseLength` when non-empty (`ErrInvalidInput` otherwise). `DeletePreset(ctx, id)` returns `ErrNotFound` if no custom preset has `id`; otherwise, inside the same write transaction, it verifies that no Game's four preset slots and no Mode default's four preset slots reference `id` (`ErrInUse` if any does), closing the concurrent assign/delete race.

**S16. Boot Settings initialization and missing Settings.** Boot Settings seeding runs **only** when opening a brand-new database (`PRAGMA user_version == 0` before migrations in `OpenSQLite`; creation time in `OpenMemory`) AND `len(opts.Shipped.DefaultSettings.Connections) > 0`. It never re-seeds when reopening an existing database (`user_version > 0`) whose Settings row was deleted. When non-empty `opts.Shipped.DefaultSettings` fails S17 validation during open, the open call fails with that validation error, closes its handles, and releases the file lock. Once opened, `Settings(ctx)` fails loudly with `*ReadError{Record: RecordSettings, Err: ErrMissingSettings}` whenever the singleton row is absent; it never silently substitutes defaults.

## 3. App-wide Settings

**S17. Settings contents and validation.** `Settings` stores `Connections`, `Slots` (`Narration` and `Quantifier` required; `Impersonate` and `Options` optional), `TextCheck` (`Mode` and `IgnoredWords`), `Agents`, and `ModeDefaults` (mapping `NarratorMode` to a 4-ID `ModePresetBundle`). `SaveSettings(ctx, s)` atomically validates:
- At least one Connection is present (`ErrInvalidInput` if empty).
- Each Connection has a unique non-empty `ID` (`ErrInvalidInput` if empty or duplicated) and non-empty trimmed `Name` (`ErrInvalidInput` otherwise), stored with its trimmed `Name`; Connection names are unique ignoring letter case after trimming (`ErrDuplicateName`).
- `Slots.Narration` and `Slots.Quantifier` each name a Connection in `s.Connections` (`ErrInvalidInput` otherwise).
- When non-empty, `Slots.Impersonate` and `Slots.Options` each name a Connection in `s.Connections` (`ErrInvalidInput` otherwise).
- When non-empty, `TextCheck.Mode` is a valid `TextCheckMode` (`ErrInvalidInput` otherwise).

**S18. Deleting a Connection.** `DeleteConnection(ctx, id)` returns `*ReadError{Record: RecordSettings, Err: ErrMissingSettings}` if the singleton Settings row is absent. Otherwise it atomically verifies that `id` exists (`ErrNotFound`), refuses if it is the last Connection (`ErrInUse`), and refuses if `Slots.Narration == id` or `Slots.Quantifier == id` (`ErrInUse`). If `Slots.Impersonate == id` or `Slots.Options == id`, it clears those optional slot(s) to empty and removes the Connection in the same transaction.

**S19. Setting a Mode default.** `SetModeDefault(ctx, mode, presetID)` returns `*ReadError{Record: RecordSettings, Err: ErrMissingSettings}` if the singleton Settings row is absent. Otherwise it atomically verifies that `mode` is a valid `NarratorMode` (`ErrInvalidInput`), that `presetID` names a visible preset (`ErrNotFound`), and that `mode` is in that preset's `AllowedModes` (`ErrPresetModeNotAllowed`). It then sets the slot matching the preset's `Kind` in `Settings.ModeDefaults[mode]` (creating the map entry if absent).

## 4. Games and the active Game

**S20. Game record and Game settings.** Each `Game` holds `ID`, `WorldKey`, `PersonaKey`, unique stable generated `Name` (enforced by a uniqueness constraint in storage; duplicate fails with `ErrDuplicateName`), trimmed `DisplayName`, UTC `CreatedAt` and `UpdatedAt`, embedded `GameSettings` (`NarratorMode`, `Perspective`, `Tense`, four preset IDs, `OptionsAlwaysOn`, `AuthorsNote`), and optional `Failure` (`*FailureLine`). Reading a missing or unreadable Game returns `*ReadError{Record: RecordGame, Err: ...}`.

**S21. Active Game pointer.** `ActiveGame(ctx)` returns `(0, false, nil)` when no active Game is set. If the stored active pointer names a Game that does not exist, `ActiveGame(ctx)` returns `*ReadError{Record: RecordGame, Err: ErrNotFound}` and never silently clears or repairs the pointer. `SetActiveGame(ctx, id)` verifies that `id` exists (`ErrNotFound`) before updating the active pointer.

**S22. Listing saved Games.** `ListSavedGames(ctx, page, pageSize)` returns all Games **except** the active Game, ordered by `UpdatedAt` descending and then `ID` descending. If the active Game pointer is dangling (names a Game that does not exist), it returns `*ReadError{Record: RecordGame, Err: ErrNotFound}`. A `pageSize <= 0` defaults to `50` (`DefaultGamesPageSize`). A `page < 1` clamps to `1`. When `Total == 0`, it returns `Page: 1` with an empty non-nil `Items` slice. When `Total > 0` and `page` is past the last page, it clamps to the last page. `UpdateGameSettings` and story mutations bump `UpdatedAt`, moving that Game toward page 1.

**S23. Creating a Game.** `CreateGame(ctx, g)` rejects empty or whitespace-only `g.Name` or `g.DisplayName` (`ErrInvalidInput`) and runs one atomic transaction that:
1. Checks that `g.WorldKey` resolves to a visible World (`*ReadError{Record: RecordWorld, Err: ErrNotFound}` otherwise).
2. Checks that `g.PersonaKey` resolves to a visible Persona (`*ReadError{Record: RecordPersona, Err: ErrNotFound}` otherwise) and fits the World (`p.WorldKey == "" || p.WorldKey == g.WorldKey`; `ErrPersonaMismatch` otherwise).
3. Enforces uniqueness of `g.Name` (`ErrDuplicateName`).
4. Calls `Clock().UTC()` once and inserts the Game with trimmed `DisplayName`, `CreatedAt = UpdatedAt = now`, `Failure = nil`, and `g.Settings`.
5. Inserts the opening Message (`Kind: MessageOpeningNarration`, `Timestamp: now`) constructed from the World's Scenarios:
   - If the World has no Scenarios: one Swipe (index 0) with empty text, `CurrentRoomID: "start"`, empty initialized collections, and `ObjectiveProgress` starting at `world.Objectives[0].Key` when the World has Objectives.
   - If the World has Scenarios: one Swipe per Scenario in order (`Index: 0..k-1`), `ActiveSwipeIndex` set to the index matching `world.DefaultScenarioID` (when non-empty and found) else `0`. Each Swipe stores `Text` with `{{user}}` replaced by `strings.TrimSpace(p.Name)` (when non-empty), `EventRecord: nil`, `CurrentRoomID: scenario.StartingRoomID` (defaulting to `"start"` when `scenario.StartingRoomID == ""`), `CharactersPresent` keeping first-appearance order from `scenario.Characters` filtered to visible Characters of the World (deduplicated), `Encounters` setting `{TimesMet: 1, CurrentlyMeeting: true}` for each such Character, `FiredTriggers` copied verbatim from `scenario.FiredTriggers`, empty initialized `AddedRooms` and `LoadedEntries`, and `ObjectiveProgress` set to `scenario.Objective` (or `world.Objectives[0].Key` if the Scenario names none and the World has Objectives, with `NarrationCount: 0` and `Done: false`).
6. Inserts an empty dock (`Offered: nil, Failure: nil`) and sets the new Game as the active Game.

**S24. Resetting a Game.** `ResetGame(ctx, id, newName)` rejects empty or whitespace-only `newName` (`ErrInvalidInput`) and performs one atomic transaction that:
1. Reads the old Game (`*ReadError{Record: RecordGame, Err: ErrNotFound}` if missing) and its visible World and Persona.
2. Rejects `newName == oldGame.Name` with `ErrDuplicateName`. Creates a replacement Game with `Name: newName` (`ErrDuplicateName` if taken by any Game), fresh `CreatedAt = UpdatedAt = Clock().UTC()`, and the old Game's `WorldKey`, `PersonaKey`, `DisplayName` and `Settings` **even if a referenced preset ID was later deleted** (no preset existence check on reset).
3. Builds a fresh opening Message (using the rule in S23), an empty dock, and no Rewrite chats.
4. Re-associates all `LLMMessage` rows whose `GameID` equals `id` to the new Game's ID **before** deleting the old Game.
5. Deletes the old Game along with all its Messages, Swipes, Rewrite chats, Memory entries, Card changes and dock.
6. Sets the new Game as the active Game and returns its `GameID`.

**S25. Deleting a Game.** `DeleteGame(ctx, id)` checks existence first: if no Game has `id`, it succeeds idempotently (returns `nil`, with 0 `OnCommit` calls). If `id` exists and is the active Game, it refuses with `ErrActiveGame`. Otherwise, in one atomic transaction, it deletes the Game, all its Messages, Swipes, Rewrite chats, Memory entries, Card changes, dock, and all `LLMMessage` rows whose `GameID` equals `id`.

## 5. Messages, Swipes and Swipe state

**S26. Message and Swipe invariants.**
- Every Message carries one closed `MessageKind`: `MessageOpeningNarration`, `MessageTypedInput`, `MessageImpersonateInput`, `MessageNarration`, or `MessageEventNarration`.
- Every Message belongs explicitly to one Game (no default Game ID). Story order (oldest-first) is insertion order (`MessageID` ascending), and the "last Message" is the Message with the highest `MessageID` in that Game.
- Every Message has at least one Swipe, indexed contiguously `0..n-1`. `ActiveSwipeIndex` is always in `0..n-1`. Storage enforces these invariants on write and with schema constraints. Reading a Message with zero Swipes, non-contiguous indices, an out-of-range `ActiveSwipeIndex`, or missing Swipe state returns `*ReadError{Record: RecordStory, ...}` and never silently repairs data or treats missing state as opening.
- Every Swipe update checks the affected row count and returns `ErrNotFound` if the target row does not exist.

**S27. Story and Game writes inside `GameTx`.** Throughout this spec, "empties the dock" always clears both `Dock.Offered` and `Dock.Failure`.
- `SaveText(entries...)`: requires at least one entry (`ErrInvalidInput` if empty) and validates that every entry has a valid non-empty `NewMessage.Kind` (`ErrInvalidInput` otherwise). Inserts all entries in order, each with one Swipe indexed 0 (`ActiveSwipeIndex: 0`), defaulting zero `Timestamp` to `Clock().UTC()`. If any entry has kind `MessageOpeningNarration`, `MessageNarration` or `MessageEventNarration`, it empties the Game's dock in the same transaction. Bumps `UpdatedAt` and returns the new `MessageID`s in order.
- `AddSwipe(msgID, swipe)`: verifies `msgID` belongs to the Game (`ErrNotFound`) and is its last Message (`ErrNotLastMessage`). Appends the next contiguous Swipe, makes it active, bumps `UpdatedAt`, and empties the dock if the Message's kind is `MessageOpeningNarration`, `MessageNarration` or `MessageEventNarration`. Returns the new Swipe index.
- `AddEvent(msg)`: if `msg.Kind` is empty, defaults it to `MessageEventNarration`; any other non-event kind returns `ErrInvalidInput`. Defaults zero `Timestamp` to `Clock().UTC()`. Appends the Message with one Swipe indexed 0, empties the dock, bumps `UpdatedAt`, and returns the new `MessageID`.
- `SaveReading(msgID, state)`: replaces the active Swipe's `SwipeState` on `msgID` (`ErrNotFound` if missing or in another Game) and bumps `UpdatedAt`.
- `EditMessage(msgID, text)`: updates the active Swipe's `Text` on any existing Message of the Game (`ErrNotFound` if missing) and bumps `UpdatedAt`.
- `SetRoom(msgID, roomID, addedRoom)`: verifies `msgID` is the Game's last Message (`ErrNotFound` / `ErrNotLastMessage`). Sets the active Swipe's `CurrentRoomID = roomID` and `PlayerChosenRoom = true`; if `addedRoom != nil`, requires `addedRoom.ID == "" || addedRoom.ID == roomID` (`ErrInvalidInput` otherwise), normalizes `addedRoom.ID = roomID` when `addedRoom.ID == ""`, and stores it under `roomID` in `AddedRooms`. Bumps `UpdatedAt`.
- `SwitchSwipe(msgID, swipeIndex)`: verifies `msgID` is the last Message (`ErrNotFound` / `ErrNotLastMessage`) and `0 <= swipeIndex < len(Swipes)` (`ErrInvalidInput`). Even when `swipeIndex == ActiveSwipeIndex`, it sets `ActiveSwipeIndex = swipeIndex`, empties both `Dock.Offered` and `Dock.Failure`, clears `Game.Failure` to `nil`, and bumps `UpdatedAt`.
- `DeleteLast()`: refuses with `ErrCannotDeleteOpening` when the Game has only one Message (`ErrNotFound` if zero). Deletes the last Message and its Rewrite chat (cascading its Swipes, owned Memory entries and owned Card changes), empties the dock, clears `Game.Failure` to `nil`, and bumps `UpdatedAt`.
- `SetFailure(line)`: stores or clears (`nil`) `Game.Failure`. Does not bump `UpdatedAt`.
- `SetDock(dock)`: replaces the Game's dock (`Offered` and `Failure`). Does not bump `UpdatedAt`.
- `UpdateGameSettings(displayName, settings)`: trims `displayName` (`ErrInvalidInput` if empty after trim), updates `DisplayName` and `Settings`, and bumps `UpdatedAt`.

`LoadedEntries` maps each loaded `CharacterID` and `LoreKey` to the `MessageID` that anchored it. `ObjectiveProgress` holds `Done`, `CurrentKey`, and `NarrationCount`.

## 6. Rewrite chats, Drafts, Story memory and Card changes

**S28. Rewrite chats and Drafts.** Each Message has at most one Rewrite chat, surviving restarts. Requests are ordered oldest-first; each request has `ID`, `Text`, `ShownDraft` (0-based index into `Drafts`, or `-1` when empty), and ordered `Drafts` (`ID`, `Text`, `Used`, `CreatedAt`). Inside `GameTx`:
- `AddChatRequest(msgID, text)` verifies `msgID` belongs to the Game (`ErrNotFound`), creates its Rewrite chat if needed, appends the request with `ShownDraft: -1`, and returns `RequestID`. Does not bump `Game.UpdatedAt`.
- `StoreDraft(msgID, reqID, text)` verifies `msgID` belongs to the Game and `reqID` belongs to `msgID`'s Rewrite chat (`ErrNotFound`), appends an unused Draft with `CreatedAt = Clock().UTC()`, sets `ShownDraft` to the new Draft's 0-based index, and returns `DraftID`. Does not bump `Game.UpdatedAt`.
- `ShowDraft(msgID, reqID, draftIndex)` verifies `msgID` belongs to the Game (`ErrNotFound`), `reqID` is the **last** request of `msgID`'s Rewrite chat (`ErrNotFound` if missing, `ErrInvalidInput` if not last), and `0 <= draftIndex < len(Drafts)` (`ErrInvalidDraftIndex`), then sets `ShownDraft = draftIndex`. Does not bump `Game.UpdatedAt`.
- `UseDraft(msgID, draftID)` verifies `msgID` is the last Message (`ErrNotFound` / `ErrNotLastMessage`), `draftID` belongs to `msgID`'s Rewrite chat (`ErrNotFound`), and `!draft.Used` (`ErrDraftUsed`). Atomically it:
  1. Appends a new Swipe at `index = len(Swipes)` with `Text = draft.Text` and deep copies of the prior active Swipe's `EventRecord`, `GuideDirection`, `ImpersonateDirection` and `SwipeState`.
  2. Marks the Draft `Used = true`.
  3. Copies every `MemoryEntry` owned by `(msgID, priorActiveSwipeIndex)` that does **not** cover `msgID` (in story message order, an entry covers `msgID` when `pos(FirstMessageID) <= pos(msgID) <= pos(LastMessageID)`; if either `FirstMessageID` or `LastMessageID` is not found in story order, copy it and do not fail) onto `(msgID, index)`, assigning each copy a new `MemoryEntryID`.
  4. Copies every `CardChange` owned by `(msgID, priorActiveSwipeIndex)` whose `SourceMessageID != msgID` onto `(msgID, index)`, assigning each copy a new `CardChangeID` while preserving its original `CreatedAt`.
  5. Sets `ActiveSwipeIndex = index`.
  6. Empties the dock if the Message kind is `MessageOpeningNarration`, `MessageNarration` or `MessageEventNarration`.
  7. Bumps `UpdatedAt` and returns `index`.

**S29. Immutable Memory entries and Card changes.**
- `MemoryEntry` records are immutable once written; each belongs to one `(OwningMessageID, OwningSwipeIndex)` and covers `FirstMessageID..LastMessageID` with `StoryTime`, `Place`, `TookPart`, `Others`, `WhatHappened` and `Position`.
- `CardChange` records belong to one Game, with optional `(OwningMessageID, OwningSwipeIndex)` (`nil` for unowned player edits) and `Origin` (`OriginMemoryWriter` or `OriginPlayer`), `SourceMessageID`, target (`TargetKind`, `TargetID`, `TargetName`), `Field`, optional partner (`PartnerKind`, `PartnerID`, `PartnerName` for `FieldRelationship`), `ReplacedText`, `NewText` and UTC `CreatedAt`.
- Neither `SourceMessageID` nor `FirstMessageID`/`LastMessageID` may use a rejecting SQLite foreign key against Messages (unowned Card changes survive `DeleteLast()` and may have `SourceMessageID == 0`).
- `SaveMemoryEntries(msgID, swipeIndex, entries)` and `SaveCardChanges(msgID, swipeIndex, changes)` require `(msgID, swipeIndex)` to exist in the Game (`ErrNotFound`). Passing an empty slice still validates `(msgID, swipeIndex)` existence and returns `nil, nil`. Neither method bumps `Game.UpdatedAt`.
- `SaveCardChanges` sets `CreatedAt = Clock().UTC()` and defaults empty `Origin` to `OriginMemoryWriter`.
- `SaveManualCardChange(change)` stores an unowned Card change with `nil` owning Message and Swipe, sets `CreatedAt = Clock().UTC()`, defaults empty `Origin` to `OriginPlayer`, and does not bump `Game.UpdatedAt`.
- `MemoryEntries(ctx, gameID)` returns entries owned by the **active Swipe** of each Message of the Game, ordered by Message position in the story, then `Position` ascending, then `ID` ascending.
- `CardChanges(ctx, gameID)` returns all unowned Card changes and all Card changes owned by the **active Swipe** of any Message of the Game, ordered by `CreatedAt` ascending, then `ID` ascending.

## 7. LLM messages and Role health

**S30. Recording and reading LLM messages.** `RecordCall(ctx, msg)` validates non-empty valid `Role` and `Kind` (`ErrInvalidInput`), normalizes non-zero `At` to `.UTC()` (defaulting zero to `Clock().UTC()`), and stores one `LLMMessage` with a monotonic store-assigned `ID`, optional `GameID` (if non-nil, must reference an existing Game or return `ErrNotFound`), `Role`, `Kind`, `ConnectionName`, `Provider`, `Model`, UTC `At`, `RawRequest` and `RawResponse` bytes (without rejecting invalid JSON), `ParsedText`, `Error` and `UnpromptedEntries`. It is completely independent of `Update` and never modifies `Game.Failure`.
- `ListLLMMessages(ctx, gameFilter, limit)` returns newest first (`ID` descending). A `limit <= 0` defaults to `50` (`DefaultLLMMessagesLimit`). A nil `gameFilter` returns rows across all Games, including rows with `GameID == nil`. A non-nil `gameFilter` naming a missing Game returns an empty slice and `nil` error.
- `ListAllLLMMessages(ctx)` returns every row across all Games, including rows with `GameID == nil`, ordered by `ID` ascending.
- `NewestPerRole(ctx)` returns the newest row (`ID` descending) for each `Role` that has at least one row across all Games (including rows with `GameID == nil`), surviving restarts.

**S31. Pruning while preserving Role health.** `PruneLLMMessages(ctx, keepPerGame)` removes older rows so that each Game (and the group of rows with `GameID == nil`) retains at most `keepPerGame` newest rows (`keepPerGame < 0` returns `ErrInvalidInput`), **except** that the single newest row (`ID` descending) of each `Role` across the entire database is never deleted, even when `keepPerGame == 0`. Returns the number of deleted rows.

## 8. Uploaded images

**S32. Content-addressed portraits and reference-counted cleanup.**
- An uploaded `Image` is addressed by its lowercase 64-character hex SHA-256 `Hash` matching `Data`. Allowed MIME types are `image/png`, `image/jpeg` and `image/webp`. `PutImage(ctx, img)` validates non-empty `Data`, MIME type, lowercase hex hash format, and SHA-256 match (`ErrInvalidInput` otherwise). If `Hash` already exists, `PutImage` is an idempotent no-op (keeps the stored row and triggers 0 `OnCommit` calls). `Image(ctx, hash)` returns `ErrNotFound` when absent. `OpenMemory` deep-copies `Image.Data` on both `PutImage` and `Image`.
- Saving a Character or Persona whose `ProfileImage` or `HeadshotImage` starts with `/images/` requires the suffix hash to exist in storage (`ErrUnknownImage` otherwise). Static paths that do not start with `/images/` are untouched.
- Whenever a Character or Persona is updated or deleted, or a World is deleted, the store checks only the `/images/<hash>` hashes that were previously referenced by the mutated or deleted card(s) and, inside the same transaction, deletes any of those hashes that now have zero remaining references across all stored Character and Persona cards (`ProfileImage` and `HeadshotImage`). This avoids deleting an image concurrently uploaded by `PutImage` before its card save commits.

## 9. Read-only Game export

**S33. `GameExport` JSON format and read consistency.** `ExportGame(ctx, id)` runs in one consistent read view (single read transaction in SQLite) and returns a `GameExport` at `SchemaVersion: 1` (`ExportSchemaVersion`). A missing Game, World, Persona or Settings returns the matching `*ReadError`. Every non-`omitempty` slice and map field in `GameExport` must be initialized non-nil (`[]` or `{}` in JSON, never `null`). All timestamp strings (`ExportedAt`, `CreatedAt`, `UpdatedAt`, `Timestamp`, `ExportCardChange.CreatedAt`, `ExportLLMMessage.At`) use UTC `time.RFC3339Nano`:
- `game`: `id`, `world_key`, `persona_key`, `name`, `display_name`, `created_at`, `updated_at`, optional `failure` (`line`, `raw`), and `settings` (`narrator_mode`, `perspective`, `tense`, `presets` with four IDs, `options_always_on`, `authors_note`).
- `world`: `world_key`, `name`, `options_always_on`, `scenarios`, `objectives`, `persona` card, and `characters` sorted by `ID` ascending (each with static `relationships`).
- `story`: all Messages oldest-first; each Message carries `id`, `kind`, `timestamp`, `active_swipe_index`, and **all** `swipes` in index order. Each Swipe carries `index`, `active` (`bool`), `text`, optional `event_record`, optional `guide_direction`, optional `impersonate_direction`, `swipe_state`, `memory_entries` owned by that Swipe sorted by `Position` ascending then `ID` ascending, and `card_changes` owned by that Swipe sorted by `CreatedAt` ascending then `ID` ascending.
- `card_changes`: all active-Swipe and unowned Card changes of the Game ordered by `created_at` ascending then `id` ascending.
- `llm_messages`: all `LLMMessage` rows for the Game ordered by `id` ascending. Empty or whitespace-only `RawRequest`/`RawResponse` (`len(bytes.TrimSpace(raw)) == 0`) serializes as `null`; non-empty invalid JSON bytes serialize as a JSON string rather than failing export.
- `settings`: all configured `connections` in stored order (**with API keys completely omitted** — `ExportConnection` has no `api_key` field), `slots`, `agents` in stored order, and `presets` (`system`, `quantifier`, `impersonate`, `options`, each resolved through the visible preset overlay — shipped or custom — and omitted when absent/deleted, including `option_count` and `response_length`).

**S34. Full-store inspection for eval tools.** `ListAllGameIDs(ctx)` returns all stored `GameID` values ordered ascending. Together with `ListAllLLMMessages(ctx)` and `ExportGame(ctx, id)`, offline export and evaluation tools inspect every Game and model call without direct SQL access.

## 10. Not in scope

The storage layer does **not** implement:
- HTTP routing and response rendering.
- HTML templates.
- Prompt assembly and token budgeting.
- LLM calls and retries.
- Job, Autoplay and busy-state orchestration.
- `data/` file parsing on disk.
- CLI flag parsing.

---

# Part 2: Fixed Go contract package (`internal/application/storespec`)

## `internal/application/storespec/doc.go`

```go
// Package storespec is the fixed contract of Chronicler Engine storage.
//
// An implementation supplies a Design value holding constructors for a file-backed SQLite store,
// an in-memory store and the ordered immutable schema migrations. This package holds only
// interfaces, plain domain-level data types, sentinel errors, ReadError and the versioned
// GameExport JSON wire format. It performs no I/O and carries no database driver or SQL tags.
//
// # Shipped data, user copies and tombstones
//
// Shipped resources passed in Options.Shipped are read-only and never mutated in place. Reads
// resolve a stored user copy before a shipped resource of the same key, except that deleting a
// shipped World, Character or Persona records a tombstone so it stays hidden across restarts and
// its key stays reserved (ErrKeyReserved). Built-in prompt presets come from shipped data and
// cannot be edited or deleted (ErrReadOnly).
//
// # Concurrency and transactions
//
// Every Store method is safe for concurrent use. Update executes all reads and writes for one
// Game in a single atomic transaction; returning a non-nil error rolls back everything. A callback
// passed to Update must not call back into Store. Each Store-level mutation is itself one atomic
// transaction. Options.OnCommit runs once after each committed Store write, never on reads,
// rolled-back transactions, failed writes, or initial open migrations and seeding.
//
// # Errors
//
// Missing or unreadable Game, settings, World, Character, Persona, preset, story or dock reads
// return *ReadError wrapping the underlying cause (such as ErrNotFound or ErrMissingSettings), so
// callers can inspect both errors.As(err, &readErr) and errors.Is(err, target).
package storespec
```

## `internal/application/storespec/errors.go`

```go
package storespec

import "errors"

// Sentinel errors returned by Store and GameTx operations.
var (
	// ErrNotFound reports that the requested record does not exist (or is hidden by a tombstone).
	ErrNotFound = errors.New("record not found")
	// ErrInUse reports that a record cannot be deleted because another record references it,
	// or because it is the last Connection.
	ErrInUse = errors.New("record is in use")
	// ErrReadOnly reports an attempt to modify or delete a built-in prompt preset.
	ErrReadOnly = errors.New("built-in preset is read-only")
	// ErrKeyReserved reports an attempt to create or update a resource whose key belongs to a
	// deleted shipped World, Character or Persona.
	ErrKeyReserved = errors.New("shipped key is reserved by deletion")
	// ErrDuplicateName reports a duplicate Game stable name or case-insensitive trimmed Connection
	// name.
	ErrDuplicateName = errors.New("name already exists")
	// ErrActiveGame reports an attempt to delete the currently active Game.
	ErrActiveGame = errors.New("cannot delete the active game")
	// ErrNotLastMessage reports a mutation that applies only to the last Message of a Game.
	ErrNotLastMessage = errors.New("message is not the last message")
	// ErrCannotDeleteOpening reports an attempt to delete a Game's sole opening Message.
	ErrCannotDeleteOpening = errors.New("cannot delete the opening message")
	// ErrDraftUsed reports an attempt to use a Draft that has already become a Swipe.
	ErrDraftUsed = errors.New("draft is already used")
	// ErrInvalidDraftIndex reports a Draft index outside the request's Drafts.
	ErrInvalidDraftIndex = errors.New("draft index out of range")
	// ErrUnknownImage reports a card image reference to an uploaded hash that is not stored.
	ErrUnknownImage = errors.New("referenced uploaded image does not exist")
	// ErrMissingSettings reports that the singleton Settings record is absent after initial open.
	ErrMissingSettings = errors.New("settings record is missing")
	// ErrSchemaTooNew reports a database whose schema version exceeds the known migrations.
	ErrSchemaTooNew = errors.New("database schema version is newer than this binary")
	// ErrDatabaseLocked reports that another open store (in this process or another) holds the
	// exclusive file lock for the database path.
	ErrDatabaseLocked = errors.New("database file is already locked")
	// ErrPersonaMismatch reports a World Persona chosen for a different World.
	ErrPersonaMismatch = errors.New("persona cannot play in the selected world")
	// ErrPresetModeNotAllowed reports a preset that does not permit the target Narrator Mode.
	ErrPresetModeNotAllowed = errors.New("preset does not allow this narrator mode")
	// ErrInvalidInput reports a malformed argument, invalid enum or out-of-range value.
	ErrInvalidInput = errors.New("invalid input")
)

// Record names the logical stored record that failed to read.
type Record string

// Logical record names reported by ReadError.
const (
	RecordGame      Record = "game"
	RecordCharacter Record = "character"
	RecordPersona   Record = "persona"
	RecordSettings  Record = "settings"
	RecordStory     Record = "story"
	RecordWorld     Record = "world"
	RecordPreset    Record = "preset"
	RecordDock      Record = "dock"
)

// ReadError wraps a failure to read or decode a stored record.
type ReadError struct {
	Record Record
	Err    error
}

func (e *ReadError) Error() string {
	return "cannot read the " + string(e.Record) + ": " + e.Err.Error()
}

func (e *ReadError) Unwrap() error { return e.Err }
```

## `internal/application/storespec/export.go`

```go
package storespec

import "encoding/json"

// ExportSchemaVersion is the current wire-format version of GameExport.
const ExportSchemaVersion = 1

// GameExport is the versioned JSON export of one Game. JSON struct tags are defined solely on
// export types so the wire format stays fixed independently of storage representation.
// Every non-omitempty slice and map field must be initialized non-nil (so it marshals as [] or {},
// never null), and every timestamp string uses UTC time.RFC3339Nano.
type GameExport struct {
	SchemaVersion int                    `json:"schema_version"`
	ExportedAt    string                 `json:"exported_at"`
	Game          ExportGameInfo         `json:"game"`
	World         ExportWorldSnapshot    `json:"world"`
	Story         []ExportMessage        `json:"story"`
	CardChanges   []ExportCardChange     `json:"card_changes"`
	LLMMessages   []ExportLLMMessage     `json:"llm_messages"`
	Settings      ExportSettingsSnapshot `json:"settings"`
}

// ExportGameInfo describes the exported Game record.
type ExportGameInfo struct {
	ID          GameID             `json:"id"`
	WorldKey    WorldKey           `json:"world_key"`
	PersonaKey  PersonaKey         `json:"persona_key"`
	Name        string             `json:"name"`
	DisplayName string             `json:"display_name"`
	CreatedAt   string             `json:"created_at"`
	UpdatedAt   string             `json:"updated_at"`
	Failure     *ExportFailureLine `json:"failure,omitempty"`
	Settings    ExportGameSettings `json:"settings"`
}

// ExportFailureLine encodes a Game's failure line and details.
type ExportFailureLine struct {
	Line string `json:"line"`
	Raw  string `json:"raw"`
}

// ExportGameSettings encodes a Game's settings.
type ExportGameSettings struct {
	NarratorMode    NarratorMode       `json:"narrator_mode"`
	Perspective     Perspective        `json:"perspective"`
	Tense           Tense              `json:"tense"`
	Presets         ExportPresetBundle `json:"presets"`
	OptionsAlwaysOn bool               `json:"options_always_on"`
	AuthorsNote     string             `json:"authors_note"`
}

// ExportPresetBundle encodes the four preset IDs chosen by a Game.
type ExportPresetBundle struct {
	System      PresetID `json:"system"`
	Quantifier  PresetID `json:"quantifier"`
	Impersonate PresetID `json:"impersonate"`
	Options     PresetID `json:"options"`
}

// ExportWorldSnapshot captures the World, Persona and Character data used by the exported Game.
type ExportWorldSnapshot struct {
	WorldKey        WorldKey          `json:"world_key"`
	Name            string            `json:"name"`
	OptionsAlwaysOn bool              `json:"options_always_on"`
	Scenarios       []ExportScenario  `json:"scenarios"`
	Objectives      []ExportObjective `json:"objectives"`
	Persona         ExportPersona     `json:"persona"`
	Characters      []ExportCharacter `json:"characters"`
}

// ExportScenario encodes a World Scenario.
type ExportScenario struct {
	ID             ScenarioID    `json:"id"`
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	StartingRoomID RoomID        `json:"starting_room_id"`
	Text           string        `json:"text"`
	Characters     []CharacterID `json:"characters"`
	FiredTriggers  []TriggerKey  `json:"fired_triggers,omitempty"`
	Objective      ObjectiveKey  `json:"objective,omitempty"`
}

// ExportObjective encodes a World Objective.
type ExportObjective struct {
	Key       ObjectiveKey `json:"key"`
	Direction string       `json:"direction"`
	DoneWhen  string       `json:"done_when,omitempty"`
	DoneBy    TriggerKey   `json:"done_by,omitempty"`
}

// ExportPersona encodes the exported Game's Persona card.
type ExportPersona struct {
	Key             PersonaKey           `json:"key"`
	WorldKey        WorldKey             `json:"world_key,omitempty"`
	Name            string               `json:"name"`
	Description     string               `json:"description"`
	Personality     string               `json:"personality"`
	Scenario        string               `json:"scenario"`
	Secrets         string               `json:"secrets"`
	ExampleDialogue string               `json:"example_dialogue"`
	Inventory       []string             `json:"inventory"`
	Relationships   []ExportRelationship `json:"relationships,omitempty"`
	ProfileImage    string               `json:"profile_image,omitempty"`
	HeadshotImage   string               `json:"headshot_image,omitempty"`
}

// ExportCharacter encodes a World Character card with its static relationships.
type ExportCharacter struct {
	ID              CharacterID          `json:"id"`
	Name            string               `json:"name"`
	Description     string               `json:"description"`
	Personality     string               `json:"personality"`
	Scenario        string               `json:"scenario"`
	Secrets         string               `json:"secrets"`
	ExampleDialogue string               `json:"example_dialogue"`
	Inventory       []string             `json:"inventory"`
	Relationships   []ExportRelationship `json:"relationships,omitempty"`
	ProfileImage    string               `json:"profile_image,omitempty"`
	HeadshotImage   string               `json:"headshot_image,omitempty"`
}

// ExportRelationship encodes a static authored relationship line.
type ExportRelationship struct {
	With   CharacterID `json:"with"`
	Static string      `json:"static"`
}

// ExportMessage encodes one Message and all of its Swipes, oldest Message first.
type ExportMessage struct {
	ID               MessageID     `json:"id"`
	Kind             MessageKind   `json:"kind"`
	Timestamp        string        `json:"timestamp"`
	ActiveSwipeIndex int           `json:"active_swipe_index"`
	Swipes           []ExportSwipe `json:"swipes"`
}

// ExportSwipe encodes one Swipe, including its state and any owned Memory entries or Card changes.
type ExportSwipe struct {
	Index                int                 `json:"index"`
	Active               bool                `json:"active"`
	Text                 string              `json:"text"`
	EventRecord          *ExportEventRecord  `json:"event_record,omitempty"`
	GuideDirection       string              `json:"guide_direction,omitempty"`
	ImpersonateDirection string              `json:"impersonate_direction,omitempty"`
	SwipeState           ExportSwipeState    `json:"swipe_state"`
	MemoryEntries        []ExportMemoryEntry `json:"memory_entries"`
	CardChanges          []ExportCardChange  `json:"card_changes"`
}

// ExportEventRecord encodes the fired Trigger record attached to an event Narration Swipe.
type ExportEventRecord struct {
	TriggerKey TriggerKey `json:"trigger_key"`
	Name       string     `json:"name"`
	Direction  string     `json:"direction"`
}

// ExportSwipeState encodes the Swipe state.
type ExportSwipeState struct {
	CurrentRoomID     RoomID                          `json:"current_room_id"`
	AddedRooms        map[RoomID]ExportAddedRoom      `json:"added_rooms"`
	PlayerChosenRoom  bool                            `json:"player_chosen_room"`
	CharactersPresent []CharacterID                   `json:"characters_present"`
	Encounters        map[CharacterID]ExportEncounter `json:"encounters"`
	FiredTriggers     []TriggerKey                    `json:"fired_triggers"`
	LoadedEntries     ExportLoadedEntries             `json:"loaded_entries"`
	ObjectiveProgress ExportObjectiveProgress         `json:"objective_progress"`
}

// ExportAddedRoom encodes an added Room stored on a Swipe state.
type ExportAddedRoom struct {
	ID          RoomID   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	RegionID    RegionID `json:"region_id,omitempty"`
}

// ExportEncounter encodes one Character's encounter record.
type ExportEncounter struct {
	TimesMet         int  `json:"times_met"`
	CurrentlyMeeting bool `json:"currently_meeting"`
}

// ExportLoadedEntries encodes anchored Characters and Lore entries.
type ExportLoadedEntries struct {
	Characters map[CharacterID]MessageID `json:"characters"`
	Lore       map[LoreKey]MessageID     `json:"lore"`
}

// ExportObjectiveProgress encodes the Objective cursor and Narration count on a Swipe.
type ExportObjectiveProgress struct {
	Done           bool         `json:"done"`
	CurrentKey     ObjectiveKey `json:"current_key,omitempty"`
	NarrationCount int          `json:"narration_count"`
}

// ExportMemoryEntry encodes an immutable Memory entry owned by a Swipe.
type ExportMemoryEntry struct {
	ID               MemoryEntryID `json:"id"`
	OwningMessageID  MessageID     `json:"owning_message_id"`
	OwningSwipeIndex int           `json:"owning_swipe_index"`
	FirstMessageID   MessageID     `json:"first_message_id"`
	LastMessageID    MessageID     `json:"last_message_id"`
	StoryTime        string        `json:"story_time"`
	Place            string        `json:"place"`
	TookPart         []string      `json:"took_part"`
	Others           []string      `json:"others"`
	WhatHappened     string        `json:"what_happened"`
	Position         int           `json:"position"`
}

// ExportCardChange encodes one Card change record.
type ExportCardChange struct {
	ID               CardChangeID     `json:"id"`
	GameID           GameID           `json:"game_id"`
	OwningMessageID  *MessageID       `json:"owning_message_id,omitempty"`
	OwningSwipeIndex *int             `json:"owning_swipe_index,omitempty"`
	Origin           CardChangeOrigin `json:"origin"`
	SourceMessageID  MessageID        `json:"source_message_id"`
	TargetKind       CardTargetKind   `json:"target_kind"`
	TargetID         string           `json:"target_id"`
	TargetName       string           `json:"target_name"`
	Field            CardField        `json:"field"`
	PartnerKind      CardTargetKind   `json:"partner_kind,omitempty"`
	PartnerID        string           `json:"partner_id,omitempty"`
	PartnerName      string           `json:"partner_name,omitempty"`
	ReplacedText     string           `json:"replaced_text"`
	NewText          string           `json:"new_text"`
	CreatedAt        string           `json:"created_at"`
}

// ExportLLMMessage encodes one recorded model call. Invalid or empty raw payloads serialize as
// null or a JSON string rather than failing export encoding.
type ExportLLMMessage struct {
	ID                int64           `json:"id"`
	GameID            *GameID         `json:"game_id,omitempty"`
	Role              Role            `json:"role"`
	Kind              CallKind        `json:"kind"`
	ConnectionName    string          `json:"connection_name"`
	Provider          string          `json:"provider"`
	Model             string          `json:"model"`
	At                string          `json:"at"`
	RawRequest        json.RawMessage `json:"raw_request"`
	RawResponse       json.RawMessage `json:"raw_response"`
	ParsedText        string          `json:"parsed_text"`
	Error             string          `json:"error,omitempty"`
	UnpromptedEntries []string        `json:"unprompted_entries,omitempty"`
}

// ExportSettingsSnapshot captures app-wide Connections (without API keys), slots, agents and
// the Game's chosen prompt presets.
type ExportSettingsSnapshot struct {
	Connections []ExportConnection    `json:"connections"`
	Slots       ExportConnectionSlots `json:"slots"`
	Agents      []ExportAgent         `json:"agents"`
	Presets     ExportChosenPresets   `json:"presets"`
}

// ExportConnection deliberately omits API keys so secrets never leave storage in an export.
type ExportConnection struct {
	ID                ConnectionID `json:"id"`
	Name              string       `json:"name"`
	Provider          string       `json:"provider"`
	Model             string       `json:"model"`
	BaseURL           string       `json:"base_url,omitempty"`
	SingleUserMessage bool         `json:"single_user_message"`
	MaxContextTokens  int          `json:"max_context_tokens,omitempty"`
	MaxHistoryTokens  int          `json:"max_history_tokens,omitempty"`
	MaxOutputTokens   int          `json:"max_output_tokens,omitempty"`
	CallTimeoutSecs   int          `json:"call_timeout_secs,omitempty"`
	ReasoningEffort   string       `json:"reasoning_effort,omitempty"`
	ProviderOrder     []string     `json:"provider_order,omitempty"`
	PinProviderOrder  bool         `json:"pin_provider_order,omitempty"`
}

// ExportConnectionSlots encodes the assigned Connection IDs.
type ExportConnectionSlots struct {
	Narration   ConnectionID `json:"narration"`
	Quantifier  ConnectionID `json:"quantifier"`
	Impersonate ConnectionID `json:"impersonate,omitempty"`
	Options     ConnectionID `json:"options,omitempty"`
}

// ExportAgent encodes one configured Agent.
type ExportAgent struct {
	Name      string `json:"name"`
	AgentType string `json:"agent_type"`
	Enabled   bool   `json:"enabled"`
}

// ExportChosenPresets encodes the Game's four chosen presets when visible via the preset overlay
// (shipped or custom).
type ExportChosenPresets struct {
	System      *ExportPreset `json:"system,omitempty"`
	Quantifier  *ExportPreset `json:"quantifier,omitempty"`
	Impersonate *ExportPreset `json:"impersonate,omitempty"`
	Options     *ExportPreset `json:"options,omitempty"`
}

// ExportPreset encodes one prompt preset including OptionCount and ResponseLength.
type ExportPreset struct {
	ID             PresetID       `json:"id"`
	Name           string         `json:"name"`
	Kind           PresetKind     `json:"kind"`
	Role           string         `json:"role"`
	Instructions   string         `json:"instructions"`
	WritingStyle   string         `json:"writing_style"`
	OutputFormat   string         `json:"output_format"`
	AllowedModes   []NarratorMode `json:"allowed_modes"`
	IsDefault      bool           `json:"is_default"`
	OptionCount    *int           `json:"option_count,omitempty"`
	ResponseLength ResponseLength `json:"response_length,omitempty"`
}
```

## `internal/application/storespec/store.go`

```go
package storespec

import (
	"context"
	"time"
)

// Migration is one ordered, immutable SQLite schema step. Versions are numbered 1..N with no gaps.
type Migration struct {
	Version int
	Name    string
	SQL     string
}

// Options configures a Store when opened.
type Options struct {
	// Shipped holds the read-only shipped resources and initial default Settings.
	Shipped Shipped
	// OnCommit runs once after each committed Store write returned after Open succeeds. Nil is a no-op.
	OnCommit func()
	// Clock supplies UTC timestamps. Nil defaults to a clock returning time.Now().UTC().
	Clock func() time.Time
}

// Design exports the constructors and migration list of one storage implementation.
type Design struct {
	OpenSQLite func(ctx context.Context, path string, opts Options) (Store, error)
	OpenMemory func(opts Options) (Store, error)
	Migrations func() []Migration
}

// GameTx performs reads and atomic writes scoped to the single Game named by Store.Update.
// Returning a non-nil error rolls back every write in the transaction. A callback must not call
// back into Store.
type GameTx interface {
	// Game reads the Game record and its embedded Game settings.
	Game() (Game, error)
	// Story reads all Messages of the Game oldest-first, each with its Swipes in index order.
	Story() ([]Message, error)
	// Dock reads the Game's dock.
	Dock() (Dock, error)
	// RewriteChats reads all Rewrite chats of the Game keyed by MessageID.
	RewriteChats() (map[MessageID]RewriteChat, error)
	// MemoryEntries reads all Memory entries owned by the active Swipes of the Game's Messages.
	MemoryEntries() ([]MemoryEntry, error)
	// CardChanges reads all unowned Card changes and those owned by the active Swipes.
	CardChanges() ([]CardChange, error)

	// SaveText appends one or more Messages (each with one Swipe indexed 0) atomically and bumps
	// UpdatedAt. If any entry is a Narration, event Narration or opening Narration, it empties
	// the dock.
	SaveText(entries ...NewMessage) ([]MessageID, error)
	// AddSwipe appends the next contiguous Swipe to msgID (which must be the last Message),
	// makes it active, bumps UpdatedAt, and empties the dock for Narration, event Narration or
	// opening Narration Messages. Returns the new Swipe index.
	AddSwipe(msgID MessageID, swipe NewSwipe) (int, error)
	// AddEvent appends an event Narration Message with one Swipe, empties the dock and bumps
	// UpdatedAt.
	AddEvent(msg NewMessage) (MessageID, error)
	// SaveReading replaces the active Swipe's SwipeState on msgID and bumps UpdatedAt. Returns
	// ErrNotFound if msgID does not belong to this Game.
	SaveReading(msgID MessageID, state SwipeState) error
	// EditMessage updates the active Swipe's text on any Message of this Game and bumps UpdatedAt.
	EditMessage(msgID MessageID, text string) error
	// SetRoom updates the active Swipe's current Room (and optional added Room) on the last
	// Message, marks the Room player-chosen and bumps UpdatedAt.
	SetRoom(msgID MessageID, roomID RoomID, addedRoom *AddedRoom) error
	// SwitchSwipe sets the active Swipe on the last Message, empties the dock, clears the Game's
	// failure line and bumps UpdatedAt.
	SwitchSwipe(msgID MessageID, swipeIndex int) error
	// DeleteLast deletes the last Message, its Rewrite chat and cascaded Swipes, Memory entries
	// and Card changes, empties the dock, clears the failure line and bumps UpdatedAt. Refuses
	// with ErrCannotDeleteOpening if only one Message exists.
	DeleteLast() error
	// SetFailure writes or clears (when nil) the Game's failure line.
	SetFailure(line *FailureLine) error
	// SetDock replaces the Game's dock.
	SetDock(dock Dock) error
	// UpdateGameSettings trims displayName, updates Display name and Game settings, and bumps
	// UpdatedAt.
	UpdateGameSettings(displayName string, settings GameSettings) error

	// AddChatRequest appends a player Rewrite request (creating the Rewrite chat if needed) with
	// ShownDraft set to -1.
	AddChatRequest(msgID MessageID, text string) (RequestID, error)
	// StoreDraft appends an unused Draft to reqID on msgID and makes it the request's shown Draft.
	StoreDraft(msgID MessageID, reqID RequestID, text string) (DraftID, error)
	// ShowDraft selects draftIndex on the last Rewrite request of msgID.
	ShowDraft(msgID MessageID, reqID RequestID, draftIndex int) error
	// UseDraft promotes an unused Draft on the last Message into a new active Swipe (copying the
	// prior active Swipe's EventRecord, directions, SwipeState, and its Memory entries and Card
	// changes except those covering msgID itself), marks the Draft used, empties the dock for
	// Narration kinds, and bumps UpdatedAt. Returns the new Swipe index.
	UseDraft(msgID MessageID, draftID DraftID) (int, error)

	// SaveMemoryEntries stores immutable Memory entries on the given Swipe.
	SaveMemoryEntries(msgID MessageID, swipeIndex int, entries []NewMemoryEntry) ([]MemoryEntryID, error)
	// SaveCardChanges stores Card changes owned by the given Swipe.
	SaveCardChanges(msgID MessageID, swipeIndex int, changes []NewCardChange) ([]CardChangeID, error)
	// SaveManualCardChange stores an unowned Card change on the Game (nil owning Swipe).
	SaveManualCardChange(change NewCardChange) (CardChangeID, error)
}

// Store holds all persisted state of Chronicler Engine. All methods are safe for concurrent use.
type Store interface {
	// Close releases the database handles and, for file-backed SQLite, the exclusive OS file lock.
	Close() error

	// Update runs fn inside one atomic transaction scoped to gameID.
	Update(ctx context.Context, gameID GameID, fn func(GameTx) error) error

	// Worlds, Characters, Personas and Presets resolve user copies over shipped resources while
	// hiding tombstoned shipped entries.
	Worlds(ctx context.Context) ([]World, error)
	World(ctx context.Context, key WorldKey) (World, error)
	SaveWorld(ctx context.Context, w WorldMeta) error
	SaveTriggers(ctx context.Context, worldKey WorldKey, triggers []Trigger) error
	SaveLorebook(ctx context.Context, worldKey WorldKey, lorebook Lorebook) error
	SaveObjectives(ctx context.Context, worldKey WorldKey, objectives []Objective) error
	DeleteWorld(ctx context.Context, key WorldKey) error

	Characters(ctx context.Context, worldKey WorldKey) ([]Character, error)
	Character(ctx context.Context, worldKey WorldKey, id CharacterID) (Character, error)
	SaveCharacter(ctx context.Context, c Character) error
	DeleteCharacter(ctx context.Context, worldKey WorldKey, id CharacterID) error

	Personas(ctx context.Context) ([]Persona, error)
	Persona(ctx context.Context, key PersonaKey) (Persona, error)
	SavePersona(ctx context.Context, p Persona) error
	DeletePersona(ctx context.Context, key PersonaKey) error

	Presets(ctx context.Context) ([]Preset, error)
	Preset(ctx context.Context, id PresetID) (Preset, error)
	SavePreset(ctx context.Context, p Preset) error
	DeletePreset(ctx context.Context, id PresetID) error

	// Settings manages the singleton app-wide configuration.
	Settings(ctx context.Context) (Settings, error)
	SaveSettings(ctx context.Context, s Settings) error
	DeleteConnection(ctx context.Context, id ConnectionID) error
	SetModeDefault(ctx context.Context, mode NarratorMode, presetID PresetID) error

	// Game lifecycle and reads.
	ActiveGame(ctx context.Context) (GameID, bool, error)
	SetActiveGame(ctx context.Context, id GameID) error
	Game(ctx context.Context, id GameID) (Game, error)
	ListSavedGames(ctx context.Context, page, pageSize int) (GamePage, error)
	ListAllGameIDs(ctx context.Context) ([]GameID, error)
	CreateGame(ctx context.Context, g NewGame) (GameID, error)
	ResetGame(ctx context.Context, id GameID, newName string) (GameID, error)
	DeleteGame(ctx context.Context, id GameID) error

	Story(ctx context.Context, id GameID) ([]Message, error)
	Dock(ctx context.Context, id GameID) (Dock, error)
	RewriteChats(ctx context.Context, id GameID) (map[MessageID]RewriteChat, error)
	MemoryEntries(ctx context.Context, id GameID) ([]MemoryEntry, error)
	CardChanges(ctx context.Context, id GameID) ([]CardChange, error)

	// LLM call records and cross-Game Role health.
	RecordCall(ctx context.Context, msg LLMMessage) (int64, error)
	ListLLMMessages(ctx context.Context, gameFilter *GameID, limit int) ([]LLMMessage, error)
	ListAllLLMMessages(ctx context.Context) ([]LLMMessage, error)
	NewestPerRole(ctx context.Context) (map[Role]LLMMessage, error)
	PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error)

	// Content-addressed uploaded images.
	PutImage(ctx context.Context, img Image) error
	Image(ctx context.Context, hash string) (Image, error)

	// ExportGame returns a consistent read-only GameExport at ExportSchemaVersion.
	ExportGame(ctx context.Context, id GameID) (GameExport, error)
}
```

## `internal/application/storespec/story.go`

```go
package storespec

import "time"

// MessageKind is the single closed kind of a Message in a Game's story.
type MessageKind string

const (
	MessageOpeningNarration MessageKind = "opening_narration"
	MessageTypedInput       MessageKind = "typed_input"
	MessageImpersonateInput MessageKind = "impersonate_input"
	MessageNarration        MessageKind = "narration"
	MessageEventNarration   MessageKind = "event_narration"
)

// GameSettings holds the per-Game settings stored on the Game record.
type GameSettings struct {
	NarratorMode    NarratorMode
	Perspective     Perspective
	Tense           Tense
	Presets         ModePresetBundle
	OptionsAlwaysOn bool
	AuthorsNote     string
}

// Game is one play of a World by one Persona.
type Game struct {
	ID          GameID
	WorldKey    WorldKey
	PersonaKey  PersonaKey
	Name        string
	DisplayName string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Settings    GameSettings
	Failure     *FailureLine
}

// NewGame carries the inputs to create a new Game. The Store constructs its opening Message from
// the World's Scenarios.
type NewGame struct {
	WorldKey    WorldKey
	PersonaKey  PersonaKey
	Name        string
	DisplayName string
	Settings    GameSettings
}

// GamePage is one page of saved Games (excluding the active Game).
type GamePage struct {
	Items    []Game
	Total    int
	Page     int
	PageSize int
}

// Dock stores the Game's offered Options set and any Options failure line.
type Dock struct {
	Offered []string
	Failure *FailureLine
}

// EventRecord identifies the fired Trigger behind an event Narration Swipe.
type EventRecord struct {
	TriggerKey TriggerKey
	Name       string
	Direction  string
}

// AddedRoom is a Room added dynamically during a Game.
type AddedRoom struct {
	ID          RoomID
	Name        string
	Description string
	RegionID    RegionID
}

// Encounter tracks how many times the Persona has met a Character.
type Encounter struct {
	TimesMet         int
	CurrentlyMeeting bool
}

// LoadedEntries tracks Characters and Lore entries loaded into the prompt, anchored to the
// Message that loaded them.
type LoadedEntries struct {
	Characters map[CharacterID]MessageID
	Lore       map[LoreKey]MessageID
}

// ObjectiveProgress tracks the current Objective of a Swipe.
type ObjectiveProgress struct {
	Done           bool
	CurrentKey     ObjectiveKey
	NarrationCount int
}

// SwipeState is the complete Game state carried by one Swipe.
type SwipeState struct {
	CurrentRoomID     RoomID
	AddedRooms        map[RoomID]AddedRoom
	PlayerChosenRoom  bool
	CharactersPresent []CharacterID
	Encounters        map[CharacterID]Encounter
	FiredTriggers     []TriggerKey
	LoadedEntries     LoadedEntries
	ObjectiveProgress ObjectiveProgress
}

// Swipe is one text and Swipe state belonging to a Message.
type Swipe struct {
	Index                int
	Text                 string
	EventRecord          *EventRecord
	GuideDirection       string
	ImpersonateDirection string
	State                SwipeState
}

// NewSwipe carries the fields for appending a new Swipe or creating a Message.
type NewSwipe struct {
	Text                 string
	EventRecord          *EventRecord
	GuideDirection       string
	ImpersonateDirection string
	State                SwipeState
}

// Message is one item in a Game's story. Swipes are indexed contiguously 0..len(Swipes)-1, and
// ActiveSwipeIndex is always within that range.
type Message struct {
	ID               MessageID
	GameID           GameID
	Kind             MessageKind
	Timestamp        time.Time
	ActiveSwipeIndex int
	Swipes           []Swipe
}

// NewMessage carries one Message (with its single initial Swipe) to insert into a Game.
type NewMessage struct {
	Kind      MessageKind
	Timestamp time.Time
	Swipe     NewSwipe
}

// Draft is one Rewrite text belonging to a RewriteRequest.
type Draft struct {
	ID        DraftID
	Text      string
	Used      bool
	CreatedAt time.Time
}

// RewriteRequest is one player Rewrite request and its Drafts in order. ShownDraft is a 0-based
// index into Drafts, or -1 when Drafts is empty.
type RewriteRequest struct {
	ID         RequestID
	Text       string
	ShownDraft int
	Drafts     []Draft
}

// RewriteChat is the ordered Rewrite requests for one Message.
type RewriteChat struct {
	MessageID MessageID
	Requests  []RewriteRequest
}

// MemoryEntry is an immutable Story memory record owned by one Swipe.
type MemoryEntry struct {
	ID               MemoryEntryID
	OwningMessageID  MessageID
	OwningSwipeIndex int
	FirstMessageID   MessageID
	LastMessageID    MessageID
	StoryTime        string
	Place            string
	TookPart         []string
	Others           []string
	WhatHappened     string
	Position         int
}

// NewMemoryEntry carries the fields of an immutable Memory entry to save on a Swipe.
type NewMemoryEntry struct {
	FirstMessageID MessageID
	LastMessageID  MessageID
	StoryTime      string
	Place          string
	TookPart       []string
	Others         []string
	WhatHappened   string
	Position       int
}

// CardChange is one lasting edit to a Character or Persona card within a single Game.
// OwningMessageID and OwningSwipeIndex are nil for unowned player edits.
type CardChange struct {
	ID               CardChangeID
	GameID           GameID
	OwningMessageID  *MessageID
	OwningSwipeIndex *int
	Origin           CardChangeOrigin
	SourceMessageID  MessageID
	TargetKind       CardTargetKind
	TargetID         string
	TargetName       string
	Field            CardField
	PartnerKind      CardTargetKind
	PartnerID        string
	PartnerName      string
	ReplacedText     string
	NewText          string
	CreatedAt        time.Time
}

// NewCardChange carries the fields of a Card change to save.
type NewCardChange struct {
	Origin          CardChangeOrigin
	SourceMessageID MessageID
	TargetKind      CardTargetKind
	TargetID        string
	TargetName      string
	Field           CardField
	PartnerKind     CardTargetKind
	PartnerID       string
	PartnerName     string
	ReplacedText    string
	NewText         string
}

// LLMMessage is the stored record of one model call. RawRequest and RawResponse hold JSON bytes.
type LLMMessage struct {
	ID                int64
	GameID            *GameID
	Role              Role
	Kind              CallKind
	ConnectionName    string
	Provider          string
	Model             string
	At                time.Time
	RawRequest        []byte
	RawResponse       []byte
	ParsedText        string
	Error             string
	UnpromptedEntries []string
}
```

## `internal/application/storespec/types.go`

```go
package storespec

// Identifier types for stored entities.
type (
	GameID        int64
	MessageID     int64
	RequestID     int64
	DraftID       int64
	MemoryEntryID int64
	CardChangeID  int64

	WorldKey     string
	CharacterID  string
	PersonaKey   string
	RoomID       string
	RegionID     string
	PresetID     string
	ConnectionID string
	TriggerKey   string
	LoreKey      string
	ObjectiveKey string
	ScenarioID   string
)

// Default paging and query limits.
const (
	DefaultGamesPageSize    = 50
	DefaultLLMMessagesLimit = 50
)

// UploadedImagePrefix is the URL prefix for content-addressed uploaded portraits.
const UploadedImagePrefix = "/images/"

// Allowed MIME types for uploaded images.
const (
	ImagePNG  = "image/png"
	ImageJPEG = "image/jpeg"
	ImageWebP = "image/webp"
)

// NarratorMode chooses the narrator's stance in a Game.
type NarratorMode string

const (
	ModeNovel              NarratorMode = "novel"
	ModeInteractiveFiction NarratorMode = "interactive_fiction"
)

// Perspective chooses the grammatical perspective of narration.
type Perspective string

const (
	PerspectiveSecond Perspective = "second"
	PerspectiveThird  Perspective = "third"
)

// Tense chooses the grammatical tense of narration.
type Tense string

const (
	TensePresent Tense = "present"
	TensePast    Tense = "past"
)

// PresetKind identifies which prompt slot a preset fills.
type PresetKind string

const (
	PresetSystem      PresetKind = "System"
	PresetQuantifier  PresetKind = "Quantifier"
	PresetImpersonate PresetKind = "Impersonate"
	PresetOptions     PresetKind = "Options"
)

// ResponseLength is a System preset's narration length rule.
type ResponseLength string

const (
	LengthFlexible ResponseLength = "flexible"
	LengthShort    ResponseLength = "short"
	LengthModerate ResponseLength = "moderate"
	LengthLong     ResponseLength = "long"
)

// Role identifies a model-call role whose health is tracked across all Games.
type Role string

const (
	RoleNarrator    Role = "narrator"
	RoleQuantifier  Role = "quantifier"
	RoleOptions     Role = "options"
	RoleTrigger     Role = "trigger"
	RoleStoryMemory Role = "memory"
)

// CallKind identifies the specific call kind recorded in an LLM message.
type CallKind string

const (
	CallNarration   CallKind = "narration"
	CallImpersonate CallKind = "impersonate"
	CallEvent       CallKind = "event"
	CallQuantifier  CallKind = "quantifier"
	CallOptions     CallKind = "options"
	CallStoryMemory CallKind = "story_memory"
	CallRewrite     CallKind = "rewrite"
)

// TextCheckMode selects the player-input text check behavior.
type TextCheckMode string

const (
	TextCheckOff          TextCheckMode = "off"
	TextCheckSpell        TextCheckMode = "spell"
	TextCheckSpellGrammar TextCheckMode = "spell_grammar"
)

// LoadingMode chooses when a Lore entry or Character enters the prompt.
type LoadingMode string

const (
	LoadAlwaysOn LoadingMode = "always_on"
	LoadKeyed    LoadingMode = "keyed"
)

// RequirementOperator compares a Trigger's encounter count against its threshold.
type RequirementOperator string

const (
	OperatorEq  RequirementOperator = "Eq"
	OperatorGte RequirementOperator = "Gte"
	OperatorLte RequirementOperator = "Lte"
	OperatorLt  RequirementOperator = "Lt"
	OperatorGt  RequirementOperator = "Gt"
)

// CardChangeOrigin says who produced a Card change.
type CardChangeOrigin string

const (
	OriginMemoryWriter CardChangeOrigin = "memory_writer"
	OriginPlayer       CardChangeOrigin = "player"
)

// CardTargetKind says whether a Card change targets a Character or a Persona.
type CardTargetKind string

const (
	CardCharacter CardTargetKind = "character"
	CardPersona   CardTargetKind = "persona"
)

// CardField names the card field modified by a Card change.
type CardField string

const (
	FieldRole         CardField = "role"
	FieldScenario     CardField = "scenario"
	FieldSecrets      CardField = "secrets"
	FieldRelationship CardField = "relationship"
)

// Known provider names.
const (
	ProviderOpenRouter = "OpenRouter"
	ProviderOpenCodeGo = "OpenCodeGo"
	ProviderOllama     = "Ollama"
	ProviderMock       = "Mock"
)

// FailureLine stores the single status-display line and its disclosure details for a failed Job.
type FailureLine struct {
	Line string
	Raw  string
}

// Connection defines how to reach one model provider.
type Connection struct {
	ID                ConnectionID
	Name              string
	Provider          string
	Model             string
	APIKey            string
	BaseURL           string
	SingleUserMessage bool
	MaxContextTokens  int
	MaxHistoryTokens  int
	MaxOutputTokens   int
	CallTimeoutSecs   int
	ReasoningEffort   string
	ProviderOrder     []string
	PinProviderOrder  bool
}

// ConnectionSlots assigns Connections to call kinds. Narration and Quantifier are required;
// Impersonate and Options are optional (empty means use Narration).
type ConnectionSlots struct {
	Narration   ConnectionID
	Quantifier  ConnectionID
	Impersonate ConnectionID
	Options     ConnectionID
}

// TextCheck holds app-wide player-input text check settings.
type TextCheck struct {
	Mode         TextCheckMode
	IgnoredWords []string
}

// Agent configures an LLM helper agent.
type Agent struct {
	Name      string
	AgentType string
	Enabled   bool
}

// ModePresetBundle names the four prompt presets for a Narrator Mode or a Game.
type ModePresetBundle struct {
	System      PresetID
	Quantifier  PresetID
	Impersonate PresetID
	Options     PresetID
}

// Settings holds the app-wide singleton configuration.
type Settings struct {
	Connections  []Connection
	Slots        ConnectionSlots
	TextCheck    TextCheck
	Agents       []Agent
	ModeDefaults map[NarratorMode]ModePresetBundle
}

// Image holds one content-addressed uploaded portrait. Hash is the lowercase hex SHA-256 of Data.
type Image struct {
	Hash     string
	MIMEType string
	Data     []byte
}
```

## `internal/application/storespec/world.go`

```go
package storespec

// Room is an authored place on a World's map.
type Room struct {
	ID                    RoomID
	Name                  string
	Description           string
	Exits                 map[string]RoomID
	NavigationDescription string
	Items                 []string
	ImagePath             string
	RegionID              RegionID
}

// Region groups Rooms on a World's map.
type Region struct {
	ID    RegionID
	Name  string
	Rooms []Room
}

// Map is a World's authored map of Regions and Rooms.
type Map struct {
	ID      string
	Name    string
	Regions []Region
}

// Scenario defines a starting state for a new Game in a World.
type Scenario struct {
	ID             ScenarioID
	Name           string
	Description    string
	StartingRoomID RoomID
	Text           string
	Characters     []CharacterID
	FiredTriggers  []TriggerKey
	Objective      ObjectiveKey
}

// Objective is one step in a World's ordered story sequence.
type Objective struct {
	Key       ObjectiveKey
	Direction string
	DoneWhen  string
	DoneBy    TriggerKey
}

// TriggerRequirement checks a Character's encounter count.
type TriggerRequirement struct {
	Operator  RequirementOperator
	Threshold int
}

// TriggerNarration holds the event header name and direction for a Trigger that narrates.
type TriggerNarration struct {
	Name      string
	Direction string
}

// TriggerLoads lists Characters and Lore entries loaded when a Trigger fires.
type TriggerLoads struct {
	Characters []CharacterID
	Lore       []LoreKey
}

// Trigger is an authored World condition that can load entries or cause an event Narration.
type Trigger struct {
	Key         TriggerKey
	CharacterID CharacterID
	Requirement *TriggerRequirement
	Narration   *TriggerNarration
	Repeat      bool
	RoomID      RoomID
	RegionID    RegionID
	Loads       TriggerLoads
	Objective   ObjectiveKey
	After       *int
}

// CharacterLoadRule configures when a Character card enters the prompt.
type CharacterLoadRule struct {
	CharacterID CharacterID
	Mode        LoadingMode
	Keys        []string
}

// LoreEntry is a named piece of World lore in a Lorebook.
type LoreEntry struct {
	Key  LoreKey
	Name string
	Text string
	Mode LoadingMode
	Keys []string
}

// Lorebook holds a World's lore entries and Character loading rules.
type Lorebook struct {
	CharacterModes []CharacterLoadRule
	Entries        []LoreEntry
}

// Relationship is an authored static relationship line pointing to another Character.
type Relationship struct {
	With   CharacterID
	Static string
}

// CardSheet holds the fields shared by Character and Persona cards.
type CardSheet struct {
	Name            string
	Description     string
	Personality     string
	Scenario        string
	Secrets         string
	ExampleDialogue string
	Inventory       []string
	Relationships   []Relationship
	ProfileImage    string
	HeadshotImage   string
}

// Character belongs to one World and is not played by the player.
type Character struct {
	WorldKey WorldKey
	ID       CharacterID
	CardSheet
}

// Persona is the protagonist played in a Game. An empty WorldKey marks a Free Persona; a
// non-empty WorldKey marks a World Persona.
type Persona struct {
	Key      PersonaKey
	WorldKey WorldKey
	CardSheet
}

// WorldMeta holds a World's metadata, Scenarios and Map. SaveWorld updates these atomically
// without overwriting Triggers, Lorebook or Objectives.
type WorldMeta struct {
	Key               WorldKey
	Name              string
	Description       string
	GlobalRules       []string
	DefaultRoomImage  string
	Scenarios         []Scenario
	DefaultScenarioID ScenarioID
	NarratorMode      NarratorMode
	Perspective       Perspective
	Tense             Tense
	OptionsAlwaysOn   bool
	Map               Map
}

// World is a complete resolved World including its Triggers, Lorebook and Objectives.
type World struct {
	WorldMeta
	Triggers   []Trigger
	Lorebook   Lorebook
	Objectives []Objective
}

// Preset is a prompt preset for one of the four prompt slots.
type Preset struct {
	ID             PresetID
	Name           string
	Kind           PresetKind
	Role           string
	Instructions   string
	WritingStyle   string
	OutputFormat   string
	AllowedModes   []NarratorMode
	IsDefault      bool
	OptionCount    *int
	ResponseLength ResponseLength
}

// Shipped holds the read-only shipped resources supplied when a Store opens.
type Shipped struct {
	Worlds          []World
	Characters      []Character
	Personas        []Persona
	Presets         []Preset
	DefaultSettings Settings
}
```

