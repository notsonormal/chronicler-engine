# Chronicler Engine storage layer — design and implementation

## 1. Summary

The storage layer is a single kernel ("core") of transaction, migration, codec and validation logic, used identically by two thin adapters: a file-backed SQLite store (WAL, exclusive `flock` on `<path>.lock`, per-connection pragmas via `_pragma=` DSN parameters, `BEGIN IMMEDIATE` writes serialized by one mutex) and an in-memory store that is *the same kernel over a shared-cache in-memory SQLite database*, so behavioural parity (S7) holds by construction rather than by re-implementation.

Shipped resources live only in `Options.Shipped`, indexed immutably at open. Reads resolve a tombstone check first, then a stored user copy, then a deep copy of the shipped entry, then fail with `*ReadError`. Deleting a shipped World, Character or Persona writes a persistent tombstone row that hides the shipped entry across restarts and reserves its key (`ErrKeyReserved`); non-shipped keys are simply freed.

Games, Messages, Swipes, Rewrite chats (requests + drafts), immutable Memory entries, Card changes, docks and LLM call records live in a normalized relational schema with JSON sections for authored content (maps, scenarios, lore). Every Store-level write is one `BEGIN IMMEDIATE` transaction; `Update` wraps a `GameTx` in one such transaction and rolls back on error or panic. `Options.OnCommit` fires once per committed mutating transaction, outside the write hold, never during open. Images are content-addressed SHA-256 blobs garbage-collected by re-scanning card references inside the same transaction. `ExportGame` runs in one read snapshot and emits the fixed `GameExport` JSON without API keys.

Package layout (each under 2,000 lines): root `chroniclerstore` (wiring + `Design()`), plus sub-packages `schema`, `sqlitedb`, `core`, `catalog`, `gameops`, `storytx`, `records`, `exporter`.

## 2. Schema and migrations

**Tables** (4 ordered migrations, versions 1..4, DDL only):

- **v1** `settings` (`id INTEGER PK CHECK(id=1)`, `settings_json` — the singleton row); `worlds` (`key TEXT PK`, `meta_json`, `triggers_json`, `lorebook_json`, `objectives_json` — sections as separate columns so `SaveWorld` rewrites only `meta_json`); `characters` (`PRIMARY KEY(world_key,id)`, `card_json`, denormalized `profile_image`/`headshot_image` for image GC scans); `personas` (`key TEXT PK`, `world_key DEFAULT ''`, card columns); `presets` (`id TEXT PK`, `preset_json`, custom only); `tombstones` (`PRIMARY KEY(kind, world_key, key_id)`, `CHECK kind IN ('world','character','persona')` — characters are scoped by `(world_key, id)`, worlds and personas by `key_id` alone with `world_key=''`).
- **v2** `games` (`id PK AUTOINCREMENT`, `name TEXT NOT NULL UNIQUE` — the S20 uniqueness constraint, `created_ns/updated_ns` Unix-nanosecond INTEGERs, `settings_json`, nullable `failure_line/failure_raw`; indexes on `(updated_ns DESC, id DESC)`, `world_key`, `persona_key`); `messages` (`id PK AUTOINCREMENT`, `game_id NOT NULL REFERENCES games ON DELETE CASCADE`, `CHECK kind IN` the five closed kinds (S26), `active_swipe_index INTEGER CHECK(>=0)`); `swipes` (`PRIMARY KEY(message_id, idx)`, `CHECK idx>=0`, `state_json NOT NULL`, FK to messages `ON DELETE CASCADE`); `docks` (`game_id PK REFERENCES games ON DELETE CASCADE`, `offered_json`).
- **v3** `rewrite_chats` (`message_id PK` → messages, cascade); `rewrite_requests` (`id PK AUTOINCREMENT` → chat, cascade, `shown_draft_id INTEGER NULL`); `drafts` (`id PK AUTOINCREMENT` → request, cascade, `used CHECK IN (0,1)`, `created_ns`); `memory_entries` (owned `(owning_message_id NOT NULL REFERENCES messages ON DELETE CASCADE, owning_swipe_index)`, plain non-FK `first_message_id`/`last_message_id` per S29); `card_changes` (`game_id` FK cascade, *nullable* `owning_message_id` FK cascade so unowned changes survive `DeleteLast`, plain `source_message_id` that may be 0, indexes on `(game_id, created_ns, id)` and the owner pair).
- **v4** `llm_messages` (`id PK AUTOINCREMENT`, nullable `game_id` **without FK** because `ResetGame` re-associates rows before deleting the old Game, `CHECK role/kind` in the closed sets, `at_ns`, nullable raw BLOBs); `images` (`hash TEXT PK CHECK(length=64)`, `CHECK mime_type` in the three allowed types, `data BLOB`); `active_game` (`id PK CHECK(id=1)`, `game_id` **without FK** — S21 requires a dangling pointer to be reported, never repaired or blocked by a constraint).

`Migrations()` returns a fresh slice copy each call. `core.Open` reads `PRAGMA user_version` **before** enabling WAL: if `user_version > N` it returns an error wrapping `ErrSchemaTooNew` and the caller closes the database and releases the lock without touching the file (no `-wal`/`-shm` is created because WAL was never enabled and only reads happened). Otherwise (file mode) it sets `journal_mode=wal`, then applies each pending migration in its own `BEGIN IMMEDIATE` transaction: the runner splits the DDL script into statements (the schema never puts `;` inside string literals), executes them, and runs `PRAGMA user_version = V` inside the same transaction, so each step commits its own version.

**Pragmas, handles, lock.** The `sqlitedb` package is the only place importing `modernc.org/sqlite` (blank import). File DSNs are `file://<abs path>?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(1)` built with `net/url` so every pooled connection — writer and readers — gets the pragmas. Writes take a pooled connection under a per-backend mutex and issue `BEGIN IMMEDIATE`, giving exactly one logical writer; reads use other pool connections inside `BEGIN`/`ROLLBACK` snapshots. Before opening SQLite, `OpenFile` creates/opens `<path>.lock` and takes `syscall.Flock(fd, LOCK_EX|LOCK_NB)`; `EWOULDBLOCK` maps to `ErrDatabaseLocked`. `Close` closes the database, then the lock file descriptor (never unlinking it), and is idempotent.

**Boot seeding.** If the database was brand new (`user_version == 0` before migrations; always true for the in-memory store) *and* `len(Shipped.DefaultSettings.Connections) > 0`, the default Settings are validated (S17) and inserted in one transaction; a validation failure aborts the open with that error, closing handles and releasing the lock. Seeding never fires `OnCommit` (the backend is only marked "opened" afterwards).

## 3. Shipped overlay, user copies and tombstones

`Options.Shipped` is indexed once at open into an immutable `ShippedIndex` of pointers into the caller's slices; nothing ever writes through them. Every read that can surface shipped data returns a deep copy made by round-tripping through the private JSON codecs (`CloneWorld`, `CloneCharacter`, `ClonePersona`, `ClonePreset`), so callers cannot corrupt shipped data.

Resolution order for Worlds, Characters, Personas and Presets: (1) if a tombstone hides the key → `*ReadError{..., ErrNotFound}`; (2) if a user-copy row exists → decode it (decode failure → `*ReadError` with the matching `Record`); (3) if a shipped entry exists → deep copy; (4) otherwise `*ReadError{RecordWorld/Character/Persona/Preset, ErrNotFound}`. Lists merge stored rows with un-hidden shipped entries and sort by key/ID; `Characters(ctx, worldKey)` first requires a visible World (`*ReadError{RecordWorld, ErrNotFound}`) and returns a non-nil, ID-sorted slice.

Deleting a shipped World/Character/Persona writes a tombstone row (for Characters keyed `(world_key, id)`; for World Personas keyed by persona key) *and* removes the user copy, so the key stays hidden after restart and is reserved: `SaveWorld`, `SaveTriggers`, `SaveLorebook`, `SaveObjectives`, `SaveCharacter`, `SavePersona` all check the relevant tombstone first and fail with `ErrKeyReserved`. Deleting a user-only resource leaves no tombstone, so its key is reusable. `DeleteWorld` also refuses with `ErrInUse` while any Game uses the World, deletes all stored Characters and World Personas of that World, tombstones every *shipped* Character and World Persona belonging to it, and leaves Free Personas intact.

`SaveWorld` writes only `meta_json` (metadata, Scenarios, Map) of an existing row. When it creates the *first* user copy of a shipped World it seeds `triggers_json`, `lorebook_json` and `objectives_json` from the shipped World in the same transaction; for a brand-new non-shipped World the sections start as empty JSON. `SaveTriggers`/`SaveLorebook`/`SaveObjectives` update just their own column; if the World is shipped with no user copy yet, they first materialize the copy (shipped meta + other two sections + the new section) inside the same transaction; a tombstoned World yields `ErrKeyReserved`, a missing one `*ReadError{RecordWorld, ErrNotFound}`.

Built-in presets never enter the database. `SavePreset` checks `ErrReadOnly` first (`IsDefault` or a shipped preset ID), then validates ID, `Kind`, non-empty `AllowedModes` of valid modes, and `ResponseLength` when non-empty; customs are stored with `IsDefault: false`. `DeletePreset` refuses shipped IDs, then verifies inside the write transaction that no Game's four preset slots and no Mode-default bundle references the ID (`ErrInUse`). App-wide Settings are one JSON row; `Settings(ctx)` fails loudly with `*ReadError{RecordSettings, ErrMissingSettings}` when the row is absent — never substituting defaults.

## 4. Transactions, concurrency and commit callbacks

All writes flow through `Backend.Write`: acquire the per-backend writer mutex → take a pooled connection → `BEGIN IMMEDIATE` → run the callback on a `*core.Tx` → `COMMIT` (or `ROLLBACK` on error; a panic unwinds through the deferred `ROLLBACK` and is re-panicked with no open transaction left behind) → release connection and mutex → if the transaction recorded a mutation *and* the open sequence has finished, call `Options.OnCommit` **after** the commit and **outside** the write hold, so a callback can safely re-enter the Store. Because writes are serialized by the mutex, pre-checks inside transactions (name uniqueness, slot references, existence) are race-free; the schema constraints remain as backstops.

