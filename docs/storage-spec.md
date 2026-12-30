# Spec D2: storage, migrations, shipped overlay and export

Version 1. Written for a blind design: you get this spec and the fixed contract in `internal/application/ports` and `internal/domain`. Nothing else describes today's engine.

## 0. About this spec

This spec states what callers and players can observe about the persistent storage of Chronicler Engine: opening and migrating a database, running an in-memory store with the same rules, overlaying user edits on read-only shipped data, keeping Games and their stories consistent under concurrency, storing model call records and uploaded portraits, and exporting one Game as JSON. This spec does not choose SQLite table names, column names, or internal stored structs. You choose the schema.

- A **requirement** has the form `S<n>`.
- Where a requirement names a contract error (for example `ErrInUse`), a type (for example `GameRecords`), or a method (for example `UseDraft`), it names the symbol exported by `internal/application/ports` or `internal/domain`.
- The word **scenario** in lower case means a test case; **Scenario** with a capital S means the starting state of a new Game in a World.
- **Game settings live on the Game record**, so an unreadable or missing Game or its settings returns `*ReadError{Record: RecordGame}`, whereas a missing app-wide Settings record returns `*ReadError{Record: RecordSettings}`.

### Words

Use these words with these meanings (the project glossary).

| Word | Meaning |
|---|---|
| Game | One play of a World by one Persona, with its own story. It has a stable generated name and a Display name. |
| Display name | The name of a Game that the player sees and can change, distinct from its stable generated name. |
| Game settings | The settings stored on one Game: its Narrator Mode, Perspective, Tense, five prompt presets, "Generate options after each narration", "Allow changing the Room", and Author's Note. |
| Author's Note | A lasting direction written by the player for one Game, outside the story. |
| World | A static authored template with its map of Regions and Rooms, Characters, Triggers, Lorebook, Scenarios, Objectives, Story frame and Writing style. Many Games can share one World. |
| Scenario | A starting state of a new Game in a World, with starting Room, opening text, optional Start premise, Characters present, already-fired Triggers and starting Objectives. |
| Objective | One story step of a World. It can need other Objectives and name Lore entries as its material. Several can be current in a Game. |
| Region | A named area of a World's map that groups Rooms. |
| Room | A place on a World's map, or an added Room created during a Game. |
| Lorebook | World data holding lore entries and each Character's loading mode and key words. |
| Lore entry | A named piece of World lore loaded always-on or by key word or Trigger. |
| Persona | The protagonist played in a Game, fixed for the Game's life. Either a World Persona (belongs to one World) or a Free Persona (belongs to no World). |
| Character | A person in a World whom the player does not play. |
| Message | One item of a Game's story. Every Message belongs to one Game and has one or more Swipes. |
| Swipe | One text of a Message with its own Swipe state. Swipes are indexed `0..n-1`; exactly one is active. |
| Swipe state | The Game state carried by one Swipe: Room, added Rooms, player-chosen flag, Characters present, encounters, fired Triggers, loaded entries anchored to Messages, and Objective progress. |
| Rewrite chat | At most one per Swipe of a Message: ordered player Rewrite requests and their Drafts. |
| Draft | A Rewrite text that becomes a Swipe only when the player uses it. |
| Memory entry | One immutable Story memory record describing a range of Messages, owned by one Swipe. |
| Card change | One lasting edit that the story memory writes to a Character or Persona card in one Game, owned by a Swipe. |
| Player change | One edit that the player makes to a Character or Persona card in one Game, replacing a whole field or resetting it to follow the World. |
| Event record | The fired Trigger key, header name and direction attached to an event Narration Swipe. |
| Options | Pre-written Actions offered in the Game's dock, or an Options failure line shown in their place. |
| Connection | A named way to reach one model provider with its address, model, limits and optional API key. |
| Connection slot | Names the Connection for Narration, Quantifier, Objective check, Impersonate or Options. Narration and Quantifier are required; empty Objective check uses Quantifier, empty Impersonate or Options uses Narration. |
| Mode default | The five prompt presets that a new Game takes for a Narrator Mode, or that a mode switch copies. |
| Role | A kind of model call with cross-Game health: Narrator, Quantifier, Objective check, Options, Trigger or Story memory. |
| LLM message | The stored record of one model call, linked to at most one Game. |
| Tombstone | A persistent marker recording that a shipped World, Character or Persona was deleted, keeping it hidden across restarts and reserving its key. |

## 1. Opening, migrations, file lock and commit callbacks

**S1. Design entry points and options.** `internal/adapters/storage/sqlite` exports `OpenSQLite(ctx, path, opts)` and `Migrations()`. `internal/adapters/storage/memstore` exports `OpenWithConfig(cfg)` and `PrepareShipped(in)`, and `internal/testkit/memstore` wraps it with `Open(opts)` and `Design` (`Design.OpenMemory`). `Migrations()` returns an ordered, fresh copy each call of `Migration{Version, Name, SQL}` with contiguous versions `1..N` and no gaps. Each `Migration.SQL` contains DDL statements only (no `BEGIN` or `COMMIT`; the runner wraps each migration step in a transaction). A step that must fill what it adds has a conversion in `convert.go`, which runs after the SQL in the same transaction and may read `opts.Shipped`. `Options.Clock` is a `func() time.Time`; a nil `Options.Clock` defaults to `func() time.Time { return time.Now().UTC() }`. A nil `Options.OnCommit` and a nil `Options.OnStoryCommit` are no-ops. All incoming non-zero timestamps (`Clock()`, `NewMessage.Timestamp`, `LLMMessage.At`) are normalized with `.UTC()`, stored and round-tripped with full nanosecond precision.

**S2. Building SQLite from empty and rejecting newer schemas.** `OpenSQLite` opens or creates the database at `path` and checks `PRAGMA user_version` **before** enabling `PRAGMA journal_mode=wal`. After that version check and before acquiring the file lock, `OpenSQLite` creates the database's parent folder when missing; a failure returns an error naming the folder. If the database already has `PRAGMA user_version > len(Migrations())`, `OpenSQLite` closes its handles, releases the file lock, and returns an error matching `ErrSchemaTooNew` without altering the database or creating `-wal`/`-shm` sidecar files. Otherwise it enables WAL mode and brings an empty database (`PRAGMA user_version = 0`) to version `N` by applying each migration from `Migrations()` in ascending order, or when `0 < user_version < len(Migrations())` applies only migrations with `Version > user_version`, recording each step's `Version` in SQLite `PRAGMA user_version` as that step commits.

**Migrations that convert stored data**

