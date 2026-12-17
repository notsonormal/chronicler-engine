use std::collections::BTreeSet;
use std::sync::{Arc, Mutex};

use super::job::{Job, JobEnd};
use crate::adapters::driven::storage::{Storage, StorageCall};
use crate::adapters::driven::storage::db::DbPool;
use crate::application::generation::gate::GameWriter;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::ports::llm_provider::{LlmProvider, ProviderFactory};
use crate::domain::model::agent::Role;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::game::GameId;
use crate::domain::model::generation::JobRequest;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::movement::MovementState;
use crate::domain::model::state::scene_state::SceneState;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::Encounters;
use crate::test_support::{
    configured_runner, make_test_job_deps, make_test_recorder_with_writer, seed_default_preset,
    test_connection, tx_token, ScriptedModel, TestCharacter, TestDataBuilder,
};

fn seed_opening_narration(storage: &Storage, game_id: GameId, present: &[&str]) {
    let opening_state = SwipeState {
        movement: MovementState::at("room_1"),
        scene: SceneState {
            characters_present: present.iter().map(|id| (*id).to_string()).collect(),
        },
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record: None,
    };
    let opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new(
            "You arrive at the estate.",
            Maker::WorldOpening,
            opening_state,
        ),
    );
    storage
        .transaction(game_id, tx_token(), |tx| {
            tx.insert_message_with_swipes(&opening)
        })
        .expect("opening message seeds");
}

#[test]
fn narrator_prompt_reads_present_character_card_from_world_not_swipe_state() {
    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool.clone()));
    seed_default_preset(&storage);
    storage
        .save_settings(&AppSettings::default())
        .expect("settings save");

    let mut carla = TestCharacter::named("carla", "Carla");
    carla.sheet.description = "Old guard post at the east gate.".to_string();
    let data = TestDataBuilder::default_test()
        .characters(vec![carla])
        .room_character("carla")
        .build();
    let game_id = data.seed_into(&storage);

    seed_opening_narration(&storage, game_id, &["carla"]);

    let model = Arc::new(
        ScriptedModel::new()
            .turn("Carla glances over from her post.")
            .turn("Carla crosses the courtyard to greet you."),
    );
    let writer = GameWriter::new(Arc::clone(&storage));
    let recorder = make_test_recorder_with_writer(
        Arc::clone(&model) as _,
        Arc::clone(&storage),
        writer.clone(),
    );
    let deps = make_test_job_deps(
        Arc::clone(&storage),
        Arc::clone(&recorder),
        configured_runner(recorder),
    );

    let accepted = writer
        .accept(game_id, JobRequest::Action("look around".to_string()))
        .expect("first action accepts");
    assert_eq!(Job::run_accepted(accepted, &deps), JobEnd::Done);

    let first_prompt = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Narrator)
        .expect("first narrator call recorded")
        .user_prompt();
    assert!(
        first_prompt.contains("Old guard post at the east gate."),
        "first narration prompt must use Carla's initial World card text in <CharacterCards>: {first_prompt}"
    );
    assert!(
        first_prompt.contains("<CharactersPresent>Carla</CharactersPresent>"),
        "first narration prompt lists only the present Character's name: {first_prompt}"
    );

    let messages = storage.stories().messages(game_id).expect("messages read");
    let narration_id = messages.last().expect("action narration landed").id;

    pool.conn()
        .execute(
            "UPDATE characters SET description = ?1 WHERE key = 'carla'",
            ["Updated tower watch in the courtyard."],
        )
        .expect("character update lands");

    let retry = writer
        .accept(game_id, JobRequest::Retry(narration_id))
        .expect("retry accepts");
    assert_eq!(Job::run_accepted(retry, &deps), JobEnd::Done);

    let second_prompt = model
        .calls()
        .into_iter()
        .filter(|call| call.role == Role::Narrator)
        .next_back()
        .expect("retried narrator call recorded")
        .user_prompt();
    assert!(
        second_prompt.contains("Updated tower watch in the courtyard."),
        "retried narration prompt must read Carla's updated World card in <CharacterCards>: {second_prompt}"
    );
    assert!(
        second_prompt.contains("<CharactersPresent>Carla</CharactersPresent>"),
        "retried narration prompt lists only the present Character's name: {second_prompt}"
    );
    assert!(
        !second_prompt.contains("Old guard post at the east gate."),
        "retried narration prompt must not hold stale card text: {second_prompt}"
    );

    let view_present: Vec<CharacterCard> = storage
        .world_bundle_for(game_id.0)
        .expect("bundle loads")
        .view(
            &storage
                .stories()
                .messages(game_id)
                .unwrap()
                .first()
                .unwrap()
                .swipes[0]
                .state,
        )
        .present;
    assert_eq!(view_present.len(), 1);
    assert_eq!(
        view_present[0].sheet.description,
        "Updated tower watch in the courtyard."
    );
}

