# Forms report: storage and data

Scope: snapshot at `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/` (paths below are relative to it). Group: "storage and data".
Count basis: unless stated, counts come from `rg` with `-g '!*_tests.rs' -g '!test_support*'` over `src/adapters/driven/storage` (written `$S`). Both test files and `src/test_support/` are excluded. Neutral evidence only; no form is judged.

## Rule search (applies to every job)

Commands run: read `arch-lint.toml` (194 lines), `CODING_STANDARDS.md` (35 lines), `ENVIRONMENT.md`, `CONTEXT.md`; `rg -n -i 'migration' docs AGENTS.md CONTEXT.md tests/STRATEGY.md tests/AGENTS.md ENVIRONMENT.md`; read `tests/infrastructure/guardrails/walker_rows.rs` (the `TxToken::new` row); read `docs/diataxis/explanation/storage_design.md`.

- `arch-lint.toml` and `tests/infrastructure/guardrails/` only enforce layer imports, file/comment shape, and the call-site rows in `walker_rows.rs`. The only storage-related call-site rule is Rule 3 (`walker_rows.rs:51-56`): `TxToken::new` may be called only from `application/generation/gate.rs` and `test_support/`.
- No lint, guardrail, or sentence in `CODING_STANDARDS.md` mentions column lists, `from_row`, `params!`, JSON columns, migrations or seeding.
- `docs/diataxis/explanation/storage_design.md` has prose about seeding ("Idempotent", "Startup-blocking", "Non-fatal on a corrupt file"), about the settings seed ("A malformed `data/settings.json` stops the boot"), and about transactions ("The seed flow sits outside this rule"). It is explanation prose, not a checked rule.
- `rg -n -i 'migration'` in docs only hits `integration_test_standards.md:84,120` (about stale DB files in tests). No doc states a migration policy.
- So for jobs 1, 2, 3, 4, 5, 8, 9: no rule found that chooses between forms. For jobs 6, 7 and 10 see the job.

## Job 1. Add a column or a stored field: where the column list lives

Forms found: 3.

1. **Shared constant, SQL derived from it.** `$S/worlds.rs:399` `const WORLD_COLUMNS: &[&str] = &[`. `world_select_sql` (`worlds.rs:61-63`) builds `"SELECT id, {}, created_at, updated_at FROM worlds {where_clause}"`; placeholders are built at `worlds.rs:198` (`let placeholders = (1..=WORLD_COLUMNS.len())`); the update SET list at `worlds.rs:310` (`.map(|column| format!("{column}=?"))`); the upsert at `worlds.rs:217`. The row reader `models/world.rs:26` still lists 14 `row.get("name")` fields by hand. Count: 1 table.
2. **Inline column list repeated in each SQL string.** `games.rs:16`, `games.rs:45`, `games.rs:111` (same `SELECT id, world_name, name, created_at, ...` literal three times) plus `transaction.rs:90` (`INSERT INTO games (world_name, world_key, ...`); `presets.rs:127` INSERT and two SELECTs (`presets.rs:17`, `:44`); `characters.rs:17` SELECT and `:63` INSERT; `personas.rs:62`; `settings.rs:28` SELECT and `:69` INSERT. Count: 6 tables (games, prompt_presets, characters, personas, settings, llm_messages).
3. **Shared constant of a string, plus a hand-kept count.** `stories.rs:19` `const ENTRY_COLUMNS: &str = "m.id, m.message_type, ...`; `stories.rs:21` comment: "The index of the column after `ENTRY_COLUMNS`: keep it equal to the columns that `story_row` reads." Used by `entries_of` and `window_entries_of`. Count: 1 query family.

Not in any form: the positional index in each `from_row` (see job 2) must also change with an inline list. For `games` the changed places are 3 SELECT strings + 1 INSERT + `from_row` + `to_game` + the `CREATE TABLE`/migration step. For `worlds` they are `WORLD_COLUMNS` + `from_row` + `to_card` + the migration (inferred from reading; not machine-counted).

## Job 2. Read a row

Forms found: 4.