- Migration 7 adds the `story_frame` and `writing_style` columns, empty by default. Its conversion sets both texts on every stored World row. The texts are the two sentences that the built-in System presets held before they carried `{{story_frame}}` and `{{writing_style}}`: `Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality.` and `Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor.` The shipped files of `redmist_estate` and `death_flag` hold the first text as their Story frame. `the_pk_girl` ships a Story frame of its own. No shipped World has a Writing style. A World without a stored row reads its shipped file. Stored preset copies are not changed.
- Migration 8 adds no column. Its conversion changes stored JSON for Objectives that need each other. In each stored World, each Objective needs the one before it, so the World plays as before. A Scenario holds a list of Objectives. In every Swipe state, the current Objective stays current with its count. Each Objective that the World lists before it and each one that it needs is done. The rest waits; a finished list becomes every Objective done. The current one is started at the first Message whose active Swipe names it. A current key that the shipped `the_pk_girl` replaced becomes its successor. Any other current key that the World lacks stays the only current one, so none of the World's Objectives is current. A value that cannot be read stays as it is and is logged. Reading it fails, and so do the Swipe states of a Game whose World is missing or has Objectives that cannot be read. This conversion runs once, so a Game whose World is missing at that start stays unreadable.
- Migration 9 adds no column. Its conversion fills `narration_count` in every stored Swipe state. For each Game, it counts ordinary Narrations along the active Swipes before each Message. Then for each Swipe of that Message it adds one when the counting rule says its own Message narrates. A Retry of the opening counts. An authored opening, event Narration and Impersonate do not. A Swipe state that cannot be read stays as it is, with one log line for its Game.
- Migration 10 adds the Objective check: an empty Connection slot, and `objective_check_default` as its preset in every Mode default and Game. It makes `presets` and `llm_messages` again, for the new preset type, Role and call kind. Its conversion moves every row with its id, and the next id of an LLM message stays above every id given out before. A stored list of Agents without `objective_check` gets it, switched on. An empty list stays empty. A list that cannot be read stays as it is and is logged.
- Migration 14 moves each Rewrite chat to the Swipe that is active on its Message at the migration. Each request keeps its id, order and shown Draft. Each Draft keeps its id, order, Used mark and timestamp.
- Migration 15 adds the `allow_room_change` column to `games`, off by default.
- Migration 16 adds `stop_storing_prompts` (`0` or `1`, default `0`) to `settings`.
- Migration 17 adds `undone` (`0` or `1`, default `0`) to `card_changes`, restricts `card_changes` to swipe-owned `memory_writer` rows, and adds the `player_changes` table.
- Migration 18 adds the `history_cuts` table, owned by `(game_id, owning_message_id, owning_swipe_index)` with `ON DELETE CASCADE` on `games(id)` and `swipes(message_id, idx)`.
- Migration 19 adds `prompt_parts` and `single_user_message` to `llm_messages`, `llm_message_id` and `edited` to `swipes`, and `llm_message_id` to `rewrite_drafts`.

**S3. SQLite durability and concurrency settings.** After passing the `PRAGMA user_version` check of S2 and creating the database folder, `OpenSQLite` enables WAL mode (`journal_mode=wal`) and reads the answer. An answer other than `wal` stops the open with an error that names the folder and the answer. Per-connection pragmas (`foreign_keys=ON`, `synchronous=NORMAL`, `busy_timeout=5000`) apply to every connection in both writer and reader pools. Writes execute through a single writer handle using `BEGIN IMMEDIATE` transactions, while reads may use a separate read pool. Both `OpenSQLite` and `memstore.Open(opts)` are safe for concurrent callers under `go test -race`. `OpenReadOnly` creates no folder.

**S4. One store per database file.** `OpenSQLite` rejects empty or `":memory:"` paths with `ErrInvalidInput`. Opening a file-backed SQLite store acquires an exclusive, non-blocking `flock` lock on a sibling `<path>.lock` file before opening SQLite. A second concurrent `OpenSQLite` on the same database path (within the same process or from another process) fails immediately with `ErrDatabaseLocked` without waiting for `busy_timeout` and without modifying the database. Calling `Close()` is idempotent, releases all database handles, and closes the lock file descriptor without unlinking `<path>.lock` so a subsequent `OpenSQLite` on that path succeeds. In-memory stores take no file lock.

**S5. Commit callback.** `Options.OnCommit` runs after every committed write performed through a `Store` method or `Update` call after `OpenSQLite` or `memstore.Open(opts)` returns, with these exact counts:
- `Update(ctx, gameID, fn)` returning `nil`: fires once if `fn` wrote at least one row, and 0 times if it wrote none. A row that is rewritten with the same values counts as written. Saving an empty slice of Memory entries, Card changes, History cuts or Player changes writes none.
- `DeleteGame(ctx, missingID)` returning `nil` idempotently: 0 times.
- `PruneLLMMessages` deleting `0` rows: 0 times.
- `PurgeLLMPrompts` modifying `0` rows: 0 times.
- `PutImage` for an already-stored `Hash`: 0 times (1 time when newly inserted).
- All other successful mutating `Store` methods: 1 time.

It never runs on reads, failed writes, rolled-back transactions, or during initial open migrations and boot seeding. It runs after the database write transaction has already committed (outside the write hold), so a callback can safely read from the store. The SQLite store takes the answer from SQLite's own count of written rows (`total_changes()`), so a write method cannot forget to report its change.


`Options.OnStoryCommit` runs once after commit and before `Options.OnCommit` only on committed writes that can change rendered `story-log` output: `CreateGame`, `ResetGame`, `DeleteGame`, `UpdateWorld`, `SavePersona`, and `GameTx` writes `SaveText`, `AddSwipe`, `AddEvent`, `SaveSwipeState`, `EditMessage`, `SwitchSwipe`, `DeleteLast`, `UseDraft`, and `UpdateGameSettings`. It never runs on reads, rolled-back transactions, `CreateWorld`, `SaveCharacter`, `SaveSettings`, `RecordCall`, `PruneLLMMessages`, `PurgeLLMPrompts`, `SetDock`, `SetFailure`, `SaveMemoryEntries`, `SaveCardChanges`, `SaveHistoryCuts`, `SetCardChangeUndone`, `SavePlayerChanges`, Rewrite chat writes, or Preset/Image/Connection writes.

**S6. Atomic transactions and callback rule.** `Update(ctx, gameID, fn)` runs all reads and writes inside `fn(GameTx)` as a single atomic transaction scoped to `gameID`. Returning a non-nil error (or panicking) rolls back every write in that transaction; a panic is re-panicked after rollback. Callers must not call back into `Store` from inside `fn`. Every Store-level write method (`CreateGame`, `ResetGame`, `DeleteGame`, `ImportGame`, `CreateWorld`, `UpdateWorld`, `ImportWorld`, `DeleteWorld`, `SaveCharacter`, `DeleteCharacter`, `SavePersona`, `DeletePersona`, `SavePreset`, `DeletePreset`, `SaveSettings`, `DeleteConnection`, `SetModeDefault`, `SetActiveGame`, `RecordCall`, `PruneLLMMessages`, `PurgeLLMPrompts`, `PutImage`, `DeleteImage`) is itself a single atomic transaction. If `gameID` does not exist, `Update` returns `*ReadError{Record: RecordGame, Err: ErrNotFound}` without invoking `fn`.

