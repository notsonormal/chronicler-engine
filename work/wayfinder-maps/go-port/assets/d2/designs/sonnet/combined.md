# Storage layer for the Chronicler interactive fiction engine: design and Go code

**Provenance.** I copied no storage code from any other project. I used these generally known SQLite practices (general knowledge, not taken from a repository):

- One writer connection plus a small read pool, in WAL mode.
- `modernc.org/sqlite`'s documented `_pragma=` and `_txlock=` DSN parameters.
- Deferred composite foreign keys.
- Triggers for invariants.

I could not compile or run any of this code, so it is untested.

---

## 1. Summary

- **One engine, two backends.** `OpenSQLite` and `OpenMemory` share all logic. The memory store runs the same schema and the same code on a private SQLite `:memory:` database. That database is held by a pool of exactly one connection, so reads and writes are serialized. This gives identical behaviour, errors, tombstones, rollback and export output by construction (S7). See Assumption A1 and Question Q1.
- **Packages** (each under 2,000 lines):
  - `chronicle`: `Design`, the file lock and the open sequence. It is the only package that imports `modernc.org/sqlite`.
  - `schema`: migrations and the runner.
  - `dbx`: transaction runner, `OnCommit` plumbing, time and JSON helpers.
  - `catalog`: shipped overlay, tombstones, Worlds, Characters, Personas, presets, Settings, images.
  - `play`: Games, Story and `GameTx`.
  - `ledger`: LLM messages and export.
  - The root store embeds `*catalog.Catalog`, `*play.Play` and `*ledger.Ledger`, whose method sets are disjoint.
- **Writes** go through a single writer connection (`MaxOpenConns(1)`) with `_txlock=immediate`, so every write is `BEGIN IMMEDIATE`. Reads use a separate pool of up to 4 connections, each with a deferred WAL snapshot transaction. `OnCommit` is called after `COMMIT` and after the write transaction has finished.
- **Invariants live in the schema.**
  - Swipes: composite primary key, contiguity trigger, and a deferred composite foreign key from the Message's `active_swipe_index` to its Swipe.
  - Memory entries and Card changes: cascade from their owning Swipe.
  - Deliberately no foreign keys on `source_message_id`, `first_message_id`, `last_message_id`, Game→World, Game→Persona or Game→preset (S29, S24).
- **Overlay.** Shipped data is held in immutable in-process maps. A stored user row wins, otherwise the shipped entry is deep-copied, and a `tombstones(kind, scope, id)` row hides and reserves a key.
- **Image garbage collection** inspects only the hashes previously referenced by the mutated or deleted cards, inside the same write transaction. Upload and cleanup are serialized by the single writer.
- **Export** is one read snapshot transaction. It reads every table inside that transaction and builds the wire structs with non-nil collections.
- **File lock.** `flock(LOCK_EX|LOCK_NB)` on `<path>.lock`, taken before SQLite is touched. The schema version is peeked from the file header, so a too-new database is rejected without creating sidecars.

---

## 2. Schema and migrations

### 2.1 Migrations

`schema.Migrations()` returns a fresh slice each call with three steps:

1. `catalog`
2. `games_and_story`
3. `llm_messages`

Each step is DDL only. `schema.Apply(ctx, writerDB, from)` runs, for every migration with `Version > from`, one transaction containing the migration SQL followed by `PRAGMA user_version = <Version>`. `user_version` therefore advances as each step commits (S2). Versions are contiguous 1..3.

### 2.2 Tables

All JSON columns have `CHECK (json_valid(col))`. JSON documents are `encoding/json` encodings of `storespec` value types, kept in private row structs (A4). Timestamps are fixed-width UTC text, `2006-01-02T15:04:05.000000000Z`. This is nanosecond-exact and sorts lexicographically.

**Migration 1: catalog**

| Table | Key and constraints | Notes |
|---|---|---|
| `settings` | PK `id` with `CHECK(id=1)` | slot columns, `text_check_mode`, `ignored_words` JSON, `agents` JSON. The row is absent until saved or seeded, which gives `ErrMissingSettings`. |
| `connections` | PK `id` (non-empty), `UNIQUE(position)`, `UNIQUE(name_key)`, `CHECK(name<>'')` | `name_key = lower(trim(name))`, which enforces case-insensitive uniqueness in storage as well as in code. `position` keeps the stored order. |
| `mode_defaults` | PK `mode` | four preset-ID columns, queried for the `DeletePreset` in-use check. |
| `presets` | PK `id`, `CHECK(kind IN …)`, `CHECK(response_length IN …)` | custom presets only. `allowed_modes` is JSON and `option_count` is nullable. |
| `worlds` | PK `world_key` | user copies only. Columns for metadata, plus JSON columns `map_json`, `scenarios`, `triggers`, `lorebook`, `objectives`, `global_rules`. |
| `characters` | PK `(world_key, id)`, both non-empty | card columns; `inventory` and `relationships` are JSON. Indexes on `profile_image` and `headshot_image`. |
| `personas` | PK `persona_key`; `world_key` is `''` for a Free Persona | same card columns, same image indexes. |
| `tombstones` | PK `(kind, scope, id)`, `CHECK(kind IN ('world','character','persona'))`, `WITHOUT ROWID` | world: `scope=''`, `id=key`. Character: `scope=worldKey`, `id=charID` (so tombstones are per World). Persona: `scope=''`. |
| `images` | PK `hash`, `CHECK(length(hash)=64)`, MIME `CHECK IN` the 3 types, `CHECK(length(data)>0)` | |

**Migration 2: games and story**

| Table | Constraints | Notes |
|---|---|---|
| `games` | PK `id` AUTOINCREMENT, `name UNIQUE CHECK(trim(name)<>'')`, `CHECK(trim(display_name)<>'')`, `CHECK((failure_line IS NULL)=(failure_raw IS NULL))` | settings columns inline. No FK to worlds, personas or presets, so a later-deleted preset never blocks Reset. Indexes: `(updated_at DESC, id DESC)`, `(world_key)`, `(persona_key)`. |
| `active_game` | PK `id` with `CHECK(id=1)`, `game_id NOT NULL` | deliberately no FK, so a dangling pointer is detected and reported rather than silently nulled (S21). |
| `docks` | PK `game_id` → `games` ON DELETE CASCADE | `offered` is JSON, so nil and empty round-trip faithfully. |
| `messages` | PK `id` AUTOINCREMENT; `game_id` → `games` CASCADE; `kind CHECK IN` the 5 kinds; `active_swipe_index CHECK(>=0)`; `FOREIGN KEY(id, active_swipe_index) REFERENCES swipes(message_id, idx) DEFERRABLE INITIALLY DEFERRED` | the deferred FK makes an out-of-range active index impossible at commit. AUTOINCREMENT means IDs are never reused. Index `(game_id, id)`. |
| `swipes` | PK `(message_id, idx)`, `idx>=0`, `message_id` → `messages` CASCADE | `state` is JSON. Trigger `swipes_contiguous` aborts any insert with `idx <> COUNT(*)` of that Message's Swipes. |
| `rewrite_chats` | PK `message_id` → `messages` CASCADE | at most one chat per Message. |
| `rewrite_requests` | PK `id`; `message_id` → `rewrite_chats` CASCADE; `UNIQUE(message_id, seq)`; `CHECK(shown_draft>=-1)` | |
| `rewrite_drafts` | PK `id`; `request_id` → `rewrite_requests` CASCADE; `UNIQUE(request_id, seq)`; `CHECK(used IN (0,1))` | |
| `memory_entries` | PK `id`; `game_id` → `games` CASCADE; `FOREIGN KEY(owning_message_id, owning_swipe_index) → swipes ON DELETE CASCADE`; `first_message_id` and `last_message_id` have no FK | indexes `(owning_message_id, owning_swipe_index, position, id)` and `(game_id)`. |
| `card_changes` | PK `id`; `game_id` → `games` CASCADE; nullable owner pair with `CHECK((owning_message_id IS NULL)=(owning_swipe_index IS NULL))`; composite FK to `swipes` ON DELETE CASCADE (not enforced when NULL); `source_message_id` has no FK | indexes on owner and `(game_id, created_at, id)`. |

**Migration 3: LLM messages**

`llm_messages`: PK `id` AUTOINCREMENT (monotonic, never reused); nullable `game_id` → `games` ON DELETE CASCADE; `CHECK(role IN …)`; `CHECK(kind IN …)`; `called_at` text; `raw_request` and `raw_response` BLOBs, nullable and unvalidated; `unprompted_entries` nullable JSON. Indexes: `(game_id, id DESC)` and `(role, id DESC)`.

### 2.3 Pragmas, handles and the file lock

- **Per-connection pragmas** come through `modernc` DSN `_pragma=` parameters: `foreign_keys(1)`, `synchronous(NORMAL)`, `busy_timeout(5000)`. They are applied to every connection in both pools.
- **The writer DSN** also has `_txlock=immediate`, so `BeginTx` issues `BEGIN IMMEDIATE`. The reader DSN adds `query_only(1)`.
- **The path** is made absolute and encoded with `url.URL{Path}.EscapedPath()`, so `?`, `#`, `%` and spaces are safe in `file:` URIs.
- **Writer and reader pools.** The writer pool has `MaxOpenConns(1)`. The reader pool has up to 4 connections.
- **Memory store:** `":memory:?…"` with the same pragmas and a single shared connection (A1). No lock is taken.
- **`OpenSQLite` sequence:**
  1. Reject an empty path or `":memory:"` with `ErrInvalidInput`.
  2. Validate non-empty `DefaultSettings` (S17). This has no side effects and fails the open with that error.
  3. Take the lock: open `<abs>.lock` with `O_CREATE|O_RDWR` and call `syscall.Flock(fd, LOCK_EX|LOCK_NB)`. `EWOULDBLOCK` returns `ErrDatabaseLocked` immediately.
  4. Peek `user_version` by reading bytes 60..63 of the main file header. This creates no `-wal` or `-shm`. If a non-empty `-wal` exists or the header is unreadable, fall back to `PRAGMA user_version` through SQLite. If the version is greater than `len(Migrations())`, release the lock and return `fmt.Errorf("%w …", ErrSchemaTooNew)` having touched nothing.
  5. Open the writer, run `PRAGMA journal_mode=wal`, then `schema.Apply`.
  6. Open the reader pool and assemble the store.
  7. If the database was brand new (`user_version == 0`) and `DefaultSettings.Connections` is non-empty, seed Settings silently.
  - On any failure, close the readers, then the writer, then the lock fd.
- **`Close()`** is guarded by `sync.Once`. It closes the readers, then the writer (the last connection checkpoints the WAL), then the lock fd. The `.lock` file is never unlinked. After `Close`, a new open of the same path succeeds.

---

## 3. Shipped overlay, user copies and tombstones

- **Shipped data** is deep-cloned (JSON round trip, which preserves nil versus empty) into per-kind maps when `catalog.New` runs. It is never mutated afterwards. Every read of a shipped entry returns a fresh clone, so callers cannot corrupt shipped data, and concurrent reads of the immutable maps are race-free. Shipped presets are forced to `IsDefault=true`.
- **Resolution (S9).** For World, Character, Persona and Preset: a stored row wins. Otherwise the shipped clone is returned if no tombstone hides it. Otherwise the result is `*ReadError{Record: …, Err: ErrNotFound}`.
  - A stored copy and a tombstone for the same key cannot coexist. Deletion removes the copy and writes the tombstone in one transaction, and saves reject tombstoned keys.
  - List methods merge shipped (minus tombstoned) with stored rows, with stored rows winning, then sort by key or ID. Results are non-nil empty slices when there are no entries.
  - `Characters(world)` first checks that the World is visible and not tombstoned (`RecordWorld/ErrNotFound` otherwise).
- **Tombstones (S10).**
  - Deleting a shipped World, Character or Persona inserts a `tombstones` row in the same transaction as the delete. It is persistent, so it survives restarts, and it keeps hiding the resource.
  - Character tombstones are scoped by `(worldKey, charID)`.
  - `SaveWorld`, `SaveTriggers`, `SaveLorebook`, `SaveObjectives`, `SaveCharacter` (World and Character key) and `SavePersona` check the relevant tombstone first and return `ErrKeyReserved`.
  - Deleting a user-only resource writes no tombstone, so its key can be reused.
- **`DeleteWorld` (S12)** runs in one write transaction:
  1. `ErrInUse` if any game row uses the key.
  2. `ErrNotFound` if the World is not visible.
  3. Collect image references from the stored Characters and World Personas of that World.
  4. Delete the user copy, and add a world tombstone if the World is shipped.
  5. Delete the stored Characters and World Personas of the World.
  6. Add tombstones for every shipped Character of the World and every shipped Persona whose `WorldKey` equals the key, whether or not a user copy existed. Free Personas are untouched.
  7. Run image GC on the collected references.
- **World edits (S11).**
  - `SaveWorld` loads the existing user copy. If there is none, it takes the shipped World as the base, and an empty World for a brand-new key. It replaces `WorldMeta` (Map, Scenarios, and so on) and keeps the base's Triggers, Lorebook and Objectives. Seeding from shipped therefore happens inside the same transaction as the write.
  - `SaveTriggers`, `SaveLorebook` and `SaveObjectives` call `editable`: tombstone gives `ErrKeyReserved`; a user copy is used as is; a shipped World with no copy is cloned; otherwise `ReadError{RecordWorld, ErrNotFound}`. They replace only their own section and write the whole row back. That write is the "materialize first" step, in the same transaction.
- **Presets (S15).** Built-ins live only in memory. `SavePreset` returns `ErrReadOnly` if `IsDefault` is set or the ID is shipped, and only then validates input. `DeletePreset` returns `ErrReadOnly` for a shipped ID and `ErrNotFound` if there is no custom preset with that ID. Inside the write transaction it checks `games.preset_*` and `mode_defaults.*_preset` for references and returns `ErrInUse` if any exist. Because the writer is serialized, a concurrent assign or delete cannot interleave.
- **Boot Settings (S16).** `Seed` runs only when `user_version==0` before migrations (`OpenSQLite`) or always at creation (`OpenMemory`), and only if `DefaultSettings.Connections` is non-empty. It uses `WriteSilent` (no `OnCommit`). Reopening a version >0 database never re-seeds. `Settings()` returns `ReadError{RecordSettings, ErrMissingSettings}` whenever the row is absent. Settings validation (S17) runs before the open touches the filesystem.

---

## 4. Transactions, concurrency and commit callbacks

- **`dbx.DB.Write`** begins a write transaction on the single writer connection, which is `BEGIN IMMEDIATE`. It runs `fn(tx)` returning `(changed bool, err)`, then commits. A deferred `Rollback` covers errors and panics. A panic unwinds through the defer, so it is rolled back and then propagates, which is the re-panic required by S6. After a successful commit, if `changed` is true, `OnCommit` is called. By then the transaction is finished and the writer connection is already free for the next writer, so the callback may read, and even write, the store.
- **`WriteSilent`** is the same without the callback. It is used only for boot seeding.
- **`OnCommit` counts** (S5) are decided by the `changed` result of each operation:
  - `Update` reports `changed` if any mutating `GameTx` method ran.
  - `DeleteGame` of a missing Game reports `false`.
  - `PruneLLMMessages` reports `rowsDeleted>0`.
  - `PutImage` reports `RowsAffected>0` from `INSERT OR IGNORE`.
  - All other Store writes report `true`.
  - Failed writes and rollbacks never call it. Migrations and seeding never call it.
- **`Update`** runs as one `Write`. It first loads the Game (a missing Game gives `ReadError{RecordGame, ErrNotFound}` without calling `fn`). `GameTx` methods use only the `*sql.Tx`, never the pool, which would deadlock the single writer. Every mutating method validates before its first write and sets `mutated=true` just before writing. An error returned by `fn` rolls back all of its writes.
- **Reads** use a deferred WAL snapshot transaction per call, so each Store read, including multi-table reads and `ExportGame`, sees one consistent state. Writers do not block them.
- **SQLite versus memory.** SQLite gets cross-process safety from the file lock and in-process serialization from the one-connection writer pool. Memory gets full serialization from its one-connection pool.
- **Race freedom under `-race`.**
  - Shared Go state is immutable after construction (the shipped maps, the clone-on-read rule, the `Options` copies).
  - All mutable state lives in SQLite, behind `database/sql`'s own synchronization.
  - There are no goroutines and no package-level mutable state.
  - Rows are fully drained before another statement runs on the same transaction.

---

## 5. Story invariants, Rewrite chats, memory, images and export

- **Swipes.**
  - New Swipes use `idx = COUNT(*)`. The trigger rejects anything else, and the composite primary key rejects duplicates.
  - `messages.active_swipe_index` has a deferred composite FK to `swipes`, so an active index that points at no Swipe cannot commit.
  - Reads re-verify everything: contiguity, an active index in range, at least one Swipe, and decodable state. Any violation is `ReadError{RecordStory}` and nothing is repaired.
  - Every Swipe update checks `RowsAffected` and returns `ErrNotFound` on zero.
  - Opening Messages with k Scenarios insert Swipes 0..k-1 in order.
- **`UseDraft`.** After checking last-Message, draft ownership and `Used`, it runs all of these in one transaction:
  - One `INSERT … SELECT` clones the prior active Swipe row (event record, directions, state JSON) with the new index and the Draft's text.
  - It marks the Draft used.
  - `INSERT … SELECT` copies Memory entries owned by `(msgID, prior)`, excluding those that cover `msgID`. An entry covers `msgID` when both `first_message_id` and `last_message_id` exist as Messages of this Game and `first<=msgID<=last`. Message IDs ascend with story order, so the ID comparison is the position comparison. If either endpoint is not found, the entry is copied.
  - A second `INSERT … SELECT` copies Card changes with `source_message_id <> msgID`, keeping `created_at`. New IDs come from AUTOINCREMENT.
  - It sets the active index, empties the dock for narration kinds, and bumps `UpdatedAt`.
- **`DeleteLast`** deletes the last `messages` row. Cascades remove its Swipes, its Rewrite chat, and the Memory entries and Card changes owned by those Swipes. Unowned Card changes and Memory entries owned by other Messages survive, because there is no FK on source or cover IDs.
- **`PruneLLMMessages`.** One statement deletes rows that meet both conditions:
  - they are not the `MAX(id)` of their role across the whole table;
  - their rank is `> keep` within `PARTITION BY game_id ORDER BY id DESC`.
  - `NULL` Game IDs partition together. The returned count is `RowsAffected`.
- **`NewestPerRole`** is `WHERE id IN (SELECT MAX(id) … GROUP BY role)` over all rows.
- **Images.**
  - `SaveCharacter` and `SavePersona` check that every `/images/<hash>` reference exists (`ErrUnknownImage`). They write the card, then run GC only on the hashes referenced by the previously stored copy.
  - A hash is deleted only if no `characters` or `personas` row references it as `profile_image` or `headshot_image`.
  - `DeleteCharacter`, `DeletePersona` and `DeleteWorld` GC the hashes of the deleted cards the same way.
  - `PutImage` and card saves share the single writer. A freshly uploaded image is never in any "previously referenced" set, so GC cannot delete it before its card save commits.
  - Uploads are idempotent. The row is `INSERT OR IGNORE`, and the callback fires only when a row was inserted.
- **`ExportGame`** runs in one read snapshot. It loads the Game, World, Persona, visible Characters, Settings, Story, all Memory entries, all Card changes, active-Swipe Card changes and the Game's LLM messages. It then builds `GameExport`.
  - Maps and slices are non-nil.
  - Timestamps are `UTC().Format(time.RFC3339Nano)`.
  - Raw payloads: whitespace-only becomes `null`, valid JSON is passed through, and invalid bytes become a JSON string.
  - `ExportConnection` has no key field, and the conversion never reads `APIKey`.
  - Chosen presets resolve through the overlay and are omitted on `ErrNotFound`.
  - Swipe entries are sorted by `position, id`, and Swipe Card changes by `created_at, id`.
- **`ListAllGameIDs`** returns ascending IDs in a non-nil slice (S34).

---

## 6. The code

