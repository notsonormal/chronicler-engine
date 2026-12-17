use crate::adapters::driven::storage::db::DbPool;
use crate::adapters::driven::storage::{DeletedSeedKey, Storage};
use crate::bootstrap::load::seed_game_data;
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::settings::NarratorMode;

#[test]
fn test_seed_game_data_scans_personas_dir() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let personas_dir = temp_data.path().join("personas");
    std::fs::create_dir_all(&personas_dir).unwrap();
    std::fs::write(
        personas_dir.join("foo.json"),
        r#"{
            "name": "Foo",
            "description": "A test persona",
            "personality": "Adventurous",
            "scenario": "Wandering",
            "example_dialogue": "Hi",
            "inventory": []
        }"#,
    )
    .unwrap();

    let result = seed_game_data(&storage, temp_data.path());
    assert!(result.is_ok(), "seeding should succeed without worlds/");
    assert!(
        storage.get_persona("foo").unwrap().is_some(),
        "Persona should be seeded from data/personas/foo.json"
    );
}

fn settings_with_novel_options_preset(id: &str) -> crate::domain::model::settings::AppSettings {
    let mut settings = crate::domain::model::settings::AppSettings::default();
    settings.set_mode_default(PresetType::Options, NarratorMode::Novel, id.into());
    settings
}

#[test]
fn test_seed_settings_writes_the_file_into_an_empty_row() {
    use crate::bootstrap::load::seed_settings;

    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let settings = settings_with_novel_options_preset("seeded from file");
    std::fs::write(
        temp_data.path().join("settings.json"),
        serde_json::to_string(&settings).unwrap(),
    )
    .unwrap();

    seed_settings(&storage, temp_data.path()).expect("seed should succeed");

    let loaded = storage.get_settings().expect("get settings");
    assert_eq!(
        loaded.mode_default_preset_id(PresetType::Options, NarratorMode::Novel),
        "seeded from file"
    );
}

#[test]
fn test_seed_settings_dangling_narration_id_fails() {
    use crate::bootstrap::load::seed_settings;
    use crate::domain::model::settings::AppSettings;

    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let settings = AppSettings {
        narration_connection_id: "not-a-connection".into(),
        ..AppSettings::default()
    };
    std::fs::write(
        temp_data.path().join("settings.json"),
        serde_json::to_string(&settings).unwrap(),
    )
    .unwrap();

    let err = seed_settings(&storage, temp_data.path())
        .expect_err("a dangling reference must be rejected before the write");
    assert!(
        err.to_string().contains("not-a-connection"),
        "error should name the missing id, got: {err}"
    );
}

#[test]
fn test_seed_settings_does_not_overwrite_an_edited_row() {
    use crate::bootstrap::load::seed_settings;

    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();

    let edited = settings_with_novel_options_preset("edited in the dashboard");
    storage
        .save_settings(&edited)
        .expect("save edited settings");

    let from_file = settings_with_novel_options_preset("from data/settings.json");
    std::fs::write(
        temp_data.path().join("settings.json"),
        serde_json::to_string(&from_file).unwrap(),
    )
    .unwrap();

    seed_settings(&storage, temp_data.path()).expect("seed should succeed");

    let loaded = storage.get_settings().expect("get settings");
    assert_eq!(
        loaded.mode_default_preset_id(PresetType::Options, NarratorMode::Novel),
        "edited in the dashboard",
        "the seed must not clobber an edited row"
    );
}

#[test]
fn test_shipped_settings_file_seeds_the_settings_row() {
    use crate::bootstrap::load::seed_settings;

    let data_dir = std::path::Path::new(env!("CARGO_MANIFEST_DIR")).join("data");
    let storage = crate::test_support::sqlite_storage().expect("sqlite storage");

    seed_settings(&storage, &data_dir).expect("seeding the shipped file must succeed");

    let stored = storage.get_settings().expect("get settings");
    assert_eq!(
        stored.narration_connection_id, "opencode-go-deepseek-v4.1-flash",
        "a fresh database must serve the narrator the shipped file names"
    );
    assert_eq!(
        stored.quantifier_connection_id, "opencode-go-deepseek-v4.1-flash",
        "a fresh database must serve the quantifier the shipped file names"
    );
    stored
        .connection_for(PresetType::System)
        .expect("the seeded narrator connection id must resolve");
    stored
        .connection_for(PresetType::Quantifier)
        .expect("the seeded quantifier connection id must resolve");
    assert!(
        stored.agents.iter().any(|a| a.name == "options"),
        "the shipped settings must register the options agent, or the feature is silently off"
    );
}

