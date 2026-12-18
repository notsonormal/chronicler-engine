//! [DOC: docs/diataxis/reference/architecture_system.md]

use thiserror::Error;

#[derive(Error, Debug)]
pub enum LlmFailure {
    /// The provider answered 200 OK with a blank, null or missing `content`, or the text was blank once
    /// the chat-template markers were taken out; no answer to feed downstream. `finish_reason` is the
    /// provider's own name for why it stopped, when it gave one.
    #[error(
        "LLM returned an empty response{}",
        LlmFailure::finish_reason_suffix(finish_reason.as_deref())
    )]
    EmptyResponse {
        raw_response: String,
        finish_reason: Option<String>,
    },
    /// The model spent its whole output budget before writing an answer (`finish_reason: "length"`
    /// with an empty `content`). The counts are `None` when the provider reported no `usage`.
    #[error(
        "LLM returned no answer after spending its whole token budget{}",
        LlmFailure::token_counts_suffix(*completion_tokens, *reasoning_tokens)
    )]
    TokenBudgetSpent {
        raw_response: String,
        completion_tokens: Option<u64>,
        reasoning_tokens: Option<u64>,
    },
    /// The provider stopped the answer at the answer limit (finish reason `length`), and a
    /// cut text is never an answer.
    #[error("LLM answer is longer than its size limit (finish_reason: length)")]
    AnswerTooLong { raw_response: String },
    /// HTTP response carried a non-2xx status; `status`/`body` are kept for the disclosure.
    #[error("LLM API returned HTTP {status}: {body}")]
    Http { status: u16, body: String },
    /// The request never reached the API: DNS, a refused connection or TLS.
    #[error("LLM network error contacting {url}: {detail}")]
    Network { url: String, detail: String },
    /// Transport succeeded but response body did not match `expected_format`; raw bytes retained for diagnostics.
    /// `reason` is the reader's own error, so the call record says why the answer was refused.
    #[error("Failed to parse LLM response as {expected_format}: {reason}")]
    ParseError {
        raw_response: String,
        expected_format: &'static str,
        reason: String,
    },
    /// The call ran past the call timeout of its Connection, while the engine waited for the
    /// headers or read the body. Nothing of an answer is kept.
    #[error("LLM request timed out after {elapsed_secs} s (call timeout: {timeout_secs} s)")]
    Timeout {
        timeout_secs: u32,
        elapsed_secs: u64,
    },
}

#[derive(Error, Debug)]
pub enum NarrationFailure {
    /// Prompt assembly could not satisfy stage `stage`; reason is a short slug, not user-facing prose.
    #[error("Prompt build failed at stage '{stage}': {reason}")]
    PromptBuild {
        stage: &'static str,
        reason: &'static str,
    },
    /// The failure that the Mock provider and the scripted test model give when they are set to fail.
    #[error("Narration generation failed at stage '{stage}': {reason}")]
    Generation {
        stage: &'static str,
        reason: &'static str,
    },
}

#[derive(Error, Debug)]
#[error("Invariant violated: {invariant}")]
pub struct InternalError {
    pub invariant: String,
}

impl InternalError {
    pub fn new(invariant: impl Into<String>) -> Self {
        Self {
            invariant: invariant.into(),
        }
    }
}

impl From<InternalError> for EngineError {
    fn from(e: InternalError) -> Self {
        EngineError::Internal(e)
    }
}

impl From<LlmFailure> for EngineError {
    fn from(e: LlmFailure) -> Self {
        EngineError::Llm(e)
    }
}

impl LlmFailure {
    pub fn raw_response_body(&self) -> Option<&str> {
        match self {
            Self::EmptyResponse { raw_response, .. }
            | Self::TokenBudgetSpent { raw_response, .. }
            | Self::AnswerTooLong { raw_response, .. }
            | Self::ParseError { raw_response, .. } => Some(raw_response),
            Self::Http { .. } | Self::Network { .. } | Self::Timeout { .. } => None,
        }
    }

    fn finish_reason_suffix(finish_reason: Option<&str>) -> String {
        match finish_reason {
            Some(reason) => format!(" (finish_reason: {reason})"),
            None => String::new(),
        }
    }

    pub(crate) fn token_counts_suffix(
        completion_tokens: Option<u64>,
        reasoning_tokens: Option<u64>,
    ) -> String {
        match (completion_tokens, reasoning_tokens) {
            (Some(completion), Some(reasoning)) => {
                format!(" ({completion} completion tokens, {reasoning} of them reasoning)")
            }
            (Some(completion), None) => format!(" ({completion} completion tokens)"),
            _ => String::new(),
        }
    }
}

impl From<NarrationFailure> for EngineError {
    fn from(e: NarrationFailure) -> Self {
        EngineError::Narration(e)
    }
}

#[derive(Error, Debug)]
pub enum EngineError {
    /// Filesystem IO failure outside SQLite/serde paths; message is context, not OS errno.
    #[error("I/O error: {0}")]
    Io(String),

