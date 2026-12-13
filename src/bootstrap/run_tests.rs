use crate::bootstrap::run::{ensure_presets, resolve_boot_game};
use crate::domain::model::prompt_preset::PresetType;
use crate::adapters::driven::storage::Storage;

fn boot_map() -> crate::domain::model::map::MapDef {
    crate::domain::model::map::MapDef {
        overworld: crate::domain::model::map::Overworld {
            id: "test".to_string(),
            name: "Test".to_string(),
            regions: vec![],
        },
    }
}

#[test]
fn resolve_game_id_auto_creates_with_persona() {
    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let storage = std::sync::Arc::new(Storage::new_sqlite(db_pool.clone()));

    let world = crate::domain::model::world::WorldCard {
        key: "redmist_estate".to_string(),
        name: "Redmist Estate".to_string(),
        description: String::new(),
        scenarios: vec![],
        ..Default::default()
    };
    storage.seed_world(&world, &boot_map()).unwrap();
    let persona = crate::test_support::TestPersona::named("Julian");
    storage.seed_persona(&persona.key, &persona).unwrap();

    let game_id = resolve_boot_game(&storage, &world.key, &persona.key).unwrap();
    assert!(game_id.0 > 0);

    let (world_key, persona_key, persona_name): (String, String, String) = db_pool
        .conn()
        .query_row(
            "SELECT world_key, persona_key, persona_name FROM games WHERE id = ?1",
            rusqlite::params![game_id.0 as i64],
            |row| Ok((row.get(0)?, row.get(1)?, row.get(2)?)),
        )
        .unwrap();
    assert_eq!(world_key, "redmist_estate");
    assert_eq!(persona_key, "julian");
    assert_eq!(persona_name, "Julian");

    let again = resolve_boot_game(&storage, &world.key, &persona.key).unwrap();
    assert_eq!(again, game_id);

    let count: i64 = db_pool
        .conn()
        .query_row("SELECT COUNT(*) FROM games", [], |row| row.get(0))
        .unwrap();
    assert_eq!(count, 1, "Second call should not create a duplicate game");
}

#[test]
fn resolve_game_id_inherits_world_posture_and_mode_matched_bundle() {
    use crate::domain::model::settings::{NarratorMode, NarrativePerspective, NarrativeTense};

    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let storage = std::sync::Arc::new(Storage::new_sqlite(db_pool.clone()));

    let world = crate::domain::model::world::WorldCard {
        key: "redmist_if".to_string(),
        name: "Redmist IF".to_string(),
        description: String::new(),
        scenarios: vec![],
        narrator_mode: NarratorMode::InteractiveFiction,
        narrative_perspective: NarrativePerspective::Second,
        narrative_tense: NarrativeTense::Present,
        ..Default::default()
    };
    storage.seed_world(&world, &boot_map()).unwrap();
    let persona = crate::test_support::TestPersona::named("Julian");
    storage.seed_persona(&persona.key, &persona).unwrap();

    let game_id = resolve_boot_game(&storage, &world.key, &persona.key).unwrap();
    assert!(game_id.0 > 0);

    let (narrator_mode, system_preset_id, quantifier_preset_id, impersonate_preset_id): (
        String,
        String,
        String,
        String,
    ) = db_pool
        .conn()
        .query_row(
            "SELECT narrator_mode, \
             active_system_prompt_preset_id, active_quantifier_prompt_preset_id, \
             active_impersonate_prompt_preset_id FROM games WHERE id = ?1",
            rusqlite::params![game_id.0 as i64],
            |row| Ok((row.get(0)?, row.get(1)?, row.get(2)?, row.get(3)?)),
        )
        .unwrap();
    assert_eq!(narrator_mode, "interactive_fiction");
    assert_eq!(system_preset_id, "system_if_default");
    assert_eq!(quantifier_preset_id, "quantifier_default");
    assert_eq!(impersonate_preset_id, "impersonate_if_default");
}

