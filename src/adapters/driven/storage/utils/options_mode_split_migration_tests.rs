use rusqlite::Connection;

use super::built_in_default_seeds::test_support::{
    StoredPreset, insert_preset, parse_seed_for_test, stored_preset,
};
use super::built_in_default_seeds::{IF_OPTIONS_SEED, OPTIONS_NOVEL_SEED};
use super::plumbing::{LATEST_VERSION, MIGRATION_STEPS, migrate_up_to, run_migrations};

const VERSION_BEFORE_THE_OPTIONS_SPLIT: i32 = 42;

fn user_version(conn: &Connection) -> i32 {
    conn.query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap()
}

fn migrated_from_version_42(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, VERSION_BEFORE_THE_OPTIONS_SPLIT).unwrap();
    assert_eq!(user_version(conn), VERSION_BEFORE_THE_OPTIONS_SPLIT);
}

fn seed_old_built_in_defaults(conn: &Connection) {
    insert_preset(conn, "options_default", "Old Name", "options", true);
    conn.execute(
        "UPDATE prompt_presets
         SET parameters = '{\"temperature\":0.3}', option_count = 5
         WHERE id = 'options_default'",
        [],
    )
    .unwrap();
}

fn insert_game_with_options_preset(
    conn: &Connection,
    name: &str,
    narrator_mode: &str,
    options_preset_id: &str,
) {
    conn.execute(
        "INSERT INTO games (world_name, world_key, name, narrator_mode, \
         active_options_prompt_preset_id, created_at, updated_at) \
         VALUES ('w', 'w', ?1, ?2, ?3, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
        rusqlite::params![name, narrator_mode, options_preset_id],
    )
    .unwrap();
}

fn game_options_preset(conn: &Connection, name: &str) -> String {
    conn.query_row(
        "SELECT active_options_prompt_preset_id FROM games WHERE name = ?1",
        [name],
        |row| row.get(0),
    )
    .unwrap()
}

fn insert_settings(conn: &Connection, old_options_preset_id: &str) {
    let bundles = serde_json::json!([
        {
            "mode": "novel",
            "system_prompt_preset_id": "system_default",
            "quantifier_prompt_preset_id": "quantifier_default",
            "impersonate_prompt_preset_id": "impersonate_default"
        },
        {
            "mode": "interactive_fiction",
            "system_prompt_preset_id": "system_if_default",
            "quantifier_prompt_preset_id": "quantifier_default",
            "impersonate_prompt_preset_id": "impersonate_if_default"
        }
    ]);
    conn.execute(
        "INSERT INTO settings
             (id, created_at, updated_at, mode_preset_registry, active_options_prompt_preset_id)
         VALUES (1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', ?1, ?2)",
        rusqlite::params![bundles.to_string(), old_options_preset_id],
    )
    .unwrap();
}

fn stored_bundles(conn: &Connection) -> serde_json::Value {
    let stored: String = conn
        .query_row(
            "SELECT mode_preset_registry FROM settings WHERE id = 1",
            [],
            |row| row.get(0),
        )
        .unwrap();
    serde_json::from_str(&stored).unwrap()
}

fn bundle_options_preset(bundles: &serde_json::Value, mode: &str) -> String {
    bundles
        .as_array()
        .unwrap()
        .iter()
        .find(|bundle| bundle["mode"] == mode)
        .and_then(|bundle| bundle["options_prompt_preset_id"].as_str())
        .unwrap()
        .to_string()
}

fn settings_has_column(conn: &Connection, column: &str) -> bool {
    conn.query_row(
        "SELECT COUNT(*) FROM pragma_table_info('settings') WHERE name = ?1",
        [column],
        |row| row.get::<_, i64>(0),
    )
    .unwrap()
        > 0
}

#[test]
fn test_migration_43_gives_the_options_default_the_new_seed_text_and_keeps_its_tuning() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&conn);
    seed_old_built_in_defaults(&conn);

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    let seed = parse_seed_for_test(OPTIONS_NOVEL_SEED.0, OPTIONS_NOVEL_SEED.1);
    let mut expected = StoredPreset::of_seed(&seed);
    expected.parameters = "{\"temperature\":0.3}".to_string();
    expected.option_count = Some(5);
    assert_eq!(
        stored_preset(&conn, "options_default"),
        Some(expected),
        "the text and Modes follow the seed, the parameters and option count stay as stored"
    );
}