```go
// file: internal/adapters/storage/chronicle/design.go
// Package chronicle is the storage implementation of Chronicler Engine: a SQLite store and an
// in-memory store (a private SQLite :memory: database) sharing one engine.
package chronicle

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/catalog"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/ledger"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/play"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/schema"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Design exports the constructors and migrations of this implementation.
func Design() storespec.Design {
	return storespec.Design{
		OpenSQLite: OpenSQLite,
		OpenMemory: OpenMemory,
		Migrations: schema.Migrations,
	}
}

type store struct {
	*catalog.Catalog
	*play.Play
	*ledger.Ledger

	w, r *sql.DB
	lock *os.File
	once sync.Once
	err  error
}

var _ storespec.Store = (*store)(nil)

// Close releases all handles and the file lock. It is idempotent.
func (s *store) Close() error {
	s.once.Do(func() {
		var errs []error
		if s.r != nil && s.r != s.w {
			errs = append(errs, s.r.Close())
		}
		errs = append(errs, s.w.Close())
		if s.lock != nil {
			errs = append(errs, s.lock.Close())
		}
		s.err = errors.Join(errs...)
	})
	return s.err
}

func checkBoot(opts storespec.Options) error {
	if len(opts.Shipped.DefaultSettings.Connections) > 0 {
		return catalog.ValidateSettings(opts.Shipped.DefaultSettings)
	}
	return nil
}

func assemble(ctx context.Context, w, r *sql.DB, lock *os.File, opts storespec.Options, fresh bool) (*store, error) {
	clock := opts.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	db := &dbx.DB{W: w, R: r, Clock: clock, OnCommit: opts.OnCommit}
	cat := catalog.New(db, opts.Shipped)
	if fresh && len(opts.Shipped.DefaultSettings.Connections) > 0 {
		if err := cat.Seed(ctx, opts.Shipped.DefaultSettings); err != nil {
			return nil, err
		}
	}
	return &store{
		Catalog: cat,
		Play:    play.New(db, cat),
		Ledger:  ledger.New(db, cat),
		w:       w,
		r:       r,
		lock:    lock,
	}, nil
}
```

```go
// file: internal/adapters/storage/chronicle/sqlite.go
package chronicle

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/schema"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const sqliteHeader = "SQLite format 3\x00"

func fileDSN(abs string, writer bool) string {
	u := url.URL{Path: abs}
	params := []string{
		"_pragma=foreign_keys(1)",
		"_pragma=synchronous(NORMAL)",
		"_pragma=busy_timeout(5000)",
	}
	if writer {
		params = append(params, "_txlock=immediate")
	} else {
		params = append(params, "_pragma=query_only(1)")
	}
	return "file:" + u.EscapedPath() + "?" + strings.Join(params, "&")
}

// peekUserVersion reads PRAGMA user_version straight from the database header so that a
// too-new database is rejected without SQLite creating -wal/-shm sidecars. ok=false means the
// caller must ask SQLite instead.
func peekUserVersion(path string) (version int, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, errors.Is(err, fs.ErrNotExist)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return 0, false
	}
	if fi.Size() == 0 {
		return 0, true
	}
	if st, err := os.Stat(path + "-wal"); err == nil && st.Size() > 0 {
		return 0, false
	}
	hdr := make([]byte, 100)
	if _, err := io.ReadFull(f, hdr); err != nil {
		return 0, false
	}
	if string(hdr[:16]) != sqliteHeader {
		return 0, false
	}
	return int(binary.BigEndian.Uint32(hdr[60:64])), true
}

func tooNew(have, want int) error {
	return fmt.Errorf("%w: database is at version %d, this binary knows %d", storespec.ErrSchemaTooNew, have, want)
}

// OpenSQLite opens (or creates) the file-backed store at path.
func OpenSQLite(ctx context.Context, path string, opts storespec.Options) (storespec.Store, error) {
	if path == "" || path == ":memory:" {
		return nil, fmt.Errorf("%w: database path %q", storespec.ErrInvalidInput, path)
	}
	if err := checkBoot(opts); err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	lock, err := acquireLock(abs + ".lock")
	if err != nil {
		return nil, err
	}
	var w, r *sql.DB
	fail := func(err error) (storespec.Store, error) {
		if r != nil {
			_ = r.Close()
		}
		if w != nil {
			_ = w.Close()
		}
		_ = lock.Close()
		return nil, err
	}

	known := len(schema.Migrations())
	ver, ok := peekUserVersion(abs)
	if ok && ver > known {
		return fail(tooNew(ver, known))
	}
	if w, err = sql.Open("sqlite", fileDSN(abs, true)); err != nil {
		return fail(err)
	}
	w.SetMaxOpenConns(1)
	if !ok {
		if err := w.QueryRowContext(ctx, "PRAGMA user_version").Scan(&ver); err != nil {
			return fail(err)
		}
		if ver > known {
			return fail(tooNew(ver, known))
		}
	}
	var mode string
	if err := w.QueryRowContext(ctx, "PRAGMA journal_mode=wal").Scan(&mode); err != nil {
		return fail(err)
	}
	if err := schema.Apply(ctx, w, ver); err != nil {
		return fail(err)
	}
	if r, err = sql.Open("sqlite", fileDSN(abs, false)); err != nil {
		return fail(err)
	}
	r.SetMaxOpenConns(4)
	st, err := assemble(ctx, w, r, lock, opts, ver == 0)
	if err != nil {
		return fail(err)
	}
	return st, nil
}
```

```go
// file: internal/adapters/storage/chronicle/lock_unix.go
//go:build unix

package chronicle

import (
	"errors"
	"os"
	"syscall"

	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// acquireLock takes an exclusive non-blocking flock on path. flock is per open file description,
// so contention inside one process is detected as well.
func acquireLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, storespec.ErrDatabaseLocked
		}
		return nil, err
	}
	return f, nil
}
```

```go
// file: internal/adapters/storage/chronicle/memory.go
package chronicle

import (
	"context"
	"database/sql"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/schema"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const memoryDSN = ":memory:?_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_txlock=immediate"

// OpenMemory opens an in-memory store. It runs the same schema and engine as OpenSQLite on a
// private :memory: database held by exactly one connection, so every operation is serialized.
func OpenMemory(opts storespec.Options) (storespec.Store, error) {
	if err := checkBoot(opts); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", memoryDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	ctx := context.Background()
	if err := schema.Apply(ctx, db, 0); err != nil {
		_ = db.Close()
		return nil, err
	}
	st, err := assemble(ctx, db, db, nil, opts, true)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return st, nil
}
```

```go
// file: internal/adapters/storage/chronicle/schema/schema.go
// Package schema holds the ordered immutable migrations and the runner.
package schema

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Migrations returns a fresh ordered copy of all migrations, versions 1..N.
func Migrations() []storespec.Migration {
	return []storespec.Migration{
		{Version: 1, Name: "catalog", SQL: catalogSQL},
		{Version: 2, Name: "games_and_story", SQL: gamesSQL},
		{Version: 3, Name: "llm_messages", SQL: llmSQL},
	}
}

// Apply runs every migration with Version > from, each in its own transaction that also sets
// PRAGMA user_version.
func Apply(ctx context.Context, db *sql.DB, from int) error {
	for _, m := range Migrations() {
		if m.Version <= from {
			continue
		}
		if err := applyOne(ctx, db, m); err != nil {
			return fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
	}
	return nil
}

func applyOne(ctx context.Context, db *sql.DB, m storespec.Migration) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
		return err
	}
	return tx.Commit()
}
```

