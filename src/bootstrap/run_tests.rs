use crate::bootstrap::run::{ensure_presets, resolve_boot_game, resolve_boot_persona};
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

fn estate_world() -> crate::domain::model::world::WorldCard {
    crate::domain::model::world::WorldCard {
        key: "redmist_estate".to_string(),
        name: "Redmist Estate".to_string(),
        description: String::new(),
        scenarios: vec![],
        ..Default::default()
    }
}

fn seed_world_and_persona(
    world: crate::domain::model::world::WorldCard,
) -> (
    crate::adapters::driven::storage::db::DbPool,
    std::sync::Arc<Storage>,
    crate::domain::model::world::WorldCard,
    crate::domain::model::character::PersonaCard,
) {
    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let storage = std::sync::Arc::new(Storage::new_sqlite(db_pool.clone()));
    storage.seed_world(&world, &boot_map()).unwrap();
    let persona = crate::test_support::TestPersona::named("Julian");
    storage.seed_persona(&persona.key, None, &persona).unwrap();
    (db_pool, storage, world, persona)
}

#[test]
fn resolve_game_id_auto_creates_with_persona() {
    let (db_pool, storage, world, persona) = seed_world_and_persona(estate_world());

    let game_id = resolve_boot_game(&storage, &world.key, &persona.key).unwrap();
    assert!(game_id.0 > 0);

    let (world_key, persona_key): (String, String) = db_pool
        .conn()
        .query_row(
            "SELECT world_key, persona_key FROM games WHERE id = ?1",
            rusqlite::params![game_id.0 as i64],
            |row| Ok((row.get(0)?, row.get(1)?)),
        )
        .unwrap();
    assert_eq!(world_key, "redmist_estate");
    assert_eq!(persona_key, "julian");
    let loaded_game = storage.require_game(game_id.0).unwrap();
    assert_eq!(loaded_game.persona_name, "Julian");

    let again = resolve_boot_game(&storage, &world.key, &persona.key).unwrap();
    assert_eq!(again, game_id);

    let count: i64 = db_pool
        .conn()
        .query_row("SELECT COUNT(*) FROM games", [], |row| row.get(0))
        .unwrap();
    assert_eq!(count, 1, "Second call should not create a duplicate game");
}