Reads flow through `Backend.Read`: a pooled connection, `BEGIN` (deferred), the read, then always `ROLLBACK` — a consistent snapshot for multi-statement reads such as `Story`, `ListSavedGames` and `ExportGame`. In WAL mode readers see the last committed state and never block the writer; the file lock guarantees no second process writes. The in-memory store uses the same code over a single connection (`MaxOpenConns(1)`), which serializes reads against the writer with identical semantics.

`OnCommit` discipline (S5): a transaction "mutated" flag is set by every write path; the enumerated zero cases arise naturally — `Update` with a read-only callback commits nothing and fires 0 times, missing-id `DeleteGame` never opens a transaction, `PruneLLMMessages` with 0 deletions does not mark, `PutImage` on an existing hash returns before marking, and migrations/seeding run before the backend is opened. `Update` checks the Game exists inside the write transaction and returns `*ReadError{RecordGame, ErrNotFound}` without invoking the callback. Open-time concurrent safety comes from `flock` (file) and an atomic counter for unique in-memory database names; all shared state after open is immutable, so the design is race-free under `go test -race`.

## 5. Story invariants, Rewrite chats, memory, images and export

**Invariants.** Messages insert with Swipe 0 and an in-range `active_swipe_index`; `AddSwipe`/`UseDraft` append at `len(Swipes)`; every Swipe-touching `UPDATE` checks `RowsAffected` and returns `ErrNotFound` when the row is gone. The schema backs this with `CHECK` constraints on kind, `idx`, `active_swipe_index`, and the `(message_id, idx)` primary key. Reads validate: a Message with zero Swipes, non-contiguous indices, an out-of-range active index, or undecodable/missing state JSON returns `*ReadError{RecordStory, ...}` — never repaired. The "last Message" is `MAX(id)` of the Game; `AddSwipe`, `SetRoom`, `SwitchSwipe`, `UseDraft` enforce `ErrNotLastMessage`; `DeleteLast` refuses with `ErrCannotDeleteOpening` at one Message. Swipe state is normalized to non-nil maps/slices on write so state JSON never carries `null` collections.

**Rewrite chats.** One chat row per Message (created lazily), requests ordered by insert ID with `shown_draft_id` (position computed on read, `-1` when unset), drafts ordered by ID with a `used` flag. `StoreDraft` sets the shown draft to the new draft; `ShowDraft` requires the *last* request and validates the index (`ErrInvalidDraftIndex`); `UseDraft` requires the last Message, an unused draft (`ErrDraftUsed`), then atomically appends a Swipe with the draft text and deep copies of the prior active Swipe's event record, directions and state, marks the draft used, copies the prior Swipe's Memory entries *except* those whose `[FirstMessageID, LastMessageID]` range covers the target Message (entries with endpoints outside the story are copied), copies Card changes except those with `SourceMessageID == msgID` (preserving `CreatedAt`, new IDs), activates the new Swipe, empties the dock for narration kinds, and bumps `UpdatedAt`.

**Memory and cards.** `SaveMemoryEntries`/`SaveCardChanges` validate `(msgID, swipeIndex)` existence even for empty slices; entries are immutable rows; unowned Card changes have NULL owner columns and survive `DeleteLast`. Read queries select entries/changes owned by the *active* Swipe of each Message (plus unowned), ordered by story position, `Position`/`CreatedAt`, then ID.

**LLM Role health.** `NewestPerRole` groups by Role over all Games including `GameID == nil`; `PruneLLMMessages` buckets rows per Game (NULL bucket included) newest-first, deletes beyond `keepPerGame`, and never deletes each Role's global newest row (computed independently), even at `keepPerGame == 0`.

**Images.** `PutImage` validates data, MIME, lowercase-hex hash and SHA-256 match, and is an idempotent no-op for a known hash. Saving/deleting cards or Worlds collects only the `/images/` paths previously referenced by the mutated/deleted *stored* cards and, inside the same transaction, deletes those whose remaining references across all stored Character/Persona cards are zero — a concurrent `PutImage` upload can never race ahead of a card save commit, because existence is only ever *added* by uploads and references are re-counted at delete time.

**Export.** `ExportGame` runs in one read transaction: Game, resolved World/Persona, visible Characters sorted by ID, full story with per-Swipe owned entries and changes, active+unowned Card changes, all Game LLM rows, and Settings. Raw payloads that are blank serialize as `null`, invalid JSON as a JSON string; every non-`omitempty` slice/map is initialized; timestamps are UTC `RFC3339Nano`; connections export without API keys; the four preset slots resolve through the overlay and are omitted when absent.

## 6. The code

```go
// file: go.mod
module github.com/notsonormal/chronicler-engine-go

go 1.27

require modernc.org/sqlite v1.64.0
```

```go
// file: internal/adapters/storage/chroniclerstore/schema/schema.go
// Package schema holds the ordered SQLite schema migrations of the
// chroniclerstore storage implementation.
//
// Each Migration.SQL contains DDL statements only (no BEGIN/COMMIT); the
// migration runner in package core wraps every step in its own transaction and
// records the step version in PRAGMA user_version. Semicolons never appear
// inside string literals in this DDL, so the runner can split on them.
package schema

import storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"

var migrations = []storespec.Migration{
	{
		Version: 1,
		Name:    "settings, world catalog, cards, presets and tombstones",
		SQL: `
