use chrono::{TimeZone, Utc};

use chronicler_engine::domain::model::prompt_preset::{PresetType, PromptPreset};
use chronicler_engine::domain::model::settings::ResponseLength;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::error::EngineError;

fn create_storage() -> Storage {
    Storage::new_in_memory()
}

fn make_system_preset(id: &str, name: &str) -> PromptPreset {
    PromptPreset {
        id: id.to_string(),
        name: name.to_string(),
        role: Some("You are a test narrator.".to_string()),
        instructions: Some("Test instructions".to_string()),
        writing_style: Some("Test style".to_string()),
        output_format: Some("Test format".to_string()),
        allowed_modes:
            chronicler_engine::domain::model::utils::settings_defaults::default_allowed_modes(),
        is_default: false,
        preset_type: PresetType::System,
        ..PromptPreset::default()
    }
}

#[test]
fn test_sqlite_list_presets_ordered_by_updated_at_desc() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());

    let ordered = [
        ("oldest", Utc.with_ymd_and_hms(2026, 1, 1, 0, 0, 0).unwrap()),
        ("middle", Utc.with_ymd_and_hms(2026, 1, 2, 0, 0, 0).unwrap()),
        ("newest", Utc.with_ymd_and_hms(2026, 1, 3, 0, 0, 0).unwrap()),
    ];
    {
        let conn = pool.conn();
        for (id, updated_at) in ordered.iter().rev() {
            conn.execute(
                "INSERT INTO prompt_presets
                 (id, name, preset_type, role, instructions, writing_style, output_format, is_default, created_at, updated_at, allowed_modes)
                 VALUES (?1, ?1, 'system', NULL, NULL, NULL, NULL, 0, ?2, ?2, '[]')",
                rusqlite::params![id, updated_at.to_rfc3339()],
            )
            .expect("test setup: raw insert must succeed");
        }
    }

    let presets = storage.list_presets(PresetType::System).unwrap();

    let ids: Vec<_> = presets.iter().map(|p| p.id.as_str()).collect();
    assert_eq!(ids, ["newest", "middle", "oldest"]);
}

#[test]
fn test_sqlite_opens_database_holding_preexisting_duplicate_names() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());

    {
        let conn = pool.conn();
        for id in ["one", "two"] {
            conn.execute(
                "INSERT INTO prompt_presets
                 (id, name, preset_type, role, instructions, writing_style, output_format, is_default, created_at, updated_at, allowed_modes)
                 VALUES (?1, 'Alpha', 'system', NULL, NULL, NULL, NULL, 0, '', '', '[]')",
                rusqlite::params![id],
            )
            .expect("a legacy database may hold duplicate names; the raw insert must succeed");
        }
    }

    let system = storage
        .list_presets(PresetType::System)
        .expect("a database holding duplicate names must still open and list");
    assert_eq!(system.len(), 2, "both legacy rows must remain readable");
}

#[test]
fn test_a_stored_preset_with_a_max_tokens_key_loads_and_ignores_it() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    {
        let conn = pool.conn();
        conn.execute(
            "INSERT INTO prompt_presets
             (id, name, preset_type, role, instructions, writing_style, output_format, is_default, created_at, updated_at, allowed_modes, parameters)
             VALUES ('old', 'Old', 'system', NULL, NULL, NULL, NULL, 0, '', '', '[]', ?1)",
            rusqlite::params![r#"{"max_tokens": 900, "temperature": 0.6}"#],
        )
        .expect("test setup: raw insert must succeed");
    }

    let loaded = storage
        .get_preset("old")
        .expect("a row with a max_tokens key reads")
        .expect("the preset exists");

    assert_eq!(loaded.parameters.temperature, Some(0.6));

    storage.save_preset(&loaded).unwrap();
    let rewritten: String = pool
        .conn()
        .query_row(
            "SELECT parameters FROM prompt_presets WHERE id = 'old'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert!(
        !rewritten.contains("max_tokens"),
        "a save drops the max_tokens key: {rewritten}"
    );
}

#[test]
fn test_save_preset_roundtrips_the_generation_parameters_and_the_option_count() {
    let storage = create_storage();
    let mut preset = make_system_preset("tuned", "Tuned");
    preset.preset_type = PresetType::Options;
    preset.option_count = Some(5);
    preset.parameters.temperature = Some(0.85);
    preset.parameters.top_p = Some(0.9);
    preset
        .parameters
        .custom
        .insert("top_k".to_string(), serde_json::json!(40));

    storage.save_preset(&preset).unwrap();

    let loaded = storage.get_preset("tuned").unwrap().unwrap();
    assert_eq!(loaded.parameters, preset.parameters);
    assert_eq!(loaded.option_count, Some(5));
    let listed = storage.list_presets(PresetType::Options).unwrap();
    assert_eq!(listed[0].parameters, preset.parameters);
    assert_eq!(listed[0].option_count, Some(5));
}

#[test]
fn test_a_negative_option_count_is_a_parse_error() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    {
        let conn = pool.conn();
        conn.execute(
            "INSERT INTO prompt_presets
             (id, name, preset_type, role, instructions, writing_style, output_format, is_default, created_at, updated_at, allowed_modes, option_count)
             VALUES ('negative_count', 'Negative', 'options', NULL, NULL, NULL, NULL, 0, ?1, ?1, '[]', -1)",
            rusqlite::params![Utc::now().to_rfc3339()],
        )
        .expect("test setup: raw insert must succeed");
    }

    let error = storage
        .get_preset("negative_count")
        .expect_err("a negative option count is refused");

    assert!(
        matches!(&error, EngineError::Parse(message) if message.contains("option_count")),
        "the parse error names the count: {error:?}"
    );
}

#[test]
fn test_save_preset_roundtrips_response_length_and_unknown_db_value_falls_back_to_flexible() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());

    for length in ResponseLength::ALL {
        let id = format!("len_{}", length.as_str());
        let mut preset = make_system_preset(&id, &id);
        preset.response_length = Some(length);
        storage.save_preset(&preset).unwrap();

        let loaded = storage.get_preset(&id).unwrap().unwrap();
        assert_eq!(loaded.response_length, Some(length));
    }

    {
        let conn = pool.conn();
        conn.execute(
            "INSERT INTO prompt_presets
             (id, name, preset_type, role, instructions, writing_style, output_format, is_default, created_at, updated_at, allowed_modes, response_length)
             VALUES ('unknown_len', 'Unknown Len', 'system', NULL, NULL, NULL, NULL, 0, ?1, ?1, '[]', 'bogus')",
            rusqlite::params![Utc::now().to_rfc3339()],
        )
        .expect("raw insert of unknown response_length must succeed");
    }

    let loaded = storage.get_preset("unknown_len").unwrap().unwrap();
    assert_eq!(loaded.response_length, Some(ResponseLength::Flexible));
    let listed = storage.list_presets(PresetType::System).unwrap();
    assert!(
        listed
            .iter()
            .any(|p| p.id == "unknown_len" && p.response_length == Some(ResponseLength::Flexible))
    );
}
