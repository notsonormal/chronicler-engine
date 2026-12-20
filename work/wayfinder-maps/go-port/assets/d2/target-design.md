# Target design of the storage layer

Port plan section 3.3, step 8. This design comes from the three judged designs ([judging/README.md](judging/README.md)), the blind reading ([judging/reading-blind.md](judging/reading-blind.md)) and the non-blind Rust gap scout ([gap-scout.md](gap-scout.md)). The letters A, B and C are those of the blind reading: A is GLM 5.3 (`chroniclerstore`), B is DeepSeek (`deepseek`), C is Sonnet (`chronicle`).

A public, ticket-free summary of this design replaces section 9 of the Go repo's `docs/design.md` alongside `docs/storage-spec.md`.

## 1. The base

Slice S1 starts from the SQLite code of **Design C** (package `internal/adapters/storage/chronicle` on branch `go-port/03-d2-judge-sonnet`), renamed to a permanent package path (`internal/adapters/storage/sqlite/` with sub-packages `schema`, `dbx`, `catalog`, `play`, `ledger`) and adjusted as this document specifies, plus a pure-Go `memstore` implementing the same `storespec.Store` contract (section 3, Escalation #1 — approved by owner on 2026-12-20). It does not start from slice 1's `sqlitedb`, `catalogue`, or `stories` packages, and it does not start from Design A or Design B.

- **Automated judging:** C is the only design that passed every check cleanly: **34/34** scenarios, AST separation (`S8`), 100-run differential `rapid`, **0** race reports, **0** extra compile fixes, `go vet` clean, 8 minor `golangci-lint` findings, and **3,571** lines across 6 packages all well under the 2,000-line cap.
- **Blind reading:** C ranked **#1** independently before judge scores were revealed, on schema invariants, concurrency model, bulk queries, header-peek version safety, and package cohesion.
- **Why not A or B:** A (`chroniclerstore`, 5,663 lines) scored 25/34 (8 failures from a duplicated `FROM llm_messages` typo, 1 from empty-slice `SaveMemoryEntries`) and carries a write-reentry deadlock (`writeMu` held across `OnCommit`) plus an unclosed `keeperPool` on `OpenMemory`. B (`deepseek`, 3,851 lines) passed 34/34 scenarios but deadlocked in `TestRapid/Differential` (900 s timeout inside `visibleWorlds -> hasTombstone` on a single-connection pool), violates the 2,000-line package budget (`impl` is ~3,300 lines), omits read transactions on 12 of 13 reads, and can delete uploaded portraits still referenced by un-stored shipped cards.
- **Best parts of A and B move into C** (section 4).

## 2. The contract and permanent suite stay

`internal/application/storespec` stays the storage contract (renamed or bridged cleanly to `internal/application/ports` in S1 — see [compare-slice1.md](compare-slice1.md)). Application code and tests import the contract, never the SQLite adapter. `internal/testkit/{storekit,storecases,storesuite}` and `scripts/judge_d2.sh` become the permanent storage contract, migration, separation, and `rapid` differential test suite, replacing slice 1's `internal/testkit/storecontract`.

Two contract notes for S1:

- **D1 open point resolved (`RecordGame` vs `RecordSettings`):** Game settings live on the `Game` record (`*ReadError{Record: RecordGame}` -> `"the game"`), whereas app-wide Settings (Connections, slots, text check, agents, mode defaults) are `RecordSettings` (`"the settings"`). In S1, D1 `jobsuite`'s accept-time settings-read fault aligns to `RecordGame` where it reads per-game settings.
- **Zero DB leakage (`S8`):** `storespec` (and `internal/domain`) carry no `database/sql` or `modernc.org/sqlite` imports and no `db:`/`sql:` struct tags; `storesuite.CheckSeparation` enforces this permanently.

## 3. The shape

### 3.1 Package layout and driver isolation

Keep C's six-package split (every package well under the 2,000-line budget), with the SQLite driver isolated to the opener package:

- `sqlite` (root opener, `modernc.org/sqlite` only here): `OpenSQLite`, OS `flock` (`<abs>.lock`), header-byte `user_version` peek, pool wiring, and struct embedding of `*catalog.Catalog`, `*play.Play`, `*ledger.Ledger` so there is zero forwarding boilerplate.
- `schema`: contiguous immutable DDL-only migrations `1..N`, applied via multi-statement `ExecContext` inside per-version transactions setting `PRAGMA user_version = v`.
- `dbx`: `DB` (`Write`, `WriteSilent`, `View`, `Each`, `Exists`, `Affected`, JSON encode/decode helpers returning errors — never swallowing them).
- `catalog`: shipped overlay, tombstones, Worlds, Characters, Personas, Presets, Settings, and uploaded image GC.
- `play`: Games, active Game pointer, `Update`/`GameTx`, Messages/Swipes, Rewrite chats/Drafts, Memory entries, and Card changes.
- `ledger`: LLM call records, cross-Game Role health, pruning, and `ExportGame`.
- `memstore` (pure Go, **zero `modernc.org/sqlite` import** — see Escalation #1): implements the exact same `storespec.Store` contract in memory behind a single `sync.RWMutex` (releasing the lock before `OnCommit`), verified byte-for-byte against `OpenSQLite` by `storesuite` and 100-run `rapid` differential tests.

### 3.2 Schema and database-enforced invariants

Keep C's three-migration schema (`1: catalog_and_settings`, `2: games_and_story`, `3: llm_and_images`) with these invariants enforced directly in SQLite:

- **Version safety (`S2`):** Peek SQLite header bytes 60–63 before opening SQLite (falling back to read-only `PRAGMA user_version` if a `-wal` file is present). Refuse `user_version > len(Migrations())` with `ErrSchemaTooNew` without writing a byte or creating `-wal`/`-shm` sidecars.
- **Normalized relational tables where SQL enforces rules:** `worlds`, `characters`, `personas`, `settings`, `connections` (`UNIQUE(name_key)` case-insensitive name uniqueness), `mode_defaults`, `presets`, `games` (`UNIQUE(name)` case-sensitive, inline `preset_*` columns so `DeletePreset` checks usage in pure SQL), `active_game` (singleton `id = 1`, **no foreign key** to `games` so a dangling active pointer fails loudly with `*ReadError{Record: RecordGame, Err: ErrNotFound}`), `docks`, `messages`, `swipes`, `rewrite_chats`, `rewrite_requests`, `rewrite_drafts`, `memory_entries`, `card_changes`, `llm_messages`, `images`, and `tombstones(kind, scope, id) WITHOUT ROWID`.
- **Story and Swipe invariants (`S26`, `S28`, `S29`):**
  - `swipes_contiguous` `BEFORE INSERT` trigger guarantees contiguous 0-based `idx` per Message.
  - `DEFERRABLE INITIALLY DEFERRED` composite FK `messages(id, active_swipe_index) -> swipes(message_id, idx)` guarantees every Message has at least one Swipe and `active_swipe_index` always points at an existing Swipe.
  - Composite FKs `(owning_message_id, owning_swipe_index) -> swipes(message_id, idx) ON DELETE CASCADE` and `CHECK ((owning_message_id IS NULL) = (owning_swipe_index IS NULL))` on `card_changes`.
  - No rejecting FK on `source_message_id`, `first_message_id`, or `last_message_id` so unowned Card changes and historical ranges survive `DeleteLast`.
  - SQL `CHECK` constraints on `card_changes` (`origin`, `target_kind`, `field`) matching Go validation (Gap #29).
- **Private stored JSON DTOs (cherry-pick from A, `S8`):** Complex JSON columns (`worlds` sections, `characters`/`personas` sheets, `swipes.state`, `docks.offered`) serialize through private `stored*` structs and explicit converters instead of marshaling `storespec` structs directly, decoupling persisted JSON from future Go field renames.
- **Timestamps (`S1`, Gap #26):** Fixed-width UTC `RFC3339Nano` text (`"2006-01-02T15:04:05.000000000Z07:00"`). Preserves full nanosecond precision across the entire Go `time.Time` year range (no 1677–2262 `UnixNano()` cliff), sorts lexicographically in SQLite, and matches Rust's RFC3339 text convention.

### 3.3 Concurrency, locking and `OnCommit`

- **File lock (`S4`, Gap #10):** Canonicalize path with `filepath.Abs(path)` and acquire a non-blocking exclusive `syscall.Flock` on `<abs>.lock` (`0o600`), returning `ErrDatabaseLocked` on contention. `Close()` is idempotent and releases DB handles and the OS lock.
- **WAL split pools (`S3`):** One-connection writer pool (`MaxOpenConns(1)`, `_txlock=immediate`, `_pragma=journal_mode(WAL)`, `synchronous(NORMAL)`, `busy_timeout(5000)`, `foreign_keys(1)`) plus four-connection reader pool (`MaxOpenConns(4)`, `query_only(1)`).
- **Snapshot reads (`S9`, `S22`, `S33`):** Every read runs inside `dbx.View` (a read transaction rolled back on exit) so multi-query reads (`Worlds`, `ListSavedGames`, `Story`, `RewriteChats`, `ExportGame`) never observe torn state.
- **Commit callbacks (`S5`, Gaps #1, #5, #16):** `dbx.Write` commits and releases the writer connection *before* invoking `Options.OnCommit` so callbacks can re-enter `Store` safely without deadlocking. `dbx.WriteSilent` handles brand-new Settings seeding with 0 callbacks. `t.mutated = true` is set **after** each mutating write succeeds (fixing C's pre-write bug so swallowed errors never fire `OnCommit`). Empty-slice `SaveMemoryEntries` and `SaveCardChanges` inside `Update` still validate `(msgID, swipeIndex)`, return `nil, nil`, and mark `t.mutated = true` (matching Rust `WriteGuard::write` and literal S5).

### 3.4 Shipped overlay, user copies, tombstones and boot seeding

- Deep-clone `Options.Shipped` at open so caller mutation cannot affect stored data.
- **Boot Settings validation & seeding (`S16`, Escalation #2 — approved 2026-12-20):** Validate `DefaultSettings` *before* acquiring lock, enabling WAL, or migrating on brand-new databases (`user_version == 0`), so invalid defaults never leave a migrated or WAL-touched file on disk. Seed Settings only when `user_version == 0`. On reopen (`user_version > 0`), skip `DefaultSettings` validation (owner chose Option A).
- **Shipped presets (`S9`, `S15`, Escalation #3 — approved 2026-12-20):** Force `IsDefault = true` on all shipped presets at open so every shipped preset — including `data/prompt_presets/options/roadway_domains.json` — is read-only and copy-on-edit (owner chose Option A).
- **Tombstone precedence:** Check tombstones before stored user copies and shipped entries consistently across every read and visibility check.
- **Surgical World section updates (cherry-pick from A):** `SaveWorld`, `SaveTriggers`, `SaveLorebook`, and `SaveObjectives` update their target columns directly (`ON CONFLICT DO UPDATE`) instead of rewriting all 15 columns with `INSERT OR REPLACE`.

### 3.5 Rewrite, pruning, image GC and export

- **Set-based SQL `UseDraft` (`S28`):** Single-transaction SQL `INSERT ... SELECT` copies the prior active Swipe, non-covering `MemoryEntry` rows (using `EXISTS` on story order), and non-self `CardChange` rows.
- **Single-statement SQL `PruneLLMMessages` (`S31`):** `ROW_NUMBER() OVER (PARTITION BY game_id ORDER BY id DESC)` with `AND id NOT IN (SELECT MAX(id) FROM llm_messages GROUP BY role)`.
- **Indexed portrait GC (`S32`, Gap #3):** Index `characters(profile_image)`, `characters(headshot_image)`, `personas(profile_image)`, and `personas(headshot_image)`. On Character/Persona save or delete and World delete, collect previously referenced `/images/<hash>` values from **stored rows only** and delete any whose remaining stored reference count is zero inside the same transaction.
- **Single-snapshot bulk `ExportGame` (`S33`, `S34`):** Runs in one `dbx.View` with flat bulk queries (removing C's redundant second `card_changes` load). `ExportConnection` omits API keys by type. All non-`omitempty` slices and maps are initialized non-nil (`[]`/`{}`). Timestamps format as UTC `RFC3339Nano`. Blank `RawRequest`/`RawResponse` export as `null`; non-empty invalid JSON exports as a JSON string.

## 4. Specific fixes and cherry-picks applied to Design C

1. **Pure-Go `memstore` for `OpenMemory`** (Escalation #1, Lever 1): replaces C's SQLite `:memory:` opener so scenario and `synctest` test binaries never link `modernc.org/sqlite`.
2. **Private `stored*` JSON DTOs** (from A): replaces C's direct JSON marshaling of `storespec` structs.
3. **Surgical World updates** (from A): replaces `INSERT OR REPLACE` in `catalog/world.go`.
4. **Post-write `t.mutated = true` + empty-slice `SaveMemoryEntries`/`SaveCardChanges` count = 1** (from B / Rust `WriteGuard`): moves `t.mutated = true` after each write succeeds so swallowed errors do not fire `OnCommit`, and marks mutated after empty-slice validation succeeds.
5. **No swallowed JSON errors:** `dbx.Enc` and `dbx.Clone` return errors instead of silently writing `"null"` or falling back to shallow copies.
6. **First-match `DefaultScenarioID`** (from A/B/Rust, Gap #23): stops at the first Scenario matching `world.DefaultScenarioID` instead of overwriting to the last match.
7. **`RowsAffected` checks on `messages.active_swipe_index` updates** (from A, Gap #22) in `AddSwipe`, `SwitchSwipe`, and `UseDraft`.
8. **Go-side `ValidMessageKind` validation on read** (from B) alongside SQLite's `CHECK` constraint, plus `CardChange` `Origin`/`TargetKind`/`Field` validation + SQL `CHECK` constraints (Gap #29).
9. **Consistent empty-collection normalization on read** (Gap #7): empty slices/maps read back non-nil (except opening `Dock.Offered: nil` per S23); `RawRequest`/`RawResponse` bytes round-trip faithfully.
10. **Cleanups in C:** remove dead `var _ = time.Time{}`; replace `llmCols[len("id,"):]` with an explicit column list; remove the duplicate `card_changes` query in `ExportGame`; omit `WHERE id <> ?` when no active Game is set (from A); resolve all 8 `golangci-lint` findings (`errcheck` on `Close`, `QF1001`, five `S1016` struct conversions); fold the `ListLLMMessages` fix cleanly.

## 5. Resolution of all 29 merged gaps

26 of the 29 gaps in [judging/reading-blind.md](judging/reading-blind.md) resolve directly to current Rust behaviour (see [gap-scout.md](gap-scout.md) for every `file:line` citation):

- **Gaps resolved to Rust / clear consensus (26):** #1 (empty-slice `OnCommit` = 1), #3 (GC checks stored rows only), #4 (bare `ErrNotFound` on write-path misses; `*ReadError` on missing Settings in `SetModeDefault`), #5 (no per-method savepoints; post-write `mutated = true`), #7 (non-nil empty collections on read except opening `Dock.Offered: nil`; faithful `RawRequest`/`RawResponse`), #8 (private row structs + private `stored*` JSON DTOs), #9 (`DeletePreset` succeeds when Settings absent), #10 (`filepath.Abs` + `0o600` `.lock`), #11 (`RecordCall` validates Role/Kind before `GameID`), #12 (`SaveCharacter`/`SavePersona` check World/tombstones before `ErrUnknownImage`), #13 (`Character` missing returns `RecordCharacter`), #14 (`SaveWorld` rejects `""` only), #15 (case-sensitive Game names), #16 (`OnCommit` fires outside write hold, unordered under concurrency), #17 (`RecordStory` for corrupt Memory/CardChange; bare error for corrupt LLMMessage), #18 (`SaveSettings` does not validate `ModeDefaults`), #19 (orphaned shipped Character tolerated at open; `Characters` returns `RecordWorld`), #20 (`SavePreset` allows overwriting `Kind`/`AllowedModes`), #21 (`CreateGame`/`UpdateGameSettings` skip preset existence check in Store), #22 (check `RowsAffected` on `messages.active_swipe_index` updates), #23 (first-match `DefaultScenarioID`), #24 (single `Clock()` call per `SaveText`/`AddEvent`), #25 (standard Go U+FFFD for invalid UTF-8 in `ExportGame` fallback string), #26 (fixed-width UTC `RFC3339Nano` text timestamps), #28 (multi-statement `ExecContext`), #29 (validate `CardChange` `Origin`/`TargetKind`/`Field` + SQL `CHECK`).
- **3 escalations resolved by owner (2026-12-20):**
  1. **Gap #2 (`OpenMemory`) — Approved: pure-Go `memstore`.** Zero `modernc.org/sqlite` import in `OpenMemory`, preserving `port-plan.md` §4.3 Lever 1 and `language-port` ticket 07 Decision 4, verified byte-for-byte against `OpenSQLite` by `storesuite` and 100-run `rapid` differential tests.
  2. **Gap #6 (`DefaultSettings` on reopen) — Approved: Option A.** Validate *before* lock/WAL/migrations on brand-new DBs (`user_version == 0`), and **skip** `DefaultSettings` validation on reopens (`user_version > 0`).
  3. **Gap #27 (`roadway_domains.json` shipped preset) — Approved: Option A.** Force `IsDefault = true` on all shipped presets at open so every shipped preset is read-only and copy-on-edit (also update `data/prompt_presets/options/roadway_domains.json` to `"is_default": true` when syncing shared data).

## 6. What already exists

- **Contract & permanent test suite:** `internal/application/storespec`, `internal/testkit/{storekit,storecases,storesuite}`, and `scripts/judge_d2.sh` on Go branch `go-port/03-d2-interface`.
- **Winning candidate SQLite implementation:** Design C (`internal/adapters/storage/chronicle`) on Go branch `go-port/03-d2-judge-sonnet`.
- **Runner-up references for cherry-picks:** Design A (`go-port/03-d2-judge-glm`, private `stored*` JSON DTOs & surgical World updates) and Design B (`go-port/03-d2-judge-deepseek`, post-write `mark()` & `ValidMessageKind`).
- **Migration order for S1:** [compare-slice1.md](compare-slice1.md).
