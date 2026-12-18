use std::collections::HashSet;

use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::message::{Maker, Message, Swipe, SwipeAt};
use crate::domain::model::state::event_record::EventRecord;
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::tail::{LastMessageRefusal, Tail};

fn state() -> SwipeState {
    SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &Lorebook::default(),
        &[],
        "hall",
    )
}

fn opening_of(makers: &[Maker], active_swipe_index: usize) -> Tail {
    let swipes = makers
        .iter()
        .map(|maker| Swipe::new("", *maker, state()))
        .collect();
    Tail {
        last: Message::with_swipes(
            MessageType::Narration,
            MessageKind::Narration,
            swipes,
            active_swipe_index,
        ),
        state_before_last: None,
        count: 1,
    }
}

#[test]
fn a_story_of_its_opening_starts_from_the_nearest_world_swipe_before_the_active_one() {
    let tail = opening_of(
        &[Maker::WorldOpening, Maker::WorldOpening, Maker::Narrator],
        2,
    );

    assert_eq!(
        tail.start_at().swipe,
        1,
        "a Retry after a Retry starts from the nearest World-written Swipe at or before it"
    );
}

fn story_ending_in(
    kind: MessageKind,
    message_type: MessageType,
    swipes: usize,
    count: usize,
) -> Tail {
    Tail {
        last: Message {
            id: 9,
            message_type,
            kind,
            timestamp: chrono::Utc::now(),
            active_swipe_index: 0,
            swipes: (0..swipes)
                .map(|_| Swipe::new("", Maker::Narrator, state()))
                .collect(),
        },
        state_before_last: None,
        count,
    }
}

#[test]
fn only_a_story_of_two_messages_or_more_lets_its_last_message_go() {
    let two = story_ending_in(MessageKind::Narration, MessageType::Narration, 1, 2);
    let one = story_ending_in(MessageKind::Narration, MessageType::Narration, 1, 1);

    assert_eq!(two.accept_delete(9), Ok(()));
    assert_eq!(
        one.accept_delete(9),
        Err(LastMessageRefusal::StoryKeepsItsLastMessage)
    );
    assert_eq!(two.accept_delete(8), Err(LastMessageRefusal::Changed));
    assert!(two.controls().can_delete);
    assert!(!one.controls().can_delete);
}

#[test]
fn a_switch_names_the_last_message_and_a_swipe_that_it_holds() {
    let tail = story_ending_in(MessageKind::Narration, MessageType::Narration, 3, 2);

    assert_eq!(
        tail.accept_switch(9, 2),
        Ok(SwipeAt {
            message: 9,
            swipe: 2
        })
    );
    assert_eq!(
        tail.accept_switch(9, 3),
        Err(LastMessageRefusal::SwipeOutOfBounds)
    );
    assert_eq!(tail.accept_switch(8, 0), Err(LastMessageRefusal::Changed));
}

#[test]
fn a_story_with_no_message_holds_none_that_a_request_names() {
    assert_eq!(
        Tail::of_last_named(None, 9).map(|_| ()),
        Err(LastMessageRefusal::Changed)
    );
}

#[test]
fn a_typed_input_offers_no_retry_and_a_model_written_message_does() {
    let typed = story_ending_in(MessageKind::TypedInput, MessageType::Input, 1, 2);
    let narration = story_ending_in(MessageKind::Narration, MessageType::Narration, 1, 2);

    let typed = typed.controls();
    assert!(typed.shows_control_row);
    assert!(!typed.can_retry);
    assert!(
        !typed.shows_swipe_arrows,
        "one Swipe and no Retry: no arrows"
    );
    let narration = narration.controls();
    assert!(narration.can_retry);
    assert!(narration.shows_swipe_arrows);
}

#[test]
fn a_typed_input_with_another_swipe_shows_arrows_to_reach_it() {
    let tail = story_ending_in(MessageKind::TypedInput, MessageType::Input, 2, 2);

    let controls = tail.controls();
    assert!(controls.shows_swipe_arrows);
    assert_eq!(controls.previous_swipe, None);
    assert_eq!(controls.next_swipe, Some(1));
}

#[test]
fn a_system_message_shows_no_control_row_and_no_retry() {
    let controls = story_ending_in(MessageKind::Narration, MessageType::System, 1, 2).controls();

    assert!(!controls.shows_control_row);
    assert!(!controls.can_retry);
}

#[test]
fn a_retrigger_is_offered_only_for_a_message_with_an_event_record() {
    let plain = story_ending_in(MessageKind::Narration, MessageType::Narration, 1, 2);
    let mut recorded = plain.clone();
    recorded.last.swipes[0].state.event_record = Some(EventRecord {
        trigger_key: "bell".to_string(),
        repeat: false,
        header_name: "The bell".to_string(),
        direction: "It rings.".to_string(),
    });
    let mut typed = recorded.clone();
    typed.last.kind = MessageKind::TypedInput;

    assert!(!plain.controls().can_retrigger);
    assert!(recorded.controls().can_retrigger);
    assert!(
        !typed.controls().can_retrigger,
        "a typed Input has no event to retrigger"
    );
}

#[test]
fn a_control_that_shows_is_a_request_that_the_story_accepts() {
    for count in [1, 2] {
        for swipes in [1, 3] {
            for active in 0..swipes {
                let mut tail = story_ending_in(
                    MessageKind::Narration,
                    MessageType::Narration,
                    swipes,
                    count,
                );
                tail.last.active_swipe_index = active;
                let controls = tail.controls();

                assert_eq!(controls.can_delete, tail.accept_delete(9).is_ok());
                assert_shown_swipes_are_accepted(
                    &tail,
                    [controls.previous_swipe, controls.next_swipe],
                );
                assert_eq!(controls.previous_swipe.is_some(), active > 0);
                assert_eq!(controls.next_swipe.is_some(), active + 1 < swipes);
            }
        }
    }
}

fn assert_shown_swipes_are_accepted(tail: &Tail, shown: [Option<usize>; 2]) {
    for swipe in shown.into_iter().flatten() {
        assert_eq!(
            tail.accept_switch(9, swipe),
            Ok(SwipeAt { message: 9, swipe })
        );
    }
}
