# Slice 1 to the D2 target storage design: change list

Read-only comparison for ticket 04 (S1: rework the first slice). Short path labels:

- `S1/` = `/workspace/chronicler-engine-go` (`main`, slice 1).
- `D2/` = `/workspace/worktrees/chronicler-engine-go/03-d2-interface` (fixed `storespec` contract and `storesuite`).
- `C/` = `/workspace/worktrees/chronicler-engine-go/03-judge-sonnet` (Design C `chronicle`, base of S1 SQLite adapter).
- `T:` = [target-design.md](target-design.md).

All slice-1 locations are known from code inspection on `go-port/03-d2-interface`.

## 1. Slice 1 storage packages and callers

### 1.1 Storage adapters and test store

| File (lines) | Slice 1 | Becomes in S1 against D2 target |
|---|---|---|
| `S1/internal/adapters/storage/sqlitedb/sqlitedb.go` (168) + `_test.go` (176) | `Open(path, onCommit)` (allows `":memory:"`, no `flock`, `migrations(owner, step)` table, no `ErrSchemaTooNew`, no `Clock`), `Update`, `Encode`/`Decode`. | **Replaced** by Design C's `sqlite` opener + `schema` + `dbx` packages (`T:` §3.1–3.3): canonical `filepath.Abs` + `flock` (`<abs>.lock`), header-byte `user_version` peek (`ErrSchemaTooNew` without sidecars), `PRAGMA user_version` migrations `1..N`, 1-conn writer + 4-conn `query_only(1)` WAL reader pool, `dbx.View` snapshot reads, `dbx.Write` with post-commit `OnCommit`. |
| `S1/internal/adapters/storage/catalogue/catalogue.go` (379) + `_test.go` (28) | Implements `ports.Catalogue`; `ApplySeed` mutates SQLite on every boot (deleting/re-inserting Worlds); no tombstones, no copy-on-edit overlay, no triggers/lorebook/objectives/character/persona/preset CRUD, no image GC. | **Replaced** by Design C's `catalog` package (`T:` §3.4): immutable deep-cloned `Options.Shipped` overlay, `tombstones WITHOUT ROWID`, user copies over shipped data, surgical column updates (from A), read-only shipped presets, normalized `connections` + `mode_defaults`, brand-new-only Settings seeding, indexed portrait GC. |
| `S1/internal/adapters/storage/stories/stories.go` (251) + `savetext.go` (128) + `_test.go` (44) | Implements `ports.Stories` + `ports.Calls`; 2-step schema without `active_game`, `UNIQUE(games.name)`, Rewrite chats, Memory entries, Card changes, Swipe triggers, or deferred FK; stores JSON-encoded `Type`/`Kind`/`Maker`; `Window(id, limit)` only. | **Replaced** by Design C's `play` and `ledger` packages (`T:` §3.2, §3.5): persisted `active_game`, `UNIQUE(games.name)`, closed `MessageKind`, `swipes_contiguous` trigger + deferred composite FK `messages(id, active_swipe_index) -> swipes`, `GameTx` atomic updates, Rewrite/Drafts, Memory/Card changes, `LLMMessage` history/pruning, and `ExportGame`. |
| `S1/internal/testkit/memstore/memstore.go` (282) + `savetext.go` (111) + `_test.go` (24) | Pure-Go `sync.Mutex` store implementing `ports.{Catalogue,Stories,Calls}` (`ApplySeed`, `SaveText` missing `UpdatedAt` bump, panics on JSON error). | **Rewritten** to implement the full `storespec.Store` + `storespec.GameTx` contract in pure Go with zero `modernc.org/sqlite` import (`T:` §3.1, Escalation #1), verified by `storesuite` + 100-run `rapid` differential tests against SQLite. |

### 1.2 Ports, domain types, and callers

| File (lines) | Slice 1 | Becomes in S1 |
|---|---|---|
| `S1/internal/application/ports/ports.go` (89) | Split `Catalogue`, `Stories`, `Calls` interfaces, `Seed`, `Call`, `ErrNotFound`, `Clock`. | **Consolidated / bridged** onto `storespec.Store` + `storespec.GameTx` (or unified `ports.Store` matching `storespec`). `ApplySeed` disappears: `datafiles.Load` feeds `storespec.Shipped` at `OpenSQLite` / `OpenMemory`. |
| `S1/internal/bootstrap/bootstrap.go` (195) | Only production importer of `sqlitedb`, `catalogue`, `stories`. Calls `sqlitedb.Open`, `catalogue.New`, `stories.New`, `datafiles.Load`, `catalogueStore.ApplySeed`, injects 3 ports. | Loads `data/` into `storespec.Shipped`, opens the single unified D2 SQLite `Store` with `Options{Shipped, OnCommit: ledger.Bump, Clock}`, and injects it into `jobs`, `games`, `views`, `calls`, and the new `chronicler export` CLI subcommand (slice T). |
| `S1/internal/adapters/datafiles/datafiles.go` (190) | Loads `data/` into `ports.Seed`. | Loads `data/` into `storespec.Shipped` (adding Triggers, Lorebook, Objectives, Scenarios' `FiredTriggers`/`Objective`, and `ConnectionSlots`/`ProviderOrder` defaults as needed). |
| `S1/internal/application/games/games.go` | Holds in-memory `active` Game ID; uses `ports.{Catalogue,Stories,Clock}`, `NewestGameOfWorld`, `GameNames`, `CreateGame`. | Uses `Store.ActiveGame` / `SetActiveGame`, `CreateGame` (which now builds the opening Message and enforces `ErrDuplicateName`), `ListSavedGames`, `ResetGame`, `DeleteGame`, `UpdateGameSettings`. |
| `S1/internal/application/views/views.go` & `new_game.go` | Uses `ports.{Catalogue,Stories,Calls}` (`Window`, `NewestPerRole`). | Reads `Store.Story` (or slice view), `Store.Game`, `Store.Dock`, `Store.Worlds`/`World`/`Personas`/`Presets`/`Settings`, `Store.NewestPerRole`. |
| `S1/internal/application/job/job.go` & `load.go` | Replaced in S1 by D1 `jobs` engine + application `Model` adapter. | D1 `jobspec.Store` maps directly onto `storespec.Store` (`Update` + `GameTx` + `RecordCall` + `NewestPerRole`). See §2 below for `RecordGame` vs `RecordSettings`. |
| `S1/internal/application/calls/calls.go` | Calls `ports.Calls.RecordCall` with `Live func() bool`. | Calls `Store.RecordCall` (recording after D1 `lockLive` so late answers never move Role health). |
| `S1/internal/adapters/http/` | Zero direct imports of storage adapters or `ports` storage interfaces. | **No direct storage coupling to unwind**; interacts through application services and `jobspec.Engine`. |
| `S1/cmd/chronicler/main.go` (46) | Imports only `internal/bootstrap`. | Unchanged for server startup; later (slice T) adds `export --db <path> --game <id>` calling `Store.ExportGame`. |

### 1.3 Test suites and guardrails

| File (lines) | Slice 1 | Becomes in S1 |
|---|---|---|
| `S1/internal/testkit/storecontract/` (`storecontract.go` 346, `savetext.go` 138) | Slice-1 contract tests for `Catalogue`, `Stories`, `SaveText` using `sameJSON` and bare `ErrNotFound`. | **Deleted**, superseded permanently by `D2/internal/testkit/{storekit,storecases,storesuite}` (34 scenarios, migrations, AST separation, 100-run `rapid` differential). |
| `S1/internal/testkit/harness/harness.go` & `faults.go` | Wires `memstore.New(nil)` + `Faults` wrapper around `ports.{Catalogue,Stories,Calls}` + `ApplySeed`. | Wires new pure-Go `memstore` with `Options{Shipped, OnCommit, Clock}` + `Faults` wrapper around `storespec.Store` returning `*storespec.ReadError`. |
| `S1/internal/guardrails/imports.go` (220) | Allows `modernc.org/sqlite` only in `internal/adapters/storage/sqlitedb` and `internal/testkit/storesuite`; allows `sqlitedb` only in `catalogue`, `stories`, `bootstrap`. | Update `thirdParty` and `sqliteUsers` allowlists to the new D2 SQLite opener package (keeping `modernc.org/sqlite` banned everywhere else, including `memstore` and all scenario test binaries — Lever 1). |

## 2. Alignment with D1 (`jobspec` & `jobsuite`)

- **Settings-read failure line (`RecordGame` vs `RecordSettings`):**
  - In `D2/internal/application/storespec`, per-game settings (`NarratorMode`, `Perspective`, `Tense`, `Presets`, `OptionsAlwaysOn`, `AuthorsNote`) are fields on `storespec.Game` (`*ReadError{Record: RecordGame}` -> `"the game"`), while app-wide settings (Connections, slots, text check, agents, mode defaults) are `storespec.Settings` (`*ReadError{Record: RecordSettings}` -> `"the settings"`).
  - In `S1/internal/testkit/jobkit/store.go:332-344` and `jobflows/options.go:39-54`, D1 `jobsuite` currently treats per-game settings reads as `jobspec.RecordSettings`. In S1, align `jobspec.Store` / `jobkit` so game-settings reads return `RecordGame` and app-wide settings reads (Connections/slots/mode defaults) return `RecordSettings`, matching Rust and D2 100%.
- **Shared revision bump (`OnCommit`):**
  - D2 `Options.OnCommit` replaces `sqlitedb.Open(..., ledger.Bump)` and fires after every committed mutation outside the write hold, 0 times on no-ops/errors/seeding.

## 3. Deferred shared-file sync (`new-worlds` / `objectives`)

- During D2 (`go-port/03-d2-interface`), Rust `main` (`c82cba24`) was 116 commits ahead of Go `shared.lock` (`7bef27a8`), including commit `769abe23` (PascalCase XML prompt tags like `<AvailableCharacterIds>` and `docs/specs/objectives.md`).
- Syncing shared files on `03-d2-interface` broke `internal/promptproof` because slice 1's `internal/application/prompt` still emits snake_case tags. Shared-file sync was therefore kept deferred to ticket 04 (S1), while D2's `storespec` and `storesuite` already cover `Objectives`, `Scenario.Objective`, and `SwipeState.ObjectiveProgress` from `c82cba24`.
- **In S1:** sync `shared.lock` to Rust `main` alongside updating `internal/application/prompt` to the PascalCase tags so `internal/promptproof` passes on the synced fixtures.

## 4. Recommended S1 implementation order (storage side)

Run these steps in small slices (well under 200K context per `implementer` run), keeping `scripts/gate.sh --no-browser` green at each mergeable checkpoint:

1. **Land the D2 SQLite adapter** from `go-port/03-d2-judge-sonnet` (`chronicle`), applying the 10 targeted fixes and cherry-picks in `T:` §4 (private `stored*` JSON DTOs, surgical World updates, post-write `mutated = true`, empty-slice `OnCommit` = 1, no swallowed JSON errors, first-match `DefaultScenarioID`, `RowsAffected` on `messages.active_swipe_index`, `ValidMessageKind` + `CardChange` enum validation, non-nil collection normalization, and 0 `golangci-lint` findings). Wire `storesuite` to prove 34/34 + separation + 0 races.
2. **Implement pure-Go `memstore`** (if confirmed by owner in Escalation #1) against `storespec.Store` with zero `modernc.org/sqlite` import, and prove 34/34 + 100-run `rapid` differential parity against SQLite via `storesuite`.
3. **Bridge/unify `storespec` with `internal/application/ports` and `internal/domain`** (updating `datafiles.Load` to produce `storespec.Shipped`, replacing `ApplySeed`, and syncing `shared.lock` + `promptproof` for `new-worlds`).
4. **Rewire `bootstrap`, `games`, `views`, `calls`, D1 `jobs`, and `harness`** onto the unified `Store` and `memstore`, aligning `jobsuite`'s `RecordGame` vs `RecordSettings` fault check.
5. **Remove legacy slice-1 storage packages** (`sqlitedb`, `catalogue`, `stories`, `storecontract`, old `memstore`), tighten `internal/guardrails/imports.go`, and verify full `scripts/gate.sh` (including Playwright browser tests and `scripts/public_check.sh`) plus build/test speed against `port-plan.md` §4.2 stop numbers.
