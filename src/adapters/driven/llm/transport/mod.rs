//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

mod utils;

pub use utils::client::call_chat_completions;

pub use utils::request::{
    ChatCompletionFailure, ChatCompletionRequest, ChatCompletionResult, ChatCompletionsEndpoint,
    ProviderRouting,
};
