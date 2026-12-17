# Keep a deleted seeded record deleted

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Make the boot seed skip the key of each seeded World, Character and Persona that a person deleted, so that a delete stays deleted.

## Context

- **Decided** (owner, plan review Q1, 2026-12-05). The database keeps the key of each record that a person deleted, and the seed skips those keys. New seed files still arrive in an existing database.
- **Facts** (known, tree `06375654`):
  - The seed runs at every boot and adds each World, Character and Persona file whose key the database does not hold (`src/bootstrap/load.rs:114-124`, `:148`, `:176`; the test at `src/bootstrap/load_tests.rs:225` pins this).
  - The World delete exists today (`Storage::delete_world`, `src/adapters/driven/storage/worlds.rs`). It refuses while the World has Games. A deleted seeded World comes back at the next boot.
  - A Character key is unique inside its World, so the record of a deleted Character holds the World key and the Character key.
- The deletes of Characters and Personas come with the editor's build. This ticket builds the rule and uses it for the World delete, so the editor's deletes only call it.
- Write a spec scenario in `docs/specs/worlds.md` for the World delete across a restart, and a bootstrap smoke test (`tests/bootstrap/`) if no spec test can see the boot.

## Done when

- A deleted seeded World stays deleted after a restart, and a new World file still arrives.
- The storage of the deleted keys can hold Characters and Personas, ready for the editor's deletes.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Deleted seeded Worlds, Characters, and Personas now remain suppressed across restarts while new seed files continue to arrive.

- **Schema & Storage interface**: Migration step 48 (renumbered from 47 after `add_prompt_preset_response_length` took 46 on `main`) adds the `deleted_seeds` table (`schema.sql`, `src/adapters/driven/storage/utils/plumbing.rs`) holding deleted World, World-scoped Character, and globally unique Persona keys. `DeletedSeedKey` and `Storage::record_deleted_seed` / `Storage::is_seed_deleted` (`src/adapters/driven/storage/deleted_seeds.rs`) provide the interface for the boot seeder and upcoming editor deletes, with a v47 -> v48 migration test in `src/adapters/driven/storage/utils/plumbing_tests.rs`.
- **World delete & create policy**: `Storage::delete_world` (`src/adapters/driven/storage/worlds.rs`) deletes the World row and records `DeletedSeedKey::World(key)` atomically inside one SQLite transaction only when a row was actually deleted (never on `WorldHasGames` refusal or unknown keys). `Storage::create_world` leaves any `deleted_seeds` tombstone intact because JSON seed files stay on disk and clearing it would re-seed the deleted World's Characters and World Personas on the next boot.
- **Boot seeding**: `src/bootstrap/load.rs` skips deleted Worlds (along with their maps, Characters, and World Personas), deleted Characters, and deleted Personas (both free and World Personas), and suppresses spurious `warn_if_unknown_persona_folder` warnings for deleted Worlds whose persona directories still remain on disk.
- **Specs, tests, docs, and gate**: Added Scenario 25.31 (`docs/specs/worlds.md`, `tests/http/worlds.rs`), bootstrap restart smoke test (`tests/bootstrap/run_branches.rs`), seeding unit tests (`src/bootstrap/load_tests.rs`), storage integration tests (`tests/storage/world_storage.rs`), and updates to `docs/diataxis/reference/storage.md`, `docs/diataxis/reference/startup.md`, and `docs/diataxis/explanation/storage_design.md`. The full gate (`python build.py`, `logs/build_20261216_173902_82009.log`) passed: `guardrails` (262 passed), `integration` (1014 passed, 2 LLM tests skipped), `browser` (14 passed), `py-tests`, `validate-data`, `validate-docs`, `validate-work-records`, `vale`, and `duplicates`.
