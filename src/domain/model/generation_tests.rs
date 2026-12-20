use std::collections::BTreeSet;

use super::generation::{
    Generation, GenerationOrder, JobPlan, JobRequest, NextCall, OptionsRun, PlanError, Place,
    StoryEnd, StoryPlan,
};
use super::game::{GameSettings, PresetSelection};
use super::settings::{NarrativePerspective, NarrativeTense, NarratorMode};
use super::lorebook::LoadedEntries;
use super::message::{Maker, Message, Swipe, SwipeAt};
use super::prompt_preset::PresetType;
use super::rewrite::RewriteChat;
use super::state::message_types::{MessageKind, MessageType};
use super::state::movement::MovementState;
use super::state::scene_state::SceneState;
use super::state::swipe_state::SwipeState;
use super::state::event_record::EventRecord;
use super::tail::Tail;
use super::trigger::Encounters;

fn state_in(room: &str, event_record: Option<EventRecord>) -> SwipeState {
    SwipeState {
        movement: MovementState::at(room),
        scene: SceneState::default(),
        encounters: Encounters::default(),
        fired_triggers: BTreeSet::new(),
        event_record,
        loaded_entries: LoadedEntries::new(),
        held_by_repeating_triggers: BTreeSet::new(),
        objectives: crate::domain::model::state::objective_progress::ObjectiveProgress::new(),
        narration_count: 0,
        nudge_first_shown: Default::default(),
    }
}

fn event_record_repeating(repeat: bool) -> EventRecord {
    EventRecord {
        trigger_key: "the_gate_opens".to_string(),
        repeat,
        header_name: "The gate opens".to_string(),
        direction: "the gate swings open".to_string(),
    }
}

fn event_record() -> EventRecord {
    event_record_repeating(false)
}

fn swipe(text: &str, state: SwipeState) -> Swipe {
    Swipe::new(text, Maker::Narrator, state)
}

fn tail_of_the_opening() -> Tail {
    let mut opening = Message::new(
        MessageType::Narration,
        MessageKind::Narration,
        swipe("opening", state_in("room1", None)),
    );
    opening.id = 3;
    opening.swipes = vec![
        swipe("opening", state_in("room1", None)),
        swipe("retold", state_in("room2", None)),
    ];
    opening.active_swipe_index = 1;
    Tail {
        last: opening,
        state_before_last: None,
        count: 1,
    }
}

fn story_of(tail: Tail) -> StoryEnd {
    StoryEnd {
        tail: Some(tail),
        has_text: true,
        chat: RewriteChat::default(),
    }
}

fn settings_with_options(options_always_on: bool) -> GameSettings {
    GameSettings {
        narrator_mode: NarratorMode::Novel,
        narrative_perspective: NarrativePerspective::Third,
        narrative_tense: NarrativeTense::Past,
        presets: PresetSelection::new(
            "system",
            "quantifier",
            "objective_check",
            "impersonate",
            "options",
        ),
        options_always_on,
        authors_note: String::new(),
    }
}

fn plan(request: JobRequest, tail: Tail) -> Result<JobPlan, PlanError> {
    JobPlan::for_request(&request, story_of(tail), &settings_with_options(true))
}

fn first_order(plan: Result<JobPlan, PlanError>) -> GenerationOrder {
    plan.expect("the request has a plan")
        .first_order()
        .cloned()
        .expect("the plan has a generation")
}

#[test]
fn plan_retry_of_the_opening_applies_no_guide() {
    let mut tail = tail_of_the_opening();
    tail.last.swipes[1].guide_text = Some("go north".to_string());

    let order = first_order(plan(JobRequest::Retry(tail.last.id), tail));

    assert_eq!(order.generation, Generation::Narration { guide: None });
}

fn order_of(generation: Generation) -> GenerationOrder {
    GenerationOrder {
        generation,
        place: Place::NewMessage,
        start: SwipeAt {
            message: 1,
            swipe: 0,
        },
        chosen_room: None,
    }
}

#[test]
fn write_event_marks_one_shot() {
    let started_from = state_in("room1", Some(event_record()));

    let one_shot = order_of(Generation::Event(Box::new(event_record_repeating(false))))
        .write("text".to_string(), &started_from)
        .swipe
        .state;
    let repeating = order_of(Generation::Event(Box::new(event_record_repeating(true))))
        .write("text".to_string(), &started_from)
        .swipe
        .state;

    assert!(one_shot.event_record.is_none());
    assert!(one_shot.fired_triggers.contains("the_gate_opens"));
    assert!(repeating.event_record.is_none());
    assert!(
        !repeating.fired_triggers.contains("the_gate_opens"),
        "a repeating Trigger is not added to the fired set"
    );
}

#[test]
fn only_the_narration_of_a_new_input_takes_a_stand_in_input() {
    let rows = [
        (NextCall::NarrationOfANewInput, true, PresetType::System),
        (NextCall::Impersonate, false, PresetType::Impersonate),
        (NextCall::Continue, false, PresetType::System),
    ];
    for (call, takes_a_new_input, preset_type) in rows {
        assert_eq!(call.takes_a_new_input(), takes_a_new_input, "{call:?}");
        assert_eq!(call.preset_type(), preset_type, "{call:?}");
    }
}

#[test]
fn job_request_replaces_user_placeholder_in_options_direction() {
    assert_eq!(
        JobRequest::Options(Some("{{user}} asks {{system}}".to_string()))
            .with_user_placeholder_replaced("Julian"),
        JobRequest::Options(Some("Julian asks {{system}}".to_string()))
    );
    assert_eq!(
        JobRequest::Options(None).with_user_placeholder_replaced("Julian"),
        JobRequest::Options(None)
    );
}

#[test]
fn plan_options_carries_direction_and_refuses_empty_story() {
    let tail = tail_of_the_opening();
    let planned = plan(
        JobRequest::Options(Some("be cautious".to_string())),
        tail.clone(),
    )
    .expect("guided /options plans on a story with text");
    assert_eq!(
        planned,
        JobPlan::Story(StoryPlan {
            input: None,
            draft: None,
            first: None,
            options: OptionsRun::OnDemand(Some("be cautious".to_string())),
        })
    );

    let refused = JobPlan::for_request(
        &JobRequest::Options(Some("be cautious".to_string())),
        StoryEnd {
            tail: Some(tail),
            has_text: false,
            chat: RewriteChat::default(),
        },
        &settings_with_options(true),
    );
    assert_eq!(
        refused,
        Err(PlanError::BadRequest(
            "No scene to generate options for yet".to_string()
        ))
    );
}

#[test]
fn plan_guide_requires_non_empty_direction() {
    let tail = tail_of_the_opening();
    for blank in ["", "   "] {
        assert_eq!(
            plan(JobRequest::Guide(blank.to_string()), tail.clone()),
            Err(PlanError::BadRequest(
                "Enter a direction after /guide".to_string()
            )),
            "blank={blank:?}"
        );
    }

    let order = first_order(plan(JobRequest::Guide("look north".to_string()), tail));
    assert_eq!(
        order.generation,
        Generation::Narration {
            guide: Some("look north".to_string()),
        }
    );
}