```go
// file: internal/adapters/storage/chronicle/schema/sql.go
package schema

const catalogSQL = `
CREATE TABLE settings (
    id               INTEGER PRIMARY KEY CHECK (id = 1),
    slot_narration   TEXT NOT NULL,
    slot_quantifier  TEXT NOT NULL,
    slot_impersonate TEXT NOT NULL DEFAULT '',
    slot_options     TEXT NOT NULL DEFAULT '',
    text_check_mode  TEXT NOT NULL DEFAULT '',
    ignored_words    TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(ignored_words)),
    agents           TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(agents))
);
CREATE TABLE connections (
    id                  TEXT PRIMARY KEY CHECK (id <> ''),
    position            INTEGER NOT NULL UNIQUE,
    name                TEXT NOT NULL CHECK (name <> ''),
    name_key            TEXT NOT NULL UNIQUE,
    provider            TEXT NOT NULL,
    model               TEXT NOT NULL,
    api_key             TEXT NOT NULL,
    base_url            TEXT NOT NULL,
    single_user_message INTEGER NOT NULL CHECK (single_user_message IN (0,1)),
    max_context_tokens  INTEGER NOT NULL,
    max_history_tokens  INTEGER NOT NULL,
    max_output_tokens   INTEGER NOT NULL,
    call_timeout_secs   INTEGER NOT NULL,
    reasoning_effort    TEXT NOT NULL,
    provider_order      TEXT NOT NULL CHECK (json_valid(provider_order)),
    pin_provider_order  INTEGER NOT NULL CHECK (pin_provider_order IN (0,1))
);
CREATE TABLE mode_defaults (
    mode               TEXT PRIMARY KEY,
    system_preset      TEXT NOT NULL DEFAULT '',
    quantifier_preset  TEXT NOT NULL DEFAULT '',
    impersonate_preset TEXT NOT NULL DEFAULT '',
    options_preset     TEXT NOT NULL DEFAULT ''
);
CREATE TABLE presets (
    id              TEXT PRIMARY KEY CHECK (id <> ''),
    name            TEXT NOT NULL,
    kind            TEXT NOT NULL CHECK (kind IN ('System','Quantifier','Impersonate','Options')),
    role            TEXT NOT NULL,
    instructions    TEXT NOT NULL,
    writing_style   TEXT NOT NULL,
    output_format   TEXT NOT NULL,
    allowed_modes   TEXT NOT NULL CHECK (json_valid(allowed_modes)),
    option_count    INTEGER,
    response_length TEXT NOT NULL DEFAULT '' CHECK (response_length IN ('','flexible','short','moderate','long'))
);
CREATE TABLE worlds (
    world_key           TEXT PRIMARY KEY CHECK (world_key <> ''),
    name                TEXT NOT NULL,
    description         TEXT NOT NULL,
    global_rules        TEXT NOT NULL CHECK (json_valid(global_rules)),
    default_room_image  TEXT NOT NULL,
    default_scenario_id TEXT NOT NULL,
    narrator_mode       TEXT NOT NULL,
    perspective         TEXT NOT NULL,
    tense               TEXT NOT NULL,
    options_always_on   INTEGER NOT NULL CHECK (options_always_on IN (0,1)),
    map_json            TEXT NOT NULL CHECK (json_valid(map_json)),
    scenarios           TEXT NOT NULL CHECK (json_valid(scenarios)),
    triggers            TEXT NOT NULL CHECK (json_valid(triggers)),
    lorebook            TEXT NOT NULL CHECK (json_valid(lorebook)),
    objectives          TEXT NOT NULL CHECK (json_valid(objectives))
);
CREATE TABLE characters (
    world_key        TEXT NOT NULL CHECK (world_key <> ''),
    id               TEXT NOT NULL CHECK (id <> ''),
    name             TEXT NOT NULL,
    description      TEXT NOT NULL,
    personality      TEXT NOT NULL,
    scenario         TEXT NOT NULL,
    secrets          TEXT NOT NULL,
    example_dialogue TEXT NOT NULL,
    inventory        TEXT NOT NULL CHECK (json_valid(inventory)),
    relationships    TEXT NOT NULL CHECK (json_valid(relationships)),
    profile_image    TEXT NOT NULL,
    headshot_image   TEXT NOT NULL,
    PRIMARY KEY (world_key, id)
);
CREATE INDEX characters_profile ON characters(profile_image);
CREATE INDEX characters_headshot ON characters(headshot_image);
CREATE TABLE personas (
    persona_key      TEXT PRIMARY KEY CHECK (persona_key <> ''),
    world_key        TEXT NOT NULL,
    name             TEXT NOT NULL,
    description      TEXT NOT NULL,
    personality      TEXT NOT NULL,
    scenario         TEXT NOT NULL,
    secrets          TEXT NOT NULL,
    example_dialogue TEXT NOT NULL,
    inventory        TEXT NOT NULL CHECK (json_valid(inventory)),
    relationships    TEXT NOT NULL CHECK (json_valid(relationships)),
    profile_image    TEXT NOT NULL,
    headshot_image   TEXT NOT NULL
);
CREATE INDEX personas_world ON personas(world_key);
CREATE INDEX personas_profile ON personas(profile_image);
CREATE INDEX personas_headshot ON personas(headshot_image);
CREATE TABLE tombstones (
    kind  TEXT NOT NULL CHECK (kind IN ('world','character','persona')),
    scope TEXT NOT NULL DEFAULT '',
    id    TEXT NOT NULL,
    PRIMARY KEY (kind, scope, id)
) WITHOUT ROWID;
CREATE TABLE images (
    hash      TEXT PRIMARY KEY CHECK (length(hash) = 64),
    mime_type TEXT NOT NULL CHECK (mime_type IN ('image/png','image/jpeg','image/webp')),
    data      BLOB NOT NULL CHECK (length(data) > 0)
);
`

const gamesSQL = `
CREATE TABLE games (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    world_key          TEXT NOT NULL,
    persona_key        TEXT NOT NULL,
    name               TEXT NOT NULL UNIQUE CHECK (trim(name) <> ''),
    display_name       TEXT NOT NULL CHECK (trim(display_name) <> ''),
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL,
    narrator_mode      TEXT NOT NULL,
    perspective        TEXT NOT NULL,
    tense              TEXT NOT NULL,
    preset_system      TEXT NOT NULL,
    preset_quantifier  TEXT NOT NULL,
    preset_impersonate TEXT NOT NULL,
    preset_options     TEXT NOT NULL,
    options_always_on  INTEGER NOT NULL CHECK (options_always_on IN (0,1)),
    authors_note       TEXT NOT NULL,
    failure_line       TEXT,
    failure_raw        TEXT,
    CHECK ((failure_line IS NULL) = (failure_raw IS NULL))
);
CREATE INDEX games_recent ON games(updated_at DESC, id DESC);
CREATE INDEX games_world ON games(world_key);
CREATE INDEX games_persona ON games(persona_key);
CREATE TABLE active_game (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    game_id INTEGER NOT NULL
);
CREATE TABLE docks (
    game_id      INTEGER PRIMARY KEY REFERENCES games(id) ON DELETE CASCADE,
    offered      TEXT NOT NULL CHECK (json_valid(offered)),
    failure_line TEXT,
    failure_raw  TEXT,
    CHECK ((failure_line IS NULL) = (failure_raw IS NULL))
);
CREATE TABLE messages (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    kind               TEXT NOT NULL CHECK (kind IN ('opening_narration','typed_input','impersonate_input','narration','event_narration')),
    timestamp          TEXT NOT NULL,
    active_swipe_index INTEGER NOT NULL DEFAULT 0 CHECK (active_swipe_index >= 0),
    FOREIGN KEY (id, active_swipe_index) REFERENCES swipes(message_id, idx) DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX messages_game ON messages(game_id, id);
CREATE TABLE swipes (
    message_id            INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    idx                   INTEGER NOT NULL CHECK (idx >= 0),
    text                  TEXT NOT NULL,
    has_event             INTEGER NOT NULL CHECK (has_event IN (0,1)),
    event_trigger_key     TEXT NOT NULL,
    event_name            TEXT NOT NULL,
    event_direction       TEXT NOT NULL,
    guide_direction       TEXT NOT NULL,
    impersonate_direction TEXT NOT NULL,
    state                 TEXT NOT NULL CHECK (json_valid(state)),
    PRIMARY KEY (message_id, idx)
);
CREATE TRIGGER swipes_contiguous BEFORE INSERT ON swipes
WHEN NEW.idx <> (SELECT COUNT(*) FROM swipes WHERE message_id = NEW.message_id)
BEGIN
    SELECT RAISE(ABORT, 'swipe indices must be contiguous');
END;
CREATE TABLE rewrite_chats (
    message_id INTEGER PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE
);
CREATE TABLE rewrite_requests (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id  INTEGER NOT NULL REFERENCES rewrite_chats(message_id) ON DELETE CASCADE,
    seq         INTEGER NOT NULL CHECK (seq >= 0),
    text        TEXT NOT NULL,
    shown_draft INTEGER NOT NULL DEFAULT -1 CHECK (shown_draft >= -1),
    UNIQUE (message_id, seq)
);
CREATE TABLE rewrite_drafts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES rewrite_requests(id) ON DELETE CASCADE,
    seq        INTEGER NOT NULL CHECK (seq >= 0),
    text       TEXT NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0 CHECK (used IN (0,1)),
    created_at TEXT NOT NULL,
    UNIQUE (request_id, seq)
);
CREATE TABLE memory_entries (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id  INTEGER NOT NULL,
    owning_swipe_index INTEGER NOT NULL,
    first_message_id   INTEGER NOT NULL,
    last_message_id    INTEGER NOT NULL,
    story_time         TEXT NOT NULL,
    place              TEXT NOT NULL,
    took_part          TEXT NOT NULL CHECK (json_valid(took_part)),
    others             TEXT NOT NULL CHECK (json_valid(others)),
    what_happened      TEXT NOT NULL,
    position           INTEGER NOT NULL,
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE INDEX memory_owner ON memory_entries(owning_message_id, owning_swipe_index, position, id);
CREATE INDEX memory_game ON memory_entries(game_id);
CREATE TABLE card_changes (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id  INTEGER,
    owning_swipe_index INTEGER,
    origin             TEXT NOT NULL,
    source_message_id  INTEGER NOT NULL,
    target_kind        TEXT NOT NULL,
    target_id          TEXT NOT NULL,
    target_name        TEXT NOT NULL,
    field              TEXT NOT NULL,
    partner_kind       TEXT NOT NULL,
    partner_id         TEXT NOT NULL,
    partner_name       TEXT NOT NULL,
    replaced_text      TEXT NOT NULL,
    new_text           TEXT NOT NULL,
    created_at         TEXT NOT NULL,
    CHECK ((owning_message_id IS NULL) = (owning_swipe_index IS NULL)),
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE INDEX card_changes_owner ON card_changes(owning_message_id, owning_swipe_index);
CREATE INDEX card_changes_game ON card_changes(game_id, created_at, id);
`

const llmSQL = `
CREATE TABLE llm_messages (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER REFERENCES games(id) ON DELETE CASCADE,
    role               TEXT NOT NULL CHECK (role IN ('narrator','quantifier','options','trigger','memory')),
    kind               TEXT NOT NULL CHECK (kind IN ('narration','impersonate','event','quantifier','options','story_memory','rewrite')),
    connection_name    TEXT NOT NULL,
    provider           TEXT NOT NULL,
    model              TEXT NOT NULL,
    called_at          TEXT NOT NULL,
    raw_request        BLOB,
    raw_response       BLOB,
    parsed_text        TEXT NOT NULL,
    error_text         TEXT NOT NULL,
    unprompted_entries TEXT CHECK (unprompted_entries IS NULL OR json_valid(unprompted_entries))
);
CREATE INDEX llm_messages_game ON llm_messages(game_id, id DESC);
CREATE INDEX llm_messages_role ON llm_messages(role, id DESC);
`
```

```go
// file: internal/adapters/storage/chronicle/dbx/dbx.go
// Package dbx holds the transaction runner and small helpers shared by the engine packages.
package dbx

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Q is the query surface shared by *sql.Tx and *sql.DB.
type Q interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Scanner is satisfied by *sql.Row and *sql.Rows.
type Scanner interface {
	Scan(dest ...any) error
}

// DB bundles the writer and reader pools, the clock and the commit callback.
type DB struct {
	W, R     *sql.DB
	Clock    func() time.Time
	OnCommit func()
}

// Now returns the UTC time from the configured clock.
func (d *DB) Now() time.Time { return d.Clock().UTC() }

func (d *DB) run(ctx context.Context, fn func(Q) (bool, error)) (bool, error) {
	tx, err := d.W.BeginTx(ctx, nil) // BEGIN IMMEDIATE via _txlock=immediate
	if err != nil {
		return false, err
	}
	done := false
	defer func() {
		if !done { // error or panic: roll back; a panic keeps propagating
			_ = tx.Rollback()
		}
	}()
	changed, err := fn(tx)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	done = true
	return changed, nil
}

// Write runs fn in one write transaction and calls OnCommit after the commit if fn reported a change.
func (d *DB) Write(ctx context.Context, fn func(Q) (bool, error)) error {
	changed, err := d.run(ctx, fn)
	if err != nil {
		return err
	}
	if changed && d.OnCommit != nil {
		d.OnCommit()
	}
	return nil
}

// WriteSilent runs fn in one write transaction without ever calling OnCommit (boot seeding).
func (d *DB) WriteSilent(ctx context.Context, fn func(Q) error) error {
	_, err := d.run(ctx, func(q Q) (bool, error) { return false, fn(q) })
	return err
}

// Read runs fn inside one read snapshot transaction.
func (d *DB) Read(ctx context.Context, fn func(Q) error) error {
	tx, err := d.R.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return fn(tx)
}

// View runs fn in a read snapshot and returns its value.
func View[T any](ctx context.Context, d *DB, fn func(Q) (T, error)) (T, error) {
	var out T
	err := d.Read(ctx, func(q Q) error {
		var e error
		out, e = fn(q)
		return e
	})
	if err != nil {
		var zero T
		return zero, err
	}
	return out, nil
}

// Each runs a query and calls scan for every row; rows are closed before returning.
func Each(ctx context.Context, q Q, query string, args []any, scan func(*sql.Rows) error) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// Exists reports whether the query (selecting one column) returns at least one row.
func Exists(ctx context.Context, q Q, query string, args ...any) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// Bool converts a bool to the 0/1 stored form.
func Bool(b bool) int {
	if b {
		return 1
	}
	return 0
}

const tsLayout = "2006-01-02T15:04:05.000000000Z07:00"

// FormatTime stores a time as fixed-width UTC text with nanoseconds (sorts lexicographically).
func FormatTime(t time.Time) string { return t.UTC().Format(tsLayout) }

// ParseTime reverses FormatTime.
func ParseTime(s string) (time.Time, error) {
	t, err := time.Parse(tsLayout, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// Enc encodes v as a JSON document. The stored value types contain nothing json cannot encode.
func Enc(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

// Dec decodes a JSON document.
func Dec(s string, v any) error { return json.Unmarshal([]byte(s), v) }

// Clone deep-copies a plain value through JSON (nil and empty collections are preserved).
func Clone[T any](v T) T {
	var out T
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return v
	}
	return out
}

// IsUnique reports whether err is a SQLite UNIQUE violation on the given table.column.
func IsUnique(err error, column string) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: "+column)
}
```

```go
// file: internal/adapters/storage/chronicle/catalog/catalog.go
// Package catalog implements the shipped overlay, user copies, tombstones, Settings, presets and images.
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Catalog serves World, Character, Persona, preset, Settings and image operations.
type Catalog struct {
	db       *dbx.DB
	worlds   map[sp.WorldKey]sp.World
	chars    map[sp.WorldKey]map[sp.CharacterID]sp.Character
	personas map[sp.PersonaKey]sp.Persona
	presets  map[sp.PresetID]sp.Preset
}

// New builds a Catalog over deep copies of the shipped data, which are never mutated afterwards.
func New(db *dbx.DB, shipped sp.Shipped) *Catalog {
	sh := dbx.Clone(shipped)
	c := &Catalog{
		db:       db,
		worlds:   map[sp.WorldKey]sp.World{},
		chars:    map[sp.WorldKey]map[sp.CharacterID]sp.Character{},
		personas: map[sp.PersonaKey]sp.Persona{},
		presets:  map[sp.PresetID]sp.Preset{},
	}
	for _, w := range sh.Worlds {
		c.worlds[w.Key] = w
	}
	for _, ch := range sh.Characters {
		m := c.chars[ch.WorldKey]
		if m == nil {
			m = map[sp.CharacterID]sp.Character{}
			c.chars[ch.WorldKey] = m
		}
		m[ch.ID] = ch
	}
	for _, p := range sh.Personas {
		c.personas[p.Key] = p
	}
	for _, p := range sh.Presets {
		p.IsDefault = true
		c.presets[p.ID] = p
	}
	return c
}

// Seed stores the boot Settings without calling OnCommit.
func (c *Catalog) Seed(ctx context.Context, s sp.Settings) error {
	return c.db.WriteSilent(ctx, func(q dbx.Q) error { return putSettings(ctx, q, s) })
}

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: %s", sp.ErrInvalidInput, fmt.Sprintf(format, a...))
}

func wrapRead(rec sp.Record, err error) error {
	if err == nil {
		return nil
	}
	var re *sp.ReadError
	if errors.As(err, &re) {
		return err
	}
	return &sp.ReadError{Record: rec, Err: err}
}

func tombed(ctx context.Context, q dbx.Q, kind, scope, id string) (bool, error) {
	return dbx.Exists(ctx, q, "SELECT 1 FROM tombstones WHERE kind=? AND scope=? AND id=?", kind, scope, id)
}

func addTomb(ctx context.Context, q dbx.Q, kind, scope, id string) error {
	_, err := q.ExecContext(ctx, "INSERT OR IGNORE INTO tombstones(kind,scope,id) VALUES(?,?,?)", kind, scope, id)
	return err
}

func tombSet(ctx context.Context, q dbx.Q, kind, scope string) (map[string]bool, error) {
	set := map[string]bool{}
	err := dbx.Each(ctx, q, "SELECT id FROM tombstones WHERE kind=? AND scope=?", []any{kind, scope}, func(r *sql.Rows) error {
		var id string
		if err := r.Scan(&id); err != nil {
			return err
		}
		set[id] = true
		return nil
	})
	return set, err
}
```

```go
// file: internal/adapters/storage/chronicle/catalog/world.go
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const worldCols = "world_key,name,description,global_rules,default_room_image,default_scenario_id,narrator_mode,perspective,tense,options_always_on,map_json,scenarios,triggers,lorebook,objectives"

// worldRow is the private stored form of a World.
type worldRow struct {
	key, name, desc, rules, roomImg, defScn, mode, persp, tense string
	optAlways                                                    bool
	mapJSON, scn, trig, lore, obj                                string
}

func (r *worldRow) dests() []any {
	return []any{&r.key, &r.name, &r.desc, &r.rules, &r.roomImg, &r.defScn, &r.mode, &r.persp, &r.tense,
		&r.optAlways, &r.mapJSON, &r.scn, &r.trig, &r.lore, &r.obj}
}

func (r worldRow) args() []any {
	return []any{r.key, r.name, r.desc, r.rules, r.roomImg, r.defScn, r.mode, r.persp, r.tense,
		dbx.Bool(r.optAlways), r.mapJSON, r.scn, r.trig, r.lore, r.obj}
}

func newWorldRow(w sp.World) worldRow {
	return worldRow{
		key: string(w.Key), name: w.Name, desc: w.Description, rules: dbx.Enc(w.GlobalRules),
		roomImg: w.DefaultRoomImage, defScn: string(w.DefaultScenarioID),
		mode: string(w.NarratorMode), persp: string(w.Perspective), tense: string(w.Tense),
		optAlways: w.OptionsAlwaysOn, mapJSON: dbx.Enc(w.Map), scn: dbx.Enc(w.Scenarios),
		trig: dbx.Enc(w.Triggers), lore: dbx.Enc(w.Lorebook), obj: dbx.Enc(w.Objectives),
	}
}

func (r worldRow) world() (sp.World, error) {
	var w sp.World
	w.Key = sp.WorldKey(r.key)
	w.Name = r.name
	w.Description = r.desc
	w.DefaultRoomImage = r.roomImg
	w.DefaultScenarioID = sp.ScenarioID(r.defScn)
	w.NarratorMode = sp.NarratorMode(r.mode)
	w.Perspective = sp.Perspective(r.persp)
	w.Tense = sp.Tense(r.tense)
	w.OptionsAlwaysOn = r.optAlways
	docs := []struct {
		src string
		dst any
	}{
		{r.rules, &w.GlobalRules}, {r.mapJSON, &w.Map}, {r.scn, &w.Scenarios},
		{r.trig, &w.Triggers}, {r.lore, &w.Lorebook}, {r.obj, &w.Objectives},
	}
	for _, d := range docs {
		if err := dbx.Dec(d.src, d.dst); err != nil {
			return sp.World{}, err
		}
	}
	return w, nil
}

func userWorld(ctx context.Context, q dbx.Q, key sp.WorldKey) (sp.World, bool, error) {
	var r worldRow
	err := q.QueryRowContext(ctx, "SELECT "+worldCols+" FROM worlds WHERE world_key=?", key).Scan(r.dests()...)
	if errors.Is(err, sql.ErrNoRows) {
		return sp.World{}, false, nil
	}
	if err != nil {
		return sp.World{}, false, err
	}
	w, err := r.world()
	if err != nil {
		return sp.World{}, false, err
	}
	return w, true, nil
}

func putWorld(ctx context.Context, q dbx.Q, w sp.World) error {
	_, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO worlds("+worldCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		newWorldRow(w).args()...)
	return err
}

// WorldQ resolves a visible World (user copy over shipped) inside an open transaction.
func (c *Catalog) WorldQ(ctx context.Context, q dbx.Q, key sp.WorldKey) (sp.World, error) {
	w, ok, err := userWorld(ctx, q, key)
	if err != nil {
		return sp.World{}, &sp.ReadError{Record: sp.RecordWorld, Err: err}
	}
	if ok {
		return w, nil
	}
	if sw, has := c.worlds[key]; has {
		t, err := tombed(ctx, q, "world", "", string(key))
		if err != nil {
			return sp.World{}, &sp.ReadError{Record: sp.RecordWorld, Err: err}
		}
		if !t {
			return dbx.Clone(sw), nil
		}
	}
	return sp.World{}, &sp.ReadError{Record: sp.RecordWorld, Err: sp.ErrNotFound}
}

func (c *Catalog) worldVisible(ctx context.Context, q dbx.Q, key sp.WorldKey) (bool, error) {
	if ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM worlds WHERE world_key=?", key); err != nil || ok {
		return ok, err
	}
	if _, has := c.worlds[key]; !has {
		return false, nil
	}
	t, err := tombed(ctx, q, "world", "", string(key))
	return !t, err
}

func (c *Catalog) notTombed(ctx context.Context, q dbx.Q, key sp.WorldKey) error {
	t, err := tombed(ctx, q, "world", "", string(key))
	if err != nil {
		return err
	}
	if t {
		return fmt.Errorf("%w: world %q", sp.ErrKeyReserved, key)
	}
	return nil
}

// requireWorld checks that key is a visible World for a write: ErrKeyReserved if tombstoned,
// ErrNotFound if missing.
func (c *Catalog) requireWorld(ctx context.Context, q dbx.Q, key sp.WorldKey) error {
	if err := c.notTombed(ctx, q, key); err != nil {
		return err
	}
	vis, err := c.worldVisible(ctx, q, key)
	if err != nil {
		return err
	}
	if !vis {
		return fmt.Errorf("%w: world %q", sp.ErrNotFound, key)
	}
	return nil
}

// Worlds lists visible Worlds ordered by Key.
func (c *Catalog) Worlds(ctx context.Context) ([]sp.World, error) {
	out, err := dbx.View(ctx, c.db, func(q dbx.Q) ([]sp.World, error) {
		tomb, err := tombSet(ctx, q, "world", "")
		if err != nil {
			return nil, err
		}
		byKey := map[sp.WorldKey]sp.World{}
		for k, w := range c.worlds {
			if !tomb[string(k)] {
				byKey[k] = dbx.Clone(w)
			}
		}
		err = dbx.Each(ctx, q, "SELECT "+worldCols+" FROM worlds", nil, func(rows *sql.Rows) error {
			var r worldRow
			if err := rows.Scan(r.dests()...); err != nil {
				return err
			}
			w, err := r.world()
			if err != nil {
				return err
			}
			byKey[w.Key] = w
			return nil
		})
		if err != nil {
			return nil, err
		}
		list := make([]sp.World, 0, len(byKey))
		for _, w := range byKey {
			list = append(list, w)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
		return list, nil
	})
	return out, wrapRead(sp.RecordWorld, err)
}

// World returns one visible World.
func (c *Catalog) World(ctx context.Context, key sp.WorldKey) (sp.World, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) (sp.World, error) { return c.WorldQ(ctx, q, key) })
}

// SaveWorld creates or updates a World's metadata, Scenarios and Map, keeping its other sections.
func (c *Catalog) SaveWorld(ctx context.Context, meta sp.WorldMeta) error {
	if meta.Key == "" {
		return bad("world key is empty")
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		if err := c.notTombed(ctx, q, meta.Key); err != nil {
			return false, err
		}
		base, ok, err := userWorld(ctx, q, meta.Key)
		if err != nil {
			return false, err
		}
		if !ok {
			base = sp.World{}
			if sw, has := c.worlds[meta.Key]; has {
				base = dbx.Clone(sw) // first user copy of a shipped World: seed sections from shipped
			}
		}
		base.WorldMeta = meta
		return true, putWorld(ctx, q, base)
	})
}

func (c *Catalog) editable(ctx context.Context, q dbx.Q, key sp.WorldKey) (sp.World, error) {
	if err := c.notTombed(ctx, q, key); err != nil {
		return sp.World{}, err
	}
	w, ok, err := userWorld(ctx, q, key)
	if err != nil {
		return sp.World{}, err
	}
	if ok {
		return w, nil
	}
	if sw, has := c.worlds[key]; has {
		return dbx.Clone(sw), nil
	}
	return sp.World{}, &sp.ReadError{Record: sp.RecordWorld, Err: sp.ErrNotFound}
}

func (c *Catalog) editWorld(ctx context.Context, key sp.WorldKey, mutate func(*sp.World)) error {
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		w, err := c.editable(ctx, q, key)
		if err != nil {
			return false, err
		}
		mutate(&w)
		return true, putWorld(ctx, q, w)
	})
}

// SaveTriggers replaces only the Triggers of a World.
func (c *Catalog) SaveTriggers(ctx context.Context, key sp.WorldKey, triggers []sp.Trigger) error {
	return c.editWorld(ctx, key, func(w *sp.World) { w.Triggers = triggers })
}

// SaveLorebook replaces only the Lorebook of a World.
func (c *Catalog) SaveLorebook(ctx context.Context, key sp.WorldKey, lorebook sp.Lorebook) error {
	return c.editWorld(ctx, key, func(w *sp.World) { w.Lorebook = lorebook })
}

// SaveObjectives replaces only the Objectives of a World.
func (c *Catalog) SaveObjectives(ctx context.Context, key sp.WorldKey, objectives []sp.Objective) error {
	return c.editWorld(ctx, key, func(w *sp.World) { w.Objectives = objectives })
}

// DeleteWorld removes a World with its Characters and World Personas, tombstoning shipped ones.
func (c *Catalog) DeleteWorld(ctx context.Context, key sp.WorldKey) error {
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		if used, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE world_key=?", key); err != nil {
			return false, err
		} else if used {
			return false, fmt.Errorf("%w: world %q has games", sp.ErrInUse, key)
		}
		vis, err := c.worldVisible(ctx, q, key)
		if err != nil {
			return false, err
		}
		if !vis {
			return false, fmt.Errorf("%w: world %q", sp.ErrNotFound, key)
		}
		var refs []string
		err = dbx.Each(ctx, q,
			"SELECT profile_image, headshot_image FROM characters WHERE world_key=? UNION ALL SELECT profile_image, headshot_image FROM personas WHERE world_key=?",
			[]any{key, key}, func(r *sql.Rows) error {
				var a, b string
				if err := r.Scan(&a, &b); err != nil {
					return err
				}
				refs = append(refs, a, b)
				return nil
			})
		if err != nil {
			return false, err
		}
		for _, stmt := range []string{
			"DELETE FROM worlds WHERE world_key=?",
			"DELETE FROM characters WHERE world_key=?",
			"DELETE FROM personas WHERE world_key=?",
		} {
			if _, err := q.ExecContext(ctx, stmt, key); err != nil {
				return false, err
			}
		}
		if _, shipped := c.worlds[key]; shipped {
			if err := addTomb(ctx, q, "world", "", string(key)); err != nil {
				return false, err
			}
		}
		for id := range c.chars[key] {
			if err := addTomb(ctx, q, "character", string(key), string(id)); err != nil {
				return false, err
			}
		}
		for pk, p := range c.personas {
			if p.WorldKey == key {
				if err := addTomb(ctx, q, "persona", "", string(pk)); err != nil {
					return false, err
				}
			}
		}
		return true, gcImages(ctx, q, refs)
	})
}
```

```go
// file: internal/adapters/storage/chronicle/catalog/cards.go
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const cardCols = "name,description,personality,scenario,secrets,example_dialogue,inventory,relationships,profile_image,headshot_image"

// cardRow is the private stored form of a Character or Persona card (world, id, then the card columns).
type cardRow struct {
	world, id, name, desc, pers, scen, sec, ex, inv, rels, prof, head string
}

func (r *cardRow) dests() []any {
	return []any{&r.world, &r.id, &r.name, &r.desc, &r.pers, &r.scen, &r.sec, &r.ex, &r.inv, &r.rels, &r.prof, &r.head}
}

func (r cardRow) args() []any {
	return []any{r.world, r.id, r.name, r.desc, r.pers, r.scen, r.sec, r.ex, r.inv, r.rels, r.prof, r.head}
}

func newCardRow(world, id string, cs sp.CardSheet) cardRow {
	return cardRow{world: world, id: id, name: cs.Name, desc: cs.Description, pers: cs.Personality,
		scen: cs.Scenario, sec: cs.Secrets, ex: cs.ExampleDialogue, inv: dbx.Enc(cs.Inventory),
		rels: dbx.Enc(cs.Relationships), prof: cs.ProfileImage, head: cs.HeadshotImage}
}

func (r cardRow) sheet() (sp.CardSheet, error) {
	cs := sp.CardSheet{Name: r.name, Description: r.desc, Personality: r.pers, Scenario: r.scen,
		Secrets: r.sec, ExampleDialogue: r.ex, ProfileImage: r.prof, HeadshotImage: r.head}
	if err := dbx.Dec(r.inv, &cs.Inventory); err != nil {
		return cs, err
	}
	return cs, dbx.Dec(r.rels, &cs.Relationships)
}

func (r cardRow) character() (sp.Character, error) {
	cs, err := r.sheet()
	return sp.Character{WorldKey: sp.WorldKey(r.world), ID: sp.CharacterID(r.id), CardSheet: cs}, err
}

func (r cardRow) persona() (sp.Persona, error) {
	cs, err := r.sheet()
	return sp.Persona{Key: sp.PersonaKey(r.id), WorldKey: sp.WorldKey(r.world), CardSheet: cs}, err
}

const (
	charSelect = "SELECT world_key,id," + cardCols + " FROM characters"
	persSelect = "SELECT world_key,persona_key," + cardCols + " FROM personas"
)

func storedChar(ctx context.Context, q dbx.Q, wk sp.WorldKey, id sp.CharacterID) (sp.Character, bool, error) {
	var r cardRow
	err := q.QueryRowContext(ctx, charSelect+" WHERE world_key=? AND id=?", wk, id).Scan(r.dests()...)
	if errors.Is(err, sql.ErrNoRows) {
		return sp.Character{}, false, nil
	}
	if err != nil {
		return sp.Character{}, false, err
	}
	ch, err := r.character()
	return ch, err == nil, err
}

func storedPersona(ctx context.Context, q dbx.Q, key sp.PersonaKey) (sp.Persona, bool, error) {
	var r cardRow
	err := q.QueryRowContext(ctx, persSelect+" WHERE persona_key=?", key).Scan(r.dests()...)
	if errors.Is(err, sql.ErrNoRows) {
		return sp.Persona{}, false, nil
	}
	if err != nil {
		return sp.Persona{}, false, err
	}
	p, err := r.persona()
	return p, err == nil, err
}

// CharactersQ lists the visible Characters of a World (caller has checked the World) by ID.
func (c *Catalog) CharactersQ(ctx context.Context, q dbx.Q, wk sp.WorldKey) ([]sp.Character, error) {
	tomb, err := tombSet(ctx, q, "character", string(wk))
	if err != nil {
		return nil, err
	}
	byID := map[sp.CharacterID]sp.Character{}
	for id, ch := range c.chars[wk] {
		if !tomb[string(id)] {
			byID[id] = dbx.Clone(ch)
		}
	}
	err = dbx.Each(ctx, q, charSelect+" WHERE world_key=?", []any{wk}, func(rows *sql.Rows) error {
		var r cardRow
		if err := rows.Scan(r.dests()...); err != nil {
			return err
		}
		ch, err := r.character()
		if err != nil {
			return err
		}
		byID[ch.ID] = ch
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]sp.Character, 0, len(byID))
	for _, ch := range byID {
		out = append(out, ch)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Characters lists the visible Characters of a visible World.
func (c *Catalog) Characters(ctx context.Context, wk sp.WorldKey) ([]sp.Character, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) ([]sp.Character, error) {
		vis, err := c.worldVisible(ctx, q, wk)
		if err != nil {
			return nil, wrapRead(sp.RecordWorld, err)
		}
		if !vis {
			return nil, &sp.ReadError{Record: sp.RecordWorld, Err: sp.ErrNotFound}
		}
		out, err := c.CharactersQ(ctx, q, wk)
		return out, wrapRead(sp.RecordCharacter, err)
	})
}

// Character returns one visible Character.
func (c *Catalog) Character(ctx context.Context, wk sp.WorldKey, id sp.CharacterID) (sp.Character, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) (sp.Character, error) {
		ch, ok, err := storedChar(ctx, q, wk, id)
		if err != nil {
			return sp.Character{}, wrapRead(sp.RecordCharacter, err)
		}
		if ok {
			return ch, nil
		}
		if sc, has := c.chars[wk][id]; has {
			t, err := tombed(ctx, q, "character", string(wk), string(id))
			if err != nil {
				return sp.Character{}, wrapRead(sp.RecordCharacter, err)
			}
			if !t {
				return dbx.Clone(sc), nil
			}
		}
		return sp.Character{}, &sp.ReadError{Record: sp.RecordCharacter, Err: sp.ErrNotFound}
	})
}

// SaveCharacter stores a user copy of a Character.
func (c *Catalog) SaveCharacter(ctx context.Context, ch sp.Character) error {
	if ch.WorldKey == "" || ch.ID == "" {
		return bad("character needs a world key and an id")
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		if err := c.requireWorld(ctx, q, ch.WorldKey); err != nil {
			return false, err
		}
		if t, err := tombed(ctx, q, "character", string(ch.WorldKey), string(ch.ID)); err != nil {
			return false, err
		} else if t {
			return false, fmt.Errorf("%w: character %q in world %q", sp.ErrKeyReserved, ch.ID, ch.WorldKey)
		}
		if err := checkImages(ctx, q, ch.CardSheet); err != nil {
			return false, err
		}
		old, had, err := storedChar(ctx, q, ch.WorldKey, ch.ID)
		if err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "INSERT OR REPLACE INTO characters(world_key,id,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			newCardRow(string(ch.WorldKey), string(ch.ID), ch.CardSheet).args()...)
		if err != nil {
			return false, err
		}
		if had {
			return true, gcImages(ctx, q, cardRefs(old.CardSheet))
		}
		return true, nil
	})
}

// DeleteCharacter removes a Character, tombstoning it if it is shipped.
func (c *Catalog) DeleteCharacter(ctx context.Context, wk sp.WorldKey, id sp.CharacterID) error {
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		old, had, err := storedChar(ctx, q, wk, id)
		if err != nil {
			return false, err
		}
		_, shipped := c.chars[wk][id]
		visible := had
		if !visible && shipped {
			t, err := tombed(ctx, q, "character", string(wk), string(id))
			if err != nil {
				return false, err
			}
			visible = !t
		}
		if !visible {
			return false, fmt.Errorf("%w: character %q in world %q", sp.ErrNotFound, id, wk)
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM characters WHERE world_key=? AND id=?", wk, id); err != nil {
			return false, err
		}
		if shipped {
			if err := addTomb(ctx, q, "character", string(wk), string(id)); err != nil {
				return false, err
			}
		}
		if had {
			return true, gcImages(ctx, q, cardRefs(old.CardSheet))
		}
		return true, nil
	})
}

// PersonaQ resolves a visible Persona inside an open transaction.
func (c *Catalog) PersonaQ(ctx context.Context, q dbx.Q, key sp.PersonaKey) (sp.Persona, error) {
	p, ok, err := storedPersona(ctx, q, key)
	if err != nil {
		return sp.Persona{}, &sp.ReadError{Record: sp.RecordPersona, Err: err}
	}
	if ok {
		return p, nil
	}
	if sp0, has := c.personas[key]; has {
		t, err := tombed(ctx, q, "persona", "", string(key))
		if err != nil {
			return sp.Persona{}, &sp.ReadError{Record: sp.RecordPersona, Err: err}
		}
		if !t {
			return dbx.Clone(sp0), nil
		}
	}
	return sp.Persona{}, &sp.ReadError{Record: sp.RecordPersona, Err: sp.ErrNotFound}
}

// Persona returns one visible Persona.
func (c *Catalog) Persona(ctx context.Context, key sp.PersonaKey) (sp.Persona, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) (sp.Persona, error) { return c.PersonaQ(ctx, q, key) })
}

// Personas lists visible Personas ordered by Key.
func (c *Catalog) Personas(ctx context.Context) ([]sp.Persona, error) {
	out, err := dbx.View(ctx, c.db, func(q dbx.Q) ([]sp.Persona, error) {
		tomb, err := tombSet(ctx, q, "persona", "")
		if err != nil {
			return nil, err
		}
		byKey := map[sp.PersonaKey]sp.Persona{}
		for k, p := range c.personas {
			if !tomb[string(k)] {
				byKey[k] = dbx.Clone(p)
			}
		}
		err = dbx.Each(ctx, q, persSelect, nil, func(rows *sql.Rows) error {
			var r cardRow
			if err := rows.Scan(r.dests()...); err != nil {
				return err
			}
			p, err := r.persona()
			if err != nil {
				return err
			}
			byKey[p.Key] = p
			return nil
		})
		if err != nil {
			return nil, err
		}
		list := make([]sp.Persona, 0, len(byKey))
		for _, p := range byKey {
			list = append(list, p)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
		return list, nil
	})
	return out, wrapRead(sp.RecordPersona, err)
}

// SavePersona stores a user copy of a Persona.
func (c *Catalog) SavePersona(ctx context.Context, p sp.Persona) error {
	if p.Key == "" {
		return bad("persona key is empty")
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		if p.WorldKey != "" {
			if err := c.requireWorld(ctx, q, p.WorldKey); err != nil {
				return false, err
			}
		}
		if t, err := tombed(ctx, q, "persona", "", string(p.Key)); err != nil {
			return false, err
		} else if t {
			return false, fmt.Errorf("%w: persona %q", sp.ErrKeyReserved, p.Key)
		}
		if err := checkImages(ctx, q, p.CardSheet); err != nil {
			return false, err
		}
		old, had, err := storedPersona(ctx, q, p.Key)
		if err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "INSERT OR REPLACE INTO personas(world_key,persona_key,"+cardCols+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			newCardRow(string(p.WorldKey), string(p.Key), p.CardSheet).args()...)
		if err != nil {
			return false, err
		}
		if had {
			return true, gcImages(ctx, q, cardRefs(old.CardSheet))
		}
		return true, nil
	})
}

// DeletePersona removes a Persona, tombstoning it if it is shipped.
func (c *Catalog) DeletePersona(ctx context.Context, key sp.PersonaKey) error {
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		if used, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE persona_key=?", key); err != nil {
			return false, err
		} else if used {
			return false, fmt.Errorf("%w: persona %q has games", sp.ErrInUse, key)
		}
		old, had, err := storedPersona(ctx, q, key)
		if err != nil {
			return false, err
		}
		_, shipped := c.personas[key]
		visible := had
		if !visible && shipped {
			t, err := tombed(ctx, q, "persona", "", string(key))
			if err != nil {
				return false, err
			}
			visible = !t
		}
		if !visible {
			return false, fmt.Errorf("%w: persona %q", sp.ErrNotFound, key)
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM personas WHERE persona_key=?", key); err != nil {
			return false, err
		}
		if shipped {
			if err := addTomb(ctx, q, "persona", "", string(key)); err != nil {
				return false, err
			}
		}
		if had {
			return true, gcImages(ctx, q, cardRefs(old.CardSheet))
		}
		return true, nil
	})
}
```

```go
// file: internal/adapters/storage/chronicle/catalog/images.go
package catalog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func uploaded(ref string) bool { return strings.HasPrefix(ref, sp.UploadedImagePrefix) }

// cardRefs returns the uploaded-image references of a card.
func cardRefs(cs sp.CardSheet) []string {
	var out []string
	for _, r := range []string{cs.ProfileImage, cs.HeadshotImage} {
		if uploaded(r) {
			out = append(out, r)
		}
	}
	return out
}

// checkImages requires every uploaded-image reference of the card to exist in storage.
func checkImages(ctx context.Context, q dbx.Q, cs sp.CardSheet) error {
	for _, ref := range cardRefs(cs) {
		ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM images WHERE hash=?", strings.TrimPrefix(ref, sp.UploadedImagePrefix))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: %s", sp.ErrUnknownImage, ref)
		}
	}
	return nil
}

// gcImages deletes, among the given references only, uploaded images that no stored card uses.
func gcImages(ctx context.Context, q dbx.Q, refs []string) error {
	seen := map[string]bool{}
	for _, ref := range refs {
		if !uploaded(ref) || seen[ref] {
			continue
		}
		seen[ref] = true
		used, err := dbx.Exists(ctx, q,
			"SELECT 1 FROM characters WHERE profile_image=? OR headshot_image=? UNION ALL SELECT 1 FROM personas WHERE profile_image=? OR headshot_image=? LIMIT 1",
			ref, ref, ref, ref)
		if err != nil {
			return err
		}
		if !used {
			if _, err := q.ExecContext(ctx, "DELETE FROM images WHERE hash=?", strings.TrimPrefix(ref, sp.UploadedImagePrefix)); err != nil {
				return err
			}
		}
	}
	return nil
}

func validHash(h string) bool {
	if len(h) != 64 {
		return false
	}
	for _, c := range h {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// PutImage stores an uploaded image; storing an existing hash is a no-op.
func (c *Catalog) PutImage(ctx context.Context, img sp.Image) error {
	if len(img.Data) == 0 {
		return bad("image data is empty")
	}
	switch img.MIMEType {
	case sp.ImagePNG, sp.ImageJPEG, sp.ImageWebP:
	default:
		return bad("unsupported image type %q", img.MIMEType)
	}
	if !validHash(img.Hash) {
		return bad("image hash must be 64 lowercase hex characters")
	}
	sum := sha256.Sum256(img.Data)
	if hex.EncodeToString(sum[:]) != img.Hash {
		return bad("image hash does not match its data")
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		res, err := q.ExecContext(ctx, "INSERT OR IGNORE INTO images(hash,mime_type,data) VALUES(?,?,?)", img.Hash, img.MIMEType, img.Data)
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		return n > 0, err
	})
}

// Image returns a stored image or ErrNotFound.
func (c *Catalog) Image(ctx context.Context, hash string) (sp.Image, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) (sp.Image, error) {
		img := sp.Image{Hash: hash}
		err := q.QueryRowContext(ctx, "SELECT mime_type,data FROM images WHERE hash=?", hash).Scan(&img.MIMEType, &img.Data)
		if errors.Is(err, sql.ErrNoRows) {
			return sp.Image{}, fmt.Errorf("%w: image %q", sp.ErrNotFound, hash)
		}
		return img, err
	})
}
```

```go
// file: internal/adapters/storage/chronicle/catalog/settings.go
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// ValidateSettings applies the S17 rules.
func ValidateSettings(s sp.Settings) error {
	if len(s.Connections) == 0 {
		return bad("at least one connection is required")
	}
	ids := map[sp.ConnectionID]bool{}
	names := map[string]bool{}
	for _, cn := range s.Connections {
		if cn.ID == "" || ids[cn.ID] {
			return bad("connection id %q is empty or duplicated", cn.ID)
		}
		ids[cn.ID] = true
		name := strings.TrimSpace(cn.Name)
		if name == "" {
			return bad("connection %q has an empty name", cn.ID)
		}
		key := strings.ToLower(name)
		if names[key] {
			return fmt.Errorf("%w: connection name %q", sp.ErrDuplicateName, name)
		}
		names[key] = true
	}
	if !ids[s.Slots.Narration] {
		return bad("narration slot names no connection")
	}
	if !ids[s.Slots.Quantifier] {
		return bad("quantifier slot names no connection")
	}
	if s.Slots.Impersonate != "" && !ids[s.Slots.Impersonate] {
		return bad("impersonate slot names no connection")
	}
	if s.Slots.Options != "" && !ids[s.Slots.Options] {
		return bad("options slot names no connection")
	}
	switch s.TextCheck.Mode {
	case "", sp.TextCheckOff, sp.TextCheckSpell, sp.TextCheckSpellGrammar:
	default:
		return bad("unknown text check mode %q", s.TextCheck.Mode)
	}
	return nil
}

func putSettings(ctx context.Context, q dbx.Q, s sp.Settings) error {
	_, err := q.ExecContext(ctx, `INSERT INTO settings(id,slot_narration,slot_quantifier,slot_impersonate,slot_options,text_check_mode,ignored_words,agents)
VALUES(1,?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET slot_narration=excluded.slot_narration, slot_quantifier=excluded.slot_quantifier,
 slot_impersonate=excluded.slot_impersonate, slot_options=excluded.slot_options, text_check_mode=excluded.text_check_mode,
 ignored_words=excluded.ignored_words, agents=excluded.agents`,
		s.Slots.Narration, s.Slots.Quantifier, s.Slots.Impersonate, s.Slots.Options, s.TextCheck.Mode,
		dbx.Enc(s.TextCheck.IgnoredWords), dbx.Enc(s.Agents))
	if err != nil {
		return err
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM connections"); err != nil {
		return err
	}
	for i, cn := range s.Connections {
		name := strings.TrimSpace(cn.Name)
		_, err := q.ExecContext(ctx, `INSERT INTO connections(id,position,name,name_key,provider,model,api_key,base_url,single_user_message,
max_context_tokens,max_history_tokens,max_output_tokens,call_timeout_secs,reasoning_effort,provider_order,pin_provider_order)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			cn.ID, i, name, strings.ToLower(name), cn.Provider, cn.Model, cn.APIKey, cn.BaseURL, dbx.Bool(cn.SingleUserMessage),
			cn.MaxContextTokens, cn.MaxHistoryTokens, cn.MaxOutputTokens, cn.CallTimeoutSecs, cn.ReasoningEffort,
			dbx.Enc(cn.ProviderOrder), dbx.Bool(cn.PinProviderOrder))
		if err != nil {
			return err
		}
	}
	if _, err := q.ExecContext(ctx, "DELETE FROM mode_defaults"); err != nil {
		return err
	}
	for mode, b := range s.ModeDefaults {
		if _, err := q.ExecContext(ctx, "INSERT INTO mode_defaults(mode,system_preset,quantifier_preset,impersonate_preset,options_preset) VALUES(?,?,?,?,?)",
			mode, b.System, b.Quantifier, b.Impersonate, b.Options); err != nil {
			return err
		}
	}
	return nil
}

