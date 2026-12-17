use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::{DeletedSeedKey, Storage};
use chronicler_engine::domain::model::character::{CharacterSheet, PersonaCard};
use chronicler_engine::error::EngineError;

#[test]
fn test_delete_persona_rolls_back_atomically_when_tombstone_write_fails() {
    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool.clone());
    storage
        .seed_persona(
            "wanderer",
            None,
            &PersonaCard {
                key: "wanderer".to_string(),
                sheet: CharacterSheet {
                    name: "Wanderer".to_string(),
                    ..Default::default()
                },
                inventory: vec![],
                ..Default::default()
            },
        )
        .unwrap();

    pool.conn()
        .execute_batch(
            "CREATE TRIGGER fail_persona_tombstone
             BEFORE INSERT ON deleted_seeds
             BEGIN
                 SELECT RAISE(ABORT, 'simulated tombstone failure');
             END;",
        )
        .unwrap();

    let err = storage.delete_persona(None, "wanderer").unwrap_err();
    assert!(
        matches!(err, EngineError::Database { .. }),
        "expected database error when trigger aborts tombstone insert, got: {err:?}"
    );
    assert!(
        storage.get_persona("wanderer").unwrap().is_some(),
        "persona row must stay in place when delete rolls back"
    );
    assert!(
        !storage
            .is_seed_deleted(DeletedSeedKey::Persona("wanderer"))
            .unwrap(),
        "deleted_seeds must not record the key when delete rolls back"
    );
}
