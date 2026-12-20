use rusqlite::Connection;

use super::built_in_default_seeds::SYSTEM_DEFAULT_SEEDS;
use super::built_in_default_seeds::test_support::{
    StoredPreset, insert_preset, parse_seed_for_test, stored_preset,
};
use super::plumbing::{
    BASE_VERSION, LATEST_VERSION, MIGRATION_STEPS, MigrationStep, migrate_up_to, run_migrations,
};
use crate::adapters::driven::storage::{db::DbPool, DeletedSeedKey, Storage};
use crate::domain::model::llm_message::{CallKind, LlmMessagesFilter};
use crate::error::{DatabaseContext, EngineError};
use crate::test_support::fixtures::llm_message;

fn user_version(conn: &Connection) -> i32 {
    conn.query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap()
}

fn table_names(conn: &Connection) -> Vec<String> {
    let mut stmt = conn
        .prepare("SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name")
        .unwrap();
    let rows = stmt.query_map([], |row| row.get::<_, String>(0)).unwrap();
    rows.collect::<Result<Vec<_>, _>>().unwrap()
}

fn insert_game(conn: &Connection) {
    conn.execute(
        "INSERT INTO games (world_name, world_key, name, created_at, updated_at) \
         VALUES ('w', 'w', 'g', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
        [],
    )
    .unwrap();
}

fn count_games(conn: &Connection) -> i64 {
    conn.query_row("SELECT COUNT(*) FROM games", [], |row| row.get(0))
        .unwrap()
}

#[test]
fn test_a_fresh_database_gets_the_base_schema_and_migrations() {
    let conn = Connection::open_in_memory().unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert_eq!(
        table_names(&conn),
        [
            "card_changes",
            "characters",
            "deleted_seeds",
            "game_docks",
            "games",
            "images",
            "llm_messages",
            "maps",
            "memory_entries",
            "message_swipes",
            "messages",
            "personas",
            "prompt_presets",
            "rewrite_rows",
            "settings",
            "sqlite_sequence",
            "worlds",
        ]
    );
}

fn insert_world(conn: &Connection) {
    conn.execute(
        "INSERT INTO worlds (key, name, created_at, updated_at) \
         VALUES ('w', 'World', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
        [],
    )
    .unwrap();
}

fn count_worlds(conn: &Connection) -> i64 {
    conn.query_row("SELECT COUNT(*) FROM worlds", [], |row| row.get(0))
        .unwrap()
}

fn table_columns(conn: &Connection, table: &str) -> Vec<(String, String, i64, Option<String>)> {
    let mut stmt = conn
        .prepare(&format!(
            "SELECT name, type, \"notnull\", dflt_value FROM pragma_table_info('{table}')"
        ))
        .unwrap();
    stmt.query_map([], |row| {
        Ok((row.get(0)?, row.get(1)?, row.get(2)?, row.get(3)?))
    })
    .unwrap()
    .collect::<Result<Vec<_>, _>>()
    .unwrap()
}

#[test]
fn test_a_database_at_the_base_version_opens_again_and_keeps_worlds() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, &[], BASE_VERSION).unwrap();
    insert_world(&conn);
    insert_game(&conn);

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert_eq!(count_worlds(&conn), 1);
    assert_eq!(count_games(&conn), 0);
    assert!(table_names(&conn).iter().any(|name| name == "rewrite_rows"));
}

#[test]
fn test_a_database_newer_than_the_supported_version_is_refused_and_left_as_it_was() {
    let conn = Connection::open_in_memory().unwrap();
    run_migrations(&conn).unwrap();
    insert_game(&conn);
    let newer = LATEST_VERSION + 1;
    conn.pragma_update(None, "user_version", newer).unwrap();

    let refusal = run_migrations(&conn).unwrap_err().to_string();

    assert!(
        refusal.contains(&newer.to_string()) && refusal.contains(&LATEST_VERSION.to_string()),
        "the refusal names both versions: {refusal}"
    );
    assert_eq!(user_version(&conn), newer);
    assert_eq!(count_games(&conn), 1);
}