#[test]
fn test_ensure_presets_keeps_an_existing_preset_that_has_only_one_text_field() {
    use crate::domain::model::prompt_preset::PromptPreset;

    type Set = fn(&mut PromptPreset);
    let rows: [(&str, Set); 4] = [
        ("role", |p| p.role = Some("Author role".to_string())),
        ("instructions", |p| {
            p.instructions = Some("Author instructions".to_string())
        }),
        ("writing_style", |p| {
            p.writing_style = Some("Author style".to_string())
        }),
        ("output_format", |p| {
            p.output_format = Some("Author format".to_string())
        }),
    ];

    for (field, set_field) in rows {
        let storage = Storage::new_in_memory();
        let temp_data = tempfile::TempDir::new().unwrap();
        let system_dir = temp_data.path().join("prompt_presets").join("system");
        std::fs::create_dir_all(&system_dir).unwrap();
        let seed_file = serde_json::json!({
            "id": "authored",
            "name": "Seed Name",
            "role": "Seed role",
            "instructions": "Seed instructions",
            "writing_style": "Seed style",
            "output_format": "Seed format",
            "is_default": true
        });
        std::fs::write(system_dir.join("authored.json"), seed_file.to_string()).unwrap();
        let mut existing = PromptPreset {
            id: "authored".to_string(),
            name: "Author Name".to_string(),
            preset_type: PresetType::System,
            ..PromptPreset::default()
        };
        set_field(&mut existing);
        storage.save_preset(&existing).unwrap();

        ensure_presets(&storage, temp_data.path()).unwrap();

        let kept = storage.get_preset("authored").unwrap().unwrap();
        assert_eq!(
            kept, existing,
            "a preset whose only text is `{field}` is the author's, and boot seeding keeps it whole"
        );
    }
}
#[test]
fn test_ensure_presets_updates_empty_preset() {
    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage = Storage::new_sqlite(db_pool.clone());
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    std::fs::create_dir_all(&system_dir).unwrap();
    let preset_content = serde_json::json!({
        "id": "empty_preset",
        "name": "Updated Name",
        "role": "New role from file",
        "is_default": true
    });
    std::fs::write(
        system_dir.join("empty_preset.json"),
        serde_json::to_string_pretty(&preset_content).unwrap(),
    )
    .unwrap();
    let empty = crate::domain::model::prompt_preset::PromptPreset {
        id: "empty_preset".to_string(),
        name: "Empty".to_string(),
        role: None,
        instructions: None,
        writing_style: None,
        output_format: None,
        allowed_modes: crate::domain::model::utils::settings_defaults::default_allowed_modes(),
        is_default: true,
        preset_type: PresetType::System,
        ..crate::domain::model::prompt_preset::PromptPreset::default()
    };
    storage.save_preset(&empty).unwrap();
    ensure_presets(&storage, temp_data.path()).unwrap();
    let found = storage.get_preset("empty_preset").unwrap().unwrap();
    assert_eq!(found.name, "Updated Name");
    assert_eq!(found.role, Some("New role from file".to_string()));
}
#[test]
fn test_ensure_presets_all_fields_mapped() {
    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage = Storage::new_sqlite(db_pool.clone());
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    std::fs::create_dir_all(&system_dir).unwrap();
    let preset_content = serde_json::json!({
        "id": "full_preset",
        "name": "Full Preset",
        "role": "Test role",
        "instructions": "Test instructions",
        "writing_style": "Test style",
        "output_format": "Test format",
        "is_default": true,
        "parameters": {
            "max_tokens": 700,
            "temperature": 0.8,
            "top_p": 0.9,
            "custom": {"top_k": 40}
        }
    });
    std::fs::write(
        system_dir.join("full_preset.json"),
        serde_json::to_string_pretty(&preset_content).unwrap(),
    )
    .unwrap();
    ensure_presets(&storage, temp_data.path()).unwrap();
    let found = storage.get_preset("full_preset").unwrap().unwrap();
    assert_eq!(found.name, "Full Preset");
    assert_eq!(found.role, Some("Test role".to_string()));
    assert_eq!(found.instructions, Some("Test instructions".to_string()));
    assert_eq!(found.writing_style, Some("Test style".to_string()));
    assert_eq!(found.output_format, Some("Test format".to_string()));
    assert!(found.is_default);
    assert_eq!(found.preset_type, PresetType::System);
    assert_eq!(found.parameters.max_tokens, Some(700));
    assert_eq!(found.parameters.temperature, Some(0.8));
    assert_eq!(found.parameters.top_p, Some(0.9));
    assert_eq!(found.parameters.custom["top_k"], serde_json::json!(40));
    assert_eq!(found.option_count, None);
}

#[test]
fn test_ensure_presets_reads_the_option_count_of_an_options_preset() {
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage =
        Storage::new_sqlite(crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap());
    let options_dir = temp_data.path().join("prompt_presets").join("options");
    std::fs::create_dir_all(&options_dir).unwrap();
    std::fs::write(
        options_dir.join("two.json"),
        r#"{"id": "two_options", "name": "Two", "role": "Suggest.", "option_count": 2}"#,
    )
    .unwrap();

    ensure_presets(&storage, temp_data.path()).unwrap();

    let found = storage.get_preset("two_options").unwrap().unwrap();
    assert_eq!(found.option_count, Some(2));
}

