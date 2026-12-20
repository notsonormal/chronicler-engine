use std::collections::{BTreeSet, HashSet};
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
use crate::domain::model::lorebook::{
    CharacterMode, EntryMode, LoadedEntries, LoadedEntryKey, LoreEntry, Lorebook,
};
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::movement::MovementState;
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::state::scene_state::SceneState;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::{
    ComparisonOperator, Encounters, Trigger, TriggerLoads, TriggerNarration, TriggerRequirement,
};
use crate::test_support::{
    analysis_report, configured_runner, make_test_job_deps, make_test_recorder_with_writer,
    seed_default_preset, test_connection, tx_token, ScriptedModel, TestCharacter, TestDataBuilder,
    TestMap,
};

fn seed_opening_narration(storage: &Storage, game_id: GameId, present: &[&str]) {
    seed_opening_narration_with_objective(storage, game_id, present, ObjectiveProgress::new());
}

fn seed_opening_narration_with_objective(
    storage: &Storage,
    game_id: GameId,
    present: &[&str],
    objectives: ObjectiveProgress,
) {
    let opening_state = SwipeState {
        movement: MovementState::at("room_1"),
        scene: SceneState {
            characters_present: present.iter().map(|id| (*id).to_string()).collect(),
        },
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record: None,
        loaded_entries: LoadedEntries::new(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives,
        narration_count: 0,
        nudge_first_shown: Default::default(),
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
        objective: None,
        after: None,
        nudge: None,
        every: None,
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
                &[],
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
            .narration("Carla shows the broken seal.")
            .after_narration(analysis_report(&["carla"], None))
            .event_narration("The trigger event describes the obsidian vault.")
            .after_narration(analysis_report(&["carla"], None))
            .event_narration("Revised event text without extra keywords.")
            .after_narration(analysis_report(&["carla"], None))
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

    assert_eq!(
        input_msg.swipes[0].state.loaded_entries.get(&katryn_key),
        Some(input_msg.id as i64)
    );
    assert_ne!(
        input_msg.swipes[0].state.loaded_entries.get(&katryn_key),
        Some(synthetic_id)
    );
    assert_eq!(
        narr_msg.swipes[0].state.loaded_entries.get(&seal_key),
        Some(narr_msg.id as i64)
    );
    assert_eq!(
        narr_msg.swipes[0].state.loaded_entries.get(&vault_key),
        Some(narr_msg.id as i64)
    );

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
            .get(&vault_key)
            .is_some(),
        "event narration state keeps trigger loads"
    );

    let retry_event = writer
        .accept(game_id, JobRequest::Retry(event_msg.id))
        .expect("retry event accepts");
    assert_eq!(Job::run_accepted(retry_event, &deps), JobEnd::Done);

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

#[test]
fn trigger_loads_reanchor_after_history_cut_for_one_shot_event_and_repeating_trigger() {
    use crate::domain::model::map::{MapDef, Overworld, Region};

    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool));
    seed_default_preset(&storage);

    let mut settings = AppSettings::default();
    let conn = settings
        .find_connection_mut("openrouter-gpt-4o-mini")
        .expect("default narration connection exists");
    conn.max_context_tokens = Some(1800);
    conn.max_history_tokens = Some(700);
    conn.max_output_tokens = Some(200);
    storage.save_settings(&settings).expect("settings save");

    let carla = TestCharacter::named("carla", "Carla");
    let mut katryn = TestCharacter::named("katryn", "Katryn");
    katryn.sheet.secrets = "Courier secret.".to_string();
    let map = MapDef {
        overworld: Overworld {
            id: "ow".to_string(),
            name: "World".to_string(),
            regions: vec![
                Region {
                    id: "mall".to_string(),
                    name: "Mall".to_string(),
                    rooms: vec![TestMap::room("fountain")],
                },
                Region {
                    id: "valley".to_string(),
                    name: "Valley".to_string(),
                    rooms: vec![TestMap::room("valley_road")],
                },
            ],
        },
    };
    let triggers = vec![
        Trigger {
            key: "katryn_event".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "Valley Encounter".to_string(),
                narration_prompt: "Someone steps onto the road ahead.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec!["katryn".to_string()],
                lore: vec![],
            },
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
        Trigger {
            key: "vault_repeat".to_string(),
            character_id: None,
            requirement: None,
            narration: None,
            repeat: true,
            room_id: None,
            region_id: Some("valley".to_string()),
            loads: TriggerLoads {
                characters: vec![],
                lore: vec!["vault".to_string()],
            },
            objective: None,
            after: None,
            nudge: None,
            every: None,
        },
    ];
    let lorebook = Lorebook {
        character_modes: vec![CharacterMode {
            character_id: "katryn".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["Katryn".to_string()],
        }],
        entries: vec![LoreEntry {
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
            text: "Hidden beneath the east hall.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["vault".to_string()],
        }],
    };
    let data = TestDataBuilder::default_test()
        .map(map)
        .characters(vec![carla, katryn])
        .room_character("carla")
        .triggers(triggers)
        .lorebook(lorebook)
        .build();
    let game_id = data.seed_into(&storage);

    let katryn_key = LoadedEntryKey::Character("katryn".to_string());
    let vault_key = LoadedEntryKey::Lore("vault".to_string());
    let mut base_state = SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &data.world.lorebook,
        &[],
        "fountain",
    );
    let opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        Swipe::new(
            "You stand by the quiet stone fountain.",
            Maker::WorldOpening,
            base_state.clone(),
        ),
    );
    base_state
        .loaded_entries
        .record_if_absent(katryn_key.clone(), 2);
    base_state
        .loaded_entries
        .record_if_absent(vault_key.clone(), 2);
    let filler = "The quiet corridor stretches onward past empty shutters. ".repeat(6);
    let mut msg2_id = 0u64;
    storage
        .transaction(game_id, tx_token(), |tx| {
            tx.insert_message_with_swipes(&opening)?;
            for idx in 2..=22u64 {
                let (msg_type, kind, maker, text) = if idx % 2 == 0 {
                    (
                        MessageType::Input,
                        MessageKind::TypedInput,
                        Maker::Player,
                        format!("Step {idx}: {filler}"),
                    )
                } else {
                    (
                        MessageType::Narration,
                        MessageKind::Narration,
                        Maker::Narrator,
                        format!("Scene {idx}: {filler}"),
                    )
                };
                let msg = Message::new(msg_type, kind, Swipe::new(text, maker, base_state.clone()));
                let id = tx.insert_message_with_swipes(&msg)?;
                if idx == 2 {
                    msg2_id = id;
                }
            }
            Ok(())
        })
        .expect("history seeds");

    let model = Arc::new(
        ScriptedModel::new()
            .failed(Role::StoryMemory)
            .optional()
            .failed(Role::StoryMemory)
            .optional()
            .failed(Role::StoryMemory)
            .optional()
            .failed(Role::StoryMemory)
            .optional()
            .failed(Role::StoryMemory)
            .optional()
            .failed(Role::StoryMemory)
            .optional()
            .narration("You walk out toward the valley road.")
            .after_narration(analysis_report(&[], Some("valley_road")))
            .event_narration("A figure steps out by the milestones.")
            .after_narration(analysis_report(&[], None)),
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
        .accept(game_id, JobRequest::Action("Walk north.".to_string()))
        .expect("action accepts");
    assert_eq!(Job::run_accepted(accepted, &deps), JobEnd::Done);

    let messages = storage.stories().messages(game_id).expect("messages read");
    let action_narr = &messages[messages.len() - 2];
    let event_narr = &messages[messages.len() - 1];
    assert!(action_narr.id > msg2_id);
    assert_eq!(
        action_narr.swipes[0].state.loaded_entries.get(&katryn_key),
        Some(action_narr.id as i64),
        "one-shot trigger firing after cut must re-anchor katryn at the analysed message"
    );
    assert_eq!(
        action_narr.swipes[0].state.loaded_entries.get(&vault_key),
        Some(action_narr.id as i64),
        "repeating trigger entering hold after cut must re-anchor vault at the analysed message"
    );
    assert!(
        action_narr.swipes[0]
            .state
            .held_by_repeating_triggers
            .contains(&vault_key)
    );
    assert_eq!(
        event_narr.swipes[0].state.loaded_entries.get(&katryn_key),
        Some(action_narr.id as i64),
    );

    let event_prompt = model
        .calls()
        .into_iter()
        .find(|call| call.role == Role::Trigger)
        .expect("event narration call recorded")
        .user_prompt();
    assert!(
        event_prompt.contains("<LoadedLore>") && event_prompt.contains("--- Katryn ---"),
        "event narration prompt must receive the one-shot trigger's re-anchored entry: {event_prompt}"
    );
    assert!(
        event_prompt.contains("--- Obsidian Vault ---"),
        "event narration prompt must also receive the repeating trigger's loaded entry: {event_prompt}"
    );
}

