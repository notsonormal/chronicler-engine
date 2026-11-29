use crate::domain::model::prompt_part::PromptPart;
use crate::adapters::driven::llm::providers::chat_completions::ChatCompletionsBackend;
use crate::application::ports::llm_provider::LlmProvider;
use crate::domain::model::game::GameId;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::settings::{LlmConnection, ReasoningEffort};
use crate::error::{EngineError, LlmFailure};
use crate::test_support::chat_completions_mock::{ChatCompletionsMock, STUB_ANSWER};
use crate::test_support::test_connection;

fn connection_to(
    endpoint: &ChatCompletionsMock,
    provider: LlmBackendType,
    model: &str,
) -> LlmConnection {
    LlmConnection {
        model: model.into(),
        api_key: Some("sk-test".into()),
        base_url: Some(endpoint.base_url.clone()),
        ..test_connection("stub-connection", provider)
    }
}

fn sent_user_content(endpoint: &ChatCompletionsMock) -> String {
    let body = endpoint.received_body();
    let last = body["messages"]
        .as_array()
        .and_then(|messages| messages.last())
        .expect("the request carries messages");
    last["content"].as_str().expect("text content").to_string()
}

// CASE chat-completions-answers: a call returns the completion text and names the provider, the connection's model and the calling agent
#[test]
fn chat_completions_complete_answers_with_the_completion_and_its_names() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let result = backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(result.text, STUB_ANSWER);
    assert!(!result.stopped_at_limit);
    assert_eq!(result.backend_name, "OpenRouter");
    assert_eq!(result.model_name, "gpt-4o");
    assert_eq!(result.agent_name, "narrator");
    assert_eq!(endpoint.received_body()["model"], "gpt-4o");
}

// CASE chat-completions-ollama-named: an Ollama connection names Ollama as the provider
#[test]
fn chat_completions_complete_names_ollama_for_an_ollama_connection() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "llama3",
    ));

    let result = backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(result.backend_name, "Ollama");
}

// CASE chat-completions-openrouter-key-and-title: an OpenRouter connection sends its key and the app title
#[test]
fn chat_completions_openrouter_sends_the_key_and_the_app_title() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    let headers = endpoint.received_headers();
    assert_eq!(
        headers.get("authorization").map(String::as_str),
        Some("Bearer sk-test")
    );
    assert_eq!(
        headers.get("x-title").map(String::as_str),
        Some("Chronicler Engine")
    );
}

// CASE chat-completions-ollama-no-key-no-title: an Ollama connection sends no key and no app title
#[test]
fn chat_completions_ollama_sends_no_key_and_no_app_title() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "llama3",
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    let headers = endpoint.received_headers();
    assert!(!headers.contains_key("authorization"), "{headers:?}");
    assert!(!headers.contains_key("x-title"), "{headers:?}");
}

// CASE chat-completions-reasoning-effort-passed: the connection's reasoning effort goes on the wire
#[test]
fn chat_completions_complete_sends_the_reasoning_effort_of_the_connection() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        reasoning_effort: Some(ReasoningEffort::Low),
        ..connection_to(&endpoint, LlmBackendType::Ollama, "llama3")
    });

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(endpoint.received_body()["reasoning_effort"], "low");
}

// CASE chat-completions-single-user-message: with single user message on, every provider sends one user message that starts with the system prompt, and no system message
#[test]
fn chat_completions_single_user_message_sends_no_system_message() {
    for provider in LlmBackendType::SELECTABLE {
        let endpoint = ChatCompletionsMock::start();
        let backend = ChatCompletionsBackend::from_config(&LlmConnection {
            single_user_message: true,
            ..connection_to(&endpoint, provider, "llama3")
        });

        backend
            .complete(
                "narrator",
                &PromptPart::system_and_user("system rules", "user text"),
                &CallSettings::default(),
            )
            .unwrap();

        let body = endpoint.received_body();
        let messages = body["messages"].as_array().unwrap();
        assert_eq!(messages.len(), 1, "{provider:?}: {messages:?}");
        assert_eq!(messages[0]["role"], "user", "{provider:?}");
        assert_eq!(
            messages[0]["content"], "[SYSTEM]\nsystem rules\n\nuser text",
            "{provider:?}"
        );
    }
}

