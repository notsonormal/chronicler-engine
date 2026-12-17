use std::collections::{BTreeSet, HashSet};
use std::sync::Arc;

use super::job::{Job, JobEnd};
use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::storage::db::DbPool;
use crate::application::generation::gate::GameWriter;
use crate::domain::model::agent::Role;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::generation::JobRequest;
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook,
};
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::settings::AppSettings;
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::movement::MovementState;
use crate::domain::model::state::scene_state::SceneState;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::{
    ComparisonOperator, Encounters, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
};
use crate::test_support::{
    analysis_report, configured_runner, make_test_job_deps, make_test_recorder_with_writer,
    seed_default_preset, tx_token, ScriptedModel, TestCharacter, TestDataBuilder,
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

#[test]
fn save_text_resolves_real_sqlite_anchors_across_autoincrement_gap_continue_trigger_and_rollback() {
    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool));
    seed_default_preset(&storage);
    storage
        .save_settings(&AppSettings::default())
        .expect("settings save");

    let carla = TestCharacter::named("carla", "Carla");
    let mut katryn = TestCharacter::named("katryn", "Katryn");
    katryn.sheet.secrets = "Courier secret.".to_string();
    let mara = TestCharacter::named("mara", "Mara");
    let trigger = Trigger {
        key: "vault_event".to_string(),
        character_id: Some("carla".to_string()),
        requirement: Some(TriggerRequirement {
            operator: ComparisonOperator::Eq,
            threshold: 0,
        }),
        narration: Some(TriggerNarration {
            name: "Vault Revealed".to_string(),
            narration_prompt: "Show the vault.".to_string(),
        }),
        repeat: false,
        room_id: None,
        region_id: None,
        loads: TriggerLoads {
            characters: vec![],
            lore: vec!["vault".to_string()],
        },
    };
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            },
            CharacterMode {
                character_id: "mara".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Mara".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Hidden beneath the east hall.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
            LoreEntry {
                key: "seal".to_string(),
                name: "Broken Seal".to_string(),
                text: "Found on the wax letter.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["seal".to_string()],
            },
        ],
    };
    let data = TestDataBuilder::default_test()
        .characters(vec![carla, katryn, mara])
        .room_character("carla")
        .trigger(trigger)
        .lorebook(lorebook)
        .build();
    let game_id = data.seed_into(&storage);

    let opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new(
            "You stand at the estate gate.",
            Maker::WorldOpening,
            SwipeState::starting(
                None,
                &HashSet::new(),
                &HashSet::new(),
                &data.world.lorebook,
                "room_1",
            ),
        ),
    );
    let sacrificial = Message::new(
        MessageType::Input,
        MessageKind::TypedInput,
        Swipe::new(
            "Draft deleted earlier",
            Maker::Player,
            opening.swipes[0].state.clone(),
        ),
    );
    let (opening_id, gap_id) = storage
        .transaction(game_id, tx_token(), |tx| {
            let open_id = tx.insert_message_with_swipes(&opening)?;
            let temp_id = tx.insert_message_with_swipes(&sacrificial)?;
            tx.delete_message(temp_id)?;
            Ok((open_id, temp_id))
        })
        .expect("opening seeds and delete creates autoincrement gap");
    assert_eq!(gap_id, opening_id + 1);

    let model = Arc::new(
        ScriptedModel::new()
            // Turn 1: Action -> Narration (carla met -> fires vault_event) -> Event Narration
            .narration("Carla shows the broken seal.")
            .after_narration(analysis_report(&["carla"], None))
            .event_narration("The trigger event describes the obsidian vault.")
            .after_narration(analysis_report(&["carla"], None))
            // Turn 2: Retry of Event Narration -> different text without new match
            .event_narration("Revised event text without extra keywords.")
            .after_narration(analysis_report(&["carla"], None))
            // Turn 3: Guide (Continue) naming Mara
            .turn("Quiet footsteps echo down the hall."),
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

    let act = writer
        .accept(game_id, JobRequest::Action("Ask about Katryn.".to_string()))
        .expect("action accepts");
    assert_eq!(Job::run_accepted(act, &deps), JobEnd::Done);

    let messages = storage.stories().messages(game_id).expect("messages read");
    // [0]=opening(1), [1]=input(id > gap_id), [2]=narration, [3]=event_narration
    assert_eq!(messages.len(), 4);
    let input_msg = &messages[1];
    let narr_msg = &messages[2];
    let event_msg = &messages[3];
    let synthetic_id = (opening_id + 1) as i64;
    assert!(
        input_msg.id > gap_id,
        "autoincrement must jump past deleted gap {gap_id}: got {}",
        input_msg.id
    );

    let katryn_key = LoadedEntryKey::Character("katryn".to_string());
    let seal_key = LoadedEntryKey::Lore("seal".to_string());
    let vault_key = LoadedEntryKey::Lore("vault".to_string());

    // Never persisted synthetic tail.last.id + 1 (= gap_id): anchored at real input_msg.id.
    assert_eq!(
        input_msg.swipes[0].state.loaded_entries.get(&katryn_key),
        Some(input_msg.id as i64)
    );
    assert_ne!(
        input_msg.swipes[0].state.loaded_entries.get(&katryn_key),
        Some(synthetic_id)
    );
    // Narration scanned "seal" at narr_msg.id, and Trigger `loads` anchored "vault" at narr_msg.id via apply_at.
    assert_eq!(
        narr_msg.swipes[0].state.loaded_entries.get(&seal_key),
        Some(narr_msg.id as i64)
    );
    assert_eq!(
        narr_msg.swipes[0].state.loaded_entries.get(&vault_key),
        Some(narr_msg.id as i64)
    );

    // The Event Narration prompt BEFORE saving already included Obsidian Vault from Trigger.loads!
    let event_call = model
        .calls()
        .into_iter()
        .find(|c| c.role == Role::Trigger)
        .expect("event narration call recorded")
        .user_prompt();
    assert!(
        event_call.contains("--- Obsidian Vault ---\nHidden beneath the east hall."),
        "event narration must read trigger-loaded lore: {event_call}"
    );
    assert!(
        event_msg.swipes[0]
            .state
            .loaded_entries
            .contains_key(&vault_key),
        "event narration state keeps trigger loads"
    );

    // Retry of the Event message rolls back swipe 0's state (no leaks from future swipe) and keeps swipe 0 intact.
    let retry_event = writer
        .accept(game_id, JobRequest::Retry(event_msg.id))
        .expect("retry event accepts");
    assert_eq!(Job::run_accepted(retry_event, &deps), JobEnd::Done);

    // Continue with Guide scans guide text at order.start.message (= event_msg.id, NOT narration id).
    let guided = writer
        .accept(game_id, JobRequest::Guide("Bring in Mara.".to_string()))
        .expect("guide accepts");
    assert_eq!(Job::run_accepted(guided, &deps), JobEnd::Done);

    let after_guide = storage.stories().messages(game_id).expect("messages read");
    let after_guide_last = after_guide.last().expect("guided narration landed");
    assert_eq!(
        after_guide_last.swipes[0]
            .state
            .loaded_entries
            .get(&LoadedEntryKey::Character("mara".to_string())),
        Some(event_msg.id as i64),
        "Guide (no PendingInput) anchors keyed matches at order.start.message (event_msg.id)"
    );
}