// LoadSettings reads the singleton Settings; an absent row is ErrMissingSettings.
func LoadSettings(ctx context.Context, q dbx.Q) (sp.Settings, error) {
	fail := func(err error) (sp.Settings, error) {
		return sp.Settings{}, &sp.ReadError{Record: sp.RecordSettings, Err: err}
	}
	var s sp.Settings
	var mode, words, agents string
	err := q.QueryRowContext(ctx, "SELECT slot_narration,slot_quantifier,slot_impersonate,slot_options,text_check_mode,ignored_words,agents FROM settings WHERE id=1").
		Scan(&s.Slots.Narration, &s.Slots.Quantifier, &s.Slots.Impersonate, &s.Slots.Options, &mode, &words, &agents)
	if errors.Is(err, sql.ErrNoRows) {
		return fail(sp.ErrMissingSettings)
	}
	if err != nil {
		return fail(err)
	}
	s.TextCheck.Mode = sp.TextCheckMode(mode)
	if err := dbx.Dec(words, &s.TextCheck.IgnoredWords); err != nil {
		return fail(err)
	}
	if err := dbx.Dec(agents, &s.Agents); err != nil {
		return fail(err)
	}
	s.Connections = []sp.Connection{}
	err = dbx.Each(ctx, q, `SELECT id,name,provider,model,api_key,base_url,single_user_message,max_context_tokens,max_history_tokens,
max_output_tokens,call_timeout_secs,reasoning_effort,provider_order,pin_provider_order FROM connections ORDER BY position`, nil,
		func(r *sql.Rows) error {
			var cn sp.Connection
			var order string
			if err := r.Scan(&cn.ID, &cn.Name, &cn.Provider, &cn.Model, &cn.APIKey, &cn.BaseURL, &cn.SingleUserMessage,
				&cn.MaxContextTokens, &cn.MaxHistoryTokens, &cn.MaxOutputTokens, &cn.CallTimeoutSecs, &cn.ReasoningEffort,
				&order, &cn.PinProviderOrder); err != nil {
				return err
			}
			if err := dbx.Dec(order, &cn.ProviderOrder); err != nil {
				return err
			}
			s.Connections = append(s.Connections, cn)
			return nil
		})
	if err != nil {
		return fail(err)
	}
	s.ModeDefaults = map[sp.NarratorMode]sp.ModePresetBundle{}
	err = dbx.Each(ctx, q, "SELECT mode,system_preset,quantifier_preset,impersonate_preset,options_preset FROM mode_defaults", nil,
		func(r *sql.Rows) error {
			var m sp.NarratorMode
			var b sp.ModePresetBundle
			if err := r.Scan(&m, &b.System, &b.Quantifier, &b.Impersonate, &b.Options); err != nil {
				return err
			}
			s.ModeDefaults[m] = b
			return nil
		})
	if err != nil {
		return fail(err)
	}
	return s, nil
}

// Settings returns the app-wide Settings.
func (c *Catalog) Settings(ctx context.Context) (sp.Settings, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) (sp.Settings, error) { return LoadSettings(ctx, q) })
}

// SaveSettings validates and replaces the app-wide Settings.
func (c *Catalog) SaveSettings(ctx context.Context, s sp.Settings) error {
	if err := ValidateSettings(s); err != nil {
		return err
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) { return true, putSettings(ctx, q, s) })
}

// DeleteConnection removes a Connection, clearing optional slots that named it.
func (c *Catalog) DeleteConnection(ctx context.Context, id sp.ConnectionID) error {
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		s, err := LoadSettings(ctx, q)
		if err != nil {
			return false, err
		}
		found := false
		for _, cn := range s.Connections {
			if cn.ID == id {
				found = true
			}
		}
		if !found {
			return false, fmt.Errorf("%w: connection %q", sp.ErrNotFound, id)
		}
		if len(s.Connections) == 1 {
			return false, fmt.Errorf("%w: last connection", sp.ErrInUse)
		}
		if s.Slots.Narration == id || s.Slots.Quantifier == id {
			return false, fmt.Errorf("%w: connection %q is a required slot", sp.ErrInUse, id)
		}
		if _, err := q.ExecContext(ctx, "UPDATE settings SET slot_impersonate='' WHERE id=1 AND slot_impersonate=?", id); err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "UPDATE settings SET slot_options='' WHERE id=1 AND slot_options=?", id); err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "DELETE FROM connections WHERE id=?", id)
		return true, err
	})
}

var presetColumn = map[sp.PresetKind]string{
	sp.PresetSystem:      "system_preset",
	sp.PresetQuantifier:  "quantifier_preset",
	sp.PresetImpersonate: "impersonate_preset",
	sp.PresetOptions:     "options_preset",
}

func validMode(m sp.NarratorMode) bool {
	return m == sp.ModeNovel || m == sp.ModeInteractiveFiction
}

// SetModeDefault sets one preset slot of a Narrator Mode's defaults.
func (c *Catalog) SetModeDefault(ctx context.Context, mode sp.NarratorMode, presetID sp.PresetID) error {
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		has, err := dbx.Exists(ctx, q, "SELECT 1 FROM settings WHERE id=1")
		if err != nil {
			return false, err
		}
		if !has {
			return false, &sp.ReadError{Record: sp.RecordSettings, Err: sp.ErrMissingSettings}
		}
		if !validMode(mode) {
			return false, bad("unknown narrator mode %q", mode)
		}
		p, err := c.PresetQ(ctx, q, presetID)
		if err != nil {
			return false, err
		}
		allowed := false
		for _, m := range p.AllowedModes {
			if m == mode {
				allowed = true
			}
		}
		if !allowed {
			return false, fmt.Errorf("%w: preset %q, mode %q", sp.ErrPresetModeNotAllowed, presetID, mode)
		}
		col, ok := presetColumn[p.Kind]
		if !ok {
			return false, bad("preset %q has unknown kind %q", presetID, p.Kind)
		}
		if _, err := q.ExecContext(ctx, "INSERT INTO mode_defaults(mode) VALUES(?) ON CONFLICT(mode) DO NOTHING", mode); err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "UPDATE mode_defaults SET "+col+"=? WHERE mode=?", presetID, mode)
		return true, err
	})
}
```

```go
// file: internal/adapters/storage/chronicle/catalog/presets.go
package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const presetCols = "id,name,kind,role,instructions,writing_style,output_format,allowed_modes,option_count,response_length"