#[test]
fn test_a_database_older_than_the_base_version_is_refused_and_left_as_it_was() {
    let conn = Connection::open_in_memory().unwrap();
    let older = BASE_VERSION - 1;
    conn.pragma_update(None, "user_version", older).unwrap();

    let refusal = run_migrations(&conn).unwrap_err().to_string();

    assert!(
        refusal.contains(&format!("version {older}"))
            && refusal.contains(&format!("base version {BASE_VERSION}")),
        "the refusal names both versions: {refusal}"
    );
    assert_eq!(user_version(&conn), older);
    assert!(table_names(&conn).is_empty(), "no table is created");
}

fn add_first_column(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch("ALTER TABLE games ADD COLUMN step_one TEXT")
        .db_context("step one")
}

fn add_second_column(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch("ALTER TABLE games ADD COLUMN step_two TEXT")
        .db_context("step two")
}

fn fail_step(_conn: &Connection) -> Result<(), EngineError> {
    Err(EngineError::Config("injected step failure".to_string()))
}

const STEPS_AFTER_THE_BASE: &[MigrationStep] = &[
    MigrationStep {
        version: BASE_VERSION + 1,
        apply: add_first_column,
    },
    MigrationStep {
        version: BASE_VERSION + 2,
        apply: add_second_column,
    },
];

fn has_column(conn: &Connection, table: &str, column: &str) -> bool {
    super::plumbing::has_column(conn, table, column, "test has_column").unwrap()
}

#[test]
fn test_a_database_at_the_base_version_runs_each_later_step_once_in_order() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, &[], BASE_VERSION).unwrap();
    insert_game(&conn);

    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, BASE_VERSION + 1).unwrap();

    assert_eq!(user_version(&conn), BASE_VERSION + 1);
    assert!(has_column(&conn, "games", "step_one"));
    assert!(!has_column(&conn, "games", "step_two"));

    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, BASE_VERSION + 2).unwrap();
    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, BASE_VERSION + 2).unwrap();

    assert_eq!(user_version(&conn), BASE_VERSION + 2);
    assert!(has_column(&conn, "games", "step_two"));
    assert_eq!(count_games(&conn), 1, "a step keeps the stored rows");
}

#[test]
fn test_a_fresh_database_gets_the_base_schema_and_then_the_later_steps() {
    let conn = Connection::open_in_memory().unwrap();

    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, BASE_VERSION + 2).unwrap();

    assert_eq!(user_version(&conn), BASE_VERSION + 2);
    assert!(has_column(&conn, "games", "step_one") && has_column(&conn, "games", "step_two"));
}

#[test]
fn test_a_failing_step_rolls_back_the_whole_upgrade() {
    let conn = Connection::open_in_memory().unwrap();
    let failing = [MigrationStep {
        version: BASE_VERSION + 1,
        apply: fail_step,
    }];

    assert!(migrate_up_to(&conn, &failing, BASE_VERSION + 1).is_err());

    assert_eq!(user_version(&conn), 0);
    assert!(
        table_names(&conn).is_empty(),
        "the base schema rolls back with the failed step"
    );
}

#[test]
fn test_a_v39_database_with_prompt_columns_upgrades_to_v40_and_keeps_raw_request_json() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 39).unwrap();
    conn.execute_batch(
        "ALTER TABLE llm_messages ADD COLUMN system_prompt TEXT NOT NULL DEFAULT '';
         ALTER TABLE llm_messages ADD COLUMN user_prompt TEXT NOT NULL DEFAULT '';",
    )
    .unwrap();
    let payload = r#"{"messages":[{"role":"user","content":"hello"}]}"#;
    conn.execute(
        "INSERT INTO llm_messages
         (agent_name, backend_name, model_name, system_prompt, user_prompt,
          raw_request_json, raw_response_json, parsed_response, error_message,
          created_at, game_id)
         VALUES ('narrator', 'Mock', 'mock', 'legacy sys', 'legacy user',
                 ?1, '{}', 'answer', NULL, '2026-01-01T00:00:00Z', NULL)",
        [payload],
    )
    .unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert!(!has_column(&conn, "llm_messages", "system_prompt"));
    assert!(!has_column(&conn, "llm_messages", "user_prompt"));
    assert!(has_column(&conn, "llm_messages", "raw_request_json"));
    let saved_payload: String = conn
        .query_row(
            "SELECT raw_request_json FROM llm_messages WHERE agent_name = 'narrator'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(saved_payload, payload);
}

