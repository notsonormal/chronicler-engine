use rusqlite::Connection;

use super::built_in_default_seeds::SYSTEM_DEFAULT_SEEDS;
use super::built_in_default_seeds::test_support::{
    StoredPreset, insert_preset, parse_seed_for_test, stored_preset,
};
use super::plumbing::{LATEST_VERSION, MIGRATION_STEPS, migrate_up_to, run_migrations};

const VERSION_BEFORE_SYSTEM_PRESET_REFRESH: i32 = 41;

fn user_version(conn: &Connection) -> i32 {
    conn.query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap()
}

fn migrated_from_version_41(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, VERSION_BEFORE_SYSTEM_PRESET_REFRESH).unwrap();
    assert_eq!(user_version(conn), VERSION_BEFORE_SYSTEM_PRESET_REFRESH);
}

#[test]
fn test_migration_42_refreshes_built_in_system_defaults_and_keeps_custom_parameters() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_41(&conn);

    insert_preset(&conn, "system_default", "Old Default", "system", true);
    insert_preset(&conn, "system_if_default", "Old IF", "system", true);
    let custom_parameters = r#"{"temperature":0.7}"#;
    conn.execute(
        "UPDATE prompt_presets SET parameters = ?1, option_count = 4
         WHERE id IN ('system_default', 'system_if_default')",
        [custom_parameters],
    )
    .unwrap();

    run_migrations(&conn).unwrap();
    assert_eq!(user_version(&conn), LATEST_VERSION);

    for (name, json) in SYSTEM_DEFAULT_SEEDS {
        let seed = parse_seed_for_test(name, json);
        let mut expected = StoredPreset::of_seed(&seed);
        expected.parameters = custom_parameters.to_string();
        expected.option_count = Some(4);
        assert_eq!(
            stored_preset(&conn, &seed.id),
            Some(expected),
            "{} refreshes every text field and allowed_modes while keeping player samplers",
            seed.id
        );
    }
}

#[test]
fn test_migration_42_leaves_non_default_system_preset_and_impersonate_defaults_alone() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_41(&conn);

    insert_preset(
        &conn,
        "system_default",
        "Player Customized Default",
        "system",
        false,
    );
    insert_preset(
        &conn,
        "impersonate_default",
        "Stored Novel Impersonate",
        "impersonate",
        true,
    );
    insert_preset(
        &conn,
        "impersonate_if_default",
        "Stored IF Impersonate",
        "impersonate",
        true,
    );

    let system_before = stored_preset(&conn, "system_default").unwrap();
    let imp_novel_before = stored_preset(&conn, "impersonate_default").unwrap();
    let imp_if_before = stored_preset(&conn, "impersonate_if_default").unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(
        stored_preset(&conn, "system_default").unwrap(),
        system_before,
        "a system_default row with is_default = 0 stays untouched"
    );
    assert_eq!(
        stored_preset(&conn, "impersonate_default").unwrap(),
        imp_novel_before,
        "impersonate_default stays untouched"
    );
    assert_eq!(
        stored_preset(&conn, "impersonate_if_default").unwrap(),
        imp_if_before,
        "impersonate_if_default stays untouched"
    );
}
