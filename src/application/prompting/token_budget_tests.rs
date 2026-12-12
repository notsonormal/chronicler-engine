use super::token_budget::{
    TokenBudget, MAX_CONTEXT_TOKENS, MEMORY_WRITER_CALL_TOKENS, MEMORY_WRITER_MAX_TOKENS,
};
use crate::domain::model::settings::DEFAULT_MAX_HISTORY_TOKENS;
use crate::error::EngineError;

const SYSTEM_TOKENS: usize = 100;
const TOKENS_AFTER_SYSTEM: usize = 1_000;
const FIXED_USER_TOKENS: usize = 200;

const SMALL_WINDOW: u32 = 4096;
/// The largest system part that the small window fits: 4096 less the safety margin of
/// 256 and the minimum input budget of 512.
const LARGEST_SYSTEM_TOKENS: usize = 3328;

fn window(max_context_tokens: u32, max_tokens: u32) -> TokenBudget {
    TokenBudget {
        max_context_tokens,
        max_history_tokens: u32::MAX,
        max_tokens,
    }
}

#[test]
fn test_a_prompt_that_fits_gets_the_budgets_response_length() {
    let requested = TokenBudget {
        max_context_tokens: MAX_CONTEXT_TOKENS,
        max_history_tokens: DEFAULT_MAX_HISTORY_TOKENS,
        max_tokens: 500,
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
        4096 - SYSTEM_TOKENS - 512 - 256,
        "the response leaves the minimum input budget, though the prompt is shorter"
    );
}

#[test]
fn test_a_writer_call_of_the_largest_size_fits_the_default_window_of_a_remote_provider() {
    let room = window(MAX_CONTEXT_TOKENS, MEMORY_WRITER_MAX_TOKENS)
        .response_tokens(SYSTEM_TOKENS, MEMORY_WRITER_CALL_TOKENS)
        .expect("a writer call fits the window");

    assert_eq!(
        room, MEMORY_WRITER_MAX_TOKENS,
        "a writer call of the largest size leaves its whole budget in a 32,768-token window"
    );
}
