use super::generation::{
    Generation, GenerationOrder, JobPlan, JobRequest, NextCall, PlanError, Place, StoryEnd,
};
use super::message::{Maker, Message, Swipe, SwipeAt};
use super::prompt_preset::PresetType;
use super::rewrite::RewriteChat;
use super::state::message_types::{MessageKind, MessageType};
use super::state::movement::MovementState;
use super::state::scene_state::SceneState;
use super::state::swipe_state::SwipeState;
use super::state::event_record::{EventRecord, TriggerRef};
use super::tail::Tail;
use super::trigger::Encounters;

fn state_in(room: &str, event_record: Option<EventRecord>) -> SwipeState {
    SwipeState {
        movement: MovementState {
            current_room_id: room.to_string(),
            dynamic_rooms: Default::default(),
        },
        scene: SceneState::default(),
        encounters: Encounters::default(),
        event_record,
    }
}

fn event_record_repeating(repeat: bool) -> EventRecord {
    EventRecord {
        trigger: TriggerRef {
            character_id: "character_1".to_string(),
            trigger_idx: 0,
            trigger_name: "The gate opens".to_string(),
            trigger_repeat: repeat,
        },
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

fn plan(request: JobRequest, tail: Tail) -> Result<JobPlan, PlanError> {
    JobPlan::for_request(&request, story_of(tail))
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
    }
}

#[test]
fn write_event_marks_one_shot() {
    let started_from = state_in("room1", Some(event_record()));

    let one_shot = order_of(Generation::Event(event_record_repeating(false)))
        .write("text".to_string(), &started_from)
        .swipe
        .state;
    let repeating = order_of(Generation::Event(event_record_repeating(true)))
        .write("text".to_string(), &started_from)
        .swipe
        .state;

    assert!(one_shot.event_record.is_none());
    assert!(one_shot.encounters.is_trigger_fired("character_1", 0));
    assert!(repeating.event_record.is_none());
    assert!(
        !repeating.encounters.is_trigger_fired("character_1", 0),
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
