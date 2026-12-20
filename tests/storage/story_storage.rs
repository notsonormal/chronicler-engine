use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::card_change::{
    CardChange, CardChangeField, CardChangeOrigin, CardChanges, CardTarget,
};
use chronicler_engine::domain::model::dock::{DockRecord, OptionsFailure};
use chronicler_engine::domain::model::game::{GameId, NewGame};
use chronicler_engine::domain::model::llm_message::LlmMessage;
use chronicler_engine::domain::model::message::{Maker, Message, Swipe, SwipeAt};
use chronicler_engine::domain::model::state::message_types::{MessageKind, MessageType};
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use chronicler_engine::error::EngineError;
use chronicler_engine::test_support::{
    llm_message, test_new_game, test_row_count, tx_token, TestSwipeState,
};

const WORLD_KEY: &str = "record_world";

fn new_game(name: &str) -> NewGame {
    test_new_game("Record World", WORLD_KEY, "record_persona", name)
}

fn state_in(room: &str) -> SwipeState {
    TestSwipeState::in_room(room)
}

fn swipe(text: &str) -> Swipe {
    Swipe::new(text, Maker::Narrator, state_in("room1"))
}

fn narration_swipe(text: &str, state: SwipeState) -> Swipe {
    Swipe::new(text, Maker::Narrator, state)
}

fn narration_message(text: &str) -> Message {
    Message::new(MessageType::Narration, MessageKind::Narration, swipe(text))
}

fn add_message(storage: &Storage, game: GameId, text: &str, room: &str) -> u64 {
    let mut message_id = 0;
    storage
        .transaction(game, tx_token(), |tx| {
            let message = narration_message(text);
            message_id = tx.insert_message(&message)?;
            tx.insert_swipe(
                SwipeAt {
                    message: message_id,
                    swipe: 0,
                },
                &narration_swipe(text, state_in(room)),
            )
        })
        .expect("the unit should succeed");
    message_id
}

fn game_with_message(storage: &Storage, name: &str, text: &str, room: &str) -> (GameId, u64) {
    let mut message_id = 0;
    let mut game_id = GameId(0);
    storage
        .transaction_new_game(&new_game(name), tx_token(), |new_game_id, tx| {
            game_id = new_game_id;
            let message = narration_message(text);
            message_id = tx.insert_message(&message)?;
            tx.insert_swipe(
                SwipeAt {
                    message: message_id,
                    swipe: 0,
                },
                &narration_swipe(text, state_in(room)),
            )
        })
        .expect("the create unit should succeed");
    (game_id, message_id)
}

fn game_without_messages(storage: &Storage, name: &str) -> GameId {
    storage
        .transaction_new_game(&new_game(name), tx_token(), |game_id, _tx| Ok(game_id))
        .expect("the create unit should succeed")
}

#[test]
fn a_write_to_another_game_message_is_refused() {
    let storage = chronicler_engine::test_support::empty_sqlite_storage();
    let (_game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    let other_game = game_without_messages(&storage, "Other");

    let result = storage.transaction(other_game, tx_token(), |tx| {
        tx.set_active_swipe(SwipeAt {
            message: message_id,
            swipe: 0,
        })
    });

    assert!(
        matches!(result, Err(EngineError::MessageNotFound(_))),
        "a write names its Game, so another Game's Message is refused"
    );
}

#[test]
fn tail_answers_the_state_of_the_active_swipe_of_the_message_before_the_last() {
    let storage = chronicler_engine::test_support::empty_sqlite_storage();
    let (game_id, first_id) = game_with_message(&storage, "Story", "first text", "room1");
    let second_swipe = SwipeAt {
        message: first_id,
        swipe: 1,
    };
    storage
        .transaction(game_id, tx_token(), |tx| {
            tx.insert_swipe(
                second_swipe,
                &narration_swipe("first text, swiped", state_in("room_swiped")),
            )?;
            tx.set_active_swipe(second_swipe)
        })
        .expect("the swipe unit should succeed");
    add_message(&storage, game_id, "second text", "room2");

    let tail = storage
        .stories()
        .tail(game_id)
        .expect("the story read should succeed")
        .expect("the story holds a Message");
    let (at, state) = tail
        .state_before_last
        .expect("the Message before the last carries its state");

    assert_eq!(
        at, second_swipe,
        "the state comes with the active Swipe, not Swipe 0"
    );
    assert_eq!(
        state.movement.current_room_id, "room_swiped",
        "the state before the last Message is the state of its active Swipe"
    );
}

#[test]
fn an_active_swipe_index_past_the_swipes_reads_as_the_first() {
    let storage = chronicler_engine::test_support::empty_sqlite_storage();
    let (game_id, message_id) = game_with_message(&storage, "Story", "first swipe", "room1");
    storage
        .transaction(game_id, tx_token(), |tx| {
            tx.set_active_swipe(SwipeAt {
                message: message_id,
                swipe: 99,
            })
        })
        .expect("the unit should succeed");

    let tail = storage
        .stories()
        .tail(game_id)
        .unwrap()
        .expect("the story holds a Message");

    assert_eq!(tail.last.text(), "first swipe");
    assert_eq!(tail.last.active_swipe_index, 0);
}

const SWIPE_STATE_WITH_GLOSSARY_KEYS: &str = r#"{
    "movement": {"current_room_id": "room1", "dynamic_rooms": {}},
    "scene": {"characters_present": ["character_1"]},
    "encounters": {"characters": {
        "character_1": {"times_met": 2, "currently_meeting": true}
    }},
    "fired_triggers": ["the_gate_opens"],
    "event_record": {
        "trigger_key": "the_gate_opens",
        "repeat": false,
        "header_name": "The gate opens",
        "direction": "the gate swings open"
    }
}"#;

