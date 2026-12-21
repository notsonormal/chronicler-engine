use std::collections::BTreeSet;
use std::sync::Arc;

use crate::application::agents::objective_check::utils::orchestration::check_objectives;
use crate::application::agents::objective_check::utils::prompt::{
    askable_objectives, build_objective_check_question,
};
use crate::application::prompting::PromptAssembler;
use crate::domain::model::agent::{ObjectiveCheckHookInput, Role};
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::lorebook::LoadedEntries;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::objective::Objective;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::state::objective_progress::{ObjectiveProgress, ObjectiveState};
use crate::domain::model::template::TemplateVars;
use crate::test_support::fixtures::default_story_row;
use crate::test_support::prompt_scene::TestPromptScene;
use crate::test_support::{make_test_recorder, ScriptedModel};

fn objective(
    key: &str,
    direction: &str,
    done_when: Option<&str>,
    done_by: Option<&str>,
) -> Objective {
    objective_needing(key, direction, done_when, done_by, &[])
}

fn objective_needing(
    key: &str,
    direction: &str,
    done_when: Option<&str>,
    done_by: Option<&str>,
    needs: &[&str],
) -> Objective {
    Objective {
        key: key.to_string(),
        direction: direction.to_string(),
        done_when: done_when.map(str::to_string),
        done_by: done_by.map(str::to_string),
        needs: needs.iter().map(|need| (*need).to_string()).collect(),
        material: vec![],
    }
}

fn current_state() -> ObjectiveState {
    ObjectiveState::Current {
        narrations: 1,
        started_at: 0,
    }
}

fn done_state() -> ObjectiveState {
    ObjectiveState::Done {
        started_at: Some(0),
        ended_at: Some(1),
        quote: None,
    }
}

fn skipped_state() -> ObjectiveState {
    ObjectiveState::Skipped {
        started_at: Some(0),
        ended_at: 2,
    }
}

fn preset() -> PromptPreset {
    let raw = include_str!("../../../../../data/prompt_presets/objective_check/default.json");
    serde_json::from_str(raw).expect("built-in objective_check preset parses")
}

#[test]
fn built_in_preset_has_expected_type_and_world_placeholders() {
    let preset = preset();
    assert_eq!(preset.id, "objective_check_default");
    assert_eq!(preset.preset_type, PresetType::ObjectiveCheck);
    assert!(
        preset
            .instructions
            .as_deref()
            .unwrap_or("")
            .contains("{{story_frame}}")
    );
    assert!(
        preset
            .writing_style
            .as_deref()
            .unwrap_or("")
            .contains("{{writing_style}}")
    );
}

#[test]
fn askable_objectives_omits_ended_and_done_by_only_entries() {
    let objectives = vec![
        objective("done_obj", "Dir done", Some("Already done."), None),
        objective("skipped_obj", "Dir skipped", Some("Skipped."), None),
        objective("current_obj", "Dir current", Some("Current outcome."), None),
        objective_needing(
            "waiting_obj",
            "Dir waiting",
            Some("Waiting outcome."),
            None,
            &["current_obj"],
        ),
        objective("trigger_only", "Dir trigger", None, Some("some_trigger")),
        objective("final_none", "Dir final", None, None),
    ];
    let mut progress = ObjectiveProgress::new();
    progress.insert("done_obj".to_string(), done_state());
    progress.insert("skipped_obj".to_string(), skipped_state());
    progress.insert("current_obj".to_string(), current_state());
    progress.insert("waiting_obj".to_string(), ObjectiveState::Waiting);
    progress.insert("trigger_only".to_string(), ObjectiveState::Waiting);
    progress.insert("final_none".to_string(), ObjectiveState::Waiting);

    let keys: Vec<&str> = askable_objectives(&objectives, &progress)
        .into_iter()
        .map(|o| o.key.as_str())
        .collect();
    assert_eq!(keys, vec!["current_obj", "waiting_obj"]);
}

