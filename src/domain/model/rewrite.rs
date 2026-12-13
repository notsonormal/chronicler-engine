//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::state::message_types::MessageKind;

/// A text that a Rewrite writes. It becomes a Swipe of its Message only when the
/// player uses it.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Draft {
    pub id: u64,
    pub text: String,
    pub used: bool,
}

/// What the player typed in the Rewrite panel, with the Drafts that answer it, oldest
/// first.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChatRequest {
    pub id: u64,
    pub text: String,
    pub drafts: Vec<Draft>,
    /// The index in `drafts` of the shown Draft. `None` while the request has no Draft.
    pub shown: Option<usize>,
}

impl ChatRequest {
    pub fn shown_draft(&self) -> Option<&Draft> {
        self.shown.and_then(|index| self.drafts.get(index))
    }
}

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct RewriteChat {
    pub requests: Vec<ChatRequest>,
}

/// One entry of the chat so far that a Draft prompt shows.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ChatLine<'a> {
    /// A request of the player.
    Request(&'a str),
    /// The shown Draft of the request before it.
    Draft(&'a str),
}

/// Why a chat refuses a request. The line is the second part of the answer.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ChatRefusal {
    /// The typed request is empty or blank.
    EmptyRequest,
    /// Another Draft asks for a last request, and the chat has none.
    NoRequestYet,
    /// The chat of the Message holds no Draft with that id.
    DraftNotFound,
    /// Only the Drafts of the last request have arrows, so only they can be shown.
    DraftOfAnEarlierRequest,
    /// The Draft is already a Swipe of the Message.
    DraftAlreadyUsed,
}

impl ChatRefusal {
    pub fn line(self) -> &'static str {
        match self {
            Self::EmptyRequest => "The request is empty.",
            Self::NoRequestYet => "The chat has no request yet.",
            Self::DraftNotFound => "Draft not found.",
            Self::DraftOfAnEarlierRequest => "Only a Draft of the last request can be shown.",
            Self::DraftAlreadyUsed => "The Draft is already a Swipe of the Message.",
        }
    }
}

impl RewriteChat {
    pub fn last_request(&self) -> Option<&ChatRequest> {
        self.requests.last()
    }

    /// Each request with its shown Draft, then the last request with no Draft. So a new
    /// request revises the shown Draft before it, and another Draft of the last request
    /// starts from the same point as the Drafts it already has.
    pub fn so_far(&self) -> Vec<ChatLine<'_>> {
        let Some((last, earlier)) = self.requests.split_last() else {
            return Vec::new();
        };
        let mut lines = Vec::new();
        for request in earlier {
            lines.push(ChatLine::Request(&request.text));
            if let Some(draft) = request.shown_draft() {
                lines.push(ChatLine::Draft(&draft.text));
            }
        }
        lines.push(ChatLine::Request(&last.text));
        lines
    }

    pub fn find_draft(&self, draft: u64) -> Option<&Draft> {
        self.requests
            .iter()
            .flat_map(|request| &request.drafts)
            .find(|candidate| candidate.id == draft)
    }

    pub fn check_request(text: &str) -> Result<&str, ChatRefusal> {
        if text.trim().is_empty() {
            return Err(ChatRefusal::EmptyRequest);
        }
        Ok(text)
    }

    pub fn check_new_draft(&self) -> Result<(), ChatRefusal> {
        self.last_request()
            .map(|_| ())
            .ok_or(ChatRefusal::NoRequestYet)
    }

    pub fn check_show(&self, draft: u64) -> Result<(), ChatRefusal> {
        self.find_draft(draft).ok_or(ChatRefusal::DraftNotFound)?;
        let of_the_last_request = self
            .last_request()
            .is_some_and(|request| request.drafts.iter().any(|candidate| candidate.id == draft));
        if !of_the_last_request {
            return Err(ChatRefusal::DraftOfAnEarlierRequest);
        }
        Ok(())
    }

    pub fn check_use(&self, draft: u64) -> Result<&Draft, ChatRefusal> {
        let found = self.find_draft(draft).ok_or(ChatRefusal::DraftNotFound)?;
        if found.used {
            return Err(ChatRefusal::DraftAlreadyUsed);
        }
        Ok(found)
    }
}

/// The Draft that a use makes a Swipe of: the plan carries its text from the chat that
/// the accept read, so the Job reads no chat.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct UsedDraft {
    pub id: u64,
    pub text: String,
}

/// Which kind of Message a Draft rewrites. A Draft of an Input is written as the Persona,
/// so it takes the Impersonate preset and Connection, as the Retry of an Impersonate
/// Input does.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum DraftOf {
    /// A Narration or an event Narration.
    Narration,
    /// A typed Input or an Impersonate Input.
    Input,
}

impl DraftOf {
    pub fn of(kind: &MessageKind) -> Self {
        match kind {
            MessageKind::Narration | MessageKind::EventNarration(_) => Self::Narration,
            MessageKind::TypedInput | MessageKind::ImpersonateInput => Self::Input,
        }
    }

    pub fn preset_type(self) -> PresetType {
        match self {
            Self::Narration => PresetType::System,
            Self::Input => PresetType::Impersonate,
        }
    }
}