// CASE chat-completions-gemma4-closes-thinking-channel: a Gemma 4 model on Ollama gets the turn and thought markers after the user text
#[test]
fn chat_completions_ollama_closes_the_thinking_channel_of_a_gemma4_model() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "gemma4:latest",
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "User prompt"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(
        sent_user_content(&endpoint),
        "User prompt\n<|turn>model\n<|channel>thought\n<channel|>"
    );
}

// CASE chat-completions-other-models-unchanged: any other Ollama model gets the user text as given
#[test]
fn chat_completions_ollama_sends_the_user_text_of_another_model_unchanged() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "llama3",
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "User prompt"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(sent_user_content(&endpoint), "User prompt");
}

// CASE chat-completions-gemma4-marker-ollama-only: a Gemma 4 model on another provider gets the user text as given
#[test]
fn chat_completions_gemma4_marker_is_for_ollama_only() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "google/gemma-4-26b",
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "User prompt"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(sent_user_content(&endpoint), "User prompt");
}

// CASE chat-completions-opencode-go-session-header: an OpenCode Go call with no Game sends its key, and its connection id with the agent name as the session header
#[test]
fn chat_completions_opencode_go_sends_the_connection_id_and_agent_as_the_session() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        id: "conn-1793000000000-a1b2c3d4".into(),
        ..connection_to(&endpoint, LlmBackendType::OpenCodeGo, "deepseek-v4.1-flash")
    });

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    let headers = endpoint.received_headers();
    assert_eq!(
        headers.get("x-opencode-session").map(String::as_str),
        Some("conn-1793000000000-a1b2c3d4:narrator")
    );
    assert_eq!(
        headers.get("authorization").map(String::as_str),
        Some("Bearer sk-test")
    );
}

// CASE chat-completions-no-session-header: an OpenRouter connection sends no session header
#[test]
fn chat_completions_openrouter_sends_no_session_header() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert!(
        !endpoint
            .received_headers()
            .contains_key("x-opencode-session")
    );
}

// CASE chat-completions-unsaved-connection-session: a connection with no id, as the form test sends, still sends a session value
#[test]
fn chat_completions_opencode_go_names_the_session_of_an_unsaved_connection() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        id: String::new(),
        ..connection_to(&endpoint, LlmBackendType::OpenCodeGo, "deepseek-v4.1-flash")
    });

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(
        endpoint
            .received_headers()
            .get("x-opencode-session")
            .map(String::as_str),
        Some("unsaved-connection:narrator")
    );
}

fn opencode_session_sent(agent_name: &str, game: Option<u64>) -> Option<String> {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        id: "conn-1793000000000-a1b2c3d4".into(),
        ..connection_to(&endpoint, LlmBackendType::OpenCodeGo, "deepseek-v4.1-flash")
    });

    backend
        .complete(
            agent_name,
            &PromptPart::system_and_user("system", "user"),
            &settings_of_game(game),
        )
        .unwrap();

    endpoint
        .received_headers()
        .get("x-opencode-session")
        .cloned()
}

// CASE chat-completions-opencode-go-session-per-agent: each agent of one Game sends its own session value, and a Quantifier call with no Game names the connection and the agent
#[test]
fn chat_completions_opencode_go_sends_one_session_for_each_agent() {
    assert_eq!(
        opencode_session_sent("quantifier", None).as_deref(),
        Some("conn-1793000000000-a1b2c3d4:quantifier")
    );
    let narrator = opencode_session_sent("narrator", Some(1));
    let quantifier = opencode_session_sent("quantifier", Some(1));
    let options = opencode_session_sent("options", Some(1));
    assert_ne!(narrator, quantifier);
    assert_ne!(narrator, options);
    assert_ne!(quantifier, options);
}

// CASE chat-completions-opencode-go-game-session: an OpenCode Go call with a Game sends the Game session with the agent name, the same across restarts
#[test]
fn chat_completions_opencode_go_sends_the_game_session_with_the_agent_name() {
    assert_eq!(
        opencode_session_sent("quantifier", Some(7)).as_deref(),
        Some("7d30fc87-b5d6-50d4-a2a9-4e5d581dfeaf:quantifier")
    );
}

// CASE chat-completions-opencode-go-session-per-game: two Games on one connection send different session values for the same agent
#[test]
fn chat_completions_opencode_go_sends_another_session_for_another_game() {
    let first = opencode_session_sent("narrator", Some(1));
    assert_eq!(first, opencode_session_sent("narrator", Some(1)));
    assert_ne!(first, opencode_session_sent("narrator", Some(2)));
}