#[test]
fn askable_objectives_includes_current_and_immediate_next_across_single_and_multi_needs() {
    let objectives = vec![
        objective("done_dep", "Dir done", Some("Done."), None),
        objective("skipped_dep", "Dir skipped", Some("Skipped."), None),
        objective("current_obj", "Dir current", Some("Current."), None),
        objective_needing(
            "single_next",
            "Dir single",
            Some("Single next."),
            None,
            &["current_obj"],
        ),
        objective_needing(
            "multi_next",
            "Dir multi",
            Some("Multi next."),
            None,
            &["done_dep", "skipped_dep", "current_obj"],
        ),
        objective_needing(
            "two_hops",
            "Dir two hops",
            Some("Two hops."),
            None,
            &["single_next"],
        ),
    ];
    let mut progress = ObjectiveProgress::new();
    progress.insert("done_dep".to_string(), done_state());
    progress.insert("skipped_dep".to_string(), skipped_state());
    progress.insert("current_obj".to_string(), current_state());
    progress.insert("single_next".to_string(), ObjectiveState::Waiting);
    progress.insert("multi_next".to_string(), ObjectiveState::Waiting);
    progress.insert("two_hops".to_string(), ObjectiveState::Waiting);

    let keys: Vec<&str> = askable_objectives(&objectives, &progress)
        .into_iter()
        .map(|o| o.key.as_str())
        .collect();
    assert_eq!(keys, vec!["current_obj", "single_next", "multi_next"]);
}

#[test]
fn askable_objectives_blocks_waiting_behind_done_by_and_malformed_done_by() {
    let objectives = vec![
        objective("done_by_opening", "Dir open", None, Some("t_open")),
        objective_needing(
            "after_done_by",
            "Dir after",
            Some("After done_by."),
            None,
            &["done_by_opening"],
        ),
        objective(
            "both_set_current",
            "Dir both",
            Some("Both set."),
            Some("t_both"),
        ),
        objective_needing(
            "after_both_set",
            "Dir after both",
            Some("After both."),
            None,
            &["both_set_current"],
        ),
    ];
    let mut progress = ObjectiveProgress::new();
    progress.insert("done_by_opening".to_string(), current_state());
    progress.insert("after_done_by".to_string(), ObjectiveState::Waiting);
    progress.insert("both_set_current".to_string(), current_state());
    progress.insert("after_both_set".to_string(), ObjectiveState::Waiting);

    assert!(askable_objectives(&objectives, &progress).is_empty());

    // Single done_by opening also returns empty so the Job skips the Objective check call.
    let single_opening = vec![objectives[0].clone(), objectives[1].clone()];
    let mut single_progress = ObjectiveProgress::new();
    single_progress.insert("done_by_opening".to_string(), current_state());
    single_progress.insert("after_done_by".to_string(), ObjectiveState::Waiting);
    assert!(askable_objectives(&single_opening, &single_progress).is_empty());
}

#[test]
fn askable_objectives_excludes_waiting_with_missing_or_empty_needs() {
    let objectives = vec![
        objective("empty_needs_waiting", "Dir empty", Some("Empty."), None),
        objective_needing(
            "missing_dep_waiting",
            "Dir missing",
            Some("Missing."),
            None,
            &["does_not_exist"],
        ),
        objective("blank_done_when_current", "Dir blank", Some("   "), None),
    ];
    let mut progress = ObjectiveProgress::new();
    progress.insert("empty_needs_waiting".to_string(), ObjectiveState::Waiting);
    progress.insert("missing_dep_waiting".to_string(), ObjectiveState::Waiting);
    progress.insert("blank_done_when_current".to_string(), current_state());

    assert!(askable_objectives(&objectives, &progress).is_empty());
}

#[test]
fn askable_objectives_handles_parallel_branches_and_preserves_world_order() {
    let objectives = vec![
        objective("branch_a", "Dir A1", Some("A1 done."), None),
        objective("branch_b", "Dir B1", Some("B1 done."), None),
        objective_needing(
            "branch_b_next",
            "Dir B2",
            Some("B2 done."),
            None,
            &["branch_b"],
        ),
        objective_needing(
            "branch_a_next",
            "Dir A2",
            Some("A2 done."),
            None,
            &["branch_a"],
        ),
        objective_needing(
            "branch_a_far",
            "Dir A3",
            Some("A3 done."),
            None,
            &["branch_a_next"],
        ),
    ];
    let mut progress = ObjectiveProgress::new();
    progress.insert("branch_a".to_string(), current_state());
    progress.insert("branch_b".to_string(), current_state());
    progress.insert("branch_b_next".to_string(), ObjectiveState::Waiting);
    progress.insert("branch_a_next".to_string(), ObjectiveState::Waiting);
    progress.insert("branch_a_far".to_string(), ObjectiveState::Waiting);

    let keys: Vec<&str> = askable_objectives(&objectives, &progress)
        .into_iter()
        .map(|o| o.key.as_str())
        .collect();
    assert_eq!(
        keys,
        vec!["branch_a", "branch_b", "branch_b_next", "branch_a_next"]
    );
}