const OPTIONS_ANSWER: &str = "<Suggestion>Search the desk</Suggestion>\
<Suggestion>Question the guard</Suggestion><Suggestion>Leave the hall</Suggestion>";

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
            Ok(Arc::clone(&model) as Arc<dyn LlmProvider>)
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
        loaded_entries: LoadedEntries::default(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives: ObjectiveProgress::new(),
        narration_count: 0,
        nudge_first_shown: Default::default(),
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
                        origin: CardChangeOrigin::Person,
                        source_message: None,
                    },
                ],
            )?;
            Ok(())
        })
        .expect("opening message and card changes seed");

    let model = Arc::new(
        ScriptedModel::new()
            .turn("Carla hands over the estate ledger.")
            .options("<Suggestion>Thank Carla</Suggestion><Suggestion>Inspect the hall</Suggestion><Suggestion>Wait quietly</Suggestion>"),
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
        loaded_entries: LoadedEntries::default(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives: ObjectiveProgress::new(),
        narration_count: 0,
        nudge_first_shown: Default::default(),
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

#[test]
fn options_job_reads_story_memory_and_older_history_without_calling_memory_writer() {
    use crate::domain::model::memory_entry::MemoryEntry;
    use crate::domain::model::message::SwipeAt;

    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool));
    seed_default_preset(&storage);
    let mut settings = AppSettings::default();
    let mut conn = test_connection("conn-a", LlmBackendType::Mock);
    conn.max_context_tokens = Some(8_192);
    conn.max_history_tokens = Some(260);
    conn.max_output_tokens = Some(256);
    settings.connections = vec![conn];
    settings.narration_connection_id = "conn-a".to_string();
    settings.options_connection_id = Some("conn-a".to_string());
    storage.save_settings(&settings).expect("settings save");

    let data = TestDataBuilder::default_test().build();
    let game_id = data.seed_into(&storage);

    let state = SwipeState {
        movement: MovementState::at("room_1"),
        scene: SceneState {
            characters_present: vec![],
        },
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record: None,
        loaded_entries: LoadedEntries::default(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives: ObjectiveProgress::new(),
        narration_count: 0,
        nudge_first_shown: Default::default(),
    };
    storage
        .transaction(game_id, tx_token(), |tx| {
            let mut ids = Vec::new();
            for i in 1..=8 {
                let (message_type, kind, maker) = if i % 2 == 1 {
                    (
                        MessageType::Narration,
                        MessageKind::Narration,
                        Maker::Narrator,
                    )
                } else {
                    (MessageType::Input, MessageKind::TypedInput, Maker::Player)
                };
                let msg = Message::new(
                    message_type,
                    kind,
                    Swipe::new(
                        format!("History beat {i}: {}", "detail ".repeat(20)),
                        maker,
                        state.clone(),
                    ),
                );
                ids.push(tx.insert_message_with_swipes(&msg)?);
            }
            tx.insert_memory_entries(
                SwipeAt {
                    message: ids[7],
                    swipe: 0,
                },
                &[MemoryEntry {
                    from: ids[0],
                    to: ids[1],
                    time: "Dusk".to_string(),
                    place: "Mall".to_string(),
                    took_part: vec![],
                    others: vec![],
                    what_happened: "Beats one and two passed quietly.".to_string(),
                }],
            )?;
            Ok(())
        })
        .expect("story and memory entry seed");

    let model = Arc::new(ScriptedModel::new().options(
        "<Suggestion>Check the counter</Suggestion>\
         <Suggestion>Ask the clerk</Suggestion>\
         <Suggestion>Step outside</Suggestion>",
    ));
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
        .accept(game_id, JobRequest::Options(None))
        .expect("options accepts");
    assert_eq!(Job::run_accepted(accepted, &deps), JobEnd::Done);

    let calls = model.calls();
    assert_eq!(calls.len(), 1, "only Options runs, never StoryMemory");
    assert_eq!(calls[0].role, Role::Options);
    let user = calls[0].user_prompt();
    assert!(user.contains("<StoryMemory>"), "{user}");
    assert!(user.contains("Beats one and two passed quietly."), "{user}");
    assert!(
        !user.contains("History beat 2:"),
        "covered entries before the cut leave the history: {user}"
    );
    assert!(
        user.contains("History beat 3:") && user.contains("History beat 4:"),
        "Options holds history older than the last 4 and drops nothing uncovered: {user}"
    );
}

#[test]
fn test_objective_lead_in_shows_in_narration_event_and_options_and_not_impersonate() {
    use crate::domain::model::objective::Objective;

    let pool = DbPool::new(":memory:").expect("in-memory db opens");
    let storage = Arc::new(Storage::new_sqlite(pool));
    seed_default_preset(&storage);
    storage
        .save_settings(&AppSettings::default())
        .expect("settings save");

    let direction = "The storm presses against the shutters.";
    let lead_in = "Where the author wants the story to go next. It has not happened unless the story above shows it.";
    let expected_block = format!("<Objective>\n{lead_in}\n{direction}\n</Objective>");

    let data = TestDataBuilder::default_test()
        .objectives(vec![Objective {
            key: "arrive".to_string(),
            direction: direction.to_string(),
            done_when: None,
            done_by: None,
            needs: vec![],
            material: vec![],
        }])
        .trigger(Trigger {
            key: "knock".to_string(),
            character_id: None,
            requirement: None,
            narration: Some(TriggerNarration {
                name: "knock".to_string(),
                narration_prompt: "Someone knocks at the door.".to_string(),
            }),
            repeat: false,
            room_id: None,
            region_id: None,
            loads: TriggerLoads::default(),
            objective: Some("arrive".to_string()),
            after: None,
            nudge: None,
            every: None,
        })
        .build();
    let game_id = data.seed_into(&storage);
    seed_opening_narration_with_objective(
        &storage,
        game_id,
        &[],
        ObjectiveProgress::starting(&data.world.objectives, &[]),
    );

    let model = Arc::new(
        ScriptedModel::new()
            .narration("You look around.")
            .after_narration(analysis_report(&[], None))
            .event_narration("Someone knocks at the door.")
            .after_narration(analysis_report(&[], None))
            .options(OPTIONS_ANSWER)
            .narration("I step toward the door.")
            .after_narration(analysis_report(&[], None)),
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

    let action = writer
        .accept(game_id, JobRequest::Action("look around".to_string()))
        .expect("action accepts");
    assert_eq!(Job::run_accepted(action, &deps), JobEnd::Done);

    let options = writer
        .accept(game_id, JobRequest::Options(None))
        .expect("options accepts");
    assert_eq!(Job::run_accepted(options, &deps), JobEnd::Done);

    let impersonate = writer
        .accept(game_id, JobRequest::Impersonate(None))
        .expect("impersonate accepts");
    assert_eq!(Job::run_accepted(impersonate, &deps), JobEnd::Done);

    let calls = model.calls();
    let narrator_calls: Vec<_> = calls
        .iter()
        .filter(|call| call.role == Role::Narrator)
        .collect();
    assert_eq!(narrator_calls.len(), 2, "Narration and Impersonate ran");
    let narration_prompt = narrator_calls[0].user_prompt();
    let impersonate_prompt = narrator_calls[1].user_prompt();
    let event_prompt = calls
        .iter()
        .find(|call| call.role == Role::Trigger)
        .expect("event Narration call")
        .user_prompt();
    let options_prompt = calls
        .iter()
        .find(|call| call.role == Role::Options)
        .expect("Options call")
        .user_prompt();

    assert!(
        narration_prompt.contains(&expected_block),
        "{narration_prompt}"
    );
    assert!(event_prompt.contains(&expected_block), "{event_prompt}");
    assert!(options_prompt.contains(&expected_block), "{options_prompt}");
    assert!(
        !impersonate_prompt.contains("<Objective>") && !impersonate_prompt.contains(lead_in),
        "Impersonate must hold neither <Objective> nor its lead-in: {impersonate_prompt}"
    );
}