**S7. In-memory parity.** `memstore.Open(opts)` provides the exact same behavior, error values, validation, tombstone semantics, transactional rollback, `OnCommit` firing, concurrency safety, and `GameRecords` as `OpenSQLite`, without requiring disk I/O or a file lock.

**S8. Stored representation separation.** Implementations keep stored row structs strictly private to the storage package and convert explicitly to and from `ports` and `domain` types. No `ports` or `domain` type is tagged with SQL or database tags.

## 2. Shipped resources, user copies and tombstones

**S9. Read-only shipped overlay.** `Options.Shipped` carries read-only shipped `Worlds` (each with its `Map`, `Scenarios`, `Triggers`, `Lorebook`, `Objectives`, `StoryFrame` and `WritingStyle`), `Characters` (scoped by `WorldKey`), `Personas` (World Personas with non-empty `WorldKey` and Free Personas with empty `WorldKey`), `Presets` (all built-in with `IsDefault: true`), and `DefaultSettings`. Shipped data is never mutated in place. Reads resolve as follows:
- If a stored user copy exists for the key (and is not tombstoned), return the user copy.
- Otherwise, if a shipped entry exists and no tombstone hides it, return the shipped entry (deep-copied so caller mutations cannot corrupt shipped data).
- Otherwise, return `*ReadError` wrapping `ErrNotFound` with the matching `Record`: `World` uses `RecordWorld`, `Character` uses `RecordCharacter`, `Persona` uses `RecordPersona`, `Preset` uses `RecordPreset`, and `Settings` uses `RecordSettings`.

For Game-scoped reads (`Game`, `Story`, `StoryWindow`, `StoryOutline`, `ActiveSwipeStates`, `Dock`, `RewriteChats`, `MemoryEntries`, `CardChanges`, `PlayerChanges`, `HistoryCuts`, `GameRecords`), a missing `gameID` returns `*ReadError{Record: RecordGame, Err: ErrNotFound}`; corrupt Story, Swipe or Swipe state data returns `*ReadError{Record: RecordStory, ...}`, and a corrupt Dock returns `*ReadError{Record: RecordDock, ...}`. `StoryWindow` rejects negative `FromID`, `BeforeID`, or `Limit` in `StoryWindowQuery` with `ErrInvalidInput`, returns the contiguous window oldest-first with exact parity to `Story`, and reports `Total` and `HasEarlier`. `StoryOutline` returns every Message's `ID`, `Kind`, `ActiveSwipeIndex`, active `EventRecord`, and active `SwipeState` oldest-first without reading `Swipe.Text`. `ActiveSwipeStates` returns each Message's active `SwipeState` oldest-first with exact parity to `Story`. `Characters(ctx, worldKey)` returns `*ReadError{Record: RecordWorld, Err: ErrNotFound}` if `worldKey` is missing or tombstoned; otherwise it returns the visible Characters of `worldKey` sorted by `ID` ascending (a non-nil empty slice if none).

List methods (`Worlds`, `Characters`, `Personas`, `Presets`) return visible entries in deterministic ascending key/ID order (`Key` or `ID`).

**S10. Tombstones and reserved keys.** Deleting a shipped World, Character or Persona records a persistent tombstone that survives restarts and keeps that resource hidden from reads and lists. Character tombstones are scoped by `(WorldKey, CharacterID)`, so deleting a Character in one World never reserves that ID in another World. Creating or saving a World, Character or Persona with a key hidden by a tombstone fails with `ErrKeyReserved`. Deleting a user-only (non-shipped) World, Character or Persona leaves no tombstone, so its key may be reused later.

**S11. Editing Worlds.**
- `CreateWorld(ctx, meta)` rejects empty `meta.Key` with `ErrInvalidInput`, rejects a tombstoned shipped key with `ErrKeyReserved`, rejects an already-visible shipped or user World key with `ErrDuplicateName`, and atomically inserts a new World with empty `Triggers`, `Lorebook` and `Objectives`.
- `UpdateWorld(ctx, key, edit)` runs `edit` on the World and saves the whole World, in one transaction. The save deletes each uploaded image that the World no longer uses and nothing else does (see S32). `edit` gets the World without its Characters. If the World is shipped and has no user copy yet, `edit` gets the shipped World and the store saves a user copy of all of it.
- Two calls of `UpdateWorld` for one World run one after the other, and the second one gets the result of the first.
- An error of `edit` comes back unchanged, and nothing is written. An `edit` that changes the key fails with `ErrInvalidInput`. Callers must not call back into `Store` from inside `edit`.
- If the World is tombstoned, `UpdateWorld` returns `ErrKeyReserved`; if missing, `*ReadError{Record: RecordWorld, Err: ErrNotFound}`. In both cases it does not call `edit`.
- `ImportWorld(ctx, imp)` validates `imp.Validate()`, rejects a tombstoned World or Persona key with `*ImportCollisionError` wrapping `ErrKeyReserved`, rejects an already-visible World or Persona key with `*ImportCollisionError` wrapping `ErrDuplicateName`, inserts `imp.Images`, checks that every `/images/<hash>` referenced by `imp.World`, `imp.Characters` and `imp.Personas` exists in storage (`ErrUnknownImage` otherwise), and inserts the World (with all fields, Map, Scenarios, Triggers, Lorebook and Objectives), its Characters and its World Personas in one atomic transaction.

**S12. Deleting a World.** `DeleteWorld(ctx, key)` fails with `ErrInUse` if any Game uses `key`. If no visible World has `key`, it returns `ErrNotFound`. Otherwise, in one atomic transaction, it removes any user copy of the World (and records a tombstone if `key` is shipped), removes all stored Characters and World Personas whose `WorldKey` equals `key`, and records tombstones for every shipped Character and every shipped World Persona belonging to `key` (whether or not a user copy was stored), leaves all Free Personas intact, and garbage-collects any uploaded images that were referenced by the deleted World or its deleted cards and now have zero remaining references across all stored cards and Worlds (see S32).

**S13. Saving and deleting Characters.**
- `SaveCharacter(ctx, c)` rejects empty `c.WorldKey` or empty `c.ID` with `ErrInvalidInput`, requires a visible World for `c.WorldKey` (`ErrNotFound` if missing, `ErrKeyReserved` if tombstoned), rejects a tombstoned shipped Character key with `ErrKeyReserved`, checks that any `/images/<hash>` portrait reference exists in storage (`ErrUnknownImage`), atomically stores the user copy, and garbage-collects any previously referenced uploaded portrait of that card that now has zero remaining references.
- `DeleteCharacter(ctx, worldKey, id)` returns `ErrNotFound` if no visible Character matches. Otherwise it removes any user copy, records a tombstone if shipped, leaves Games, Triggers and other Characters' static relationships untouched, and garbage-collects unreferenced portraits from the deleted card.

