// Goes at the end of src/application/prompting/token_budget_tests.rs.

/// A prompt one token over the input limit still leaves room in the window for a
/// shorter answer. It fails all the same, before the model call.
#[test]
fn test_a_prompt_one_token_over_the_input_limit_fails_with_answer_room_left() {
    let budget = window(2048, 707);
    let limit = budget.input_limit();
    assert_eq!(limit, 1085, "the window less the safety margin and the answer");

    let overflow = budget.response_tokens(SYSTEM_TOKENS, limit - SYSTEM_TOKENS + 1);

    assert!(
        matches!(overflow, Err(EngineError::ContextOverflow { .. })),
        "a prompt over the input limit fails instead of getting a shorter answer: {overflow:?}"
    );
}