#[test]
fn prompt_places_question_after_history_omits_objective_direction_and_renders_world_blocks() {
    let mut scene = TestPromptScene::standard();
    scene.world.story_frame = "Taut thriller pacing.".to_string();
    scene.world.writing_style = "Spare noir sentences.".to_string();
    scene.world.objectives = vec![
        objective(
            "ended_obj",
            "SECRET_ENDED_DIR",
            Some("Ended sentence."),
            None,
        ),
        objective(
            "current_obj",
            "SECRET_CURRENT_DIR",
            Some("{{user}} escaped the mall."),
            None,
        ),
        objective_needing(
            "waiting_obj",
            "SECRET_WAITING_DIR",
            Some("Cassie is safe."),
            None,
            &["current_obj"],
        ),
        objective("trigger_only", "SECRET_TRIGGER_DIR", None, Some("t_end")),
    ];
    let mut progress = ObjectiveProgress::new();
    progress.insert("ended_obj".to_string(), done_state());
    progress.insert("current_obj".to_string(), current_state());
    progress.insert("waiting_obj".to_string(), ObjectiveState::Waiting);
    progress.insert("trigger_only".to_string(), ObjectiveState::Waiting);

    let history = vec![StoryRow {
        id: 1,
        text: "The rain hit the glass doors of the mall.".to_string(),
        message_type: MessageType::Narration,
        ..default_story_row(MessageType::Narration)
    }];
    let card_changes = CardChanges::default();
    let held = BTreeSet::new();
    let model = Arc::new(ScriptedModel::new().reply(
        Role::ObjectiveCheck,
        r#"[{"key":"current_obj","done":false,"quote":null}]"#,
    ));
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

    check_objectives(
        &input,
        &PromptAssembler,
        recorder.as_ref(),
        &preset(),
        &CallSettings::default(),
    );

    let call = model
        .calls()
        .into_iter()
        .next()
        .expect("one objective check call");
    let system = call.system_prompt();
    assert!(system.contains("<StoryFrame>\n    Taut thriller pacing.\n    </StoryFrame>"));

    let history_part = &call.parts[call.parts.len() - 2].text;
    assert!(history_part.contains("The rain hit the glass doors of the mall."));

    let trailing = &call.parts.last().expect("trailing user part").text;
    let style_pos = trailing
        .find("<WorldWritingStyle>\n    Spare noir sentences.\n    </WorldWritingStyle>")
        .expect("writing_style rendered");
    let question_pos = trailing
        .find("<ObjectiveCheck>")
        .expect("question block present");
    assert!(style_pos < question_pos);

    let question = &trailing[question_pos..];
    assert!(!trailing.contains("<Objective>"));
    assert!(!trailing.contains("SECRET_CURRENT_DIR"));
    assert!(!trailing.contains("SECRET_WAITING_DIR"));
    assert!(!question.contains("ended_obj"));
    assert!(!question.contains("trigger_only"));
    assert!(question.contains("current_obj"));
    assert!(question.contains(&format!("{} escaped the mall.", scene.persona.sheet.name)));
    assert!(question.contains("waiting_obj"));
    assert!(question.contains("Cassie is safe."));
}

#[test]
fn question_and_preset_require_recent_outcome_and_reject_speculation() {
    let obj = objective("k", "d", Some("Cassie is free."), None);
    let question = build_objective_check_question(&[&obj], &TemplateVars::new("Jake"));
    assert!(question.contains("<LatestMessage>"));
    assert!(question.contains("planned"));
    assert!(question.contains("promised"));
    assert!(question.contains("under way"));
    assert!(question.contains("refused"));
    assert!(question.contains("concrete target"));

    let instructions = preset().instructions.expect("built-in instructions");
    assert!(instructions.contains("<LatestMessage>"));
    assert!(instructions.contains("refused"));
    assert!(instructions.contains("concrete target"));
}