#[test]
fn test_a_v43_database_upgrades_to_v44_and_old_rows_read_with_no_call_kind() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        migrate_up_to(&conn, MIGRATION_STEPS, 43).unwrap();
        conn.execute_batch("ALTER TABLE llm_messages DROP COLUMN call_kind;")
            .unwrap();
        assert!(!has_column(&conn, "llm_messages", "call_kind"));
        conn.execute(
            "INSERT INTO llm_messages
             (agent_name, backend_name, model_name, raw_request_json, raw_response_json,
              parsed_response, error_message, created_at, game_id)
             VALUES ('narrator', 'Mock', 'legacy-model', '{}', '{}', 'answer', NULL,
                     '2026-01-01T00:00:00Z', NULL)",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    {
        let conn = pool.conn();
        assert_eq!(user_version(&conn), LATEST_VERSION);
        assert!(has_column(&conn, "llm_messages", "call_kind"));
    }
    let storage = Storage::new_sqlite(pool);
    let rows = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .unwrap();
    assert_eq!(rows.len(), 1);
    assert_eq!(rows[0].model_name, "legacy-model");
    assert_eq!(rows[0].call_kind, None);

    let mut newer = llm_message("quantifier", "new-model", None, 0);
    newer.call_kind = Some(CallKind::Quantifier);
    storage.save_llm_message(&newer).unwrap();

    let rows = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .unwrap();
    assert_eq!(rows.len(), 2);
    assert_eq!(rows[0].call_kind, None);
    assert_eq!(rows[1].call_kind, Some(CallKind::Quantifier));
}

#[test]
fn test_migration_46_adds_response_length_and_refreshes_system_defaults() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 45).unwrap();
    conn.execute_batch("ALTER TABLE prompt_presets DROP COLUMN response_length;")
        .unwrap();
    assert!(!has_column(&conn, "prompt_presets", "response_length"));

    insert_preset(&conn, "system_default", "Old Default", "system", true);
    insert_preset(&conn, "system_if_default", "Old IF", "system", true);
    insert_preset(&conn, "system_custom", "My System", "system", false);
    let custom_parameters = r#"{"temperature":0.7}"#;
    conn.execute(
        "UPDATE prompt_presets SET parameters = ?1
         WHERE id IN ('system_default', 'system_if_default')",
        [custom_parameters],
    )
    .unwrap();
    let custom_before = stored_preset(&conn, "system_custom").unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert!(has_column(&conn, "prompt_presets", "response_length"));
    for (name, json) in SYSTEM_DEFAULT_SEEDS {
        let seed = parse_seed_for_test(name, json);
        let mut expected = StoredPreset::of_seed(&seed);
        expected.parameters = custom_parameters.to_string();
        assert_eq!(
            stored_preset(&conn, &seed.id),
            Some(expected),
            "{} refreshes to the response_length template while keeping parameters and NULL response_length",
            seed.id
        );
    }
    assert_eq!(
        stored_preset(&conn, "system_custom"),
        Some(custom_before),
        "user-edited presets keep their text and stay with NULL response_length"
    );
}

