use crate::adapters::driven::storage::Storage;
use crate::domain::model::settings::AppSettings;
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
