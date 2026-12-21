use std::collections::BTreeSet;
use std::sync::Arc;

use crate::application::agents::objective_check::utils::orchestration::check_objectives;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::PromptAssembler;
use crate::domain::model::agent::{ObjectiveCheckHookInput, Role};
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::lorebook::LoadedEntries;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::objective::{CompletedObjective, Objective};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::state::objective_progress::{ObjectiveProgress, ObjectiveState};
use crate::test_support::fixtures::default_story_row;
use crate::test_support::prompt_scene::TestPromptScene;
use crate::test_support::{make_test_recorder, ScriptedModel};

fn sample_preset() -> PromptPreset {
    serde_json::from_str(include_str!(
        "../../../../data/prompt_presets/objective_check/default.json"
    ))
    .expect("built-in preset parses")
}

fn scene_with_objective() -> (TestPromptScene, ObjectiveProgress, Vec<StoryRow>) {
    let mut scene = TestPromptScene::standard();
    scene.world.objectives = vec![Objective {
        key: "cassie_free".to_string(),
        direction: "Move toward freeing Cassie.".to_string(),
        done_when: Some("Cassie is free.".to_string()),
        done_by: None,
        needs: vec![],
        material: vec![],
    }];
    let mut progress = ObjectiveProgress::new();
    progress.insert(
        "cassie_free".to_string(),
        ObjectiveState::Current {
            narrations: 1,
            started_at: 0,
        },
    );
    let history = vec![StoryRow {
        id: 1,
        text: "Cassie walked free into the alley.".to_string(),
        message_type: MessageType::Narration,
        ..default_story_row(MessageType::Narration)
    }];
    (scene, progress, history)
}

#[test]
fn skips_llm_call_when_no_objectives_qualify() {
    let mut scene = TestPromptScene::standard();
    scene.world.objectives = vec![Objective {
        key: "trigger_only".to_string(),
        direction: "Wait for trigger.".to_string(),
        done_when: None,
        done_by: Some("t".to_string()),
        needs: vec![],
        material: vec![],
    }];
    let mut progress = ObjectiveProgress::new();
    progress.insert(
        "trigger_only".to_string(),
        ObjectiveState::Current {
            narrations: 0,
            started_at: 0,
        },
    );
    let card_changes = CardChanges::default();
    let held = BTreeSet::new();
    let model = Arc::new(ScriptedModel::new());
    let recorder = make_test_recorder(Arc::clone(&model) as _);
    let input = ObjectiveCheckHookInput {
        world: &scene.world,
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
        room: scene.map.get_room_by_id("room_1").expect("room_1 exists"),
        all_characters: &scene.characters,
        characters_present: &scene.present,
        persona: &scene.persona,
        history: &[],
        memory_entries: MemoryEntries::none(),
        card_changes: &card_changes,
        loaded_entries: LoadedEntries::none(),
        held_by_repeating_triggers: &held,
        authors_note: "",
        objective_progress: &progress,
    };

    let result = check_objectives(
        &input,
        &PromptAssembler,
        &recorder,
        &sample_preset(),
        &CallSettings::default(),
    );

    assert!(result.done.is_empty());
    assert!(model.calls().is_empty());
}

#[test]
fn retries_once_after_unreadable_answer_and_records_call_kind() {
    let (scene, progress, history) = scene_with_objective();
    let card_changes = CardChanges::default();
    let held = BTreeSet::new();
    let model = Arc::new(
        ScriptedModel::new()
            .reply(Role::ObjectiveCheck, "Not JSON at all.")
            .reply(
                Role::ObjectiveCheck,
                r#"[{"key":"cassie_free","done":true,"quote":"Cassie walked free into the alley."}]"#,
            ),
    );
    let saved = Arc::new(std::sync::Mutex::new(Vec::new()));
    let provider: Arc<dyn crate::application::ports::llm_provider::LlmProvider> =
        Arc::clone(&model) as _;
    let saved_clone = Arc::clone(&saved);
    let recorder = LlmCallRecorder::new(
        Arc::new(move |_| Ok(Arc::clone(&provider))),
        Arc::new(move |message| {
            saved_clone
                .lock()
                .expect("saved lock")
                .push(message.clone());
            Ok(())
        }),
    );
    let input = ObjectiveCheckHookInput {
        world: &scene.world,
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
        room: scene.map.get_room_by_id("room_1").expect("room_1 exists"),
        all_characters: &scene.characters,
        characters_present: &scene.present,
        persona: &scene.persona,
        history: &history,
        memory_entries: MemoryEntries::none(),
        card_changes: &card_changes,
        loaded_entries: LoadedEntries::none(),
        held_by_repeating_triggers: &held,
        authors_note: "",
        objective_progress: &progress,
    };

    let result = check_objectives(
        &input,
        &PromptAssembler,
        &recorder,
        &sample_preset(),
        &CallSettings::default(),
    );

    assert_eq!(
        result.done,
        vec![CompletedObjective {
            key: "cassie_free".to_string(),
            quote: Some("Cassie walked free into the alley.".to_string()),
        }]
    );
    assert_eq!(model.calls().len(), 2);
    let rows = saved.lock().expect("saved lock");
    assert_eq!(rows.len(), 2);
    assert!(
        rows.iter()
            .all(|row| row.call_kind == Some(CallKind::ObjectiveCheck))
    );
    assert!(rows[0].error_message.is_some());
    assert!(rows[1].error_message.is_none());
}

#[test]
fn failed_or_refused_call_returns_empty_done_list() {
    let (scene, progress, history) = scene_with_objective();
    let card_changes = CardChanges::default();
    let held = BTreeSet::new();
    let model = Arc::new(
        ScriptedModel::new()
            .failed(Role::ObjectiveCheck)
            .failed(Role::ObjectiveCheck),
    );
    let recorder = make_test_recorder(Arc::clone(&model) as _);
    let input = ObjectiveCheckHookInput {
        world: &scene.world,
        narrative_perspective: Default::default(),
        narrative_tense: Default::default(),
        room: scene.map.get_room_by_id("room_1").expect("room_1 exists"),
        all_characters: &scene.characters,
        characters_present: &scene.present,
        persona: &scene.persona,
        history: &history,
        memory_entries: MemoryEntries::none(),
        card_changes: &card_changes,
        loaded_entries: LoadedEntries::none(),
        held_by_repeating_triggers: &held,
        authors_note: "",
        objective_progress: &progress,
    };

    let result = check_objectives(
        &input,
        &PromptAssembler,
        &recorder,
        &sample_preset(),
        &CallSettings::default(),
    );

    assert!(result.done.is_empty());
    assert_eq!(model.calls().len(), 2);
}
