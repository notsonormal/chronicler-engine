# 1. Summary

The design is a single SQL-backed engine used by both `OpenSQLite` and `OpenMemory`, with an in-memory SQLite database for `OpenMemory` so validation, tombstones, transactions, callbacks and export cannot drift between the two modes. `modernc.org/sqlite` is isolated in the opener subpackage. The root package exports `Design()` and delegates to the implementation package.

The database is one private schema applied by versioned migrations. Complex authored sections and settings are stored as JSON in private `TEXT` columns; every SQL row is scanned into private values before conversion to `storespec` types. Shipped resources live only in memory, are deep-copied on read, and are overlaid by user copies; tombstones are persistent rows that hide shipped resources and reserve keys. Uploaded portraits are content-addressed and reference-counted through a private `card_image_refs` table, so cleanup touches only hashes previously referenced by the changed card.

All writes go through one writer connection with `BEGIN IMMEDIATE`; reads use a separate WAL read pool for file stores and the same serialized connection for memory stores. `Update` wraps one Game in one transaction, marks successful mutating `GameTx` calls, and fires `OnCommit` only after commit outside the write hold. `ExportGame` uses one read transaction and builds the fixed wire struct with non-nil collections and RFC3339Nano UTC timestamps.

# 2. Schema and migrations

`Migrations()` returns a fresh slice containing one migration, version `1`, named `initial schema`. Its SQL is DDL only: no `BEGIN`, `COMMIT`, `PRAGMA` or data statements. Versions are contiguous `1..N` (`N = 1`).

Tables:

- `worlds(world_key PK, meta_json, triggers_json, lorebook_json, objectives_json)`: user copies of Worlds. `SaveWorld` rewrites metadata and preserves the other three columns; section saves materialize and replace one section.
- `tombstones(kind, world_key, resource_key, PK(kind, world_key, resource_key))` with `kind IN ('world','character','persona')`. Characters use `(world_key, id)`; Worlds and Personas use `world_key = ''`.
- `characters(world_key, character_id, card_json, PK(world_key, character_id))`, indexed by `world_key`.
- `personas(persona_key PK, world_key, card_json)`, indexed by `world_key`.
- `presets(preset_id PK, kind, preset_json, is_default CHECK(is_default=0))`: custom presets only.
- `settings(id PK CHECK(id=1), connections_json, slots_json, text_check_json, agents_json, mode_defaults_json)`.
- `app_state(id PK CHECK(id=1), active_game_id)` with no foreign key on `active_game_id`, so a dangling pointer is detectable and never repaired.
- `games(game_id INTEGER PK AUTOINCREMENT, world_key, persona_key, name UNIQUE, display_name, created_at_ns, updated_at_ns, settings_json, failure_json)` indexed by `(updated_at_ns DESC, game_id DESC)`.
- `docks(game_id PK REFERENCES games ON DELETE CASCADE, offered_json, failure_json)`.
- `messages(message_id INTEGER PK AUTOINCREMENT, game_id REFERENCES games ON DELETE CASCADE, kind CHECK(...), timestamp_ns, active_swipe_index CHECK(active_swipe_index >= 0))`, indexed by `(game_id, message_id)`.
- `swipes(message_id REFERENCES messages ON DELETE CASCADE, swipe_index CHECK(swipe_index >= 0), text, event_record_json, guide_direction, impersonate_direction, state_json, PK(message_id, swipe_index))`. `state_json` is nullable so missing state is detectable on read.
- `rewrite_chats(message_id PK REFERENCES messages ON DELETE CASCADE, game_id REFERENCES games ON DELETE CASCADE)`, indexed by `game_id`.
- `rewrite_requests(request_id INTEGER PK AUTOINCREMENT, message_id REFERENCES rewrite_chats ON DELETE CASCADE, text, shown_draft CHECK(shown_draft >= -1))`, indexed by `(message_id, request_id)`.
- `drafts(draft_id INTEGER PK AUTOINCREMENT, request_id REFERENCES rewrite_requests ON DELETE CASCADE, text, used CHECK(used IN (0,1)), created_at_ns, position CHECK(position >= 0), UNIQUE(request_id, position))`, indexed by `(request_id, position)`.
- `memory_entries(memory_entry_id INTEGER PK AUTOINCREMENT, game_id REFERENCES games ON DELETE CASCADE, owning_message_id, owning_swipe_index, first_message_id, last_message_id, story_time, place, took_part_json, others_json, what_happened, position)`. The owning pair has a composite foreign key to `swipes(message_id, swipe_index) ON DELETE CASCADE`; `first_message_id` and `last_message_id` deliberately have no foreign key. Indexed by owner and by `(game_id, owning_message_id, position, memory_entry_id)`.
- `card_changes(card_change_id INTEGER PK AUTOINCREMENT, game_id REFERENCES games ON DELETE CASCADE, owning_message_id NULL, owning_swipe_index NULL, origin, source_message_id DEFAULT 0, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at_ns)`. A check requires both owning columns to be null or both non-null; the composite foreign key to `swipes` cascades only owned changes. `source_message_id` has no foreign key. Indexed by `(game_id, created_at_ns, card_change_id)` and owner.
- `llm_messages(llm_message_id INTEGER PK AUTOINCREMENT, game_id NULL REFERENCES games ON DELETE CASCADE, role, kind, connection_name, provider, model, at_ns, raw_request BLOB, raw_response BLOB, parsed_text, error, unprompted_entries_json)`, indexed by `(game_id, id DESC)` and `(role, id DESC)`.
- `images(hash PK, mime_type, data BLOB)`.
- `card_image_refs(kind CHECK(kind IN ('character','persona')), world_key, card_id, hash REFERENCES images(hash) ON DELETE RESTRICT, PK(kind, world_key, card_id, hash))`, indexed by `hash`. Persona refs use `world_key = ''` and `card_id = persona_key`.

`OpenSQLite` first acquires the lock, opens the writer without enabling WAL, reads `PRAGMA user_version`, and rejects `version > N` with `ErrSchemaTooNew` before enabling WAL or opening the reader. Otherwise it executes `PRAGMA journal_mode=WAL`, opens the reader pool, then applies each migration with `Version > current` in its own `BEGIN IMMEDIATE` transaction, setting `PRAGMA user_version = version` inside that transaction before commit.

Writer and reader DSNs both carry `_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)`. The writer additionally carries `_txlock=immediate`; the reader does not. The writer pool is capped at one connection. The lock is `flock(LOCK_EX|LOCK_NB)` on `<abs path>.lock`, acquired before SQLite opens; failure returns `ErrDatabaseLocked`. `Close` closes both pools and the lock descriptor, never unlinking the lock file.

# 3. Shipped overlay, user copies and tombstones

`Options.Shipped` is indexed into private maps at open. Worlds are keyed by `WorldKey`, Characters by `(WorldKey, CharacterID)`, Personas by `PersonaKey`, and Presets by `PresetID`. Shipped Presets are forced to `IsDefault: true` in the in-memory copy. All shipped values returned to callers are deep-copied via a JSON clone, and shipped data is never written.

Reads resolve in this order: if a tombstone hides the key, not found; otherwise if a user row exists, decode and return it; otherwise if a shipped entry exists, return a clone; otherwise return `*ReadError` with the matching record. List methods merge shipped entries, hide tombstoned keys, overlay user rows, and sort by key or ID. `Characters(ctx, worldKey)` first requires a visible World and returns `RecordWorld` otherwise; `Character` returns `RecordCharacter` when no visible Character exists.

Tombstones are inserted only when deleting a shipped World, Character or Persona. Character tombstones are scoped by `(world_key, character_id)`. Deleting a user-only row records no tombstone, so its key can be reused. `SaveWorld`, `SaveTriggers`, `SaveLorebook`, `SaveObjectives`, `SaveCharacter` and `SavePersona` check the relevant tombstone before writing and return `ErrKeyReserved`. World Personas are also rejected if their non-empty `WorldKey` is tombstoned.

`SaveWorld` updates only metadata, Scenarios and Map. On the first user copy of a shipped World it seeds Triggers, Lorebook and Objectives from the shipped World inside the same transaction; a new non-shipped World starts with empty sections. Section saves materialize the shipped World first when needed, copying metadata and the other two sections, then replace only the requested section.

`DeleteWorld` refuses with `ErrInUse` if any Game uses the key and with `ErrNotFound` if no visible World exists. In one transaction it removes the user World, records a World tombstone if shipped, deletes stored Characters and World Personas of that World, records tombstones for all shipped Characters and shipped World Personas of that World, leaves Free Personas untouched, deletes their card image refs and garbage-collects candidate portraits with zero remaining stored-card references.

Built-in presets are never stored. `SavePreset` checks `p.IsDefault` or a shipped ID before any other validation and returns `ErrReadOnly`; `DeletePreset` does the same. Custom presets are stored with `IsDefault: false` and validated for ID, Kind, AllowedModes and ResponseLength. `DeletePreset` checks all Games' four slots and all Mode-default bundles inside the same writer transaction before deleting, returning `ErrInUse` if referenced.

Boot seeding runs only when `user_version == 0` before migrations (always true for a new memory store) and `len(DefaultSettings.Connections) > 0`. The settings are validated with the same S17 normalizer as `SaveSettings`; validation failure closes the store and returns the validation error. Reopening an existing database never seeds, even if the settings row is absent. `Settings` never substitutes defaults and returns `*ReadError{RecordSettings, ErrMissingSettings}` when absent.

# 4. Transactions, concurrency and commit callbacks

All Store mutations use one writer pool with one connection and `_txlock=immediate`, so every write transaction is `BEGIN IMMEDIATE` and serialized. Reads use a separate WAL reader pool for file stores. `OpenMemory` uses one in-memory SQLite connection capped at one, so reads and writes serialize through the pool; no disk I/O or file lock is used.

`Update` begins one immediate transaction, verifies the Game exists before invoking the callback, runs every `GameTx` read and write on that transaction, commits only on nil return, and rolls back on any error or panic. A panic is rolled back and re-panicked. Store-level write methods use the same single-transaction helper.

`OnCommit` is invoked after `tx.Commit()` returns and outside the writer hold. `Update` marks a transaction dirty only after a mutating `GameTx` method completes successfully (empty `SaveMemoryEntries`/`SaveCardChanges` still count after validating the Swipe). `DeleteGame` on a missing ID returns nil with no callback; `PruneLLMMessages` with zero deletions and `PutImage` on an existing hash return no callback. Failed writes, rollbacks, reads, migrations and boot seeding never call it. A callback can safely read the store.

All shared state is immutable after open except the idempotent `Close` flags, which are mutex-protected. Shipped maps are read-only after indexing. The in-memory sequence counter is atomic. SQL operations are serialized or use independent `database/sql` connections, so the implementation is race-free under `go test -race`.

# 5. Story invariants, Rewrite chats, memory, images and export

Messages are inserted with explicit `game_id`, AUTOINCREMENT `MessageID` gives oldest-first order, and the last Message is the maximum ID for the Game. Every write path creates at least one Swipe with contiguous indices and an active index in range; schema checks enforce non-negative indices and composite keys. Reads validate kind, at least one Swipe, contiguous indices, active bounds, and presence/decode of Swipe state; any failure returns `*ReadError{RecordStory}`. Swipe updates check `RowsAffected` and return `ErrNotFound` when absent.

`UseDraft` requires the Message to be last, finds the Draft through that Message's Rewrite chat, rejects a used Draft, appends a new Swipe at `len(Swipes)` with deep copies of the prior active Swipe's EventRecord, directions and state, marks the Draft used, sets the active index, and empties the dock for narration kinds. It copies Memory entries owned by the prior active Swipe unless their First/Last range covers the target Message in story order (missing endpoints copy safely), assigning new IDs. It copies owned Card changes whose `SourceMessageID` differs from the target Message, preserving `CreatedAt` and assigning new IDs. It bumps `UpdatedAt`.

`PruneLLMMessages` uses a window rank partitioned by `game_id` (NULL rows form one group) and protects the maximum row ID per Role across the entire table. Rows with rank above `keepPerGame` are deleted unless protected. This works for `keepPerGame == 0` and returns `RowsAffected`.

Portrait cleanup uses `card_image_refs`. Saving a card validates `/images/<hash>` references against `images`, replaces only that card's refs, and deletes only previously referenced hashes whose ref count is now zero. Deleting a card or World removes the relevant refs first and then deletes only candidate hashes with zero refs. A newly uploaded image not previously referenced by the mutated card is never a candidate, avoiding the `PutImage` race.

`ExportGame` opens one read transaction, resolves Game, World, Persona, Settings, Characters, Story, active/unowned Card changes, all Swipe-owned memory and card changes, and the Game's LLM messages. It converts to `storespec.GameExport` with `SchemaVersion: 1`, non-nil slices and maps, RFC3339Nano UTC strings, all Swipes and their owned records sorted as specified, `null` or JSON-string raw LLM payloads, and settings connections without API keys. Chosen presets resolve through the visible overlay and are omitted when absent.

# 6. The code

```go
// file: internal/adapters/storage/deepseek/design.go
package deepseek

import (
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/impl"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func Design() storespec.Design { return impl.Design() }
```

```go
// file: internal/adapters/storage/deepseek/schema/schema.go
package schema

import "github.com/notsonormal/chronicler-engine-go/internal/application/storespec"

var migrations = []storespec.Migration{
	{
		Version: 1,
		Name:    "initial schema",
		SQL: `
CREATE TABLE worlds (
	world_key TEXT PRIMARY KEY,
	meta_json TEXT NOT NULL,
	triggers_json TEXT NOT NULL,
	lorebook_json TEXT NOT NULL,
	objectives_json TEXT NOT NULL
);

CREATE TABLE tombstones (
	kind TEXT NOT NULL CHECK (kind IN ('world','character','persona')),
	world_key TEXT NOT NULL DEFAULT '',
	resource_key TEXT NOT NULL,
	PRIMARY KEY (kind, world_key, resource_key)
);

CREATE TABLE characters (
	world_key TEXT NOT NULL,
	character_id TEXT NOT NULL,
	card_json TEXT NOT NULL,
	PRIMARY KEY (world_key, character_id)
);
CREATE INDEX idx_characters_world ON characters(world_key);

CREATE TABLE personas (
	persona_key TEXT PRIMARY KEY,
	world_key TEXT NOT NULL,
	card_json TEXT NOT NULL
);
CREATE INDEX idx_personas_world ON personas(world_key);

CREATE TABLE presets (
	preset_id TEXT PRIMARY KEY,
	kind TEXT NOT NULL,
	preset_json TEXT NOT NULL,
	is_default INTEGER NOT NULL CHECK (is_default = 0)
);

CREATE TABLE settings (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	connections_json TEXT NOT NULL,
	slots_json TEXT NOT NULL,
	text_check_json TEXT NOT NULL,
	agents_json TEXT NOT NULL,
	mode_defaults_json TEXT NOT NULL
);

CREATE TABLE app_state (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	active_game_id INTEGER NULL
);

CREATE TABLE games (
	game_id INTEGER PRIMARY KEY AUTOINCREMENT,
	world_key TEXT NOT NULL,
	persona_key TEXT NOT NULL,
	name TEXT NOT NULL UNIQUE,
	display_name TEXT NOT NULL,
	created_at_ns INTEGER NOT NULL,
	updated_at_ns INTEGER NOT NULL,
	settings_json TEXT NOT NULL,
	failure_json TEXT NULL
);
CREATE INDEX idx_games_updated ON games(updated_at_ns DESC, game_id DESC);

CREATE TABLE docks (
	game_id INTEGER PRIMARY KEY REFERENCES games(game_id) ON DELETE CASCADE,
	offered_json TEXT NOT NULL,
	failure_json TEXT NULL
);

CREATE TABLE messages (
	message_id INTEGER PRIMARY KEY AUTOINCREMENT,
	game_id INTEGER NOT NULL REFERENCES games(game_id) ON DELETE CASCADE,
	kind TEXT NOT NULL CHECK (kind IN ('opening_narration','typed_input','impersonate_input','narration','event_narration')),
	timestamp_ns INTEGER NOT NULL,
	active_swipe_index INTEGER NOT NULL CHECK (active_swipe_index >= 0)
);
CREATE INDEX idx_messages_game ON messages(game_id, message_id);

CREATE TABLE swipes (
	message_id INTEGER NOT NULL REFERENCES messages(message_id) ON DELETE CASCADE,
	swipe_index INTEGER NOT NULL CHECK (swipe_index >= 0),
	text TEXT NOT NULL,
	event_record_json TEXT NULL,
	guide_direction TEXT NOT NULL DEFAULT '',
	impersonate_direction TEXT NOT NULL DEFAULT '',
	state_json TEXT NULL,
	PRIMARY KEY (message_id, swipe_index)
);

CREATE TABLE rewrite_chats (
	message_id INTEGER PRIMARY KEY REFERENCES messages(message_id) ON DELETE CASCADE,
	game_id INTEGER NOT NULL REFERENCES games(game_id) ON DELETE CASCADE
);
CREATE INDEX idx_rewrite_chats_game ON rewrite_chats(game_id);

CREATE TABLE rewrite_requests (
	request_id INTEGER PRIMARY KEY AUTOINCREMENT,
	message_id INTEGER NOT NULL REFERENCES rewrite_chats(message_id) ON DELETE CASCADE,
	text TEXT NOT NULL,
	shown_draft INTEGER NOT NULL CHECK (shown_draft >= -1)
);
CREATE INDEX idx_rewrite_requests_message ON rewrite_requests(message_id, request_id);

CREATE TABLE drafts (
	draft_id INTEGER PRIMARY KEY AUTOINCREMENT,
	request_id INTEGER NOT NULL REFERENCES rewrite_requests(request_id) ON DELETE CASCADE,
	text TEXT NOT NULL,
	used INTEGER NOT NULL CHECK (used IN (0,1)),
	created_at_ns INTEGER NOT NULL,
	position INTEGER NOT NULL CHECK (position >= 0),
	UNIQUE (request_id, position)
);
CREATE INDEX idx_drafts_request ON drafts(request_id, position);

CREATE TABLE memory_entries (
	memory_entry_id INTEGER PRIMARY KEY AUTOINCREMENT,
	game_id INTEGER NOT NULL REFERENCES games(game_id) ON DELETE CASCADE,
	owning_message_id INTEGER NOT NULL,
	owning_swipe_index INTEGER NOT NULL CHECK (owning_swipe_index >= 0),
	first_message_id INTEGER NOT NULL,
	last_message_id INTEGER NOT NULL,
	story_time TEXT NOT NULL,
	place TEXT NOT NULL,
	took_part_json TEXT NOT NULL,
	others_json TEXT NOT NULL,
	what_happened TEXT NOT NULL,
	position INTEGER NOT NULL,
	FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, swipe_index) ON DELETE CASCADE
);
CREATE INDEX idx_memory_owner ON memory_entries(owning_message_id, owning_swipe_index);
CREATE INDEX idx_memory_game ON memory_entries(game_id, owning_message_id, position, memory_entry_id);

