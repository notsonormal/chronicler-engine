use super::token_budget::{TokenBudget, MAX_CONTEXT_TOKENS};
use crate::domain::model::settings::DEFAULT_MAX_HISTORY_TOKENS;

const SYSTEM_TOKENS: usize = 100;
const TOKENS_AFTER_SYSTEM: usize = 1_000;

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
