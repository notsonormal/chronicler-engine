use rusqlite::{Connection, OptionalExtension};

use super::interactive_fiction_impersonate_migration::{
    IF_IMPERSONATE_SEED, REWRITTEN_DEFAULT_SEEDS, parse_seed,
};
use super::plumbing::{BASE_VERSION, MIGRATION_STEPS, migrate_up_to, run_migrations};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;

const VERSION_BEFORE_THE_PRESET_REWRITE: i32 = 40;

fn user_version(conn: &Connection) -> i32 {
    conn.query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap()
}

fn migrated_from_version_40(conn: &Connection) {
    migrate_up_to(conn, MIGRATION_STEPS, VERSION_BEFORE_THE_PRESET_REWRITE).unwrap();
    assert_eq!(user_version(conn), VERSION_BEFORE_THE_PRESET_REWRITE);
}

#[derive(Debug, PartialEq, Eq)]
struct StoredPreset {
    name: String,
    preset_type: String,
    role: Option<String>,
    instructions: Option<String>,
    writing_style: Option<String>,
    output_format: Option<String>,
    is_default: bool,
    allowed_modes: Vec<NarratorMode>,
    parameters: String,
    option_count: Option<i64>,
}

impl StoredPreset {
    /// The row that `insert_if_impersonate_default` writes from a seed.
    fn of_seed(seed: &PromptPreset) -> Self {
        Self {
            name: seed.name.clone(),
            preset_type: seed.preset_type.as_str().to_string(),
            role: seed.role.clone(),
            instructions: seed.instructions.clone(),
            writing_style: seed.writing_style.clone(),
            output_format: seed.output_format.clone(),
            is_default: true,
            allowed_modes: seed.allowed_modes.clone(),
            parameters: serde_json::to_string(&seed.parameters).unwrap(),
            option_count: seed.option_count.map(i64::from),
        }
    }
}

fn insert_preset(conn: &Connection, id: &str, name: &str, preset_type: &str, is_default: bool) {
    conn.execute(
        "INSERT INTO prompt_presets
             (id, name, preset_type, role, instructions, writing_style, output_format, is_default,
              created_at, updated_at, allowed_modes)
         VALUES (?1, ?2, ?3, ?4, 'Old instructions', 'Old style', 'Old format', ?5,
                 '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', '[\"novel\",\"interactive_fiction\"]')",
        rusqlite::params![
            id,
            name,
            preset_type,
            format!("Old {preset_type} role"),
            if is_default { 1 } else { 0 },
        ],
    )
    .unwrap();
}

fn stored_preset(conn: &Connection, id: &str) -> Option<StoredPreset> {
    conn.query_row(
        "SELECT name, preset_type, role, instructions, writing_style, output_format, is_default,
                allowed_modes, parameters, option_count
         FROM prompt_presets WHERE id = ?1",
        [id],
        |row| {
            let allowed_modes: String = row.get(7)?;
            let parameters: String = row.get(8)?;
            Ok(StoredPreset {
                name: row.get(0)?,
                preset_type: row.get(1)?,
                role: row.get(2)?,
                instructions: row.get(3)?,
                writing_style: row.get(4)?,
                output_format: row.get(5)?,
                is_default: row.get::<_, i64>(6)? != 0,
                allowed_modes: serde_json::from_str(&allowed_modes).unwrap(),
                parameters,
                option_count: row.get(9)?,
            })
        },
    )
    .optional()
    .unwrap()
}

fn names_of_type(conn: &Connection, preset_type: &str) -> Vec<String> {
    let mut stmt = conn
        .prepare("SELECT name FROM prompt_presets WHERE preset_type = ?1 ORDER BY id")
        .unwrap();
    let rows = stmt
        .query_map([preset_type], |row| row.get::<_, String>(0))
        .unwrap();
    rows.collect::<Result<Vec<_>, _>>().unwrap()
}

fn preset_count(conn: &Connection) -> i64 {
    conn.query_row("SELECT COUNT(*) FROM prompt_presets", [], |row| row.get(0))
        .unwrap()
}

