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
        let added_room = state.movement.added_rooms.get(&room_id).cloned();
        Some(ChosenRoom {
            room_id,
            added_room,
        })
    }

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

    pub fn awaits_narration(&self) -> bool {
        self.last.message_type == MessageType::Input
    }

    /// The Message that a request names must be the last one. A story with no Message holds
    /// none that the request names, as a deleted Message does not.
    pub fn of_last_named(tail: Option<&Tail>, named: u64) -> Result<&Tail, LastMessageRefusal> {
        let tail = tail.ok_or(LastMessageRefusal::Changed)?;
        tail.require_named(named)?;
        Ok(tail)
    }

    pub fn require_named(&self, named: u64) -> Result<(), LastMessageRefusal> {
        if self.last.id == named {
            Ok(())
        } else {
            Err(LastMessageRefusal::Changed)
        }
    }

    pub fn accept_switch(&self, named: u64, index: usize) -> Result<SwipeAt, LastMessageRefusal> {
        self.require_named(named)?;
        if index >= self.last.swipes.len() {
            return Err(LastMessageRefusal::SwipeOutOfBounds);
        }
        Ok(SwipeAt {
            message: named,
            swipe: index,
        })
    }

    pub fn accept_delete(&self, named: u64) -> Result<(), LastMessageRefusal> {
        self.require_named(named)?;
        if self.leaves_a_message_after_delete() {
            Ok(())
        } else {
            Err(LastMessageRefusal::StoryKeepsItsLastMessage)
        }
    }

    fn leaves_a_message_after_delete(&self) -> bool {
        self.count > 1
    }

    /// What the controls of the last Message offer. The refusals above are the same rules,
    /// so a control that shows is a request that the story accepts.
    pub fn controls(&self) -> LastMessageControls {
        let swipe_count = self.last.swipes.len();
        let active = self.last.active_swipe_index;
        let shows_control_row = self.last.message_type != MessageType::System;
        let can_retry = shows_control_row && self.last.kind.has_retry();
        LastMessageControls {
            can_delete: self.leaves_a_message_after_delete(),
            can_retrigger: self.retrigger_record().is_some(),
            shows_control_row,
            shows_swipe_arrows: can_retry || swipe_count > 1,
            can_retry,
            previous_swipe: active.checked_sub(1),
            next_swipe: (active + 1 < swipe_count).then_some(active + 1),
        }
    }
}

/// The controls that only the last Message of a story carries. The story log shows them
/// and nothing else decides them.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct LastMessageControls {
    pub can_delete: bool,
    pub can_retrigger: bool,
    /// The row with the Swipe arrows, the Rewrite button and the Room button.
    pub shows_control_row: bool,
    pub shows_swipe_arrows: bool,
    pub can_retry: bool,
    pub previous_swipe: Option<usize>,
    pub next_swipe: Option<usize>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum LastMessageRefusal {
    /// The Message that the request names is no longer the last one.
    Changed,
    /// The Message holds no Swipe at that index.
    SwipeOutOfBounds,
    /// A delete would leave the story with no Message.
    StoryKeepsItsLastMessage,
}

impl LastMessageRefusal {
    /// The line of a request that is wrong in itself. `None` for a Message that is no longer
    /// the last one, which has its own answer.
    pub fn bad_request_line(self) -> Option<&'static str> {
        match self {
            Self::Changed => None,
            Self::SwipeOutOfBounds => Some("Swipe index out of bounds"),
            Self::StoryKeepsItsLastMessage => Some("The story keeps its last message"),
        }
    }
}
