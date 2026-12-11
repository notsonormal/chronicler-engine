use crate::adapters::driven::storage::db::DbPool;
use crate::adapters::driven::storage::Storage;
use crate::domain::model::settings::{AppSettings, NarratorMode};
use crate::test_support::sqlite_storage;

#[test]
fn test_seed_settings_does_not_overwrite_an_existing_row() {
    let storage = Storage::new_in_memory();
    let edited = AppSettings {
        narration_connection_id: "edited in the dashboard".into(),
        ..Default::default()
    };
    storage
        .save_settings(&edited)
        .expect("save edited settings");

    let from_file = AppSettings {
        narration_connection_id: "from data/settings.json".into(),
        ..Default::default()
    };
    storage
        .seed_settings(&from_file)
        .expect("seed over an existing row should succeed and do nothing");

    let loaded = storage.get_settings().expect("should get settings");
    assert_eq!(
        loaded.narration_connection_id, "edited in the dashboard",
        "seed must not clobber a row the user has already edited"
    );
}

#[test]
fn test_seed_settings_does_not_overwrite_an_existing_row_sqlite() {
    let storage = sqlite_storage().unwrap();
    let edited = AppSettings {
        narration_connection_id: "edited in the dashboard".into(),
        ..Default::default()
    };
    storage
        .save_settings(&edited)
        .expect("save edited settings");

    let from_file = AppSettings {
        narration_connection_id: "from data/settings.json".into(),
        ..Default::default()
    };
    storage
        .seed_settings(&from_file)
        .expect("seed over an existing row should succeed and do nothing");

    let loaded = storage.get_settings().expect("should get settings");
    assert_eq!(
        loaded.narration_connection_id, "edited in the dashboard",
        "seed must not clobber a row the user has already edited"
    );
}

#[test]
fn test_migration_v20_v21_reshapes_registry_and_backfills_flags() {
    use crate::adapters::driven::storage::utils::run_migrations;
    use crate::domain::model::settings::ModePresetRegistry;

    let pool = DbPool::new(":memory:").unwrap();
    let conn = pool.conn();

    conn.execute_batch(
        "INSERT INTO settings (id, created_at, updated_at, mode_preset_registry) \
         VALUES (1, 't', 't', '{\"novel\":{\"system_prompt_preset_id\":\"custom_sys\",\"quantifier_prompt_preset_id\":\"custom_quant\",\"impersonate_prompt_preset_id\":\"custom_imp\"},\"interactive_fiction\":{\"system_prompt_preset_id\":\"system_if_default\",\"quantifier_prompt_preset_id\":\"quantifier_default\",\"impersonate_prompt_preset_id\":\"impersonate_default\"}}'); \
         INSERT INTO prompt_presets (id, name, preset_type, is_default, created_at, updated_at) \
         VALUES ('system_default', 'Default', 'system', 1, 't', 't'); \
         PRAGMA user_version = 19;",
    )
    .unwrap();

    run_migrations(&conn).unwrap();

    let registry_json: String = conn
        .query_row(
            "SELECT mode_preset_registry FROM settings WHERE id = 1",
            [],
            |r| r.get(0),
        )
        .unwrap();
    let registry: ModePresetRegistry = serde_json::from_str(&registry_json).unwrap();
    assert_eq!(registry.0.len(), 2);
    let novel = registry.bundle_for(NarratorMode::Novel);
    assert_eq!(novel.mode, NarratorMode::Novel);
    assert_eq!(novel.system_prompt_preset_id, "custom_sys");
    assert_eq!(novel.quantifier_prompt_preset_id, "custom_quant");
    assert_eq!(novel.impersonate_prompt_preset_id, "custom_imp");
    let if_bundle = registry.bundle_for(NarratorMode::InteractiveFiction);
    assert_eq!(if_bundle.system_prompt_preset_id, "system_if_default");

    let allowed: String = conn
        .query_row(
            "SELECT allowed_modes FROM prompt_presets WHERE id = 'system_default'",
            [],
            |r| r.get(0),
        )
        .unwrap();
    assert_eq!(allowed, "[\"novel\"]");

    let version: i32 = conn
        .query_row("PRAGMA user_version", [], |r| r.get(0))
        .unwrap();
    assert_eq!(version, 36);
}