CREATE TABLE card_changes (
	card_change_id INTEGER PRIMARY KEY AUTOINCREMENT,
	game_id INTEGER NOT NULL REFERENCES games(game_id) ON DELETE CASCADE,
	owning_message_id INTEGER NULL,
	owning_swipe_index INTEGER NULL,
	origin TEXT NOT NULL,
	source_message_id INTEGER NOT NULL DEFAULT 0,
	target_kind TEXT NOT NULL,
	target_id TEXT NOT NULL,
	target_name TEXT NOT NULL,
	field TEXT NOT NULL,
	partner_kind TEXT NOT NULL DEFAULT '',
	partner_id TEXT NOT NULL DEFAULT '',
	partner_name TEXT NOT NULL DEFAULT '',
	replaced_text TEXT NOT NULL,
	new_text TEXT NOT NULL,
	created_at_ns INTEGER NOT NULL,
	CHECK ((owning_message_id IS NULL AND owning_swipe_index IS NULL) OR (owning_message_id IS NOT NULL AND owning_swipe_index IS NOT NULL)),
	FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, swipe_index) ON DELETE CASCADE
);
CREATE INDEX idx_card_changes_game ON card_changes(game_id, created_at_ns, card_change_id);
CREATE INDEX idx_card_changes_owner ON card_changes(owning_message_id, owning_swipe_index);

CREATE TABLE llm_messages (
	llm_message_id INTEGER PRIMARY KEY AUTOINCREMENT,
	game_id INTEGER NULL REFERENCES games(game_id) ON DELETE CASCADE,
	role TEXT NOT NULL,
	kind TEXT NOT NULL,
	connection_name TEXT NOT NULL,
	provider TEXT NOT NULL,
	model TEXT NOT NULL,
	at_ns INTEGER NOT NULL,
	raw_request BLOB NOT NULL,
	raw_response BLOB NOT NULL,
	parsed_text TEXT NOT NULL,
	error TEXT NOT NULL,
	unprompted_entries_json TEXT NOT NULL
);
CREATE INDEX idx_llm_game ON llm_messages(game_id, llm_message_id DESC);
CREATE INDEX idx_llm_role ON llm_messages(role, llm_message_id DESC);

CREATE TABLE images (
	hash TEXT PRIMARY KEY,
	mime_type TEXT NOT NULL,
	data BLOB NOT NULL
);

CREATE TABLE card_image_refs (
	kind TEXT NOT NULL CHECK (kind IN ('character','persona')),
	world_key TEXT NOT NULL DEFAULT '',
	card_id TEXT NOT NULL,
	hash TEXT NOT NULL REFERENCES images(hash) ON DELETE RESTRICT,
	PRIMARY KEY (kind, world_key, card_id, hash)
);
CREATE INDEX idx_card_image_refs_hash ON card_image_refs(hash);
`,
	},
}

func Migrations() []storespec.Migration {
	out := make([]storespec.Migration, len(migrations))
	copy(out, migrations)
	return out
}
```

```go
// file: internal/adapters/storage/deepseek/sqlite/opener.go
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"

	_ "modernc.org/sqlite"

	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

type Handles struct {
	Writer *sql.DB
	Reader *sql.DB
	lock   *os.File
	mu     sync.Mutex
	closed bool
}

var memSeq atomic.Int64

func OpenFile(ctx context.Context, path string, maxVersion int) (*Handles, int, error) {
	if path == "" || path == ":memory:" {
		return nil, 0, storespec.ErrInvalidInput
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, 0, err
	}
	lock, err := acquireLock(abs + ".lock")
	if err != nil {
		return nil, 0, err
	}
	writer, err := sql.Open("sqlite", fileDSN(abs, true))
	if err != nil {
		_ = lock.Close()
		return nil, 0, err
	}
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)
	var version int
	if err := writer.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		_ = writer.Close()
		_ = lock.Close()
		return nil, 0, err
	}
	if version > maxVersion {
		_ = writer.Close()
		_ = lock.Close()
		return nil, 0, storespec.ErrSchemaTooNew
	}
	var mode string
	if err := writer.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode); err != nil {
		_ = writer.Close()
		_ = lock.Close()
		return nil, 0, err
	}
	reader, err := sql.Open("sqlite", fileDSN(abs, false))
	if err != nil {
		_ = writer.Close()
		_ = lock.Close()
		return nil, 0, err
	}
	reader.SetMaxOpenConns(4)
	reader.SetMaxIdleConns(4)
	if err := reader.PingContext(ctx); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		_ = lock.Close()
		return nil, 0, err
	}
	return &Handles{Writer: writer, Reader: reader, lock: lock}, version, nil
}

func OpenMemory(ctx context.Context) (*Handles, error) {
	id := memSeq.Add(1)
	dsn := fmt.Sprintf("file:chronicler-mem-%d?mode=memory&cache=shared&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_txlock=immediate", id)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Handles{Writer: db, Reader: db}, nil
}

func fileDSN(abs string, writer bool) string {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	q := "_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)"
	if writer {
		q += "&_txlock=immediate"
	}
	return u.String() + "?" + q
}

func acquireLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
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

func (h *Handles) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	h.closed = true
	var first error
	if h.Reader != nil && h.Reader != h.Writer {
		if err := h.Reader.Close(); err != nil && first == nil {
			first = err
		}
	}
	if h.Writer != nil {
		if err := h.Writer.Close(); err != nil && first == nil {
			first = err
		}
	}
	if h.lock != nil {
		if err := h.lock.Close(); err != nil && first == nil {
			first = err
		}
		h.lock = nil
	}
	return first
}
```

```go
// file: internal/adapters/storage/deepseek/support/support.go
package support

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func Clone[T any](v T) T {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return v
	}
	return out
}

func NormalizeSettings(s storespec.Settings) (storespec.Settings, error) {
	out := Clone(s)
	if len(out.Connections) == 0 {
		return out, storespec.ErrInvalidInput
	}
	ids := map[storespec.ConnectionID]bool{}
	names := map[string]bool{}
	for i := range out.Connections {
		c := &out.Connections[i]
		if c.ID == "" || ids[c.ID] {
			return out, storespec.ErrInvalidInput
		}
		ids[c.ID] = true
		n := strings.TrimSpace(c.Name)
		if n == "" {
			return out, storespec.ErrInvalidInput
		}
		key := strings.ToLower(n)
		if names[key] {
			return out, storespec.ErrDuplicateName
		}
		names[key] = true
		c.Name = n
	}
	if out.Slots.Narration == "" || !ids[out.Slots.Narration] {
		return out, storespec.ErrInvalidInput
	}
	if out.Slots.Quantifier == "" || !ids[out.Slots.Quantifier] {
		return out, storespec.ErrInvalidInput
	}
	if out.Slots.Impersonate != "" && !ids[out.Slots.Impersonate] {
		return out, storespec.ErrInvalidInput
	}
	if out.Slots.Options != "" && !ids[out.Slots.Options] {
		return out, storespec.ErrInvalidInput
	}
	if out.TextCheck.Mode != "" && !ValidTextCheckMode(out.TextCheck.Mode) {
		return out, storespec.ErrInvalidInput
	}
	return out, nil
}

func ValidateCustomPreset(p storespec.Preset) error {
	if p.ID == "" || !ValidPresetKind(p.Kind) || len(p.AllowedModes) == 0 {
		return storespec.ErrInvalidInput
	}
	for _, m := range p.AllowedModes {
		if !ValidNarratorMode(m) {
			return storespec.ErrInvalidInput
		}
	}
	if p.ResponseLength != "" && !ValidResponseLength(p.ResponseLength) {
		return storespec.ErrInvalidInput
	}
	return nil
}

func ValidNarratorMode(m storespec.NarratorMode) bool {
	return m == storespec.ModeNovel || m == storespec.ModeInteractiveFiction
}

func ValidTextCheckMode(m storespec.TextCheckMode) bool {
	return m == storespec.TextCheckOff || m == storespec.TextCheckSpell || m == storespec.TextCheckSpellGrammar
}

func ValidPresetKind(k storespec.PresetKind) bool {
	return k == storespec.PresetSystem || k == storespec.PresetQuantifier || k == storespec.PresetImpersonate || k == storespec.PresetOptions
}

func ValidResponseLength(l storespec.ResponseLength) bool {
	return l == storespec.LengthFlexible || l == storespec.LengthShort || l == storespec.LengthModerate || l == storespec.LengthLong
}

func ValidRole(r storespec.Role) bool {
	switch r {
	case storespec.RoleNarrator, storespec.RoleQuantifier, storespec.RoleOptions, storespec.RoleTrigger, storespec.RoleStoryMemory:
		return true
	}
	return false
}

func ValidCallKind(k storespec.CallKind) bool {
	switch k {
	case storespec.CallNarration, storespec.CallImpersonate, storespec.CallEvent, storespec.CallQuantifier, storespec.CallOptions, storespec.CallStoryMemory, storespec.CallRewrite:
		return true
	}
	return false
}

func ValidMessageKind(k storespec.MessageKind) bool {
	switch k {
	case storespec.MessageOpeningNarration, storespec.MessageTypedInput, storespec.MessageImpersonateInput, storespec.MessageNarration, storespec.MessageEventNarration:
		return true
	}
	return false
}

func IsNarrationKind(k storespec.MessageKind) bool {
	return k == storespec.MessageOpeningNarration || k == storespec.MessageNarration || k == storespec.MessageEventNarration
}

func ValidImageMIME(m string) bool {
	return m == storespec.ImagePNG || m == storespec.ImageJPEG || m == storespec.ImageWebP
}

func IsLowerHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func CardHashes(c storespec.CardSheet) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, p := range []string{c.ProfileImage, c.HeadshotImage} {
		if strings.HasPrefix(p, storespec.UploadedImagePrefix) {
			h := strings.TrimPrefix(p, storespec.UploadedImagePrefix)
			if !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
	}
	return out
}
```

```go
// file: internal/adapters/storage/deepseek/support/export.go
package support

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func FormatTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func RawJSON(raw []byte) json.RawMessage {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if json.Valid(raw) {
		return append(json.RawMessage(nil), raw...)
	}
	b, err := json.Marshal(string(raw))
	if err != nil {
		return nil
	}
	return json.RawMessage(b)
}

func ExportFailureLine(f *storespec.FailureLine) *storespec.ExportFailureLine {
	if f == nil {
		return nil
	}
	return &storespec.ExportFailureLine{Line: f.Line, Raw: f.Raw}
}

func ExportGameSettings(gs storespec.GameSettings) storespec.ExportGameSettings {
	return storespec.ExportGameSettings{
		NarratorMode: gs.NarratorMode,
		Perspective:  gs.Perspective,
		Tense:        gs.Tense,
		Presets: storespec.ExportPresetBundle{
			System:      gs.Presets.System,
			Quantifier:  gs.Presets.Quantifier,
			Impersonate: gs.Presets.Impersonate,
			Options:     gs.Presets.Options,
		},
		OptionsAlwaysOn: gs.OptionsAlwaysOn,
		AuthorsNote:     gs.AuthorsNote,
	}
}

func ExportWorldSnapshot(w storespec.World, p storespec.Persona, chars []storespec.Character) storespec.ExportWorldSnapshot {
	sc := make([]storespec.ExportScenario, 0, len(w.Scenarios))
	for _, s := range w.Scenarios {
		cs := make([]storespec.CharacterID, 0, len(s.Characters))
		cs = append(cs, s.Characters...)
		ft := append([]storespec.TriggerKey(nil), s.FiredTriggers...)
		sc = append(sc, storespec.ExportScenario{
			ID: s.ID, Name: s.Name, Description: s.Description, StartingRoomID: s.StartingRoomID,
			Text: s.Text, Characters: cs, FiredTriggers: ft, Objective: s.Objective,
		})
	}
	objs := make([]storespec.ExportObjective, 0, len(w.Objectives))
	for _, o := range w.Objectives {
		objs = append(objs, storespec.ExportObjective{Key: o.Key, Direction: o.Direction, DoneWhen: o.DoneWhen, DoneBy: o.DoneBy})
	}
	ec := make([]storespec.ExportCharacter, 0, len(chars))
	for _, c := range chars {
		ec = append(ec, exportCharacter(c))
	}
	return storespec.ExportWorldSnapshot{
		WorldKey: w.Key, Name: w.Name, OptionsAlwaysOn: w.OptionsAlwaysOn,
		Scenarios: sc, Objectives: objs, Persona: exportPersona(p), Characters: ec,
	}
}

func exportPersona(p storespec.Persona) storespec.ExportPersona {
	inv := make([]string, 0, len(p.Inventory))
	inv = append(inv, p.Inventory...)
	return storespec.ExportPersona{
		Key: p.Key, WorldKey: p.WorldKey, Name: p.Name, Description: p.Description,
		Personality: p.Personality, Scenario: p.Scenario, Secrets: p.Secrets,
		ExampleDialogue: p.ExampleDialogue, Inventory: inv,
		Relationships: exportRelationships(p.Relationships),
		ProfileImage: p.ProfileImage, HeadshotImage: p.HeadshotImage,
	}
}

func exportCharacter(c storespec.Character) storespec.ExportCharacter {
	inv := make([]string, 0, len(c.Inventory))
	inv = append(inv, c.Inventory...)
	return storespec.ExportCharacter{
		ID: c.ID, Name: c.Name, Description: c.Description, Personality: c.Personality,
		Scenario: c.Scenario, Secrets: c.Secrets, ExampleDialogue: c.ExampleDialogue,
		Inventory: inv, Relationships: exportRelationships(c.Relationships),
		ProfileImage: c.ProfileImage, HeadshotImage: c.HeadshotImage,
	}
}

func exportRelationships(rs []storespec.Relationship) []storespec.ExportRelationship {
	if len(rs) == 0 {
		return nil
	}
	out := make([]storespec.ExportRelationship, 0, len(rs))
	for _, r := range rs {
		out = append(out, storespec.ExportRelationship{With: r.With, Static: r.Static})
	}
	return out
}

func ExportSwipeState(s storespec.SwipeState) storespec.ExportSwipeState {
	rooms := make(map[storespec.RoomID]storespec.ExportAddedRoom, len(s.AddedRooms))
	for k, v := range s.AddedRooms {
		rooms[k] = storespec.ExportAddedRoom{ID: v.ID, Name: v.Name, Description: v.Description, RegionID: v.RegionID}
	}
	chars := make([]storespec.CharacterID, 0, len(s.CharactersPresent))
	chars = append(chars, s.CharactersPresent...)
	enc := make(map[storespec.CharacterID]storespec.ExportEncounter, len(s.Encounters))
	for k, v := range s.Encounters {
		enc[k] = storespec.ExportEncounter{TimesMet: v.TimesMet, CurrentlyMeeting: v.CurrentlyMeeting}
	}
	fired := make([]storespec.TriggerKey, 0, len(s.FiredTriggers))
	fired = append(fired, s.FiredTriggers...)
	lc := make(map[storespec.CharacterID]storespec.MessageID, len(s.LoadedEntries.Characters))
	for k, v := range s.LoadedEntries.Characters {
		lc[k] = v
	}
	ll := make(map[storespec.LoreKey]storespec.MessageID, len(s.LoadedEntries.Lore))
	for k, v := range s.LoadedEntries.Lore {
		ll[k] = v
	}
	return storespec.ExportSwipeState{
		CurrentRoomID: s.CurrentRoomID, AddedRooms: rooms, PlayerChosenRoom: s.PlayerChosenRoom,
		CharactersPresent: chars, Encounters: enc, FiredTriggers: fired,
		LoadedEntries: storespec.ExportLoadedEntries{Characters: lc, Lore: ll},
		ObjectiveProgress: storespec.ExportObjectiveProgress{
			Done: s.ObjectiveProgress.Done, CurrentKey: s.ObjectiveProgress.CurrentKey,
			NarrationCount: s.ObjectiveProgress.NarrationCount,
		},
	}
}

func ExportMemoryEntry(m storespec.MemoryEntry) storespec.ExportMemoryEntry {
	tp := make([]string, 0, len(m.TookPart))
	tp = append(tp, m.TookPart...)
	ot := make([]string, 0, len(m.Others))
	ot = append(ot, m.Others...)
	return storespec.ExportMemoryEntry{
		ID: m.ID, OwningMessageID: m.OwningMessageID, OwningSwipeIndex: m.OwningSwipeIndex,
		FirstMessageID: m.FirstMessageID, LastMessageID: m.LastMessageID,
		StoryTime: m.StoryTime, Place: m.Place, TookPart: tp, Others: ot,
		WhatHappened: m.WhatHappened, Position: m.Position,
	}
}

func ExportCardChange(c storespec.CardChange) storespec.ExportCardChange {
	var om *storespec.MessageID
	if c.OwningMessageID != nil {
		v := *c.OwningMessageID
		om = &v
	}
	var oi *int
	if c.OwningSwipeIndex != nil {
		v := *c.OwningSwipeIndex
		oi = &v
	}
	return storespec.ExportCardChange{
		ID: c.ID, GameID: c.GameID, OwningMessageID: om, OwningSwipeIndex: oi,
		Origin: c.Origin, SourceMessageID: c.SourceMessageID, TargetKind: c.TargetKind,
		TargetID: c.TargetID, TargetName: c.TargetName, Field: c.Field,
		PartnerKind: c.PartnerKind, PartnerID: c.PartnerID, PartnerName: c.PartnerName,
		ReplacedText: c.ReplacedText, NewText: c.NewText, CreatedAt: FormatTime(c.CreatedAt),
	}
}

func ExportLLMMessage(m storespec.LLMMessage) storespec.ExportLLMMessage {
	var gid *storespec.GameID
	if m.GameID != nil {
		v := *m.GameID
		gid = &v
	}
	var entries []string
	if len(m.UnpromptedEntries) > 0 {
		entries = append([]string(nil), m.UnpromptedEntries...)
	}
	return storespec.ExportLLMMessage{
		ID: m.ID, GameID: gid, Role: m.Role, Kind: m.Kind,
		ConnectionName: m.ConnectionName, Provider: m.Provider, Model: m.Model,
		At: FormatTime(m.At), RawRequest: RawJSON(m.RawRequest), RawResponse: RawJSON(m.RawResponse),
		ParsedText: m.ParsedText, Error: m.Error, UnpromptedEntries: entries,
	}
}

func ExportPreset(p storespec.Preset) storespec.ExportPreset {
	modes := make([]storespec.NarratorMode, 0, len(p.AllowedModes))
	modes = append(modes, p.AllowedModes...)
	var oc *int
	if p.OptionCount != nil {
		v := *p.OptionCount
		oc = &v
	}
	return storespec.ExportPreset{
		ID: p.ID, Name: p.Name, Kind: p.Kind, Role: p.Role,
		Instructions: p.Instructions, WritingStyle: p.WritingStyle, OutputFormat: p.OutputFormat,
		AllowedModes: modes, IsDefault: p.IsDefault, OptionCount: oc, ResponseLength: p.ResponseLength,
	}
}

func ExportConnection(c storespec.Connection) storespec.ExportConnection {
	var po []string
	if len(c.ProviderOrder) > 0 {
		po = append([]string(nil), c.ProviderOrder...)
	}
	return storespec.ExportConnection{
		ID: c.ID, Name: c.Name, Provider: c.Provider, Model: c.Model,
		BaseURL: c.BaseURL, SingleUserMessage: c.SingleUserMessage,
		MaxContextTokens: c.MaxContextTokens, MaxHistoryTokens: c.MaxHistoryTokens,
		MaxOutputTokens: c.MaxOutputTokens, CallTimeoutSecs: c.CallTimeoutSecs,
		ReasoningEffort: c.ReasoningEffort, ProviderOrder: po, PinProviderOrder: c.PinProviderOrder,
	}
}

func ExportSlots(s storespec.ConnectionSlots) storespec.ExportConnectionSlots {
	return storespec.ExportConnectionSlots{
		Narration: s.Narration, Quantifier: s.Quantifier, Impersonate: s.Impersonate, Options: s.Options,
	}
}
```