#[test]
fn test_seed_settings_dangling_optional_slot_fails() {
    use crate::bootstrap::load::seed_settings;
    use crate::domain::model::settings::AppSettings;

    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let settings = AppSettings {
        options_connection_id: Some("not-a-connection".into()),
        ..AppSettings::default()
    };
    std::fs::write(
        temp_data.path().join("settings.json"),
        serde_json::to_string(&settings).unwrap(),
    )
    .unwrap();

    let err = seed_settings(&storage, temp_data.path())
        .expect_err("a dangling optional slot must be rejected before the write");
    assert!(
        err.to_string().contains("not-a-connection"),
        "error should name the missing id, got: {err}"
    );
}

fn write_world_files(data_dir: &std::path::Path, key: &str, name: &str) -> std::path::PathBuf {
    let world_dir = data_dir.join("worlds").join(key);
    std::fs::create_dir_all(&world_dir).unwrap();
    std::fs::write(
        world_dir.join("world.json"),
        format!(
            r#"{{
                "id": "{key}",
                "name": "{name}",
                "description": "A world with a cast",
                "global_rules": [],
                "map_file": "map.json"
            }}"#
        ),
    )
    .unwrap();
    std::fs::write(
        world_dir.join("map.json"),
        r#"{"overworld": {"id": "m", "name": "M", "regions": [
            {"id": "r", "name": "R", "rooms": [
                {"id": "start", "name": "Start", "description": "d", "exits": {}}
            ]}
        ]}}"#,
    )
    .unwrap();
    let characters_dir = data_dir.join("characters").join(key);
    std::fs::create_dir_all(&characters_dir).unwrap();
    characters_dir
}

fn write_world_with_characters(data_dir: &std::path::Path) -> std::path::PathBuf {
    write_world_files(data_dir, "cast_world", "Cast World")
}

fn write_character(characters_dir: &std::path::Path, id: &str) {
    std::fs::write(
        characters_dir.join(format!("{id}.json")),
        format!(
            r#"{{"id": "{id}", "name": "{id}", "description": "d", "personality": "p",
                "scenario": "s", "example_dialogue": "e"}}"#
        ),
    )
    .unwrap();
}

fn cast_of(storage: &Storage) -> Vec<String> {
    let world = storage
        .get_world("cast_world")
        .unwrap()
        .expect("seeded World");
    let mut ids: Vec<String> = storage
        .list_characters(world.world_id)
        .unwrap()
        .into_iter()
        .map(|character| character.id)
        .collect();
    ids.sort();
    ids
}

#[test]
fn test_seed_game_data_seeds_a_new_character_file_once_on_a_later_boot() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let characters_dir = write_world_with_characters(temp_data.path());
    write_character(&characters_dir, "ada");
    seed_game_data(&storage, temp_data.path()).expect("first seeding should succeed");

    write_character(&characters_dir, "bram");
    seed_game_data(&storage, temp_data.path()).expect("second seeding should succeed");
    seed_game_data(&storage, temp_data.path()).expect("third seeding should succeed");

    assert_eq!(
        cast_of(&storage),
        vec!["ada".to_string(), "bram".to_string()],
        "the later file is seeded, and no boot adds a Character twice"
    );
}

fn write_persona(personas_dir: &std::path::Path, key: &str, body: &str) {
    std::fs::create_dir_all(personas_dir).unwrap();
    std::fs::write(personas_dir.join(format!("{key}.json")), body).unwrap();
}

const GOOD_PERSONA: &str = r#"{"name": "Good", "description": "d", "personality": "p",
    "scenario": "s", "example_dialogue": "e", "inventory": []}"#;

#[test]
fn test_seed_game_data_skips_a_malformed_persona_file_and_seeds_the_others() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let personas_dir = temp_data.path().join("personas");
    write_persona(&personas_dir, "broken", r#"{"name": "#);
    write_persona(&personas_dir, "good", GOOD_PERSONA);

    seed_game_data(&storage, temp_data.path()).expect("a malformed file should not fail seeding");

    assert!(storage.get_persona("broken").unwrap().is_none());
    assert!(storage.get_persona("good").unwrap().is_some());
}

