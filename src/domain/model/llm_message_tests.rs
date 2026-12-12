use chrono::Utc;

use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::prompt_part::PromptPart;

fn row(system_prompt: &str, user_prompt: &str, raw_request_json: &str) -> LlmMessage {
    LlmMessage {
        id: 0,
        agent_name: "narrator".to_string(),
        backend_name: "Mock".to_string(),
        model_name: "mock".to_string(),
        system_prompt: system_prompt.to_string(),
        user_prompt: user_prompt.to_string(),
        raw_request_json: raw_request_json.to_string(),
        raw_response_json: String::new(),
        parsed_response: String::new(),
        error_message: None,
        created_at: Utc::now(),
        game: None,
    }
}

#[test]
fn test_an_old_row_falls_back_to_its_two_columns() {
    let message = row("system text", "user text", "");

    assert_eq!(
        message.sent_parts(),
        PromptPart::system_and_user("system text", "user text")
    );
}