```go
// file: internal/adapters/storage/deepseek/impl/design.go
package impl

import (
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/schema"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func Design() storespec.Design {
	return storespec.Design{OpenSQLite: OpenSQLite, OpenMemory: OpenMemory, Migrations: schema.Migrations}
}
```

```go
// file: internal/adapters/storage/deepseek/impl/open.go
package impl

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/schema"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/sqlite"
	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

type shippedData struct {
	worlds   map[storespec.WorldKey]storespec.World
	chars    map[storespec.WorldKey]map[storespec.CharacterID]storespec.Character
	personas map[storespec.PersonaKey]storespec.Persona
	presets  map[storespec.PresetID]storespec.Preset
}

type Store struct {
	h        *sqlite.Handles
	clock    func() time.Time
	onCommit func()
	shipped  shippedData
	closeMu  sync.Mutex
	closed   bool
}

func newStore(h *sqlite.Handles, opts storespec.Options) *Store {
	clock := opts.Clock
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	sd := shippedData{
		worlds:   map[storespec.WorldKey]storespec.World{},
		chars:    map[storespec.WorldKey]map[storespec.CharacterID]storespec.Character{},
		personas: map[storespec.PersonaKey]storespec.Persona{},
		presets:  map[storespec.PresetID]storespec.Preset{},
	}
	for _, w := range opts.Shipped.Worlds {
		sd.worlds[w.Key] = support.Clone(w)
	}
	for _, c := range opts.Shipped.Characters {
		m := sd.chars[c.WorldKey]
		if m == nil {
			m = map[storespec.CharacterID]storespec.Character{}
			sd.chars[c.WorldKey] = m
		}
		m[c.ID] = support.Clone(c)
	}
	for _, p := range opts.Shipped.Personas {
		sd.personas[p.Key] = support.Clone(p)
	}
	for _, p := range opts.Shipped.Presets {
		cp := support.Clone(p)
		cp.IsDefault = true
		sd.presets[cp.ID] = cp
	}
	return &Store{h: h, clock: clock, onCommit: opts.OnCommit, shipped: sd}
}

func OpenSQLite(ctx context.Context, path string, opts storespec.Options) (storespec.Store, error) {
	h, version, err := sqlite.OpenFile(ctx, path, len(schema.Migrations()))
	if err != nil {
		return nil, err
	}
	s := newStore(h, opts)
	if err := runMigrations(ctx, h.Writer, version); err != nil {
		_ = h.Close()
		return nil, err
	}
	if version == 0 && len(opts.Shipped.DefaultSettings.Connections) > 0 {
		if err := seedSettings(ctx, h.Writer, opts.Shipped.DefaultSettings); err != nil {
			_ = h.Close()
			return nil, err
		}
	}
	return s, nil
}

func OpenMemory(opts storespec.Options) (storespec.Store, error) {
	ctx := context.Background()
	h, err := sqlite.OpenMemory(ctx)
	if err != nil {
		return nil, err
	}
	s := newStore(h, opts)
	if err := runMigrations(ctx, h.Writer, 0); err != nil {
		_ = h.Close()
		return nil, err
	}
	if len(opts.Shipped.DefaultSettings.Connections) > 0 {
		if err := seedSettings(ctx, h.Writer, opts.Shipped.DefaultSettings); err != nil {
			_ = h.Close()
			return nil, err
		}
	}
	return s, nil
}

func runMigrations(ctx context.Context, db *sql.DB, current int) error {
	for _, m := range schema.Migrations() {
		if m.Version <= current {
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
			_ = tx.Rollback()
			return err
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.Version)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func seedSettings(ctx context.Context, db *sql.DB, def storespec.Settings) error {
	norm, err := support.NormalizeSettings(def)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := storeSettingsTx(ctx, tx, norm); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) now() time.Time { return s.clock().UTC() }

func (s *Store) fireCommit() {
	if s.onCommit != nil {
		s.onCommit()
	}
}

func (s *Store) Close() error {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.h.Close()
}

func doWrite[T any](s *Store, ctx context.Context, fn func(*sql.Tx) (T, bool, error)) (T, error) {
	var zero T
	tx, err := s.h.Writer.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	v, changed, err := fn(tx)
	if err != nil {
		return zero, err
	}
	if err := tx.Commit(); err != nil {
		return zero, err
	}
	committed = true
	if changed {
		s.fireCommit()
	}
	return v, nil
}
```

```go
// file: internal/adapters/storage/deepseek/impl/helpers.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type execer interface {
	queryer
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func readErr(record storespec.Record, err error) error {
	return &storespec.ReadError{Record: record, Err: err}
}

func timeFromNS(ns int64) time.Time { return time.Unix(0, ns).UTC() }

func existsGame(ctx context.Context, q queryer, id storespec.GameID) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM games WHERE game_id=?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func decodeGame(id storespec.GameID, worldKey storespec.WorldKey, personaKey storespec.PersonaKey, name, displayName string, created, updated int64, settingsJSON string, failureJSON sql.NullString) (storespec.Game, error) {
	g := storespec.Game{
		ID: id, WorldKey: worldKey, PersonaKey: personaKey, Name: name,
		DisplayName: displayName, CreatedAt: timeFromNS(created), UpdatedAt: timeFromNS(updated),
	}
	if err := json.Unmarshal([]byte(settingsJSON), &g.Settings); err != nil {
		return g, readErr(storespec.RecordGame, err)
	}
	if failureJSON.Valid && strings.TrimSpace(failureJSON.String) != "" && strings.TrimSpace(failureJSON.String) != "null" {
		var f storespec.FailureLine
		if err := json.Unmarshal([]byte(failureJSON.String), &f); err != nil {
			return g, readErr(storespec.RecordGame, err)
		}
		g.Failure = &f
	}
	return g, nil
}

func readGame(ctx context.Context, q queryer, id storespec.GameID) (storespec.Game, error) {
	var g storespec.Game
	var created, updated int64
	var settingsJSON string
	var failureJSON sql.NullString
	err := q.QueryRowContext(ctx, `SELECT world_key, persona_key, name, display_name, created_at_ns, updated_at_ns, settings_json, failure_json FROM games WHERE game_id=?`, id).Scan(
		&g.WorldKey, &g.PersonaKey, &g.Name, &g.DisplayName, &created, &updated, &settingsJSON, &failureJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return g, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	if err != nil {
		return g, err
	}
	return decodeGame(id, g.WorldKey, g.PersonaKey, g.Name, g.DisplayName, created, updated, settingsJSON, failureJSON)
}

func readDock(ctx context.Context, q queryer, gameID storespec.GameID) (storespec.Dock, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return storespec.Dock{}, err
	} else if !ok {
		return storespec.Dock{}, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	var offeredJSON string
	var failureJSON sql.NullString
	err := q.QueryRowContext(ctx, `SELECT offered_json, failure_json FROM docks WHERE game_id=?`, gameID).Scan(&offeredJSON, &failureJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.Dock{}, readErr(storespec.RecordDock, storespec.ErrNotFound)
	}
	if err != nil {
		return storespec.Dock{}, err
	}
	var offered []string
	if err := json.Unmarshal([]byte(offeredJSON), &offered); err != nil {
		return storespec.Dock{}, readErr(storespec.RecordDock, err)
	}
	d := storespec.Dock{Offered: offered}
	if failureJSON.Valid && strings.TrimSpace(failureJSON.String) != "" && strings.TrimSpace(failureJSON.String) != "null" {
		var f storespec.FailureLine
		if err := json.Unmarshal([]byte(failureJSON.String), &f); err != nil {
			return storespec.Dock{}, readErr(storespec.RecordDock, err)
		}
		d.Failure = &f
	}
	return d, nil
}

type msgHead struct {
	id     storespec.MessageID
	gameID storespec.GameID
	kind   storespec.MessageKind
	ts     int64
	active int
}

func readStory(ctx context.Context, q queryer, gameID storespec.GameID) ([]storespec.Message, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return nil, err
	} else if !ok {
		return nil, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	rows, err := q.QueryContext(ctx, `SELECT message_id, game_id, kind, timestamp_ns, active_swipe_index FROM messages WHERE game_id=? ORDER BY message_id ASC`, gameID)
	if err != nil {
		return nil, err
	}
	heads := make([]msgHead, 0)
	for rows.Next() {
		var h msgHead
		var kind string
		if err := rows.Scan(&h.id, &h.gameID, &kind, &h.ts, &h.active); err != nil {
			rows.Close()
			return nil, readErr(storespec.RecordStory, err)
		}
		h.kind = storespec.MessageKind(kind)
		if !support.ValidMessageKind(h.kind) {
			rows.Close()
			return nil, readErr(storespec.RecordStory, fmt.Errorf("invalid message kind %q", kind))
		}
		heads = append(heads, h)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, readErr(storespec.RecordStory, err)
	}
	rows.Close()
	msgs := make([]storespec.Message, 0, len(heads))
	for _, h := range heads {
		swipes, err := readMessageSwipes(ctx, q, h.id)
		if err != nil {
			return nil, err
		}
		if len(swipes) == 0 {
			return nil, readErr(storespec.RecordStory, fmt.Errorf("message %d has no swipes", h.id))
		}
		for i := range swipes {
			if swipes[i].Index != i {
				return nil, readErr(storespec.RecordStory, fmt.Errorf("non-contiguous swipe index"))
			}
		}
		if h.active < 0 || h.active >= len(swipes) {
			return nil, readErr(storespec.RecordStory, fmt.Errorf("active swipe out of range"))
		}
		msgs = append(msgs, storespec.Message{
			ID: h.id, GameID: h.gameID, Kind: h.kind, Timestamp: timeFromNS(h.ts),
			ActiveSwipeIndex: h.active, Swipes: swipes,
		})
	}
	return msgs, nil
}

func readMessageSwipes(ctx context.Context, q queryer, msgID storespec.MessageID) ([]storespec.Swipe, error) {
	rows, err := q.QueryContext(ctx, `SELECT swipe_index, text, event_record_json, guide_direction, impersonate_direction, state_json FROM swipes WHERE message_id=? ORDER BY swipe_index ASC`, msgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]storespec.Swipe, 0)
	for rows.Next() {
		var sw storespec.Swipe
		var ev, st sql.NullString
		if err := rows.Scan(&sw.Index, &sw.Text, &ev, &sw.GuideDirection, &sw.ImpersonateDirection, &st); err != nil {
			return nil, readErr(storespec.RecordStory, err)
		}
		if !st.Valid || strings.TrimSpace(st.String) == "" || strings.TrimSpace(st.String) == "null" {
			return nil, readErr(storespec.RecordStory, fmt.Errorf("missing swipe state"))
		}
		if err := json.Unmarshal([]byte(st.String), &sw.State); err != nil {
			return nil, readErr(storespec.RecordStory, err)
		}
		if ev.Valid && strings.TrimSpace(ev.String) != "" && strings.TrimSpace(ev.String) != "null" {
			var er storespec.EventRecord
			if err := json.Unmarshal([]byte(ev.String), &er); err != nil {
				return nil, readErr(storespec.RecordStory, err)
			}
			sw.EventRecord = &er
		}
		out = append(out, sw)
	}
	if err := rows.Err(); err != nil {
		return nil, readErr(storespec.RecordStory, err)
	}
	return out, nil
}

func readRewriteChats(ctx context.Context, q queryer, gameID storespec.GameID) (map[storespec.MessageID]storespec.RewriteChat, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return nil, err
	} else if !ok {
		return nil, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	out := map[storespec.MessageID]storespec.RewriteChat{}
	rows, err := q.QueryContext(ctx, `SELECT message_id FROM rewrite_chats WHERE game_id=? ORDER BY message_id ASC`, gameID)
	if err != nil {
		return nil, err
	}
	ids := make([]storespec.MessageID, 0)
	for rows.Next() {
		var id storespec.MessageID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for _, mid := range ids {
		reqRows, err := q.QueryContext(ctx, `SELECT request_id, text, shown_draft FROM rewrite_requests WHERE message_id=? ORDER BY request_id ASC`, mid)
		if err != nil {
			return nil, err
		}
		reqs := make([]storespec.RewriteRequest, 0)
		for reqRows.Next() {
			var r storespec.RewriteRequest
			if err := reqRows.Scan(&r.ID, &r.Text, &r.ShownDraft); err != nil {
				reqRows.Close()
				return nil, err
			}
			reqs = append(reqs, r)
		}
		if err := reqRows.Err(); err != nil {
			reqRows.Close()
			return nil, err
		}
		reqRows.Close()
		for i := range reqs {
			dRows, err := q.QueryContext(ctx, `SELECT draft_id, text, used, created_at_ns FROM drafts WHERE request_id=? ORDER BY position ASC`, reqs[i].ID)
			if err != nil {
				return nil, err
			}
			ds := make([]storespec.Draft, 0)
			for dRows.Next() {
				var d storespec.Draft
				var used int
				var created int64
				if err := dRows.Scan(&d.ID, &d.Text, &used, &created); err != nil {
					dRows.Close()
					return nil, err
				}
				d.Used = used != 0
				d.CreatedAt = timeFromNS(created)
				ds = append(ds, d)
			}
			if err := dRows.Err(); err != nil {
				dRows.Close()
				return nil, err
			}
			dRows.Close()
			reqs[i].Drafts = ds
		}
		out[mid] = storespec.RewriteChat{MessageID: mid, Requests: reqs}
	}
	return out, nil
}

func readActiveMemoryEntries(ctx context.Context, q queryer, gameID storespec.GameID) ([]storespec.MemoryEntry, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return nil, err
	} else if !ok {
		return nil, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	rows, err := q.QueryContext(ctx, `SELECT me.memory_entry_id, me.owning_message_id, me.owning_swipe_index, me.first_message_id, me.last_message_id, me.story_time, me.place, me.took_part_json, me.others_json, me.what_happened, me.position FROM memory_entries me JOIN messages m ON m.message_id=me.owning_message_id AND m.game_id=me.game_id WHERE me.game_id=? AND me.owning_swipe_index=m.active_swipe_index ORDER BY m.message_id ASC, me.position ASC, me.memory_entry_id ASC`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMemoryEntries(rows)
}

func readAllMemoryEntries(ctx context.Context, q queryer, gameID storespec.GameID) ([]storespec.MemoryEntry, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return nil, err
	} else if !ok {
		return nil, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	rows, err := q.QueryContext(ctx, `SELECT memory_entry_id, owning_message_id, owning_swipe_index, first_message_id, last_message_id, story_time, place, took_part_json, others_json, what_happened, position FROM memory_entries WHERE game_id=? ORDER BY owning_message_id ASC, owning_swipe_index ASC, position ASC, memory_entry_id ASC`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMemoryEntries(rows)
}

func scanMemoryEntries(rows *sql.Rows) ([]storespec.MemoryEntry, error) {
	out := make([]storespec.MemoryEntry, 0)
	for rows.Next() {
		var m storespec.MemoryEntry
		var tp, ot string
		if err := rows.Scan(&m.ID, &m.OwningMessageID, &m.OwningSwipeIndex, &m.FirstMessageID, &m.LastMessageID, &m.StoryTime, &m.Place, &tp, &ot, &m.WhatHappened, &m.Position); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(tp), &m.TookPart); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(ot), &m.Others); err != nil {
			return nil, err
		}
		if m.TookPart == nil {
			m.TookPart = []string{}
		}
		if m.Others == nil {
			m.Others = []string{}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func readActiveCardChanges(ctx context.Context, q queryer, gameID storespec.GameID) ([]storespec.CardChange, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return nil, err
	} else if !ok {
		return nil, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	rows, err := q.QueryContext(ctx, `SELECT cc.card_change_id, cc.game_id, cc.owning_message_id, cc.owning_swipe_index, cc.origin, cc.source_message_id, cc.target_kind, cc.target_id, cc.target_name, cc.field, cc.partner_kind, cc.partner_id, cc.partner_name, cc.replaced_text, cc.new_text, cc.created_at_ns FROM card_changes cc LEFT JOIN messages m ON m.message_id=cc.owning_message_id AND m.game_id=cc.game_id WHERE cc.game_id=? AND (cc.owning_message_id IS NULL OR (m.message_id IS NOT NULL AND cc.owning_swipe_index=m.active_swipe_index)) ORDER BY cc.created_at_ns ASC, cc.card_change_id ASC`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCardChanges(rows)
}

func readAllCardChanges(ctx context.Context, q queryer, gameID storespec.GameID) ([]storespec.CardChange, error) {
	if ok, err := existsGame(ctx, q, gameID); err != nil {
		return nil, err
	} else if !ok {
		return nil, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	rows, err := q.QueryContext(ctx, `SELECT card_change_id, game_id, owning_message_id, owning_swipe_index, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at_ns FROM card_changes WHERE game_id=? ORDER BY created_at_ns ASC, card_change_id ASC`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCardChanges(rows)
}

func scanCardChanges(rows *sql.Rows) ([]storespec.CardChange, error) {
	out := make([]storespec.CardChange, 0)
	for rows.Next() {
		var c storespec.CardChange
		var om, oi sql.NullInt64
		var origin, tk, field, pk string
		var created int64
		if err := rows.Scan(&c.ID, &c.GameID, &om, &oi, &origin, &c.SourceMessageID, &tk, &c.TargetID, &c.TargetName, &field, &pk, &c.PartnerID, &c.PartnerName, &c.ReplacedText, &c.NewText, &created); err != nil {
			return nil, err
		}
		c.Origin = storespec.CardChangeOrigin(origin)
		c.TargetKind = storespec.CardTargetKind(tk)
		c.Field = storespec.CardField(field)
		c.PartnerKind = storespec.CardTargetKind(pk)
		if om.Valid {
			v := storespec.MessageID(om.Int64)
			c.OwningMessageID = &v
		}
		if oi.Valid {
			v := int(oi.Int64)
			c.OwningSwipeIndex = &v
		}
		c.CreatedAt = timeFromNS(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

func hasTombstone(ctx context.Context, q queryer, kind, worldKey, resourceKey string) (bool, error) {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM tombstones WHERE kind=? AND world_key=? AND resource_key=?`, kind, worldKey, resourceKey).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func addTombstone(ctx context.Context, tx execer, kind, worldKey, resourceKey string) error {
	_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO tombstones(kind, world_key, resource_key) VALUES(?,?,?)`, kind, worldKey, resourceKey)
	return err
}

func tombstoneSet(ctx context.Context, q queryer, kind, worldKey string) (map[string]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT resource_key FROM tombstones WHERE kind=? AND world_key=?`, kind, worldKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out[k] = true
	}
	return out, rows.Err()
}