// CASE chat-completions-empty-answer-names-its-finish-reason [failure]: an empty answer names its finish_reason in both failure texts
#[test]
fn chat_completions_empty_answer_names_its_finish_reason() {
    let endpoint = ChatCompletionsMock::answering(
        r#"{"choices":[{"message":{"content":""},"finish_reason":"content_filter"}]}"#,
    );
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenCodeGo,
        "deepseek-v4.1-flash",
    ));

    let failure = backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .expect_err("an empty content is a failure, never an answer")
        .error;

    assert!(
        matches!(
            failure,
            EngineError::Llm(LlmFailure::EmptyResponse {
                finish_reason: Some(ref reason),
                ..
            }) if reason == "content_filter"
        ),
        "{failure:?}"
    );
    assert_eq!(
        failure.to_string(),
        "LLM error: LLM returned an empty response (finish_reason: content_filter)"
    );
    assert_eq!(
        failure.llm_error_string(),
        "LLM Error: empty response (finish_reason: content_filter)"
    );
}

// CASE chat-completions-answer-stopped-at-limit: an answer the provider stopped at the answer limit is still an answer, and says it stopped there
#[test]
fn chat_completions_answer_stopped_at_the_limit_says_so() {
    let endpoint = ChatCompletionsMock::answering(
        r#"{"choices":[{"message":{"content":"the door creaks"},"finish_reason":"length"}]}"#,
    );
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let result = backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .expect("a cut-off text is an answer");

    assert_eq!(result.text, "the door creaks");
    assert!(result.stopped_at_limit);
}

fn routed(
    endpoint: &ChatCompletionsMock,
    provider: LlmBackendType,
    provider_order: &[&str],
    pin_provider_order: bool,
) -> LlmConnection {
    LlmConnection {
        provider_order: provider_order.iter().map(|&host| host.into()).collect(),
        pin_provider_order,
        ..connection_to(endpoint, provider, "deepseek/deepseek-v4-flash")
    }
}

// CASE chat-completions-routing-order-sent: an OpenRouter connection with a provider order sends that order and allows fallbacks
#[test]
fn chat_completions_openrouter_sends_the_provider_order() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&routed(
        &endpoint,
        LlmBackendType::OpenRouter,
        &["deepinfra", "novita"],
        false,
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(
        endpoint.received_body()["provider"],
        serde_json::json!({"order": ["deepinfra", "novita"], "allow_fallbacks": true})
    );
}

// CASE chat-completions-routing-pinned: a pinned provider order sends no fallbacks
#[test]
fn chat_completions_pinned_provider_order_allows_no_fallbacks() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&routed(
        &endpoint,
        LlmBackendType::OpenRouter,
        &["deepinfra"],
        true,
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert_eq!(
        endpoint.received_body()["provider"],
        serde_json::json!({"order": ["deepinfra"], "allow_fallbacks": false})
    );
}

// CASE chat-completions-routing-no-order: a connection with no provider order sends no provider field, even when pinned
#[test]
fn chat_completions_without_a_provider_order_sends_no_provider_field() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&routed(
        &endpoint,
        LlmBackendType::OpenRouter,
        &[],
        true,
    ));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &CallSettings::default(),
        )
        .unwrap();

    assert!(endpoint.received_body().get("provider").is_none());
}

// CASE chat-completions-routing-openrouter-only: a provider order on a provider without routing sends no provider field
#[test]
fn chat_completions_provider_order_is_for_openrouter_only() {
    for provider in [LlmBackendType::Ollama, LlmBackendType::OpenCodeGo] {
        let endpoint = ChatCompletionsMock::start();
        let backend = ChatCompletionsBackend::from_config(&routed(
            &endpoint,
            provider,
            &["deepinfra"],
            false,
        ));

        backend
            .complete(
                "narrator",
                &PromptPart::system_and_user("system", "user"),
                &CallSettings::default(),
            )
            .unwrap();

        assert!(
            endpoint.received_body().get("provider").is_none(),
            "{provider:?}"
        );
    }
}

// CASE chat-completions-call-settings-passed: the call settings go on the wire: the response length, the samplers and the custom keys.
#[test]
fn chat_completions_complete_sends_the_call_settings() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "llama3",
    ));
    let settings = CallSettings {
        max_tokens: 321,
        temperature: Some(0.6),
        top_p: Some(0.8),
        custom: serde_json::json!({"top_k": 40})
            .as_object()
            .unwrap()
            .clone(),
        game: None,
    };

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            &settings,
        )
        .unwrap();

    let body = endpoint.received_body();
    assert_eq!(body["max_tokens"], 321);
    assert_eq!(body["temperature"], 0.6);
    assert_eq!(body["top_p"], 0.8);
    assert_eq!(body["top_k"], 40);
}

