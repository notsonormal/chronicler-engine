use std::collections::HashSet;

use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::tail::Tail;

fn state() -> SwipeState {
    SwipeState::starting(
        None,
        &HashSet::new(),
        &HashSet::new(),
        &Lorebook::default(),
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