#[test]
fn a_swipe_state_stored_with_the_glossary_keys_loads() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    pool.conn()
        .execute(
            "UPDATE message_swipes SET state = ?1 WHERE message_id = ?2 AND swipe_index = 0",
            rusqlite::params![SWIPE_STATE_WITH_GLOSSARY_KEYS, message_id as i64],
        )
        .expect("the state column should update");

    let state = storage
        .stories()
        .swipe_state(
            game_id,
            SwipeAt {
                message: message_id,
                swipe: 0,
            },
        )
        .expect("the state read should succeed")
        .expect("the Swipe holds a state");

    assert_eq!(state.movement.current_room_id, "room1");
    assert_eq!(
        state.scene.characters_present,
        vec!["character_1".to_string()]
    );
    assert_eq!(state.encounters.get_times_met("character_1"), 2);
    assert!(state.fired_triggers.contains("the_gate_opens"));
    assert!(state.encounters.is_currently_meeting("character_1"));
    let record = state.event_record.expect("the event record loads");
    assert_eq!(record.trigger_key, "the_gate_opens");
    assert_eq!(record.header_name, "The gate opens");
}

#[test]
fn a_swipe_state_stored_with_the_removed_story_memory_key_still_loads() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    let with_the_key = SWIPE_STATE_WITH_GLOSSARY_KEYS.replacen(
        '{',
        r#"{"story_memory": {"text": "Mara waits at the gate.", "covers_up_to": 40},"#,
        1,
    );
    pool.conn()
        .execute(
            "UPDATE message_swipes SET state = ?1 WHERE message_id = ?2 AND swipe_index = 0",
            rusqlite::params![with_the_key, message_id as i64],
        )
        .expect("the state column should update");

    let state = storage
        .stories()
        .swipe_state(
            game_id,
            SwipeAt {
                message: message_id,
                swipe: 0,
            },
        )
        .expect("the state read should succeed")
        .expect("the Swipe holds a state");

    assert_eq!(state.movement.current_room_id, "room1");
    assert_eq!(state.scene.characters_present.len(), 1);
}

#[test]
fn the_added_rooms_of_a_swipe_stored_as_dynamic_rooms_still_load() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    let with_a_dynamic_room = SWIPE_STATE_WITH_GLOSSARY_KEYS.replacen(
        r#""dynamic_rooms": {}"#,
        r#""dynamic_rooms": {"dynamic_1700000000": {"id": "dynamic_1700000000",
            "name": "Misty Glade", "description": "A place you have never seen before.",
            "exits": {}}}"#,
        1,
    );
    pool.conn()
        .execute(
            "UPDATE message_swipes SET state = ?1 WHERE message_id = ?2 AND swipe_index = 0",
            rusqlite::params![with_a_dynamic_room, message_id as i64],
        )
        .expect("the state column should update");

    let state = storage
        .stories()
        .swipe_state(
            game_id,
            SwipeAt {
                message: message_id,
                swipe: 0,
            },
        )
        .expect("the state read should succeed")
        .expect("the Swipe holds a state");

    assert_eq!(
        state.movement.added_rooms["dynamic_1700000000"].name,
        "Misty Glade"
    );
}