type worldRow struct {
	meta, triggers, lorebook, objectives string
}

func readUserWorldRow(ctx context.Context, q queryer, key storespec.WorldKey) (worldRow, bool, error) {
	var r worldRow
	err := q.QueryRowContext(ctx, `SELECT meta_json, triggers_json, lorebook_json, objectives_json FROM worlds WHERE world_key=?`, key).Scan(&r.meta, &r.triggers, &r.lorebook, &r.objectives)
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, err
	}
	return r, true, nil
}

func decodeWorld(key storespec.WorldKey, r worldRow) (storespec.World, error) {
	var w storespec.World
	if err := json.Unmarshal([]byte(r.meta), &w.WorldMeta); err != nil {
		return w, err
	}
	if err := json.Unmarshal([]byte(r.triggers), &w.Triggers); err != nil {
		return w, err
	}
	if err := json.Unmarshal([]byte(r.lorebook), &w.Lorebook); err != nil {
		return w, err
	}
	if err := json.Unmarshal([]byte(r.objectives), &w.Objectives); err != nil {
		return w, err
	}
	w.Key = key
	return w, nil
}

func storeWorldRow(ctx context.Context, tx execer, meta storespec.WorldMeta, triggers []storespec.Trigger, lore storespec.Lorebook, objectives []storespec.Objective) error {
	mj, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	tj, err := json.Marshal(triggers)
	if err != nil {
		return err
	}
	lj, err := json.Marshal(lore)
	if err != nil {
		return err
	}
	oj, err := json.Marshal(objectives)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO worlds(world_key, meta_json, triggers_json, lorebook_json, objectives_json) VALUES(?,?,?,?,?) ON CONFLICT(world_key) DO UPDATE SET meta_json=excluded.meta_json, triggers_json=excluded.triggers_json, lorebook_json=excluded.lorebook_json, objectives_json=excluded.objectives_json`, meta.Key, string(mj), string(tj), string(lj), string(oj))
	return err
}

func (s *Store) visibleWorldExists(ctx context.Context, q queryer, key storespec.WorldKey) (bool, error) {
	tomb, err := hasTombstone(ctx, q, "world", "", string(key))
	if err != nil {
		return false, err
	}
	if tomb {
		return false, nil
	}
	if _, ok := s.shipped.worlds[key]; ok {
		return true, nil
	}
	_, ok, err := readUserWorldRow(ctx, q, key)
	return ok, err
}

func (s *Store) resolveWorld(ctx context.Context, q queryer, key storespec.WorldKey) (storespec.World, error) {
	tomb, err := hasTombstone(ctx, q, "world", "", string(key))
	if err != nil {
		return storespec.World{}, err
	}
	if tomb {
		return storespec.World{}, readErr(storespec.RecordWorld, storespec.ErrNotFound)
	}
	r, ok, err := readUserWorldRow(ctx, q, key)
	if err != nil {
		return storespec.World{}, err
	}
	if ok {
		w, err := decodeWorld(key, r)
		if err != nil {
			return storespec.World{}, readErr(storespec.RecordWorld, err)
		}
		return w, nil
	}
	if w, ok := s.shipped.worlds[key]; ok {
		return support.Clone(w), nil
	}
	return storespec.World{}, readErr(storespec.RecordWorld, storespec.ErrNotFound)
}

func (s *Store) visibleWorlds(ctx context.Context, q queryer) ([]storespec.World, error) {
	m := map[storespec.WorldKey]storespec.World{}
	for k, w := range s.shipped.worlds {
		tomb, err := hasTombstone(ctx, q, "world", "", string(k))
		if err != nil {
			return nil, err
		}
		if !tomb {
			m[k] = support.Clone(w)
		}
	}
	rows, err := q.QueryContext(ctx, `SELECT world_key, meta_json, triggers_json, lorebook_json, objectives_json FROM worlds`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var key storespec.WorldKey
		var r worldRow
		if err := rows.Scan(&key, &r.meta, &r.triggers, &r.lorebook, &r.objectives); err != nil {
			rows.Close()
			return nil, err
		}
		tomb, err := hasTombstone(ctx, q, "world", "", string(key))
		if err != nil {
			rows.Close()
			return nil, err
		}
		if tomb {
			continue
		}
		w, err := decodeWorld(key, r)
		if err != nil {
			rows.Close()
			return nil, readErr(storespec.RecordWorld, err)
		}
		m[key] = w
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	keys := make([]storespec.WorldKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	out := make([]storespec.World, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out, nil
}

func (s *Store) resolveCharacter(ctx context.Context, q queryer, worldKey storespec.WorldKey, id storespec.CharacterID) (storespec.Character, error) {
	vis, err := s.visibleWorldExists(ctx, q, worldKey)
	if err != nil {
		return storespec.Character{}, err
	}
	if !vis {
		return storespec.Character{}, readErr(storespec.RecordCharacter, storespec.ErrNotFound)
	}
	tomb, err := hasTombstone(ctx, q, "character", string(worldKey), string(id))
	if err != nil {
		return storespec.Character{}, err
	}
	if tomb {
		return storespec.Character{}, readErr(storespec.RecordCharacter, storespec.ErrNotFound)
	}
	var cardJSON string
	err = q.QueryRowContext(ctx, `SELECT card_json FROM characters WHERE world_key=? AND character_id=?`, worldKey, id).Scan(&cardJSON)
	if err == nil {
		var card storespec.CardSheet
		if err := json.Unmarshal([]byte(cardJSON), &card); err != nil {
			return storespec.Character{}, readErr(storespec.RecordCharacter, err)
		}
		return storespec.Character{WorldKey: worldKey, ID: id, CardSheet: card}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return storespec.Character{}, err
	}
	if m, ok := s.shipped.chars[worldKey]; ok {
		if c, ok := m[id]; ok {
			return support.Clone(c), nil
		}
	}
	return storespec.Character{}, readErr(storespec.RecordCharacter, storespec.ErrNotFound)
}

func (s *Store) visibleCharacters(ctx context.Context, q queryer, worldKey storespec.WorldKey) ([]storespec.Character, error) {
	tombs, err := tombstoneSet(ctx, q, "character", string(worldKey))
	if err != nil {
		return nil, err
	}
	m := map[storespec.CharacterID]storespec.Character{}
	if sm, ok := s.shipped.chars[worldKey]; ok {
		for id, c := range sm {
			if !tombs[string(id)] {
				m[id] = support.Clone(c)
			}
		}
	}
	rows, err := q.QueryContext(ctx, `SELECT character_id, card_json FROM characters WHERE world_key=?`, worldKey)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id storespec.CharacterID
		var cardJSON string
		if err := rows.Scan(&id, &cardJSON); err != nil {
			rows.Close()
			return nil, err
		}
		if tombs[string(id)] {
			continue
		}
		var card storespec.CardSheet
		if err := json.Unmarshal([]byte(cardJSON), &card); err != nil {
			rows.Close()
			return nil, readErr(storespec.RecordCharacter, err)
		}
		m[id] = storespec.Character{WorldKey: worldKey, ID: id, CardSheet: card}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	ids := make([]storespec.CharacterID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]storespec.Character, 0, len(ids))
	for _, id := range ids {
		out = append(out, m[id])
	}
	return out, nil
}

func (s *Store) resolvePersona(ctx context.Context, q queryer, key storespec.PersonaKey) (storespec.Persona, error) {
	tomb, err := hasTombstone(ctx, q, "persona", "", string(key))
	if err != nil {
		return storespec.Persona{}, err
	}
	if tomb {
		return storespec.Persona{}, readErr(storespec.RecordPersona, storespec.ErrNotFound)
	}
	var worldKey storespec.WorldKey
	var cardJSON string
	err = q.QueryRowContext(ctx, `SELECT world_key, card_json FROM personas WHERE persona_key=?`, key).Scan(&worldKey, &cardJSON)
	if err == nil {
		var card storespec.CardSheet
		if err := json.Unmarshal([]byte(cardJSON), &card); err != nil {
			return storespec.Persona{}, readErr(storespec.RecordPersona, err)
		}
		return storespec.Persona{Key: key, WorldKey: worldKey, CardSheet: card}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return storespec.Persona{}, err
	}
	if p, ok := s.shipped.personas[key]; ok {
		return support.Clone(p), nil
	}
	return storespec.Persona{}, readErr(storespec.RecordPersona, storespec.ErrNotFound)
}

func (s *Store) visiblePersonas(ctx context.Context, q queryer) ([]storespec.Persona, error) {
	tombs, err := tombstoneSet(ctx, q, "persona", "")
	if err != nil {
		return nil, err
	}
	m := map[storespec.PersonaKey]storespec.Persona{}
	for key, p := range s.shipped.personas {
		if !tombs[string(key)] {
			m[key] = support.Clone(p)
		}
	}
	rows, err := q.QueryContext(ctx, `SELECT persona_key, world_key, card_json FROM personas`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var key storespec.PersonaKey
		var worldKey storespec.WorldKey
		var cardJSON string
		if err := rows.Scan(&key, &worldKey, &cardJSON); err != nil {
			rows.Close()
			return nil, err
		}
		if tombs[string(key)] {
			continue
		}
		var card storespec.CardSheet
		if err := json.Unmarshal([]byte(cardJSON), &card); err != nil {
			rows.Close()
			return nil, readErr(storespec.RecordPersona, err)
		}
		m[key] = storespec.Persona{Key: key, WorldKey: worldKey, CardSheet: card}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	keys := make([]storespec.PersonaKey, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	out := make([]storespec.Persona, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out, nil
}

func (s *Store) resolvePreset(ctx context.Context, q queryer, id storespec.PresetID) (storespec.Preset, error) {
	if p, ok := s.shipped.presets[id]; ok {
		return support.Clone(p), nil
	}
	var pj string
	err := q.QueryRowContext(ctx, `SELECT preset_json FROM presets WHERE preset_id=?`, id).Scan(&pj)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.Preset{}, readErr(storespec.RecordPreset, storespec.ErrNotFound)
	}
	if err != nil {
		return storespec.Preset{}, err
	}
	var p storespec.Preset
	if err := json.Unmarshal([]byte(pj), &p); err != nil {
		return storespec.Preset{}, readErr(storespec.RecordPreset, err)
	}
	p.IsDefault = false
	return p, nil
}

func (s *Store) visiblePresets(ctx context.Context, q queryer) ([]storespec.Preset, error) {
	m := map[storespec.PresetID]storespec.Preset{}
	for id, p := range s.shipped.presets {
		m[id] = support.Clone(p)
	}
	rows, err := q.QueryContext(ctx, `SELECT preset_id, preset_json FROM presets`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id storespec.PresetID
		var pj string
		if err := rows.Scan(&id, &pj); err != nil {
			rows.Close()
			return nil, err
		}
		if _, ok := s.shipped.presets[id]; ok {
			continue
		}
		var p storespec.Preset
		if err := json.Unmarshal([]byte(pj), &p); err != nil {
			rows.Close()
			return nil, readErr(storespec.RecordPreset, err)
		}
		p.IsDefault = false
		m[id] = p
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	ids := make([]storespec.PresetID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]storespec.Preset, 0, len(ids))
	for _, id := range ids {
		out = append(out, m[id])
	}
	return out, nil
}

func refsHashes(ctx context.Context, q queryer, kind, worldKey, cardID string) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT hash FROM card_image_refs WHERE kind=? AND world_key=? AND card_id=?`, kind, worldKey, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func checkImagesExist(ctx context.Context, q queryer, hashes []string) error {
	for _, h := range hashes {
		var one int
		err := q.QueryRowContext(ctx, `SELECT 1 FROM images WHERE hash=?`, h).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return storespec.ErrUnknownImage
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func replaceCardRefs(ctx context.Context, tx execer, kind, worldKey, cardID string, hashes []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM card_image_refs WHERE kind=? AND world_key=? AND card_id=?`, kind, worldKey, cardID); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, h := range hashes {
		if seen[h] {
			continue
		}
		seen[h] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO card_image_refs(kind, world_key, card_id, hash) VALUES(?,?,?,?)`, kind, worldKey, cardID, h); err != nil {
			return err
		}
	}
	return nil
}

func gcCardHashes(ctx context.Context, tx execer, hashes []string) error {
	seen := map[string]bool{}
	for _, h := range hashes {
		if seen[h] {
			continue
		}
		seen[h] = true
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM card_image_refs WHERE hash=?`, h).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM images WHERE hash=?`, h); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertMessageWithSwipes(ctx context.Context, tx execer, gameID storespec.GameID, kind storespec.MessageKind, ts time.Time, active int, swipes []storespec.Swipe) (storespec.MessageID, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO messages(game_id, kind, timestamp_ns, active_swipe_index) VALUES(?,?,?,?)`, gameID, string(kind), ts.UTC().UnixNano(), active)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	mid := storespec.MessageID(id)
	for i := range swipes {
		if err := insertSwipe(ctx, tx, mid, i, swipes[i].Text, swipes[i].EventRecord, swipes[i].GuideDirection, swipes[i].ImpersonateDirection, swipes[i].State); err != nil {
			return 0, err
		}
	}
	return mid, nil
}

func insertSwipe(ctx context.Context, tx execer, mid storespec.MessageID, idx int, text string, ev *storespec.EventRecord, guide, imp string, state storespec.SwipeState) error {
	var evVal any
	if ev != nil {
		b, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		evVal = string(b)
	}
	st, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO swipes(message_id, swipe_index, text, event_record_json, guide_direction, impersonate_direction, state_json) VALUES(?,?,?,?,?,?,?)`, mid, idx, text, evVal, guide, imp, string(st))
	return err
}

func (s *Store) bumpGame(ctx context.Context, tx execer, gameID storespec.GameID) error {
	_, err := tx.ExecContext(ctx, `UPDATE games SET updated_at_ns=? WHERE game_id=?`, s.now().UnixNano(), gameID)
	return err
}

func emptyDockTx(ctx context.Context, tx execer, gameID storespec.GameID) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO docks(game_id, offered_json, failure_json) VALUES(?, 'null', NULL) ON CONFLICT(game_id) DO UPDATE SET offered_json='null', failure_json=NULL`, gameID)
	return err
}

func clearGameFailureTx(ctx context.Context, tx execer, gameID storespec.GameID) error {
	_, err := tx.ExecContext(ctx, `UPDATE games SET failure_json=NULL WHERE game_id=?`, gameID)
	return err
}
```

```go
// file: internal/adapters/storage/deepseek/impl/world.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func (s *Store) Worlds(ctx context.Context) ([]storespec.World, error) {
	return s.visibleWorlds(ctx, s.h.Reader)
}

func (s *Store) World(ctx context.Context, key storespec.WorldKey) (storespec.World, error) {
	return s.resolveWorld(ctx, s.h.Reader, key)
}

func (s *Store) SaveWorld(ctx context.Context, w storespec.WorldMeta) error {
	if w.Key == "" {
		return storespec.ErrInvalidInput
	}
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		tomb, err := hasTombstone(ctx, tx, "world", "", string(w.Key))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrKeyReserved
		}
		row, ok, err := readUserWorldRow(ctx, tx, w.Key)
		if err != nil {
			return struct{}{}, false, err
		}
		var triggers []storespec.Trigger
		var lore storespec.Lorebook
		var objectives []storespec.Objective
		if ok {
			old, err := decodeWorld(w.Key, row)
			if err != nil {
				return struct{}{}, false, readErr(storespec.RecordWorld, err)
			}
			triggers, lore, objectives = old.Triggers, old.Lorebook, old.Objectives
		} else if sw, ok := s.shipped.worlds[w.Key]; ok {
			triggers, lore, objectives = sw.Triggers, sw.Lorebook, sw.Objectives
		} else {
			triggers = []storespec.Trigger{}
			objectives = []storespec.Objective{}
			lore = storespec.Lorebook{CharacterModes: []storespec.CharacterLoadRule{}, Entries: []storespec.LoreEntry{}}
		}
		if err := storeWorldRow(ctx, tx, w, triggers, lore, objectives); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) saveWorldSection(ctx context.Context, key storespec.WorldKey, update func(*storespec.World)) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		tomb, err := hasTombstone(ctx, tx, "world", "", string(key))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrKeyReserved
		}
		row, ok, err := readUserWorldRow(ctx, tx, key)
		if err != nil {
			return struct{}{}, false, err
		}
		var w storespec.World
		if ok {
			w, err = decodeWorld(key, row)
			if err != nil {
				return struct{}{}, false, readErr(storespec.RecordWorld, err)
			}
		} else if sw, ok := s.shipped.worlds[key]; ok {
			w = support.Clone(sw)
		} else {
			return struct{}{}, false, readErr(storespec.RecordWorld, storespec.ErrNotFound)
		}
		update(&w)
		w.Key = key
		if err := storeWorldRow(ctx, tx, w.WorldMeta, w.Triggers, w.Lorebook, w.Objectives); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) SaveTriggers(ctx context.Context, worldKey storespec.WorldKey, triggers []storespec.Trigger) error {
	return s.saveWorldSection(ctx, worldKey, func(w *storespec.World) { w.Triggers = triggers })
}

func (s *Store) SaveLorebook(ctx context.Context, worldKey storespec.WorldKey, lorebook storespec.Lorebook) error {
	return s.saveWorldSection(ctx, worldKey, func(w *storespec.World) { w.Lorebook = lorebook })
}

func (s *Store) SaveObjectives(ctx context.Context, worldKey storespec.WorldKey, objectives []storespec.Objective) error {
	return s.saveWorldSection(ctx, worldKey, func(w *storespec.World) { w.Objectives = objectives })
}

func (s *Store) DeleteWorld(ctx context.Context, key storespec.WorldKey) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM games WHERE world_key=? LIMIT 1`, key).Scan(&one)
		if err == nil {
			return struct{}{}, false, storespec.ErrInUse
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, false, err
		}
		vis, err := s.visibleWorldExists(ctx, tx, key)
		if err != nil {
			return struct{}{}, false, err
		}
		if !vis {
			return struct{}{}, false, storespec.ErrNotFound
		}
		cand := map[string]bool{}
		rows, err := tx.QueryContext(ctx, `SELECT hash FROM card_image_refs WHERE kind='character' AND world_key=?`, key)
		if err != nil {
			return struct{}{}, false, err
		}
		for rows.Next() {
			var h string
			if err := rows.Scan(&h); err != nil {
				rows.Close()
				return struct{}{}, false, err
			}
			cand[h] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return struct{}{}, false, err
		}
		rows.Close()
		rows, err = tx.QueryContext(ctx, `SELECT r.hash FROM card_image_refs r JOIN personas p ON p.persona_key=r.card_id WHERE r.kind='persona' AND r.world_key='' AND p.world_key=?`, key)
		if err != nil {
			return struct{}{}, false, err
		}
		for rows.Next() {
			var h string
			if err := rows.Scan(&h); err != nil {
				rows.Close()
				return struct{}{}, false, err
			}
			cand[h] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return struct{}{}, false, err
		}
		rows.Close()
		if sm, ok := s.shipped.chars[key]; ok {
			for _, c := range sm {
				for _, h := range support.CardHashes(c.CardSheet) {
					cand[h] = true
				}
			}
		}
		for _, p := range s.shipped.personas {
			if p.WorldKey != "" && p.WorldKey == key {
				for _, h := range support.CardHashes(p.CardSheet) {
					cand[h] = true
				}
			}
		}
		if _, ok := s.shipped.worlds[key]; ok {
			if err := addTombstone(ctx, tx, "world", "", string(key)); err != nil {
				return struct{}{}, false, err
			}
		}
		if sm, ok := s.shipped.chars[key]; ok {
			for id := range sm {
				if err := addTombstone(ctx, tx, "character", string(key), string(id)); err != nil {
					return struct{}{}, false, err
				}
			}
		}
		for pk, p := range s.shipped.personas {
			if p.WorldKey != "" && p.WorldKey == key {
				if err := addTombstone(ctx, tx, "persona", "", string(pk)); err != nil {
					return struct{}{}, false, err
				}
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM card_image_refs WHERE kind='character' AND world_key=?`, key); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM characters WHERE world_key=?`, key); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM card_image_refs WHERE kind='persona' AND world_key='' AND card_id IN (SELECT persona_key FROM personas WHERE world_key=?)`, key); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM personas WHERE world_key=?`, key); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM worlds WHERE world_key=?`, key); err != nil {
			return struct{}{}, false, err
		}
		hs := make([]string, 0, len(cand))
		for h := range cand {
			hs = append(hs, h)
		}
		if err := gcCardHashes(ctx, tx, hs); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) Characters(ctx context.Context, worldKey storespec.WorldKey) ([]storespec.Character, error) {
	ok, err := s.visibleWorldExists(ctx, s.h.Reader, worldKey)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, readErr(storespec.RecordWorld, storespec.ErrNotFound)
	}
	return s.visibleCharacters(ctx, s.h.Reader, worldKey)
}

func (s *Store) Character(ctx context.Context, worldKey storespec.WorldKey, id storespec.CharacterID) (storespec.Character, error) {
	return s.resolveCharacter(ctx, s.h.Reader, worldKey, id)
}

func (s *Store) SaveCharacter(ctx context.Context, c storespec.Character) error {
	if c.WorldKey == "" || c.ID == "" {
		return storespec.ErrInvalidInput
	}
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		tomb, err := hasTombstone(ctx, tx, "world", "", string(c.WorldKey))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrKeyReserved
		}
		vis, err := s.visibleWorldExists(ctx, tx, c.WorldKey)
		if err != nil {
			return struct{}{}, false, err
		}
		if !vis {
			return struct{}{}, false, storespec.ErrNotFound
		}
		tomb, err = hasTombstone(ctx, tx, "character", string(c.WorldKey), string(c.ID))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrKeyReserved
		}
		hashes := support.CardHashes(c.CardSheet)
		if err := checkImagesExist(ctx, tx, hashes); err != nil {
			return struct{}{}, false, err
		}
		var prev []string
		var one int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM characters WHERE world_key=? AND character_id=?`, c.WorldKey, c.ID).Scan(&one)
		if err == nil {
			prev, err = refsHashes(ctx, tx, "character", string(c.WorldKey), string(c.ID))
			if err != nil {
				return struct{}{}, false, err
			}
		} else if errors.Is(err, sql.ErrNoRows) {
			if sm, ok := s.shipped.chars[c.WorldKey]; ok {
				if sc, ok := sm[c.ID]; ok {
					prev = support.CardHashes(sc.CardSheet)
				}
			}
		} else {
			return struct{}{}, false, err
		}
		cardJSON, err := json.Marshal(c.CardSheet)
		if err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO characters(world_key, character_id, card_json) VALUES(?,?,?) ON CONFLICT(world_key, character_id) DO UPDATE SET card_json=excluded.card_json`, c.WorldKey, c.ID, string(cardJSON)); err != nil {
			return struct{}{}, false, err
		}
		if err := replaceCardRefs(ctx, tx, "character", string(c.WorldKey), string(c.ID), hashes); err != nil {
			return struct{}{}, false, err
		}
		if err := gcCardHashes(ctx, tx, prev); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) DeleteCharacter(ctx context.Context, worldKey storespec.WorldKey, id storespec.CharacterID) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		vis, err := s.visibleWorldExists(ctx, tx, worldKey)
		if err != nil {
			return struct{}{}, false, err
		}
		if !vis {
			return struct{}{}, false, storespec.ErrNotFound
		}
		tomb, err := hasTombstone(ctx, tx, "character", string(worldKey), string(id))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrNotFound
		}
		var one int
		var prev []string
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM characters WHERE world_key=? AND character_id=?`, worldKey, id).Scan(&one)
		if err == nil {
			prev, err = refsHashes(ctx, tx, "character", string(worldKey), string(id))
			if err != nil {
				return struct{}{}, false, err
			}
		} else if errors.Is(err, sql.ErrNoRows) {
			if sm, ok := s.shipped.chars[worldKey]; ok {
				if sc, ok := sm[id]; ok {
					prev = support.CardHashes(sc.CardSheet)
				} else {
					return struct{}{}, false, storespec.ErrNotFound
				}
			} else {
				return struct{}{}, false, storespec.ErrNotFound
			}
		} else {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM characters WHERE world_key=? AND character_id=?`, worldKey, id); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM card_image_refs WHERE kind='character' AND world_key=? AND card_id=?`, worldKey, id); err != nil {
			return struct{}{}, false, err
		}
		if _, ok := s.shipped.chars[worldKey][id]; ok {
			if err := addTombstone(ctx, tx, "character", string(worldKey), string(id)); err != nil {
				return struct{}{}, false, err
			}
		}
		if err := gcCardHashes(ctx, tx, prev); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) Personas(ctx context.Context) ([]storespec.Persona, error) {
	return s.visiblePersonas(ctx, s.h.Reader)
}