**S14. Saving and deleting Personas.**
- `SavePersona(ctx, p)` rejects empty `p.Key` with `ErrInvalidInput`, requires a visible World when `p.WorldKey != ""` (`ErrNotFound` if missing, `ErrKeyReserved` if tombstoned), rejects a tombstoned shipped Persona key with `ErrKeyReserved`, checks any `/images/<hash>` portrait reference (`ErrUnknownImage`), atomically saves the user copy, and garbage-collects unreferenced portraits from its previous stored copy.
- `DeletePersona(ctx, key)` fails with `ErrInUse` if any Game uses `key`. If no visible Persona has `key`, it returns `ErrNotFound`. Otherwise it removes any user copy, records a tombstone if shipped, and garbage-collects unreferenced portraits from the deleted card.

**S15. Built-in and custom prompt presets.** All shipped presets are normalized to `IsDefault: true` at open (even if input data sets `IsDefault: false`) and cannot be edited or deleted: `SavePreset` checks `ErrReadOnly` **before** `ErrInvalidInput`, so `p.IsDefault == true` or a `p.ID` belonging to a shipped preset fails with `ErrReadOnly`, and `DeletePreset` on a shipped preset ID fails with `ErrReadOnly`. Custom presets are stored with `IsDefault: false`; `SavePreset` then validates non-empty `ID`, valid `Kind`, non-empty `AllowedModes` with every element a valid `NarratorMode`, and valid `ResponseLength` when non-empty (`ErrInvalidInput` otherwise). `DeletePreset(ctx, id)` returns `ErrNotFound` if no custom preset has `id`; otherwise, inside the same write transaction, it verifies that no Game's five preset slots and no Mode default's five preset slots reference `id` (`ErrInUse` if any does), closing the concurrent assign/delete race.

**S16. Boot Settings initialization and missing Settings.** Boot Settings seeding runs **only** when opening a brand-new database (`PRAGMA user_version == 0` before migrations in `OpenSQLite`; creation time in `memstore.Open(opts)`) AND `len(opts.Shipped.DefaultSettings.Connections) > 0`. On a brand-new database, non-empty `opts.Shipped.DefaultSettings` is validated against S17 rules **before** acquiring the lock, enabling WAL, or running migrations so invalid defaults fail open without altering the database or leaving sidecar files. Reopens (`user_version > 0`) skip `DefaultSettings` validation (since `DefaultSettings` is unused on reopen) and never re-seed when a database's Settings row was deleted. Once opened, `Settings(ctx)` fails loudly with `*ReadError{Record: RecordSettings, Err: ErrMissingSettings}` whenever the singleton row is absent; it never silently substitutes defaults.

## 3. App-wide Settings

**S17. Settings contents and validation.** `Settings` stores `Connections`, `Slots` (`Narration` and `Quantifier` required; `Objective check`, `Impersonate` and `Options` optional), `TextCheck` (`Mode` and `IgnoredWords`), `Agents`, `ModeDefaults` (mapping `NarratorMode` to a 5-ID `ModePresetBundle`), and `StopStoringPrompts` (`bool`, false by default). `SaveSettings(ctx, s)` refuses with `ErrInvalidInput` what `settings.Settings.Check` refuses:
- At least one Connection is present.
- Each Connection has a unique non-empty `ID` and a non-empty trimmed `Name`, stored trimmed; Connection names are unique ignoring letter case after trimming.
- `Slots.Narration` and `Slots.Quantifier` each name a Connection in `s.Connections`.
- When non-empty, `Slots.ObjectiveCheck`, `Slots.Impersonate` and `Slots.Options` each name a Connection in `s.Connections`.
- When non-empty, `TextCheck.Mode` is a valid `TextCheckMode`.

**S18. Deleting a Connection.** `DeleteConnection(ctx, id)` returns `*ReadError{Record: RecordSettings, Err: ErrMissingSettings}` if the singleton Settings row is absent. Otherwise it atomically verifies that `id` exists (`ErrNotFound`), refuses if it is the last Connection (`ErrInUse`), and refuses if `Slots.Narration == id` or `Slots.Quantifier == id` (`ErrInUse`). If `Slots.ObjectiveCheck == id`, `Slots.Impersonate == id` or `Slots.Options == id`, it clears those optional slot(s) to empty and removes the Connection in the same transaction.

**S19. Setting a Mode default.** `SetModeDefault(ctx, mode, presetID)` returns `*ReadError{Record: RecordSettings, Err: ErrMissingSettings}` if the singleton Settings row is absent. Otherwise it atomically verifies that `mode` is a valid `NarratorMode` (`ErrInvalidInput`), that `presetID` names a visible preset (`ErrNotFound`), and that `mode` is in that preset's `AllowedModes` (`ErrPresetModeNotAllowed`). It then sets the slot matching the preset's `Kind` in `Settings.ModeDefaults[mode]` (creating the map entry if absent).

## 4. Games and the initial Game pointer

**S20. Game record and Game settings.** Each `Game` holds `ID`, `WorldKey`, `PersonaKey`, unique stable generated `Name` (enforced by a uniqueness constraint in storage; duplicate fails with `ErrDuplicateName`), trimmed `DisplayName`, UTC `CreatedAt` and `UpdatedAt`, embedded `GameSettings` (`NarratorMode`, `Perspective`, `Tense`, five preset IDs, `OptionsAlwaysOn`, `AllowRoomChange`, `AuthorsNote`), and optional `Failure` (`*FailureLine`). Reading a missing or unreadable Game returns `*ReadError{Record: RecordGame, Err: ...}`.

**S21. Active Game pointer (initial Game).** `ActiveGame(ctx)` stores the initial-Game pointer used when a browser tab names no Game (higher-level resolution falls back to the newest saved Game when unset). `ActiveGame(ctx)` returns `(0, false, nil)` when no active Game is set. If the stored active pointer names a Game that does not exist, `ActiveGame(ctx)` returns `*ReadError{Record: RecordGame, Err: ErrNotFound}` and never silently clears or repairs the pointer. `SetActiveGame(ctx, id)` verifies that `id` exists (`ErrNotFound`) before updating the active pointer.

**S22. Listing saved Games.** `ListSavedGames(ctx, exclude, page, pageSize)` returns all Games **except** `exclude` (when non-nil), ordered by `UpdatedAt` descending and then `ID` descending. A `pageSize <= 0` defaults to `50` (`story.SavedGamesPageSize`). A `page < 1` clamps to `1`. When `Total == 0`, it returns `Page: 1` with an empty non-nil `Items` slice. When `Total > 0` and `page` is past the last page, it clamps to the last page. `UpdateGameSettings` and story mutations bump `UpdatedAt`, moving that Game toward page 1.

