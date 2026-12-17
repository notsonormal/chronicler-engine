use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::character::CharacterCard;
use chronicler_engine::domain::model::map::{MapDef, Overworld};
use chronicler_engine::domain::model::stored_image::StoredImage;
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::test_support::TestCharacter;

fn image(hash: &str, bytes: &[u8]) -> StoredImage {
    StoredImage {
        hash: hash.to_string(),
        content_type: "image/png".to_string(),
        bytes: bytes.to_vec(),
    }
}

fn seed_world(storage: &Storage) -> i64 {
    storage
        .seed_world(
            &WorldCard {
                key: "w".to_string(),
                name: "World".to_string(),
                ..Default::default()
            },
            &MapDef {
                overworld: Overworld {
                    id: "m".to_string(),
                    name: "Map".to_string(),
                    regions: vec![],
                },
            },
        )
        .unwrap()
}

fn card_naming(key: &str, image: &StoredImage) -> CharacterCard {
    let mut card = TestCharacter::named(key, key);
    card.sheet.headshot_image = Some(image.path());
    card
}

#[test]
fn test_an_upload_survives_a_restart_of_the_database() {
    let dir = tempfile::tempdir().expect("temp folder for the database");
    let path = dir.path().join("images.db");
    let path = path.to_str().expect("UTF-8 database path");
    let upload = image("abc123", b"png bytes");
    let world_id = {
        let storage = Storage::new_sqlite(DbPool::new(path).unwrap());
        let world_id = seed_world(&storage);
        storage
            .create_character(
                world_id,
                &card_naming("uploader", &upload),
                &[upload.clone()],
            )
            .unwrap();
        world_id
    };

    let reopened = Storage::new_sqlite(DbPool::new(path).unwrap());

    assert_eq!(reopened.get_image("abc123").unwrap(), Some(upload.clone()));
    let card = reopened
        .get_character(world_id, "uploader")
        .unwrap()
        .unwrap();
    assert_eq!(card.sheet.headshot_image, Some(upload.path()));
}

#[test]
fn test_a_character_save_that_fails_stores_none_of_its_images() {
    let storage = Storage::new_sqlite(DbPool::new(":memory:").unwrap());
    let world_id = seed_world(&storage);
    let first = image("first", b"one");
    storage
        .create_character(world_id, &card_naming("uploader", &first), &[first.clone()])
        .unwrap();
    let second = image("second", b"two");

    let refused = storage.create_character(world_id, &card_naming("uploader", &second), &[second]);

    assert!(refused.is_err(), "the key is taken");
    assert_eq!(storage.list_image_hashes().unwrap(), ["first"]);
}

#[test]
fn test_saving_a_card_deletes_the_images_that_no_card_names_and_keeps_the_rest() {
    let storage = Storage::new_sqlite(DbPool::new(":memory:").unwrap());
    let world_id = seed_world(&storage);
    let kept = image("kept", b"kept");
    let dropped = image("dropped", b"dropped");
    storage
        .create_character(world_id, &card_naming("keeper", &kept), &[kept.clone()])
        .unwrap();
    storage
        .create_character(
            world_id,
            &card_naming("dropper", &dropped),
            &[dropped.clone()],
        )
        .unwrap();

    let mut card = card_naming("dropper", &kept);
    card.sheet.name = "Dropper".to_string();
    let updated = storage.update_character(world_id, &card, &[]).unwrap();

    assert!(updated);
    assert_eq!(storage.list_image_hashes().unwrap(), ["kept"]);
}

#[test]
fn test_a_save_that_names_an_unstored_upload_is_refused_and_stores_no_image() {
    let storage = Storage::new_sqlite(DbPool::new(":memory:").unwrap());
    let world_id = seed_world(&storage);
    let missing = image("missing", b"never stored");
    let carried = image("carried", b"sent with the save");

    let refused = storage.create_character(
        world_id,
        &card_naming("ghost", &missing),
        &[carried.clone()],
    );

    assert!(refused.is_err(), "no row holds the named upload");
    assert!(storage.get_character(world_id, "ghost").unwrap().is_none());
    assert!(storage.list_image_hashes().unwrap().is_empty());

    storage
        .create_character(world_id, &card_naming("real", &carried), &[carried.clone()])
        .unwrap();
    let refused = storage.update_character(world_id, &card_naming("real", &missing), &[]);
    assert!(refused.is_err());
    let card = storage.get_character(world_id, "real").unwrap().unwrap();
    assert_eq!(card.sheet.headshot_image, Some(carried.path()));
}