#[test]
fn test_a_v46_database_upgrades_to_v47_and_keeps_existing_personas_free() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        migrate_up_to(&conn, MIGRATION_STEPS, 46).unwrap();
        conn.execute_batch(
            "DROP INDEX IF EXISTS idx_personas_world;
             ALTER TABLE personas DROP COLUMN world_id;",
        )
        .unwrap();
        assert!(!has_column(&conn, "personas", "world_id"));
        conn.execute(
            "INSERT INTO personas (key, name, created_at, updated_at)
             VALUES ('legacy_free', 'Legacy Free', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    {
        let conn = pool.conn();
        assert_eq!(user_version(&conn), LATEST_VERSION);
        assert!(has_column(&conn, "personas", "world_id"));
    }
    let storage = Storage::new_sqlite(pool);
    let legacy = storage.get_persona("legacy_free").unwrap().unwrap();
    assert_eq!(legacy.card.sheet.name, "Legacy Free");
    assert_eq!(legacy.world_key, None);

    let world = crate::domain::model::world::WorldCard {
        key: "migrated_world".to_string(),
        name: "Migrated World".to_string(),
        ..Default::default()
    };
    let map = crate::domain::model::map::MapDef {
        overworld: crate::domain::model::map::Overworld {
            id: "m".to_string(),
            name: "M".to_string(),
            regions: vec![],
        },
    };
    let world_id = storage.seed_world(&world, &map).unwrap();
    let world_persona = crate::test_support::TestPersona::named("Migrated Resident");
    storage
        .seed_persona("migrated_resident", Some(world_id), &world_persona)
        .unwrap();
    assert_eq!(
        storage
            .get_persona("migrated_resident")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("migrated_world")
    );

    storage.delete_world("migrated_world").unwrap();
    assert!(storage.get_persona("migrated_resident").unwrap().is_none());
    assert!(storage.get_persona("legacy_free").unwrap().is_some());
}

#[test]
fn test_a_v47_database_upgrades_to_v48_and_stores_deleted_seeds() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        migrate_up_to(&conn, MIGRATION_STEPS, 47).unwrap();
        conn.execute_batch("DROP TABLE IF EXISTS deleted_seeds;")
            .unwrap();
        assert!(
            !table_names(&conn)
                .iter()
                .any(|name| name == "deleted_seeds")
        );
        conn.execute(
            "INSERT INTO worlds (key, name, created_at, updated_at)
             VALUES ('legacy_world', 'Legacy World', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        let world_id = conn.last_insert_rowid();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (?1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}',
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [world_id],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO personas (key, name, created_at, updated_at)
             VALUES ('legacy_persona', 'Legacy Persona', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    {
        let conn = pool.conn();
        assert_eq!(user_version(&conn), LATEST_VERSION);
        assert!(
            table_names(&conn)
                .iter()
                .any(|name| name == "deleted_seeds")
        );
    }
    let storage = Storage::new_sqlite(pool);
    assert!(storage.get_world("legacy_world").unwrap().is_some());
    assert!(storage.get_persona("legacy_persona").unwrap().is_some());

    storage.delete_world("legacy_world").unwrap();
    assert!(
        storage
            .is_seed_deleted(DeletedSeedKey::World("legacy_world"))
            .unwrap()
    );
    storage
        .record_deleted_seed(DeletedSeedKey::Character {
            world_key: "other_world",
            character_key: "ada",
        })
        .unwrap();
    storage
        .record_deleted_seed(DeletedSeedKey::Persona("legacy_persona"))
        .unwrap();
    assert!(
        storage
            .is_seed_deleted(DeletedSeedKey::Character {
                world_key: "other_world",
                character_key: "ada",
            })
            .unwrap()
    );
    assert!(
        storage
            .is_seed_deleted(DeletedSeedKey::Persona("legacy_persona"))
            .unwrap()
    );
}

fn restore_summary_columns(conn: &Connection) {
    conn.execute_batch(
        "ALTER TABLE personas DROP COLUMN secrets;
         ALTER TABLE personas ADD COLUMN summary TEXT;
         ALTER TABLE characters DROP COLUMN secrets;
         ALTER TABLE characters ADD COLUMN summary TEXT;",
    )
    .unwrap();
}

fn drop_v52_columns(conn: &Connection) {
    drop_objectives_column(conn);
    conn.execute_batch(
        "ALTER TABLE worlds DROP COLUMN lorebook;
         ALTER TABLE llm_messages DROP COLUMN unprompted_entries;",
    )
    .unwrap();
}

/// A database before step 55 has no `objectives` column, though the fresh schema holds it.
fn drop_objectives_column(conn: &Connection) {
    drop_story_frame_and_writing_style_columns(conn);
    conn.execute_batch("ALTER TABLE worlds DROP COLUMN objectives;")
        .unwrap();
}

/// A database before step 56 has neither `story_frame` nor `writing_style`.
fn drop_story_frame_and_writing_style_columns(conn: &Connection) {
    conn.execute_batch(
        "ALTER TABLE worlds DROP COLUMN story_frame;
         ALTER TABLE worlds DROP COLUMN writing_style;",
    )
    .unwrap();
}

/// A database before step 57 has neither objective check column.
fn drop_objective_check_columns(conn: &Connection) {
    conn.execute_batch(
        "ALTER TABLE games DROP COLUMN active_objective_check_prompt_preset_id;
         ALTER TABLE settings DROP COLUMN objective_check_connection_id;",
    )
    .unwrap();
}

fn prepare_v46_database(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, 46).unwrap();
    conn.execute_batch(
        "DROP INDEX IF EXISTS idx_personas_world;
         ALTER TABLE personas DROP COLUMN world_id;
         DROP TABLE IF EXISTS deleted_seeds;
         ALTER TABLE games ADD COLUMN persona_name TEXT NOT NULL DEFAULT '';
         ALTER TABLE worlds DROP COLUMN triggers;
         ALTER TABLE characters ADD COLUMN triggers TEXT NOT NULL DEFAULT '[]';",
    )
    .unwrap();
    restore_summary_columns(conn);
    drop_v52_columns(conn);
}

fn prepare_v48_database(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, 48).unwrap();
    conn.execute_batch(
        "ALTER TABLE games ADD COLUMN persona_name TEXT NOT NULL DEFAULT '';
         ALTER TABLE worlds DROP COLUMN triggers;
         ALTER TABLE characters ADD COLUMN triggers TEXT NOT NULL DEFAULT '[]';",
    )
    .unwrap();
    restore_summary_columns(conn);
    drop_v52_columns(conn);
}

fn prepare_v49_database(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, 49).unwrap();
    restore_summary_columns(conn);
    drop_v52_columns(conn);
}

