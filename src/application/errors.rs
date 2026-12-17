//! [DOC: docs/diataxis/reference/architecture_system.md]

use std::fmt;

use crate::application::generation::gate::NotAccepted;
use crate::domain::model::utils::card_validation::CardPrepareError;
use crate::error::EngineError;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum MissingRecord {
    /// A Game id with no stored Game.
    Game,
    /// A World key with no stored World; keeps the key when the route names it.
    World(Option<String>),
    /// A Trigger key with no stored Trigger; keeps the key when the route names it.
    Trigger(Option<String>),
    /// A Character key with no stored Character; keeps the key when the route names it.
    Character(Option<String>),
    /// A Persona key with no stored Persona; keeps the key when the route names it.
    Persona(Option<String>),
    /// A prompt preset id with no stored preset; keeps the id when several slots are checked.
    Preset(Option<String>),
    /// A Connection id with no stored Connection.
    Connection,
    /// A Message id with no stored Message.
    Message,
    /// An LLM message id with no stored record.
    LlmMessage,
}

impl fmt::Display for MissingRecord {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Game => write!(f, "Game not found"),
            Self::World(None) => write!(f, "World not found"),
            Self::World(Some(key)) => write!(f, "World '{key}' not found"),
            Self::Trigger(None) => write!(f, "Trigger not found"),
            Self::Trigger(Some(key)) => write!(f, "Trigger '{key}' not found"),
            Self::Character(None) => write!(f, "Character not found"),
            Self::Character(Some(key)) => write!(f, "Character '{key}' not found"),
            Self::Persona(None) => write!(f, "Persona not found"),
            Self::Persona(Some(key)) => write!(f, "Persona '{key}' not found"),
            Self::Preset(None) => write!(f, "Preset not found"),
            Self::Preset(Some(id)) => write!(f, "Preset not found: {id}"),
            Self::Connection => write!(f, "Connection not found"),
            Self::Message => write!(f, "Message not found"),
            Self::LlmMessage => write!(f, "LLM message not found"),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Refusal {
    /// A record named by id or key does not exist.
    NotFound(MissingRecord),
    /// A record with the same unique key or name already exists.
    AlreadyExists(String),
    /// A record cannot be modified or deleted while another record uses it.
    InUse(String),
    /// A request value or state rule does not allow the operation.
    Invalid(String),
}

impl fmt::Display for Refusal {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::NotFound(record) => write!(f, "{record}"),
            Self::AlreadyExists(message) | Self::InUse(message) | Self::Invalid(message) => {
                write!(f, "{message}")
            }
        }
    }
}

pub enum ApplicationError {
    /// Request refused by domain or application rules; payload explains why.
    Refused(Refusal),
    /// Writer-gate refusal (`NotAccepted`), preserved so the HTTP layer maps each variant to its status.
    NotAccepted(NotAccepted),
    /// Engine-layer failure surfaced through the application service.
    Engine(EngineError),
}

impl ApplicationError {
    pub fn not_found(record: MissingRecord) -> Self {
        Self::Refused(Refusal::NotFound(record))
    }

    pub fn already_exists(msg: impl Into<String>) -> Self {
        Self::Refused(Refusal::AlreadyExists(msg.into()))
    }

    pub fn in_use(msg: impl Into<String>) -> Self {
        Self::Refused(Refusal::InUse(msg.into()))
    }

    pub fn invalid(msg: impl Into<String>) -> Self {
        Self::Refused(Refusal::Invalid(msg.into()))
    }

    pub(crate) fn missing_world<T>(world_key: &str, found: Option<T>) -> Result<T, Self> {
        found.ok_or_else(|| Self::not_found(MissingRecord::World(Some(world_key.to_string()))))
    }
}

impl fmt::Display for ApplicationError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Refused(refusal) => write!(f, "{refusal}"),
            Self::NotAccepted(not_accepted) => write!(f, "{}", not_accepted.line()),
            Self::Engine(e) => write!(f, "{e}"),
        }
    }
}

impl fmt::Debug for ApplicationError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        fmt::Display::fmt(self, f)
    }
}

impl std::error::Error for ApplicationError {
    fn source(&self) -> Option<&(dyn std::error::Error + 'static)> {
        match self {
            Self::Engine(e) => Some(e),
            _ => None,
        }
    }
}

impl From<CardPrepareError> for ApplicationError {
    fn from(error: CardPrepareError) -> Self {
        match error {
            CardPrepareError::Invalid(message) => Self::invalid(message),
            CardPrepareError::AlreadyExists(message) => Self::already_exists(message),
        }
    }
}

impl From<EngineError> for ApplicationError {
    fn from(error: EngineError) -> Self {
        match error {
            EngineError::Validation(message) => Self::Refused(Refusal::Invalid(message)),
            EngineError::WorldAlreadyExists(_)
            | EngineError::CharacterAlreadyExists(_)
            | EngineError::PersonaAlreadyExists(_) => {
                Self::Refused(Refusal::AlreadyExists(error.to_string()))
            }
            EngineError::WorldHasGames { .. } | EngineError::PersonaHasGames { .. } => {
                Self::Refused(Refusal::InUse(error.to_string()))
            }
            other => Self::Engine(other),
        }
    }
}