1. **By column name.** `models/world.rs:40` `options_always_on: row.get::<_, i64>("options_always_on")? != 0`. Command: `rg -c 'row\.get(::<[^>]*>)?\("' $S/models` → only `models/world.rs: 14`.
2. **By position in a `from_row` method.** `models/game.rs:49` `failure_json: row.get(17)?`. Command: `rg -c 'row\.get(::<[^>]*>)?\(\d+\)' $S/models` → 104 uses in `models/` (9 model files). Ten structs define `pub fn from_row(row: &rusqlite::Row<'_>)`: character.rs:28, game.rs:30, llm_message.rs:19, map.rs:13, message.rs:14, persona.rs:24, prompt_preset.rs:26, settings.rs:26, swipe.rs:18, world.rs:25.
3. **Inline closure reading scalars.** `docks.rs:28`, `games.rs:75`, `stories.rs:274`, `utils/records.rs:20`.
4. **Hand-written row type, no `Db*` model.** `stories.rs:249` `Ok(StoryRow {` (built in `story_row`, a domain type; parse failure wrapped at `stories.rs:255` as `rusqlite::Error::FromSqlConversionFailure`).

A fifth reader style also exists: `FromSql` impls that parse JSON while the row is read (`mappers/message.rs:15`, `:22`); see job 8.

## Job 3. Bind values to a statement

Forms found: 4 (no `named_params!`).

1. **`rusqlite::params![...]` with `?` placeholders.** `characters.rs:65`, `worlds.rs:224`. `rusqlite::params!` appears 43 times in 13 storage files (earlier command: `rg -c 'rusqlite::params!' $S`, same exclusions).
2. **`rusqlite::params![...]` with numbered `?1..?N` placeholders.** `games.rs:93` (`params![display_name, &now, id as i64]`), `plumbing.rs:599`. Numbered SQL appears in 10 files (core, docks, games, llm_messages, presets, stories, transaction, plumbing, records, worlds).
3. **Generated placeholders.** `worlds.rs:198` `let placeholders = (1..=WORLD_COLUMNS.len())` and `worlds.rs:310` (`format!("{column}=?")`).
4. **Array literal as the params argument.** `characters.rs:20` `[world_id]`, `worlds.rs:91` `[key]`, `presets.rs:25` `[preset_type.as_str()]`, `games.rs:178` `[preset_id]`. About 16 non-empty array binds by a loose regex; 8 empty `[]` binds.

## Job 4. Store structured data in a column (JSON in a String)

Forms found: 3.

1. **Plain field name plus a trailing `// JSON: <type>` comment, parsed in a model method.** `models/character.rs:20` `pub inventory: String,     // JSON: Vec<String>`; parsed in `to_card` (`character.rs:49-51`) with `serde_json::from_str(...).map_err(... "Failed to deserialize inventory: {e}")`. Also `persona.rs:18`, `prompt_preset.rs:20-21`, `map.rs:7` (`// JSON: full MapDef`), `settings.rs:12-17`, `world.rs:12-13`.
2. **`_json` name suffix, no comment.** `models/game.rs:26` `pub failure_json: Option<String>`; `swipe.rs:13` `pub state_json: String`; also `message.rs:7-8` (`message_type_json`, `kind_json`), `llm_message.rs:11-12`. Parsed in a model method (`game.rs:85`) or a mapper (`mappers/message.rs:39` `state: serde_json::from_str(&db_swipe.state_json)?`).
3. **Parsed at column-read time through `FromSql`.** `mappers/message.rs:13` doc comment: "The `message_type` and `kind` columns hold JSON, so a read parses them in the ..." with `impl FromSql for MessageType` (`:15`) and `MessageKind` (`:22`).

Parse sites by file: model methods, `mappers/`, and storage files (`worlds.rs:109`, `docks.rs:38`, `stories.rs:238`, `:343`). No rule chooses the marker or the parse site.

## Job 5. Change a stored form (migrations in `utils/plumbing.rs`)

Mechanics (known): `LATEST_VERSION` = 34 (`plumbing.rs:17`); steps v9..v34 are `if due(N) {` blocks (25 blocks; command: `rg -c 'if due\(' plumbing.rs` → 25; no v11 block). Step kinds, from a script that cut each `due()` block and counted tokens in it:

- **Create tables only:** v9 (`:63`), v10 (`:161`) — 2.
- **Add column with default, no backfill:** v13 (`:265`), v15, v16, v18, v27 (`:632`, also creates a table and a rename), v34 (`:786`) — 6. Each add is guarded by `if !column_exists(...)` except v13's two adds (script: `add count != guard count [(13, 2, 0)]`).
- **Add or change data with an `UPDATE` backfill:** v12, v19, v20, v22, v23, v24, v25, v26, v31, v32, v33 — 11 steps (37 `ADD COLUMN` and about 25 `UPDATE` statements overall).
- **Drop column only:** v14 (`:273`), v17, v21, v29 — 4. 14 `DROP COLUMN` in total (`rg -c 'DROP COLUMN'` → 14).
- **Wipe data:** v28 (`:662`: `DELETE FROM game_docks`, `DROP TABLE IF EXISTS message_swipes/messages/game_state_snapshots`, `DELETE FROM games`, then recreate `messages`, `message_swipes`); v30 (`:716`: four `DELETE FROM`) — 2.
- **Step that logs a warning on odd data:** v19, v23, v24 (3 `tracing::warn!` at `:380`, `:528`, `:567`).