#[test]
fn test_migration_43_leaves_a_row_with_is_default_0_alone() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&conn);
    seed_old_built_in_defaults(&conn);
    conn.execute(
        "UPDATE prompt_presets SET is_default = 0, name = 'Player Name', role = 'Player role', \
         instructions = 'Player instructions' WHERE id = 'options_default'",
        [],
    )
    .unwrap();
    let before = stored_preset(&conn, "options_default").unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(
        stored_preset(&conn, "options_default").unwrap(),
        before,
        "a preset with is_default = 0 keeps its text and its Modes"
    );
}

#[test]
fn test_migration_43_inserts_the_interactive_fiction_options_default_only_beside_defaults() {
    let seeded = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&seeded);
    seed_old_built_in_defaults(&seeded);
    assert!(stored_preset(&seeded, "options_if_default").is_none());

    run_migrations(&seeded).unwrap();

    let seed = parse_seed_for_test(IF_OPTIONS_SEED.0, IF_OPTIONS_SEED.1);
    assert_eq!(
        stored_preset(&seeded, "options_if_default"),
        Some(StoredPreset::of_seed(&seed)),
        "a seeded database gets the Interactive Fiction Options default from its seed"
    );

    let unseeded = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&unseeded);

    run_migrations(&unseeded).unwrap();

    assert!(
        stored_preset(&unseeded, "options_if_default").is_none(),
        "an unseeded database stays empty for ensure_presets"
    );
}

#[test]
fn test_migration_43_keeps_the_options_names_unique() {
    for taken in ["Interactive Fiction", "interactive fiction"] {
        let conn = Connection::open_in_memory().unwrap();
        migrated_from_version_42(&conn);
        seed_old_built_in_defaults(&conn);
        insert_preset(&conn, "options_house", taken, "options", false);

        run_migrations(&conn).unwrap();

        let name_of_the_default = stored_preset(&conn, "options_if_default").unwrap().name;
        assert_eq!(
            name_of_the_default, "Interactive Fiction (default)",
            "the new default takes a free name when {taken:?} is taken"
        );
        assert_eq!(stored_preset(&conn, "options_house").unwrap().name, taken);
    }
}

#[test]
fn test_migration_43_moves_the_options_default_into_both_bundles() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&conn);
    seed_old_built_in_defaults(&conn);
    insert_settings(&conn, "options_default");

    run_migrations(&conn).unwrap();

    let bundles = stored_bundles(&conn);
    assert_eq!(bundle_options_preset(&bundles, "novel"), "options_default");
    assert_eq!(
        bundle_options_preset(&bundles, "interactive_fiction"),
        "options_if_default"
    );
    assert_eq!(bundles[1]["system_prompt_preset_id"], "system_if_default");
}

#[test]
fn test_migration_43_gives_both_bundles_the_options_preset_the_player_chose() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&conn);
    seed_old_built_in_defaults(&conn);
    insert_settings(&conn, "options_house");

    run_migrations(&conn).unwrap();

    let bundles = stored_bundles(&conn);
    assert_eq!(bundle_options_preset(&bundles, "novel"), "options_house");
    assert_eq!(
        bundle_options_preset(&bundles, "interactive_fiction"),
        "options_house"
    );
}

#[test]
fn test_migration_43_moves_the_interactive_fiction_games_on_the_old_default() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&conn);
    seed_old_built_in_defaults(&conn);
    insert_preset(&conn, "options_house", "House Name", "options", false);
    insert_game_with_options_preset(
        &conn,
        "if_on_the_old_default",
        "interactive_fiction",
        "options_default",
    );
    insert_game_with_options_preset(
        &conn,
        "novel_on_the_old_default",
        "novel",
        "options_default",
    );
    insert_game_with_options_preset(
        &conn,
        "if_on_a_written_preset",
        "interactive_fiction",
        "options_house",
    );

    // Step 49 discards Games, so check step 43's Game migration before step 49 runs.
    migrate_up_to(&conn, MIGRATION_STEPS, VERSION_BEFORE_THE_OPTIONS_SPLIT + 1).unwrap();

    assert_eq!(
        game_options_preset(&conn, "if_on_the_old_default"),
        "options_if_default"
    );
    assert_eq!(
        game_options_preset(&conn, "novel_on_the_old_default"),
        "options_default",
        "a Novel Game keeps the Novel default"
    );
    assert_eq!(
        game_options_preset(&conn, "if_on_a_written_preset"),
        "options_house",
        "a Game on a preset of the player keeps it"
    );
}

#[test]
fn test_migration_43_drops_the_settings_level_options_default() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_42(&conn);
    insert_settings(&conn, "options_default");
    assert!(settings_has_column(
        &conn,
        "active_options_prompt_preset_id"
    ));

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    assert!(!settings_has_column(
        &conn,
        "active_options_prompt_preset_id"
    ));
}
