use rusqlite::Connection;

use super::plumbing::{migrate_up_to, run_migrations, MigrationStep};
use crate::error::{DatabaseContext, EngineError};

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
fn test_a_fresh_database_gets_the_base_schema_at_version_38() {
    let conn = Connection::open_in_memory().unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), 38);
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
            "settings",
            "sqlite_sequence",
            "worlds",
        ]
    );
}

#[test]
fn test_a_database_at_version_38_opens_again_and_keeps_its_rows() {
    let conn = Connection::open_in_memory().unwrap();
    run_migrations(&conn).unwrap();
    insert_game(&conn);

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), 38);
    assert_eq!(count_games(&conn), 1);
}

#[test]
fn test_a_database_older_than_the_base_version_is_refused_and_left_as_it_was() {
    let conn = Connection::open_in_memory().unwrap();
    conn.pragma_update(None, "user_version", 37).unwrap();

    let refusal = run_migrations(&conn).unwrap_err().to_string();

    assert!(
        refusal.contains("version 37") && refusal.contains("base version 38"),
        "the refusal names both versions: {refusal}"
    );
    assert_eq!(user_version(&conn), 37);
    assert!(table_names(&conn).is_empty(), "no table is created");
}

fn add_game_column_39(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch("ALTER TABLE games ADD COLUMN step_39 TEXT")
        .db_context("step 39")
}

fn add_game_column_40(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch("ALTER TABLE games ADD COLUMN step_40 TEXT")
        .db_context("step 40")
}

const STEPS_AFTER_THE_BASE: &[MigrationStep] = &[
    MigrationStep {
        version: 39,
        apply: add_game_column_39,
    },
    MigrationStep {
        version: 40,
        apply: add_game_column_40,
    },
];

fn has_game_column(conn: &Connection, column: &str) -> bool {
    conn.query_row(
        "SELECT COUNT(*) FROM pragma_table_info('games') WHERE name = ?",
        [column],
        |row| row.get::<_, i64>(0),
    )
    .unwrap()
        > 0
}

#[test]
fn test_a_database_at_the_base_version_runs_each_later_step_once_in_order() {
    let conn = Connection::open_in_memory().unwrap();
    run_migrations(&conn).unwrap();
    insert_game(&conn);

    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, 39).unwrap();

    assert_eq!(user_version(&conn), 39);
    assert!(has_game_column(&conn, "step_39"));
    assert!(!has_game_column(&conn, "step_40"));

    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, 40).unwrap();
    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, 40).unwrap();

    assert_eq!(user_version(&conn), 40);
    assert!(has_game_column(&conn, "step_40"));
    assert_eq!(count_games(&conn), 1, "a step keeps the stored rows");
}

#[test]
fn test_a_fresh_database_gets_the_base_schema_and_then_the_later_steps() {
    let conn = Connection::open_in_memory().unwrap();

    migrate_up_to(&conn, STEPS_AFTER_THE_BASE, 40).unwrap();

    assert_eq!(user_version(&conn), 40);
    assert!(has_game_column(&conn, "step_39") && has_game_column(&conn, "step_40"));
}