Rule search: `plumbing_tests.rs` has one test group per step (fn names `test_v21..test_v34` such as `test_v28_deletes_saved_games_and_drops_the_snapshot_tables`, `test_v34_runs_over_a_database_that_already_has_the_columns`), but no rule says which step kind to use. No rule found.

## Job 6. Seed a kind of record at boot

Forms found: one per kind; 5 kinds, 3 distinct "record exists" policies, 3 distinct "malformed file" policies.

| Kind | Where | Record exists | Malformed seed file |
|---|---|---|---|
| Settings | `load.rs:64-71`, `storage.seed_settings` (`INSERT OR IGNORE`) | never replaced: DB outranks the file | `read_json_file(&settings_file)?` returns Err; boot stops (run.rs:64 `seed_settings(&storage, &data_dir)?`). Test: `load_tests.rs:187` `test_seed_settings_malformed_file_fails` |
| World | `load.rs:102-123`, `storage.seed_world` (`worlds.rs:217` `ON CONFLICT(key) DO UPDATE SET`) | Rust read-before-write: `load.rs:115` `storage.get_world` skips an existing world; SQL upsert would replace it | `world.json` parse error is warned and skipped (`load.rs:102`; test `load_tests.rs:17` `..._invalid_world_json_skips`); `map.json` parse error returns Err (`load.rs:122` `read_json_file(&map_path)?`) |
| Character | `load.rs:147-150`, `storage.seed_character` (`characters.rs:63` `INSERT OR IGNORE`) | skipped if id present in `list_characters` (`load.rs:137`) | warned and skipped (`load.rs:147` `match read_json_file::<CharacterCard>`) |
| Persona | `load.rs:177-179`, `storage.seed_persona` (`personas.rs:62` `INSERT OR IGNORE`) | `load.rs:177` `get_persona(&key)?.is_none()` | Err propagates (`load.rs:178` `read_json_file(&path)?`), later personas not seeded |
| Prompt preset | `run.rs` `ensure_presets`, `storage.save_preset` (`presets.rs:129` `ON CONFLICT(id) DO UPDATE SET`) | `run.rs:260` `get_preset`; an existing preset is re-saved only if role, instructions, writing_style, output_format are all None | unparsable JSON returns `EngineError::Parse("Invalid preset seed ...")` and aborts the pass (`run.rs:211`; test `run_tests.rs:286`); a bad `parameters`/`option_count` field skips that file (`seed_field`, `run.rs:179`, `:230`, `:233`); a bad `allowed_modes` falls back to `default_allowed_modes` (`run.rs:218`, `:225`) |

Fatality at the call site (`run.rs:54-64`): `ensure_presets` and `seed_game_data` errors are logged as warnings; `seed_settings` is the only `?`. Rule search: `storage_design.md` prose says "Non-fatal on a corrupt file" and "A malformed `data/settings.json` stops the boot". No test under `tests/infrastructure/` or lint checks this. Note: `test_seed_game_data_*` tests cover worlds and personas; none of the `load_tests.rs` fn names (listed with rg) covers a malformed `map.json` or persona file.

## Job 7. Write inside a transaction

Forms found: 4.

1. **`Tx` unit via `Storage::transaction` / `transaction_new_game`** (`transaction.rs:369`, `:378`), opened with a `TxToken` (`transaction.rs:39-41`). Every write goes through the write guard; 13 `TxWrite` kinds (InsertGame at `:79`; the other 12 at `:129`-`:322`). Production callers: `application/generation/gate.rs:236` and `:245` only (2 sites). `gate.rs` calls `tx.<method>(` 25 times (command: `rg -c '\btx\.(insert_message|...)\(' gate.rs` → 25). Rule: `walker_rows.rs:51-56` (Rule 3) restricts `TxToken::new` to `gate.rs` and `test_support/`.
2. **`with_backend_mut` single statement, no transaction.** 41 matches in the storage files (`rg -c 'with_backend_mut' $S`, summed), for example `llm_messages.rs:15` (`SaveLlmMessage`, which inserts and then prunes in the same closure), `games.rs:85` (`UpdateGameDisplayName`), `core.rs:260` (`touch_game_updated_at`).
3. **`conn.unchecked_transaction()` called directly inside a storage method.** `worlds.rs:177` (in `write_world`, comment at `:174` "World and map are one write..."). No `Tx`, no `TxWrite`, no write guard. The same call is also used in migrations (`plumbing.rs`, v9..v34 batch).
4. **`with_backend_writes`** (`core.rs:217`), used by `transaction.rs:394` to collect the changed kinds, and by `core.rs:213` as the base of `with_backend_mut`.

