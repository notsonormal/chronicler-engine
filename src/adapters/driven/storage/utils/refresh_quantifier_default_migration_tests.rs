use rusqlite::Connection;

use super::built_in_default_seeds::QUANTIFIER_SEED;
use super::built_in_default_seeds::test_support::{
    StoredPreset, insert_preset, parse_seed_for_test, stored_preset,
};
use super::plumbing::{LATEST_VERSION, MIGRATION_STEPS, migrate_up_to, run_migrations};

const VERSION_BEFORE_THE_QUANTIFIER_REFRESH: i32 = 43;

fn user_version(conn: &Connection) -> i32 {
    conn.query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap()
}

fn migrated_from_version_43(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, VERSION_BEFORE_THE_QUANTIFIER_REFRESH).unwrap();
    assert_eq!(user_version(conn), VERSION_BEFORE_THE_QUANTIFIER_REFRESH);
}

#[test]
fn test_migration_45_refreshes_the_built_in_quantifier_default_and_keeps_custom_parameters() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_43(&conn);
    insert_preset(&conn, "quantifier_default", "Old Name", "quantifier", true);
    let custom_parameters = r#"{"temperature":0.2}"#;
    conn.execute(
        "UPDATE prompt_presets SET parameters = ?1 WHERE id = 'quantifier_default'",
        [custom_parameters],
    )
    .unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(user_version(&conn), LATEST_VERSION);
    let (name, json) = QUANTIFIER_SEED;
    let seed = parse_seed_for_test(name, json);
    let mut expected = StoredPreset::of_seed(&seed);
    expected.parameters = custom_parameters.to_string();
    assert_eq!(
        stored_preset(&conn, "quantifier_default"),
        Some(expected),
        "the text fields and allowed_modes follow the shipped seed, the sampler stays the player's"
    );
}

#[test]
fn test_migration_45_leaves_a_quantifier_preset_the_player_changed_alone() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_43(&conn);
    insert_preset(
        &conn,
        "quantifier_default",
        "My Quantifier",
        "quantifier",
        false,
    );
    insert_preset(&conn, "quantifier_mine", "Mine", "quantifier", false);
    let default_before = stored_preset(&conn, "quantifier_default").unwrap();
    let mine_before = stored_preset(&conn, "quantifier_mine").unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(
        stored_preset(&conn, "quantifier_default").unwrap(),
        default_before
    );
    assert_eq!(
        stored_preset(&conn, "quantifier_mine").unwrap(),
        mine_before
    );
}

#[test]
fn test_migration_45_does_not_seed_a_database_without_the_quantifier_default() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_43(&conn);

    run_migrations(&conn).unwrap();

    assert_eq!(
        stored_preset(&conn, "quantifier_default"),
        None,
        "an unseeded database is seeded from the data folder at start, not by a migration"
    );
}
