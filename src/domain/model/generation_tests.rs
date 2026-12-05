use super::generation::{
    Generation, GenerationOrder, JobPlan, JobRequest, NextCall, PlanError, Place, StoryEnd,
};
use super::message::{Maker, Message, Swipe, SwipeAt};
use super::prompt_preset::PresetType;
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
    }
}

fn plan(request: JobRequest, tail: Tail) -> Result<JobPlan, PlanError> {
    JobPlan::for_request(&request, story_of(tail))
}

fn first_order(plan: Result<JobPlan, PlanError>) -> GenerationOrder {
    plan.expect("the request has a plan")
        .first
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

fn tail_ending_in(message_type: MessageType, kind: MessageKind) -> Tail {
    let mut last = Message::new(message_type, kind, swipe("last", state_in("room1", None)));
    last.id = 9;
    Tail {
        last,
        state_before_last: None,
        count: 2,
    }
}

#[test]
fn the_next_call_after_an_unanswered_input_is_a_continue() {
    let rows = [
        ("a typed Input", MessageKind::TypedInput),
        ("an Impersonate Input", MessageKind::ImpersonateInput),
    ];
    for (label, kind) in rows {
        let tail = tail_ending_in(MessageType::Input, kind);
        assert_eq!(
            NextCall::candidates(&tail),
            &[NextCall::Continue],
            "{label}"
        );
    }
}

#[test]
fn the_next_call_after_a_narration_is_a_new_input_or_an_impersonate() {
    let rows = [
        ("a Narration", MessageKind::Narration),
        (
            "an event Narration",
            MessageKind::EventNarration(event_record()),
        ),
    ];
    for (label, kind) in rows {
        let tail = tail_ending_in(MessageType::Narration, kind);
        assert_eq!(
            NextCall::candidates(&tail),
            &[NextCall::NarrationOfANewInput, NextCall::Impersonate],
            "{label}"
        );
    }
}

// docs/specs/story_memory.md: the write ahead plans the history cut of the next narrator
// call, so each next call plans the order that its request gets.
#[test]
fn each_next_call_has_the_order_of_its_request() {
    let after_a_narration = tail_ending_in(MessageType::Narration, MessageKind::Narration);
    let after_an_input = tail_ending_in(MessageType::Input, MessageKind::ImpersonateInput);
    let rows = [
        (
            NextCall::NarrationOfANewInput,
            JobRequest::Action("I look around.".to_string()),
            &after_a_narration,
        ),
        (
            NextCall::Impersonate,
            JobRequest::Impersonate(None),
            &after_a_narration,
        ),
        (
            NextCall::Continue,
            JobRequest::Action(String::new()),
            &after_an_input,
        ),
    ];
    for (call, request, tail) in rows {
        assert_eq!(
            call.order_after(tail),
            first_order(plan(request, tail.clone())),
            "{call:?}"
        );
    }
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