Same table written through two forms: `games` is written inside a `Tx` (`set_game_config`) and outside one (`games.rs:92` `UPDATE games SET display_name=?, updated_at=? WHERE ...`; `core.rs:266`). Rule search: `storage_design.md` says "The seed flow sits outside this rule" and "A write that needs more than one row ... writes them in one transaction". Only Rule 3 is machine-checked, and only for who may open a `Tx`.

## Job 8. Convert a stored row to a domain type

Forms found: 4.

1. **Inherent method on the model.** `models/game.rs:53` `to_game`, `character.rs:49` `to_card`, `persona.rs:42` `to_card`, `world.rs:44` `to_card`, `settings.rs:43` `to_settings`, `prompt_preset.rs:44` `into_preset` (takes `self`; the others take `&self`). 6 sites.
2. **`TryFrom` impl in `mappers/`.** `mappers/message.rs:29` `TryFrom<&DbSwipe> for Swipe`, `:45` `TryFrom<(&DbMessage, &[DbSwipe])> for Message`, `mappers/llm_message.rs:10` `TryFrom<&DbLlmMessage> for LlmMessage`. 3 sites.
3. **`FromSql` impl.** `mappers/message.rs:15`, `:22`. 2 sites.
4. **Direct domain type from the row.** `stories.rs:249` `StoryRow` (no `Db*` struct); `docks.rs` builds the dock record from a tuple read and `serde_json::from_str` (`docks.rs:38`).

One infallible `From` impl exists, in the write direction: `mappers/llm_message.rs:36` `impl From<&LlmMessage> for DbLlmMessage` (`rg -n '^\s*impl From<' $S`; the only hit). No mapper free function was found. Rule: none found. The `AGENTS.md` structure index describes `mappers/` as "Row-to-domain object mapping" and `models/` as "Database schema entity definitions"; it does not say when a method is used instead.

## Job 9. Handle a stored value that does not parse

Forms found: 5.

1. **Silent default for enum-like text.** `models/game.rs:63-70` and `models/world.rs:56-63` call `NarratorMode::parse_or_default`, `NarrativePerspective::parse_or_default`, `NarrativeTense::parse_or_default`. No log in these calls.
2. **Labelled `EngineError::Parse` for JSON columns.** `models/character.rs:51` / `persona.rs:44`: `"Failed to deserialize inventory: {e}"`; `worlds.rs:110`: `"Failed to deserialize map: {e}"`. Also in `settings.rs` (4 uses), `world.rs` (2), `prompt_preset.rs` (2).
3. **Labelled error for a number out of range.** `models/prompt_preset.rs:55` `"Invalid option_count in the database: {count}"`.
4. **Unlabelled `?` on `serde_json::from_str`**, which becomes `EngineError::Serde` (variant with `#[from] serde_json::Error` at `error.rs:149`). `docks.rs:38`, `stories.rs:238`, `:343`, `mappers/message.rs:39`, `models/game.rs:92-93`.
5. **Wrapped as a rusqlite conversion error.** `stories.rs:255` `rusqlite::Error::FromSqlConversionFailure(`.

Empty text read back: `models/character.rs:65-67`, `persona.rs:54-56`, `world.rs:54-55` map `""` to `None` with `.filter(|s| !s.is_empty())`.

Rule: none found. No form skips a row (no "skip" form in storage reads; skip happens only in bootstrap seeding, job 6).

## Job 10. Add a JSON data file under `data/`

Layout (known, `ls`): `data/characters/<group>/*.json` (2 groups: `redmist_estate` 5 files, `test` 3), `data/personas/*.json` (2: `julian`, `test_player`), `data/prompt_presets/<type>/*.json`, `data/worlds/<id>/{world.json,map.json}` (2 worlds: `redmist_estate`, `test`), `data/settings.json`, `data/schemas/` with 4 files: `character`, `map`, `settings`, `world` `.schema.json`.

Forms found: 3 (by validation and by Rust read).

