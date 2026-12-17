use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::{DeletedSeedKey, Storage};
use chronicler_engine::domain::model::map::{MapDef, Overworld};
use chronicler_engine::domain::model::world::WorldCard;
use chronicler_engine::error::EngineError;
use chronicler_engine::test_support::TestCharacter;

#[test]
fn test_delete_character_rolls_back_atomically_when_tombstone_write_fails() {
    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool.clone());
    let world_id = storage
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
        .unwrap();
    storage
        .seed_character(world_id, &TestCharacter::named("gabriella", "Gabriella"))
        .unwrap();

    pool.conn()
        .execute_batch(
            "CREATE TRIGGER fail_character_tombstone
             BEFORE INSERT ON deleted_seeds
             BEGIN
                 SELECT RAISE(ABORT, 'simulated tombstone failure');
             END;",
        )
        .unwrap();

    let err = storage
        .delete_character(world_id, "w", "gabriella")
        .unwrap_err();
    assert!(
        matches!(err, EngineError::Database { .. }),
        "expected database error when trigger aborts tombstone insert, got: {err:?}"
    );
    assert!(
        storage
            .get_character(world_id, "gabriella")
            .unwrap()
            .is_some(),
        "character row must stay in place when delete rolls back"
    );
    assert!(
        !storage
            .is_seed_deleted(DeletedSeedKey::Character {
                world_key: "w",
                character_key: "gabriella",
            })
            .unwrap(),
        "deleted_seeds must not record the key when delete rolls back"
    );
}