fn seed_old_built_in_defaults(conn: &Connection) {
    insert_preset(conn, "system_default", "Old Name", "system", true);
    insert_preset(conn, "system_if_default", "Old Name", "system", true);
    insert_preset(conn, "impersonate_default", "Old Name", "impersonate", true);
}

fn insert_game_with_presets(
    conn: &Connection,
    name: &str,
    narrator_mode: &str,
    impersonate_preset_id: &str,
) {
    conn.execute(
        "INSERT INTO games (world_name, world_key, name, narrator_mode, \
         active_impersonate_prompt_preset_id, created_at, updated_at) \
         VALUES ('w', 'w', ?1, ?2, ?3, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')",
        rusqlite::params![name, narrator_mode, impersonate_preset_id],
    )
    .unwrap();
}

fn game_impersonate_preset(conn: &Connection, name: &str) -> String {
    conn.query_row(
        "SELECT active_impersonate_prompt_preset_id FROM games WHERE name = ?1",
        [name],
        |row| row.get(0),
    )
    .unwrap()
}

fn insert_settings_with_bundles(conn: &Connection, bundles: serde_json::Value) {
    conn.execute(
        "INSERT INTO settings (id, created_at, updated_at, mode_preset_registry) \
         VALUES (1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', ?1)",
        rusqlite::params![bundles.to_string()],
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

fn bundle_impersonate_preset(bundles: &serde_json::Value, mode: &str) -> String {
    bundles
        .as_array()
        .unwrap()
        .iter()
        .find(|bundle| bundle["mode"] == mode)
        .and_then(|bundle| bundle["impersonate_prompt_preset_id"].as_str())
        .unwrap()
        .to_string()
}

#[test]
fn test_migration_41_gives_the_built_in_defaults_the_rewritten_seed_text() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_40(&conn);
    seed_old_built_in_defaults(&conn);

    run_migrations(&conn).unwrap();

    for (name, json) in REWRITTEN_DEFAULT_SEEDS {
        let seed = parse_seed(name, json).unwrap();
        let mut expected = StoredPreset::of_seed(&seed);
        // The update writes the text of the default and leaves the samplers of the stored row as
        // the player set them, so the parameters stay at the schema default.
        expected.parameters = "{}".to_string();
        expected.option_count = None;
        assert_eq!(
            stored_preset(&conn, &seed.id),
            Some(expected),
            "{} keeps the seed text and stays a built-in default",
            seed.id
        );
    }
}

#[test]
fn test_migration_41_leaves_a_row_with_is_default_0_alone() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_40(&conn);
    seed_old_built_in_defaults(&conn);
    conn.execute(
        "UPDATE prompt_presets SET is_default = 0, name = 'Player Name', role = 'Player role', \
         instructions = 'Player instructions' WHERE id = 'impersonate_default'",
        [],
    )
    .unwrap();
    let before = stored_preset(&conn, "impersonate_default").unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(
        stored_preset(&conn, "impersonate_default").unwrap(),
        before,
        "a preset with is_default = 0 keeps its text and its Modes"
    );
}

#[test]
fn test_migration_41_inserts_the_interactive_fiction_impersonate_default() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_40(&conn);
    seed_old_built_in_defaults(&conn);
    assert!(stored_preset(&conn, "impersonate_if_default").is_none());

    run_migrations(&conn).unwrap();

    let seed = parse_seed(IF_IMPERSONATE_SEED.0, IF_IMPERSONATE_SEED.1).unwrap();
    assert_eq!(
        stored_preset(&conn, "impersonate_if_default"),
        Some(StoredPreset::of_seed(&seed)),
        "a seeded database gets the Interactive Fiction Impersonate default from its seed"
    );
}