func scanPreset(sc dbx.Scanner) (sp.Preset, error) {
	var p sp.Preset
	var modes string
	var oc sql.NullInt64
	if err := sc.Scan(&p.ID, &p.Name, &p.Kind, &p.Role, &p.Instructions, &p.WritingStyle, &p.OutputFormat,
		&modes, &oc, &p.ResponseLength); err != nil {
		return p, err
	}
	if err := dbx.Dec(modes, &p.AllowedModes); err != nil {
		return p, err
	}
	if oc.Valid {
		v := int(oc.Int64)
		p.OptionCount = &v
	}
	return p, nil
}

// PresetQ resolves a visible preset (shipped built-in or stored custom) inside a transaction.
func (c *Catalog) PresetQ(ctx context.Context, q dbx.Q, id sp.PresetID) (sp.Preset, error) {
	if p, ok := c.presets[id]; ok {
		return dbx.Clone(p), nil
	}
	p, err := scanPreset(q.QueryRowContext(ctx, "SELECT "+presetCols+" FROM presets WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return sp.Preset{}, &sp.ReadError{Record: sp.RecordPreset, Err: sp.ErrNotFound}
	}
	if err != nil {
		return sp.Preset{}, &sp.ReadError{Record: sp.RecordPreset, Err: err}
	}
	return p, nil
}

// Preset returns one visible preset.
func (c *Catalog) Preset(ctx context.Context, id sp.PresetID) (sp.Preset, error) {
	return dbx.View(ctx, c.db, func(q dbx.Q) (sp.Preset, error) { return c.PresetQ(ctx, q, id) })
}

// Presets lists built-in and custom presets ordered by ID.
func (c *Catalog) Presets(ctx context.Context) ([]sp.Preset, error) {
	out, err := dbx.View(ctx, c.db, func(q dbx.Q) ([]sp.Preset, error) {
		list := make([]sp.Preset, 0, len(c.presets))
		for _, p := range c.presets {
			list = append(list, dbx.Clone(p))
		}
		err := dbx.Each(ctx, q, "SELECT "+presetCols+" FROM presets", nil, func(r *sql.Rows) error {
			p, err := scanPreset(r)
			if err != nil {
				return err
			}
			list = append(list, p)
			return nil
		})
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		return list, err
	})
	return out, wrapRead(sp.RecordPreset, err)
}

func validKind(k sp.PresetKind) bool {
	switch k {
	case sp.PresetSystem, sp.PresetQuantifier, sp.PresetImpersonate, sp.PresetOptions:
		return true
	}
	return false
}

// SavePreset stores a custom preset; built-ins are read-only (checked before input validation).
func (c *Catalog) SavePreset(ctx context.Context, p sp.Preset) error {
	if _, shipped := c.presets[p.ID]; shipped || p.IsDefault {
		return fmt.Errorf("%w: preset %q", sp.ErrReadOnly, p.ID)
	}
	if p.ID == "" {
		return bad("preset id is empty")
	}
	if !validKind(p.Kind) {
		return bad("unknown preset kind %q", p.Kind)
	}
	if len(p.AllowedModes) == 0 {
		return bad("preset needs at least one allowed mode")
	}
	for _, m := range p.AllowedModes {
		if !validMode(m) {
			return bad("unknown narrator mode %q", m)
		}
	}
	switch p.ResponseLength {
	case "", sp.LengthFlexible, sp.LengthShort, sp.LengthModerate, sp.LengthLong:
	default:
		return bad("unknown response length %q", p.ResponseLength)
	}
	var oc any
	if p.OptionCount != nil {
		oc = *p.OptionCount
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		_, err := q.ExecContext(ctx, "INSERT OR REPLACE INTO presets("+presetCols+") VALUES(?,?,?,?,?,?,?,?,?,?)",
			p.ID, p.Name, p.Kind, p.Role, p.Instructions, p.WritingStyle, p.OutputFormat, dbx.Enc(p.AllowedModes), oc, p.ResponseLength)
		return err == nil, err
	})
}

// DeletePreset removes a custom preset that nothing references.
func (c *Catalog) DeletePreset(ctx context.Context, id sp.PresetID) error {
	if _, shipped := c.presets[id]; shipped {
		return fmt.Errorf("%w: preset %q", sp.ErrReadOnly, id)
	}
	return c.db.Write(ctx, func(q dbx.Q) (bool, error) {
		has, err := dbx.Exists(ctx, q, "SELECT 1 FROM presets WHERE id=?", id)
		if err != nil {
			return false, err
		}
		if !has {
			return false, fmt.Errorf("%w: preset %q", sp.ErrNotFound, id)
		}
		inGame, err := dbx.Exists(ctx, q,
			"SELECT 1 FROM games WHERE preset_system=? OR preset_quantifier=? OR preset_impersonate=? OR preset_options=? LIMIT 1", id, id, id, id)
		if err != nil {
			return false, err
		}
		inMode, err := dbx.Exists(ctx, q,
			"SELECT 1 FROM mode_defaults WHERE system_preset=? OR quantifier_preset=? OR impersonate_preset=? OR options_preset=? LIMIT 1", id, id, id, id)
		if err != nil {
			return false, err
		}
		if inGame || inMode {
			return false, fmt.Errorf("%w: preset %q", sp.ErrInUse, id)
		}
		_, err = q.ExecContext(ctx, "DELETE FROM presets WHERE id=?", id)
		return err == nil, err
	})
}
```

```go
// file: internal/adapters/storage/chronicle/play/play.go
// Package play implements Games, the Story, GameTx and the active Game pointer.
package play

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/catalog"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Play serves Game lifecycle, Story reads and Update.
type Play struct {
	db  *dbx.DB
	cat *catalog.Catalog
}

// New builds a Play.
func New(db *dbx.DB, cat *catalog.Catalog) *Play { return &Play{db: db, cat: cat} }

func bad(format string, a ...any) error {
	return fmt.Errorf("%w: %s", sp.ErrInvalidInput, fmt.Sprintf(format, a...))
}

// Update runs fn inside one atomic transaction scoped to gameID.
func (p *Play) Update(ctx context.Context, gameID sp.GameID, fn func(sp.GameTx) error) error {
	return p.db.Write(ctx, func(q dbx.Q) (bool, error) {
		if _, err := LoadGame(ctx, q, gameID); err != nil {
			return false, err
		}
		t := &gtx{ctx: ctx, q: q, db: p.db, id: gameID}
		if err := fn(t); err != nil {
			return false, err
		}
		return t.mutated, nil
	})
}

func activeID(ctx context.Context, q dbx.Q) (sp.GameID, bool, error) {
	var id sp.GameID
	err := q.QueryRowContext(ctx, "SELECT game_id FROM active_game WHERE id=1").Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, &sp.ReadError{Record: sp.RecordGame, Err: err}
	}
	ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE id=?", id)
	if err != nil {
		return 0, false, &sp.ReadError{Record: sp.RecordGame, Err: err}
	}
	if !ok {
		return 0, false, &sp.ReadError{Record: sp.RecordGame, Err: sp.ErrNotFound} // dangling: never repaired
	}
	return id, true, nil
}

func setActive(ctx context.Context, q dbx.Q, id sp.GameID) error {
	_, err := q.ExecContext(ctx, "INSERT INTO active_game(id,game_id) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET game_id=excluded.game_id", id)
	return err
}

// ActiveGame returns the active Game ID, if any.
func (p *Play) ActiveGame(ctx context.Context) (sp.GameID, bool, error) {
	type res struct {
		id sp.GameID
		ok bool
	}
	r, err := dbx.View(ctx, p.db, func(q dbx.Q) (res, error) {
		id, ok, err := activeID(ctx, q)
		return res{id, ok}, err
	})
	return r.id, r.ok, err
}

// SetActiveGame points the active pointer at an existing Game.
func (p *Play) SetActiveGame(ctx context.Context, id sp.GameID) error {
	return p.db.Write(ctx, func(q dbx.Q) (bool, error) {
		ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE id=?", id)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, fmt.Errorf("%w: game %d", sp.ErrNotFound, id)
		}
		return true, setActive(ctx, q, id)
	})
}

// Game reads one Game.
func (p *Play) Game(ctx context.Context, id sp.GameID) (sp.Game, error) {
	return dbx.View(ctx, p.db, func(q dbx.Q) (sp.Game, error) { return LoadGame(ctx, q, id) })
}

// ListSavedGames pages all Games except the active one, newest update first.
func (p *Play) ListSavedGames(ctx context.Context, page, pageSize int) (sp.GamePage, error) {
	if pageSize <= 0 {
		pageSize = sp.DefaultGamesPageSize
	}
	if page < 1 {
		page = 1
	}
	return dbx.View(ctx, p.db, func(q dbx.Q) (sp.GamePage, error) {
		active, _, err := activeID(ctx, q)
		if err != nil {
			return sp.GamePage{}, err
		}
		var total int
		if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM games WHERE id <> ?", active).Scan(&total); err != nil {
			return sp.GamePage{}, &sp.ReadError{Record: sp.RecordGame, Err: err}
		}
		out := sp.GamePage{Items: []sp.Game{}, Total: total, Page: 1, PageSize: pageSize}
		if total == 0 {
			return out, nil
		}
		if last := (total + pageSize - 1) / pageSize; page > last {
			page = last
		}
		out.Page = page
		err = dbx.Each(ctx, q, "SELECT "+gameCols+" FROM games WHERE id <> ? ORDER BY updated_at DESC, id DESC LIMIT ? OFFSET ?",
			[]any{active, pageSize, (page - 1) * pageSize}, func(r *sql.Rows) error {
				g, err := scanGame(r)
				if err != nil {
					return err
				}
				out.Items = append(out.Items, g)
				return nil
			})
		if err != nil {
			return sp.GamePage{}, &sp.ReadError{Record: sp.RecordGame, Err: err}
		}
		return out, nil
	})
}

// ListAllGameIDs returns every stored Game ID ascending.
func (p *Play) ListAllGameIDs(ctx context.Context) ([]sp.GameID, error) {
	return dbx.View(ctx, p.db, func(q dbx.Q) ([]sp.GameID, error) {
		ids := []sp.GameID{}
		err := dbx.Each(ctx, q, "SELECT id FROM games ORDER BY id", nil, func(r *sql.Rows) error {
			var id sp.GameID
			if err := r.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
			return nil
		})
		return ids, err
	})
}

// start inserts a Game with its opening Message and empty dock and makes it active.
func (p *Play) start(ctx context.Context, q dbx.Q, g sp.Game, w sp.World, per sp.Persona) (sp.GameID, error) {
	dupErr := func() error { return fmt.Errorf("%w: game name %q", sp.ErrDuplicateName, g.Name) }
	if dup, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE name=?", g.Name); err != nil {
		return 0, err
	} else if dup {
		return 0, dupErr()
	}
	chars, err := p.cat.CharactersQ(ctx, q, g.WorldKey)
	if err != nil {
		return 0, err
	}
	visible := make(map[sp.CharacterID]bool, len(chars))
	for _, c := range chars {
		visible[c.ID] = true
	}
	now := p.db.Now()
	g.CreatedAt, g.UpdatedAt, g.Failure = now, now, nil
	res, err := q.ExecContext(ctx, `INSERT INTO games(world_key,persona_key,name,display_name,created_at,updated_at,narrator_mode,perspective,tense,
preset_system,preset_quantifier,preset_impersonate,preset_options,options_always_on,authors_note,failure_line,failure_raw)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,NULL,NULL)`,
		g.WorldKey, g.PersonaKey, g.Name, g.DisplayName, dbx.FormatTime(now), dbx.FormatTime(now),
		g.Settings.NarratorMode, g.Settings.Perspective, g.Settings.Tense,
		g.Settings.Presets.System, g.Settings.Presets.Quantifier, g.Settings.Presets.Impersonate, g.Settings.Presets.Options,
		dbx.Bool(g.Settings.OptionsAlwaysOn), g.Settings.AuthorsNote)
	if err != nil {
		if dbx.IsUnique(err, "games.name") {
			return 0, dupErr()
		}
		return 0, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	gid := sp.GameID(n)
	swipes, active := openingSwipes(w, per, visible)
	res, err = q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,?)",
		gid, sp.MessageOpeningNarration, dbx.FormatTime(now), active)
	if err != nil {
		return 0, err
	}
	mid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, sw := range swipes {
		if err := insertSwipe(ctx, q, sp.MessageID(mid), i, sw); err != nil {
			return 0, err
		}
	}
	if err := setDock(ctx, q, gid, sp.Dock{}); err != nil {
		return 0, err
	}
	if err := setActive(ctx, q, gid); err != nil {
		return 0, err
	}
	return gid, nil
}

// openingSwipes builds the opening Message's Swipes from the World's Scenarios (S23).
func openingSwipes(w sp.World, per sp.Persona, visible map[sp.CharacterID]bool) ([]sp.NewSwipe, int) {
	emptyState := func() sp.SwipeState {
		return sp.SwipeState{
			AddedRooms:        map[sp.RoomID]sp.AddedRoom{},
			CharactersPresent: []sp.CharacterID{},
			Encounters:        map[sp.CharacterID]sp.Encounter{},
			FiredTriggers:     []sp.TriggerKey{},
			LoadedEntries: sp.LoadedEntries{
				Characters: map[sp.CharacterID]sp.MessageID{},
				Lore:       map[sp.LoreKey]sp.MessageID{},
			},
		}
	}
	if len(w.Scenarios) == 0 {
		st := emptyState()
		st.CurrentRoomID = "start"
		if len(w.Objectives) > 0 {
			st.ObjectiveProgress = sp.ObjectiveProgress{CurrentKey: w.Objectives[0].Key}
		}
		return []sp.NewSwipe{{State: st}}, 0
	}
	user := strings.TrimSpace(per.Name)
	out := make([]sp.NewSwipe, 0, len(w.Scenarios))
	active := 0
	for i, sc := range w.Scenarios {
		st := emptyState()
		text := sc.Text
		if user != "" {
			text = strings.ReplaceAll(text, "{{user}}", user)
		}
		st.CurrentRoomID = sc.StartingRoomID
		if st.CurrentRoomID == "" {
			st.CurrentRoomID = "start"
		}
		for _, id := range sc.Characters {
			if !visible[id] {
				continue
			}
			if _, dup := st.Encounters[id]; dup {
				continue
			}
			st.CharactersPresent = append(st.CharactersPresent, id)
			st.Encounters[id] = sp.Encounter{TimesMet: 1, CurrentlyMeeting: true}
		}
		if sc.FiredTriggers != nil {
			st.FiredTriggers = append([]sp.TriggerKey{}, sc.FiredTriggers...)
		}
		key := sc.Objective
		if key == "" && len(w.Objectives) > 0 {
			key = w.Objectives[0].Key
		}
		st.ObjectiveProgress = sp.ObjectiveProgress{CurrentKey: key}
		out = append(out, sp.NewSwipe{Text: text, State: st})
		if w.DefaultScenarioID != "" && sc.ID == w.DefaultScenarioID {
			active = i
		}
	}
	return out, active
}