const OPTIONS_ANSWER: &str = "<suggestion>Search the desk</suggestion>\
<suggestion>Question the guard</suggestion><suggestion>Leave the hall</suggestion>";

fn two_connections_with_the_options_slot_on(options_connection_id: &str) -> AppSettings {
    let connection = |id: &str, model: &str| LlmConnection {
        model: model.to_string(),
        ..test_connection(id, LlmBackendType::Mock)
    };
    AppSettings {
        connections: vec![
            connection("conn-a", "model-a"),
            connection("conn-b", "model-b"),
        ],
        narration_connection_id: "conn-a".to_string(),
        quantifier_connection_id: "conn-a".to_string(),
        options_connection_id: Some(options_connection_id.to_string()),
        ..AppSettings::default()
    }
}

/// An edit of the Options slot that lands inside the Options Step, after its settings read and
/// before its model call, must not send the call to a Connection other than the one that sized
/// its prompt.
#[test]
fn a_model_call_is_sent_to_the_connection_that_sized_its_prompt() {
    let storage = Arc::new(Storage::new_in_memory());
    seed_default_preset(&storage);
    storage
        .save_settings(&two_connections_with_the_options_slot_on("conn-a"))
        .expect("settings save");
    let game_id = TestDataBuilder::default_test().build().seed_into(&storage);
    seed_opening_narration(&storage, game_id, &[]);

    let model = Arc::new(ScriptedModel::new().options(OPTIONS_ANSWER));
    let built_for = Arc::new(Mutex::new(Vec::<String>::new()));
    let factory: ProviderFactory = {
        let model = Arc::clone(&model);
        let built_for = Arc::clone(&built_for);
        Arc::new(move |connection: &LlmConnection| {
            built_for
                .lock()
                .expect("the connection list lock")
                .push(connection.id.clone());
            Arc::clone(&model) as Arc<dyn LlmProvider>
        })
    };
    let writer = GameWriter::new(Arc::clone(&storage));
    let save_storage = Arc::clone(&storage);
    let recorder = Arc::new(
        LlmCallRecorder::new(
            factory,
            Arc::new(move |message: &LlmMessage| save_storage.save_llm_message(message)),
        )
        .with_game_writer(writer.clone()),
    );
    let deps = make_test_job_deps(
        Arc::clone(&storage),
        Arc::clone(&recorder),
        configured_runner(recorder),
    );
    let accepted = writer
        .accept(game_id, JobRequest::Options(None))
        .expect("the Options request accepts");

    // The Options Step reads the Settings for its plan, then the story window, then calls.
    let pause = storage.pause_next(StorageCall::StoriesEntries);
    let end = std::thread::scope(|scope| {
        let job = scope.spawn(|| Job::run_accepted(accepted, &deps));
        assert!(
            pause.wait_entered(5000),
            "the Options Step reaches its story window read"
        );
        storage
            .save_settings(&two_connections_with_the_options_slot_on("conn-b"))
            .expect("the edit of the Options slot saves");
        pause.release();
        job.join().expect("the Job does not panic")
    });

    assert_eq!(end, JobEnd::Done);
    assert_eq!(
        *built_for.lock().expect("the connection list lock"),
        ["conn-a"],
        "the call goes to the Connection that the Step read for its prompt budget"
    );
    let calls = model.calls();
    assert_eq!(calls.len(), 1, "the Options Step makes one model call");
    assert_eq!(calls[0].settings.connection.id, "conn-a");
}