#[test]
fn test_seed_game_data_skips_a_world_with_a_malformed_map_and_seeds_the_personas() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());
    std::fs::write(
        temp_data
            .path()
            .join("worlds")
            .join("cast_world")
            .join("map.json"),
        r#"{"overworld": "#,
    )
    .unwrap();
    write_persona(&temp_data.path().join("personas"), "good", GOOD_PERSONA);

    seed_game_data(&storage, temp_data.path()).expect("a malformed map should not fail seeding");

    assert!(storage.get_world("cast_world").unwrap().is_none());
    assert!(storage.get_persona("good").unwrap().is_some());
}

#[test]
fn test_seed_game_data_seeds_world_personas_and_free_personas() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());
    write_persona(
        &temp_data.path().join("personas").join("cast_world"),
        "native",
        GOOD_PERSONA,
    );
    write_persona(&temp_data.path().join("personas"), "wanderer", GOOD_PERSONA);

    seed_game_data(&storage, temp_data.path()).expect("seeding should succeed");

    let native = storage.get_persona("native").unwrap().unwrap();
    assert_eq!(native.world_key.as_deref(), Some("cast_world"));
    let wanderer = storage.get_persona("wanderer").unwrap().unwrap();
    assert_eq!(wanderer.world_key, None);
}

#[test]
fn test_seed_game_data_seeds_world_personas_when_world_has_no_characters_dir() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());
    std::fs::remove_dir_all(temp_data.path().join("characters")).unwrap();
    write_persona(
        &temp_data.path().join("personas").join("cast_world"),
        "solo",
        GOOD_PERSONA,
    );

    seed_game_data(&storage, temp_data.path()).expect("seeding should succeed");

    let solo = storage.get_persona("solo").unwrap().unwrap();
    assert_eq!(solo.world_key.as_deref(), Some("cast_world"));
}

#[test]
fn test_seed_game_data_warns_for_unknown_persona_folder_and_skips_it() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());
    write_persona(
        &temp_data.path().join("personas").join("typo_world"),
        "ghost",
        GOOD_PERSONA,
    );

    let logs = crate::test_support::capture_warn_logs(|| {
        seed_game_data(&storage, temp_data.path()).expect("unknown folder should warn, not fail");
    });

    assert!(storage.get_persona("ghost").unwrap().is_none());
    assert!(
        logs.contains("typo_world"),
        "warning should name the unknown folder: {logs}"
    );
}

#[test]
fn test_seed_game_data_skips_duplicate_persona_key_and_logs_skipped_file() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());
    write_persona(
        &temp_data.path().join("personas").join("cast_world"),
        "hero",
        GOOD_PERSONA,
    );
    write_persona(&temp_data.path().join("personas"), "hero", GOOD_PERSONA);

    let logs = crate::test_support::capture_warn_logs(|| {
        seed_game_data(&storage, temp_data.path()).expect("duplicate key should skip cleanly");
    });

    let seeded = storage.get_persona("hero").unwrap().unwrap();
    assert_eq!(seeded.world_key.as_deref(), Some("cast_world"));
    let expected_skipped = temp_data
        .path()
        .join("personas")
        .join("hero.json")
        .display()
        .to_string();
    assert!(
        logs.contains(&expected_skipped),
        "warning should name the skipped file {expected_skipped}: {logs}"
    );
}

#[test]
fn test_shipped_data_and_test_data_seed_world_personas_and_free_personas() {
    let root = std::path::Path::new(env!("CARGO_MANIFEST_DIR"));
    let storage = Storage::new_in_memory();
    seed_game_data(&storage, &root.join("data")).expect("seed shipped data");
    seed_game_data(&storage, &root.join("tests/data")).expect("seed test data");

    assert_eq!(
        storage
            .get_persona("julian")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("redmist_estate")
    );
    assert_eq!(
        storage
            .get_persona("leon_blackwood")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("death_flag")
    );
    assert_eq!(
        storage
            .get_persona("lenore_blackwood")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("death_flag")
    );
    assert_eq!(
        storage
            .get_persona("test_resident")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("test")
    );
    assert_eq!(
        storage
            .get_persona("test_player")
            .unwrap()
            .unwrap()
            .world_key,
        None
    );
}

