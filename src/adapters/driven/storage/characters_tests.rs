use proptest::prelude::*;

use crate::adapters::driven::storage::db::DbPool;
use crate::domain::model::character::{CharacterSheet, CharacterCard};
use crate::domain::model::map::MapDef;
use crate::domain::model::world::WorldCard;
use crate::adapters::driven::storage::{Storage, StorageCall, TestOverride};
use crate::test_support::sqlite_storage;

#[test]
fn test_list_characters_empty() {
    let storage = Storage::new_in_memory();
    let characters = storage.list_characters(1).unwrap();
    assert!(characters.is_empty());
}

#[test]
fn test_list_characters_seeded() {
    let (storage, world_id) = storage_with_world();
    let card = test_character_card("test_char", "Test Character");
    storage.seed_character(world_id, &card).unwrap();

    let characters = storage.list_characters(world_id).unwrap();
    assert_eq!(characters.len(), 1);
    assert_eq!(characters[0].id, "test_char");
    assert_eq!(characters[0].sheet.name, "Test Character");
}

#[test]
fn test_get_character_found() {
    let (storage, world_id) = storage_with_world();
    let card = test_character_card("char1", "Character One");
    storage.seed_character(world_id, &card).unwrap();

    let result = storage.get_character(world_id, "char1").unwrap();
    assert!(result.is_some());
    let retrieved = result.unwrap();
    assert_eq!(retrieved.id, "char1");
    assert_eq!(retrieved.sheet.name, "Character One");
}

#[test]
fn test_get_character_not_found() {
    let storage = Storage::new_in_memory();
    let result = storage.get_character(1, "nonexistent").unwrap();
    assert!(result.is_none());
}

#[test]
fn test_seed_character_sqlite() {
    let storage = sqlite_storage().unwrap();

    let (world_card, map) = test_world_data();
    storage.seed_world(&world_card, &map).unwrap();

    let card = test_character_card("sqlite_char", "SQLite Character");
    storage.seed_character(1, &card).unwrap();

    let retrieved = storage.get_character(1, "sqlite_char").unwrap();
    assert!(retrieved.is_some());
    let card = retrieved.unwrap();
    assert_eq!(card.id, "sqlite_char");
    assert_eq!(card.sheet.name, "SQLite Character");

    let all = storage.list_characters(1).unwrap();
    assert_eq!(all.len(), 1);
}

#[test]
fn test_seed_character_idempotent() {
    let (storage, world_id) = storage_with_world();
    let card = test_character_card("dup_char", "Duplicate Character");

    storage.seed_character(world_id, &card).unwrap();
    storage.seed_character(world_id, &card).unwrap();

    let characters = storage.list_characters(world_id).unwrap();
    assert_eq!(characters.len(), 1);
    assert_eq!(characters[0].id, "dup_char");
}

#[test]
fn test_list_characters_failure() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();
    handle.set(
        StorageCall::ListCharacters,
        TestOverride::internal("list failed"),
    );

    let result = storage.list_characters(1);
    assert!(result.is_err());
}

#[test]
fn test_get_character_failure() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();
    handle.set(
        StorageCall::GetCharacter,
        TestOverride::config("get failed"),
    );

    let result = storage.get_character(1, "char");
    assert!(result.is_err());
}

#[test]
fn test_seed_character_failure() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();
    handle.set(
        StorageCall::SeedCharacter,
        TestOverride::internal("seed failed"),
    );

    let card = test_character_card("fail_char", "Fail Character");
    let result = storage.seed_character(1, &card);
    assert!(result.is_err());
}

/// A sheet of eight fields from eight words, each with its own tag in front, so a column
/// read from the wrong place gives another text.
fn distinct_sheet(words: &[String]) -> CharacterSheet {
    CharacterSheet {
        name: format!("name {}", words[0]),
        description: format!("description {}", words[1]),
        personality: format!("personality {}", words[2]),
        scenario: format!("scenario {}", words[3]),
        example_dialogue: format!("example {}", words[4]),
        summary: Some(format!("summary {}", words[5])),
        profile_image: Some(format!("/profile/{}.png", words[6])),
        headshot_image: Some(format!("/headshot/{}.png", words[7])),
    }
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(24))]

    #[test]
    fn prop_a_stored_character_sheet_reads_back_whole(
        words in prop::collection::vec("[a-z]{1,12}", 8),
    ) {
        let (storage, world_id) = storage_with_world();
        let sheet = distinct_sheet(&words);
        let card = CharacterCard {
            sheet: sheet.clone(),
            ..test_character_card("sheet_char", "unused")
        };
        storage.seed_character(world_id, &card).unwrap();

        let got = storage.get_character(world_id, "sheet_char").unwrap().unwrap();
        let listed = storage.list_characters(world_id).unwrap();

        prop_assert_eq!(&got.sheet, &sheet);
        prop_assert_eq!(&listed[0].sheet, &sheet);
    }
}

#[test]
fn test_a_stored_empty_summary_or_image_reads_as_none() {
    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool.clone());
    let (world_card, map) = test_world_data();
    let world_id = storage.seed_world(&world_card, &map).unwrap();
    let card = CharacterCard {
        sheet: distinct_sheet(&["a", "b", "c", "d", "e", "f", "g", "h"].map(String::from)),
        ..test_character_card("empty_char", "unused")
    };
    storage.seed_character(world_id, &card).unwrap();
    pool.conn()
        .execute(
            "UPDATE characters SET summary = '', profile_image = '', headshot_image = ''",
            [],
        )
        .unwrap();

    let got = storage
        .get_character(world_id, "empty_char")
        .unwrap()
        .unwrap();

    assert_eq!(got.sheet.summary, None);
    assert_eq!(got.sheet.profile_image, None);
    assert_eq!(got.sheet.headshot_image, None);
    assert_eq!(
        got.sheet.description, "description b",
        "the rest of the sheet is kept"
    );
}

/// A `Storage` holding one World, the parent row a Character's foreign key needs.
fn storage_with_world() -> (Storage, i64) {
    let storage = Storage::new_in_memory();
    let (world_card, map) = test_world_data();
    let world_id = storage.seed_world(&world_card, &map).unwrap();
    (storage, world_id)
}

fn test_character_card(id: &str, name: &str) -> CharacterCard {
    CharacterCard {
        id: id.to_string(),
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
        triggers: Vec::new(),
        relationships: Vec::new(),
    }
}

fn test_world_data() -> (WorldCard, MapDef) {
    use crate::domain::model::map::{MapDef, Overworld, Region, Room};
    use crate::domain::model::world::WorldCard;
    use std::collections::HashMap;

    let world_card = WorldCard {
        key: "test".to_string(),
        name: "Test World".to_string(),
        description: "Test description".to_string(),
        ..Default::default()
    };

    let map = MapDef {
        overworld: Overworld {
            id: "overworld1".to_string(),
            name: "Test Overworld".to_string(),
            regions: vec![Region {
                id: "region1".to_string(),
                name: "Test Region".to_string(),
                rooms: vec![Room {
                    id: "start".to_string(),
                    name: "Start Room".to_string(),
                    description: "Starting room".to_string(),
                    exits: HashMap::new(),
                    items: Vec::new(),
                    image_path: None,
                    navigation_description: None,
                }],
            }],
        },
    };

    (world_card, map)
}