CREATE TABLE settings (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    settings_json TEXT NOT NULL
);
CREATE TABLE worlds (
    key            TEXT PRIMARY KEY,
    meta_json      TEXT NOT NULL,
    triggers_json  TEXT NOT NULL,
    lorebook_json  TEXT NOT NULL,
    objectives_json TEXT NOT NULL
);
CREATE TABLE characters (
    world_key      TEXT NOT NULL,
    id             TEXT NOT NULL,
    card_json      TEXT NOT NULL,
    profile_image  TEXT NOT NULL DEFAULT '',
    headshot_image TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (world_key, id)
);
CREATE INDEX idx_characters_world ON characters (world_key);
CREATE TABLE personas (
    key           TEXT PRIMARY KEY,
    world_key     TEXT NOT NULL DEFAULT '',
    card_json     TEXT NOT NULL,
    profile_image TEXT NOT NULL DEFAULT '',
    headshot_image TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_personas_world ON personas (world_key);
CREATE TABLE presets (
    id          TEXT PRIMARY KEY,
    preset_json TEXT NOT NULL
);
CREATE TABLE tombstones (
    kind      TEXT NOT NULL CHECK (kind IN ('world', 'character', 'persona')),
    world_key TEXT NOT NULL DEFAULT '',
    key_id    TEXT NOT NULL,
    PRIMARY KEY (kind, world_key, key_id)
);`,
	},
	{
		Version: 2,
		Name:    "games, messages, swipes and docks",
		SQL: `
CREATE TABLE games (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    world_key     TEXT NOT NULL,
    persona_key   TEXT NOT NULL,
    name          TEXT NOT NULL UNIQUE,
    display_name  TEXT NOT NULL,
    created_ns    INTEGER NOT NULL,
    updated_ns    INTEGER NOT NULL,
    settings_json TEXT NOT NULL,
    failure_line  TEXT,
    failure_raw   TEXT
);
CREATE INDEX idx_games_updated ON games (updated_ns DESC, id DESC);
CREATE INDEX idx_games_world ON games (world_key);
CREATE INDEX idx_games_persona ON games (persona_key);
CREATE TABLE messages (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    kind               TEXT NOT NULL CHECK (kind IN ('opening_narration', 'typed_input', 'impersonate_input', 'narration', 'event_narration')),
    ts_ns              INTEGER NOT NULL,
    active_swipe_index INTEGER NOT NULL CHECK (active_swipe_index >= 0)
);
CREATE INDEX idx_messages_game ON messages (game_id, id);
CREATE TABLE swipes (
    message_id            INTEGER NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    idx                   INTEGER NOT NULL CHECK (idx >= 0),
    text                  TEXT NOT NULL DEFAULT '',
    event_record_json     TEXT,
    guide_direction       TEXT NOT NULL DEFAULT '',
    impersonate_direction TEXT NOT NULL DEFAULT '',
    state_json            TEXT NOT NULL,
    PRIMARY KEY (message_id, idx)
);
CREATE TABLE docks (
    game_id      INTEGER PRIMARY KEY REFERENCES games (id) ON DELETE CASCADE,
    offered_json TEXT NOT NULL DEFAULT '[]',
    failure_line TEXT,
    failure_raw  TEXT
);`,
	},
	{
		Version: 3,
		Name:    "rewrite chats, immutable memory entries and card changes",
		SQL: `
CREATE TABLE rewrite_chats (
    message_id INTEGER PRIMARY KEY REFERENCES messages (id) ON DELETE CASCADE
);
CREATE TABLE rewrite_requests (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    chat_message_id INTEGER NOT NULL REFERENCES rewrite_chats (message_id) ON DELETE CASCADE,
    text            TEXT NOT NULL DEFAULT '',
    shown_draft_id  INTEGER
);
CREATE TABLE drafts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES rewrite_requests (id) ON DELETE CASCADE,
    text       TEXT NOT NULL DEFAULT '',
    used       INTEGER NOT NULL DEFAULT 0 CHECK (used IN (0, 1)),
    created_ns INTEGER NOT NULL
);
CREATE TABLE memory_entries (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    owning_message_id  INTEGER NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    owning_swipe_index INTEGER NOT NULL,
    first_message_id   INTEGER NOT NULL,
    last_message_id    INTEGER NOT NULL,
    story_time         TEXT NOT NULL DEFAULT '',
    place              TEXT NOT NULL DEFAULT '',
    took_part_json     TEXT NOT NULL DEFAULT '[]',
    others_json        TEXT NOT NULL DEFAULT '[]',
    what_happened      TEXT NOT NULL DEFAULT '',
    position           INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX idx_memory_owner ON memory_entries (owning_message_id, owning_swipe_index);
CREATE INDEX idx_memory_game ON memory_entries (game_id);
CREATE TABLE card_changes (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    owning_message_id  INTEGER REFERENCES messages (id) ON DELETE CASCADE,
    owning_swipe_index INTEGER,
    origin             TEXT NOT NULL DEFAULT '',
    source_message_id  INTEGER NOT NULL DEFAULT 0,
    target_kind        TEXT NOT NULL DEFAULT '',
    target_id          TEXT NOT NULL DEFAULT '',
    target_name        TEXT NOT NULL DEFAULT '',
    field              TEXT NOT NULL DEFAULT '',
    partner_kind       TEXT NOT NULL DEFAULT '',
    partner_id         TEXT NOT NULL DEFAULT '',
    partner_name       TEXT NOT NULL DEFAULT '',
    replaced_text      TEXT NOT NULL DEFAULT '',
    new_text           TEXT NOT NULL DEFAULT '',
    created_ns         INTEGER NOT NULL
);
CREATE INDEX idx_cardchanges_game ON card_changes (game_id, created_ns, id);
CREATE INDEX idx_cardchanges_owner ON card_changes (owning_message_id, owning_swipe_index);`,
	},
	{
		Version: 4,
		Name:    "llm message history, uploaded images and the active game pointer",
		SQL: `
CREATE TABLE llm_messages (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id         INTEGER,
    role            TEXT NOT NULL CHECK (role IN ('narrator', 'quantifier', 'options', 'trigger', 'memory')),
    kind            TEXT NOT NULL CHECK (kind IN ('narration', 'impersonate', 'event', 'quantifier', 'options', 'story_memory', 'rewrite')),
    connection_name TEXT NOT NULL DEFAULT '',
    provider        TEXT NOT NULL DEFAULT '',
    model           TEXT NOT NULL DEFAULT '',
    at_ns           INTEGER NOT NULL,
    raw_request     BLOB,
    raw_response    BLOB,
    parsed_text     TEXT NOT NULL DEFAULT '',
    error           TEXT NOT NULL DEFAULT '',
    unprompted_json TEXT NOT NULL DEFAULT '[]'
);
CREATE INDEX idx_llm_game ON llm_messages (game_id, id);
CREATE INDEX idx_llm_role ON llm_messages (role, id);
CREATE TABLE images (
    hash      TEXT PRIMARY KEY CHECK (length(hash) = 64),
    mime_type TEXT NOT NULL CHECK (mime_type IN ('image/png', 'image/jpeg', 'image/webp')),
    data      BLOB NOT NULL
);
-- active_game.game_id deliberately has no foreign key: the pointer may dangle
-- and ActiveGame must report it, never repair it (S21).
CREATE TABLE active_game (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    game_id INTEGER NOT NULL
);`,
	},
}

// Migrations returns an ordered, fresh copy of every schema step. Versions are
// contiguous 1..N with no gaps; each SQL holds DDL statements only.
func Migrations() []storespec.Migration {
	out := make([]storespec.Migration, len(migrations))
	copy(out, migrations)
	return out
}
```

```go
// file: internal/adapters/storage/chroniclerstore/sqlitedb/sqlitedb.go
// Package sqlitedb is the only package importing the SQLite driver. It opens
// file-backed databases behind an exclusive non-blocking OS file lock and
// shared-cache in-memory databases with a keeper connection, applying the
// per-connection pragmas to every connection through the DSN.
package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"

	_ "modernc.org/sqlite"
)

// pragmaQuery lists the per-connection pragmas required by S3. modernc's
// driver applies each _pragma value as "PRAGMA <value>" whenever it opens a
// new pool connection, so both writer and reader connections inherit them.
func pragmaQuery() string {
	return "_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=synchronous(1)"
}

// OpenFile opens (creating if needed) the SQLite database at path, taking an
// exclusive non-blocking flock on the sibling <path>.lock file *before* the
// database is opened. A second concurrent open fails immediately with
// storespec.ErrDatabaseLocked. The returned file must be closed to release
// the lock; it is never unlinked.
func OpenFile(path string) (*sql.DB, *os.File, error) {
	if path == "" || path == ":memory:" {
		return nil, nil, storespec.ErrInvalidInput
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, err
	}
	lock, err := os.OpenFile(abs+".lock", os.O_CREATE|os.O_RDWR, 0o666)
	if err != nil {
		return nil, nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, nil, storespec.ErrDatabaseLocked
		}
		return nil, nil, err
	}
	u := &url.URL{Scheme: "file", Path: abs}
	db, err := sql.Open("sqlite", u.String()+"?"+pragmaQuery())
	if err != nil {
		lock.Close()
		return nil, nil, err
	}
	return db, lock, nil
}

var memCounter int64

// OpenMemory opens a private shared-cache in-memory SQLite database and
// returns it together with a keeper connection. The keeper is acquired once,
// never runs queries and pins the database for the store's lifetime, so pool
// connection recycling can never discard the data. The query pool is limited
// to a single connection, which serializes reads and writes exactly like the
// file store's single logical writer.
func OpenMemory() (*sql.DB, *sql.Conn, error) {
	name := fmt.Sprintf("chronicler-mem-%d", atomic.AddInt64(&memCounter, 1))
	dsn := "file:" + name + "?mode=memory&cache=shared&" + pragmaQuery()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	keeperPool, err := sql.Open("sqlite", dsn)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	keeperPool.SetMaxOpenConns(1)
	keeperPool.SetMaxIdleConns(1)
	keeper, err := keeperPool.Conn(context.Background())
	if err != nil {
		keeperPool.Close()
		db.Close()
		return nil, nil, err
	}
	if err := db.PingContext(context.Background()); err != nil {
		keeper.Close()
		keeperPool.Close()
		db.Close()
		return nil, nil, err
	}
	return db, keeper, nil
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/backend.go
// Package core provides the shared backend of the chroniclerstore adapters:
// the SQLite transaction plumbing (BEGIN IMMEDIATE writes serialized by one
// mutex, snapshot reads on pooled connections), the ordered migration runner
// with boot Settings seeding, the immutable shipped-resource index, validation
// helpers, and the private stored-JSON codecs shared by the domain packages.
//
// Every Backend field is fixed before Open returns and never mutated
// afterwards except the Close flag, so concurrent use is race-free.
package core

import (
	"context"
	"database/sql"
	"sync"
	"time"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// Backend owns one opened database plus the immutable open-time configuration.
type Backend struct {
	db       *sql.DB
	writeMu  sync.Mutex // the single logical writer
	clock    func() time.Time
	onCommit func()
	shipped  ShippedIndex
	opened   bool // true once the open sequence (migrations + seeding) finished
	closeMu  sync.Mutex
	closed   bool
	closers  []func() error // extra handles released by Close (lock file, keeper)
}

// Now returns the current UTC timestamp from Options.Clock.
func (b *Backend) Now() time.Time { return b.clock().UTC() }

// Tx is one database transaction handle; statements executed on the same Tx
// observe one consistent view.
type Tx struct {
	B       *Backend
	conn    *sql.Conn
	ctx     context.Context
	mutated bool
}

// MarkMutated records that the transaction performed at least one write; it
// drives the OnCommit counts of S5.
func (t *Tx) MarkMutated() { t.mutated = true }

// Exec, Query and QueryRow run one statement inside the transaction.
func (t *Tx) Exec(query string, args ...any) (sql.Result, error) {
	return t.conn.ExecContext(t.ctx, query, args...)
}

func (t *Tx) Query(query string, args ...any) (*sql.Rows, error) {
	return t.conn.QueryContext(t.ctx, query, args...)
}

func (t *Tx) QueryRow(query string, args ...any) *sql.Row {
	return t.conn.QueryRowContext(t.ctx, query, args...)
}

// Write runs fn inside one BEGIN IMMEDIATE write transaction. Writes are
// serialized per backend, so at most one writer exists at any moment. On
// success with at least one recorded mutation it fires Options.OnCommit after
// the commit and outside the write hold, so a callback can safely re-enter
// the Store. A panic inside fn rolls the transaction back (via the deferred
// ROLLBACK) and is re-panicked; OnCommit never runs for it.
func (b *Backend) Write(ctx context.Context, fn func(*Tx) error) error {
	b.writeMu.Lock()
	defer b.writeMu.Unlock()
	var mutated bool
	err := b.runTx(ctx, "BEGIN IMMEDIATE", fn, &mutated)
	if err != nil {
		return err
	}
	if mutated && b.opened && b.onCommit != nil {
		b.onCommit()
	}
	return nil
}

// Read runs fn inside one read transaction on a pooled connection; every
// statement in fn observes one consistent snapshot. Read transactions never
// fire OnCommit and are always rolled back.
func (b *Backend) Read(ctx context.Context, fn func(*Tx) error) error {
	var unused bool
	return b.runTx(ctx, "BEGIN", fn, &unused)
}

func (b *Backend) runTx(ctx context.Context, begin string, fn func(*Tx) error, mutated *bool) error {
	conn, err := b.db.Conn(ctx)
	if err != nil {
		return err
	}
	tx := &Tx{B: b, conn: conn, ctx: ctx}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
		_ = conn.Close()
	}()
	if _, err := conn.ExecContext(ctx, begin); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	*mutated = tx.mutated
	return nil
}

// Close releases every handle exactly once; it is idempotent. For file-backed
// stores the lock file descriptor is closed (never unlinked), so a subsequent
// OpenSQLite on the same path succeeds.
func (b *Backend) Close() error {
	b.closeMu.Lock()
	defer b.closeMu.Unlock()
	if b.closed {
		return nil
	}
	b.closed = true
	var first error
	if err := b.db.Close(); err != nil && first == nil {
		first = err
	}
	for _, c := range b.closers {
		if err := c(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// ReadErr wraps err into *storespec.ReadError for the given record.
func ReadErr(record storespec.Record, err error) error {
	return &storespec.ReadError{Record: record, Err: err}
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/open.go
package core

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chroniclerstore/schema"
)

// Mode selects the open-time differences between the file-backed and the
// in-memory adapters.
type Mode int

const (
	ModeFile Mode = iota
	ModeMemory
)

// Open finishes opening a Backend over an already-connected database pool:
// it checks PRAGMA user_version before enabling WAL (file mode only), applies
// pending migrations in ascending version order (one transaction per step,
// recording user_version as each step commits), seeds boot Settings on
// brand-new databases, and only then enables OnCommit firing.
func Open(db *sql.DB, opts storespec.Options, mode Mode, closers []func() error) (*Backend, error) {
	clock := opts.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	b := &Backend{
		db:       db,
		clock:    clock,
		onCommit: opts.OnCommit,
		shipped:  NewShippedIndex(opts.Shipped),
		closers:  closers,
	}
	migs := schema.Migrations()
	var cur int
	if err := db.QueryRow("PRAGMA user_version").Scan(&cur); err != nil {
		return nil, err
	}
	if cur > len(migs) {
		return nil, fmt.Errorf("%w: user_version %d exceeds known migrations %d",
			storespec.ErrSchemaTooNew, cur, len(migs))
	}
	brandNew := cur == 0
	if mode == ModeFile {
		var journal string
		if err := db.QueryRow("PRAGMA journal_mode=wal").Scan(&journal); err != nil {
			return nil, err
		}
	}
	for _, m := range migs {
		if m.Version <= cur {
			continue
		}
		if err := b.applyMigration(m); err != nil {
			return nil, err
		}
	}
	if brandNew && len(opts.Shipped.DefaultSettings.Connections) > 0 {
		if err := ValidateSettings(opts.Shipped.DefaultSettings); err != nil {
			return nil, err
		}
		if err := b.Write(context.Background(), func(tx *Tx) error {
			return UpsertSettings(tx, opts.Shipped.DefaultSettings)
		}); err != nil {
			return nil, err
		}
	}
	b.opened = true
	return b, nil
}

// applyMigration runs one schema step inside its own transaction, recording
// the step version in PRAGMA user_version as the transaction commits.
func (b *Backend) applyMigration(m storespec.Migration) error {
	return b.Write(context.Background(), func(tx *Tx) error {
		for _, stmt := range splitSQL(m.SQL) {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
			}
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
			return fmt.Errorf("migration %d (%s): %w", m.Version, m.Name, err)
		}
		return nil
	})
}

// splitSQL splits a DDL script into individual statements. The schema DDL
// never places semicolons inside string literals, so a plain split is exact.
func splitSQL(script string) []string {
	var out []string
	for _, part := range strings.Split(script, ";") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/validate.go
package core

import storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"

// ValidMessageKind reports whether k is one of the five closed Message kinds.
func ValidMessageKind(k storespec.MessageKind) bool {
	switch k {
	case storespec.MessageOpeningNarration, storespec.MessageTypedInput,
		storespec.MessageImpersonateInput, storespec.MessageNarration,
		storespec.MessageEventNarration:
		return true
	}
	return false
}

// IsNarrationKind reports whether a kind empties the dock when written.
func IsNarrationKind(k storespec.MessageKind) bool {
	switch k {
	case storespec.MessageOpeningNarration, storespec.MessageNarration,
		storespec.MessageEventNarration:
		return true
	}
	return false
}

func ValidNarratorMode(m storespec.NarratorMode) bool {
	return m == storespec.ModeNovel || m == storespec.ModeInteractiveFiction
}

func ValidPresetKind(k storespec.PresetKind) bool {
	switch k {
	case storespec.PresetSystem, storespec.PresetQuantifier,
		storespec.PresetImpersonate, storespec.PresetOptions:
		return true
	}
	return false
}

func ValidResponseLength(r storespec.ResponseLength) bool {
	switch r {
	case storespec.LengthFlexible, storespec.LengthShort,
		storespec.LengthModerate, storespec.LengthLong:
		return true
	}
	return false
}

func ValidTextCheckMode(m storespec.TextCheckMode) bool {
	switch m {
	case storespec.TextCheckOff, storespec.TextCheckSpell, storespec.TextCheckSpellGrammar:
		return true
	}
	return false
}

func ValidRole(r storespec.Role) bool {
	switch r {
	case storespec.RoleNarrator, storespec.RoleQuantifier, storespec.RoleOptions,
		storespec.RoleTrigger, storespec.RoleStoryMemory:
		return true
	}
	return false
}

func ValidCallKind(k storespec.CallKind) bool {
	switch k {
	case storespec.CallNarration, storespec.CallImpersonate, storespec.CallEvent,
		storespec.CallQuantifier, storespec.CallOptions, storespec.CallStoryMemory,
		storespec.CallRewrite:
		return true
	}
	return false
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/settings.go
package core

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// storedSettings is the private stored representation of the singleton
// Settings row. Connection names are stored trimmed.
type storedSettings struct {
	Connections  []storedConnection      `json:"connections"`
	Slots        storedSlots             `json:"slots"`
	TextCheck    storedTextCheck         `json:"text_check"`
	Agents       []storedAgent           `json:"agents"`
	ModeDefaults map[string]storedBundle `json:"mode_defaults"`
}

type storedConnection struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Provider          string   `json:"provider"`
	Model             string   `json:"model"`
	APIKey            string   `json:"api_key"`
	BaseURL           string   `json:"base_url"`
	SingleUserMessage bool     `json:"single_user_message"`
	MaxContextTokens  int      `json:"max_context_tokens"`
	MaxHistoryTokens  int      `json:"max_history_tokens"`
	MaxOutputTokens   int      `json:"max_output_tokens"`
	CallTimeoutSecs   int      `json:"call_timeout_secs"`
	ReasoningEffort   string   `json:"reasoning_effort"`
	ProviderOrder     []string `json:"provider_order"`
	PinProviderOrder  bool     `json:"pin_provider_order"`
}

type storedSlots struct {
	Narration   string `json:"narration"`
	Quantifier  string `json:"quantifier"`
	Impersonate string `json:"impersonate,omitempty"`
	Options     string `json:"options,omitempty"`
}

type storedTextCheck struct {
	Mode         string   `json:"mode"`
	IgnoredWords []string `json:"ignored_words"`
}

type storedAgent struct {
	Name      string `json:"name"`
	AgentType string `json:"agent_type"`
	Enabled   bool   `json:"enabled"`
}

func settingsToStored(s storespec.Settings) storedSettings {
	st := storedSettings{
		Slots: storedSlots{
			Narration:   string(s.Slots.Narration),
			Quantifier:  string(s.Slots.Quantifier),
			Impersonate: string(s.Slots.Impersonate),
			Options:     string(s.Slots.Options),
		},
		TextCheck: storedTextCheck{
			Mode:         string(s.TextCheck.Mode),
			IgnoredWords: s.TextCheck.IgnoredWords,
		},
		ModeDefaults: make(map[string]storedBundle, len(s.ModeDefaults)),
	}
	for _, c := range s.Connections {
		st.Connections = append(st.Connections, storedConnection{
			ID:                string(c.ID),
			Name:              strings.TrimSpace(c.Name),
			Provider:          c.Provider,
			Model:             c.Model,
			APIKey:            c.APIKey,
			BaseURL:           c.BaseURL,
			SingleUserMessage: c.SingleUserMessage,
			MaxContextTokens:  c.MaxContextTokens,
			MaxHistoryTokens:  c.MaxHistoryTokens,
			MaxOutputTokens:   c.MaxOutputTokens,
			CallTimeoutSecs:   c.CallTimeoutSecs,
			ReasoningEffort:   c.ReasoningEffort,
			ProviderOrder:     c.ProviderOrder,
			PinProviderOrder:  c.PinProviderOrder,
		})
	}
	for _, a := range s.Agents {
		st.Agents = append(st.Agents, storedAgent{Name: a.Name, AgentType: a.AgentType, Enabled: a.Enabled})
	}
	for m, b := range s.ModeDefaults {
		st.ModeDefaults[string(m)] = storedBundle{
			System:      string(b.System),
			Quantifier:  string(b.Quantifier),
			Impersonate: string(b.Impersonate),
			Options:     string(b.Options),
		}
	}
	return st
}

func storedToSettings(s storedSettings) storespec.Settings {
	out := storespec.Settings{
		Slots: storespec.ConnectionSlots{
			Narration:   storespec.ConnectionID(s.Slots.Narration),
			Quantifier:  storespec.ConnectionID(s.Slots.Quantifier),
			Impersonate: storespec.ConnectionID(s.Slots.Impersonate),
			Options:     storespec.ConnectionID(s.Slots.Options),
		},
		TextCheck: storespec.TextCheck{
			Mode:         storespec.TextCheckMode(s.TextCheck.Mode),
			IgnoredWords: s.TextCheck.IgnoredWords,
		},
		ModeDefaults: make(map[storespec.NarratorMode]storespec.ModePresetBundle, len(s.ModeDefaults)),
	}
	for _, c := range s.Connections {
		out.Connections = append(out.Connections, storespec.Connection{
			ID:                storespec.ConnectionID(c.ID),
			Name:              c.Name,
			Provider:          c.Provider,
			Model:             c.Model,
			APIKey:            c.APIKey,
			BaseURL:           c.BaseURL,
			SingleUserMessage: c.SingleUserMessage,
			MaxContextTokens:  c.MaxContextTokens,
			MaxHistoryTokens:  c.MaxHistoryTokens,
			MaxOutputTokens:   c.MaxOutputTokens,
			CallTimeoutSecs:   c.CallTimeoutSecs,
			ReasoningEffort:   c.ReasoningEffort,
			ProviderOrder:     c.ProviderOrder,
			PinProviderOrder:   c.PinProviderOrder,
		})
	}
	for _, a := range s.Agents {
		out.Agents = append(out.Agents, storespec.Agent{Name: a.Name, AgentType: a.AgentType, Enabled: a.Enabled})
	}
	for m, b := range s.ModeDefaults {
		out.ModeDefaults[storespec.NarratorMode(m)] = storespec.ModePresetBundle{
			System:      storespec.PresetID(b.System),
			Quantifier:  storespec.PresetID(b.Quantifier),
			Impersonate: storespec.PresetID(b.Impersonate),
			Options:     storespec.PresetID(b.Options),
		}
	}
	return out
}

// UpsertSettings writes the singleton Settings row.
func UpsertSettings(tx *Tx, s storespec.Settings) error {
	raw, err := marshalJSON(settingsToStored(s))
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO settings (id, settings_json) VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET settings_json = excluded.settings_json`, raw)
	return err
}

