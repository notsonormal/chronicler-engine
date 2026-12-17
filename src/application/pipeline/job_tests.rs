use std::collections::BTreeSet;
use std::sync::Arc;

use super::job::{Job, JobEnd};
use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::storage::db::DbPool;
use crate::application::generation::gate::GameWriter;
use crate::domain::model::agent::Role;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::generation::JobRequest;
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

#[test]
fn quantifier_and_options_calls_apply_stored_card_changes_over_world_and_persona_cards() {
    use crate::domain::model::card_change::{CardChange, CardChangeField, CardChangeOrigin, CardTarget};
    use crate::domain::model::message::SwipeAt;

    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool));
    seed_default_preset(&storage);
    storage
        .save_settings(&AppSettings::default())
        .expect("settings save");

    let mut carla = TestCharacter::named("carla", "Carla");
    carla.sheet.description =
        "Carla is the gate guard.\n\nAppearance: Sharp eyes, dark coat.".to_string();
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
    };
    let opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new("You arrive.", Maker::WorldOpening, opening_state),
    );
    storage
        .transaction(game_id, tx_token(), |tx| {
            let id = tx.insert_message_with_swipes(&opening)?;
            tx.insert_card_changes(
                SwipeAt {
                    message: id,
                    swipe: 0,
                },
                &[
                    CardChange {
                        target: CardTarget::Character("carla".to_string()),
                        field: CardChangeField::Role,
                        replaces: "gate guard".to_string(),
                        text: "estate steward".to_string(),
                        origin: CardChangeOrigin::Writer,
                        source_message: Some(id),
                    },
                    CardChange {
                        target: CardTarget::Persona,
                        field: CardChangeField::Relationship {
                            with: CardTarget::Character("carla".to_string()),
                        },
                        replaces: String::new(),
                        text: "Test Player trusts Carla implicitly.".to_string(),
                        origin: CardChangeOrigin::Writer,
                        source_message: Some(id),
                    },
                ],
            )?;
            Ok(())
        })
        .expect("opening message and card changes seed");

    let model = Arc::new(
        ScriptedModel::new()
            .turn("Carla hands over the estate ledger.")
            .options("<suggestion>Thank Carla</suggestion><suggestion>Inspect the hall</suggestion><suggestion>Wait quietly</suggestion>"),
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
        .accept(
            game_id,
            JobRequest::Action("ask about the keys".to_string()),
        )
        .expect("action accepts");
    assert_eq!(Job::run_accepted(accepted, &deps), JobEnd::Done);

    let accepted_options = writer
        .accept(game_id, JobRequest::Options(None))
        .expect("options accepts");
    assert_eq!(Job::run_accepted(accepted_options, &deps), JobEnd::Done);

    let calls = model.calls();
    let quantifier_user = calls
        .iter()
        .find(|call| call.role == Role::Quantifier)
        .expect("quantifier call")
        .user_prompt();
    assert!(
        quantifier_user.contains("Carla is the estate steward."),
        "quantifier sees updated role in description: {quantifier_user}"
    );
    let options_user = calls
        .iter()
        .find(|call| call.role == Role::Options)
        .expect("options call")
        .user_prompt();
    assert!(
        options_user.contains("Relationships:\n- Carla: Test Player trusts Carla implicitly."),
        "options sees Persona relationships: {options_user}"
    );
}

#[test]
fn test_quantifier_sees_role_change_copied_on_used_draft() {
    use crate::domain::model::card_change::{CardChange, CardChangeField, CardChangeOrigin, CardTarget};
    use crate::domain::model::message::SwipeAt;
    use crate::test_support::analysis_report;

    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool));
    seed_default_preset(&storage);
    storage
        .save_settings(&AppSettings::default())
        .expect("settings save");

    let mut carla = TestCharacter::named("carla", "Carla");
    carla.sheet.description =
        "Carla is the gate guard.\n\nAppearance: Sharp eyes, dark coat.".to_string();
    let data = TestDataBuilder::default_test()
        .characters(vec![carla])
        .room_character("carla")
        .build();
    let game_id = data.seed_into(&storage);

    let state = SwipeState {
        movement: MovementState::at("room_1"),
        scene: SceneState {
            characters_present: vec!["carla".to_string()],
        },
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record: None,
    };
    let opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new("You arrive.", Maker::WorldOpening, state.clone()),
    );
    let second = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new("Carla locks the gate.", Maker::Narrator, state),
    );
    let (second_id, draft_id) = storage
        .transaction(game_id, tx_token(), |tx| {
            let first_id = tx.insert_message_with_swipes(&opening)?;
            let second_id = tx.insert_message_with_swipes(&second)?;
            tx.insert_card_changes(
                SwipeAt {
                    message: second_id,
                    swipe: 0,
                },
                &[CardChange {
                    target: CardTarget::Character("carla".to_string()),
                    field: CardChangeField::Role,
                    replaces: "gate guard".to_string(),
                    text: "estate steward".to_string(),
                    origin: CardChangeOrigin::Writer,
                    source_message: Some(first_id),
                }],
            )?;
            tx.add_rewrite_request(second_id, "Shorter")?;
            let draft_id = tx.add_draft(second_id, "Carla enters the hall.")?;
            Ok((second_id, draft_id))
        })
        .expect("messages, card change, and draft seed");

    let model = Arc::new(ScriptedModel::new().after_narration(analysis_report(&["Carla"], None)));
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
        .accept(
            game_id,
            JobRequest::UseDraft {
                message: second_id,
                draft: draft_id,
            },
        )
        .expect("use_draft accepts");
    assert_eq!(Job::run_accepted(accepted, &deps), JobEnd::Done);

    let quantifier_user = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Quantifier)
        .expect("quantifier call")
        .user_prompt();
    assert!(
        quantifier_user.contains("Carla is the estate steward."),
        "quantifier sees role change copied onto UseDraft swipe: {quantifier_user}"
    );
}
