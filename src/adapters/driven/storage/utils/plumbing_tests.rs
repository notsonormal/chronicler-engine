use rusqlite::Connection;

use super::built_in_default_seeds::SYSTEM_DEFAULT_SEEDS;
use super::built_in_default_seeds::test_support::{
    StoredPreset, insert_preset, parse_seed_for_test, stored_preset,
};
use super::plumbing::{
    BASE_VERSION, LATEST_VERSION, MIGRATION_STEPS, MigrationStep, migrate_up_to, run_migrations,
};
use crate::adapters::driven::storage::{db::DbPool, Storage};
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
            "characters",
            "game_docks",
            "games",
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

#[test]
fn test_a_database_at_the_base_version_opens_again_and_keeps_its_rows() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, &[], BASE_VERSION).unwrap();
    insert_game(&conn);

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert_eq!(count_games(&conn), 1);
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
fn test_migration_47_refreshes_untouched_system_defaults_with_perspective_rule() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 46).unwrap();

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

    assert_eq!(user_version(&conn), 47);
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
fn test_migration_47_leaves_player_edited_system_copies_untouched() {
    let conn = Connection::open_in_memory().unwrap();
    migrate_up_to(&conn, MIGRATION_STEPS, 46).unwrap();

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