#[test]
fn test_seed_game_data_skips_a_deleted_world_and_its_cast_while_a_new_world_arrives() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let cast_chars = write_world_files(temp_data.path(), "cast_world", "Cast World");
    write_character(&cast_chars, "ada");
    write_persona(
        &temp_data.path().join("personas").join("cast_world"),
        "native",
        GOOD_PERSONA,
    );

    seed_game_data(&storage, temp_data.path()).expect("initial seed");
    assert!(storage.get_world("cast_world").unwrap().is_some());
    assert!(storage.get_persona("native").unwrap().is_some());

    storage.delete_world("cast_world").unwrap();

    let fresh_chars = write_world_files(temp_data.path(), "fresh_world", "Fresh World");
    write_character(&fresh_chars, "bram");
    write_persona(
        &temp_data.path().join("personas").join("fresh_world"),
        "fresh_native",
        GOOD_PERSONA,
    );

    let logs = crate::test_support::capture_warn_logs(|| {
        seed_game_data(&storage, temp_data.path()).expect("reboot seed");
    });

    assert!(storage.get_world("cast_world").unwrap().is_none());
    assert!(storage.get_persona("native").unwrap().is_none());
    assert!(
        !logs.contains("cast_world"),
        "deleted World's persona folder must not emit an unknown-folder warning: {logs}"
    );
    let fresh = storage.get_world("fresh_world").unwrap().unwrap();
    assert_eq!(
        storage
            .list_characters(fresh.world_id)
            .unwrap()
            .into_iter()
            .map(|c| c.id)
            .collect::<Vec<_>>(),
        vec!["bram".to_string()]
    );
    assert_eq!(
        storage
            .get_persona("fresh_native")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("fresh_world")
    );
}

#[test]
fn test_seed_game_data_skips_a_deleted_character_while_a_sibling_character_arrives() {
    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool.clone());
    let temp_data = tempfile::TempDir::new().unwrap();
    let characters_dir = write_world_with_characters(temp_data.path());
    write_character(&characters_dir, "ada");

    seed_game_data(&storage, temp_data.path()).expect("initial seed");
    assert_eq!(cast_of(&storage), vec!["ada".to_string()]);

    pool.conn()
        .execute("DELETE FROM characters WHERE key = 'ada'", [])
        .unwrap();
    storage
        .record_deleted_seed(DeletedSeedKey::Character {
            world_key: "cast_world",
            character_key: "ada",
        })
        .unwrap();

    write_character(&characters_dir, "bram");
    seed_game_data(&storage, temp_data.path()).expect("reboot seed");

    assert_eq!(
        cast_of(&storage),
        vec!["bram".to_string()],
        "deleted Character stays deleted while a new sibling Character arrives"
    );
}

#[test]
fn test_seed_game_data_skips_deleted_free_and_world_personas_while_new_personas_arrive() {
    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool.clone());
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());
    let world_personas_dir = temp_data.path().join("personas").join("cast_world");
    let free_personas_dir = temp_data.path().join("personas");
    write_persona(&world_personas_dir, "native", GOOD_PERSONA);
    write_persona(&free_personas_dir, "wanderer", GOOD_PERSONA);

    seed_game_data(&storage, temp_data.path()).expect("initial seed");
    assert!(storage.get_persona("native").unwrap().is_some());
    assert!(storage.get_persona("wanderer").unwrap().is_some());

    pool.conn()
        .execute(
            "DELETE FROM personas WHERE key IN ('native', 'wanderer')",
            [],
        )
        .unwrap();
    storage
        .record_deleted_seed(DeletedSeedKey::Persona("native"))
        .unwrap();
    storage
        .record_deleted_seed(DeletedSeedKey::Persona("wanderer"))
        .unwrap();

    write_persona(&world_personas_dir, "companion", GOOD_PERSONA);
    write_persona(&free_personas_dir, "newcomer", GOOD_PERSONA);
    seed_game_data(&storage, temp_data.path()).expect("reboot seed");

    assert!(storage.get_persona("native").unwrap().is_none());
    assert!(storage.get_persona("wanderer").unwrap().is_none());
    assert_eq!(
        storage
            .get_persona("companion")
            .unwrap()
            .unwrap()
            .world_key
            .as_deref(),
        Some("cast_world")
    );
    assert_eq!(
        storage.get_persona("newcomer").unwrap().unwrap().world_key,
        None
    );
}

