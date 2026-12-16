use crate::adapters::driven::storage::Storage;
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

fn write_world_with_characters(data_dir: &std::path::Path) -> std::path::PathBuf {
    let world_dir = data_dir.join("worlds").join("cast_world");
    std::fs::create_dir_all(&world_dir).unwrap();
    std::fs::write(
        world_dir.join("world.json"),
        r#"{
            "id": "cast_world",
            "name": "Cast World",
            "description": "A world with a cast",
            "global_rules": [],
            "map_file": "map.json"
        }"#,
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
    let characters_dir = data_dir.join("characters").join("cast_world");
    std::fs::create_dir_all(&characters_dir).unwrap();
    characters_dir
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
