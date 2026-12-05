use chronicler_engine::adapters::driven::storage::db::DbPool;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::dock::OptionsFailure;
use chronicler_engine::domain::model::game::{GameId, NewGame};
use chronicler_engine::domain::model::message::{Maker, Message, Swipe, SwipeAt};
use chronicler_engine::domain::model::memory_entry::MemoryEntry;
use chronicler_engine::domain::model::state::message_types::{MessageKind, MessageType};
use chronicler_engine::domain::model::state::movement::MovementState;
use chronicler_engine::domain::model::state::scene_state::SceneState;
use chronicler_engine::domain::model::state::swipe_state::SwipeState;
use chronicler_engine::domain::model::trigger::Encounters;
use chronicler_engine::error::EngineError;
use chronicler_engine::test_support::{test_new_game, tx_token};

const WORLD_KEY: &str = "record_world";

fn new_game(name: &str) -> NewGame {
    test_new_game(
        "Record World",
        WORLD_KEY,
        "record_persona",
        "Record Persona",
        name,
    )
}

fn state_in(room: &str) -> SwipeState {
    SwipeState {
        movement: MovementState {
            current_room_id: room.to_string(),
            dynamic_rooms: Default::default(),
        },
        scene: SceneState::default(),
        encounters: Encounters::default(),
        event_record: None,
    }
}

fn swipe(text: &str) -> Swipe {
    Swipe::new(text, Maker::Narrator, state_in("room1"))
}

fn narration_swipe(text: &str, state: SwipeState) -> Swipe {
    Swipe::new(text, Maker::Narrator, state)
}

/// The Message row only: its Swipes are written one by one.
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

const SWIPE_STATE_WITH_THE_OLD_KEYS: &str = r#"{
    "movement": {"current_room_id": "room1", "dynamic_rooms": {}},
    "scene": {"npcs_in_area": [
        {"id": "character_1", "name": "Carla", "description": "d", "personality": "p", "scenario": "s",
         "example_dialogue": "", "summary": null, "profile_image": null, "headshot_image": null,
         "inventory": [], "triggers": [], "relationships": []}
    ]},
    "npc_encounter_log": {"npcs": {
        "character_1": {"times_met": 2, "trigger_fired": {"0": true}, "currently_meeting": true}
    }},
    "trigger_context": {
        "trigger": {"npc_id": "character_1", "trigger_idx": 0, "trigger_name": "The gate opens", "trigger_repeat": false},
        "name": "The gate opens",
        "direction": "the gate swings open"
    }
}"#;

#[test]
fn a_swipe_state_stored_with_the_old_keys_still_loads() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    pool.conn()
        .execute(
            "UPDATE message_swipes SET state = ?1 WHERE message_id = ?2 AND swipe_index = 0",
            rusqlite::params![SWIPE_STATE_WITH_THE_OLD_KEYS, message_id as i64],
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
    assert_eq!(state.scene.characters_present[0].id, "character_1");
    assert_eq!(state.encounters.get_times_met("character_1"), 2);
    assert!(state.encounters.is_trigger_fired("character_1", 0));
    assert!(state.encounters.is_currently_meeting("character_1"));
    let record = state.event_record.expect("the event record loads");
    assert_eq!(record.trigger.character_id, "character_1");
    assert_eq!(record.header_name, "The gate opens");
}

#[test]
fn a_swipe_state_stored_with_the_removed_story_memory_key_still_loads() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    let with_the_key = SWIPE_STATE_WITH_THE_OLD_KEYS.replacen(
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
fn a_swipe_state_is_written_with_the_old_keys() {
    let pool = DbPool::new(":memory:").expect("in-memory db should open");
    let storage = Storage::new_sqlite(pool.clone());
    let (game_id, message_id) = game_with_message(&storage, "Story", "text", "room1");
    let at = SwipeAt {
        message: message_id,
        swipe: 0,
    };
    let state: SwipeState =
        serde_json::from_str(SWIPE_STATE_WITH_THE_OLD_KEYS).expect("the old keys load");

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
        serde_json::from_str(SWIPE_STATE_WITH_THE_OLD_KEYS).expect("the fixture is JSON");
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

fn memory_entry(from: u64, to: u64, place: &str) -> MemoryEntry {
    MemoryEntry {
        from,
        to,
        time: "Late evening".to_string(),
        place: place.to_string(),
        took_part: vec!["Mara".to_string(), "Julian".to_string()],
        others: vec!["The porter".to_string()],
        what_happened: format!("What happened at {place}."),
    }
}

fn write_memory_entries(storage: &Storage, game: GameId, at: SwipeAt, entries: &[MemoryEntry]) {
    storage
        .transaction(game, tx_token(), |tx| tx.insert_memory_entries(at, entries))
        .expect("the memory entry unit should succeed");
}

fn read_memory_entries(storage: &Storage, game: GameId, before: Option<u64>) -> Vec<MemoryEntry> {
    storage
        .stories()
        .memory_entries(game, before)
        .expect("the memory entry read should succeed")
        .entries()
        .to_vec()
}

#[test]
fn the_memory_entries_appended_to_a_saved_swipe_read_back_after_its_own() {
    let storage = chronicler_engine::test_support::empty_sqlite_storage();
    let (game_id, message) = game_with_message(&storage, "Story", "text", "room1");
    let at = SwipeAt { message, swipe: 0 };
    let entries = [
        memory_entry(1, 2, "The gate"),
        memory_entry(3, 4, "The hall"),
        memory_entry(5, 7, "The cellar"),
        memory_entry(8, 9, "The tower"),
    ];
    write_memory_entries(&storage, game_id, at, &entries[..2]);
    write_memory_entries(&storage, game_id, at, &entries[2..3]);
    write_memory_entries(&storage, game_id, at, &entries[3..]);

    assert_eq!(
        read_memory_entries(&storage, game_id, None),
        entries,
        "each append comes back whole, after the entries written before it"
    );
}