func (s *Store) Persona(ctx context.Context, key storespec.PersonaKey) (storespec.Persona, error) {
	return s.resolvePersona(ctx, s.h.Reader, key)
}

func (s *Store) SavePersona(ctx context.Context, p storespec.Persona) error {
	if p.Key == "" {
		return storespec.ErrInvalidInput
	}
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		if p.WorldKey != "" {
			tomb, err := hasTombstone(ctx, tx, "world", "", string(p.WorldKey))
			if err != nil {
				return struct{}{}, false, err
			}
			if tomb {
				return struct{}{}, false, storespec.ErrKeyReserved
			}
			vis, err := s.visibleWorldExists(ctx, tx, p.WorldKey)
			if err != nil {
				return struct{}{}, false, err
			}
			if !vis {
				return struct{}{}, false, storespec.ErrNotFound
			}
		}
		tomb, err := hasTombstone(ctx, tx, "persona", "", string(p.Key))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrKeyReserved
		}
		hashes := support.CardHashes(p.CardSheet)
		if err := checkImagesExist(ctx, tx, hashes); err != nil {
			return struct{}{}, false, err
		}
		var prev []string
		var one int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM personas WHERE persona_key=?`, p.Key).Scan(&one)
		if err == nil {
			prev, err = refsHashes(ctx, tx, "persona", "", string(p.Key))
			if err != nil {
				return struct{}{}, false, err
			}
		} else if errors.Is(err, sql.ErrNoRows) {
			if sp, ok := s.shipped.personas[p.Key]; ok {
				prev = support.CardHashes(sp.CardSheet)
			}
		} else {
			return struct{}{}, false, err
		}
		cardJSON, err := json.Marshal(p.CardSheet)
		if err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO personas(persona_key, world_key, card_json) VALUES(?,?,?) ON CONFLICT(persona_key) DO UPDATE SET world_key=excluded.world_key, card_json=excluded.card_json`, p.Key, p.WorldKey, string(cardJSON)); err != nil {
			return struct{}{}, false, err
		}
		if err := replaceCardRefs(ctx, tx, "persona", "", string(p.Key), hashes); err != nil {
			return struct{}{}, false, err
		}
		if err := gcCardHashes(ctx, tx, prev); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) DeletePersona(ctx context.Context, key storespec.PersonaKey) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM games WHERE persona_key=? LIMIT 1`, key).Scan(&one)
		if err == nil {
			return struct{}{}, false, storespec.ErrInUse
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, false, err
		}
		tomb, err := hasTombstone(ctx, tx, "persona", "", string(key))
		if err != nil {
			return struct{}{}, false, err
		}
		if tomb {
			return struct{}{}, false, storespec.ErrNotFound
		}
		var prev []string
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM personas WHERE persona_key=?`, key).Scan(&one)
		if err == nil {
			prev, err = refsHashes(ctx, tx, "persona", "", string(key))
			if err != nil {
				return struct{}{}, false, err
			}
		} else if errors.Is(err, sql.ErrNoRows) {
			if sp, ok := s.shipped.personas[key]; ok {
				prev = support.CardHashes(sp.CardSheet)
			} else {
				return struct{}{}, false, storespec.ErrNotFound
			}
		} else {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM personas WHERE persona_key=?`, key); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM card_image_refs WHERE kind='persona' AND world_key='' AND card_id=?`, key); err != nil {
			return struct{}{}, false, err
		}
		if _, ok := s.shipped.personas[key]; ok {
			if err := addTombstone(ctx, tx, "persona", "", string(key)); err != nil {
				return struct{}{}, false, err
			}
		}
		if err := gcCardHashes(ctx, tx, prev); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) Presets(ctx context.Context) ([]storespec.Preset, error) {
	return s.visiblePresets(ctx, s.h.Reader)
}

func (s *Store) Preset(ctx context.Context, id storespec.PresetID) (storespec.Preset, error) {
	return s.resolvePreset(ctx, s.h.Reader, id)
}

func (s *Store) SavePreset(ctx context.Context, p storespec.Preset) error {
	if p.IsDefault {
		return storespec.ErrReadOnly
	}
	if _, ok := s.shipped.presets[p.ID]; ok {
		return storespec.ErrReadOnly
	}
	if err := support.ValidateCustomPreset(p); err != nil {
		return err
	}
	p.IsDefault = false
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		pj, err := json.Marshal(p)
		if err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO presets(preset_id, kind, preset_json, is_default) VALUES(?,?,?,0) ON CONFLICT(preset_id) DO UPDATE SET kind=excluded.kind, preset_json=excluded.preset_json, is_default=0`, p.ID, string(p.Kind), string(pj)); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) DeletePreset(ctx context.Context, id storespec.PresetID) error {
	if _, ok := s.shipped.presets[id]; ok {
		return storespec.ErrReadOnly
	}
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		var pj string
		err := tx.QueryRowContext(ctx, `SELECT preset_json FROM presets WHERE preset_id=?`, id).Scan(&pj)
		if errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, false, storespec.ErrNotFound
		}
		if err != nil {
			return struct{}{}, false, err
		}
		rows, err := tx.QueryContext(ctx, `SELECT settings_json FROM games`)
		if err != nil {
			return struct{}{}, false, err
		}
		for rows.Next() {
			var sj string
			if err := rows.Scan(&sj); err != nil {
				rows.Close()
				return struct{}{}, false, err
			}
			var gs storespec.GameSettings
			if err := json.Unmarshal([]byte(sj), &gs); err != nil {
				rows.Close()
				return struct{}{}, false, readErr(storespec.RecordGame, err)
			}
			if bundleContains(gs.Presets, id) {
				rows.Close()
				return struct{}{}, false, storespec.ErrInUse
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return struct{}{}, false, err
		}
		rows.Close()
		var mdJSON string
		err = tx.QueryRowContext(ctx, `SELECT mode_defaults_json FROM settings WHERE id=1`).Scan(&mdJSON)
		if err == nil {
			var md map[storespec.NarratorMode]storespec.ModePresetBundle
			if err := json.Unmarshal([]byte(mdJSON), &md); err != nil {
				return struct{}{}, false, readErr(storespec.RecordSettings, err)
			}
			for _, b := range md {
				if bundleContains(b, id) {
					return struct{}{}, false, storespec.ErrInUse
				}
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM presets WHERE preset_id=?`, id); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}
```

```go
// file: internal/adapters/storage/deepseek/impl/settings.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func readSettings(ctx context.Context, q queryer) (storespec.Settings, error) {
	var cj, sj, tj, aj, mj string
	err := q.QueryRowContext(ctx, `SELECT connections_json, slots_json, text_check_json, agents_json, mode_defaults_json FROM settings WHERE id=1`).Scan(&cj, &sj, &tj, &aj, &mj)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.Settings{}, readErr(storespec.RecordSettings, storespec.ErrMissingSettings)
	}
	if err != nil {
		return storespec.Settings{}, err
	}
	var s storespec.Settings
	if err := json.Unmarshal([]byte(cj), &s.Connections); err != nil {
		return s, readErr(storespec.RecordSettings, err)
	}
	if err := json.Unmarshal([]byte(sj), &s.Slots); err != nil {
		return s, readErr(storespec.RecordSettings, err)
	}
	if err := json.Unmarshal([]byte(tj), &s.TextCheck); err != nil {
		return s, readErr(storespec.RecordSettings, err)
	}
	if err := json.Unmarshal([]byte(aj), &s.Agents); err != nil {
		return s, readErr(storespec.RecordSettings, err)
	}
	if err := json.Unmarshal([]byte(mj), &s.ModeDefaults); err != nil {
		return s, readErr(storespec.RecordSettings, err)
	}
	return s, nil
}

func storeSettingsTx(ctx context.Context, tx execer, s storespec.Settings) error {
	cj, err := json.Marshal(s.Connections)
	if err != nil {
		return err
	}
	sj, err := json.Marshal(s.Slots)
	if err != nil {
		return err
	}
	tj, err := json.Marshal(s.TextCheck)
	if err != nil {
		return err
	}
	aj, err := json.Marshal(s.Agents)
	if err != nil {
		return err
	}
	mj, err := json.Marshal(s.ModeDefaults)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO settings(id, connections_json, slots_json, text_check_json, agents_json, mode_defaults_json) VALUES(1,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET connections_json=excluded.connections_json, slots_json=excluded.slots_json, text_check_json=excluded.text_check_json, agents_json=excluded.agents_json, mode_defaults_json=excluded.mode_defaults_json`, string(cj), string(sj), string(tj), string(aj), string(mj))
	return err
}

func (s *Store) Settings(ctx context.Context) (storespec.Settings, error) {
	return readSettings(ctx, s.h.Reader)
}

func (s *Store) SaveSettings(ctx context.Context, st storespec.Settings) error {
	norm, err := support.NormalizeSettings(st)
	if err != nil {
		return err
	}
	_, err = doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		if err := storeSettingsTx(ctx, tx, norm); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) DeleteConnection(ctx context.Context, id storespec.ConnectionID) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		st, err := readSettings(ctx, tx)
		if err != nil {
			return struct{}{}, false, err
		}
		idx := -1
		for i, c := range st.Connections {
			if c.ID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			return struct{}{}, false, storespec.ErrNotFound
		}
		if len(st.Connections) == 1 {
			return struct{}{}, false, storespec.ErrInUse
		}
		if st.Slots.Narration == id || st.Slots.Quantifier == id {
			return struct{}{}, false, storespec.ErrInUse
		}
		if st.Slots.Impersonate == id {
			st.Slots.Impersonate = ""
		}
		if st.Slots.Options == id {
			st.Slots.Options = ""
		}
		st.Connections = append(st.Connections[:idx], st.Connections[idx+1:]...)
		if err := storeSettingsTx(ctx, tx, st); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) SetModeDefault(ctx context.Context, mode storespec.NarratorMode, presetID storespec.PresetID) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		st, err := readSettings(ctx, tx)
		if err != nil {
			return struct{}{}, false, err
		}
		if !support.ValidNarratorMode(mode) {
			return struct{}{}, false, storespec.ErrInvalidInput
		}
		p, err := s.resolvePreset(ctx, tx, presetID)
		if err != nil {
			if errors.Is(err, storespec.ErrNotFound) {
				return struct{}{}, false, storespec.ErrNotFound
			}
			return struct{}{}, false, err
		}
		allowed := false
		for _, m := range p.AllowedModes {
			if m == mode {
				allowed = true
				break
			}
		}
		if !allowed {
			return struct{}{}, false, storespec.ErrPresetModeNotAllowed
		}
		if st.ModeDefaults == nil {
			st.ModeDefaults = map[storespec.NarratorMode]storespec.ModePresetBundle{}
		}
		b := st.ModeDefaults[mode]
		switch p.Kind {
		case storespec.PresetSystem:
			b.System = presetID
		case storespec.PresetQuantifier:
			b.Quantifier = presetID
		case storespec.PresetImpersonate:
			b.Impersonate = presetID
		case storespec.PresetOptions:
			b.Options = presetID
		default:
			return struct{}{}, false, storespec.ErrInvalidInput
		}
		st.ModeDefaults[mode] = b
		if err := storeSettingsTx(ctx, tx, st); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func bundleContains(b storespec.ModePresetBundle, id storespec.PresetID) bool {
	return b.System == id || b.Quantifier == id || b.Impersonate == id || b.Options == id
}
```

```go
// file: internal/adapters/storage/deepseek/impl/game.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func (s *Store) ActiveGame(ctx context.Context) (storespec.GameID, bool, error) {
	var active sql.NullInt64
	err := s.h.Reader.QueryRowContext(ctx, `SELECT active_game_id FROM app_state WHERE id=1`).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if !active.Valid {
		return 0, false, nil
	}
	id := storespec.GameID(active.Int64)
	ok, err := existsGame(ctx, s.h.Reader, id)
	if err != nil {
		return 0, false, err
	}
	if !ok {
		return 0, false, readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	return id, true, nil
}

func (s *Store) SetActiveGame(ctx context.Context, id storespec.GameID) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		ok, err := existsGame(ctx, tx, id)
		if err != nil {
			return struct{}{}, false, err
		}
		if !ok {
			return struct{}{}, false, storespec.ErrNotFound
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO app_state(id, active_game_id) VALUES(1, ?) ON CONFLICT(id) DO UPDATE SET active_game_id=excluded.active_game_id`, id); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) Game(ctx context.Context, id storespec.GameID) (storespec.Game, error) {
	return readGame(ctx, s.h.Reader, id)
}