**S23. Creating a Game.** `CreateGame(ctx, g)` rejects empty or whitespace-only `g.Name` or `g.DisplayName` (`ErrInvalidInput`) and runs one atomic transaction that:
1. Checks that `g.WorldKey` resolves to a visible World (`*ReadError{Record: RecordWorld, Err: ErrNotFound}` otherwise).
2. Checks that `g.PersonaKey` resolves to a visible Persona (`*ReadError{Record: RecordPersona, Err: ErrNotFound}` otherwise) and fits the World (`Persona.FitsWorld`; `ErrPersonaMismatch` otherwise).
3. Enforces uniqueness of `g.Name` (`ErrDuplicateName`).
4. Calls `Clock().UTC()` once and inserts the Game with trimmed `DisplayName`, `CreatedAt = UpdatedAt = now`, `Failure = nil`, and `g.Settings`.
5. Inserts the opening Message (`Kind: MessageOpeningNarration`, `Timestamp: now`) that `story.NewOpening` builds from the World, its Characters and the Persona's name:
   - If the World has no Scenarios: one Swipe (index 0) with empty text, `CurrentRoomID: "start"`, empty initialized collections, and `Objectives` from `story.StartingObjectives` with no Objective named. `LoadedEntries` holds, at Message `0`, the keyed entries that the direction of each current Objective names.
   - If the World has Scenarios: one Swipe per Scenario in order (`Index: 0..k-1`), `ActiveSwipeIndex` set to the index matching `world.DefaultScenarioID` (when non-empty and found) else `0`. Each Swipe stores `Text` and optional `StartPremise` with template variables filled (`{{user}}` is `strings.TrimSpace(p.Name)`), `EventRecord: nil`, `CurrentRoomID: scenario.StartingRoomID` (defaulting to `"start"` when `scenario.StartingRoomID == ""`), `CharactersPresent` keeping first-appearance order from `scenario.Characters` filtered to visible Characters of the World (deduplicated), `Encounters` setting `{TimesMet: 1, CurrentlyMeeting: true}` for each such Character, `FiredTriggers` keeping the order of `scenario.FiredTriggers`, filtered to Triggers of the World (deduplicated), empty initialized `AddedRooms`, and `Objectives` from `story.StartingObjectives(world.Objectives, scenario.Objectives)`: the named Objectives that the World has are current, everything that they need is done and the rest waits; with none, each Objective that needs nothing is current. `LoadedEntries` holds, at Message `0`, each keyed Character that is present, and the keyed entries that the filled `Text`, the filled `StartPremise`, or the direction of a starting Objective names.
6. Inserts an empty dock (`Offered: nil, Failure: nil`) and sets the new Game as the active Game.

**S24. Resetting a Game.** `ResetGame(ctx, id, newName)` rejects empty or whitespace-only `newName` (`ErrInvalidInput`) and performs one atomic transaction that:
1. Reads the old Game (`*ReadError{Record: RecordGame, Err: ErrNotFound}` if missing) and its visible World and Persona.
2. Rejects `newName == oldGame.Name` with `ErrDuplicateName`. Creates a replacement Game with `Name: newName` (`ErrDuplicateName` if taken by any Game), fresh `CreatedAt = UpdatedAt = Clock().UTC()`, and the old Game's `WorldKey`, `PersonaKey`, `DisplayName` and `Settings` **even if a referenced preset ID was later deleted** (no preset existence check on reset).
3. Builds a fresh opening Message (using the rule in S23), an empty dock, and no Rewrite chats.
4. Copies all `PlayerChange` records of the old Game to the new Game, preserving their fields, timestamps, `UseWorld` marks and `WorldText`.
5. Re-associates all `LLMMessage` rows whose `GameID` equals `id` to the new Game's ID **before** deleting the old Game.
6. Deletes the old Game along with all its Messages, Swipes, Rewrite chats, Memory entries, Card changes, Player changes and dock.
7. Updates the stored active pointer to the new Game when `id` was the stored active Game (or none was set) and returns its `GameID`.

**S25. Deleting a Game.** `DeleteGame(ctx, id)` checks existence first: if no Game has `id`, it succeeds idempotently (returns `nil`, with 0 `OnCommit` calls). Otherwise, in one atomic transaction, it clears the stored active pointer if it pointed to `id`, and deletes the Game, all its Messages, Swipes, Rewrite chats, Memory entries, Card changes, Player changes, dock, and all `LLMMessage` rows whose `GameID` equals `id`.

## 5. Messages, Swipes and Swipe state

**S26. Message and Swipe invariants.**
- Every Message carries one closed `MessageKind`: `MessageOpeningNarration`, `MessageTypedInput`, `MessageImpersonateInput`, `MessageNarration`, or `MessageEventNarration`.
- Every Message belongs explicitly to one Game (no default Game ID). Story order (oldest-first) is insertion order (`MessageID` ascending), and the "last Message" is the Message with the highest `MessageID` in that Game.
- Every Message has at least one Swipe, indexed contiguously `0..n-1`. `ActiveSwipeIndex` is always in `0..n-1`. Storage enforces these invariants on write and with schema constraints. Reading a Message with zero Swipes, non-contiguous indices, an out-of-range `ActiveSwipeIndex`, or missing Swipe state returns `*ReadError{Record: RecordStory, ...}` and never silently repairs data or treats missing state as opening.
- `Authored` marks the Swipes that `story.NewOpening` built: the World's author wrote their text. Only these may show an image, and a Retry of the opening starts from the state of one. A Retry and a used Draft are never authored. An edit does not change the mark. A database of version 5 has no marks: opening it marks one Swipe of each opening for each Scenario that the World has at that moment, and at least one.
- Every Swipe update checks the affected row count and returns `ErrNotFound` if the target row does not exist.