#[test]
fn test_seed_game_data_does_not_reseed_cast_into_recreated_world_key() {
    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    let cast_chars = write_world_with_characters(temp_data.path());
    write_character(&cast_chars, "ada");
    write_persona(
        &temp_data.path().join("personas").join("cast_world"),
        "native",
        GOOD_PERSONA,
    );

    seed_game_data(&storage, temp_data.path()).expect("initial seed");
    storage.delete_world("cast_world").unwrap();

    let recreated = crate::domain::model::world::WorldCard {
        key: "cast_world".to_string(),
        name: "Custom Cast World".to_string(),
        ..Default::default()
    };
    let map = crate::domain::model::map::MapDef {
        overworld: crate::domain::model::map::Overworld {
            id: "custom_m".to_string(),
            name: "Custom M".to_string(),
            regions: vec![],
        },
    };
    let new_world_id = storage.create_world(&recreated, &map).unwrap();

    seed_game_data(&storage, temp_data.path()).expect("reboot seed");

    let stored = storage.get_world("cast_world").unwrap().unwrap();
    assert_eq!(stored.world_card.name, "Custom Cast World");
    assert!(
        storage.list_characters(new_world_id).unwrap().is_empty(),
        "recreating a deleted World's key must not pull back the deleted seed's Characters"
    );
    assert!(
        storage.get_persona("native").unwrap().is_none(),
        "recreating a deleted World's key must not pull back the deleted seed's World Personas"
    );
}

#[test]
fn test_seed_game_data_loads_world_triggers_json() {
    let storage = Storage::new_in_memory();
    let data_dir = std::path::Path::new(env!("CARGO_MANIFEST_DIR")).join("data");

    seed_game_data(&storage, &data_dir).expect("shipped data seeds");

    let redmist = storage.require_world("redmist_estate").unwrap();
    assert_eq!(redmist.world_card.triggers.len(), 1);
    let trigger = &redmist.world_card.triggers[0];
    assert_eq!(trigger.key, "gabriella_introduction");
    assert_eq!(trigger.character_id.as_deref(), Some("gabriella"));
    assert_eq!(trigger.room_id.as_deref(), Some("entrance_hall"));
}

#[test]
fn test_seed_game_data_loads_optional_lorebook_json_and_skips_malformed() {
    use crate::domain::model::lorebook::EntryMode;

    let storage = Storage::new_in_memory();
    let temp_data = tempfile::TempDir::new().unwrap();
    write_world_with_characters(temp_data.path());

    let world_dir = temp_data.path().join("worlds").join("cast_world");
    std::fs::write(
        world_dir.join("lorebook.json"),
        r#"{
            "character_modes": [
                {"character_id": "ada", "mode": "keyed", "keys": ["Ada", "the smith"]}
            ],
            "entries": [
                {
                    "key": "forge_secret",
                    "name": "Forge Secret",
                    "text": "The iron holds a flaw.",
                    "mode": "keyed",
                    "keys": ["iron flaw"]
                }
            ]
        }"#,
    )
    .unwrap();

    seed_game_data(&storage, temp_data.path()).expect("seed succeeds");
    let loaded = storage.require_world("cast_world").unwrap();
    assert_eq!(loaded.world_card.lorebook.character_modes.len(), 1);
    assert_eq!(
        loaded.world_card.lorebook.character_modes[0].mode,
        EntryMode::Keyed
    );
    assert_eq!(loaded.world_card.lorebook.entries.len(), 1);
    assert_eq!(loaded.world_card.lorebook.entries[0].key, "forge_secret");

    let bad_dir = temp_data.path().join("worlds").join("bad_lb");
    std::fs::create_dir_all(&bad_dir).unwrap();
    std::fs::write(
        bad_dir.join("world.json"),
        r#"{"id":"bad_lb","name":"Bad LB","description":"d","global_rules":[]}"#,
    )
    .unwrap();
    std::fs::write(
        bad_dir.join("map.json"),
        r#"{"overworld":{"id":"m","name":"M","regions":[]}}"#,
    )
    .unwrap();
    std::fs::write(bad_dir.join("lorebook.json"), "{ not json").unwrap();

    seed_game_data(&storage, temp_data.path()).expect("malformed lorebook skips cleanly");
    let bad = storage.require_world("bad_lb").unwrap();
    assert!(bad.world_card.lorebook.character_modes.is_empty());
    assert!(bad.world_card.lorebook.entries.is_empty());
}