func (s *Store) ListSavedGames(ctx context.Context, page, pageSize int) (storespec.GamePage, error) {
	if pageSize <= 0 {
		pageSize = storespec.DefaultGamesPageSize
	}
	if page < 1 {
		page = 1
	}
	var active sql.NullInt64
	err := s.h.Reader.QueryRowContext(ctx, `SELECT active_game_id FROM app_state WHERE id=1`).Scan(&active)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return storespec.GamePage{}, err
	}
	var exclude int64 = -1
	if active.Valid {
		id := storespec.GameID(active.Int64)
		ok, err := existsGame(ctx, s.h.Reader, id)
		if err != nil {
			return storespec.GamePage{}, err
		}
		if !ok {
			return storespec.GamePage{}, readErr(storespec.RecordGame, storespec.ErrNotFound)
		}
		exclude = active.Int64
	}
	var total int
	if err := s.h.Reader.QueryRowContext(ctx, `SELECT COUNT(*) FROM games WHERE game_id <> ?`, exclude).Scan(&total); err != nil {
		return storespec.GamePage{}, err
	}
	if total == 0 {
		return storespec.GamePage{Items: []storespec.Game{}, Total: 0, Page: 1, PageSize: pageSize}, nil
	}
	lastPage := (total + pageSize - 1) / pageSize
	if page > lastPage {
		page = lastPage
	}
	rows, err := s.h.Reader.QueryContext(ctx, `SELECT game_id, world_key, persona_key, name, display_name, created_at_ns, updated_at_ns, settings_json, failure_json FROM games WHERE game_id <> ? ORDER BY updated_at_ns DESC, game_id DESC LIMIT ? OFFSET ?`, exclude, pageSize, (page-1)*pageSize)
	if err != nil {
		return storespec.GamePage{}, err
	}
	items := make([]storespec.Game, 0)
	for rows.Next() {
		var id storespec.GameID
		var wk storespec.WorldKey
		var pk storespec.PersonaKey
		var name, dn, sj string
		var created, updated int64
		var fj sql.NullString
		if err := rows.Scan(&id, &wk, &pk, &name, &dn, &created, &updated, &sj, &fj); err != nil {
			rows.Close()
			return storespec.GamePage{}, err
		}
		g, err := decodeGame(id, wk, pk, name, dn, created, updated, sj, fj)
		if err != nil {
			rows.Close()
			return storespec.GamePage{}, err
		}
		items = append(items, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return storespec.GamePage{}, err
	}
	rows.Close()
	return storespec.GamePage{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Store) ListAllGameIDs(ctx context.Context) ([]storespec.GameID, error) {
	rows, err := s.h.Reader.QueryContext(ctx, `SELECT game_id FROM games ORDER BY game_id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]storespec.GameID, 0)
	for rows.Next() {
		var id storespec.GameID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Store) insertOpening(ctx context.Context, tx *sql.Tx, gameID storespec.GameID, world storespec.World, persona storespec.Persona, nowNS int64) error {
	chars, err := s.visibleCharacters(ctx, tx, world.Key)
	if err != nil {
		return err
	}
	vis := map[storespec.CharacterID]bool{}
	for _, c := range chars {
		vis[c.ID] = true
	}
	now := timeFromNS(nowNS)
	userName := strings.TrimSpace(persona.Name)
	firstObjective := storespec.ObjectiveKey("")
	if len(world.Objectives) > 0 {
		firstObjective = world.Objectives[0].Key
	}
	if len(world.Scenarios) == 0 {
		state := storespec.SwipeState{
			CurrentRoomID: "start",
			AddedRooms:    map[storespec.RoomID]storespec.AddedRoom{},
			CharactersPresent: []storespec.CharacterID{},
			Encounters:    map[storespec.CharacterID]storespec.Encounter{},
			FiredTriggers: []storespec.TriggerKey{},
			LoadedEntries: storespec.LoadedEntries{Characters: map[storespec.CharacterID]storespec.MessageID{}, Lore: map[storespec.LoreKey]storespec.MessageID{}},
			ObjectiveProgress: storespec.ObjectiveProgress{CurrentKey: firstObjective},
		}
		_, err := insertMessageWithSwipes(ctx, tx, gameID, storespec.MessageOpeningNarration, now, 0, []storespec.Swipe{{Index: 0, Text: "", State: state}})
		return err
	}
	swipes := make([]storespec.Swipe, 0, len(world.Scenarios))
	active := 0
	for i, sc := range world.Scenarios {
		room := sc.StartingRoomID
		if room == "" {
			room = "start"
		}
		charsPresent := make([]storespec.CharacterID, 0)
		encounters := map[storespec.CharacterID]storespec.Encounter{}
		seen := map[storespec.CharacterID]bool{}
		for _, cid := range sc.Characters {
			if vis[cid] && !seen[cid] {
				seen[cid] = true
				charsPresent = append(charsPresent, cid)
				encounters[cid] = storespec.Encounter{TimesMet: 1, CurrentlyMeeting: true}
			}
		}
		var fired []storespec.TriggerKey
		if sc.FiredTriggers != nil {
			fired = append([]storespec.TriggerKey{}, sc.FiredTriggers...)
		}
		text := sc.Text
		if userName != "" {
			text = strings.ReplaceAll(text, "{{user}}", userName)
		}
		obj := sc.Objective
		if obj == "" && len(world.Objectives) > 0 {
			obj = world.Objectives[0].Key
		}
		state := storespec.SwipeState{
			CurrentRoomID: room,
			AddedRooms: map[storespec.RoomID]storespec.AddedRoom{},
			CharactersPresent: charsPresent,
			Encounters: encounters,
			FiredTriggers: fired,
			LoadedEntries: storespec.LoadedEntries{Characters: map[storespec.CharacterID]storespec.MessageID{}, Lore: map[storespec.LoreKey]storespec.MessageID{}},
			ObjectiveProgress: storespec.ObjectiveProgress{CurrentKey: obj},
		}
		swipes = append(swipes, storespec.Swipe{Index: i, Text: text, State: state})
		if world.DefaultScenarioID != "" && sc.ID == world.DefaultScenarioID && active == 0 {
			active = i
		}
	}
	_, err = insertMessageWithSwipes(ctx, tx, gameID, storespec.MessageOpeningNarration, now, active, swipes)
	return err
}

func (s *Store) CreateGame(ctx context.Context, g storespec.NewGame) (storespec.GameID, error) {
	if strings.TrimSpace(g.Name) == "" || strings.TrimSpace(g.DisplayName) == "" {
		return 0, storespec.ErrInvalidInput
	}
	id, err := doWrite(s, ctx, func(tx *sql.Tx) (storespec.GameID, bool, error) {
		world, err := s.resolveWorld(ctx, tx, g.WorldKey)
		if err != nil {
			return 0, false, err
		}
		persona, err := s.resolvePersona(ctx, tx, g.PersonaKey)
		if err != nil {
			return 0, false, err
		}
		if persona.WorldKey != "" && persona.WorldKey != g.WorldKey {
			return 0, false, storespec.ErrPersonaMismatch
		}
		var one int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM games WHERE name=?`, g.Name).Scan(&one)
		if err == nil {
			return 0, false, storespec.ErrDuplicateName
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, false, err
		}
		now := s.now()
		sj, err := json.Marshal(g.Settings)
		if err != nil {
			return 0, false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO games(world_key, persona_key, name, display_name, created_at_ns, updated_at_ns, settings_json, failure_json) VALUES(?,?,?,?,?,?,?,NULL)`, g.WorldKey, g.PersonaKey, g.Name, strings.TrimSpace(g.DisplayName), now.UnixNano(), now.UnixNano(), string(sj))
		if err != nil {
			return 0, false, err
		}
		lid, err := res.LastInsertId()
		if err != nil {
			return 0, false, err
		}
		newID := storespec.GameID(lid)
		if err := s.insertOpening(ctx, tx, newID, world, persona, now.UnixNano()); err != nil {
			return 0, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO docks(game_id, offered_json, failure_json) VALUES(?, 'null', NULL)`, newID); err != nil {
			return 0, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO app_state(id, active_game_id) VALUES(1, ?) ON CONFLICT(id) DO UPDATE SET active_game_id=excluded.active_game_id`, newID); err != nil {
			return 0, false, err
		}
		return newID, true, nil
	})
	return id, err
}

func (s *Store) ResetGame(ctx context.Context, id storespec.GameID, newName string) (storespec.GameID, error) {
	if strings.TrimSpace(newName) == "" {
		return 0, storespec.ErrInvalidInput
	}
	newID, err := doWrite(s, ctx, func(tx *sql.Tx) (storespec.GameID, bool, error) {
		old, err := readGame(ctx, tx, id)
		if err != nil {
			return 0, false, err
		}
		world, err := s.resolveWorld(ctx, tx, old.WorldKey)
		if err != nil {
			return 0, false, err
		}
		persona, err := s.resolvePersona(ctx, tx, old.PersonaKey)
		if err != nil {
			return 0, false, err
		}
		if newName == old.Name {
			return 0, false, storespec.ErrDuplicateName
		}
		var one int
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM games WHERE name=?`, newName).Scan(&one)
		if err == nil {
			return 0, false, storespec.ErrDuplicateName
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return 0, false, err
		}
		now := s.now()
		sj, err := json.Marshal(old.Settings)
		if err != nil {
			return 0, false, err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO games(world_key, persona_key, name, display_name, created_at_ns, updated_at_ns, settings_json, failure_json) VALUES(?,?,?,?,?,?,?,NULL)`, old.WorldKey, old.PersonaKey, newName, old.DisplayName, now.UnixNano(), now.UnixNano(), string(sj))
		if err != nil {
			return 0, false, err
		}
		lid, err := res.LastInsertId()
		if err != nil {
			return 0, false, err
		}
		nid := storespec.GameID(lid)
		if _, err := tx.ExecContext(ctx, `UPDATE llm_messages SET game_id=? WHERE game_id=?`, nid, id); err != nil {
			return 0, false, err
		}
		if err := s.insertOpening(ctx, tx, nid, world, persona, now.UnixNano()); err != nil {
			return 0, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO docks(game_id, offered_json, failure_json) VALUES(?, 'null', NULL)`, nid); err != nil {
			return 0, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM games WHERE game_id=?`, id); err != nil {
			return 0, false, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO app_state(id, active_game_id) VALUES(1, ?) ON CONFLICT(id) DO UPDATE SET active_game_id=excluded.active_game_id`, nid); err != nil {
			return 0, false, err
		}
		return nid, true, nil
	})
	return newID, err
}

func (s *Store) DeleteGame(ctx context.Context, id storespec.GameID) error {
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		ok, err := existsGame(ctx, tx, id)
		if err != nil {
			return struct{}{}, false, err
		}
		if !ok {
			return struct{}{}, false, nil
		}
		var active sql.NullInt64
		err = tx.QueryRowContext(ctx, `SELECT active_game_id FROM app_state WHERE id=1`).Scan(&active)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, false, err
		}
		if active.Valid && active.Int64 == int64(id) {
			return struct{}{}, false, storespec.ErrActiveGame
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM llm_messages WHERE game_id=?`, id); err != nil {
			return struct{}{}, false, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM games WHERE game_id=?`, id); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) Story(ctx context.Context, id storespec.GameID) ([]storespec.Message, error) {
	return readStory(ctx, s.h.Reader, id)
}

func (s *Store) Dock(ctx context.Context, id storespec.GameID) (storespec.Dock, error) {
	return readDock(ctx, s.h.Reader, id)
}

func (s *Store) RewriteChats(ctx context.Context, id storespec.GameID) (map[storespec.MessageID]storespec.RewriteChat, error) {
	return readRewriteChats(ctx, s.h.Reader, id)
}

func (s *Store) MemoryEntries(ctx context.Context, id storespec.GameID) ([]storespec.MemoryEntry, error) {
	return readActiveMemoryEntries(ctx, s.h.Reader, id)
}

func (s *Store) CardChanges(ctx context.Context, id storespec.GameID) ([]storespec.CardChange, error) {
	return readActiveCardChanges(ctx, s.h.Reader, id)
}
```

```go
// file: internal/adapters/storage/deepseek/impl/tx.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

type gameTx struct {
	s       *Store
	ctx     context.Context
	tx      *sql.Tx
	gameID  storespec.GameID
	mutated bool
}

func (t *gameTx) mark() { t.mutated = true }

func (s *Store) Update(ctx context.Context, gameID storespec.GameID, fn func(storespec.GameTx) error) error {
	tx, err := s.h.Writer.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
		if !committed {
			_ = tx.Rollback()
		}
	}()
	ok, err := existsGame(ctx, tx, gameID)
	if err != nil {
		return err
	}
	if !ok {
		return readErr(storespec.RecordGame, storespec.ErrNotFound)
	}
	gtx := &gameTx{s: s, ctx: ctx, tx: tx, gameID: gameID}
	if err := fn(gtx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	if gtx.mutated {
		s.fireCommit()
	}
	return nil
}

func (t *gameTx) Game() (storespec.Game, error) {
	return readGame(t.ctx, t.tx, t.gameID)
}
func (t *gameTx) Story() ([]storespec.Message, error) {
	return readStory(t.ctx, t.tx, t.gameID)
}
func (t *gameTx) Dock() (storespec.Dock, error) {
	return readDock(t.ctx, t.tx, t.gameID)
}
func (t *gameTx) RewriteChats() (map[storespec.MessageID]storespec.RewriteChat, error) {
	return readRewriteChats(t.ctx, t.tx, t.gameID)
}
func (t *gameTx) MemoryEntries() ([]storespec.MemoryEntry, error) {
	return readActiveMemoryEntries(t.ctx, t.tx, t.gameID)
}
func (t *gameTx) CardChanges() ([]storespec.CardChange, error) {
	return readActiveCardChanges(t.ctx, t.tx, t.gameID)
}

func (t *gameTx) messageInfo(msgID storespec.MessageID) (storespec.MessageKind, int, error) {
	var kind string
	var active int
	err := t.tx.QueryRowContext(t.ctx, `SELECT kind, active_swipe_index FROM messages WHERE message_id=? AND game_id=?`, msgID, t.gameID).Scan(&kind, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, storespec.ErrNotFound
	}
	if err != nil {
		return "", 0, err
	}
	return storespec.MessageKind(kind), active, nil
}

func (t *gameTx) ensureLast(msgID storespec.MessageID) (storespec.MessageKind, int, error) {
	kind, active, err := t.messageInfo(msgID)
	if err != nil {
		return "", 0, err
	}
	var max sql.NullInt64
	if err := t.tx.QueryRowContext(t.ctx, `SELECT MAX(message_id) FROM messages WHERE game_id=?`, t.gameID).Scan(&max); err != nil {
		return "", 0, err
	}
	if !max.Valid || max.Int64 != int64(msgID) {
		return "", 0, storespec.ErrNotLastMessage
	}
	return kind, active, nil
}

func (t *gameTx) countSwipes(msgID storespec.MessageID) (int, error) {
	var n int
	err := t.tx.QueryRowContext(t.ctx, `SELECT COUNT(*) FROM swipes WHERE message_id=?`, msgID).Scan(&n)
	return n, err
}

func (t *gameTx) requireSwipe(msgID storespec.MessageID, swipeIndex int) error {
	var one int
	err := t.tx.QueryRowContext(t.ctx, `SELECT 1 FROM swipes s JOIN messages m ON m.message_id=s.message_id WHERE s.message_id=? AND s.swipe_index=? AND m.game_id=?`, msgID, swipeIndex, t.gameID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.ErrNotFound
	}
	return err
}

func (t *gameTx) loadSwipeData(msgID storespec.MessageID, idx int) (*storespec.EventRecord, string, string, storespec.SwipeState, error) {
	var ev, st sql.NullString
	var guide, imp string
	var state storespec.SwipeState
	err := t.tx.QueryRowContext(t.ctx, `SELECT event_record_json, guide_direction, impersonate_direction, state_json FROM swipes WHERE message_id=? AND swipe_index=?`, msgID, idx).Scan(&ev, &guide, &imp, &st)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", "", state, storespec.ErrNotFound
	}
	if err != nil {
		return nil, "", "", state, err
	}
	if !st.Valid || strings.TrimSpace(st.String) == "" || strings.TrimSpace(st.String) == "null" {
		return nil, "", "", state, readErr(storespec.RecordStory, errors.New("missing swipe state"))
	}
	if err := json.Unmarshal([]byte(st.String), &state); err != nil {
		return nil, "", "", state, readErr(storespec.RecordStory, err)
	}
	var er *storespec.EventRecord
	if ev.Valid && strings.TrimSpace(ev.String) != "" && strings.TrimSpace(ev.String) != "null" {
		var e storespec.EventRecord
		if err := json.Unmarshal([]byte(ev.String), &e); err != nil {
			return nil, "", "", state, readErr(storespec.RecordStory, err)
		}
		er = &e
	}
	return er, guide, imp, state, nil
}

func (t *gameTx) SaveText(entries ...storespec.NewMessage) ([]storespec.MessageID, error) {
	if len(entries) == 0 {
		return nil, storespec.ErrInvalidInput
	}
	for _, e := range entries {
		if !support.ValidMessageKind(e.Kind) {
			return nil, storespec.ErrInvalidInput
		}
	}
	ids := make([]storespec.MessageID, 0, len(entries))
	emptyDock := false
	for _, e := range entries {
		ts := e.Timestamp
		if ts.IsZero() {
			ts = t.s.now()
		} else {
			ts = ts.UTC()
		}
		sw := storespec.Swipe{Index: 0, Text: e.Swipe.Text, EventRecord: e.Swipe.EventRecord, GuideDirection: e.Swipe.GuideDirection, ImpersonateDirection: e.Swipe.ImpersonateDirection, State: e.Swipe.State}
		id, err := insertMessageWithSwipes(t.ctx, t.tx, t.gameID, e.Kind, ts, 0, []storespec.Swipe{sw})
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
		if support.IsNarrationKind(e.Kind) {
			emptyDock = true
		}
	}
	if emptyDock {
		if err := emptyDockTx(t.ctx, t.tx, t.gameID); err != nil {
			return nil, err
		}
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return nil, err
	}
	t.mark()
	return ids, nil
}