#[test]
fn test_migration_41_keeps_the_impersonate_names_unique() {
    for taken in ["Interactive Fiction", "interactive fiction"] {
        let conn = Connection::open_in_memory().unwrap();
        migrated_from_version_40(&conn);
        seed_old_built_in_defaults(&conn);
        insert_preset(&conn, "impersonate_house", taken, "impersonate", false);

        run_migrations(&conn).unwrap();

        let names = names_of_type(&conn, "impersonate");
        assert!(
            names.contains(&taken.to_string()),
            "the player's preset keeps its name {taken:?}: {names:?}"
        );
        assert!(
            names.contains(&"Interactive Fiction (default)".to_string()),
            "the new default takes a free name when {taken:?} is taken: {names:?}"
        );
        let mut lowercased = names
            .iter()
            .map(|name| name.to_lowercase())
            .collect::<Vec<_>>();
        lowercased.sort();
        lowercased.dedup();
        assert_eq!(
            lowercased.len(),
            names.len(),
            "no two Impersonate presets share a name: {names:?}"
        );
    }
}

#[test]
fn test_migration_41_moves_the_interactive_fiction_games_to_the_new_default() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_40(&conn);
    seed_old_built_in_defaults(&conn);
    insert_preset(
        &conn,
        "impersonate_house",
        "House Name",
        "impersonate",
        false,
    );
    insert_game_with_presets(
        &conn,
        "if_on_the_old_default",
        "interactive_fiction",
        "impersonate_default",
    );
    insert_game_with_presets(
        &conn,
        "novel_on_the_old_default",
        "novel",
        "impersonate_default",
    );
    insert_game_with_presets(
        &conn,
        "if_on_a_written_preset",
        "interactive_fiction",
        "impersonate_house",
    );

    run_migrations(&conn).unwrap();

    assert_eq!(
        game_impersonate_preset(&conn, "if_on_the_old_default"),
        "impersonate_if_default"
    );
    assert_eq!(
        game_impersonate_preset(&conn, "novel_on_the_old_default"),
        "impersonate_default",
        "a Novel Game keeps the Novel default"
    );
    assert_eq!(
        game_impersonate_preset(&conn, "if_on_a_written_preset"),
        "impersonate_house",
        "a Game on a preset of the player keeps it"
    );
}

#[test]
fn test_migration_41_moves_the_interactive_fiction_bundle_of_the_settings() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_40(&conn);
    seed_old_built_in_defaults(&conn);
    insert_settings_with_bundles(
        &conn,
        serde_json::json!([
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
                "impersonate_prompt_preset_id": "impersonate_default"
            }
        ]),
    );

    run_migrations(&conn).unwrap();

    let bundles = stored_bundles(&conn);
    assert_eq!(
        bundle_impersonate_preset(&bundles, "interactive_fiction"),
        "impersonate_if_default"
    );
    assert_eq!(
        bundle_impersonate_preset(&bundles, "novel"),
        "impersonate_default",
        "the Novel bundle keeps the Novel default"
    );
    assert_eq!(bundles[1]["system_prompt_preset_id"], "system_if_default");
}

#[test]
fn test_migration_41_keeps_written_interactive_fiction_bundles() {
    let conn = Connection::open_in_memory().unwrap();
    migrated_from_version_40(&conn);
    seed_old_built_in_defaults(&conn);
    insert_settings_with_bundles(
        &conn,
        serde_json::json!([
            {
                "mode": "interactive_fiction",
                "system_prompt_preset_id": "system_if_default",
                "quantifier_prompt_preset_id": "quantifier_default",
                "impersonate_prompt_preset_id": "impersonate_house"
            }
        ]),
    );

    run_migrations(&conn).unwrap();

    assert_eq!(
        bundle_impersonate_preset(&stored_bundles(&conn), "interactive_fiction"),
        "impersonate_house"
    );
}

#[test]
fn test_a_fresh_database_migrated_to_the_latest_version_holds_no_presets() {
    let conn = Connection::open_in_memory().unwrap();

    run_migrations(&conn).unwrap();

    assert_eq!(
        user_version(&conn),
        BASE_VERSION + MIGRATION_STEPS.len() as i32
    );
    assert_eq!(
        preset_count(&conn),
        0,
        "ensure_presets seeds the presets of a database that had none"
    );
}