fn settings_of_game(game: Option<u64>) -> CallSettings {
    CallSettings {
        game: game.map(GameId),
        ..CallSettings::default()
    }
}

fn session_id_sent(provider: LlmBackendType, settings: &CallSettings) -> Option<String> {
    let endpoint = ChatCompletionsMock::start();
    let backend =
        ChatCompletionsBackend::from_config(&connection_to(&endpoint, provider, "a-model"));

    backend
        .complete(
            "narrator",
            &PromptPart::system_and_user("system", "user"),
            settings,
        )
        .unwrap();

    endpoint.received_body()["session_id"]
        .as_str()
        .map(str::to_string)
}

// CASE chat-completions-openrouter-game-session: an OpenRouter call sends a session id that is the same for every call of one Game and differs between Games
#[test]
fn chat_completions_openrouter_sends_one_session_id_for_each_game() {
    let first = session_id_sent(LlmBackendType::OpenRouter, &settings_of_game(Some(1)));
    let again = session_id_sent(LlmBackendType::OpenRouter, &settings_of_game(Some(1)));
    let other = session_id_sent(LlmBackendType::OpenRouter, &settings_of_game(Some(2)));

    let first = first.expect("an OpenRouter call with a Game sends a session id");
    assert_eq!(
        Some(first.clone()),
        again,
        "the same Game, the same session"
    );
    assert_ne!(Some(first), other, "another Game, another session");
    assert!(other.is_some());
    assert_eq!(
        session_id_sent(LlmBackendType::OpenRouter, &settings_of_game(Some(7))),
        Some("7d30fc87-b5d6-50d4-a2a9-4e5d581dfeaf".to_string()),
        "a Game keeps its session id across restarts"
    );
}

// CASE chat-completions-no-game-session-elsewhere: an Ollama call and an OpenCode Go call send no session id in the body
#[test]
fn chat_completions_other_providers_send_no_session_id() {
    for provider in [LlmBackendType::Ollama, LlmBackendType::OpenCodeGo] {
        assert_eq!(
            session_id_sent(provider, &settings_of_game(Some(1))),
            None,
            "{provider:?}"
        );
    }
}

// CASE chat-completions-no-game-no-session: an OpenRouter call with no Game sends no session id
#[test]
fn chat_completions_openrouter_call_without_a_game_sends_no_session_id() {
    assert_eq!(
        session_id_sent(LlmBackendType::OpenRouter, &settings_of_game(None)),
        None
    );
}

fn story_prompt() -> Vec<PromptPart> {
    vec![
        PromptPart::system("rules"),
        PromptPart::user("blocks before"),
        PromptPart::assistant("first narration"),
        PromptPart::user("an input"),
    ]
}

// CASE chat-completions-sends-each-part-as-a-message: each part of the list is one message with its role, in order.
#[test]
fn chat_completions_complete_sends_each_part_as_one_message() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenCodeGo,
        "deepseek-v4.1-flash",
    ));

    backend
        .complete("narrator", &story_prompt(), &CallSettings::default())
        .unwrap();

    let body = endpoint.received_body();
    let sent: Vec<(String, String)> = body["messages"]
        .as_array()
        .unwrap()
        .iter()
        .map(|message| {
            (
                message["role"].as_str().unwrap().to_string(),
                message["content"].as_str().unwrap().to_string(),
            )
        })
        .collect();
    let expected: Vec<(String, String)> = [
        ("system", "rules"),
        ("user", "blocks before"),
        ("assistant", "first narration"),
        ("user", "an input"),
    ]
    .iter()
    .map(|(role, text)| (role.to_string(), text.to_string()))
    .collect();
    assert_eq!(sent, expected);
}

// CASE chat-completions-single-user-message-marks-roles: with single user message on, a list with a narration part sends one user message with a `[SYSTEM]` header and an `[ASSISTANT]` header, and the input as plain text.
#[test]
fn chat_completions_single_user_message_marks_the_roles_of_a_list() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        single_user_message: true,
        ..connection_to(&endpoint, LlmBackendType::OpenRouter, "llama3")
    });

    backend
        .complete("narrator", &story_prompt(), &CallSettings::default())
        .unwrap();

    let body = endpoint.received_body();
    let messages = body["messages"].as_array().unwrap();
    assert_eq!(messages.len(), 1);
    assert_eq!(messages[0]["role"], "user");
    assert_eq!(
        messages[0]["content"],
        "[SYSTEM]\nrules\n\nblocks before\n\n[ASSISTANT]\nfirst narration\n\nan input"
    );
}