fn assert_same_schema_as_fresh(prepare_old: fn(&Connection)) {
    let fresh = Connection::open_in_memory().unwrap();
    run_migrations(&fresh).unwrap();

    let upgraded = Connection::open_in_memory().unwrap();
    prepare_old(&upgraded);
    run_migrations(&upgraded).unwrap();

    assert_eq!(user_version(&fresh), LATEST_VERSION);
    assert_eq!(user_version(&upgraded), LATEST_VERSION);
    let tables = table_names(&fresh);
    assert_eq!(tables, table_names(&upgraded));
    for table in tables {
        assert_eq!(
            table_columns(&fresh, &table),
            table_columns(&upgraded, &table),
            "columns differ on table {table}"
        );
    }
}

#[test]
fn test_fresh_and_v46_upgraded_databases_share_the_exact_same_schema() {
    assert_same_schema_as_fresh(prepare_v46_database);
}

#[test]
fn test_fresh_and_v48_upgraded_databases_share_the_exact_same_schema() {
    assert_same_schema_as_fresh(prepare_v48_database);
}

#[test]
fn test_a_v48_database_upgrades_to_v49_slugifies_clashing_triggers_in_order() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        prepare_v48_database(&conn);
        conn.execute(
            "INSERT INTO worlds (id, key, name, created_at, updated_at)
             VALUES (1, 'redmist_estate', 'Redmist Estate', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        let triggers_b = r#"[
            {"requirement":{"operator":"Eq","threshold":0},"narration":{"name":"Gabriella Introduction","narration_prompt":"First hello."},"repeat":false,"room_id":"entrance_hall"},
            {"requirement":{"operator":"Gte","threshold":1},"narration":{"name":"Gabriella Introduction","narration_prompt":"Second hello."},"repeat":true}
        ]"#;
        let triggers_a = r#"[
            {"requirement":{"operator":"Eq","threshold":0},"narration":{"name":"Gabriella Introduction","narration_prompt":"Alma first."},"repeat":false}
        ]"#;
        conn.execute(
            "INSERT INTO characters (key, world_id, name, triggers, created_at, updated_at)
             VALUES ('gabriella', 1, 'Gabriella', ?1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [triggers_b],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO characters (key, world_id, name, triggers, created_at, updated_at)
             VALUES ('alma', 1, 'Alma', ?1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [triggers_a],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    let storage = Storage::new_sqlite(pool);
    let world = storage.require_world("redmist_estate").unwrap();
    let keys_and_chars: Vec<(&str, Option<&str>)> = world
        .world_card
        .triggers
        .iter()
        .map(|t| (t.key.as_str(), t.character_id.as_deref()))
        .collect();
    assert_eq!(
        keys_and_chars,
        vec![
            ("gabriella_introduction", Some("alma")),
            ("gabriella_introduction_2", Some("gabriella")),
            ("gabriella_introduction_3", Some("gabriella")),
        ]
    );
}

#[test]
fn test_fresh_and_v49_upgraded_databases_share_the_exact_same_schema() {
    assert_same_schema_as_fresh(prepare_v49_database);
}

#[test]
fn test_a_v49_database_upgrades_to_v50_adds_secrets_and_drops_summary() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        prepare_v49_database(&conn);
        conn.execute(
            "INSERT INTO worlds (id, key, name, created_at, updated_at)
             VALUES (1, 'estate', 'Estate', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}',
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO characters (key, world_id, name, description, summary, created_at, updated_at)
             VALUES ('gabriella', 1, 'Gabriella', 'Lady of the manor.', 'Old summary', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO personas (key, world_id, name, description, summary, created_at, updated_at)
             VALUES ('julian', 1, 'Julian', 'The cousin.', 'Old persona summary', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    {
        let conn = pool.conn();
        assert_eq!(user_version(&conn), LATEST_VERSION);
        let char_cols: Vec<String> = table_columns(&conn, "characters")
            .into_iter()
            .map(|(name, _, _, _)| name)
            .collect();
        let persona_cols: Vec<String> = table_columns(&conn, "personas")
            .into_iter()
            .map(|(name, _, _, _)| name)
            .collect();
        assert!(!char_cols.contains(&"summary".to_string()));
        assert!(char_cols.contains(&"secrets".to_string()));
        assert!(!persona_cols.contains(&"summary".to_string()));
        assert!(persona_cols.contains(&"secrets".to_string()));
    }

    let storage = Storage::new_sqlite(pool);
    let chars = storage.list_characters(1).unwrap();
    assert_eq!(chars.len(), 1);
    assert_eq!(chars[0].sheet.description, "Lady of the manor.");
    assert_eq!(chars[0].sheet.secrets, "");

    let persona = storage.require_persona("julian").unwrap();
    assert_eq!(persona.card.sheet.description, "The cousin.");
    assert_eq!(persona.card.sheet.secrets, "");
}

#[test]
fn test_migration_51_refreshes_untouched_system_defaults_with_perspective_rule() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 50).unwrap();

    insert_preset(&conn, "system_default", "Old Default", "system", true);
    insert_preset(&conn, "system_if_default", "Old IF", "system", true);
    let custom_parameters = r#"{"temperature":0.7}"#;
    conn.execute(
        "UPDATE prompt_presets SET parameters = ?1, response_length = 'short'
         WHERE id IN ('system_default', 'system_if_default')",
        [custom_parameters],
    )
    .unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    for (name, json) in SYSTEM_DEFAULT_SEEDS {
        let seed = parse_seed_for_test(name, json);
        let output_format = seed.output_format.as_deref().unwrap();
        assert!(output_format.contains("{{narrative_perspective}}"));
        assert!(output_format.contains("Perspective: keep every reference to the protagonist"));
        let mut expected = StoredPreset::of_seed(&seed);
        expected.parameters = custom_parameters.to_string();
        expected.response_length = Some("short".to_string());
        assert_eq!(
            stored_preset(&conn, &seed.id),
            Some(expected),
            "{} refreshes to the perspective output_format while keeping parameters and response_length",
            seed.id
        );
    }
}

#[test]
fn test_migration_51_leaves_player_edited_system_copies_untouched() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 50).unwrap();

    insert_preset(&conn, "system_default", "Edited Default", "system", false);
    insert_preset(&conn, "system_if_default", "Edited IF", "system", false);
    insert_preset(&conn, "system_player_copy", "Player Copy", "system", false);
    let default_before = stored_preset(&conn, "system_default").unwrap();
    let if_before = stored_preset(&conn, "system_if_default").unwrap();
    let copy_before = stored_preset(&conn, "system_player_copy").unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert_eq!(stored_preset(&conn, "system_default"), Some(default_before));
    assert_eq!(stored_preset(&conn, "system_if_default"), Some(if_before));
    assert_eq!(
        stored_preset(&conn, "system_player_copy"),
        Some(copy_before)
    );
}