#[test]
fn a_swipe_state_is_written_with_the_glossary_keys() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    let at = SwipeAt {
        message: message_id,
        swipe: 0,
    };
    let state: SwipeState =
        serde_json::from_str(SWIPE_STATE_WITH_GLOSSARY_KEYS).expect("the glossary keys load");

    storage
        .transaction(game_id, tx_token(), |tx| tx.set_swipe_state(at, &state))
        .expect("the state update should succeed");

    let stored: serde_json::Value = pool
        .conn()
        .query_row(
            "SELECT state FROM message_swipes WHERE message_id = ?1 AND swipe_index = 0",
            rusqlite::params![message_id as i64],
            |row| row.get::<_, String>(0),
        )
        .map(|json| serde_json::from_str(&json).expect("the column holds JSON"))
        .expect("the state column should read");
    let expected: serde_json::Value =
        serde_json::from_str(SWIPE_STATE_WITH_GLOSSARY_KEYS).expect("the fixture is JSON");
    assert_eq!(stored, expected, "the stored keys do not change");
}

#[test]
fn a_dock_stored_in_the_notice_column_still_loads() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let game_id = game_without_messages(&storage, "Story");
    pool.conn()
        .execute(
            "INSERT OR REPLACE INTO game_docks (game_id, offered, notice) VALUES (?1, ?2, ?3)",
            rusqlite::params![
                game_id.0 as i64,
                r#"["Open the door"]"#,
                r#"{"reason":"the model wrote no option","raw":"a raw text"}"#,
            ],
        )
        .expect("the dock row should write");

    let dock = storage
        .docks()
        .get(game_id)
        .expect("the dock read should succeed")
        .expect("the Game holds a dock record");

    assert_eq!(dock.offered, vec!["Open the door".to_string()]);
    assert_eq!(
        dock.failure,
        Some(OptionsFailure {
            reason: "the model wrote no option".to_string(),
            raw: "a raw text".to_string(),
        })
    );
}

fn writer_scenario_change(character_id: &str, text: &str, source_message: u64) -> CardChange {
    CardChange {
        target: CardTarget::Character(character_id.to_string()),
        field: CardChangeField::Scenario,
        replaces: "arrived".to_string(),
        text: text.to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(source_message),
    }
}

#[test]
fn card_changes_track_active_swipe_retry_delete_and_person_edits() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, m1) = game_with_message(&storage, "Cards", "m1", "room1");
    let m2 = add_message(&storage, game_id, "m2", "room1");
    let first_change = writer_scenario_change("mara", "keeps the gate", m1);
    let swipe0_change = writer_scenario_change("mara", "guards the cellar", m1);
    let swipe1_change = CardChange {
        target: CardTarget::Persona,
        field: CardChangeField::Relationship {
            with: CardTarget::Character("mara".to_string()),
        },
        replaces: String::new(),
        text: "Julian trusts Mara.".to_string(),
        origin: CardChangeOrigin::Writer,
        source_message: Some(m1),
    };

    storage
        .transaction(game_id, tx_token(), |tx| {
            tx.insert_card_changes(
                SwipeAt {
                    message: m2,
                    swipe: 0,
                },
                &[first_change.clone(), swipe0_change.clone()],
            )
        })
        .expect("writer changes insert");

    // Person edit (swipe_id IS NULL) belongs to the Game and sits in causal creation order.
    pool.conn()
        .execute(
            "INSERT INTO card_changes \
             (game_id, swipe_id, position, origin, source_message, card_kind, card_character_id, \
              field, with_kind, with_character_id, replaces_text, new_text) \
             VALUES (?1, NULL, 0, 'person', NULL, 'character', 'mara', 'secrets', NULL, NULL, 'key', 'coin')",
            rusqlite::params![game_id.0 as i64],
        )
        .expect("person edit inserts");
    let person_edit = CardChange {
        target: CardTarget::Character("mara".to_string()),
        field: CardChangeField::Secrets,
        replaces: "key".to_string(),
        text: "coin".to_string(),
        origin: CardChangeOrigin::Person,
        source_message: None,
    };

    assert_eq!(
        storage.stories().card_changes(game_id, None).unwrap(),
        CardChanges::new(vec![
            first_change.clone(),
            swipe0_change.clone(),
            person_edit.clone(),
        ])
    );

    // Retry filter (`before = Some(m2)`) hides `m2` writer changes while keeping the person edit.
    assert_eq!(
        storage.stories().card_changes(game_id, Some(m2)).unwrap(),
        CardChanges::new(vec![person_edit.clone()])
    );

    // Adding Swipe 1 on `m2` and switching active swipe hides Swipe 0 changes; switching back restores them.
    storage
        .transaction(game_id, tx_token(), |tx| {
            let s1 = SwipeAt {
                message: m2,
                swipe: 1,
            };
            tx.insert_swipe(s1, &swipe("alt"))?;
            tx.insert_card_changes(s1, &[swipe1_change.clone()])?;
            tx.set_active_swipe(s1)
        })
        .expect("swipe 1 switches");

    assert_eq!(
        storage.stories().card_changes(game_id, None).unwrap(),
        CardChanges::new(vec![person_edit.clone(), swipe1_change.clone()])
    );

    storage
        .transaction(game_id, tx_token(), |tx| {
            tx.set_active_swipe(SwipeAt {
                message: m2,
                swipe: 0,
            })
        })
        .expect("switch back to swipe 0");
    assert_eq!(
        storage.stories().card_changes(game_id, None).unwrap(),
        CardChanges::new(vec![first_change, swipe0_change, person_edit.clone(),])
    );

    // Deleting Message `m2` cascades its Swipe-bound changes, leaving the Game's person edit.
    storage
        .transaction(game_id, tx_token(), |tx| tx.delete_message(m2))
        .expect("m2 deletes");
    assert_eq!(
        storage.stories().card_changes(game_id, None).unwrap(),
        CardChanges::new(vec![person_edit])
    );

    // Deleting the Game cascades the person edit too.
    storage
        .transaction(game_id, tx_token(), |tx| tx.delete_game())
        .expect("game deletes");
    let remaining: i64 = pool
        .conn()
        .query_row(
            "SELECT COUNT(*) FROM card_changes WHERE game_id = ?1",
            rusqlite::params![game_id.0 as i64],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(remaining, 0);
}

