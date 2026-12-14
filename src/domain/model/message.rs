//! [DOC: docs/diataxis/reference/storage.md]

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::swipe_state::SwipeState;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub struct SwipeAt {
    pub message: u64,
    pub swipe: usize,
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum Maker {
    WorldOpening,
    Player,
    Narrator,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Swipe {
    pub text: String,
    pub event_header: Option<String>,
    #[serde(default)]
    pub impersonated: bool,
    #[serde(default)]
    pub guide_text: Option<String>,
    #[serde(default)]
    pub impersonate_direction: Option<String>,
    pub state: SwipeState,
    pub maker: Maker,
}

impl Swipe {
    pub fn new(text: impl Into<String>, maker: Maker, state: SwipeState) -> Self {
        Self {
            text: text.into(),
            event_header: None,
            impersonated: false,
            guide_text: None,
            impersonate_direction: None,
            state,
            maker,
        }
    }
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Message {
    pub id: u64,
    pub message_type: MessageType,
    pub kind: MessageKind,
    pub timestamp: DateTime<Utc>,
    pub active_swipe_index: usize,
    pub swipes: Vec<Swipe>,
}

impl Message {
    /// The id is 0 until the storage gives one.
    pub fn new(message_type: MessageType, kind: MessageKind, swipe: Swipe) -> Self {
        Self::with_swipes(message_type, kind, vec![swipe], 0)
    }

    pub fn new_at(
        message_type: MessageType,
        kind: MessageKind,
        swipe: Swipe,
        timestamp: DateTime<Utc>,
    ) -> Self {
        Self {
            timestamp,
            ..Self::new(message_type, kind, swipe)
        }
    }

    pub fn with_swipes(
        message_type: MessageType,
        kind: MessageKind,
        swipes: Vec<Swipe>,
        active_swipe_index: usize,
    ) -> Self {
        debug_assert!(active_swipe_index < swipes.len());
        Self {
            id: 0,
            message_type,
            kind,
            timestamp: Utc::now(),
            active_swipe_index,
            swipes,
        }
    }

    #[cfg(feature = "testing")]
    pub fn swipe_count(&self) -> usize {
        self.swipes.len()
    }

    fn active_swipe(&self) -> Option<&Swipe> {
        self.swipes.get(self.active_swipe_index)
    }

    pub fn text(&self) -> &str {
        self.active_swipe().map(|s| s.text.as_str()).unwrap_or("")
    }

    #[cfg(feature = "testing")]
    pub fn event_header(&self) -> Option<&str> {
        self.active_swipe().and_then(|s| s.event_header.as_deref())
    }

    #[cfg(feature = "testing")]
    pub fn impersonated(&self) -> bool {
        self.active_swipe().is_some_and(|s| s.impersonated)
    }

    #[cfg(feature = "testing")]
    pub fn guide_text(&self) -> Option<&str> {
        self.active_swipe().and_then(|s| s.guide_text.as_deref())
    }

    #[cfg(feature = "testing")]
    pub fn impersonate_direction(&self) -> Option<&str> {
        self.active_swipe()
            .and_then(|s| s.impersonate_direction.as_deref())
    }

    #[cfg(feature = "testing")]
    pub fn is_guided(&self) -> bool {
        self.guide_text().is_some()
    }

    pub(crate) fn from_db(
        id: u64,
        message_type: MessageType,
        kind: MessageKind,
        timestamp: DateTime<Utc>,
        active_swipe_index: usize,
    ) -> Self {
        Self {
            id,
            message_type,
            kind,
            timestamp,
            active_swipe_index,
            swipes: Vec::new(),
        }
    }

    pub fn ensure_valid_swipe_index(&mut self) -> bool {
        if self.active_swipe_index >= self.swipes.len() {
            self.active_swipe_index = 0;
            true
        } else {
            false
        }
    }
}
