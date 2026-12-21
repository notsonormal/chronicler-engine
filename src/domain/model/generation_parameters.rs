//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use serde::{Deserialize, Serialize};
use serde_json::{Map, Value};

use crate::domain::model::game::GameId;
use crate::domain::model::settings::{LlmConnection, ReasoningEffort};

/// The keys the engine writes into every request body.
pub const ENGINE_KEYS: [&str; 4] = ["model", "messages", "stream", "max_tokens"];

/// The samplers a preset sets in its own fields, so a second copy in `custom` would be
/// a second source for one value.
const TYPED_KEYS: [&str; 2] = ["temperature", "top_p"];

#[derive(Debug, Clone, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct GenerationParameters {
    pub temperature: Option<f64>,
    pub top_p: Option<f64>,
    /// Other samplers, written into the request body as they are.
    pub custom: Map<String, Value>,
}

impl GenerationParameters {
    pub fn refused_custom_key(&self) -> Option<&'static str> {
        ENGINE_KEYS
            .into_iter()
            .chain(TYPED_KEYS)
            .find(|key| self.custom.contains_key(*key))
    }
}

/// Resolved per-call parameters; `max_tokens` is the value sent.
///
/// `connection` is the Connection whose limits sized the prompt, and the one the call is sent to:
/// the sender takes it from here and reads no configuration of its own.
#[derive(Debug, Clone, PartialEq)]
pub struct CallSettings {
    pub connection: LlmConnection,
    pub max_tokens: u32,
    /// The reasoning effort this call sends. `new` takes it from the Connection.
    /// Sent as the flat `reasoning_effort` field: OpenCode Go ignores the nested
    /// `reasoning: {effort}` form. `None` sends no field, so the model default applies.
    pub reasoning_effort: Option<ReasoningEffort>,
    pub temperature: Option<f64>,
    pub top_p: Option<f64>,
    pub custom: Map<String, Value>,
    pub game: Option<GameId>,
    pub job: Option<u64>,
}

/// Production code names the Connection of each call. The default exists for tests, whose
/// providers ignore the Connection.
#[cfg(any(test, feature = "testing"))]
impl Default for CallSettings {
    fn default() -> Self {
        Self::new(
            LlmConnection::new(
                "test-connection",
                "Test connection",
                crate::domain::model::llm_backend::LlmBackendType::Mock,
            ),
            crate::domain::model::settings::DEFAULT_MAX_OUTPUT_TOKENS,
        )
    }
}

impl CallSettings {
    pub fn new(connection: LlmConnection, max_tokens: u32) -> Self {
        Self {
            reasoning_effort: connection.reasoning_effort,
            connection,
            max_tokens,
            temperature: None,
            top_p: None,
            custom: Map::new(),
            game: None,
            job: None,
        }
    }

    pub fn of(
        connection: LlmConnection,
        parameters: &GenerationParameters,
        max_tokens: u32,
        game: GameId,
    ) -> Self {
        Self {
            temperature: parameters.temperature,
            top_p: parameters.top_p,
            custom: parameters.custom.clone(),
            game: Some(game),
            ..Self::new(connection, max_tokens)
        }
    }
}