#[test]
fn a_delete_of_a_game_removes_its_messages_swipes_rewrites_dock_and_llm_messages() {
    let storage = Storage::new_in_memory();
    let mut game = GameId(0);
    let mut message = 0;
    storage
        .transaction_new_game(&new_game("Cascade"), tx_token(), |game_id, tx| {
            game = game_id;
            message = tx.insert_message(&narration_message("The gate opens."))?;
            tx.insert_swipe(
                SwipeAt { message, swipe: 0 },
                &narration_swipe("The gate opens.", state_in("room1")),
            )?;
            tx.add_rewrite_request(message, "Shorter")?;
            tx.add_draft(message, "Shorter text.")?;
            tx.put_dock(&DockRecord::default())?;
            Ok(())
        })
        .expect("the create unit should succeed");
    storage
        .save_llm_message(&LlmMessage {
            game: Some(game),
            ..llm_message("narrator", "cascade", None, 0)
        })
        .expect("the save lands");

    for (table, column, id, expected) in [
        ("messages", "game_id", game.0, 1),
        ("message_swipes", "message_id", message, 1),
        ("rewrite_rows", "message_id", message, 2),
        ("game_docks", "game_id", game.0, 1),
        ("llm_messages", "game_id", game.0, 1),
    ] {
        assert_eq!(
            test_row_count(&storage, table, column, id),
            expected,
            "{table} must hold the row before the delete"
        );
    }

    storage
        .transaction(game, tx_token(), |tx| tx.delete_game())
        .expect("the delete unit should succeed");

    for (table, column, id) in [
        ("messages", "game_id", game.0),
        ("message_swipes", "message_id", message),
        ("rewrite_rows", "message_id", message),
        ("game_docks", "game_id", game.0),
        ("llm_messages", "game_id", game.0),
    ] {
        assert_eq!(
            test_row_count(&storage, table, column, id),
            0,
            "{table} must hold no row of the deleted Game"
        );
    }
}

#[test]
fn loading_a_legacy_single_objective_swipe_state_returns_an_actionable_database_error() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Legacy", "Opening.", "room1");

    let legacy_json: String = pool
        .conn()
        .query_row(
            "SELECT json_set(state, '$.objective', json('{\"current\":{\"key\":\"a\",\"narrations\":1}}')) \
             FROM message_swipes WHERE message_id = ?1 AND swipe_index = 0",
            rusqlite::params![message_id as i64],
            |row| row.get(0),
        )
        .expect("json_set builds legacy swipe state");
    pool.conn()
        .execute(
            "UPDATE message_swipes SET state = ?1 WHERE message_id = ?2 AND swipe_index = 0",
            rusqlite::params![legacy_json, message_id as i64],
        )
        .expect("legacy state writes");

    let Err(window_err) = storage.stories().window(game_id, 10) else {
        panic!("window must refuse legacy SwipeState");
    };
    let swipe_err = storage
        .stories()
        .swipe_state(
            game_id,
            SwipeAt {
                message: message_id,
                swipe: 0,
            },
        )
        .expect_err("swipe_state must refuse legacy SwipeState");

    for err in [window_err, swipe_err] {
        assert!(
            matches!(err, EngineError::Database { .. }),
            "expected EngineError::Database, got {err:?}"
        );
        let message = err.to_string();
        assert!(
            message.contains("old single-objective swipe state format")
                && message.contains("start a new database"),
            "expected clear legacy format error, got: {message}"
        );
    }
}