**S27. Story and Game writes inside `GameTx`.** Throughout this spec, "empties the dock" always clears both `Dock.Offered` and `Dock.Failure`.
- `SaveText(entries...)`: requires at least one entry (`ErrInvalidInput` if empty) and validates that every entry has a valid non-empty `NewMessage.Kind` (`ErrInvalidInput` otherwise). Inserts all entries in order, each with one Swipe indexed 0 (`ActiveSwipeIndex: 0`), defaulting zero `Timestamp` to `Clock().UTC()`. If any entry has kind `MessageOpeningNarration`, `MessageNarration` or `MessageEventNarration`, it empties the Game's dock in the same transaction. Bumps `UpdatedAt` and returns the new `MessageID`s in order.
- `AddSwipe(msgID, swipe)`: verifies `msgID` belongs to the Game (`ErrNotFound`) and is its last Message (`ErrNotLastMessage`). Appends the next contiguous Swipe, makes it active, bumps `UpdatedAt`, and empties the dock if the Message's kind is `MessageOpeningNarration`, `MessageNarration` or `MessageEventNarration`. Returns the new Swipe index.
- `AddEvent(msg)`: if `msg.Kind` is empty, defaults it to `MessageEventNarration`; any other non-event kind returns `ErrInvalidInput`. Defaults zero `Timestamp` to `Clock().UTC()`. Appends the Message with one Swipe indexed 0, empties the dock, bumps `UpdatedAt`, and returns the new `MessageID`.
- `SaveSwipeState(msgID, state)`: replaces the active Swipe's `SwipeState` on `msgID` (`ErrNotFound` if missing or in another Game) and bumps `UpdatedAt`.
- `EditMessage(msgID, text)`: updates the active Swipe's `Text` and sets `Edited = true` on any existing Message of the Game (`ErrNotFound` if missing) and bumps `UpdatedAt`.
- `SwitchSwipe(msgID, swipeIndex)`: verifies `msgID` is the last Message (`ErrNotFound` / `ErrNotLastMessage`) and `0 <= swipeIndex < len(Swipes)` (`ErrInvalidInput`). Even when `swipeIndex == ActiveSwipeIndex`, it sets `ActiveSwipeIndex = swipeIndex`, empties both `Dock.Offered` and `Dock.Failure`, clears `Game.Failure` to `nil`, and bumps `UpdatedAt`.
- `DeleteLast()`: refuses with `ErrCannotDeleteOpening` when the Game has only one Message (`ErrNotFound` if zero). Deletes the last Message and the Rewrite chats of all its Swipes (cascading its Swipes, owned Memory entries and owned Card changes), empties the dock, clears `Game.Failure` to `nil`, and bumps `UpdatedAt`.
- `SetFailure(line)`: stores or clears (`nil`) `Game.Failure`. Does not bump `UpdatedAt`.
- `SetDock(dock)`: replaces the Game's dock (`Offered` and `Failure`). Does not bump `UpdatedAt`.
- `UpdateGameSettings(displayName, settings)`: trims `displayName` (`ErrInvalidInput` if empty after trim), updates `DisplayName` and `Settings`, and bumps `UpdatedAt`.

`LoadedEntries` maps each loaded `CharacterID` and `LoreKey` to the `MessageID` that anchored it. `Objectives` holds, by Objective key, its status, its Narration count while current, the Messages at which it started and ended, and the quote of the Objective check when it ended the Objective (omitted when empty). `NarrationCount` (omitted when zero) counts ordinary Narrations completed before the next Narration starts; a Retry of the opening counts as one, while an authored opening, event Narration and Impersonate do not. `NudgeFirstShown` (omitted when empty) maps a repeating nudge Trigger key to the starting count at which it first showed. Reading a Swipe state without `nudge_first_shown` gives an empty map, and without `narration_count` gives zero.

## 6. Rewrite chats, Drafts, Story memory and Card changes

**S28. Rewrite chats and Drafts.** Each Swipe of each Message has at most one Rewrite chat, surviving restarts. A new Swipe starts with no Rewrite chat, and a Rewrite chat stays on its Swipe when the active Swipe changes. Requests are ordered oldest-first; each request has `ID`, `Text`, `ShownDraft` (0-based index into `Drafts`, or `-1` when empty), and ordered `Drafts` (`ID`, `Text`, `Used`, `CreatedAt`). `RewriteChats` returns only the chat of each Message's active Swipe, keyed by `MessageID`, and omits a Message whose active Swipe has no requests. Inside `GameTx`:
- `AddChatRequest(msgID, text)` verifies `msgID` belongs to the Game (`ErrNotFound`), creates the Rewrite chat of `msgID`'s active Swipe if needed, appends the request with `ShownDraft: -1`, and returns `RequestID`. Does not bump `Game.UpdatedAt`.
- `StoreDraft(msgID, reqID, text, llmMessageID)` verifies `msgID` belongs to the Game and `reqID` belongs to the Rewrite chat of `msgID`'s active Swipe (`ErrNotFound`), appends an unused Draft with optional `LLMMessageID` and `CreatedAt = Clock().UTC()`, sets `ShownDraft` to the new Draft's 0-based index, and returns `DraftID`. Does not bump `Game.UpdatedAt`.
- `ShowDraft(msgID, reqID, draftIndex)` verifies `msgID` belongs to the Game (`ErrNotFound`), `reqID` is the **last** request of the Rewrite chat of `msgID`'s active Swipe (`ErrNotFound` if missing, `ErrInvalidInput` if not last), and `0 <= draftIndex < len(Drafts)` (`ErrInvalidDraftIndex`), then sets `ShownDraft = draftIndex`. Does not bump `Game.UpdatedAt`.
- `UseDraft(msgID, draftID)` verifies `msgID` is the last Message (`ErrNotFound` / `ErrNotLastMessage`), `draftID` belongs to the Rewrite chat of `msgID`'s active Swipe (`ErrNotFound`), and `!draft.Used` (`ErrDraftUsed`). Atomically it:
  1. Appends a new Swipe at `index = len(Swipes)` with `Text = draft.Text`, `LLMMessageID = draft.LLMMessageID`, `Edited = false`, and deep copies of the prior active Swipe's `StartPremise`, `EventRecord`, `GuideDirection`, `ImpersonateDirection` and `SwipeState`.
  2. Marks the Draft `Used = true`.
  3. Copies onto `(msgID, index)` the `MemoryEntry` records of `(msgID, priorActiveSwipeIndex)` that `story.KeptByDraft` keeps, assigning each copy a new `MemoryEntryID`.
  4. Copies onto `(msgID, index)` the `CardChange` records of `(msgID, priorActiveSwipeIndex)` that `story.KeptByDraft` keeps, assigning each copy a new `CardChangeID` while preserving its original `CreatedAt` and `Undone` mark, and copies onto `(msgID, index)` the `HistoryCutRecord` records of `(msgID, priorActiveSwipeIndex)` that `story.KeptHistoryCutsByDraft` keeps, assigning each copy a new `HistoryCutID` while preserving its original `CreatedAt`.
  5. Sets `ActiveSwipeIndex = index`.
  6. Empties the dock if the Message kind is `MessageOpeningNarration`, `MessageNarration` or `MessageEventNarration`.
  7. Bumps `UpdatedAt` and returns `index`.
- `RemoveChatRequest(msgID, reqID)` verifies `msgID` belongs to the Game (`ErrNotFound`) and `reqID` belongs to the Rewrite chat of `msgID`'s active Swipe (`ErrNotFound`), then deletes `reqID` and every later request of that chat with their Drafts. Earlier requests and their Drafts stay. Does not bump `Game.UpdatedAt`.