func (t *gameTx) AddSwipe(msgID storespec.MessageID, swipe storespec.NewSwipe) (int, error) {
	kind, _, err := t.ensureLast(msgID)
	if err != nil {
		return 0, err
	}
	n, err := t.countSwipes(msgID)
	if err != nil {
		return 0, err
	}
	idx := n
	if err := insertSwipe(t.ctx, t.tx, msgID, idx, swipe.Text, swipe.EventRecord, swipe.GuideDirection, swipe.ImpersonateDirection, swipe.State); err != nil {
		return 0, err
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE messages SET active_swipe_index=? WHERE message_id=? AND game_id=?`, idx, msgID, t.gameID); err != nil {
		return 0, err
	}
	if support.IsNarrationKind(kind) {
		if err := emptyDockTx(t.ctx, t.tx, t.gameID); err != nil {
			return 0, err
		}
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return 0, err
	}
	t.mark()
	return idx, nil
}

func (t *gameTx) AddEvent(msg storespec.NewMessage) (storespec.MessageID, error) {
	kind := msg.Kind
	if kind == "" {
		kind = storespec.MessageEventNarration
	} else if kind != storespec.MessageEventNarration {
		return 0, storespec.ErrInvalidInput
	}
	ts := msg.Timestamp
	if ts.IsZero() {
		ts = t.s.now()
	} else {
		ts = ts.UTC()
	}
	sw := storespec.Swipe{Index: 0, Text: msg.Swipe.Text, EventRecord: msg.Swipe.EventRecord, GuideDirection: msg.Swipe.GuideDirection, ImpersonateDirection: msg.Swipe.ImpersonateDirection, State: msg.Swipe.State}
	id, err := insertMessageWithSwipes(t.ctx, t.tx, t.gameID, kind, ts, 0, []storespec.Swipe{sw})
	if err != nil {
		return 0, err
	}
	if err := emptyDockTx(t.ctx, t.tx, t.gameID); err != nil {
		return 0, err
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return 0, err
	}
	t.mark()
	return id, nil
}

func (t *gameTx) SaveReading(msgID storespec.MessageID, state storespec.SwipeState) error {
	_, active, err := t.messageInfo(msgID)
	if err != nil {
		return err
	}
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	res, err := t.tx.ExecContext(t.ctx, `UPDATE swipes SET state_json=? WHERE message_id=? AND swipe_index=?`, string(b), msgID, active)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return storespec.ErrNotFound
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) EditMessage(msgID storespec.MessageID, text string) error {
	_, active, err := t.messageInfo(msgID)
	if err != nil {
		return err
	}
	res, err := t.tx.ExecContext(t.ctx, `UPDATE swipes SET text=? WHERE message_id=? AND swipe_index=?`, text, msgID, active)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return storespec.ErrNotFound
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) SetRoom(msgID storespec.MessageID, roomID storespec.RoomID, addedRoom *storespec.AddedRoom) error {
	_, active, err := t.ensureLast(msgID)
	if err != nil {
		return err
	}
	if addedRoom != nil && addedRoom.ID != "" && addedRoom.ID != roomID {
		return storespec.ErrInvalidInput
	}
	_, _, _, state, err := t.loadSwipeData(msgID, active)
	if err != nil {
		return err
	}
	state.CurrentRoomID = roomID
	state.PlayerChosenRoom = true
	if addedRoom != nil {
		ar := *addedRoom
		if ar.ID == "" {
			ar.ID = roomID
		}
		if state.AddedRooms == nil {
			state.AddedRooms = map[storespec.RoomID]storespec.AddedRoom{}
		}
		state.AddedRooms[roomID] = ar
	}
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	res, err := t.tx.ExecContext(t.ctx, `UPDATE swipes SET state_json=? WHERE message_id=? AND swipe_index=?`, string(b), msgID, active)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return storespec.ErrNotFound
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) SwitchSwipe(msgID storespec.MessageID, swipeIndex int) error {
	_, _, err := t.ensureLast(msgID)
	if err != nil {
		return err
	}
	n, err := t.countSwipes(msgID)
	if err != nil {
		return err
	}
	if swipeIndex < 0 || swipeIndex >= n {
		return storespec.ErrInvalidInput
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE messages SET active_swipe_index=? WHERE message_id=? AND game_id=?`, swipeIndex, msgID, t.gameID); err != nil {
		return err
	}
	if err := emptyDockTx(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	if err := clearGameFailureTx(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) DeleteLast() error {
	var count int
	if err := t.tx.QueryRowContext(t.ctx, `SELECT COUNT(*) FROM messages WHERE game_id=?`, t.gameID).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return storespec.ErrNotFound
	}
	if count == 1 {
		return storespec.ErrCannotDeleteOpening
	}
	var max sql.NullInt64
	if err := t.tx.QueryRowContext(t.ctx, `SELECT MAX(message_id) FROM messages WHERE game_id=?`, t.gameID).Scan(&max); err != nil {
		return err
	}
	if _, err := t.tx.ExecContext(t.ctx, `DELETE FROM messages WHERE message_id=? AND game_id=?`, max.Int64, t.gameID); err != nil {
		return err
	}
	if err := emptyDockTx(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	if err := clearGameFailureTx(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) SetFailure(line *storespec.FailureLine) error {
	var v any
	if line != nil {
		b, err := json.Marshal(line)
		if err != nil {
			return err
		}
		v = string(b)
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE games SET failure_json=? WHERE game_id=?`, v, t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) SetDock(dock storespec.Dock) error {
	oj, err := json.Marshal(dock.Offered)
	if err != nil {
		return err
	}
	var fj any
	if dock.Failure != nil {
		b, err := json.Marshal(dock.Failure)
		if err != nil {
			return err
		}
		fj = string(b)
	}
	if _, err := t.tx.ExecContext(t.ctx, `INSERT INTO docks(game_id, offered_json, failure_json) VALUES(?,?,?) ON CONFLICT(game_id) DO UPDATE SET offered_json=excluded.offered_json, failure_json=excluded.failure_json`, t.gameID, string(oj), fj); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) UpdateGameSettings(displayName string, settings storespec.GameSettings) error {
	dn := strings.TrimSpace(displayName)
	if dn == "" {
		return storespec.ErrInvalidInput
	}
	sj, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE games SET display_name=?, settings_json=?, updated_at_ns=? WHERE game_id=?`, dn, string(sj), t.s.now().UnixNano(), t.gameID); err != nil {
		return err
	}
	t.mark()
	return nil
}
```

```go
// file: internal/adapters/storage/deepseek/impl/tx_rewrite.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func (t *gameTx) AddChatRequest(msgID storespec.MessageID, text string) (storespec.RequestID, error) {
	if _, _, err := t.messageInfo(msgID); err != nil {
		return 0, err
	}
	if _, err := t.tx.ExecContext(t.ctx, `INSERT OR IGNORE INTO rewrite_chats(message_id, game_id) VALUES(?,?)`, msgID, t.gameID); err != nil {
		return 0, err
	}
	res, err := t.tx.ExecContext(t.ctx, `INSERT INTO rewrite_requests(message_id, text, shown_draft) VALUES(?,?, -1)`, msgID, text)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	t.mark()
	return storespec.RequestID(id), nil
}

func (t *gameTx) StoreDraft(msgID storespec.MessageID, reqID storespec.RequestID, text string) (storespec.DraftID, error) {
	if _, _, err := t.messageInfo(msgID); err != nil {
		return 0, err
	}
	var one int
	err := t.tx.QueryRowContext(t.ctx, `SELECT 1 FROM rewrite_requests rr JOIN rewrite_chats rc ON rc.message_id=rr.message_id WHERE rr.request_id=? AND rc.message_id=?`, reqID, msgID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, storespec.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	var pos int
	if err := t.tx.QueryRowContext(t.ctx, `SELECT COUNT(*) FROM drafts WHERE request_id=?`, reqID).Scan(&pos); err != nil {
		return 0, err
	}
	res, err := t.tx.ExecContext(t.ctx, `INSERT INTO drafts(request_id, text, used, created_at_ns, position) VALUES(?,?,0,?,?)`, reqID, text, t.s.now().UnixNano(), pos)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE rewrite_requests SET shown_draft=? WHERE request_id=?`, pos, reqID); err != nil {
		return 0, err
	}
	t.mark()
	return storespec.DraftID(id), nil
}

func (t *gameTx) ShowDraft(msgID storespec.MessageID, reqID storespec.RequestID, draftIndex int) error {
	if _, _, err := t.messageInfo(msgID); err != nil {
		return err
	}
	var one int
	err := t.tx.QueryRowContext(t.ctx, `SELECT 1 FROM rewrite_requests WHERE request_id=? AND message_id=?`, reqID, msgID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.ErrNotFound
	}
	if err != nil {
		return err
	}
	var last sql.NullInt64
	if err := t.tx.QueryRowContext(t.ctx, `SELECT MAX(request_id) FROM rewrite_requests WHERE message_id=?`, msgID).Scan(&last); err != nil {
		return err
	}
	if !last.Valid || last.Int64 != int64(reqID) {
		return storespec.ErrInvalidInput
	}
	var count int
	if err := t.tx.QueryRowContext(t.ctx, `SELECT COUNT(*) FROM drafts WHERE request_id=?`, reqID).Scan(&count); err != nil {
		return err
	}
	if draftIndex < 0 || draftIndex >= count {
		return storespec.ErrInvalidDraftIndex
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE rewrite_requests SET shown_draft=? WHERE request_id=?`, draftIndex, reqID); err != nil {
		return err
	}
	t.mark()
	return nil
}

func (t *gameTx) UseDraft(msgID storespec.MessageID, draftID storespec.DraftID) (int, error) {
	kind, active, err := t.ensureLast(msgID)
	if err != nil {
		return 0, err
	}
	var text string
	var used int
	err = t.tx.QueryRowContext(t.ctx, `SELECT d.text, d.used FROM drafts d JOIN rewrite_requests rr ON rr.request_id=d.request_id JOIN rewrite_chats rc ON rc.message_id=rr.message_id WHERE d.draft_id=? AND rc.message_id=?`, draftID, msgID).Scan(&text, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, storespec.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if used != 0 {
		return 0, storespec.ErrDraftUsed
	}
	ev, guide, imp, state, err := t.loadSwipeData(msgID, active)
	if err != nil {
		return 0, err
	}
	n, err := t.countSwipes(msgID)
	if err != nil {
		return 0, err
	}
	newIdx := n
	if err := insertSwipe(t.ctx, t.tx, msgID, newIdx, text, ev, guide, imp, state); err != nil {
		return 0, err
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE messages SET active_swipe_index=? WHERE message_id=? AND game_id=?`, newIdx, msgID, t.gameID); err != nil {
		return 0, err
	}
	if _, err := t.tx.ExecContext(t.ctx, `UPDATE drafts SET used=1 WHERE draft_id=?`, draftID); err != nil {
		return 0, err
	}
	pos := map[storespec.MessageID]int{}
	prows, err := t.tx.QueryContext(t.ctx, `SELECT message_id FROM messages WHERE game_id=? ORDER BY message_id ASC`, t.gameID)
	if err != nil {
		return 0, err
	}
	pi := 0
	for prows.Next() {
		var mid storespec.MessageID
		if err := prows.Scan(&mid); err != nil {
			prows.Close()
			return 0, err
		}
		pos[mid] = pi
		pi++
	}
	if err := prows.Err(); err != nil {
		prows.Close()
		return 0, err
	}
	prows.Close()
	posMsg := pos[msgID]
	type memRef struct {
		id          storespec.MemoryEntryID
		first, last storespec.MessageID
	}
	mrefs := make([]memRef, 0)
	mrows, err := t.tx.QueryContext(t.ctx, `SELECT memory_entry_id, first_message_id, last_message_id FROM memory_entries WHERE owning_message_id=? AND owning_swipe_index=?`, msgID, active)
	if err != nil {
		return 0, err
	}
	for mrows.Next() {
		var r memRef
		if err := mrows.Scan(&r.id, &r.first, &r.last); err != nil {
			mrows.Close()
			return 0, err
		}
		mrefs = append(mrefs, r)
	}
	if err := mrows.Err(); err != nil {
		mrows.Close()
		return 0, err
	}
	mrows.Close()
	for _, r := range mrefs {
		fp, ok1 := pos[r.first]
		lp, ok2 := pos[r.last]
		covers := ok1 && ok2 && fp <= posMsg && posMsg <= lp
		if covers {
			continue
		}
		if _, err := t.tx.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id, owning_message_id, owning_swipe_index, first_message_id, last_message_id, story_time, place, took_part_json, others_json, what_happened, position) SELECT game_id, owning_message_id, ?, first_message_id, last_message_id, story_time, place, took_part_json, others_json, what_happened, position FROM memory_entries WHERE memory_entry_id=?`, newIdx, r.id); err != nil {
			return 0, err
		}
	}
	if _, err := t.tx.ExecContext(t.ctx, `INSERT INTO card_changes(game_id, owning_message_id, owning_swipe_index, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at_ns) SELECT game_id, owning_message_id, ?, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at_ns FROM card_changes WHERE owning_message_id=? AND owning_swipe_index=? AND source_message_id<>?`, newIdx, msgID, active, msgID); err != nil {
		return 0, err
	}
	if support.IsNarrationKind(kind) {
		if err := emptyDockTx(t.ctx, t.tx, t.gameID); err != nil {
			return 0, err
		}
	}
	if err := t.s.bumpGame(t.ctx, t.tx, t.gameID); err != nil {
		return 0, err
	}
	t.mark()
	return newIdx, nil
}

func (t *gameTx) SaveMemoryEntries(msgID storespec.MessageID, swipeIndex int, entries []storespec.NewMemoryEntry) ([]storespec.MemoryEntryID, error) {
	if err := t.requireSwipe(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		t.mark()
		return nil, nil
	}
	ids := make([]storespec.MemoryEntryID, 0, len(entries))
	for _, e := range entries {
		tp := e.TookPart
		if tp == nil {
			tp = []string{}
		}
		ot := e.Others
		if ot == nil {
			ot = []string{}
		}
		tpj, err := json.Marshal(tp)
		if err != nil {
			return nil, err
		}
		otj, err := json.Marshal(ot)
		if err != nil {
			return nil, err
		}
		res, err := t.tx.ExecContext(t.ctx, `INSERT INTO memory_entries(game_id, owning_message_id, owning_swipe_index, first_message_id, last_message_id, story_time, place, took_part_json, others_json, what_happened, position) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, t.gameID, msgID, swipeIndex, e.FirstMessageID, e.LastMessageID, e.StoryTime, e.Place, string(tpj), string(otj), e.WhatHappened, e.Position)
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, storespec.MemoryEntryID(id))
	}
	t.mark()
	return ids, nil
}

func (t *gameTx) SaveCardChanges(msgID storespec.MessageID, swipeIndex int, changes []storespec.NewCardChange) ([]storespec.CardChangeID, error) {
	if err := t.requireSwipe(msgID, swipeIndex); err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		t.mark()
		return nil, nil
	}
	ids := make([]storespec.CardChangeID, 0, len(changes))
	for _, c := range changes {
		origin := c.Origin
		if origin == "" {
			origin = storespec.OriginMemoryWriter
		}
		res, err := t.tx.ExecContext(t.ctx, `INSERT INTO card_changes(game_id, owning_message_id, owning_swipe_index, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at_ns) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, t.gameID, msgID, swipeIndex, string(origin), c.SourceMessageID, string(c.TargetKind), c.TargetID, c.TargetName, string(c.Field), string(c.PartnerKind), c.PartnerID, c.PartnerName, c.ReplacedText, c.NewText, t.s.now().UnixNano())
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, storespec.CardChangeID(id))
	}
	t.mark()
	return ids, nil
}

func (t *gameTx) SaveManualCardChange(c storespec.NewCardChange) (storespec.CardChangeID, error) {
	origin := c.Origin
	if origin == "" {
		origin = storespec.OriginPlayer
	}
	res, err := t.tx.ExecContext(t.ctx, `INSERT INTO card_changes(game_id, owning_message_id, owning_swipe_index, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at_ns) VALUES(?, NULL, NULL, ?,?,?,?,?,?,?,?,?,?,?,?)`, t.gameID, string(origin), c.SourceMessageID, string(c.TargetKind), c.TargetID, c.TargetName, string(c.Field), string(c.PartnerKind), c.PartnerID, c.PartnerName, c.ReplacedText, c.NewText, t.s.now().UnixNano())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	t.mark()
	return storespec.CardChangeID(id), nil
}
```

```go
// file: internal/adapters/storage/deepseek/impl/llm.go
package impl

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

const llmColumns = `llm_message_id, game_id, role, kind, connection_name, provider, model, at_ns, raw_request, raw_response, parsed_text, error, unprompted_entries_json`

func scanLLMs(rows *sql.Rows) ([]storespec.LLMMessage, error) {
	out := make([]storespec.LLMMessage, 0)
	for rows.Next() {
		var m storespec.LLMMessage
		var gid sql.NullInt64
		var role, kind, unprompted string
		var at int64
		var rawReq, rawResp []byte
		if err := rows.Scan(&m.ID, &gid, &role, &kind, &m.ConnectionName, &m.Provider, &m.Model, &at, &rawReq, &rawResp, &m.ParsedText, &m.Error, &unprompted); err != nil {
			return nil, err
		}
		if gid.Valid {
			v := storespec.GameID(gid.Int64)
			m.GameID = &v
		}
		m.Role = storespec.Role(role)
		m.Kind = storespec.CallKind(kind)
		m.At = timeFromNS(at)
		m.RawRequest = append([]byte{}, rawReq...)
		m.RawResponse = append([]byte{}, rawResp...)
		if err := json.Unmarshal([]byte(unprompted), &m.UnpromptedEntries); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func queryLLMs(ctx context.Context, q queryer, query string, args ...any) ([]storespec.LLMMessage, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanLLMs(rows)
}

func (s *Store) RecordCall(ctx context.Context, msg storespec.LLMMessage) (int64, error) {
	if !support.ValidRole(msg.Role) || !support.ValidCallKind(msg.Kind) {
		return 0, storespec.ErrInvalidInput
	}
	at := msg.At
	if at.IsZero() {
		at = s.now()
	} else {
		at = at.UTC()
	}
	id, err := doWrite(s, ctx, func(tx *sql.Tx) (int64, bool, error) {
		if msg.GameID != nil {
			ok, err := existsGame(ctx, tx, *msg.GameID)
			if err != nil {
				return 0, false, err
			}
			if !ok {
				return 0, false, storespec.ErrNotFound
			}
		}
		var gid any
		if msg.GameID != nil {
			gid = *msg.GameID
		}
		entries := msg.UnpromptedEntries
		if entries == nil {
			entries = []string{}
		}
		ej, err := json.Marshal(entries)
		if err != nil {
			return 0, false, err
		}
		rawReq := append([]byte{}, msg.RawRequest...)
		rawResp := append([]byte{}, msg.RawResponse...)
		res, err := tx.ExecContext(ctx, `INSERT INTO llm_messages(game_id, role, kind, connection_name, provider, model, at_ns, raw_request, raw_response, parsed_text, error, unprompted_entries_json) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, gid, string(msg.Role), string(msg.Kind), msg.ConnectionName, msg.Provider, msg.Model, at.UnixNano(), rawReq, rawResp, msg.ParsedText, msg.Error, string(ej))
		if err != nil {
			return 0, false, err
		}
		lid, err := res.LastInsertId()
		if err != nil {
			return 0, false, err
		}
		return lid, true, nil
	})
	return id, err
}

func (s *Store) ListLLMMessages(ctx context.Context, gameFilter *storespec.GameID, limit int) ([]storespec.LLMMessage, error) {
	if limit <= 0 {
		limit = storespec.DefaultLLMMessagesLimit
	}
	if gameFilter == nil {
		return queryLLMs(ctx, s.h.Reader, `SELECT `+llmColumns+` FROM llm_messages ORDER BY llm_message_id DESC LIMIT ?`, limit)
	}
	return queryLLMs(ctx, s.h.Reader, `SELECT `+llmColumns+` FROM llm_messages WHERE game_id=? ORDER BY llm_message_id DESC LIMIT ?`, *gameFilter, limit)
}

func (s *Store) ListAllLLMMessages(ctx context.Context) ([]storespec.LLMMessage, error) {
	return queryLLMs(ctx, s.h.Reader, `SELECT `+llmColumns+` FROM llm_messages ORDER BY llm_message_id ASC`)
}

func (s *Store) NewestPerRole(ctx context.Context) (map[storespec.Role]storespec.LLMMessage, error) {
	rows, err := queryLLMs(ctx, s.h.Reader, `SELECT `+llmColumns+` FROM llm_messages WHERE llm_message_id IN (SELECT MAX(llm_message_id) FROM llm_messages GROUP BY role)`)
	if err != nil {
		return nil, err
	}
	out := map[storespec.Role]storespec.LLMMessage{}
	for _, m := range rows {
		out[m.Role] = m
	}
	return out, nil
}

func (s *Store) PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error) {
	if keepPerGame < 0 {
		return 0, storespec.ErrInvalidInput
	}
	n, err := doWrite(s, ctx, func(tx *sql.Tx) (int, bool, error) {
		res, err := tx.ExecContext(ctx, `WITH ranked AS (SELECT llm_message_id, ROW_NUMBER() OVER (PARTITION BY game_id ORDER BY llm_message_id DESC) AS rn FROM llm_messages), protected AS (SELECT MAX(llm_message_id) AS id FROM llm_messages GROUP BY role) DELETE FROM llm_messages WHERE llm_message_id IN (SELECT r.llm_message_id FROM ranked r WHERE r.rn > ? AND r.llm_message_id NOT IN (SELECT id FROM protected WHERE id IS NOT NULL))`, keepPerGame)
		if err != nil {
			return 0, false, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return 0, false, err
		}
		return int(affected), affected > 0, nil
	})
	return n, err
}

var _ = errors.Is
```

```go
// file: internal/adapters/storage/deepseek/impl/image.go
package impl

import (
	"context"
	"database/sql"
	"errors"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

func (s *Store) PutImage(ctx context.Context, img storespec.Image) error {
	if len(img.Data) == 0 || !support.ValidImageMIME(img.MIMEType) || !support.IsLowerHex64(img.Hash) || support.SHA256Hex(img.Data) != img.Hash {
		return storespec.ErrInvalidInput
	}
	_, err := doWrite(s, ctx, func(tx *sql.Tx) (struct{}, bool, error) {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM images WHERE hash=?`, img.Hash).Scan(&one)
		if err == nil {
			return struct{}{}, false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return struct{}{}, false, err
		}
		data := append([]byte{}, img.Data...)
		if _, err := tx.ExecContext(ctx, `INSERT INTO images(hash, mime_type, data) VALUES(?,?,?)`, img.Hash, img.MIMEType, data); err != nil {
			return struct{}{}, false, err
		}
		return struct{}{}, true, nil
	})
	return err
}

func (s *Store) Image(ctx context.Context, hash string) (storespec.Image, error) {
	var img storespec.Image
	var data []byte
	err := s.h.Reader.QueryRowContext(ctx, `SELECT hash, mime_type, data FROM images WHERE hash=?`, hash).Scan(&img.Hash, &img.MIMEType, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return storespec.Image{}, storespec.ErrNotFound
	}
	if err != nil {
		return storespec.Image{}, err
	}
	img.Data = append([]byte{}, data...)
	return img, nil
}
```

```go
// file: internal/adapters/storage/deepseek/impl/export.go
package impl

import (
	"context"
	"database/sql"
	"errors"
	"sort"

	"github.com/notsonormal/chronicler-engine-go/internal/adapters/storage/deepseek/support"
	"github.com/notsonormal/chronicler-engine-go/internal/application/storespec"
)

type swipeKey struct {
	msg storespec.MessageID
	idx int
}

func (s *Store) ExportGame(ctx context.Context, id storespec.GameID) (storespec.GameExport, error) {
	var zero storespec.GameExport
	tx, err := s.h.Reader.BeginTx(ctx, nil)
	if err != nil {
		return zero, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	g, err := readGame(ctx, tx, id)
	if err != nil {
		return zero, err
	}
	w, err := s.resolveWorld(ctx, tx, g.WorldKey)
	if err != nil {
		return zero, err
	}
	p, err := s.resolvePersona(ctx, tx, g.PersonaKey)
	if err != nil {
		return zero, err
	}
	st, err := readSettings(ctx, tx)
	if err != nil {
		return zero, err
	}
	chars, err := s.visibleCharacters(ctx, tx, g.WorldKey)
	if err != nil {
		return zero, err
	}
	story, err := readStory(ctx, tx, id)
	if err != nil {
		return zero, err
	}
	activeChanges, err := readActiveCardChanges(ctx, tx, id)
	if err != nil {
		return zero, err
	}
	allMem, err := readAllMemoryEntries(ctx, tx, id)
	if err != nil {
		return zero, err
	}
	allChanges, err := readAllCardChanges(ctx, tx, id)
	if err != nil {
		return zero, err
	}
	llms, err := queryLLMs(ctx, tx, `SELECT `+llmColumns+` FROM llm_messages WHERE game_id=? ORDER BY llm_message_id ASC`, id)
	if err != nil {
		return zero, err
	}
	memGroup := map[swipeKey][]storespec.MemoryEntry{}
	for _, m := range allMem {
		k := swipeKey{m.OwningMessageID, m.OwningSwipeIndex}
		memGroup[k] = append(memGroup[k], m)
	}
	ccGroup := map[swipeKey][]storespec.CardChange{}
	for _, c := range allChanges {
		if c.OwningMessageID != nil && c.OwningSwipeIndex != nil {
			k := swipeKey{*c.OwningMessageID, *c.OwningSwipeIndex}
			ccGroup[k] = append(ccGroup[k], c)
		}
	}
	expStory := make([]storespec.ExportMessage, 0, len(story))
	for _, m := range story {
		em := storespec.ExportMessage{
			ID: m.ID, Kind: m.Kind, Timestamp: support.FormatTime(m.Timestamp),
			ActiveSwipeIndex: m.ActiveSwipeIndex, Swipes: make([]storespec.ExportSwipe, 0, len(m.Swipes)),
		}
		for _, sw := range m.Swipes {
			k := swipeKey{m.ID, sw.Index}
			mems := append([]storespec.MemoryEntry(nil), memGroup[k]...)
			sort.Slice(mems, func(i, j int) bool {
				if mems[i].Position != mems[j].Position {
					return mems[i].Position < mems[j].Position
				}
				return mems[i].ID < mems[j].ID
			})
			ccs := append([]storespec.CardChange(nil), ccGroup[k]...)
			sort.Slice(ccs, func(i, j int) bool {
				if !ccs[i].CreatedAt.Equal(ccs[j].CreatedAt) {
					return ccs[i].CreatedAt.Before(ccs[j].CreatedAt)
				}
				return ccs[i].ID < ccs[j].ID
			})
			emem := make([]storespec.ExportMemoryEntry, 0, len(mems))
			for _, me := range mems {
				emem = append(emem, support.ExportMemoryEntry(me))
			}
			ecc := make([]storespec.ExportCardChange, 0, len(ccs))
			for _, cc := range ccs {
				ecc = append(ecc, support.ExportCardChange(cc))
			}
			var ev *storespec.ExportEventRecord
			if sw.EventRecord != nil {
				ev = &storespec.ExportEventRecord{TriggerKey: sw.EventRecord.TriggerKey, Name: sw.EventRecord.Name, Direction: sw.EventRecord.Direction}
			}
			em.Swipes = append(em.Swipes, storespec.ExportSwipe{
				Index: sw.Index, Active: sw.Index == m.ActiveSwipeIndex, Text: sw.Text,
				EventRecord: ev, GuideDirection: sw.GuideDirection, ImpersonateDirection: sw.ImpersonateDirection,
				SwipeState: support.ExportSwipeState(sw.State), MemoryEntries: emem, CardChanges: ecc,
			})
		}
		expStory = append(expStory, em)
	}
	expCC := make([]storespec.ExportCardChange, 0, len(activeChanges))
	for _, c := range activeChanges {
		expCC = append(expCC, support.ExportCardChange(c))
	}
	expLLM := make([]storespec.ExportLLMMessage, 0, len(llms))
	for _, m := range llms {
		expLLM = append(expLLM, support.ExportLLMMessage(m))
	}
	snap := storespec.ExportSettingsSnapshot{
		Connections: make([]storespec.ExportConnection, 0, len(st.Connections)),
		Slots:       support.ExportSlots(st.Slots),
		Agents:      make([]storespec.ExportAgent, 0, len(st.Agents)),
	}
	for _, c := range st.Connections {
		snap.Connections = append(snap.Connections, support.ExportConnection(c))
	}
	for _, a := range st.Agents {
		snap.Agents = append(snap.Agents, storespec.ExportAgent{Name: a.Name, AgentType: a.AgentType, Enabled: a.Enabled})
	}
	resolvePreset := func(pid storespec.PresetID) (*storespec.ExportPreset, error) {
		p, err := s.resolvePreset(ctx, tx, pid)
		if err != nil {
			if errors.Is(err, storespec.ErrNotFound) {
				return nil, nil
			}
			return nil, err
		}
		ep := support.ExportPreset(p)
		return &ep, nil
	}
	if snap.Presets.System, err = resolvePreset(g.Settings.Presets.System); err != nil {
		return zero, err
	}
	if snap.Presets.Quantifier, err = resolvePreset(g.Settings.Presets.Quantifier); err != nil {
		return zero, err
	}
	if snap.Presets.Impersonate, err = resolvePreset(g.Settings.Presets.Impersonate); err != nil {
		return zero, err
	}
	if snap.Presets.Options, err = resolvePreset(g.Settings.Presets.Options); err != nil {
		return zero, err
	}
	out := storespec.GameExport{
		SchemaVersion: storespec.ExportSchemaVersion,
		ExportedAt:    support.FormatTime(s.now()),
		Game: storespec.ExportGameInfo{
			ID: g.ID, WorldKey: g.WorldKey, PersonaKey: g.PersonaKey, Name: g.Name, DisplayName: g.DisplayName,
			CreatedAt: support.FormatTime(g.CreatedAt), UpdatedAt: support.FormatTime(g.UpdatedAt),
			Failure: support.ExportFailureLine(g.Failure), Settings: support.ExportGameSettings(g.Settings),
		},
		World:       support.ExportWorldSnapshot(w, p, chars),
		Story:       expStory,
		CardChanges: expCC,
		LLMMessages: expLLM,
		Settings:    snap,
	}
	if err := tx.Commit(); err != nil {
		return zero, err
	}
	committed = true
	return out, nil
}
```

# 7. Requirement trace

| Req | Section | Function(s) | Choice |
|---|---|---|---|
| S1 | 2, 6 | `schema.Migrations`, `newStore`, `OpenSQLite`, `OpenMemory`, timestamp helpers | forced |
| S2 | 2, 6 | `sqlite.OpenFile`, `runMigrations` | forced |
| S3 | 2, 4 | `sqlite.OpenFile`, `sqlite.OpenMemory`, `doWrite`, `Update` | free (reader pool size and memory SQLite backend) |
| S4 | 2, 4 | `sqlite.OpenFile`, `acquireLock`, `Handles.Close`, `Store.Close` | forced |
| S5 | 4, 6 | `doWrite`, `Update`, `fireCommit`, `DeleteGame`, `PruneLLMMessages`, `PutImage` | forced |
| S6 | 4, 6 | `Update`, `doWrite` and every Store write method | forced |
| S7 | 2, 4 | `OpenMemory`, shared SQL implementation | free (in-memory SQLite instead of a separate map engine) |
| S8 | 2, 6 | private row values and JSON payloads; no SQL tags on `storespec` | forced |
| S9 | 3, 6 | `resolveWorld`, `visibleWorlds`, `visibleCharacters`, `visiblePersonas`, `visiblePresets`, `readStory`, `readDock` | forced |
| S10 | 3, 6 | `tombstones`, `addTombstone`, `hasTombstone`, delete/save checks | forced |
| S11 | 3, 6 | `SaveWorld`, `saveWorldSection`, `SaveTriggers`, `SaveLorebook`, `SaveObjectives` | forced |
| S12 | 3, 6 | `DeleteWorld` | forced |
| S13 | 3, 6 | `SaveCharacter`, `DeleteCharacter` | free (portrait candidate set for first overlay) |
| S14 | 3, 6 | `SavePersona`, `DeletePersona` | free (same portrait candidate choice) |
| S15 | 3, 6 | `SavePreset`, `DeletePreset`, `bundleContains` | forced |
| S16 | 3, 6 | `OpenSQLite`, `OpenMemory`, `seedSettings`, `readSettings` | forced |
| S17 | 3, 6 | `support.NormalizeSettings`, `SaveSettings` | forced |
| S18 | 6 | `DeleteConnection` | forced |
| S19 | 6 | `SetModeDefault` | forced |
| S20 | 6 | `games` schema, `decodeGame`, `CreateGame`, `UpdateGameSettings` | forced |
| S21 | 6 | `ActiveGame`, `SetActiveGame` | forced |
| S22 | 6 | `ListSavedGames` | forced |
| S23 | 6 | `CreateGame`, `insertOpening` | forced |
| S24 | 6 | `ResetGame` | forced |
| S25 | 6 | `DeleteGame` | forced |
| S26 | 2, 5, 6 | schema checks, `readStory`, `readMessageSwipes`, write paths | forced |
| S27 | 6 | `gameTx.SaveText`, `AddSwipe`, `AddEvent`, `SaveReading`, `EditMessage`, `SetRoom`, `SwitchSwipe`, `DeleteLast`, `SetFailure`, `SetDock`, `UpdateGameSettings` | forced |
| S28 | 5, 6 | `AddChatRequest`, `StoreDraft`, `ShowDraft`, `UseDraft`, `readRewriteChats` | forced |
| S29 | 5, 6 | `SaveMemoryEntries`, `SaveCardChanges`, `SaveManualCardChange`, `readActiveMemoryEntries`, `readActiveCardChanges` | forced |
| S30 | 6 | `RecordCall`, `ListLLMMessages`, `ListAllLLMMessages`, `NewestPerRole` | forced |
| S31 | 5, 6 | `PruneLLMMessages` | forced |
| S32 | 3, 5, 6 | `PutImage`, `Image`, `checkImagesExist`, `replaceCardRefs`, `gcCardHashes` | free (reference table instead of scanning card JSON) |
| S33 | 5, 6 | `ExportGame` and support converters | forced |
| S34 | 6 | `ListAllGameIDs`, `ListAllLLMMessages`, `ExportGame` | forced |

# 8. Assumptions

- `OpenMemory` is implemented with a unique in-memory SQLite database through `modernc.org/sqlite`, not with separate Go maps. This gives exact behavioural parity and still uses no disk I/O and no file lock; `modernc` remains isolated in the opener subpackage.
- Complex authored sections, settings, card sheets and Swipe state are stored as JSON in private `TEXT` columns. SQL row scanning stays private; `storespec` types carry no SQL tags.
- Timestamps are stored as UTC Unix nanoseconds (`int64`), which round-trips full nanosecond precision within Go's supported `time.Time` range.
- When `strings.TrimSpace(persona.Name)` is empty, `{{user}}` in a Scenario opening text is left unchanged rather than replaced by an empty string.
- On the first user copy of a shipped Character or Persona, the old visible shipped card is treated as the previously referenced card for portrait GC, unless a stored user copy already exists (in which case its reference rows are used).
- `Character` read with a missing World returns `RecordCharacter` (the record that failed), while `Characters(worldKey)` returns `RecordWorld` as specified.
- `Update` marks a transaction as mutating only after a mutating `GameTx` method completes successfully; an ignored method error does not cause `OnCommit`.
- Empty `SaveMemoryEntries` and `SaveCardChanges` calls count as mutating `GameTx` calls after validating the Swipe, so they can trigger one `OnCommit` for an otherwise empty transaction.
- `OpenSQLite` canonicalizes the path with `filepath.Abs` before deriving the sibling lock file, so relative and absolute references to the same file share one lock.
- `ListSavedGames` returns the effective `PageSize` in `GamePage.PageSize`.
- `DeletePreset` treats a missing Settings row as having no Mode-default references, while still checking every Game's four preset slots.
- Corrupt JSON in a stored World, Character, Persona, Preset, Game, Dock or Story produces the corresponding `*ReadError`; corrupt Memory/Card rows return the decode error.

# 9. Questions for the owner

1. **May `OpenMemory` use in-memory SQLite?** It matters because the spec says “without disk I/O or a file lock” but does not forbid SQLite memory. If nobody answers, I keep in-memory SQLite because it guarantees exact parity with SQLite validation, tombstones, callbacks and export.
2. **Should the first user copy of a shipped card garbage-collect the shipped card's uploaded portrait?** I include the previous visible shipped card as a candidate. If the answer is no, I would restrict save-time GC to a previously stored user copy only.
3. **When the trimmed Persona name is empty, should `{{user}}` remain in Scenario opening text?** I leave it unchanged. If the answer is to remove it, I would replace with the empty string.
4. **Should a failed mutating `GameTx` method that the callback ignores still trigger `OnCommit`?** I do not trigger it. If the answer is yes, I would mark dirty at method entry.
5. **Should `DeletePreset` succeed when the Settings singleton is missing?** I skip Mode-default checking and allow deletion if no Game references the preset. If the answer is to fail, I would return `*ReadError{RecordSettings, ErrMissingSettings}`.
6. **Should `OpenSQLite` lock the canonical absolute path or the literal supplied path?** I canonicalize so aliases share a lock. If the answer is literal, I would use `path + ".lock"` directly.
7. **Should `RecordCall` validate Role/Kind before checking a missing Game?** I validate first, as listed in S30. If the owner wants missing-Game precedence, I would swap those checks.
8. **Should `SaveCharacter`/`SavePersona` report `ErrUnknownImage` before `ErrKeyReserved` when both apply?** I check tombstone/world first, then image existence. If image precedence is required, I would move the image check earlier.
