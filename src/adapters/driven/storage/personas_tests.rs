use crate::domain::model::character::{CharacterSheet, PersonaCard};
use crate::adapters::driven::storage::{Storage, StorageCall, TestOverride};
use crate::test_support::sqlite_storage;

#[test]
fn test_list_personas_empty() {
    let storage = Storage::new_in_memory();
    let personas = storage.list_personas().unwrap();
    assert!(personas.is_empty());
}

#[test]
fn test_list_personas_seeded() {
    let storage = Storage::new_in_memory();
    let card = test_persona_card("test_persona", "Test Persona");
    storage.seed_persona("test_key", &card).unwrap();

    let personas = storage.list_personas().unwrap();
    assert_eq!(personas.len(), 1);
    assert_eq!(personas[0].sheet.name, "Test Persona");
}

#[test]
fn test_get_persona_found() {
    let storage = Storage::new_in_memory();
    let card = test_persona_card("persona1", "Persona One");
    storage.seed_persona("key1", &card).unwrap();

    let result = storage.get_persona("key1").unwrap();
    assert!(result.is_some());
    let retrieved = result.unwrap();
    assert_eq!(retrieved.sheet.name, "Persona One");
}

#[test]
fn test_get_persona_not_found() {
    let storage = Storage::new_in_memory();
    let result = storage.get_persona("nonexistent").unwrap();
    assert!(result.is_none());
}

#[test]
fn test_seed_persona_sqlite() {
    let storage = sqlite_storage().unwrap();
    let card = test_persona_card("sqlite_persona", "SQLite Persona");
    storage.seed_persona("sqlite_key", &card).unwrap();

    let retrieved = storage.get_persona("sqlite_key").unwrap();
    assert!(retrieved.is_some());
    let card = retrieved.unwrap();
    assert_eq!(card.sheet.name, "SQLite Persona");

    let all = storage.list_personas().unwrap();
    assert_eq!(all.len(), 1);
}

#[test]
fn test_seed_persona_idempotent() {
    let storage = Storage::new_in_memory();
    let card = test_persona_card("dup_persona", "Duplicate Persona");

    storage.seed_persona("dup_key", &card).unwrap();
    storage.seed_persona("dup_key", &card).unwrap();

    let personas = storage.list_personas().unwrap();
    assert_eq!(personas.len(), 1);
    assert_eq!(personas[0].sheet.name, "Duplicate Persona");
}

#[test]
fn test_list_personas_failure() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();
    handle.set(
        StorageCall::ListPersonas,
        TestOverride::internal("list failed"),
    );

    let result = storage.list_personas();
    assert!(result.is_err());
}

#[test]
fn test_get_persona_failure() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();
    handle.set(StorageCall::GetPersona, TestOverride::config("get failed"));

    let result = storage.get_persona("persona");
    assert!(result.is_err());
}

#[test]
fn require_persona_returns_entity_when_present() {
    let storage = Storage::new_in_memory();
    let card = test_persona_card("hit_persona", "Hit Persona");
    storage.seed_persona("hit_key", &card).unwrap();
    let via_get = storage.get_persona("hit_key").unwrap().unwrap();
    let via_require = storage.require_persona("hit_key").unwrap();
    assert_eq!(via_require.sheet.name, via_get.sheet.name);
    assert_eq!(via_require.key, via_get.key);
}

#[test]
fn require_persona_returns_canonical_not_found_when_absent() {
    let storage = Storage::new_in_memory();
    let result = storage.require_persona("missing");
    match result {
        Err(crate::error::EngineError::PersonaNotFound(key)) => assert_eq!(key, "missing"),
        other => panic!("Expected EngineError::PersonaNotFound(\"missing\"), got: {other:?}"),
    }
}

#[test]
fn test_seed_persona_failure() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();
    handle.set(
        StorageCall::SeedPersona,
        TestOverride::internal("seed failed"),
    );

    let card = test_persona_card("fail_persona", "Fail Persona");
    let result = storage.seed_persona("fail_key", &card);
    assert!(result.is_err());
}

#[test]
fn test_a_stored_persona_sheet_reads_back_whole() {
    let storage = Storage::new_in_memory();
    let sheet = CharacterSheet {
        name: "Ada".to_string(),
        description: "tall".to_string(),
        personality: "dry".to_string(),
        scenario: "lost".to_string(),
        example_dialogue: "Hm.".to_string(),
        summary: Some("a wanderer".to_string()),
        profile_image: Some("/profile/ada.png".to_string()),
        headshot_image: Some("/headshot/ada.png".to_string()),
    };
    let card = PersonaCard {
        key: "ada".to_string(),
        sheet: sheet.clone(),
        inventory: Vec::new(),
    };
    storage.seed_persona("ada", &card).unwrap();

    let got = storage.get_persona("ada").unwrap().unwrap();
    let listed = storage.list_personas().unwrap();

    assert_eq!(got.sheet, sheet);
    assert_eq!(listed[0].sheet, sheet);
}

fn test_persona_card(_id: &str, name: &str) -> PersonaCard {
    PersonaCard {
        key: format!("{}_key", name.to_lowercase()),
        sheet: CharacterSheet {
            name: name.to_string(),
            description: "Test description".to_string(),
            personality: "Test personality".to_string(),
            scenario: "Test scenario".to_string(),
            example_dialogue: String::new(),
            summary: None,
            profile_image: None,
            headshot_image: None,
        },
        inventory: Vec::new(),
    }
}