**S29. Immutable Memory entries, Card changes and Player changes.**
- `MemoryEntry` records are immutable once written; each belongs to one `(OwningMessageID, OwningSwipeIndex)` and covers `FirstMessageID..LastMessageID` with `StoryTime`, `Place`, `TookPart`, `Others`, `WhatHappened` and `Position`.
- `CardChange` records belong to one Game and one `(OwningMessageID, OwningSwipeIndex)`, with `Origin` (`OriginMemoryWriter`), `SourceMessageID`, target (`TargetKind`, `TargetID`, `TargetName`), `Field`, optional partner (`PartnerKind`, `PartnerID`, `PartnerName` for `FieldRelationship`), `ReplacedText`, `NewText`, `Undone` (`bool`) and UTC `CreatedAt`.
- `PlayerChange` records belong to one Game, with target (`TargetKind`, `TargetID`), `Field` (`description`, `personality`, `scenario`, `example_dialogue`, `secrets`, or `relationship`), optional partner (`PartnerKind`, `PartnerID` for `FieldRelationship`), `UseWorld` (`bool`), `NewText`, `WorldText`, and UTC `CreatedAt`. A Game holds at most one `PlayerChange` per `(TargetKind, TargetID, Field, PartnerKind, PartnerID)`; saving a new one for that slot replaces the existing row and updates `CreatedAt = Clock().UTC()`.
- `HistoryCutRecord` records are immutable once written; each belongs to one Game and one `(OwningMessageID, OwningSwipeIndex)` and records `FirstLeftMessageID`, `LastLeftMessageID`, `DroppedLoreIDs`, `DroppedCharacterIDs`, and UTC `CreatedAt` for a Story memory write at a history cut.
- Neither `SourceMessageID` nor `FirstMessageID`/`LastMessageID`/`FirstLeftMessageID`/`LastLeftMessageID` may use a rejecting SQLite foreign key against Messages (`SourceMessageID` may be `0`).
- `SaveMemoryEntries(msgID, swipeIndex, entries)`, `SaveCardChanges(msgID, swipeIndex, changes)`, and `SaveHistoryCuts(msgID, swipeIndex, cuts)` require `(msgID, swipeIndex)` to exist in the Game (`ErrNotFound`). Passing an empty slice still validates `(msgID, swipeIndex)` existence, returns `nil, nil`, and writes nothing (S5). None of these methods bump `Game.UpdatedAt` or fire `OnStoryCommit`.
- `SaveHistoryCuts` rejects `FirstLeftMessageID <= 0` or `LastLeftMessageID < FirstLeftMessageID` with `ErrInvalidInput` and sets `CreatedAt = Clock().UTC()`.
- `SaveCardChanges` sets `CreatedAt = Clock().UTC()`, defaults empty `Origin` to `OriginMemoryWriter`, and stores `Undone: false`.
- `SetCardChangeUndone(id, undone)` marks a stored `CardChange` on an active Swipe of the Game as undone or restored without altering its written text (`ErrNotFound` if missing or on an inactive Swipe) and does not bump `Game.UpdatedAt`.
- `SavePlayerChanges(changes...)` validates each change, upserts by `(GameID, TargetKind, TargetID, Field, PartnerKind, PartnerID)` with `CreatedAt = Clock().UTC()`, and does not bump `Game.UpdatedAt`.
- `MemoryEntries(ctx, gameID)` returns entries owned by the **active Swipe** of each Message of the Game, ordered by Message position in the story, then `Position` ascending, then `ID` ascending.
- `CardChanges(ctx, gameID)` returns all Card changes owned by the **active Swipe** of any Message of the Game, ordered by `CreatedAt` ascending, then `ID` ascending.
- `HistoryCuts(ctx, gameID)` returns all History-cut records owned by the **active Swipe** of any Message of the Game, ordered by owning Message position in the story, then `ID` ascending.
- `PlayerChanges(ctx, gameID)` returns all Player changes of the Game, ordered by `CreatedAt` ascending, then `ID` ascending.

## 7. LLM messages and Role health

**S30. Recording and reading LLM messages.** `RecordCall(ctx, msg)` validates non-empty valid `Role` and `Kind` (`ErrInvalidInput`) and non-negative `DurationMS` (`ErrInvalidInput` when `< 0`), normalizes non-zero `At` to `.UTC()` (defaulting zero to `Clock().UTC()`), and stores one `LLMMessage` with a monotonic store-assigned `ID`, optional `GameID` (if non-nil, must reference an existing Game or return `ErrNotFound`), `Role`, `Kind`, `ConnectionName`, `Provider`, `Model`, UTC `At`, `DurationMS`, `RawRequest` and `RawResponse` bytes (without rejecting invalid JSON), `ParsedText`, `Error`, `UnpromptedEntries`, `PromptParts` (JSON array of `PromptPartSpan` without prompt text), and `SingleUserMessage`. It is completely independent of `Update` and never modifies `Game.Failure`.
- `LLMMessage(ctx, id)` returns the single stored row with `ID == id`, or an error matching `ErrNotFound` when absent.
- `ListLLMMessages(ctx, gameFilter, limit)` returns newest first (`ID` descending). A `limit <= 0` defaults to `50` (`DefaultLLMMessagesLimit`). A nil `gameFilter` returns rows across all Games, including rows with `GameID == nil`. A non-nil `gameFilter` naming a missing Game returns an empty slice and `nil` error.
- `ListAllLLMMessages(ctx)` returns every row across all Games, including rows with `GameID == nil`, ordered by `ID` ascending.
- `NewestPerRole(ctx)` returns the newest row (`ID` descending) for each `Role` that has at least one row across all Games (including rows with `GameID == nil`), surviving restarts.

**S31. Pruning while preserving Role health.** `PruneLLMMessages(ctx, keepPerGame)` removes older rows so that each Game (and the group of rows with `GameID == nil`) retains at most `keepPerGame` newest rows (`keepPerGame < 0` returns `ErrInvalidInput`), **except** that the single newest row (`ID` descending) of each `Role` across the entire database is never deleted, even when `keepPerGame == 0`. Returns the number of deleted rows. `jobsteps` calls it with `1000` after each call record that a Job saves.

**S35. Purging stored prompts and compacting SQLite.** `PurgeLLMPrompts(ctx, sanitizeError)` clears `RawRequest` (`nil`), `RawResponse` (`nil`), and `ParsedText` (`""`) on every `LLMMessage` row, replaces any non-empty `Error` using `sanitizeError` (or `"LLM call failed"` when `sanitizeError` is `nil` or returns `""`), preserves every row's `ID`, `GameID`, `Role`, `Kind`, `ConnectionName`, `Provider`, `Model`, `At`, `DurationMS`, `UnpromptedEntries`, `PromptParts`, and `SingleUserMessage`, and returns the count of modified rows (firing `OnCommit` once when that count is nonzero, and 0 times otherwise). On file-backed SQLite, after committing those row updates, it runs `VACUUM` and `PRAGMA wal_checkpoint(TRUNCATE)` so deleted prompt and reply bytes do not remain in the database file or its `-wal`/`-shm` sidecars.

