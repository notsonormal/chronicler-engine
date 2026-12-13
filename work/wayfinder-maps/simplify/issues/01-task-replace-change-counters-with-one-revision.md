# Replace ChangeCounters with one server id and revision

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Replace the 8 unused per-kind change counters in `ChangeCounters` with one `server` id and one `revision` counter (`AtomicU64`). Trim the dead code, specs, and tests around them.

## Context

- `src/adapters/driven/storage/changes.rs` and `src/domain/model/change.rs` track 8 separate counters plus `revision` and `server`. Three (`story`, `options`, `busy`) sit per Game in a `Mutex<HashMap<GameId, GameVersions>>`, and five (`games`, `worlds`, `settings`, `presets`, `llm`) are engine-wide.
- Two exhaustive match tables map every `StorageCall` (39 variants) and `TxWrite` (13 variants) to those 8 counters, and `gate.rs` manually bumps `GameKind::BusyState` and `EngineKind::Games`.
- `assets/dashboard-screen.js` (line 341) never reads any of the 8 per-kind counters. It reads only `server` and `revision`:
  `if (stamp.server + ":" + stamp.revision === screenRoot.dataset.revision)`.
- Stage 1 (`cc60662e`, 2026-10-25) built the 8 counters. Stage 5 (`0ca0e3d0`, 2026-10-26) added single `revision` polling 25 hours later. The 8 counters stayed behind as ~1,512 lines of dead weight across `changes.rs`, `change.rs`, tests, and `docs/specs/changes.md`.

## Scope

1. Replace `ChangeCounters` internals with a boot UUID (`server: String`) and `revision: AtomicU64`, bumped once on every committed write and on busy-state / active-Game changes.
2. Drop `GameKind`, `EngineKind`, `ChangeKind`, `GameVersions`, `ActiveGameVersions`, `forget_game`, and the per-kind match tables (`kinds_of_call` / `kinds_of_write` reduce to a simple bump on write/commit).
3. Simplify `GET /changes` to return `{ "server": "...", "revision": N }` (keep `game` only if anything outside `changes.md` tests reads it — check callers first).
4. Trim `docs/specs/changes.md`, `tests/http/changes.rs`, `tests/storage/changes.rs`, and `src/adapters/driven/storage/changes_tests.rs` to test the real contract. Cover `server` stability across requests, `server` difference across restarts, `revision` advancing on committed writes or busy changes, and `revision` staying still on reads and failed writes.
5. Update any Diátaxis reference doc that names the removed per-kind counters (`docs/diataxis/reference/storage.md`, `docs/diataxis/reference/frontend/dashboard.md`, `docs/diataxis/explanation/storage_design.md`).

## Done when

- `assets/dashboard-screen.js` polling works unchanged with `GET /changes` and `X-Revision`.
- All 8 unused per-kind counters and their types/match tables are gone.
- `python build.py --no-browser` and `python build.py browser` pass cleanly.

## Answer

Resolved 2026-12-13 in `d2944f20`. Replaced the 8 per-kind counters with `ChangeRevision` (`server` plus one `Mutex<u64>` revision), simplified `GET /changes`, and trimmed obsolete types, specs, and tests. Full `python build.py` passed.