fn prepare_v51_database(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, 51).unwrap();
    drop_v52_columns(conn);
}

#[test]
fn test_fresh_and_v51_upgraded_databases_share_the_exact_same_schema() {
    assert_same_schema_as_fresh(prepare_v51_database);
}

#[test]
fn test_a_v51_database_upgrades_to_v52_and_adds_lorebook_and_unprompted_entries() {
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        prepare_v51_database(&conn);
        conn.execute(
            "INSERT INTO worlds (id, key, name, created_at, updated_at)
             VALUES (1, 'legacy_world', 'Legacy World', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}',
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO llm_messages (agent_name, backend_name, model_name, raw_request_json, raw_response_json, parsed_response, created_at)
             VALUES ('narrator', 'Mock', 'm1', '{}', '{}', 'ok', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    {
        let conn = pool.conn();
        assert_eq!(user_version(&conn), LATEST_VERSION);
        assert!(has_column(&conn, "worlds", "lorebook"));
        assert!(has_column(&conn, "llm_messages", "unprompted_entries"));
        let lorebook_raw: String = conn
            .query_row("SELECT lorebook FROM worlds WHERE id = 1", [], |row| {
                row.get(0)
            })
            .unwrap();
        assert_eq!(lorebook_raw, "{}");
        let unprompted_raw: String = conn
            .query_row(
                "SELECT unprompted_entries FROM llm_messages WHERE id = 1",
                [],
                |row| row.get(0),
            )
            .unwrap();
        assert_eq!(unprompted_raw, "[]");
    }

    let storage = Storage::new_sqlite(pool);
    let world = storage.require_world("legacy_world").unwrap();
    assert!(world.world_card.lorebook.character_modes.is_empty());
    assert!(world.world_card.lorebook.entries.is_empty());
    let messages = storage
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .unwrap();
    assert_eq!(messages.len(), 1);
    assert_eq!(messages[0].parsed_response, "ok");
}

fn prepare_v52_database(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, 52).unwrap();
    drop_objectives_column(conn);
}

#[test]
fn test_migration_53_creates_card_changes_table_matching_fresh_schema() {
    assert_same_schema_as_fresh(prepare_v52_database);
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 52).unwrap();
    assert!(!table_names(&conn).contains(&"card_changes".to_string()));

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert!(table_names(&conn).contains(&"card_changes".to_string()));
}