// CASE chat-completions-single-user-message-skips-empty-parts: with single user message on, a part with an empty text adds no header and no blank line to the one user message.
#[test]
fn chat_completions_single_user_message_skips_the_empty_parts_of_a_list() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        single_user_message: true,
        ..connection_to(&endpoint, LlmBackendType::OpenRouter, "llama3")
    });

    backend
        .complete(
            "narrator",
            &[
                PromptPart::system(""),
                PromptPart::user("an input"),
                PromptPart::assistant(""),
                PromptPart::user("a second input"),
            ],
            &CallSettings::default(),
        )
        .unwrap();

    let body = endpoint.received_body();
    let messages = body["messages"].as_array().unwrap();
    assert_eq!(messages.len(), 1);
    assert_eq!(messages[0]["content"], "an input\n\na second input");
}

// CASE chat-completions-gemma4-closes-on-the-last-message: the thinking-channel close of a Gemma 4 model on Ollama goes on the last message of a list.
#[test]
fn chat_completions_gemma4_close_goes_on_the_last_message() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::Ollama,
        "gemma4:latest",
    ));

    backend
        .complete("narrator", &story_prompt(), &CallSettings::default())
        .unwrap();

    let body = endpoint.received_body();
    let messages = body["messages"].as_array().unwrap();
    assert_eq!(messages[2]["content"], "first narration");
    assert_eq!(
        messages[3]["content"],
        "an input\n<|turn>model\n<|channel>thought\n<channel|>"
    );
}

// CASE chat-completions-returns-the-payload-sent: a good call returns the payload it sent, with the merged message of single user message and the Gemma 4 close, as the model got them.
#[test]
fn chat_completions_complete_returns_the_payload_it_sent() {
    let endpoint = ChatCompletionsMock::start();
    let backend = ChatCompletionsBackend::from_config(&LlmConnection {
        single_user_message: true,
        ..connection_to(&endpoint, LlmBackendType::Ollama, "gemma4:latest")
    });

    let result = backend
        .complete("narrator", &story_prompt(), &CallSettings::default())
        .unwrap();

    assert_eq!(
        serde_json::from_str::<serde_json::Value>(&result.raw_request_json).unwrap(),
        endpoint.received_body(),
        "the record is the request the model received"
    );
}

// CASE chat-completions-failure-returns-the-payload-sent [failure]: a call that the endpoint refuses returns the failure with the payload it sent.
#[test]
fn chat_completions_a_refused_call_returns_the_payload_it_sent() {
    let endpoint = ChatCompletionsMock::failing("500 Internal Server Error", r#"{"error":"down"}"#);
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let failure = backend
        .complete("narrator", &story_prompt(), &CallSettings::default())
        .unwrap_err();

    assert!(
        matches!(
            failure.error,
            EngineError::Llm(LlmFailure::Http { status: 500, .. })
        ),
        "{failure:?}"
    );
    assert_eq!(
        serde_json::from_str::<serde_json::Value>(&failure.raw_request_json).unwrap(),
        endpoint.received_body(),
        "the failed call still records what it sent"
    );
}

// CASE chat-completions-long-failure-body-cut-at-a-character [failure]: a refused call with a long body returns its first 500 bytes, cut before a character that the limit would split.
#[test]
fn chat_completions_a_long_refusal_is_cut_before_a_split_character() {
    let head = "a".repeat(499);
    let endpoint =
        ChatCompletionsMock::failing("500 Internal Server Error", &format!("{head}é and more"));
    let backend = ChatCompletionsBackend::from_config(&connection_to(
        &endpoint,
        LlmBackendType::OpenRouter,
        "gpt-4o",
    ));

    let failure = backend
        .complete("narrator", &story_prompt(), &CallSettings::default())
        .unwrap_err();

    match failure.error {
        EngineError::Llm(LlmFailure::Http { status: 500, body }) => {
            assert_eq!(body, format!("{head}..."));
        }
        other => panic!("expected the HTTP failure, got {other:?}"),
    }
}