// CreateGame creates a Game with its opening Message in one transaction.
func (p *Play) CreateGame(ctx context.Context, g sp.NewGame) (sp.GameID, error) {
	if strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.DisplayName) == "" {
		return 0, bad("game name and display name must not be empty")
	}
	var id sp.GameID
	err := p.db.Write(ctx, func(q dbx.Q) (bool, error) {
		w, err := p.cat.WorldQ(ctx, q, g.WorldKey)
		if err != nil {
			return false, err
		}
		per, err := p.cat.PersonaQ(ctx, q, g.PersonaKey)
		if err != nil {
			return false, err
		}
		if per.WorldKey != "" && per.WorldKey != g.WorldKey {
			return false, fmt.Errorf("%w: persona %q, world %q", sp.ErrPersonaMismatch, g.PersonaKey, g.WorldKey)
		}
		game := sp.Game{WorldKey: g.WorldKey, PersonaKey: g.PersonaKey, Name: g.Name,
			DisplayName: strings.TrimSpace(g.DisplayName), Settings: g.Settings}
		id, err = p.start(ctx, q, game, w, per)
		return err == nil, err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ResetGame replaces a Game by a fresh one, moving its LLM messages to the replacement.
func (p *Play) ResetGame(ctx context.Context, id sp.GameID, newName string) (sp.GameID, error) {
	if strings.TrimSpace(newName) == "" {
		return 0, bad("new game name must not be empty")
	}
	var nid sp.GameID
	err := p.db.Write(ctx, func(q dbx.Q) (bool, error) {
		old, err := LoadGame(ctx, q, id)
		if err != nil {
			return false, err
		}
		w, err := p.cat.WorldQ(ctx, q, old.WorldKey)
		if err != nil {
			return false, err
		}
		per, err := p.cat.PersonaQ(ctx, q, old.PersonaKey)
		if err != nil {
			return false, err
		}
		if newName == old.Name {
			return false, fmt.Errorf("%w: game name %q", sp.ErrDuplicateName, newName)
		}
		g := sp.Game{WorldKey: old.WorldKey, PersonaKey: old.PersonaKey, Name: newName,
			DisplayName: old.DisplayName, Settings: old.Settings}
		nid, err = p.start(ctx, q, g, w, per)
		if err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "UPDATE llm_messages SET game_id=? WHERE game_id=?", nid, id); err != nil {
			return false, err
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM games WHERE id=?", id); err != nil {
			return false, err
		}
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return nid, nil
}

// DeleteGame deletes an inactive Game; a missing Game is a silent no-op.
func (p *Play) DeleteGame(ctx context.Context, id sp.GameID) error {
	return p.db.Write(ctx, func(q dbx.Q) (bool, error) {
		ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE id=?", id)
		if err != nil || !ok {
			return false, err
		}
		if isActive, err := dbx.Exists(ctx, q, "SELECT 1 FROM active_game WHERE id=1 AND game_id=?", id); err != nil {
			return false, err
		} else if isActive {
			return false, fmt.Errorf("%w: game %d", sp.ErrActiveGame, id)
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM llm_messages WHERE game_id=?", id); err != nil {
			return false, err
		}
		_, err = q.ExecContext(ctx, "DELETE FROM games WHERE id=?", id) // cascades the rest
		return err == nil, err
	})
}

func gameView[T any](ctx context.Context, p *Play, id sp.GameID, load func(dbx.Q) (T, error)) (T, error) {
	return dbx.View(ctx, p.db, func(q dbx.Q) (T, error) {
		if _, err := LoadGame(ctx, q, id); err != nil {
			var zero T
			return zero, err
		}
		return load(q)
	})
}

// Story reads the Game's Messages with all Swipes.
func (p *Play) Story(ctx context.Context, id sp.GameID) ([]sp.Message, error) {
	return gameView(ctx, p, id, func(q dbx.Q) ([]sp.Message, error) { return LoadStory(ctx, q, id) })
}

// Dock reads the Game's dock.
func (p *Play) Dock(ctx context.Context, id sp.GameID) (sp.Dock, error) {
	return gameView(ctx, p, id, func(q dbx.Q) (sp.Dock, error) { return LoadDock(ctx, q, id) })
}

// RewriteChats reads the Game's Rewrite chats.
func (p *Play) RewriteChats(ctx context.Context, id sp.GameID) (map[sp.MessageID]sp.RewriteChat, error) {
	return gameView(ctx, p, id, func(q dbx.Q) (map[sp.MessageID]sp.RewriteChat, error) { return LoadChats(ctx, q, id) })
}

// MemoryEntries reads the Memory entries of the active Swipes.
func (p *Play) MemoryEntries(ctx context.Context, id sp.GameID) ([]sp.MemoryEntry, error) {
	return gameView(ctx, p, id, func(q dbx.Q) ([]sp.MemoryEntry, error) { return LoadMemory(ctx, q, id, true) })
}

// CardChanges reads unowned Card changes and those owned by active Swipes.
func (p *Play) CardChanges(ctx context.Context, id sp.GameID) ([]sp.CardChange, error) {
	return gameView(ctx, p, id, func(q dbx.Q) ([]sp.CardChange, error) { return LoadCards(ctx, q, id, true) })
}

var _ = time.Time{}
```

```go
// file: internal/adapters/storage/chronicle/play/load.go
package play

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const gameCols = "id,world_key,persona_key,name,display_name,created_at,updated_at,narrator_mode,perspective,tense,preset_system,preset_quantifier,preset_impersonate,preset_options,options_always_on,authors_note,failure_line,failure_raw"

func scanGame(sc dbx.Scanner) (sp.Game, error) {
	var g sp.Game
	var created, updated string
	var fl, fr sql.NullString
	if err := sc.Scan(&g.ID, &g.WorldKey, &g.PersonaKey, &g.Name, &g.DisplayName, &created, &updated,
		&g.Settings.NarratorMode, &g.Settings.Perspective, &g.Settings.Tense,
		&g.Settings.Presets.System, &g.Settings.Presets.Quantifier, &g.Settings.Presets.Impersonate, &g.Settings.Presets.Options,
		&g.Settings.OptionsAlwaysOn, &g.Settings.AuthorsNote, &fl, &fr); err != nil {
		return g, err
	}
	var err error
	if g.CreatedAt, err = dbx.ParseTime(created); err != nil {
		return g, err
	}
	if g.UpdatedAt, err = dbx.ParseTime(updated); err != nil {
		return g, err
	}
	if fl.Valid {
		g.Failure = &sp.FailureLine{Line: fl.String, Raw: fr.String}
	}
	return g, nil
}

// LoadGame reads one Game; a missing or unreadable Game is *ReadError{RecordGame}.
func LoadGame(ctx context.Context, q dbx.Q, id sp.GameID) (sp.Game, error) {
	g, err := scanGame(q.QueryRowContext(ctx, "SELECT "+gameCols+" FROM games WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		err = sp.ErrNotFound
	}
	if err != nil {
		return sp.Game{}, &sp.ReadError{Record: sp.RecordGame, Err: err}
	}
	return g, nil
}

func insertSwipe(ctx context.Context, q dbx.Q, msgID sp.MessageID, idx int, sw sp.NewSwipe) error {
	var key, name, dir string
	has := false
	if sw.EventRecord != nil {
		has = true
		key, name, dir = string(sw.EventRecord.TriggerKey), sw.EventRecord.Name, sw.EventRecord.Direction
	}
	_, err := q.ExecContext(ctx, `INSERT INTO swipes(message_id,idx,text,has_event,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
VALUES(?,?,?,?,?,?,?,?,?,?)`,
		msgID, idx, sw.Text, dbx.Bool(has), key, name, dir, sw.GuideDirection, sw.ImpersonateDirection, dbx.Enc(sw.State))
	return err
}

func setDock(ctx context.Context, q dbx.Q, id sp.GameID, d sp.Dock) error {
	var fl, fr any
	if d.Failure != nil {
		fl, fr = d.Failure.Line, d.Failure.Raw
	}
	_, err := q.ExecContext(ctx, `INSERT INTO docks(game_id,offered,failure_line,failure_raw) VALUES(?,?,?,?)
ON CONFLICT(game_id) DO UPDATE SET offered=excluded.offered, failure_line=excluded.failure_line, failure_raw=excluded.failure_raw`,
		id, dbx.Enc(d.Offered), fl, fr)
	return err
}

// LoadStory reads all Messages oldest-first with Swipes, verifying every Story invariant.
func LoadStory(ctx context.Context, q dbx.Q, id sp.GameID) ([]sp.Message, error) {
	fail := func(err error) ([]sp.Message, error) {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	msgs := []sp.Message{}
	pos := map[sp.MessageID]int{}
	err := dbx.Each(ctx, q, "SELECT id,kind,timestamp,active_swipe_index FROM messages WHERE game_id=? ORDER BY id", []any{id},
		func(r *sql.Rows) error {
			m := sp.Message{GameID: id}
			var ts string
			if err := r.Scan(&m.ID, &m.Kind, &ts, &m.ActiveSwipeIndex); err != nil {
				return err
			}
			t, err := dbx.ParseTime(ts)
			if err != nil {
				return err
			}
			m.Timestamp = t
			pos[m.ID] = len(msgs)
			msgs = append(msgs, m)
			return nil
		})
	if err != nil {
		return fail(err)
	}
	err = dbx.Each(ctx, q, `SELECT s.message_id,s.idx,s.text,s.has_event,s.event_trigger_key,s.event_name,s.event_direction,
s.guide_direction,s.impersonate_direction,s.state FROM swipes s JOIN messages m ON m.id=s.message_id
WHERE m.game_id=? ORDER BY s.message_id, s.idx`, []any{id}, func(r *sql.Rows) error {
		var mid sp.MessageID
		var sw sp.Swipe
		var has bool
		var key, name, dir, state string
		if err := r.Scan(&mid, &sw.Index, &sw.Text, &has, &key, &name, &dir, &sw.GuideDirection, &sw.ImpersonateDirection, &state); err != nil {
			return err
		}
		i, ok := pos[mid]
		if !ok {
			return fmt.Errorf("swipe of unknown message %d", mid)
		}
		m := &msgs[i]
		if sw.Index != len(m.Swipes) {
			return fmt.Errorf("message %d: non-contiguous swipe index %d", mid, sw.Index)
		}
		if has {
			sw.EventRecord = &sp.EventRecord{TriggerKey: sp.TriggerKey(key), Name: name, Direction: dir}
		}
		if err := dbx.Dec(state, &sw.State); err != nil {
			return fmt.Errorf("message %d swipe %d: bad state: %w", mid, sw.Index, err)
		}
		m.Swipes = append(m.Swipes, sw)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	for _, m := range msgs {
		if len(m.Swipes) == 0 {
			return fail(fmt.Errorf("message %d has no swipes", m.ID))
		}
		if m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
			return fail(fmt.Errorf("message %d: active swipe %d out of range", m.ID, m.ActiveSwipeIndex))
		}
	}
	return msgs, nil
}

// LoadDock reads the Game's dock.
func LoadDock(ctx context.Context, q dbx.Q, id sp.GameID) (sp.Dock, error) {
	var offered string
	var fl, fr sql.NullString
	err := q.QueryRowContext(ctx, "SELECT offered,failure_line,failure_raw FROM docks WHERE game_id=?", id).Scan(&offered, &fl, &fr)
	if errors.Is(err, sql.ErrNoRows) {
		err = sp.ErrNotFound
	}
	var d sp.Dock
	if err == nil {
		err = dbx.Dec(offered, &d.Offered)
	}
	if err != nil {
		return sp.Dock{}, &sp.ReadError{Record: sp.RecordDock, Err: err}
	}
	if fl.Valid {
		d.Failure = &sp.FailureLine{Line: fl.String, Raw: fr.String}
	}
	return d, nil
}

// LoadChats reads all Rewrite chats of the Game keyed by Message.
func LoadChats(ctx context.Context, q dbx.Q, id sp.GameID) (map[sp.MessageID]sp.RewriteChat, error) {
	fail := func(err error) (map[sp.MessageID]sp.RewriteChat, error) {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	type loc struct {
		chat *sp.RewriteChat
		i    int
	}
	chats := map[sp.MessageID]*sp.RewriteChat{}
	reqs := map[sp.RequestID]loc{}
	err := dbx.Each(ctx, q, `SELECT r.message_id,r.id,r.text,r.shown_draft FROM rewrite_requests r JOIN messages m ON m.id=r.message_id
WHERE m.game_id=? ORDER BY r.message_id, r.seq`, []any{id}, func(rows *sql.Rows) error {
		var mid sp.MessageID
		rq := sp.RewriteRequest{Drafts: []sp.Draft{}}
		if err := rows.Scan(&mid, &rq.ID, &rq.Text, &rq.ShownDraft); err != nil {
			return err
		}
		c := chats[mid]
		if c == nil {
			c = &sp.RewriteChat{MessageID: mid}
			chats[mid] = c
		}
		c.Requests = append(c.Requests, rq)
		reqs[rq.ID] = loc{c, len(c.Requests) - 1}
		return nil
	})
	if err != nil {
		return fail(err)
	}
	err = dbx.Each(ctx, q, `SELECT d.request_id,d.id,d.text,d.used,d.created_at FROM rewrite_drafts d
JOIN rewrite_requests r ON r.id=d.request_id JOIN messages m ON m.id=r.message_id
WHERE m.game_id=? ORDER BY d.request_id, d.seq`, []any{id}, func(rows *sql.Rows) error {
		var rid sp.RequestID
		var d sp.Draft
		var ts string
		if err := rows.Scan(&rid, &d.ID, &d.Text, &d.Used, &ts); err != nil {
			return err
		}
		t, err := dbx.ParseTime(ts)
		if err != nil {
			return err
		}
		d.CreatedAt = t
		l, ok := reqs[rid]
		if !ok {
			return fmt.Errorf("draft of unknown request %d", rid)
		}
		l.chat.Requests[l.i].Drafts = append(l.chat.Requests[l.i].Drafts, d)
		return nil
	})
	if err != nil {
		return fail(err)
	}
	out := make(map[sp.MessageID]sp.RewriteChat, len(chats))
	for k, c := range chats {
		out[k] = *c
	}
	return out, nil
}

// LoadMemory reads Memory entries: of active Swipes only, or of every Swipe.
func LoadMemory(ctx context.Context, q dbx.Q, id sp.GameID, activeOnly bool) ([]sp.MemoryEntry, error) {
	query := `SELECT e.id,e.owning_message_id,e.owning_swipe_index,e.first_message_id,e.last_message_id,e.story_time,e.place,
e.took_part,e.others,e.what_happened,e.position FROM memory_entries e`
	if activeOnly {
		query += " JOIN messages m ON m.id=e.owning_message_id AND m.active_swipe_index=e.owning_swipe_index"
	}
	query += " WHERE e.game_id=? ORDER BY e.owning_message_id,e.owning_swipe_index,e.position,e.id"
	out := []sp.MemoryEntry{}
	err := dbx.Each(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var e sp.MemoryEntry
		var took, others string
		if err := r.Scan(&e.ID, &e.OwningMessageID, &e.OwningSwipeIndex, &e.FirstMessageID, &e.LastMessageID,
			&e.StoryTime, &e.Place, &took, &others, &e.WhatHappened, &e.Position); err != nil {
			return err
		}
		if err := dbx.Dec(took, &e.TookPart); err != nil {
			return err
		}
		if err := dbx.Dec(others, &e.Others); err != nil {
			return err
		}
		out = append(out, e)
		return nil
	})
	if err != nil {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	return out, nil
}

// LoadCards reads unowned Card changes plus owned ones (of active Swipes only, or of every Swipe).
func LoadCards(ctx context.Context, q dbx.Q, id sp.GameID, activeOnly bool) ([]sp.CardChange, error) {
	query := `SELECT id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,
partner_kind,partner_id,partner_name,replaced_text,new_text,created_at FROM card_changes c WHERE game_id=?`
	if activeOnly {
		query += " AND (owning_message_id IS NULL OR EXISTS (SELECT 1 FROM messages m WHERE m.id=c.owning_message_id AND m.active_swipe_index=c.owning_swipe_index))"
	}
	query += " ORDER BY created_at, id"
	out := []sp.CardChange{}
	err := dbx.Each(ctx, q, query, []any{id}, func(r *sql.Rows) error {
		var c sp.CardChange
		var om, oi sql.NullInt64
		var ts string
		if err := r.Scan(&c.ID, &c.GameID, &om, &oi, &c.Origin, &c.SourceMessageID, &c.TargetKind, &c.TargetID, &c.TargetName,
			&c.Field, &c.PartnerKind, &c.PartnerID, &c.PartnerName, &c.ReplacedText, &c.NewText, &ts); err != nil {
			return err
		}
		if om.Valid {
			m := sp.MessageID(om.Int64)
			i := int(oi.Int64)
			c.OwningMessageID, c.OwningSwipeIndex = &m, &i
		}
		t, err := dbx.ParseTime(ts)
		if err != nil {
			return err
		}
		c.CreatedAt = t
		out = append(out, c)
		return nil
	})
	if err != nil {
		return nil, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	return out, nil
}
```

```go
// file: internal/adapters/storage/chronicle/play/gametx.go
package play

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// gtx is the GameTx handed to Update callbacks. It only ever uses the write transaction q.
type gtx struct {
	ctx     context.Context
	q       dbx.Q
	db      *dbx.DB
	id      sp.GameID
	mutated bool
}

var _ sp.GameTx = (*gtx)(nil)

func isNarr(k sp.MessageKind) bool {
	return k == sp.MessageOpeningNarration || k == sp.MessageNarration || k == sp.MessageEventNarration
}

func validKind(k sp.MessageKind) bool {
	switch k {
	case sp.MessageOpeningNarration, sp.MessageTypedInput, sp.MessageImpersonateInput, sp.MessageNarration, sp.MessageEventNarration:
		return true
	}
	return false
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sp.ErrNotFound
	}
	return nil
}

func (t *gtx) Game() (sp.Game, error)      { return LoadGame(t.ctx, t.q, t.id) }
func (t *gtx) Story() ([]sp.Message, error) { return LoadStory(t.ctx, t.q, t.id) }
func (t *gtx) Dock() (sp.Dock, error)       { return LoadDock(t.ctx, t.q, t.id) }
func (t *gtx) RewriteChats() (map[sp.MessageID]sp.RewriteChat, error) {
	return LoadChats(t.ctx, t.q, t.id)
}
func (t *gtx) MemoryEntries() ([]sp.MemoryEntry, error) { return LoadMemory(t.ctx, t.q, t.id, true) }
func (t *gtx) CardChanges() ([]sp.CardChange, error)    { return LoadCards(t.ctx, t.q, t.id, true) }

// msg checks that msgID belongs to this Game and returns its kind and active Swipe index.
func (t *gtx) msg(id sp.MessageID) (sp.MessageKind, int, error) {
	var kind sp.MessageKind
	var active int
	err := t.q.QueryRowContext(t.ctx, "SELECT kind,active_swipe_index FROM messages WHERE id=? AND game_id=?", id, t.id).Scan(&kind, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, fmt.Errorf("%w: message %d", sp.ErrNotFound, id)
	}
	return kind, active, err
}

func (t *gtx) requireLast(id sp.MessageID) (sp.MessageKind, int, error) {
	kind, active, err := t.msg(id)
	if err != nil {
		return "", 0, err
	}
	var last sp.MessageID
	if err := t.q.QueryRowContext(t.ctx, "SELECT COALESCE(MAX(id),0) FROM messages WHERE game_id=?", t.id).Scan(&last); err != nil {
		return "", 0, err
	}
	if last != id {
		return "", 0, fmt.Errorf("%w: message %d", sp.ErrNotLastMessage, id)
	}
	return kind, active, nil
}

func (t *gtx) bump(now time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET updated_at=? WHERE id=?", dbx.FormatTime(now), t.id)
	return err
}

func (t *gtx) emptyDock() error { return setDock(t.ctx, t.q, t.id, sp.Dock{}) }

func (t *gtx) clearFailureAndBump(now time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET failure_line=NULL, failure_raw=NULL, updated_at=? WHERE id=?", dbx.FormatTime(now), t.id)
	return err
}

func (t *gtx) swipeCount(msgID sp.MessageID) (int, error) {
	var n int
	err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM swipes WHERE message_id=?", msgID).Scan(&n)
	return n, err
}

func (t *gtx) state(msgID sp.MessageID, idx int) (sp.SwipeState, error) {
	var raw string
	err := t.q.QueryRowContext(t.ctx, "SELECT state FROM swipes WHERE message_id=? AND idx=?", msgID, idx).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return sp.SwipeState{}, sp.ErrNotFound
	}
	if err != nil {
		return sp.SwipeState{}, err
	}
	var st sp.SwipeState
	if err := dbx.Dec(raw, &st); err != nil {
		return sp.SwipeState{}, &sp.ReadError{Record: sp.RecordStory, Err: err}
	}
	return st, nil
}

func insertMessage(ctx context.Context, q dbx.Q, gid sp.GameID, kind sp.MessageKind, ts time.Time, sw sp.NewSwipe) (sp.MessageID, error) {
	res, err := q.ExecContext(ctx, "INSERT INTO messages(game_id,kind,timestamp,active_swipe_index) VALUES(?,?,?,0)", gid, kind, dbx.FormatTime(ts))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := insertSwipe(ctx, q, sp.MessageID(n), 0, sw); err != nil {
		return 0, err
	}
	return sp.MessageID(n), nil
}

func (t *gtx) SaveText(entries ...sp.NewMessage) ([]sp.MessageID, error) {
	if len(entries) == 0 {
		return nil, bad("no messages to save")
	}
	for _, e := range entries {
		if !validKind(e.Kind) {
			return nil, bad("invalid message kind %q", e.Kind)
		}
	}
	t.mutated = true
	now := t.db.Now()
	ids := make([]sp.MessageID, 0, len(entries))
	empty := false
	for _, e := range entries {
		ts := now
		if !e.Timestamp.IsZero() {
			ts = e.Timestamp.UTC()
		}
		id, err := insertMessage(t.ctx, t.q, t.id, e.Kind, ts, e.Swipe)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
		if isNarr(e.Kind) {
			empty = true
		}
	}
	if empty {
		if err := t.emptyDock(); err != nil {
			return nil, err
		}
	}
	if err := t.bump(now); err != nil {
		return nil, err
	}
	return ids, nil
}

func (t *gtx) AddSwipe(msgID sp.MessageID, swipe sp.NewSwipe) (int, error) {
	kind, _, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	n, err := t.swipeCount(msgID)
	if err != nil {
		return 0, err
	}
	t.mutated = true
	if err := insertSwipe(t.ctx, t.q, msgID, n, swipe); err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=?", n, msgID); err != nil {
		return 0, err
	}
	if isNarr(kind) {
		if err := t.emptyDock(); err != nil {
			return 0, err
		}
	}
	return n, t.bump(t.db.Now())
}

func (t *gtx) AddEvent(msg sp.NewMessage) (sp.MessageID, error) {
	if msg.Kind == "" {
		msg.Kind = sp.MessageEventNarration
	}
	if msg.Kind != sp.MessageEventNarration {
		return 0, bad("AddEvent needs an event narration, got %q", msg.Kind)
	}
	t.mutated = true
	now := t.db.Now()
	ts := now
	if !msg.Timestamp.IsZero() {
		ts = msg.Timestamp.UTC()
	}
	id, err := insertMessage(t.ctx, t.q, t.id, msg.Kind, ts, msg.Swipe)
	if err != nil {
		return 0, err
	}
	if err := t.emptyDock(); err != nil {
		return 0, err
	}
	return id, t.bump(now)
}

func (t *gtx) SaveReading(msgID sp.MessageID, state sp.SwipeState) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	t.mutated = true
	if err := affected(t.q.ExecContext(t.ctx, "UPDATE swipes SET state=? WHERE message_id=? AND idx=?", dbx.Enc(state), msgID, active)); err != nil {
		return err
	}
	return t.bump(t.db.Now())
}

func (t *gtx) EditMessage(msgID sp.MessageID, text string) error {
	_, active, err := t.msg(msgID)
	if err != nil {
		return err
	}
	t.mutated = true
	if err := affected(t.q.ExecContext(t.ctx, "UPDATE swipes SET text=? WHERE message_id=? AND idx=?", text, msgID, active)); err != nil {
		return err
	}
	return t.bump(t.db.Now())
}

func (t *gtx) SetRoom(msgID sp.MessageID, roomID sp.RoomID, addedRoom *sp.AddedRoom) error {
	_, active, err := t.requireLast(msgID)
	if err != nil {
		return err
	}
	if addedRoom != nil && addedRoom.ID != "" && addedRoom.ID != roomID {
		return bad("added room id %q does not match room %q", addedRoom.ID, roomID)
	}
	st, err := t.state(msgID, active)
	if err != nil {
		return err
	}
	st.CurrentRoomID = roomID
	st.PlayerChosenRoom = true
	if addedRoom != nil {
		ar := *addedRoom
		ar.ID = roomID
		if st.AddedRooms == nil {
			st.AddedRooms = map[sp.RoomID]sp.AddedRoom{}
		}
		st.AddedRooms[roomID] = ar
	}
	t.mutated = true
	if err := affected(t.q.ExecContext(t.ctx, "UPDATE swipes SET state=? WHERE message_id=? AND idx=?", dbx.Enc(st), msgID, active)); err != nil {
		return err
	}
	return t.bump(t.db.Now())
}

func (t *gtx) SwitchSwipe(msgID sp.MessageID, swipeIndex int) error {
	if _, _, err := t.requireLast(msgID); err != nil {
		return err
	}
	n, err := t.swipeCount(msgID)
	if err != nil {
		return err
	}
	if swipeIndex < 0 || swipeIndex >= n {
		return bad("swipe index %d out of range 0..%d", swipeIndex, n-1)
	}
	t.mutated = true
	if _, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=?", swipeIndex, msgID); err != nil {
		return err
	}
	if err := t.emptyDock(); err != nil {
		return err
	}
	return t.clearFailureAndBump(t.db.Now())
}

func (t *gtx) DeleteLast() error {
	var n int
	var last sp.MessageID
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*), COALESCE(MAX(id),0) FROM messages WHERE game_id=?", t.id).Scan(&n, &last); err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: game has no messages", sp.ErrNotFound)
	}
	if n == 1 {
		return sp.ErrCannotDeleteOpening
	}
	t.mutated = true
	if _, err := t.q.ExecContext(t.ctx, "DELETE FROM messages WHERE id=?", last); err != nil { // cascades swipes, chat, owned memory/cards
		return err
	}
	if err := t.emptyDock(); err != nil {
		return err
	}
	return t.clearFailureAndBump(t.db.Now())
}

