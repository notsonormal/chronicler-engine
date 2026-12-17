use std::collections::BTreeSet;
use std::sync::Arc;

use super::job::{Job, JobEnd};
use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::storage::db::DbPool;
use crate::application::generation::gate::GameWriter;
use crate::domain::model::agent::Role;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::generation::JobRequest;
use crate::domain::model::lorebook::LoadedEntries;
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::settings::AppSettings;
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::movement::MovementState;
use crate::domain::model::state::scene_state::SceneState;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::Encounters;
use crate::test_support::{
    configured_runner, make_test_job_deps, make_test_recorder_with_writer, seed_default_preset,
    tx_token, ScriptedModel, TestCharacter, TestDataBuilder,
};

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

    let opening_state = SwipeState {
        movement: MovementState::at("room_1"),
        scene: SceneState {
            characters_present: vec!["carla".to_string()],
        },
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record: None,
        loaded_entries: LoadedEntries::new(),
        held_by_repeating_triggers: BTreeSet::new(),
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
