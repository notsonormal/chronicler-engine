//! [DOC: docs/diataxis/reference/storage.md]

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};

use super::event_record::EventRecord;
use crate::domain::model::message::Maker;

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum MessageType {
    Narration,
    System,
    Input,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub enum MessageKind {
    /// Free text the player typed.
    TypedInput,
    /// The narrator writing the player's next Message as the Persona.
    ImpersonateInput,
    /// A Narration the narrator wrote.
    Narration,
    /// A Narration a Trigger started, with the record it came from.
    EventNarration(EventRecord),
}

impl MessageKind {
    /// Only a Message that the model wrote has a Retry: the player edits a typed Input.
    pub fn has_retry(&self) -> bool {
        !matches!(self, Self::TypedInput)
    }
}

/// The one story entry. It takes no Swipe state: every field here is a
/// Message's own text or a header it shows.
#[derive(Debug, Clone, PartialEq, Serialize)]
pub struct StoryRow {
    pub id: u64,
    pub kind: MessageKind,
    pub message_type: MessageType,
    pub timestamp: DateTime<Utc>,
    pub text: String,
    /// Who made the active Swipe.
    pub maker: Maker,
    pub event_header: Option<String>,
    pub swipe_count: usize,
    pub active_swipe_index: usize,
}

impl StoryRow {
    /// A typed Input that the story does not hold yet. The prompt reads a history row by
    /// its place, its text and its type only, so the id may stand for one to come.
    pub fn typed_input(id: u64, text: String) -> Self {
        Self {
            id,
            kind: MessageKind::TypedInput,
            message_type: MessageType::Input,
            timestamp: Utc::now(),
            text,
            maker: Maker::Player,
            event_header: None,
            swipe_count: 1,
            active_swipe_index: 0,
        }
    }

    /// Only the text that the World's author wrote shows its images. So a model or a
    /// player cannot make the browser fetch an image, and a Retry of the opening,
    /// which the narrator writes, shows none.
    pub fn shows_images(&self) -> bool {
        self.maker == Maker::WorldOpening
    }
}
