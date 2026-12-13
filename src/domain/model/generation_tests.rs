use super::agent::Kind;
use super::generation::{
    DraftOrder, Generation, GenerationOrder, JobPlan, JobRequest, NextCall, PlanError, Place,
    StoryEnd, StoryPlan,
};
use super::message::{Maker, Message, Swipe, SwipeAt};
use super::prompt_preset::PresetType;
use super::rewrite::{ChatRequest, Draft, DraftOf, RewriteChat, UsedDraft};
use super::state::generation_status::Step;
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

fn chat_with_drafts() -> RewriteChat {
    RewriteChat {
        requests: vec![ChatRequest {
            id: 1,
            text: "Make it longer".to_string(),
            drafts: vec![
                Draft {
                    id: 2,
                    text: "Draft one.".to_string(),
                    used: true,
                },
                Draft {
                    id: 3,
                    text: "Draft two.".to_string(),
                    used: false,
                },
            ],
            shown: Some(1),
        }],
    }
}

fn plan_with_chat(request: JobRequest, chat: RewriteChat) -> Result<JobPlan, PlanError> {
    JobPlan::for_request(
        &request,
        StoryEnd {
            chat,
            ..story_of(tail_of_the_opening())
        },
    )
}

fn rewrite(message: u64, request: Option<&str>) -> JobRequest {
    JobRequest::Rewrite {
        message,
        request: request.map(str::to_string),
    }
}

#[test]
fn a_request_plans_a_draft_job_that_starts_as_a_retry_of_the_last_message() {
    let tail = tail_of_the_opening();
    let retry = first_order(plan(JobRequest::Retry(tail.last.id), tail.clone()));

    let planned = plan(rewrite(tail.last.id, Some("Shorter")), tail);

    assert_eq!(
        planned,
        Ok(JobPlan::Draft(DraftOrder {
            message: 3,
            order: retry,
            of: DraftOf::Narration,
            request: Some("Shorter".to_string()),
        }))
    );
}

#[test]
fn another_draft_of_the_last_request_saves_no_request() {
    let planned = plan_with_chat(rewrite(3, None), chat_with_drafts());

    let Ok(JobPlan::Draft(order)) = planned else {
        panic!("another Draft plans a Draft Job: {planned:?}");
    };
    assert_eq!(order.request, None);
}

#[test]
fn a_message_that_is_not_the_last_one_refuses_before_the_chat_checks() {
    for request in [
        rewrite(2, Some("  ")),
        rewrite(2, None),
        JobRequest::UseDraft {
            message: 2,
            draft: 99,
        },
    ] {
        assert_eq!(
            plan_with_chat(request.clone(), RewriteChat::default()),
            Err(PlanError::LastMessageChanged),
            "{request:?}"
        );
        assert_eq!(
            JobPlan::for_request(
                &request,
                StoryEnd {
                    tail: None,
                    has_text: false,
                    chat: RewriteChat::default(),
                }
            ),
            Err(PlanError::LastMessageChanged),
            "a story with no Message: {request:?}"
        );
    }
}

#[test]
fn a_use_plans_a_retry_whose_text_is_the_draft() {
    let tail = tail_of_the_opening();
    let retry = first_order(plan(JobRequest::Retry(tail.last.id), tail));

    let planned = plan_with_chat(
        JobRequest::UseDraft {
            message: 3,
            draft: 3,
        },
        chat_with_drafts(),
    );

    let Ok(JobPlan::Story(StoryPlan {
        input,
        draft,
        first,
        ..
    })) = planned
    else {
        panic!("a use plans a story Job: {planned:?}");
    };
    assert_eq!(input, None);
    assert_eq!(
        draft,
        Some(UsedDraft {
            id: 3,
            text: "Draft two.".to_string(),
        })
    );
    assert_eq!(first, Some(retry));
}

#[test]
fn the_first_step_of_a_draft_job_writes_the_draft_and_a_use_starts_at_the_quantifier() {
    let draft_job = plan_with_chat(rewrite(3, Some("Shorter")), RewriteChat::default()).unwrap();
    let use_job = plan_with_chat(
        JobRequest::UseDraft {
            message: 3,
            draft: 3,
        },
        chat_with_drafts(),
    )
    .unwrap();
    let retry = plan(JobRequest::Retry(3), tail_of_the_opening()).unwrap();

    assert_eq!(draft_job.first_step(), Step::WritingDraft);
    assert_eq!(draft_job.first_kind(), Some(Kind::Draft));
    assert_eq!(use_job.first_step(), Step::Quantifying);
    assert_eq!(retry.first_step(), Step::Narrating);
}