#[test]
fn test_ensure_presets_skips_a_refused_seed_file_and_seeds_the_others() {
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage =
        Storage::new_sqlite(crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap());
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    std::fs::create_dir_all(&system_dir).unwrap();
    for (file, body) in [
        (
            "a_bad_model.json",
            r#"{"id": "bad_model", "name": "Bad", "parameters": {"custom": {"model": "x"}}}"#,
        ),
        (
            "b_bad_count.json",
            r#"{"id": "bad_count", "name": "Bad count", "option_count": 3}"#,
        ),
        (
            "c_bad_shape.json",
            r#"{"id": "bad_shape", "name": "Bad shape", "parameters": {"temperature": "hot"}}"#,
        ),
        (
            "e_bad_count_type.json",
            r#"{"id": "bad_count_type", "name": "Bad", "option_count": "two"}"#,
        ),
        ("f_not_json.json", r#"{"id": "not_json", "#),
        ("d_good.json", r#"{"id": "good", "name": "Good"}"#),
    ] {
        std::fs::write(system_dir.join(file), body).unwrap();
    }

    ensure_presets(&storage, temp_data.path()).unwrap();

    assert!(storage.get_preset("bad_model").unwrap().is_none());
    assert!(storage.get_preset("bad_count").unwrap().is_none());
    assert!(storage.get_preset("bad_shape").unwrap().is_none());
    assert!(storage.get_preset("bad_count_type").unwrap().is_none());
    assert!(storage.get_preset("not_json").unwrap().is_none());
    assert!(storage.get_preset("good").unwrap().is_some());
}

#[test]
fn test_ensure_presets_applies_allowed_modes_at_insert() {
    use crate::domain::model::settings::NarratorMode;

    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage = Storage::new_sqlite(db_pool);
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    std::fs::create_dir_all(&system_dir).unwrap();

    let flagged = serde_json::json!({
        "id": "if_seed",
        "name": "IF",
        "role": "R",
        "is_default": true,
        "allowed_modes": ["interactive_fiction"]
    });
    std::fs::write(
        system_dir.join("if_seed.json"),
        serde_json::to_string_pretty(&flagged).unwrap(),
    )
    .unwrap();
    let plain = serde_json::json!({
        "id": "plain_seed",
        "name": "Plain",
        "role": "R",
        "is_default": true
    });
    std::fs::write(
        system_dir.join("plain_seed.json"),
        serde_json::to_string_pretty(&plain).unwrap(),
    )
    .unwrap();

    ensure_presets(&storage, temp_data.path()).unwrap();

    let if_seed = storage.get_preset("if_seed").unwrap().unwrap();
    assert_eq!(
        if_seed.allowed_modes,
        vec![NarratorMode::InteractiveFiction]
    );
    let plain_seed = storage.get_preset("plain_seed").unwrap().unwrap();
    assert_eq!(
        plain_seed.allowed_modes,
        vec![NarratorMode::Novel, NarratorMode::InteractiveFiction]
    );
}

#[test]
fn test_ensure_presets_refresh_preserves_existing_flags() {
    use crate::domain::model::prompt_preset::PromptPreset;
    use crate::domain::model::settings::NarratorMode;

    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage = Storage::new_sqlite(db_pool);
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    std::fs::create_dir_all(&system_dir).unwrap();

    let seed = serde_json::json!({
        "id": "flagged_preset",
        "name": "Updated Name",
        "role": "New role from file",
        "is_default": true,
        "allowed_modes": ["interactive_fiction"]
    });
    std::fs::write(
        system_dir.join("flagged_preset.json"),
        serde_json::to_string_pretty(&seed).unwrap(),
    )
    .unwrap();

    let existing = PromptPreset {
        id: "flagged_preset".to_string(),
        name: "Empty".to_string(),
        role: None,
        instructions: None,
        writing_style: None,
        output_format: None,
        allowed_modes: vec![NarratorMode::Novel],
        is_default: true,
        preset_type: PresetType::System,
        ..PromptPreset::default()
    };
    storage.save_preset(&existing).unwrap();

    ensure_presets(&storage, temp_data.path()).unwrap();

    let found = storage.get_preset("flagged_preset").unwrap().unwrap();
    assert_eq!(found.role, Some("New role from file".to_string()));
    assert_eq!(
        found.allowed_modes,
        vec![NarratorMode::Novel],
        "refresh must keep user-owned flags"
    );
}