    /// `serde_json` (de)serialization rejected the payload; source carries the line/column.
    #[error("Serialization error: {0}")]
    Serde(#[from] serde_json::Error),

    /// Hand-rolled parser (scenarios, triggers, templates) rejected input; message names the failing fragment.
    #[error("Parse error: {0}")]
    Parse(String),

    /// Room navigation lookup missed; message is room identifier or context.
    #[error("Navigation error: {0}")]
    Navigation(String),

    /// Narrator/quantifier call failed; inner carries transport-vs-parse distinction.
    #[error("LLM error: {0}")]
    Llm(#[source] LlmFailure),

    /// The prompt build of a Narration failed, or a test double was set to fail.
    #[error("Narration generation error: {0}")]
    Narration(#[source] NarrationFailure),

    /// The Room identifier the map holds no entry for.
    #[error("Room not found: {0}")]
    RoomNotFound(String),

    /// Message lookup by id failed (deleted, gated, or never persisted).
    #[error("Message not found: {0}")]
    MessageNotFound(u64),

    /// A write named a Draft that no chat of the Game holds.
    #[error("Draft not found: {0}")]
    DraftNotFound(u64),

    /// A Game id with no row in storage.
    #[error("Game not found: {0}")]
    GameNotFound(u64),

    /// The Persona name that no Persona holds.
    #[error("Persona not found: {0}")]
    PersonaNotFound(String),

    /// The World key that no World holds.
    #[error("World not found: {0}")]
    WorldNotFound(String),

    /// The active prompt preset is absent from the preset library; the id names
    /// the slot's stored value.
    #[error("Prompt preset not found: {0}")]
    PresetNotFound(String),

    /// A world with this key already exists; the user-facing create path refuses to replace it.
    #[error("A world with key '{0}' already exists")]
    WorldAlreadyExists(String),

    /// A character with this key already exists in the world; the create path refuses to replace it.
    #[error("A Character with key '{0}' already exists")]
    CharacterAlreadyExists(String),

    /// A persona with this key already exists; the create path refuses to replace it.
    #[error("A Persona with key '{0}' already exists")]
    PersonaAlreadyExists(String),

    /// Persona cannot be deleted because games still use it; `game_names` lists their display names.
    #[error("{}", EngineError::persona_has_games_message(game_names))]
    PersonaHasGames { game_names: Vec<String> },

    /// World cannot be deleted because games still reference it; `game_count` is the blocker count.
    #[error("Cannot delete world with {}", EngineError::count_of_games(*game_count))]
    WorldHasGames { game_count: usize },

    /// Settings/config value missing or invalid; message names the field and constraint.
    #[error("Configuration error: {0}")]
    Config(String),

    /// A Connection whose provider needs an API key has none, stored or in the environment;
    /// the message names the Connection and where to set the key.
    #[error("{detail}")]
    MissingApiKey {
        connection: String,
        env_var: Option<String>,
        detail: String,
    },

    /// Use-case guard rejected the request (e.g. no story to act on); message is user-facing.
    #[error("Validation error: {0}")]
    Validation(String),

    /// Template substitution failed (missing var, bad type, recursion limit).
    #[error("Template error: {0}")]
    Template(String),

    /// Engine invariant violated; inner carries the invariant name for triage.
    #[error("Internal invariant violated: {0}")]
    Internal(#[source] InternalError),

    /// Data file loaded from `path` failed to parse/validate; `source` is the wrapped underlying error.
    #[error("Data loading error in {path}: {source}")]
    DataLoad {
        path: String,
        source: Box<EngineError>,
    },

    /// Prompt budget exceeded: `requested` tokens pushed past `max` for the active connection.
    #[error("Context overflow: requested {requested} tokens exceeds max {max}")]
    ContextOverflow { requested: usize, max: usize },

    /// SQLite refused a statement; `context` names the storage operation that failed and
    /// `source` carries the rusqlite kind.
    #[error("Database error: {context}: {source}")]
    Database {
        context: &'static str,
        source: rusqlite::Error,
    },
}

pub trait DatabaseContext<T> {
    fn db_context(self, context: &'static str) -> Result<T>;
}

impl<T> DatabaseContext<T> for std::result::Result<T, rusqlite::Error> {
    fn db_context(self, context: &'static str) -> Result<T> {
        self.map_err(|source| EngineError::Database { context, source })
    }
}

impl From<std::io::Error> for EngineError {
    fn from(e: std::io::Error) -> Self {
        EngineError::Io(e.to_string())
    }
}

impl EngineError {
    pub fn count_of_games(count: usize) -> String {
        format!("{count} {}", if count == 1 { "game" } else { "games" })
    }

    fn persona_has_games_message(game_names: &[String]) -> String {
        let count = game_names.len();
        let games_word = if count == 1 { "Game" } else { "Games" };
        let pronoun = if count == 1 {
            "that Game"
        } else {
            "those Games"
        };
        format!(
            "Cannot delete Persona used by {count} {games_word}: {}. Delete or reset {pronoun} first.",
            game_names.join(", ")
        )
    }

    pub fn raw_response_body(&self) -> Option<&str> {
        match self {
            EngineError::Llm(failure) => failure.raw_response_body(),
            _ => None,
        }
    }
}

pub type Result<T> = std::result::Result<T, EngineError>;