// LoadSettings returns the singleton row; ok is false when the row is absent.
func LoadSettings(tx *Tx) (storespec.Settings, bool, error) {
	var raw string
	err := tx.QueryRow(`SELECT settings_json FROM settings WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.Settings{}, false, nil
	}
	if err != nil {
		return storespec.Settings{}, false, err
	}
	var st storedSettings
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return storespec.Settings{}, false, err
	}
	return storedToSettings(st), true, nil
}

// ValidateSettings enforces the S17 validation rules.
func ValidateSettings(s storespec.Settings) error {
	if len(s.Connections) == 0 {
		return storespec.ErrInvalidInput
	}
	ids := make(map[storespec.ConnectionID]bool, len(s.Connections))
	names := make(map[string]bool, len(s.Connections))
	for _, c := range s.Connections {
		if c.ID == "" {
			return storespec.ErrInvalidInput
		}
		if ids[c.ID] {
			return storespec.ErrInvalidInput
		}
		ids[c.ID] = true
		name := strings.TrimSpace(c.Name)
		if name == "" {
			return storespec.ErrInvalidInput
		}
		lower := strings.ToLower(name)
		if names[lower] {
			return storespec.ErrDuplicateName
		}
		names[lower] = true
	}
	if !ids[s.Slots.Narration] {
		return storespec.ErrInvalidInput
	}
	if !ids[s.Slots.Quantifier] {
		return storespec.ErrInvalidInput
	}
	if s.Slots.Impersonate != "" && !ids[s.Slots.Impersonate] {
		return storespec.ErrInvalidInput
	}
	if s.Slots.Options != "" && !ids[s.Slots.Options] {
		return storespec.ErrInvalidInput
	}
	if s.TextCheck.Mode != "" && !ValidTextCheckMode(s.TextCheck.Mode) {
		return storespec.ErrInvalidInput
	}
	return nil
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/codec.go
package core

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// marshalJSON is the single JSON encode helper for stored sections.
func marshalJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// ---- generic string-slice and map converters ----

func toStrings[T ~string](s []T) []string {
	if s == nil {
		return nil
	}
	out := make([]string, len(s))
	for i, v := range s {
		out[i] = string(v)
	}
	return out
}

func fromStrings[T ~string](s []string) []T {
	if s == nil {
		return nil
	}
	out := make([]T, len(s))
	for i, v := range s {
		out[i] = T(v)
	}
	return out
}

func mapToStrings[K ~string, V ~string](m map[K]V) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[string(k)] = string(v)
	}
	return out
}

func mapFromStrings[K ~string, V ~string](m map[string]string) map[K]V {
	if m == nil {
		return nil
	}
	out := make(map[K]V, len(m))
	for k, v := range m {
		out[K(k)] = V(v)
	}
	return out
}

// ---- Worlds ----

type storedWorldMeta struct {
	Key               string          `json:"key"`
	Name              string          `json:"name"`
	Description       string          `json:"description"`
	GlobalRules       []string        `json:"global_rules"`
	DefaultRoomImage  string          `json:"default_room_image"`
	Scenarios         []storedScenario `json:"scenarios"`
	DefaultScenarioID string          `json:"default_scenario_id"`
	NarratorMode      string          `json:"narrator_mode"`
	Perspective       string          `json:"perspective"`
	Tense             string          `json:"tense"`
	OptionsAlwaysOn   bool            `json:"options_always_on"`
	Map               storedMap       `json:"map"`
}

type storedScenario struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	StartingRoomID string   `json:"starting_room_id"`
	Text           string   `json:"text"`
	Characters     []string `json:"characters"`
	FiredTriggers  []string `json:"fired_triggers"`
	Objective      string   `json:"objective"`
}

type storedMap struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Regions []storedRegion `json:"regions"`
}

type storedRegion struct {
	ID    string       `json:"id"`
	Name  string       `json:"name"`
	Rooms []storedRoom `json:"rooms"`
}

type storedRoom struct {
	ID                    string            `json:"id"`
	Name                  string            `json:"name"`
	Description           string            `json:"description"`
	Exits                 map[string]string `json:"exits"`
	NavigationDescription string            `json:"navigation_description"`
	Items                 []string          `json:"items"`
	ImagePath             string            `json:"image_path"`
	RegionID              string            `json:"region_id"`
}

type storedTrigger struct {
	Key         string             `json:"key"`
	CharacterID string             `json:"character_id"`
	Requirement *storedTriggerReq  `json:"requirement,omitempty"`
	Narration   *storedTriggerNarr `json:"narration,omitempty"`
	Repeat      bool               `json:"repeat"`
	RoomID      string             `json:"room_id"`
	RegionID    string             `json:"region_id"`
	Loads       storedTriggerLoads `json:"loads"`
	Objective   string             `json:"objective"`
	After       *int               `json:"after,omitempty"`
}

type storedTriggerReq struct {
	Operator  string `json:"operator"`
	Threshold int    `json:"threshold"`
}

type storedTriggerNarr struct {
	Name      string `json:"name"`
	Direction string `json:"direction"`
}

type storedTriggerLoads struct {
	Characters []string `json:"characters"`
	Lore       []string `json:"lore"`
}

type storedLorebook struct {
	CharacterModes []storedCharLoadRule `json:"character_modes"`
	Entries        []storedLoreEntry    `json:"entries"`
}

type storedCharLoadRule struct {
	CharacterID string   `json:"character_id"`
	Mode        string   `json:"mode"`
	Keys        []string `json:"keys"`
}

type storedLoreEntry struct {
	Key  string   `json:"key"`
	Name string   `json:"name"`
	Text string   `json:"text"`
	Mode string   `json:"mode"`
	Keys []string `json:"keys"`
}

type storedObjective struct {
	Key       string `json:"key"`
	Direction string `json:"direction"`
	DoneWhen  string `json:"done_when"`
	DoneBy    string `json:"done_by"`
}

func mapToStored(m storespec.Map) storedMap {
	st := storedMap{ID: m.ID, Name: m.Name}
	for _, r := range m.Regions {
		sr := storedRegion{ID: r.ID, Name: r.Name}
		for _, room := range r.Rooms {
			sr.Rooms = append(sr.Rooms, storedRoom{
				ID:                    string(room.ID),
				Name:                  room.Name,
				Description:           room.Description,
				Exits:                 mapToStrings(room.Exits),
				NavigationDescription: room.NavigationDescription,
				Items:                 room.Items,
				ImagePath:             room.ImagePath,
				RegionID:              string(room.RegionID),
			})
		}
		st.Regions = append(st.Regions, sr)
	}
	return st
}

func storedToMap(s storedMap) storespec.Map {
	m := storespec.Map{ID: s.ID, Name: s.Name}
	for _, r := range s.Regions {
		sr := storespec.Region{ID: storespec.RegionID(r.ID), Name: r.Name}
		for _, room := range r.Rooms {
			sr.Rooms = append(sr.Rooms, storespec.Room{
				ID:                    storespec.RoomID(room.ID),
				Name:                  room.Name,
				Description:           room.Description,
				Exits:                 mapFromStrings[storespec.RoomID, storespec.RoomID](room.Exits),
				NavigationDescription: room.NavigationDescription,
				Items:                 room.Items,
				ImagePath:             room.ImagePath,
				RegionID:              storespec.RegionID(room.RegionID),
			})
		}
		m.Regions = append(m.Regions, sr)
	}
	return m
}

func scenarioToStored(s storespec.Scenario) storedScenario {
	return storedScenario{
		ID:             string(s.ID),
		Name:           s.Name,
		Description:    s.Description,
		StartingRoomID: string(s.StartingRoomID),
		Text:           s.Text,
		Characters:     toStrings(s.Characters),
		FiredTriggers:  toStrings(s.FiredTriggers),
		Objective:      string(s.Objective),
	}
}

func storedToScenario(s storedScenario) storespec.Scenario {
	return storespec.Scenario{
		ID:             storespec.ScenarioID(s.ID),
		Name:           s.Name,
		Description:    s.Description,
		StartingRoomID: storespec.RoomID(s.StartingRoomID),
		Text:           s.Text,
		Characters:     fromStrings[storespec.CharacterID](s.Characters),
		FiredTriggers:  fromStrings[storespec.TriggerKey](s.FiredTriggers),
		Objective:      storespec.ObjectiveKey(s.Objective),
	}
}

func worldMetaToStored(m storespec.WorldMeta) storedWorldMeta {
	st := storedWorldMeta{
		Key:               string(m.Key),
		Name:              m.Name,
		Description:       m.Description,
		GlobalRules:       m.GlobalRules,
		DefaultRoomImage:  m.DefaultRoomImage,
		DefaultScenarioID: string(m.DefaultScenarioID),
		NarratorMode:      string(m.NarratorMode),
		Perspective:       string(m.Perspective),
		Tense:             string(m.Tense),
		OptionsAlwaysOn:   m.OptionsAlwaysOn,
		Map:               mapToStored(m.Map),
	}
	for _, sc := range m.Scenarios {
		st.Scenarios = append(st.Scenarios, scenarioToStored(sc))
	}
	return st
}

func storedToWorldMeta(s storedWorldMeta) storespec.WorldMeta {
	m := storespec.WorldMeta{
		Key:               storespec.WorldKey(s.Key),
		Name:              s.Name,
		Description:       s.Description,
		GlobalRules:       s.GlobalRules,
		DefaultRoomImage:  s.DefaultRoomImage,
		DefaultScenarioID: storespec.ScenarioID(s.DefaultScenarioID),
		NarratorMode:      storespec.NarratorMode(s.NarratorMode),
		Perspective:       storespec.Perspective(s.Perspective),
		Tense:             storespec.Tense(s.Tense),
		OptionsAlwaysOn:   s.OptionsAlwaysOn,
		Map:               storedToMap(s.Map),
	}
	for _, sc := range s.Scenarios {
		m.Scenarios = append(m.Scenarios, storedToScenario(sc))
	}
	return m
}

func triggersToStored(ts []storespec.Trigger) []storedTrigger {
	if ts == nil {
		return nil
	}
	out := make([]storedTrigger, len(ts))
	for i, t := range ts {
		st := storedTrigger{
			Key:         string(t.Key),
			CharacterID: string(t.CharacterID),
			Repeat:      t.Repeat,
			RoomID:      string(t.RoomID),
			RegionID:    string(t.RegionID),
			Loads: storedTriggerLoads{
				Characters: toStrings(t.Loads.Characters),
				Lore:       toStrings(t.Loads.Lore),
			},
			Objective: string(t.Objective),
			After:     t.After,
		}
		if t.Requirement != nil {
			st.Requirement = &storedTriggerReq{Operator: string(t.Requirement.Operator), Threshold: t.Requirement.Threshold}
		}
		if t.Narration != nil {
			st.Narration = &storedTriggerNarr{Name: t.Narration.Name, Direction: t.Narration.Direction}
		}
		out[i] = st
	}
	return out
}

func storedToTriggers(ts []storedTrigger) []storespec.Trigger {
	if ts == nil {
		return nil
	}
	out := make([]storespec.Trigger, len(ts))
	for i, t := range ts {
		tr := storespec.Trigger{
			Key:         storespec.TriggerKey(t.Key),
			CharacterID: storespec.CharacterID(t.CharacterID),
			Repeat:      t.Repeat,
			RoomID:      storespec.RoomID(t.RoomID),
			RegionID:    storespec.RegionID(t.RegionID),
			Loads: storespec.TriggerLoads{
				Characters: fromStrings[storespec.CharacterID](t.Loads.Characters),
				Lore:       fromStrings[storespec.LoreKey](t.Loads.Lore),
			},
			Objective: storespec.ObjectiveKey(t.Objective),
			After:     t.After,
		}
		if t.Requirement != nil {
			tr.Requirement = &storespec.TriggerRequirement{
				Operator:  storespec.RequirementOperator(t.Requirement.Operator),
				Threshold: t.Requirement.Threshold,
			}
		}
		if t.Narration != nil {
			tr.Narration = &storespec.TriggerNarration{Name: t.Narration.Name, Direction: t.Narration.Direction}
		}
		out[i] = tr
	}
	return out
}

// lorebookToStored normalizes nil sections to empty so a fresh World's
// lorebook starts as {"character_modes":[],"entries":[]}.
func lorebookToStored(l storespec.Lorebook) storedLorebook {
	st := storedLorebook{CharacterModes: []storedCharLoadRule{}, Entries: []storedLoreEntry{}}
	for _, r := range l.CharacterModes {
		st.CharacterModes = append(st.CharacterModes, storedCharLoadRule{
			CharacterID: string(r.CharacterID),
			Mode:        string(r.Mode),
			Keys:        toStrings(r.Keys),
		})
	}
	for _, e := range l.Entries {
		st.Entries = append(st.Entries, storedLoreEntry{
			Key: string(e.Key), Name: e.Name, Text: e.Text,
			Mode: string(e.Mode), Keys: toStrings(e.Keys),
		})
	}
	return st
}

func storedToLorebook(s storedLorebook) storespec.Lorebook {
	var l storespec.Lorebook
	for _, r := range s.CharacterModes {
		l.CharacterModes = append(l.CharacterModes, storespec.CharacterLoadRule{
			CharacterID: storespec.CharacterID(r.CharacterID),
			Mode:        storespec.LoadingMode(r.Mode),
			Keys:        fromStrings[string](r.Keys),
		})
	}
	for _, e := range s.Entries {
		l.Entries = append(l.Entries, storespec.LoreEntry{
			Key: storespec.LoreKey(e.Key), Name: e.Name, Text: e.Text,
			Mode: storespec.LoadingMode(e.Mode), Keys: fromStrings[string](e.Keys),
		})
	}
	return l
}

func objectivesToStored(os []storespec.Objective) []storedObjective {
	if os == nil {
		return nil
	}
	out := make([]storedObjective, len(os))
	for i, o := range os {
		out[i] = storedObjective{Key: string(o.Key), Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: string(o.DoneBy)}
	}
	return out
}

func storedToObjectives(os []storedObjective) []storespec.Objective {
	if os == nil {
		return nil
	}
	out := make([]storespec.Objective, len(os))
	for i, o := range os {
		out[i] = storespec.Objective{
			Key:       storespec.ObjectiveKey(o.Key),
			Direction: o.Direction,
			DoneWhen:  o.DoneWhen,
			DoneBy:    storespec.TriggerKey(o.DoneBy),
		}
	}
	return out
}

// EncodeWorldMeta encodes the metadata + scenarios + map section.
func EncodeWorldMeta(m storespec.WorldMeta) (string, error) { return marshalJSON(worldMetaToStored(m)) }

func EncodeTriggers(ts []storespec.Trigger) (string, error) { return marshalJSON(triggersToStored(ts)) }

func EncodeLorebook(l storespec.Lorebook) (string, error) { return marshalJSON(lorebookToStored(l)) }

func EncodeObjectives(os []storespec.Objective) (string, error) {
	return marshalJSON(objectivesToStored(os))
}

// EncodeWorldSections encodes triggers, lorebook and objectives of one World.
func EncodeWorldSections(w storespec.World) (string, string, string, error) {
	t, err := EncodeTriggers(w.Triggers)
	if err != nil {
		return "", "", "", err
	}
	l, err := EncodeLorebook(w.Lorebook)
	if err != nil {
		return "", "", "", err
	}
	o, err := EncodeObjectives(w.Objectives)
	if err != nil {
		return "", "", "", err
	}
	return t, l, o, nil
}

// AssembleWorld decodes the four stored World sections into a World.
func AssembleWorld(metaRaw, trigRaw, loreRaw, objRaw string) (storespec.World, error) {
	var meta storedWorldMeta
	if err := json.Unmarshal([]byte(metaRaw), &meta); err != nil {
		return storespec.World{}, err
	}
	var trig []storedTrigger
	if err := json.Unmarshal([]byte(trigRaw), &trig); err != nil {
		return storespec.World{}, err
	}
	var lore storedLorebook
	if err := json.Unmarshal([]byte(loreRaw), &lore); err != nil {
		return storespec.World{}, err
	}
	var obj []storedObjective
	if err := json.Unmarshal([]byte(objRaw), &obj); err != nil {
		return storespec.World{}, err
	}
	return storespec.World{
		WorldMeta:  storedToWorldMeta(meta),
		Triggers:   storedToTriggers(trig),
		Lorebook:   storedToLorebook(lore),
		Objectives: storedToObjectives(obj),
	}, nil
}

// CloneWorld deep-copies w by round-tripping it through the stored codecs.
func CloneWorld(w storespec.World) storespec.World {
	meta, _ := EncodeWorldMeta(w.WorldMeta)
	t, l, o, _ := EncodeWorldSections(w)
	out, err := AssembleWorld(meta, t, l, o)
	if err != nil {
		return w
	}
	return out
}

// ---- Character / Persona cards ----

type storedCardSheet struct {
	Name            string               `json:"name"`
	Description     string               `json:"description"`
	Personality     string               `json:"personality"`
	Scenario        string               `json:"scenario"`
	Secrets         string               `json:"secrets"`
	ExampleDialogue string               `json:"example_dialogue"`
	Inventory       []string             `json:"inventory"`
	Relationships   []storedRelationship `json:"relationships"`
	ProfileImage    string               `json:"profile_image"`
	HeadshotImage   string               `json:"headshot_image"`
}

type storedRelationship struct {
	With   string `json:"with"`
	Static string `json:"static"`
}

func cardSheetToStored(c storespec.CardSheet) storedCardSheet {
	st := storedCardSheet{
		Name:            c.Name,
		Description:     c.Description,
		Personality:     c.Personality,
		Scenario:        c.Scenario,
		Secrets:         c.Secrets,
		ExampleDialogue: c.ExampleDialogue,
		Inventory:       c.Inventory,
		ProfileImage:    c.ProfileImage,
		HeadshotImage:   c.HeadshotImage,
	}
	for _, r := range c.Relationships {
		st.Relationships = append(st.Relationships, storedRelationship{With: string(r.With), Static: r.Static})
	}
	return st
}

func storedToCardSheet(s storedCardSheet) storespec.CardSheet {
	c := storespec.CardSheet{
		Name:            s.Name,
		Description:     s.Description,
		Personality:     s.Personality,
		Scenario:        s.Scenario,
		Secrets:         s.Secrets,
		ExampleDialogue: s.ExampleDialogue,
		Inventory:       s.Inventory,
		ProfileImage:    s.ProfileImage,
		HeadshotImage:   s.HeadshotImage,
	}
	for _, r := range s.Relationships {
		c.Relationships = append(c.Relationships, storespec.Relationship{With: storespec.CharacterID(r.With), Static: r.Static})
	}
	return c
}

func EncodeCardSheet(c storespec.CardSheet) (string, error) { return marshalJSON(cardSheetToStored(c)) }

func DecodeCardSheet(raw string) (storespec.CardSheet, error) {
	var st storedCardSheet
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return storespec.CardSheet{}, err
	}
	return storedToCardSheet(st), nil
}

// CloneCharacter deep-copies a shipped Character.
func CloneCharacter(c storespec.Character) storespec.Character {
	raw, err := EncodeCardSheet(c.CardSheet)
	if err != nil {
		return c
	}
	sheet, err := DecodeCardSheet(raw)
	if err != nil {
		return c
	}
	return storespec.Character{WorldKey: c.WorldKey, ID: c.ID, CardSheet: sheet}
}

// ClonePersona deep-copies a shipped Persona.
func ClonePersona(p storespec.Persona) storespec.Persona {
	raw, err := EncodeCardSheet(p.CardSheet)
	if err != nil {
		return p
	}
	sheet, err := DecodeCardSheet(raw)
	if err != nil {
		return p
	}
	return storespec.Persona{Key: p.Key, WorldKey: p.WorldKey, CardSheet: sheet}
}

// ---- Presets ----

type storedPreset struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Kind           string   `json:"kind"`
	Role           string   `json:"role"`
	Instructions   string   `json:"instructions"`
	WritingStyle   string   `json:"writing_style"`
	OutputFormat   string   `json:"output_format"`
	AllowedModes   []string `json:"allowed_modes"`
	IsDefault      bool     `json:"is_default"`
	OptionCount    *int     `json:"option_count,omitempty"`
	ResponseLength string   `json:"response_length"`
}

func presetToStored(p storespec.Preset) storedPreset {
	return storedPreset{
		ID:             string(p.ID),
		Name:           p.Name,
		Kind:           string(p.Kind),
		Role:           p.Role,
		Instructions:   p.Instructions,
		WritingStyle:   p.WritingStyle,
		OutputFormat:   p.OutputFormat,
		AllowedModes:   toStrings(p.AllowedModes),
		IsDefault:      p.IsDefault,
		OptionCount:    p.OptionCount,
		ResponseLength: string(p.ResponseLength),
	}
}

func storedToPreset(s storedPreset) storespec.Preset {
	return storespec.Preset{
		ID:             storespec.PresetID(s.ID),
		Name:           s.Name,
		Kind:           storespec.PresetKind(s.Kind),
		Role:           s.Role,
		Instructions:   s.Instructions,
		WritingStyle:   s.WritingStyle,
		OutputFormat:   s.OutputFormat,
		AllowedModes:   fromStrings[storespec.NarratorMode](s.AllowedModes),
		IsDefault:      s.IsDefault,
		OptionCount:    s.OptionCount,
		ResponseLength: storespec.ResponseLength(s.ResponseLength),
	}
}

func EncodePreset(p storespec.Preset) (string, error) { return marshalJSON(presetToStored(p)) }

func DecodePreset(raw string) (storespec.Preset, error) {
	var st storedPreset
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return storespec.Preset{}, err
	}
	return storedToPreset(st), nil
}

// ClonePreset deep-copies a shipped preset.
func ClonePreset(p storespec.Preset) storespec.Preset {
	raw, err := EncodePreset(p)
	if err != nil {
		return p
	}
	out, err := DecodePreset(raw)
	if err != nil {
		return p
	}
	return out
}

// ---- Game settings ----

type storedBundle struct {
	System      string `json:"system"`
	Quantifier  string `json:"quantifier"`
	Impersonate string `json:"impersonate"`
	Options     string `json:"options"`
}

type storedGameSettings struct {
	NarratorMode    string       `json:"narrator_mode"`
	Perspective     string       `json:"perspective"`
	Tense           string       `json:"tense"`
	Presets         storedBundle `json:"presets"`
	OptionsAlwaysOn bool         `json:"options_always_on"`
	AuthorsNote     string       `json:"authors_note"`
}

func EncodeGameSettings(s storespec.GameSettings) (string, error) {
	return marshalJSON(storedGameSettings{
		NarratorMode: string(s.NarratorMode),
		Perspective:  string(s.Perspective),
		Tense:        string(s.Tense),
		Presets: storedBundle{
			System:      string(s.Presets.System),
			Quantifier:  string(s.Presets.Quantifier),
			Impersonate: string(s.Presets.Impersonate),
			Options:     string(s.Presets.Options),
		},
		OptionsAlwaysOn: s.OptionsAlwaysOn,
		AuthorsNote:     s.AuthorsNote,
	})
}

func DecodeGameSettings(raw string) (storespec.GameSettings, error) {
	var st storedGameSettings
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return storespec.GameSettings{}, err
	}
	return storespec.GameSettings{
		NarratorMode: storespec.NarratorMode(st.NarratorMode),
		Perspective:  storespec.Perspective(st.Perspective),
		Tense:        storespec.Tense(st.Tense),
		Presets: storespec.ModePresetBundle{
			System:      storespec.PresetID(st.Presets.System),
			Quantifier:  storespec.PresetID(st.Presets.Quantifier),
			Impersonate: storespec.PresetID(st.Presets.Impersonate),
			Options:     storespec.PresetID(st.Presets.Options),
		},
		OptionsAlwaysOn: st.OptionsAlwaysOn,
		AuthorsNote:     st.AuthorsNote,
	}, nil
}

// ---- Event records ----

type storedEventRecord struct {
	TriggerKey string `json:"trigger_key"`
	Name       string `json:"name"`
	Direction  string `json:"direction"`
}

// EventRecordJSON encodes an event record for a nullable column.
func EventRecordJSON(e *storespec.EventRecord) (*string, error) {
	if e == nil {
		return nil, nil
	}
	raw, err := marshalJSON(storedEventRecord{
		TriggerKey: string(e.TriggerKey),
		Name:       e.Name,
		Direction:  e.Direction,
	})
	if err != nil {
		return nil, err
	}
	return &raw, nil
}

// ParseEventRecord decodes a nullable event record column value.
func ParseEventRecord(ns sql.NullString) (*storespec.EventRecord, error) {
	if !ns.Valid || strings.TrimSpace(ns.String) == "" {
		return nil, nil
	}
	var st storedEventRecord
	if err := json.Unmarshal([]byte(ns.String), &st); err != nil {
		return nil, err
	}
	return &storespec.EventRecord{
		TriggerKey: storespec.TriggerKey(st.TriggerKey),
		Name:       st.Name,
		Direction:  st.Direction,
	}, nil
}

// ---- Swipe state ----

type storedSwipeState struct {
	CurrentRoomID     string                     `json:"current_room_id"`
	AddedRooms        map[string]storedAddedRoom `json:"added_rooms"`
	PlayerChosenRoom  bool                       `json:"player_chosen_room"`
	CharactersPresent []string                   `json:"characters_present"`
	Encounters        map[string]storedEncounter `json:"encounters"`
	FiredTriggers     []string                   `json:"fired_triggers"`
	LoadedEntries     storedLoadedEntries        `json:"loaded_entries"`
	ObjectiveProgress storedObjectiveProgress    `json:"objective_progress"`
}

type storedAddedRoom struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	RegionID    string `json:"region_id"`
}

type storedEncounter struct {
	TimesMet         int  `json:"times_met"`
	CurrentlyMeeting bool `json:"currently_meeting"`
}

type storedLoadedEntries struct {
	Characters map[string]int64 `json:"characters"`
	Lore       map[string]int64 `json:"lore"`
}

type storedObjectiveProgress struct {
	Done           bool   `json:"done"`
	CurrentKey     string `json:"current_key"`
	NarrationCount int    `json:"narration_count"`
}

func swipeStateToStored(s storespec.SwipeState) storedSwipeState {
	st := storedSwipeState{
		CurrentRoomID:    string(s.CurrentRoomID),
		AddedRooms:       make(map[string]storedAddedRoom, len(s.AddedRooms)),
		PlayerChosenRoom: s.PlayerChosenRoom,
		CharactersPresent: toStrings(s.CharactersPresent),
		Encounters:       make(map[string]storedEncounter, len(s.Encounters)),
		FiredTriggers:    toStrings(s.FiredTriggers),
		LoadedEntries: storedLoadedEntries{
			Characters: make(map[string]int64, len(s.LoadedEntries.Characters)),
			Lore:       make(map[string]int64, len(s.LoadedEntries.Lore)),
		},
		ObjectiveProgress: storedObjectiveProgress{
			Done:           s.ObjectiveProgress.Done,
			CurrentKey:     string(s.ObjectiveProgress.CurrentKey),
			NarrationCount: s.ObjectiveProgress.NarrationCount,
		},
	}
	for k, v := range s.AddedRooms {
		st.AddedRooms[string(k)] = storedAddedRoom{
			ID:          string(v.ID),
			Name:        v.Name,
			Description: v.Description,
			RegionID:    string(v.RegionID),
		}
	}
	for k, v := range s.Encounters {
		st.Encounters[string(k)] = storedEncounter{TimesMet: v.TimesMet, CurrentlyMeeting: v.CurrentlyMeeting}
	}
	for k, v := range s.LoadedEntries.Characters {
		st.LoadedEntries.Characters[string(k)] = int64(v)
	}
	for k, v := range s.LoadedEntries.Lore {
		st.LoadedEntries.Lore[string(k)] = int64(v)
	}
	// Normalize empty collections so stored state never carries nulls.
	if st.CharactersPresent == nil {
		st.CharactersPresent = []string{}
	}
	if st.FiredTriggers == nil {
		st.FiredTriggers = []string{}
	}
	return st
}

func storedToSwipeState(s storedSwipeState) storespec.SwipeState {
	state := storespec.SwipeState{
		CurrentRoomID:    storespec.RoomID(s.CurrentRoomID),
		PlayerChosenRoom: s.PlayerChosenRoom,
		CharactersPresent: fromStrings[storespec.CharacterID](s.CharactersPresent),
		FiredTriggers:    fromStrings[storespec.TriggerKey](s.FiredTriggers),
		AddedRooms:       make(map[storespec.RoomID]storespec.AddedRoom, len(s.AddedRooms)),
		Encounters:       make(map[storespec.CharacterID]storespec.Encounter, len(s.Encounters)),
		ObjectiveProgress: storespec.ObjectiveProgress{
			Done:           s.ObjectiveProgress.Done,
			CurrentKey:     storespec.ObjectiveKey(s.ObjectiveProgress.CurrentKey),
			NarrationCount: s.ObjectiveProgress.NarrationCount,
		},
	}
	state.LoadedEntries.Characters = make(map[storespec.CharacterID]storespec.MessageID, len(s.LoadedEntries.Characters))
	state.LoadedEntries.Lore = make(map[storespec.LoreKey]storespec.MessageID, len(s.LoadedEntries.Lore))
	for k, v := range s.AddedRooms {
		state.AddedRooms[storespec.RoomID(k)] = storespec.AddedRoom{
			ID:          storespec.RoomID(v.ID),
			Name:        v.Name,
			Description: v.Description,
			RegionID:    storespec.RegionID(v.RegionID),
		}
	}
	for k, v := range s.Encounters {
		state.Encounters[storespec.CharacterID(k)] = storespec.Encounter{TimesMet: v.TimesMet, CurrentlyMeeting: v.CurrentlyMeeting}
	}
	for k, v := range s.LoadedEntries.Characters {
		state.LoadedEntries.Characters[storespec.CharacterID(k)] = storespec.MessageID(v)
	}
	for k, v := range s.LoadedEntries.Lore {
		state.LoadedEntries.Lore[storespec.LoreKey(k)] = storespec.MessageID(v)
	}
	if state.CharactersPresent == nil {
		state.CharactersPresent = []storespec.CharacterID{}
	}
	if state.FiredTriggers == nil {
		state.FiredTriggers = []storespec.TriggerKey{}
	}
	return state
}

func EncodeSwipeState(s storespec.SwipeState) (string, error) { return marshalJSON(swipeStateToStored(s)) }

// DecodeSwipeState decodes a stored state JSON; empty or null values are
// treated as a missing Swipe state (an error the caller wraps in a ReadError).
func DecodeSwipeState(raw string) (storespec.SwipeState, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return storespec.SwipeState{}, errors.New("missing swipe state")
	}
	var st storedSwipeState
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return storespec.SwipeState{}, err
	}
	return storedToSwipeState(st), nil
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/shipped.go
package core

import (
	"sort"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

type charRef struct {
	World string
	ID    string
}

// ShippedIndex is the immutable index of read-only shipped resources built
// once at open. Values are shared pointers into Options.Shipped and are never
// mutated; every read out of the index deep-copies through the codecs.
type ShippedIndex struct {
	worlds     map[string]*storespec.World
	characters map[charRef]*storespec.Character
	personas   map[string]*storespec.Persona
	presets    map[string]*storespec.Preset
}

// NewShippedIndex indexes the shipped resources. It never copies the data;
// it only records pointers into the caller's slices, which the store treats
// as read-only for its lifetime.
func NewShippedIndex(s storespec.Shipped) ShippedIndex {
	ix := ShippedIndex{
		worlds:     map[string]*storespec.World{},
		characters: map[charRef]*storespec.Character{},
		personas:   map[string]*storespec.Persona{},
		presets:    map[string]*storespec.Preset{},
	}
	for i := range s.Worlds {
		w := &s.Worlds[i]
		ix.worlds[string(w.WorldMeta.Key)] = w
	}
	for i := range s.Characters {
		c := &s.Characters[i]
		ix.characters[charRef{string(c.WorldKey), string(c.ID)}] = c
	}
	for i := range s.Personas {
		p := &s.Personas[i]
		ix.personas[string(p.Key)] = p
	}
	for i := range s.Presets {
		p := &s.Presets[i]
		ix.presets[string(p.ID)] = p
	}
	return ix
}

func (ix ShippedIndex) ShippedWorld(key storespec.WorldKey) *storespec.World {
	return ix.worlds[string(key)]
}

func (ix ShippedIndex) ShippedCharacter(w storespec.WorldKey, id storespec.CharacterID) *storespec.Character {
	return ix.characters[charRef{string(w), string(id)}]
}

func (ix ShippedIndex) ShippedPersona(key storespec.PersonaKey) *storespec.Persona {
	return ix.personas[string(key)]
}

func (ix ShippedIndex) ShippedPreset(id storespec.PresetID) *storespec.Preset {
	return ix.presets[string(id)]
}

// AllShippedWorlds lists shipped Worlds sorted by key.
func (ix ShippedIndex) AllShippedWorlds() []*storespec.World {
	out := make([]*storespec.World, 0, len(ix.worlds))
	for _, w := range ix.worlds {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].WorldMeta.Key < out[j].WorldMeta.Key })
	return out
}

// AllShippedCharacters lists the shipped Characters of one World sorted by ID.
func (ix ShippedIndex) AllShippedCharacters(w storespec.WorldKey) []*storespec.Character {
	var out []*storespec.Character
	for _, c := range ix.characters {
		if c.WorldKey == w {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// AllShippedPersonas lists all shipped Personas sorted by key.
func (ix ShippedIndex) AllShippedPersonas() []*storespec.Persona {
	out := make([]*storespec.Persona, 0, len(ix.personas))
	for _, p := range ix.personas {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// AllShippedPresets lists shipped presets sorted by ID.
func (ix ShippedIndex) AllShippedPresets() []*storespec.Preset {
	out := make([]*storespec.Preset, 0, len(ix.presets))
	for _, p := range ix.presets {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
```

```go
// file: internal/adapters/storage/chroniclerstore/core/gameio.go
package core

import (
	"database/sql"
	"errors"
	"time"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

// GameExists reports whether a Game row with the given ID exists.
func GameExists(tx *Tx, id storespec.GameID) (bool, error) {
	var one int
	err := tx.QueryRow(`SELECT 1 FROM games WHERE id = ?`, int64(id)).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// ScanGame decodes one games row (fixed column order) into a Game.
func ScanGame(scan func(dest ...any) error) (storespec.Game, error) {
	var id, createdNs, updatedNs int64
	var worldKey, personaKey, name, displayName, settingsRaw string
	var failureLine, failureRaw sql.NullString
	if err := scan(&id, &worldKey, &personaKey, &name, &displayName,
		&createdNs, &updatedNs, &settingsRaw, &failureLine, &failureRaw); err != nil {
		return storespec.Game{}, err
	}
	settings, err := DecodeGameSettings(settingsRaw)
	if err != nil {
		return storespec.Game{}, err
	}
	g := storespec.Game{
		ID:          storespec.GameID(id),
		WorldKey:    storespec.WorldKey(worldKey),
		PersonaKey:  storespec.PersonaKey(personaKey),
		Name:        name,
		DisplayName: displayName,
		CreatedAt:   time.Unix(0, createdNs).UTC(),
		UpdatedAt:   time.Unix(0, updatedNs).UTC(),
		Settings:    settings,
	}
	if failureLine.Valid {
		g.Failure = &storespec.FailureLine{Line: failureLine.String, Raw: failureRaw.String}
	}
	return g, nil
}

// LoadGame returns the Game record; ok is false when absent. An undecodable
// settings payload yields *ReadError{RecordGame}.
func LoadGame(tx *Tx, id storespec.GameID) (storespec.Game, bool, error) {
	g, err := ScanGame(tx.QueryRow(
		`SELECT id, world_key, persona_key, name, display_name, created_ns, updated_ns,
		        settings_json, failure_line, failure_raw
		 FROM games WHERE id = ?`, int64(id)).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.Game{}, false, nil
	}
	if err != nil {
		return storespec.Game{}, false, ReadErr(storespec.RecordGame, err)
	}
	return g, true, nil
}

// InsertSwipe appends one Swipe row at the given index.
func InsertSwipe(tx *Tx, messageID int64, index int, sw storespec.NewSwipe) error {
	stateRaw, err := EncodeSwipeState(sw.State)
	if err != nil {
		return err
	}
	ev, err := EventRecordJSON(sw.EventRecord)
	if err != nil {
		return err
	}
	var evArg any
	if ev != nil {
		evArg = *ev
	}
	_, err = tx.Exec(`INSERT INTO swipes
		(message_id, idx, text, event_record_json, guide_direction, impersonate_direction, state_json)
		VALUES (?,?,?,?,?,?,?)`,
		messageID, index, sw.Text, evArg, sw.GuideDirection, sw.ImpersonateDirection, stateRaw)
	return err
}

// InsertMessage inserts one Message with its Swipes and active index, and
// returns the new MessageID.
func InsertMessage(tx *Tx, gameID storespec.GameID, kind storespec.MessageKind,
	at time.Time, activeIndex int, swipes []storespec.NewSwipe) (storespec.MessageID, error) {
	res, err := tx.Exec(`INSERT INTO messages (game_id, kind, ts_ns, active_swipe_index) VALUES (?,?,?,?)`,
		int64(gameID), string(kind), at.UTC().UnixNano(), activeIndex)
	if err != nil {
		return 0, err
	}
	mid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	for i, sw := range swipes {
		if err := InsertSwipe(tx, mid, i, sw); err != nil {
			return 0, err
		}
	}
	return storespec.MessageID(mid), nil
}

// BumpGameUpdated advances the Game's UpdatedAt to the clock's now.
func BumpGameUpdated(tx *Tx, gameID storespec.GameID) error {
	_, err := tx.Exec(`UPDATE games SET updated_ns = ? WHERE id = ?`,
		tx.B.Now().UnixNano(), int64(gameID))
	return err
}

// ClearDock empties both the offered Options and the dock failure line.
func ClearDock(tx *Tx, gameID storespec.GameID) error {
	_, err := tx.Exec(`UPDATE docks SET offered_json = '[]', failure_line = NULL, failure_raw = NULL
		WHERE game_id = ?`, int64(gameID))
	return err
}

// ClearGameFailure clears the Game's failure line.
func ClearGameFailure(tx *Tx, gameID storespec.GameID) error {
	_, err := tx.Exec(`UPDATE games SET failure_line = NULL, failure_raw = NULL WHERE id = ?`,
		int64(gameID))
	return err
}
```

```go
// file: internal/adapters/storage/chroniclerstore/catalog/worlds.go
// Package catalog implements the shipped overlay, user copies, tombstones and
// preset management for Worlds, Characters and Personas.
package catalog

import (
	"database/sql"
	"errors"
	"sort"
	"strings"

	storespec "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chroniclerstore/core"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/chroniclerstore/records"
)

// tombstoned reports whether (kind, worldKey, id) is hidden by a deletion
// marker. World tombstones use worldKey "".
func tombstoned(tx *core.Tx, kind, worldKey, id string) (bool, error) {
	var one int
	err := tx.QueryRow(`SELECT 1 FROM tombstones WHERE kind = ? AND world_key = ? AND key_id = ?`,
		kind, worldKey, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// tombstonedKeys returns every hidden key of one kind and world scope.
func tombstonedKeys(tx *core.Tx, kind, worldKey string) (map[string]bool, error) {
	out := map[string]bool{}
	rows, err := tx.Query(`SELECT key_id FROM tombstones WHERE kind = ? AND world_key = ?`, kind, worldKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func addTombstone(tx *core.Tx, kind, worldKey, id string) error {
	_, err := tx.Exec(`INSERT OR IGNORE INTO tombstones (kind, world_key, key_id) VALUES (?,?,?)`,
		kind, worldKey, id)
	return err
}

func worldRowStored(tx *core.Tx, key string) (bool, error) {
	var one int
	err := tx.QueryRow(`SELECT 1 FROM worlds WHERE key = ?`, key).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// WorldVisible reports whether key resolves to a stored copy or an
// un-tombstoned shipped World.
func WorldVisible(tx *core.Tx, key storespec.WorldKey) (bool, error) {
	ok, err := worldRowStored(tx, string(key))
	if err != nil || ok {
		return ok, err
	}
	if tx.B.Shipped.ShippedWorld(key) == nil {
		return false, nil
	}
	hidden, err := tombstoned(tx, "world