func (t *gtx) SetFailure(line *sp.FailureLine) error {
	var fl, fr any
	if line != nil {
		fl, fr = line.Line, line.Raw
	}
	t.mutated = true
	_, err := t.q.ExecContext(t.ctx, "UPDATE games SET failure_line=?, failure_raw=? WHERE id=?", fl, fr, t.id)
	return err
}

func (t *gtx) SetDock(dock sp.Dock) error {
	t.mutated = true
	return setDock(t.ctx, t.q, t.id, dock)
}

func (t *gtx) UpdateGameSettings(displayName string, s sp.GameSettings) error {
	name := strings.TrimSpace(displayName)
	if name == "" {
		return bad("display name must not be empty")
	}
	t.mutated = true
	_, err := t.q.ExecContext(t.ctx, `UPDATE games SET display_name=?, narrator_mode=?, perspective=?, tense=?, preset_system=?, preset_quantifier=?,
preset_impersonate=?, preset_options=?, options_always_on=?, authors_note=?, updated_at=? WHERE id=?`,
		name, s.NarratorMode, s.Perspective, s.Tense, s.Presets.System, s.Presets.Quantifier, s.Presets.Impersonate, s.Presets.Options,
		dbx.Bool(s.OptionsAlwaysOn), s.AuthorsNote, dbx.FormatTime(t.db.Now()), t.id)
	return err
}
```

```go
// file: internal/adapters/storage/chronicle/play/rewrite.go
package play

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func (t *gtx) AddChatRequest(msgID sp.MessageID, text string) (sp.RequestID, error) {
	if _, _, err := t.msg(msgID); err != nil {
		return 0, err
	}
	t.mutated = true
	if _, err := t.q.ExecContext(t.ctx, "INSERT OR IGNORE INTO rewrite_chats(message_id) VALUES(?)", msgID); err != nil {
		return 0, err
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO rewrite_requests(message_id,seq,text,shown_draft)
VALUES(?, (SELECT COALESCE(MAX(seq),-1)+1 FROM rewrite_requests WHERE message_id=?), ?, -1)`, msgID, msgID, text)
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	return sp.RequestID(n), err
}

func (t *gtx) requestOf(msgID sp.MessageID, reqID sp.RequestID) error {
	ok, err := dbx.Exists(t.ctx, t.q, "SELECT 1 FROM rewrite_requests WHERE id=? AND message_id=?", reqID, msgID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: request %d", sp.ErrNotFound, reqID)
	}
	return nil
}

func (t *gtx) StoreDraft(msgID sp.MessageID, reqID sp.RequestID, text string) (sp.DraftID, error) {
	if _, _, err := t.msg(msgID); err != nil {
		return 0, err
	}
	if err := t.requestOf(msgID, reqID); err != nil {
		return 0, err
	}
	var n int
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM rewrite_drafts WHERE request_id=?", reqID).Scan(&n); err != nil {
		return 0, err
	}
	t.mutated = true
	res, err := t.q.ExecContext(t.ctx, "INSERT INTO rewrite_drafts(request_id,seq,text,used,created_at) VALUES(?,?,?,0,?)",
		reqID, n, text, dbx.FormatTime(t.db.Now()))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = t.q.ExecContext(t.ctx, "UPDATE rewrite_requests SET shown_draft=? WHERE id=?", n, reqID)
	return sp.DraftID(id), err
}

func (t *gtx) ShowDraft(msgID sp.MessageID, reqID sp.RequestID, draftIndex int) error {
	if _, _, err := t.msg(msgID); err != nil {
		return err
	}
	var seq, maxSeq int
	err := t.q.QueryRowContext(t.ctx,
		"SELECT r.seq, (SELECT MAX(seq) FROM rewrite_requests WHERE message_id=?) FROM rewrite_requests r WHERE r.id=? AND r.message_id=?",
		msgID, reqID, msgID).Scan(&seq, &maxSeq)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: request %d", sp.ErrNotFound, reqID)
	}
	if err != nil {
		return err
	}
	if seq != maxSeq {
		return bad("request %d is not the last request", reqID)
	}
	var n int
	if err := t.q.QueryRowContext(t.ctx, "SELECT COUNT(*) FROM rewrite_drafts WHERE request_id=?", reqID).Scan(&n); err != nil {
		return err
	}
	if draftIndex < 0 || draftIndex >= n {
		return fmt.Errorf("%w: %d of %d", sp.ErrInvalidDraftIndex, draftIndex, n)
	}
	t.mutated = true
	_, err = t.q.ExecContext(t.ctx, "UPDATE rewrite_requests SET shown_draft=? WHERE id=?", draftIndex, reqID)
	return err
}

func (t *gtx) UseDraft(msgID sp.MessageID, draftID sp.DraftID) (int, error) {
	kind, prior, err := t.requireLast(msgID)
	if err != nil {
		return 0, err
	}
	var text string
	var used bool
	err = t.q.QueryRowContext(t.ctx,
		"SELECT d.text, d.used FROM rewrite_drafts d JOIN rewrite_requests r ON r.id=d.request_id WHERE d.id=? AND r.message_id=?",
		draftID, msgID).Scan(&text, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("%w: draft %d", sp.ErrNotFound, draftID)
	}
	if err != nil {
		return 0, err
	}
	if used {
		return 0, fmt.Errorf("%w: draft %d", sp.ErrDraftUsed, draftID)
	}
	now := t.db.Now()
	n, err := t.swipeCount(msgID)
	if err != nil {
		return 0, err
	}
	t.mutated = true
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO swipes(message_id,idx,text,has_event,event_trigger_key,event_name,event_direction,guide_direction,impersonate_direction,state)
SELECT message_id, ?, ?, has_event, event_trigger_key, event_name, event_direction, guide_direction, impersonate_direction, state
FROM swipes WHERE message_id=? AND idx=?`, n, text, msgID, prior)
	if err != nil {
		return 0, err
	}
	if c, err := res.RowsAffected(); err != nil || c != 1 {
		return 0, &sp.ReadError{Record: sp.RecordStory, Err: fmt.Errorf("message %d: active swipe %d missing", msgID, prior)}
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE rewrite_drafts SET used=1 WHERE id=?", draftID); err != nil {
		return 0, err
	}
	// Copy Memory entries that do not cover msgID. Message IDs ascend with story order, so
	// first<=msgID<=last (both endpoints present in this Game) is the "covers" test; an entry with a
	// missing endpoint is copied.
	if _, err := t.q.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
SELECT game_id, owning_message_id, ?, first_message_id, last_message_id, story_time, place, took_part, others, what_happened, position
FROM memory_entries e WHERE owning_message_id=? AND owning_swipe_index=?
AND NOT (EXISTS (SELECT 1 FROM messages WHERE id=e.first_message_id AND game_id=e.game_id)
     AND EXISTS (SELECT 1 FROM messages WHERE id=e.last_message_id AND game_id=e.game_id)
     AND e.first_message_id <= ? AND e.last_message_id >= ?)
ORDER BY e.id`, n, msgID, prior, msgID, msgID); err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
SELECT game_id, owning_message_id, ?, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at
FROM card_changes WHERE owning_message_id=? AND owning_swipe_index=? AND source_message_id<>? ORDER BY id`, n, msgID, prior, msgID); err != nil {
		return 0, err
	}
	if _, err := t.q.ExecContext(t.ctx, "UPDATE messages SET active_swipe_index=? WHERE id=?", n, msgID); err != nil {
		return 0, err
	}
	if isNarr(kind) {
		if err := t.emptyDock(); err != nil {
			return 0, err
		}
	}
	return n, t.bump(now)
}

func (t *gtx) swipeExists(msgID sp.MessageID, idx int) error {
	ok, err := dbx.Exists(t.ctx, t.q,
		"SELECT 1 FROM swipes s JOIN messages m ON m.id=s.message_id WHERE s.message_id=? AND s.idx=? AND m.game_id=?", msgID, idx, t.id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: message %d swipe %d", sp.ErrNotFound, msgID, idx)
	}
	return nil
}

func (t *gtx) SaveMemoryEntries(msgID sp.MessageID, swipeIndex int, entries []sp.NewMemoryEntry) ([]sp.MemoryEntryID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}
	t.mutated = true
	ids := make([]sp.MemoryEntryID, 0, len(entries))
	for _, e := range entries {
		res, err := t.q.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id,owning_message_id,owning_swipe_index,first_message_id,last_message_id,story_time,place,took_part,others,what_happened,position)
VALUES(?,?,?,?,?,?,?,?,?,?,?)`, t.id, msgID, swipeIndex, e.FirstMessageID, e.LastMessageID, e.StoryTime, e.Place,
			dbx.Enc(e.TookPart), dbx.Enc(e.Others), e.WhatHappened, e.Position)
		if err != nil {
			return nil, err
		}
		n, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, sp.MemoryEntryID(n))
	}
	return ids, nil
}

func insertCard(t *gtx, owner *sp.MessageID, swipe int, c sp.NewCardChange, origin sp.CardChangeOrigin, now time.Time) (sp.CardChangeID, error) {
	var om, oi any
	if owner != nil {
		om, oi = int64(*owner), swipe
	}
	if c.Origin != "" {
		origin = c.Origin
	}
	res, err := t.q.ExecContext(t.ctx, `INSERT INTO card_changes(game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,created_at)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.id, om, oi, origin, c.SourceMessageID, c.TargetKind, c.TargetID, c.TargetName, c.Field,
		c.PartnerKind, c.PartnerID, c.PartnerName, c.ReplacedText, c.NewText, dbx.FormatTime(now))
	if err != nil {
		return 0, err
	}
	n, err := res.LastInsertId()
	return sp.CardChangeID(n), err
}