1. **Schema plus relational checks.** `scripts/validate_data.py` (186 lines) validates `settings.json`, `world.json`, `map.json`, personas and characters against the 4 schemas and checks references (connection slot ids, `starting_room_id` in the map, image files exist, scenario character references, trigger `room_id`). Characters and personas share `character.schema.json` (required: name, description, personality, scenario).
2. **No schema, no validation.** `data/prompt_presets/**`: `rg -n 'prompt_presets' scripts/validate_data.py build.py` → no hit; there is no preset schema in `data/schemas/`.
3. **Rust read.** `bootstrap/load.rs:12` `read_json_file<T: DeserializeOwned>` (used at `:64`, `:102`, `:122`, `:147`, `:178`) for settings, world, map, character, persona; `bootstrap/run.rs:211` reads presets as `serde_json::Value` and picks fields with `seed_field` (`run.rs:179`); `src/utils/cli.rs:87` reads `world.json` again with `serde_json::from_str::<WorldManifest>(&json).ok()?`.

Does each kind have a schema? Settings yes, world yes, map yes, character yes, persona (shares the character schema), prompt preset no. No rule: `rg 'deny_unknown_fields' src/domain/model` → no hit; `build.py:284` names `python scripts/validate_data.py`. The script loads the 4 schemas at `validate_data.py:72-75` and applies `char_schema` to both personas (`:87`) and characters (`:88`).

## Job 11. Other jobs with two or more forms (not in the list)

A. **Parse a stored timestamp.** 2 forms: shared `parse_datetime(rfc3339, field)` (`plumbing.rs:8`, returns `EngineError::Parse("Invalid {field}: {e}")`, used by `to_game` and the story read) versus inline `DateTime::parse_from_rfc3339` with its own message (`mappers/message.rs:51`, `mappers/llm_message.rs:14`).

B. **Write a row that may already exist.** 4 forms: `INSERT ... ON CONFLICT(...) DO UPDATE` (`presets.rs:129`, `worlds.rs:217`, `transaction.rs:311`); `INSERT OR IGNORE` (`characters.rs:63`, `personas.rs:62`, settings seed); `INSERT OR REPLACE` (`transaction.rs:334` `game_docks`; settings save uses `INSERT OR {verb}` with verb REPLACE); UPDATE then INSERT if 0 rows (`worlds.rs:273` `write_map_row`).

C. **Store absent optional text.** 2 forms: empty text becomes NULL (`characters.rs:73-75`, `personas.rs:71-73`, `.filter(|s| !s.is_empty())`) versus `unwrap_or_default()` storing `""` (`worlds.rs:230-231` and `:321-322`).

D. **Report that an UPDATE/DELETE hit nothing.** Checks `affected == 0` / `updated == 0` in 3 places (`transaction.rs:293`, `games.rs:96`, `worlds.rs:286`). Other updates and deletes in `with_backend_mut` closures do not check the count (`worlds.rs:388`, `presets.rs:174`, `llm_messages.rs:40`).

E. **Read an optional single row.** `QueryReturnedNoRows` matched in 10 places across 7 files; `rows.next()` matching in `llm_messages.rs:70` and `presets.rs:54`. Settings returns `AppSettings::default()` when the row is absent.

F. **Read and write a boolean column.** Stored as integer; read as `!= 0` (`models/game.rs:47`, `world.rs:40`, `prompt_preset.rs:67`, `mappers/message.rs:36`), written as `if x { 1 } else { 0 }` (`presets.rs:124`, `transaction.rs:194`).

No rule found for A to F.

## One form

- Job 6, the `INSERT OR IGNORE` and upsert write forms: each seeded kind has exactly one write call (one `seed_*` method per kind), so there is one form per kind.
- Opening a `Tx` outside `gate.rs`: one form only (`TxToken::new`; Rule 3).
- Migration driver: one form (`migrate_up_to` with `version < step && step <= up_to`, one `unchecked_transaction`).
- Migration column-presence check: one form (`column_exists` over `pragma_table_info`).
- Change counters: one form (`changes.rs`, per `storage_design.md`).

## Not checked

- Whether `tests/storage` tests cover each migration or each seed path beyond the test names listed above.
- Exact counts of `TxWrite` writers per kind and of `tx.*` call sites in `gate.rs` per method (only totals).
- `src/bootstrap/init_game.rs` and `wiring.rs` for further seed or migration paths (read, not counted).
- The numbered-array-bind count (about 16) came from a loose regex and may be off by a few.
- `src/lib.rs` lints: `rg -n 'lints|clippy' src/lib.rs clippy.toml` showed only general lints (`unwrap_used`, `expect_used`, `dbg_macro`, `todo`, `unimplemented`); none is storage-specific. The rest of `clippy.toml` was not read.
