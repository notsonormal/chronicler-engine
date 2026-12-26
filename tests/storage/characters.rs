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

#[test]
fn test_delete_character_deletes_owned_card_changes_in_world_keeps_partner_and_other_worlds() {
    use chronicler_engine::domain::model::card_change::{
        CardChange, CardChangeField, CardChangeOrigin, CardTarget,
    };
    use chronicler_engine::domain::model::message::{Maker, Message, Swipe, SwipeAt};
    use chronicler_engine::domain::model::state::message_types::{MessageKind, MessageType};
    use chronicler_engine::domain::model::state::movement::MovementState;
    use chronicler_engine::domain::model::state::scene_state::SceneState;
    use chronicler_engine::domain::model::state::swipe_state::SwipeState;
    use chronicler_engine::domain::model::trigger::Encounters;
    use chronicler_engine::test_support::{seed_game_row, test_new_game, tx_token, TestPersona};

    let pool = DbPool::new(":memory:").unwrap();
    let storage = Storage::new_sqlite(pool);
    let map = MapDef {
        overworld: Overworld {
            id: "m".to_string(),
            name: "Map".to_string(),
            regions: vec![],
        },
    };
    let persona = TestPersona::standard();
    storage.seed_persona(&persona.key, None, &persona).unwrap();

    let world_a = storage
        .seed_world(
            &WorldCard {
                key: "world_a".to_string(),
                name: "World A".to_string(),
                ..Default::default()
            },
            &map,
        )
        .unwrap();
    storage
        .seed_character(world_a, &TestCharacter::named("gabriella", "Gabriella"))
        .unwrap();
    storage
        .seed_character(world_a, &TestCharacter::named("carla", "Carla"))
        .unwrap();
    let game_a = seed_game_row(
        &storage,
        &test_new_game("World A", "world_a", &persona.key, "Game A"),
    );

    let world_b = storage
        .seed_world(
            &WorldCard {
                key: "world_b".to_string(),
                name: "World B".to_string(),
                ..Default::default()
            },
            &map,
        )
        .unwrap();
    storage
        .seed_character(world_b, &TestCharacter::named("gabriella", "Gabriella"))
        .unwrap();
    let game_b = seed_game_row(
        &storage,
        &test_new_game("World B", "world_b", &persona.key, "Game B"),
    );

    let opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new(
            "Opening.",
            Maker::WorldOpening,
            SwipeState {
                movement: MovementState::at("m"),
                scene: SceneState {
                    characters_present: vec![],
                },
                encounters: Encounters::default(),
                fired_triggers: std::collections::BTreeSet::new(),
                event_record: None,
                loaded_entries: Default::default(),
                held_by_repeating_triggers: Default::default(),
                objectives: Default::default(),
                narration_count: 0,
                nudge_first_shown: Default::default(),
            },
        ),
    );

    let gabriella_owned = CardChange {
        target: CardTarget::Character("gabriella".to_string()),
        field: CardChangeField::Scenario,
        replaces: "Test scenario.".to_string(),
        text: "Gabriella left.".to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(1),
    };
    let carla_partner = CardChange {
        target: CardTarget::Character("carla".to_string()),
        field: CardChangeField::Relationship {
            with: CardTarget::Character("gabriella".to_string()),
        },
        replaces: String::new(),
        text: "Carla distrusts Gabriella.".to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(1),
    };
    let persona_partner = CardChange {
        target: CardTarget::Persona,
        field: CardChangeField::Relationship {
            with: CardTarget::Character("gabriella".to_string()),
        },
        replaces: String::new(),
        text: "Player remembers Gabriella.".to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(1),
    };

    storage
        .transaction(game_a, tx_token(), |tx| {
            let msg_id = tx.insert_message_with_swipes(&opening)?;
            tx.insert_card_changes(
                SwipeAt {
                    message: msg_id,
                    swipe: 0,
                },
                &[
                    gabriella_owned.clone(),
                    carla_partner.clone(),
                    persona_partner.clone(),
                ],
            )
        })
        .unwrap();

    storage
        .transaction(game_b, tx_token(), |tx| {
            let msg_id = tx.insert_message_with_swipes(&opening)?;
            tx.insert_card_changes(
                SwipeAt {
                    message: msg_id,
                    swipe: 0,
                },
                std::slice::from_ref(&gabriella_owned),
            )
        })
        .unwrap();

    assert!(
        storage
            .delete_character(world_a, "world_a", "gabriella")
            .unwrap()
    );

    let remaining_a = storage.stories().card_changes(game_a, None).unwrap();
    assert_eq!(remaining_a.changes(), &[carla_partner, persona_partner]);

    let remaining_b = storage.stories().card_changes(game_b, None).unwrap();
    assert_eq!(remaining_b.changes(), &[gabriella_owned]);
}