func (t *gtx) SaveCardChanges(msgID sp.MessageID, swipeIndex int, changes []sp.NewCardChange) ([]sp.CardChangeID, error) {
	if err := t.swipeExists(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		return nil, nil
	}
	t.mutated = true
	now := t.db.Now()
	ids := make([]sp.CardChangeID, 0, len(changes))
	for _, c := range changes {
		id, err := insertCard(t, &msgID, swipeIndex, c, sp.OriginMemoryWriter, now)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (t *gtx) SaveManualCardChange(change sp.NewCardChange) (sp.CardChangeID, error) {
	t.mutated = true
	return insertCard(t, nil, 0, change, sp.OriginPlayer, t.db.Now())
}
```

```go
// file: internal/adapters/storage/chronicle/ledger/ledger.go
// Package ledger implements LLM message records, Role health, pruning and Game export.
package ledger

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/catalog"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Ledger serves model-call records and ExportGame.
type Ledger struct {
	db  *dbx.DB
	cat *catalog.Catalog
}

// New builds a Ledger.
func New(db *dbx.DB, cat *catalog.Catalog) *Ledger { return &Ledger{db: db, cat: cat} }

const llmCols = "id,game_id,role,kind,connection_name,provider,model,called_at,raw_request,raw_response,parsed_text,error_text,unprompted_entries"

func scanLLM(sc dbx.Scanner) (sp.LLMMessage, error) {
	var m sp.LLMMessage
	var gid sql.NullInt64
	var at string
	var unp sql.NullString
	if err := sc.Scan(&m.ID, &gid, &m.Role, &m.Kind, &m.ConnectionName, &m.Provider, &m.Model, &at,
		&m.RawRequest, &m.RawResponse, &m.ParsedText, &m.Error, &unp); err != nil {
		return m, err
	}
	t, err := dbx.ParseTime(at)
	if err != nil {
		return m, err
	}
	m.At = t
	if gid.Valid {
		g := sp.GameID(gid.Int64)
		m.GameID = &g
	}
	if unp.Valid {
		if err := dbx.Dec(unp.String, &m.UnpromptedEntries); err != nil {
			return m, err
		}
	}
	return m, nil
}

// LoadCalls reads LLM rows with an optional WHERE clause and a full ORDER/LIMIT suffix.
func LoadCalls(ctx context.Context, q dbx.Q, where string, args []any, suffix string) ([]sp.LLMMessage, error) {
	out := []sp.LLMMessage{}
	err := dbx.Each(ctx, q, "SELECT "+llmCols+" FROM llm_messages "+where+" "+suffix, args, func(r *sql.Rows) error {
		m, err := scanLLM(r)
		if err != nil {
			return err
		}
		out = append(out, m)
		return nil
	})
	return out, err
}

func validRole(r sp.Role) bool {
	switch r {
	case sp.RoleNarrator, sp.RoleQuantifier, sp.RoleOptions, sp.RoleTrigger, sp.RoleStoryMemory:
		return true
	}
	return false
}

func validCallKind(k sp.CallKind) bool {
	switch k {
	case sp.CallNarration, sp.CallImpersonate, sp.CallEvent, sp.CallQuantifier, sp.CallOptions, sp.CallStoryMemory, sp.CallRewrite:
		return true
	}
	return false
}

func blob(b []byte) any {
	if b == nil {
		return nil
	}
	return b
}

// RecordCall stores one model call; it never touches Game.Failure.
func (l *Ledger) RecordCall(ctx context.Context, msg sp.LLMMessage) (int64, error) {
	if !validRole(msg.Role) || !validCallKind(msg.Kind) {
		return 0, fmt.Errorf("%w: role %q kind %q", sp.ErrInvalidInput, msg.Role, msg.Kind)
	}
	var id int64
	err := l.db.Write(ctx, func(q dbx.Q) (bool, error) {
		var gid any
		if msg.GameID != nil {
			ok, err := dbx.Exists(ctx, q, "SELECT 1 FROM games WHERE id=?", *msg.GameID)
			if err != nil {
				return false, err
			}
			if !ok {
				return false, fmt.Errorf("%w: game %d", sp.ErrNotFound, *msg.GameID)
			}
			gid = int64(*msg.GameID)
		}
		at := msg.At.UTC()
		if msg.At.IsZero() {
			at = l.db.Now()
		}
		var unp any
		if msg.UnpromptedEntries != nil {
			unp = dbx.Enc(msg.UnpromptedEntries)
		}
		res, err := q.ExecContext(ctx, "INSERT INTO llm_messages("+llmCols[len("id,"):]+") VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			gid, msg.Role, msg.Kind, msg.ConnectionName, msg.Provider, msg.Model, dbx.FormatTime(at),
			blob(msg.RawRequest), blob(msg.RawResponse), msg.ParsedText, msg.Error, unp)
		if err != nil {
			return false, err
		}
		id, err = res.LastInsertId()
		return err == nil, err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ListLLMMessages returns rows newest first, optionally for one Game.
func (l *Ledger) ListLLMMessages(ctx context.Context, gameFilter *sp.GameID, limit int) ([]sp.LLMMessage, error) {
	if limit <= 0 {
		limit = sp.DefaultLLMMessagesLimit
	}
	return dbx.View(ctx, l.db, func(q dbx.Q) ([]sp.LLMMessage, error) {
		if gameFilter == nil {
			return LoadCalls(ctx, q, "", nil, "ORDER BY id DESC LIMIT ?")
		}
		return LoadCalls(ctx, q, "WHERE game_id=?", nil, "ORDER BY id DESC LIMIT ?")
	}), nil
}
```

Wait: that last function has a bug (wrong return shape, missing args). Corrected replacement for `ListLLMMessages` (this supersedes the one above; the rest of `ledger.go` continues below it):

```go
// file: internal/adapters/storage/chronicle/ledger/ledger.go (ListLLMMessages, corrected)
func (l *Ledger) ListLLMMessages(ctx context.Context, gameFilter *sp.GameID, limit int) ([]sp.LLMMessage, error) {
	if limit <= 0 {
		limit = sp.DefaultLLMMessagesLimit
	}
	return dbx.View(ctx, l.db, func(q dbx.Q) ([]sp.LLMMessage, error) {
		if gameFilter == nil {
			return LoadCalls(ctx, q, "", []any{limit}, "ORDER BY id DESC LIMIT ?")
		}
		return LoadCalls(ctx, q, "WHERE game_id=?", []any{*gameFilter, limit}, "ORDER BY id DESC LIMIT ?")
	})
}

// ListAllLLMMessages returns every row ascending by ID.
func (l *Ledger) ListAllLLMMessages(ctx context.Context) ([]sp.LLMMessage, error) {
	return dbx.View(ctx, l.db, func(q dbx.Q) ([]sp.LLMMessage, error) {
		return LoadCalls(ctx, q, "", nil, "ORDER BY id ASC")
	})
}

// NewestPerRole returns the newest row of each Role that has any row, across all Games.
func (l *Ledger) NewestPerRole(ctx context.Context) (map[sp.Role]sp.LLMMessage, error) {
	return dbx.View(ctx, l.db, func(q dbx.Q) (map[sp.Role]sp.LLMMessage, error) {
		rows, err := LoadCalls(ctx, q, "WHERE id IN (SELECT MAX(id) FROM llm_messages GROUP BY role)", nil, "ORDER BY id")
		out := make(map[sp.Role]sp.LLMMessage, len(rows))
		for _, m := range rows {
			out[m.Role] = m
		}
		return out, err
	})
}

// PruneLLMMessages keeps the newest keepPerGame rows per Game (and per NULL group), but never the
// single newest row of any Role.
func (l *Ledger) PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error) {
	if keepPerGame < 0 {
		return 0, fmt.Errorf("%w: keepPerGame %d", sp.ErrInvalidInput, keepPerGame)
	}
	var deleted int
	err := l.db.Write(ctx, func(q dbx.Q) (bool, error) {
		res, err := q.ExecContext(ctx, `DELETE FROM llm_messages
WHERE id NOT IN (SELECT MAX(id) FROM llm_messages GROUP BY role)
  AND id IN (SELECT id FROM (SELECT id, ROW_NUMBER() OVER (PARTITION BY game_id ORDER BY id DESC) AS rn FROM llm_messages) WHERE rn > ?)`, keepPerGame)
		if err != nil {
			return false, err
		}
		n, err := res.RowsAffected()
		deleted = int(n)
		return n > 0, err
	})
	if err != nil {
		return 0, err
	}
	return deleted, nil
}
```

In the file as submitted, delete the first (broken) `ListLLMMessages` and keep the corrected one.

```go
// file: internal/adapters/storage/chronicle/ledger/export.go
package ledger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/catalog"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/dbx"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chronicle/play"
	sp "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func copyOf[T any](s []T) []T { return append([]T{}, s...) }

type swKey struct {
	m sp.MessageID
	i int
}

// ExportGame builds a consistent read-only GameExport inside one read snapshot.
func (l *Ledger) ExportGame(ctx context.Context, id sp.GameID) (sp.GameExport, error) {
	return dbx.View(ctx, l.db, func(q dbx.Q) (sp.GameExport, error) {
		var zero sp.GameExport
		g, err := play.LoadGame(ctx, q, id)
		if err != nil {
			return zero, err
		}
		w, err := l.cat.WorldQ(ctx, q, g.WorldKey)
		if err != nil {
			return zero, err
		}
		per, err := l.cat.PersonaQ(ctx, q, g.PersonaKey)
		if err != nil {
			return zero, err
		}
		chars, err := l.cat.CharactersQ(ctx, q, g.WorldKey)
		if err != nil {
			return zero, &sp.ReadError{Record: sp.RecordCharacter, Err: err}
		}
		set, err := catalog.LoadSettings(ctx, q)
		if err != nil {
			return zero, err
		}
		story, err := play.LoadStory(ctx, q, id)
		if err != nil {
			return zero, err
		}
		mem, err := play.LoadMemory(ctx, q, id, false)
		if err != nil {
			return zero, err
		}
		allCards, err := play.LoadCards(ctx, q, id, false)
		if err != nil {
			return zero, err
		}
		activeCards, err := play.LoadCards(ctx, q, id, true)
		if err != nil {
			return zero, err
		}
		calls, err := LoadCalls(ctx, q, "WHERE game_id=?", []any{id}, "ORDER BY id ASC")
		if err != nil {
			return zero, err
		}
		pick := func(pid sp.PresetID) (*sp.ExportPreset, error) {
			if pid == "" {
				return nil, nil
			}
			p, err := l.cat.PresetQ(ctx, q, pid)
			if err != nil {
				if errors.Is(err, sp.ErrNotFound) {
					return nil, nil
				}
				return nil, err
			}
			return exportPreset(p), nil
		}
		var chosen sp.ExportChosenPresets
		if chosen.System, err = pick(g.Settings.Presets.System); err != nil {
			return zero, err
		}
		if chosen.Quantifier, err = pick(g.Settings.Presets.Quantifier); err != nil {
			return zero, err
		}
		if chosen.Impersonate, err = pick(g.Settings.Presets.Impersonate); err != nil {
			return zero, err
		}
		if chosen.Options, err = pick(g.Settings.Presets.Options); err != nil {
			return zero, err
		}

		memBy := map[swKey][]sp.ExportMemoryEntry{}
		for _, e := range mem {
			k := swKey{e.OwningMessageID, e.OwningSwipeIndex}
			memBy[k] = append(memBy[k], sp.ExportMemoryEntry{
				ID: e.ID, OwningMessageID: e.OwningMessageID, OwningSwipeIndex: e.OwningSwipeIndex,
				FirstMessageID: e.FirstMessageID, LastMessageID: e.LastMessageID, StoryTime: e.StoryTime, Place: e.Place,
				TookPart: copyOf(e.TookPart), Others: copyOf(e.Others), WhatHappened: e.WhatHappened, Position: e.Position,
			})
		}
		cardBy := map[swKey][]sp.ExportCardChange{}
		for _, c := range allCards {
			if c.OwningMessageID != nil && c.OwningSwipeIndex != nil {
				k := swKey{*c.OwningMessageID, *c.OwningSwipeIndex}
				cardBy[k] = append(cardBy[k], exportCard(c))
			}
		}

		ex := sp.GameExport{
			SchemaVersion: sp.ExportSchemaVersion,
			ExportedAt:    ts(l.db.Now()),
			Game:          exportGame(g),
			World:         exportWorld(w, per, chars),
			Story:         make([]sp.ExportMessage, 0, len(story)),
			CardChanges:   make([]sp.ExportCardChange, 0, len(activeCards)),
			LLMMessages:   make([]sp.ExportLLMMessage, 0, len(calls)),
			Settings:      exportSettings(set, chosen),
		}
		for _, m := range story {
			em := sp.ExportMessage{ID: m.ID, Kind: m.Kind, Timestamp: ts(m.Timestamp), ActiveSwipeIndex: m.ActiveSwipeIndex,
				Swipes: make([]sp.ExportSwipe, 0, len(m.Swipes))}
			for _, s := range m.Swipes {
				k := swKey{m.ID, s.Index}
				es := sp.ExportSwipe{
					Index: s.Index, Active: s.Index == m.ActiveSwipeIndex, Text: s.Text,
					GuideDirection: s.GuideDirection, ImpersonateDirection: s.ImpersonateDirection,
					SwipeState:    exportState(s.State),
					MemoryEntries: append([]sp.ExportMemoryEntry{}, memBy[k]...),
					CardChanges:   append([]sp.ExportCardChange{}, cardBy[k]...),
				}
				if s.EventRecord != nil {
					es.EventRecord = &sp.ExportEventRecord{TriggerKey: s.EventRecord.TriggerKey, Name: s.EventRecord.Name, Direction: s.EventRecord.Direction}
				}
				em.Swipes = append(em.Swipes, es)
			}
			ex.Story = append(ex.Story, em)
		}
		for _, c := range activeCards {
			ex.CardChanges = append(ex.CardChanges, exportCard(c))
		}
		for _, c := range calls {
			ex.LLMMessages = append(ex.LLMMessages, exportCall(c))
		}
		return ex, nil
	})
}

func exportGame(g sp.Game) sp.ExportGameInfo {
	info := sp.ExportGameInfo{
		ID: g.ID, WorldKey: g.WorldKey, PersonaKey: g.PersonaKey, Name: g.Name, DisplayName: g.DisplayName,
		CreatedAt: ts(g.CreatedAt), UpdatedAt: ts(g.UpdatedAt),
		Settings: sp.ExportGameSettings{
			NarratorMode: g.Settings.NarratorMode, Perspective: g.Settings.Perspective, Tense: g.Settings.Tense,
			Presets: sp.ExportPresetBundle{System: g.Settings.Presets.System, Quantifier: g.Settings.Presets.Quantifier,
				Impersonate: g.Settings.Presets.Impersonate, Options: g.Settings.Presets.Options},
			OptionsAlwaysOn: g.Settings.OptionsAlwaysOn, AuthorsNote: g.Settings.AuthorsNote,
		},
	}
	if g.Failure != nil {
		info.Failure = &sp.ExportFailureLine{Line: g.Failure.Line, Raw: g.Failure.Raw}
	}
	return info
}

func exportRels(in []sp.Relationship) []sp.ExportRelationship {
	if len(in) == 0 {
		return nil
	}
	out := make([]sp.ExportRelationship, 0, len(in))
	for _, r := range in {
		out = append(out, sp.ExportRelationship{With: r.With, Static: r.Static})
	}
	return out
}

func exportWorld(w sp.World, per sp.Persona, chars []sp.Character) sp.ExportWorldSnapshot {
	out := sp.ExportWorldSnapshot{
		WorldKey: w.Key, Name: w.Name, OptionsAlwaysOn: w.OptionsAlwaysOn,
		Scenarios:  make([]sp.ExportScenario, 0, len(w.Scenarios)),
		Objectives: make([]sp.ExportObjective, 0, len(w.Objectives)),
		Persona: sp.ExportPersona{
			Key: per.Key, WorldKey: per.WorldKey, Name: per.Name, Description: per.Description, Personality: per.Personality,
			Scenario: per.Scenario, Secrets: per.Secrets, ExampleDialogue: per.ExampleDialogue, Inventory: copyOf(per.Inventory),
			Relationships: exportRels(per.Relationships), ProfileImage: per.ProfileImage, HeadshotImage: per.HeadshotImage,
		},
		Characters: make([]sp.ExportCharacter, 0, len(chars)),
	}
	for _, s := range w.Scenarios {
		out.Scenarios = append(out.Scenarios, sp.ExportScenario{
			ID: s.ID, Name: s.Name, Description: s.Description, StartingRoomID: s.StartingRoomID, Text: s.Text,
			Characters: copyOf(s.Characters), FiredTriggers: s.FiredTriggers, Objective: s.Objective,
		})
	}
	for _, o := range w.Objectives {
		out.Objectives = append(out.Objectives, sp.ExportObjective{Key: o.Key, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: o.DoneBy})
	}
	for _, c := range chars {
		out.Characters = append(out.Characters, sp.ExportCharacter{
			ID: c.ID, Name: c.Name, Description: c.Description, Personality: c.Personality, Scenario: c.Scenario,
			Secrets: c.Secrets, ExampleDialogue: c.ExampleDialogue, Inventory: copyOf(c.Inventory),
			Relationships: exportRels(c.Relationships), ProfileImage: c.ProfileImage, HeadshotImage: c.HeadshotImage,
		})
	}
	return out
}

func exportState(s sp.SwipeState) sp.ExportSwipeState {
	out := sp.ExportSwipeState{
		CurrentRoomID: s.CurrentRoomID, PlayerChosenRoom: s.PlayerChosenRoom,
		AddedRooms:        map[sp.RoomID]sp.ExportAddedRoom{},
		CharactersPresent: copyOf(s.CharactersPresent),
		Encounters:        map[sp.CharacterID]sp.ExportEncounter{},
		FiredTriggers:     copyOf(s.FiredTriggers),
		LoadedEntries: sp.ExportLoadedEntries{
			Characters: map[sp.CharacterID]sp.MessageID{},
			Lore:       map[sp.LoreKey]sp.MessageID{},
		},
		ObjectiveProgress: sp.ExportObjectiveProgress{Done: s.ObjectiveProgress.Done, CurrentKey: s.ObjectiveProgress.CurrentKey,
			NarrationCount: s.ObjectiveProgress.NarrationCount},
	}
	for k, r := range s.AddedRooms {
		out.AddedRooms[k] = sp.ExportAddedRoom{ID: r.ID, Name: r.Name, Description: r.Description, RegionID: r.RegionID}
	}
	for k, e := range s.Encounters {
		out.Encounters[k] = sp.ExportEncounter{TimesMet: e.TimesMet, CurrentlyMeeting: e.CurrentlyMeeting}
	}
	for k, v := range s.LoadedEntries.Characters {
		out.LoadedEntries.Characters[k] = v
	}
	for k, v := range s.LoadedEntries.Lore {
		out.LoadedEntries.Lore[k] = v
	}
	return out
}

func exportCard(c sp.CardChange) sp.ExportCardChange {
	out := sp.ExportCardChange{
		ID: c.ID, GameID: c.GameID, Origin: c.Origin, SourceMessageID: c.SourceMessageID, TargetKind: c.TargetKind,
		TargetID: c.TargetID, TargetName: c.TargetName, Field: c.Field, PartnerKind: c.PartnerKind, PartnerID: c.PartnerID,
		PartnerName: c.PartnerName, ReplacedText: c.ReplacedText, NewText: c.NewText, CreatedAt: ts(c.CreatedAt),
	}
	if c.OwningMessageID != nil {
		m := *c.OwningMessageID
		out.OwningMessageID = &m
	}
	if c.OwningSwipeIndex != nil {
		i := *c.OwningSwipeIndex
		out.OwningSwipeIndex = &i
	}
	return out
}

func rawJSON(b []byte) json.RawMessage {
	if len(bytes.TrimSpace(b)) == 0 {
		return json.RawMessage("null")
	}
	if json.Valid(b) {
		return json.RawMessage(append([]byte{}, b...))
	}
	s, err := json.Marshal(string(b))
	if err != nil {
		return json.RawMessage("null")
	}
	return s
}

func exportCall(m sp.LLMMessage) sp.ExportLLMMessage {
	out := sp.ExportLLMMessage{
		ID: m.ID, Role: m.Role, Kind: m.Kind, ConnectionName: m.ConnectionName, Provider: m.Provider, Model: m.Model,
		At: ts(m.At), RawRequest: rawJSON(m.RawRequest), RawResponse: rawJSON(m.RawResponse), ParsedText: m.ParsedText,
		Error: m.Error, UnpromptedEntries: m.UnpromptedEntries,
	}
	if m.GameID != nil {
		g := *m.GameID
		out.GameID = &g
	}
	return out
}

func exportPreset(p sp.Preset) *sp.ExportPreset {
	var oc *int
	if p.OptionCount != nil {
		v := *p.OptionCount
		oc = &v
	}
	return &sp.ExportPreset{
		ID: p.ID, Name: p.Name, Kind: p.Kind, Role: p.Role, Instructions: p.Instructions, WritingStyle: p.WritingStyle,
		OutputFormat: p.OutputFormat, AllowedModes: copyOf(p.AllowedModes), IsDefault: p.IsDefault, OptionCount: oc,
		ResponseLength: p.ResponseLength,
	}
}

// exportSettings never reads Connection.APIKey: ExportConnection has no such field.
func exportSettings(s sp.Settings, chosen sp.ExportChosenPresets) sp.ExportSettingsSnapshot {
	out := sp.ExportSettingsSnapshot{
		Connections: make([]sp.ExportConnection, 0, len(s.Connections)),
		Slots: sp.ExportConnectionSlots{Narration: s.Slots.Narration, Quantifier: s.Slots.Quantifier,
			Impersonate: s.Slots.Impersonate, Options: s.Slots.Options},
		Agents:  make([]sp.ExportAgent, 0, len(s.Agents)),
		Presets: chosen,
	}
	for _, c := range s.Connections {
		out.Connections = append(out.Connections, sp.ExportConnection{
			ID: c.ID, Name: c.Name, Provider: c.Provider, Model: c.Model, BaseURL: c.BaseURL,
			SingleUserMessage: c.SingleUserMessage, MaxContextTokens: c.MaxContextTokens, MaxHistoryTokens: c.MaxHistoryTokens,
			MaxOutputTokens: c.MaxOutputTokens, CallTimeoutSecs: c.CallTimeoutSecs, ReasoningEffort: c.ReasoningEffort,
			ProviderOrder: copyOf(c.ProviderOrder), PinProviderOrder: c.PinProviderOrder,
		})
	}
	for _, a := range s.Agents {
		out.Agents = append(out.Agents, sp.ExportAgent{Name: a.Name, AgentType: a.AgentType, Enabled: a.Enabled})
	}
	return out
}
```

---

## 7. Requirement trace

| Req | Design section and function | Kind |
|---|---|---|
| S1 | §2: `Design`, `schema.Migrations`, `assemble` (default clock), `dbx.FormatTime` (UTC, nanosecond) | forced |
| S2 | §2.3: `peekUserVersion`, `OpenSQLite`, `schema.Apply` | free (header peek) |
| S3 | §2.3, §4: `fileDSN`, writer and reader pools, `dbx.DB.Write` | free (pool sizes) |
| S4 | §2.3: `acquireLock`, `store.Close` | forced |
| S5 | §4: `dbx.DB.Write`/`WriteSilent`, `changed` flags in each method | forced |
| S6 | §4: `Play.Update`, `dbx.DB.run` | forced |
| S7 | §1 and A1: `OpenMemory` runs the same engine on an in-process SQLite | free |
| S8 | §2: private `worldRow`, `cardRow` and column scans; no tags on `storespec` | free (JSON documents, A4) |
| S9 | §3: `WorldQ`, `CharactersQ`, `PersonaQ`, `PresetQ`, list methods | forced |
| S10 | §3: `tombstones`, `addTomb`, `notTombed`, `requireWorld` | forced |
| S11 | §3: `SaveWorld`, `editable`, `SaveTriggers`/`SaveLorebook`/`SaveObjectives` | forced |
| S12 | §3: `DeleteWorld` | forced |
| S13 | `SaveCharacter`, `DeleteCharacter`, `gcImages` | forced |
| S14 | `SavePersona`, `DeletePersona` | forced |
| S15 | `SavePreset`, `DeletePreset` | forced |
| S16 | §2.3 and §3: `checkBoot`, `Seed`, `LoadSettings` | free (validate even when not fresh, A5) |
| S17 | `ValidateSettings`, `SaveSettings`, `putSettings` | forced |
| S18 | `DeleteConnection` | forced |
| S19 | `SetModeDefault` | forced |
| S20 | `games` table, `scanGame`, `LoadGame`, `Play.start` | forced |
| S21 | `activeID`, `ActiveGame`, `SetActiveGame` | forced |
| S22 | `ListSavedGames` | forced |
| S23 | `CreateGame`, `start`, `openingSwipes` | forced |
| S24 | `ResetGame` | forced |
| S25 | `DeleteGame` | forced |
| S26 | §5: schema (trigger, deferred FK), `LoadStory`, `affected` | forced |
| S27 | `gtx` methods in `gametx.go` | forced |
| S28 | `rewrite.go`: `AddChatRequest`, `StoreDraft`, `ShowDraft`, `UseDraft` | forced |
| S29 | `SaveMemoryEntries`, `SaveCardChanges`, `SaveManualCardChange`, `LoadMemory`, `LoadCards` | forced |
| S30 | `Ledger.RecordCall`, `ListLLMMessages`, `ListAllLLMMessages`, `NewestPerRole` | forced |
| S31 | `PruneLLMMessages` | free (SQL window function) |
| S32 | `PutImage`, `Image`, `checkImages`, `gcImages` | forced |
| S33 | §5: `ExportGame`, `export*` helpers | forced |
| S34 | `Play.ListAllGameIDs`, `ListAllLLMMessages`, `ExportGame` | forced |

## 8. Assumptions

- **A1: memory store is SQLite `:memory:`.** The spec asks for identical behaviour, so I reuse the SQLite engine. A private `:memory:` database, held by one pooled connection, involves no disk I/O and no lock file. The cost is that it is not a pure-Go map implementation.
- **A2: foreign keys reference only existing owner rows.** I add no FK from `games` to Worlds, Personas or presets. Shipped data has no rows, and `ResetGame` must work after a preset is deleted.
- **A3: timestamps are stored as fixed-width text**, `2006-01-02T15:04:05.000000000Z`. This is nanosecond-exact, sorts correctly, and works for all years.
- **A4: document columns are `encoding/json` of `storespec` value types.** The row structs are private, and the stored shape is versioned by migrations. Nil and empty slices or maps round-trip faithfully. Export converts to non-nil.
- **A5: `DefaultSettings` validation runs on every open** when `Connections` is non-empty, not only on fresh databases. Seeding itself happens only on fresh databases.
- **A6: `AUTOINCREMENT`** is used for Game, Message, Rewrite and LLM IDs, so IDs are never reused.
- **A7: errors for missing records in write paths** (`SaveCharacter` for a missing World, `DeleteConnection`, `SetActiveGame`, `RecordCall` for a missing Game) are wrapped plain sentinels (`fmt.Errorf("%w …")`), not `*ReadError`, where the spec names only the sentinel. `errors.Is` works in both cases.
- **A8: clock calls.** The clock is called once per mutating `GameTx` method and once in `start`. A caller-supplied timestamp is used as given (`.UTC()`), but the clock is still called for the `UpdatedAt` bump.
- **A9: partial writes after a swallowed error.** `GameTx` methods validate before writing. If a callback swallows a database error from a method, the later writes still commit. I add no savepoints.
- **A10: `Ledger.RecordCall` ignores `msg.ID`**, and `Settings.ModeDefaults` keys are not validated on save.
- **A11: no tests are included.** I could not run them, so I left them out rather than ship unverified ones.
- **A12: the `PutImage` mime check precedes the hash format check.** Both give `ErrInvalidInput`.
- **A13: reader transactions use a deferred `BEGIN`** (no read-only option). `query_only` stops writes on reader connections.

## 9. Questions for the owner

1. **Is a SQLite-backed `:memory:` acceptable for `OpenMemory` (S7)?** It matters because one engine means one set of behaviours. If a pure map-based store is required, the `catalog`, `play` and `ledger` packages would need a second backend. *Default if unanswered:* keep SQLite `:memory:`.
2. **Should nil collections be normalized on read** (for example `Triggers`, `Dock.Offered`, Swipe state maps) instead of round-tripped as saved? *Default:* round-trip faithfully, and normalize only in export.
3. **May `DefaultSettings` validation skip non-fresh databases (S16)?** *Default:* validate always when `Connections` is non-empty.
4. **Should `Update` wrap each mutating method in a savepoint** so that a swallowed error cannot leave partial writes? *Default:* no.
5. **Do you want `ErrNotFound` from write-path validation returned as `*ReadError`** (for example `SaveCharacter` for a missing World)? The spec lists the plain sentinel. *Default:* plain sentinel wrapped with context.
6. **Should `PruneLLMMessages` also preserve the newest row per Role per Game?** S31 says across the whole database only. *Default:* whole-database newest per Role only.
7. **The first `ListLLMMessages` in `ledger.go` is an unfixed draft that I left in the output** and replaced immediately after with the corrected version. Please delete the first one when assembling the file.
