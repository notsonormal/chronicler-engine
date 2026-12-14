//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::message::{Maker, Message, SwipeAt};
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::movement::ChosenRoom;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::state::event_record::EventRecord;

#[derive(Debug, Clone, PartialEq)]
pub struct Tail {
    pub last: Message,
    /// The active Swipe before the last, paired with its id: a `SwipeState` carries none, and
    /// a generation that starts from it must name its Swipe.
    pub state_before_last: Option<(SwipeAt, SwipeState)>,
    pub count: usize,
}

impl Tail {
    pub fn current_state(&self) -> Option<&SwipeState> {
        self.last
            .swipes
            .get(self.last.active_swipe_index)
            .map(|swipe| &swipe.state)
    }

    pub fn current_at(&self) -> SwipeAt {
        SwipeAt {
            message: self.last.id,
            swipe: self.last.active_swipe_index,
        }
    }

    /// The state the last Message was written from: the active Swipe of the Message before it.
    /// A story that holds only its opening starts from a World-written Swipe, because a Retry of
    /// the opening adds Narrator Swipes beside the Scenarios'.
    pub fn start_at(&self) -> SwipeAt {
        match &self.state_before_last {
            Some((at, _)) => *at,
            None => SwipeAt {
                message: self.last.id,
                swipe: self.opening_swipe_index(),
            },
        }
    }

    fn opening_swipe_index(&self) -> usize {
        self.last
            .swipes
            .iter()
            .enumerate()
            .take(self.last.active_swipe_index + 1)
            .rev()
            .find(|(_, swipe)| swipe.maker == Maker::WorldOpening)
            .map(|(index, _)| index)
            .unwrap_or(0)
    }

    pub fn chosen_room(&self) -> Option<ChosenRoom> {
        let state = self.current_state()?;
        if !state.movement.player_chosen_room {
            return None;
        }
        let room_id = state.movement.current_room_id.clone();
        let added_room = state.movement.dynamic_rooms.get(&room_id).cloned();
        Some(ChosenRoom {
            room_id,
            added_room,
        })
    }

    /// The event record a Retrigger repeats (R-65).
    pub fn retrigger_record(&self) -> Option<&EventRecord> {
        let kind_allows = matches!(
            self.last.kind,
            MessageKind::Narration | MessageKind::ImpersonateInput
        );
        if !kind_allows {
            return None;
        }
        self.current_state()?.event_record.as_ref()
    }

    pub fn retrigger_allowed(&self) -> bool {
        self.retrigger_record().is_some()
    }

    pub fn awaits_narration(&self) -> bool {
        self.last.message_type == MessageType::Input
    }

    /// The story keeps its last Message.
    pub fn can_delete(&self) -> bool {
        self.count > 1
    }
}