## 8. Uploaded images

**S32. Content-addressed portraits and reference-counted cleanup.**
- An uploaded `Image` is addressed by its lowercase 64-character hex SHA-256 `Hash` matching `Data`. Allowed MIME types are `image/png`, `image/jpeg` and `image/webp`. `PutImage(ctx, img)` validates non-empty `Data`, MIME type, lowercase hex hash format, and SHA-256 match (`ErrInvalidInput` otherwise). If `Hash` already exists, `PutImage` is an idempotent no-op (keeps the stored row and triggers 0 `OnCommit` calls). `Image(ctx, hash)` returns `ErrNotFound` when absent. `memstore.Open(opts)` deep-copies `Image.Data` on both `PutImage` and `Image`.
- Saving a Character or Persona whose `ProfileImage` or `HeadshotImage` starts with `/images/` requires the suffix hash to exist in storage (`ErrUnknownImage` otherwise). Static paths that do not start with `/images/` are untouched.
- Whenever a Character or Persona is updated or deleted, a World is updated or deleted, or `DeleteImage` is called, the store checks the `/images/<hash>` hashes referenced by the mutated or deleted record(s) and, inside the same transaction, deletes any of those hashes that now have zero remaining references across all stored Character and Persona cards (`ProfileImage` and `HeadshotImage`) and all stored Worlds (`DefaultRoomImage`, Room `ImagePath`, and Markdown image links in `Description` and `Scenarios[].Text`). This avoids deleting an image concurrently uploaded by `PutImage` before its card save commits.

## 9. Read-only Game export

**S33. `GameExport` JSON format and read consistency.** `GameRecords(ctx, id)` reads everything about one Game in one consistent read view (single read transaction in SQLite). A missing Game, World, Persona or Settings returns the matching `*ReadError`. `export.Build` turns those records into a `GameExport` at `SchemaVersion: 2`, so the format is the same for every store. Every non-`omitempty` slice and map field in `GameExport` must be initialized non-nil (`[]` or `{}` in JSON, never `null`). All timestamp strings (`ExportedAt`, `CreatedAt`, `UpdatedAt`, `Timestamp`, `CardChange.CreatedAt`, `PlayerChange.CreatedAt`, `LLMMessage.At`) use UTC `time.RFC3339Nano`:
- `game`: `id`, `world_key`, `persona_key`, `name`, `display_name`, `created_at`, `updated_at`, optional `failure` (`line`, `raw`), and `settings` (`narrator_mode`, `perspective`, `tense`, `presets` with five IDs, `options_always_on`, `allow_room_change`, `authors_note`).
- `world`: `world_key`, `name`, `story_frame`, `writing_style`, `options_always_on`, `scenarios`, `objectives` (each with optional `name`, `place` and `shows`), `persona` card, and `characters` sorted by `ID` ascending (each with static `relationships`).
- `story`: all Messages oldest-first; each Message carries `id`, `kind`, `timestamp`, `active_swipe_index`, and **all** `swipes` in index order. Each Swipe carries `index`, `active` (`bool`), `text`, optional `start_premise`, `authored` when true, optional `event_record`, optional `guide_direction`, optional `impersonate_direction`, `swipe_state` (including `narration_count` when nonzero, `nudge_first_shown` when nonempty, and `joins` and `direction` of an added Room when nonempty), `memory_entries` owned by that Swipe sorted by `Position` ascending then `ID` ascending, `card_changes` owned by that Swipe sorted by `CreatedAt` ascending then `ID` ascending (including `undone` when true), and `history_cuts` owned by that Swipe sorted by `ID` ascending.
- `card_changes`: all active-Swipe Card changes of the Game ordered by `created_at` ascending then `id` ascending.
- `player_changes`: all Player changes of the Game ordered by `created_at` ascending then `id` ascending.
- `llm_messages`: all `LLMMessage` rows for the Game ordered by `id` ascending (including `duration_ms`). Empty or whitespace-only `RawRequest`/`RawResponse` (`len(bytes.TrimSpace(raw)) == 0`) serializes as `null`; non-empty invalid JSON bytes serialize as a JSON string rather than failing export.
- `settings`: all configured `connections` in stored order (**with API keys completely omitted** — `export.Connection` has no `api_key` field), `slots`, `agents` in stored order, and `presets` (`system`, `quantifier`, `objective_check`, `impersonate`, `options`, each resolved through the visible preset overlay — shipped or custom — and omitted when absent/deleted, including `option_count` and `response_length`).

**S34. Full-store inspection for eval tools.** `ListAllGameIDs(ctx)` returns all stored `GameID` values ordered ascending. Together with `ListAllLLMMessages(ctx)` and `GameRecords(ctx, id)`, offline export and evaluation tools inspect every Game and model call without direct SQL access.

**S36. Game file snapshot and atomic import.** `GameFileRecords(ctx, id)` reads one consistent snapshot of a Game's `Game`, `World`, `Characters`, `WorldPersonas`, optional `FreePersona`, used `Presets`, `Dock`, `Story`, all Swipe `RewriteChats`, all `MemoryEntries`, all `CardChanges`, all `HistoryCuts`, and all `PlayerChanges` without reading `Settings`, `Connections`, or `LLMMessages`. `ImportGame(ctx, imp)` atomically validates `imp`, checks for Game name, World, Persona, and Preset collisions (`*ImportCollisionError`), and stores any new images, World/Characters/WorldPersonas, Free Persona, and custom Presets. It then inserts the Game, Dock, Messages, Swipes (preserving `Edited`), Rewrite chats, Memory entries, Card changes (preserving `Undone`), History cuts, and Player changes with newly assigned record IDs and remapped Message IDs, sets the new Game as the active Game, and fires `OnCommit` once on commit (0 times on error or rollback).

**S37. Bounded in-memory storage.** An in-memory store configured with a positive `MaxBytes` cap accounts for stored images, Messages, Swipes, Rewrite chats, Memory entries, Card changes, LLM messages, Settings, Worlds, Characters, Personas, and Presets. Writes that would push total accounted bytes above `MaxBytes` fail atomically with `ErrStorageLimit`, leave stored state unchanged, and fire `OnCommit` 0 times. Deletions, prunes, prompt purges, and writes that do not increase total accounted bytes always succeed. Read-only `ShippedCache` entries prepared via `PrepareShipped` may be shared across stores without duplicating shipped data.

## 10. Not in scope

The storage layer does **not** implement:
- HTTP routing and response rendering.
- HTML templates.
- Prompt assembly and token budgeting.
- LLM calls and retries.
- Job, Autoplay and busy-state orchestration.
- `data/` file parsing on disk.
- CLI flag parsing.