const IMAGES_STEP: i32 = 54;

fn prepare_database_before_images(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, IMAGES_STEP - 1).unwrap();
    drop_objectives_column(conn);
}

#[test]
fn test_migration_54_creates_images_table_matching_fresh_schema() {
    assert_same_schema_as_fresh(prepare_database_before_images);
    let conn = Connection::open_in_memory().unwrap();
    prepare_database_before_images(&conn);
    assert!(!table_names(&conn).contains(&"images".to_string()));

    run_migrations(&conn).unwrap();

    assert!(table_names(&conn).contains(&"images".to_string()));
}

const OBJECTIVES_STEP: i32 = 55;

fn prepare_database_before_objectives(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, OBJECTIVES_STEP - 1).unwrap();
    drop_objectives_column(conn);
}

#[test]
fn test_a_v54_database_upgrades_to_v55_and_gives_each_world_no_objectives() {
    assert_same_schema_as_fresh(prepare_database_before_objectives);
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        prepare_database_before_objectives(&conn);
        assert!(!has_column(&conn, "worlds", "objectives"));
        conn.execute(
            "INSERT INTO worlds (id, key, name, created_at, updated_at)
             VALUES (1, 'legacy_world', 'Legacy World', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}',
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    assert_eq!(user_version(&pool.conn()), LATEST_VERSION);
    let storage = Storage::new_sqlite(pool);
    let world = storage.require_world("legacy_world").unwrap();
    assert!(world.world_card.objectives.is_empty());
}

const STORY_FRAME_AND_WRITING_STYLE_STEP: i32 = 56;

fn prepare_database_before_story_frame_and_writing_style(conn: &Connection) {
    migrate_up_to(
        conn,
        MIGRATION_STEPS,
        STORY_FRAME_AND_WRITING_STYLE_STEP - 1,
    )
    .unwrap();
    drop_story_frame_and_writing_style_columns(conn);
}

#[test]
fn test_a_v55_database_upgrades_to_v56_and_gives_each_world_empty_story_frame_and_writing_style() {
    assert_same_schema_as_fresh(prepare_database_before_story_frame_and_writing_style);
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        prepare_database_before_story_frame_and_writing_style(&conn);
        assert!(!has_column(&conn, "worlds", "story_frame"));
        assert!(!has_column(&conn, "worlds", "writing_style"));
        conn.execute(
            "INSERT INTO worlds (id, key, name, created_at, updated_at)
             VALUES (1, 'legacy_world', 'Legacy World', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
        conn.execute(
            "INSERT INTO maps (world_id, map_data, created_at, updated_at)
             VALUES (1, '{\"overworld\":{\"id\":\"m\",\"name\":\"M\",\"regions\":[]}}',
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    assert_eq!(user_version(&pool.conn()), LATEST_VERSION);
    let storage = Storage::new_sqlite(pool);
    let world = storage.require_world("legacy_world").unwrap();
    assert!(world.world_card.story_frame.is_empty());
    assert!(world.world_card.writing_style.is_empty());
}

const OBJECTIVE_CHECK_STEP: i32 = 57;

fn prepare_database_before_objective_check(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, OBJECTIVE_CHECK_STEP - 1).unwrap();
    drop_objective_check_columns(conn);
}

#[test]
fn test_a_v56_database_upgrades_to_v57_with_objective_check_columns_agent_and_seed() {
    assert_same_schema_as_fresh(prepare_database_before_objective_check);
    let db_file = tempfile::NamedTempFile::new().unwrap();
    {
        let conn = Connection::open(db_file.path()).unwrap();
        prepare_database_before_objective_check(&conn);
        assert!(!has_column(
            &conn,
            "games",
            "active_objective_check_prompt_preset_id"
        ));
        assert!(!has_column(
            &conn,
            "settings",
            "objective_check_connection_id"
        ));
        super::built_in_default_seeds::test_support::insert_preset(
            &conn,
            "quantifier_default",
            "Default",
            "quantifier",
            true,
        );
        conn.execute(
            "INSERT INTO settings (id, connections, narration_connection_id, quantifier_connection_id, text_check, agents, mode_preset_registry, created_at, updated_at)
             VALUES (1, '[{\"id\":\"c1\",\"name\":\"C1\",\"provider\":\"Ollama\",\"model\":\"m\"}]', 'c1', 'c1', '{\"mode\":\"Disabled\"}',
                     '[{\"name\":\"quantifier\",\"agent_type\":\"quantifier\",\"enabled\":true},{\"name\":\"options\",\"agent_type\":\"options\",\"enabled\":true}]',
                     '[]', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
            [],
        )
        .unwrap();
    }

    let pool = DbPool::new(db_file.path().to_str().unwrap()).unwrap();
    assert_eq!(user_version(&pool.conn()), LATEST_VERSION);
    let storage = Storage::new_sqlite(pool);
    let settings = storage.get_settings().unwrap();
    assert_eq!(settings.objective_check_connection_id, None);
    assert!(
        settings
            .agents
            .iter()
            .any(|agent| agent.agent_type == "objective_check" && agent.enabled)
    );
    let preset = storage
        .get_preset("objective_check_default")
        .unwrap()
        .expect("migration seeds objective_check_default when built-in defaults exist");
    assert_eq!(
        preset.preset_type,
        crate::domain::model::prompt_preset::PresetType::ObjectiveCheck
    );
}

#[test]
fn test_migration_57_fails_on_corrupt_settings_agents_json() {
    let conn = Connection::open_in_memory().unwrap();
    prepare_database_before_objective_check(&conn);
    conn.execute(
        "INSERT INTO settings (id, connections, narration_connection_id, quantifier_connection_id, text_check, agents, mode_preset_registry, created_at, updated_at)
         VALUES (1, '[]', 'c1', 'c1', '{\"mode\":\"Disabled\"}', '{not-json', '[]', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
        [],
    )
    .unwrap();

    let err = run_migrations(&conn).unwrap_err();
    assert!(
        err.to_string().contains("Migration 57"),
        "expected Migration 57 failure on corrupt agents JSON, got: {err}"
    );
}