#[test]
fn resolve_game_id_inherits_world_defaults_and_mode_matched_bundle() {
    use crate::domain::model::settings::{NarratorMode, NarrativePerspective, NarrativeTense};

    let (db_pool, storage, world, persona) =
        seed_world_and_persona(crate::domain::model::world::WorldCard {
            key: "redmist_if".to_string(),
            name: "Redmist IF".to_string(),
            description: String::new(),
            scenarios: vec![],
            narrator_mode: NarratorMode::InteractiveFiction,
            narrative_perspective: NarrativePerspective::Second,
            narrative_tense: NarrativeTense::Present,
            ..Default::default()
        });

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
fn test_ensure_presets_loads_a_preset_file_that_sets_max_tokens_and_ignores_it() {
    let db_pool = crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap();
    let temp_data = tempfile::TempDir::new().unwrap();
    let storage = Storage::new_sqlite(db_pool.clone());
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    std::fs::create_dir_all(&system_dir).unwrap();
    std::fs::write(
        system_dir.join("old_preset.json"),
        serde_json::json!({
            "id": "old_preset",
            "name": "Old Preset",
            "is_default": true,
            "parameters": {"max_tokens": 900, "temperature": 0.8}
        })
        .to_string(),
    )
    .unwrap();

    ensure_presets(&storage, temp_data.path()).expect("the max_tokens key is ignored, not refused");

    let found = storage.get_preset("old_preset").unwrap().unwrap();
    assert_eq!(found.parameters.temperature, Some(0.8));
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
fn test_ensure_presets_reads_and_validates_response_length() {
    use crate::domain::model::settings::ResponseLength;

    let temp_data = tempfile::TempDir::new().unwrap();
    let storage =
        Storage::new_sqlite(crate::adapters::driven::storage::db::DbPool::new(":memory:").unwrap());
    let system_dir = temp_data.path().join("prompt_presets").join("system");
    let quantifier_dir = temp_data.path().join("prompt_presets").join("quantifier");
    std::fs::create_dir_all(&system_dir).unwrap();
    std::fs::create_dir_all(&quantifier_dir).unwrap();
    std::fs::write(
        system_dir.join("short.json"),
        r#"{"id": "short_system", "name": "Short", "role": "Narrate.", "response_length": "short"}"#,
    )
    .unwrap();
    std::fs::write(
        system_dir.join("bad_length.json"),
        r#"{"id": "bad_length", "name": "Bad", "response_length": "tiny"}"#,
    )
    .unwrap();
    std::fs::write(
        quantifier_dir.join("bad_quant_length.json"),
        r#"{"id": "bad_quant_length", "name": "Bad Quant", "response_length": "short"}"#,
    )
    .unwrap();

    ensure_presets(&storage, temp_data.path()).unwrap();

    assert_eq!(
        storage
            .get_preset("short_system")
            .unwrap()
            .unwrap()
            .response_length,
        Some(ResponseLength::Short)
    );
    assert!(storage.get_preset("bad_length").unwrap().is_none());
    assert!(storage.get_preset("bad_quant_length").unwrap().is_none());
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

#[test]
fn resolve_game_id_resumes_newest_updated_at_over_newest_message() {
    use crate::domain::model::message::SwipeAt;
    use crate::test_support::{dummy_message, test_new_game, tx_token};

    let (db_pool, storage, world, persona) = seed_world_and_persona(estate_world());

    let create_game_with_message = |name: &str| {
        storage
            .transaction_new_game(
                &test_new_game(&world.name, &world.key, &persona.key, name),
                tx_token(),
                |game_id, tx| {
                    let message = dummy_message("A story beat.");
                    let message_id = tx.insert_message(&message)?;
                    tx.insert_swipe(
                        SwipeAt {
                            message: message_id,
                            swipe: 0,
                        },
                        &message.swipes[0],
                    )?;
                    Ok(game_id)
                },
            )
            .unwrap()
    };

    let first_game = create_game_with_message("First");
    let second_game = create_game_with_message("Second");

    let set_times = |game: crate::domain::model::game::GameId, msg_ts: &str, updated_at: &str| {
        let conn = db_pool.conn();
        conn.execute(
            "UPDATE messages SET timestamp = ?1 WHERE game_id = ?2",
            rusqlite::params![msg_ts, game.0 as i64],
        )
        .unwrap();
        conn.execute(
            "UPDATE games SET updated_at = ?1 WHERE id = ?2",
            rusqlite::params![updated_at, game.0 as i64],
        )
        .unwrap();
    };

    set_times(first_game, "2026-06-01T00:00:00Z", "2026-01-01T00:00:00Z");
    set_times(second_game, "2026-01-01T00:00:00Z", "2026-06-02T00:00:00Z");
    assert_eq!(
        resolve_boot_game(&storage, &world.key, &persona.key).unwrap(),
        second_game,
        "boot resumes the Game with the newest updated_at, even when another Game has a newer Message"
    );

    set_times(first_game, "2026-01-01T00:00:00Z", "2026-08-01T00:00:00Z");
    set_times(second_game, "2026-07-01T00:00:00Z", "2026-06-02T00:00:00Z");
    assert_eq!(
        resolve_boot_game(&storage, &world.key, &persona.key).unwrap(),
        first_game,
        "boot still resumes the Game with the newest updated_at when the older-id Game is touched"
    );
}

#[test]
fn resolve_boot_persona_falls_back_to_first_world_persona_else_free_else_errors() {
    let storage = Storage::new_in_memory();
    let redmist_id = storage.seed_world(&estate_world(), &boot_map()).unwrap();
    let other_world = crate::domain::model::world::WorldCard {
        key: "death_flag".to_string(),
        name: "Death Flag".to_string(),
        ..Default::default()
    };
    let death_id = storage.seed_world(&other_world, &boot_map()).unwrap();
    let empty_world = crate::domain::model::world::WorldCard {
        key: "empty_world".to_string(),
        name: "Empty World".to_string(),
        ..Default::default()
    };
    storage.seed_world(&empty_world, &boot_map()).unwrap();

    let julian = crate::test_support::TestPersona::named("Julian");
    let zara = crate::test_support::TestPersona::named("Zara");
    let ada = crate::test_support::TestPersona::named("Ada");
    let free = crate::test_support::TestPersona::named("Aaron Free");
    storage
        .seed_persona("julian", Some(redmist_id), &julian)
        .unwrap();
    storage.seed_persona("zara", Some(death_id), &zara).unwrap();
    storage.seed_persona("ada", Some(death_id), &ada).unwrap();

    assert_eq!(
        resolve_boot_persona(&storage, "redmist_estate", "julian").unwrap(),
        "julian"
    );

    let err = resolve_boot_persona(&storage, "empty_world", "julian").unwrap_err();
    assert!(
        err.to_string().contains("empty_world"),
        "expected no-persona error naming empty_world, got: {err}"
    );
    let missing_err = resolve_boot_persona(&storage, "empty_world", "__missing__").unwrap_err();
    assert!(
        missing_err.to_string().contains("empty_world"),
        "expected no-persona error for missing persona too, got: {missing_err}"
    );

    // Seed a free Persona that sorts alphabetically ahead of Death Flag's World Personas.
    storage.seed_persona("aaron_free", None, &free).unwrap();

    assert_eq!(
        resolve_boot_persona(&storage, "death_flag", "aaron_free").unwrap(),
        "aaron_free"
    );

    let mismatch_logs = crate::test_support::capture_warn_logs(|| {
        assert_eq!(
            resolve_boot_persona(&storage, "death_flag", "julian").unwrap(),
            "ada"
        );
    });
    assert!(
        mismatch_logs.contains("julian")
            && mismatch_logs.contains("redmist_estate")
            && mismatch_logs.contains("death_flag")
            && mismatch_logs.contains("ada"),
        "expected fallback warning naming requested persona, owner world, boot world, and fallback persona: {mismatch_logs}"
    );

    let missing_world_logs = crate::test_support::capture_warn_logs(|| {
        assert_eq!(
            resolve_boot_persona(&storage, "death_flag", "__missing__").unwrap(),
            "ada"
        );
    });
    assert!(
        missing_world_logs.contains("__missing__")
            && missing_world_logs.contains("not found")
            && missing_world_logs.contains("death_flag")
            && missing_world_logs.contains("ada"),
        "expected missing-persona warning naming requested persona, boot world, and fallback persona: {missing_world_logs}"
    );

    assert_eq!(
        resolve_boot_persona(&storage, "empty_world", "julian").unwrap(),
        "aaron_free"
    );
    let missing_free_logs = crate::test_support::capture_warn_logs(|| {
        assert_eq!(
            resolve_boot_persona(&storage, "empty_world", "__missing__").unwrap(),
            "aaron_free"
        );
    });
    assert!(
        missing_free_logs.contains("__missing__")
            && missing_free_logs.contains("empty_world")
            && missing_free_logs.contains("aaron_free"),
        "expected missing-persona fallback warning to free persona: {missing_free_logs}"
    );
}
