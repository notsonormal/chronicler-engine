use super::token_budget::{
    call_for_prompt, TokenBudget, MAX_CONTEXT_TOKENS, MEMORY_WRITER_CALL_TOKENS,
    SAFETY_MARGIN_TOKENS,
};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{
    LlmConnection, DEFAULT_MAX_HISTORY_TOKENS, DEFAULT_MAX_OUTPUT_TOKENS,
};
use crate::error::EngineError;

const SYSTEM_TOKENS: usize = 100;
const TOKENS_AFTER_SYSTEM: usize = 1_000;
const FIXED_USER_TOKENS: usize = 200;

const SMALL_WINDOW: u32 = 4096;
const LARGEST_SYSTEM_TOKENS: usize = (SMALL_WINDOW - 256 - 512) as usize;

fn window(max_context_tokens: u32, max_tokens: u32) -> TokenBudget {
    TokenBudget {
        max_context_tokens,
        max_history_tokens: u32::MAX,
        max_output_tokens: max_tokens,
    }
}

#[test]
fn test_a_prompt_that_fits_gets_the_budgets_response_length() {
    let requested = TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_output_tokens: 500,
    };

    let max_tokens = requested
        .response_tokens(SYSTEM_TOKENS, TOKENS_AFTER_SYSTEM)
        .expect("the prompt fits");

    assert_eq!(
        max_tokens, 500,
        "the prompt asks for the budget's response length"
    );
}

#[test]
fn test_a_large_window_reserves_1024_tokens_for_the_input_and_the_guide() {
    let budget = window(32768, 500);

    let space = budget.history_space(SYSTEM_TOKENS, FIXED_USER_TOKENS);

    assert_eq!(
        space,
        32768 - 256 - 500 - SYSTEM_TOKENS - FIXED_USER_TOKENS - 1024,
        "the input limit less the system part, the fixed parts and a reserve of 1024"
    );
}

#[test]
fn test_a_small_window_reserves_an_eighth_of_itself() {
    let budget = window(SMALL_WINDOW, 500);

    let space = budget.history_space(SYSTEM_TOKENS, FIXED_USER_TOKENS);

    assert_eq!(
        space,
        4096 - 256 - 500 - SYSTEM_TOKENS - FIXED_USER_TOKENS - 512,
        "a reserve of 4096 / 8 = 512, so the small window keeps its history"
    );
}

#[test]
fn test_a_system_part_at_the_limit_fits() {
    let max_tokens = window(SMALL_WINDOW, 500)
        .response_tokens(LARGEST_SYSTEM_TOKENS, 0)
        .expect("a system part at the limit fits");

    assert_eq!(
        max_tokens, 1,
        "the minimum input budget takes the rest of the window, and the response keeps one token"
    );
}

#[test]
fn test_a_system_part_over_the_limit_fails_naming_the_limit() {
    let overflow = window(SMALL_WINDOW, 500).response_tokens(LARGEST_SYSTEM_TOKENS + 1, 0);

    assert!(
        matches!(
            overflow,
            Err(EngineError::ContextOverflow { requested, max })
                if requested == LARGEST_SYSTEM_TOKENS + 1 && max == LARGEST_SYSTEM_TOKENS
        ),
        "the failure names the size and the limit: {overflow:?}"
    );
}

#[test]
fn test_a_short_prompt_in_a_small_window_leaves_the_minimum_input_budget() {
    let max_tokens = window(SMALL_WINDOW, 4000)
        .response_tokens(SYSTEM_TOKENS, 50)
        .expect("the prompt fits");

    assert_eq!(
        max_tokens as usize,
        SMALL_WINDOW as usize - SYSTEM_TOKENS - 512 - SAFETY_MARGIN_TOKENS as usize,
        "the response leaves the minimum input budget, though the prompt is shorter"
    );
}

#[test]
fn test_a_writer_call_asks_for_the_room_its_prompt_leaves_in_the_default_window() {
    let room = window(MAX_CONTEXT_TOKENS, DEFAULT_MAX_OUTPUT_TOKENS)
        .response_tokens(SYSTEM_TOKENS, MEMORY_WRITER_CALL_TOKENS)
        .expect("a writer call fits the window");

    assert_eq!(
        room as usize,
        MAX_CONTEXT_TOKENS as usize
            - SYSTEM_TOKENS
            - MEMORY_WRITER_CALL_TOKENS
            - SAFETY_MARGIN_TOKENS as usize,
        "the default Max output is more than the room left, so the prompt and the safety margin decide"
    );
}

#[test]
fn test_narration_reserves_a_quarter_of_the_window_when_max_output_is_larger() {
    let budget = window(MAX_CONTEXT_TOKENS, DEFAULT_MAX_OUTPUT_TOKENS);

    assert_eq!(
        budget.input_limit(),
        (MAX_CONTEXT_TOKENS - SAFETY_MARGIN_TOKENS - MAX_CONTEXT_TOKENS / 4) as usize,
        "a Max output of the whole window reserves only a quarter of it, so the history keeps room"
    );
}

#[test]
fn test_narration_reserves_max_output_when_it_is_under_a_quarter_of_the_window() {
    let budget = window(MAX_CONTEXT_TOKENS, 500);

    assert_eq!(
        budget.input_limit(),
        (MAX_CONTEXT_TOKENS - SAFETY_MARGIN_TOKENS - 500) as usize,
    );
}

#[test]
fn test_a_large_window_reserves_max_output_while_it_is_under_a_quarter_of_the_window() {
    let budget = window(200_000, DEFAULT_MAX_OUTPUT_TOKENS);

    assert_eq!(
        budget.input_limit(),
        (200_000 - SAFETY_MARGIN_TOKENS - DEFAULT_MAX_OUTPUT_TOKENS) as usize,
    );
}

fn call_in_window(window: u32) -> CallSettings {
    let mut connection = LlmConnection::new("c", "C", LlmBackendType::Mock);
    connection.max_context_tokens = Some(window);
    CallSettings::new(connection, DEFAULT_MAX_OUTPUT_TOKENS)
}

#[test]
fn test_a_call_for_a_prompt_asks_for_what_the_window_leaves_after_that_prompt() {
    let call = call_in_window(SMALL_WINDOW);
    let system = "s".repeat(400);
    let user = "u".repeat(4000);

    let sent = call_for_prompt(&call, &system, &user).expect("the prompt fits");

    assert_eq!(
        sent.max_tokens as usize,
        SMALL_WINDOW as usize - (100 + 4) - (1000 + 4) - SAFETY_MARGIN_TOKENS as usize,
        "the system and user text each count their estimated tokens and the message overhead"
    );
    assert_eq!(sent.connection, call.connection);
}

#[test]
fn test_a_call_for_a_prompt_that_leaves_no_room_for_an_answer_overflows_the_context() {
    let call = call_in_window(SMALL_WINDOW);
    let system = "s".repeat(400);
    let user = "u".repeat(4 * SMALL_WINDOW as usize);

    let failure = call_for_prompt(&call, &system, &user).expect_err("the prompt fills the window");

    assert!(
        matches!(failure, EngineError::ContextOverflow { .. }),
        "no call goes out with a limit of one token: {failure:?}"
    );
}
