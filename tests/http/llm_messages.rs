use std::sync::Arc;

use axum::body::Body;
use axum::http::{Request, StatusCode};
use chrono::{Duration, Utc};
use tower::util::ServiceExt;

use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::GameId;
use chronicler_engine::domain::model::llm_message::{CallKind, LlmMessage, LlmMessagesFilter};
use chronicler_engine::domain::model::lorebook::{
    CharacterMode, EntryMode, LoreEntry, Lorebook, UnpromptedEntry, UnpromptedEntryKind,
};
use chronicler_engine::domain::model::trigger::ComparisonOperator;
use chronicler_engine::test_support::{
    active_game_of, analysis_report, analysis_report_of_new_place, empty_sqlite_storage,
    ScriptedModel, TestAppBuilder, TestCharacter, TestDataBuilder, TestMap, TestTrigger,
};

use crate::support::app_wiring::{
    app_with_a_triggered_character, app_with_script, story_at_a_cut_app, two_game_app,
    TALE_OF_THE_INN_ENTRIES,
};
use crate::support::html_select::{options_of_select, selected_value};
use crate::support::http_requests::{
    fetch_answer, fetch_body, fetch_part, post_action, post_empty, post_form, response_body,
    wait_settled,
};

// [docs/specs/llm_messages.md] SCENARIO: 33.1
#[tokio::test]
async fn test_failed_narration_attempt_records_and_renders_failure_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new().failed(Role::Narrator));

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "action should complete");

    let messages = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed");
    let failures: Vec<_> = messages
        .iter()
        .filter(|m| m.error_message.is_some())
        .collect();
    assert_eq!(
        failures.len(),
        1,
        "the failed attempt must be recorded once"
    );
    let failure = failures[0];
    assert_eq!(failure.agent_name, "narrator");
    assert_eq!(failure.call_kind, Some(CallKind::Narration));
    assert_eq!(failure.backend_name, "Scripted");
    assert_eq!(failure.model_name, "scripted");
    assert!(
        failure
            .error_message
            .as_deref()
            .unwrap_or_default()
            .contains("configured_failure"),
        "the failure text must be stored verbatim: {:?}",
        failure.error_message
    );
    assert!(
        failure.raw_request_json.contains("\"messages\""),
        "a failure after the send stores the payload: {:?}",
        failure.raw_request_json
    );
    assert!(failure.raw_response_json.is_empty());
    assert!(failure.parsed_response.is_empty());

    let panel = fetch_part(&app, "llm-messages").await;
    assert!(
        panel.contains(r#"<span class="llm-message-agent">Narrator</span>"#),
        "the Role must be named: {panel}"
    );
    assert!(
        panel.contains(r#"<span class="llm-message-kind">Narration</span>"#),
        "a failed attempt row must show its call kind: {panel}"
    );
    assert!(
        panel.contains("Scripted / scripted"),
        "the backend/model must be named: {panel}"
    );
    assert!(
        panel.contains("configured_failure"),
        "the failure text must render: {panel}"
    );

    let record = fetch_body(&app, &format!("/fragment/llm-messages/{}", failure.id)).await;
    assert!(
        record.contains("Narrator (Narration)"),
        "the failed record dialog title must include its call kind: {record}"
    );
    assert!(
        record.contains("configured_failure"),
        "the record must carry the failure text: {record}"
    );
    assert!(
        record.contains("Raw Request JSON"),
        "the record must carry the Raw Request JSON of the failed send: {record}"
    );
    assert!(
        !record.contains("Raw Response JSON"),
        "an entry with no response must hide its empty Raw Response JSON section: {record}"
    );
}

// [docs/specs/llm_messages.md] SCENARIO: 33.2
#[tokio::test]
async fn test_failed_attempt_survives_a_later_success_http() {
    let (app, state, _storage) = app_with_script(
        ScriptedModel::new()
            .failed(Role::Narrator)
            .narration("You listen.")
            .after_narration(analysis_report(&[], None)),
    );

    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "first action should complete"
    );

    let resp = post_action(&app, "listen").await;
    assert!(resp.status().is_success());
    assert!(
        wait_settled(&state, 1000).await,
        "second action should complete"
    );

    let messages: Vec<_> = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed")
        .into_iter()
        .filter(|m| m.agent_name == "narrator")
        .collect();
    assert_eq!(messages.len(), 2, "each attempt leaves its own row");
    assert_eq!(
        messages
            .iter()
            .filter(|m| m.error_message.is_some())
            .count(),
        1,
        "the first attempt stays a failure row"
    );
    assert_eq!(
        messages
            .iter()
            .filter(|m| m.error_message.is_none())
            .count(),
        1,
        "the second attempt is a success row"
    );

    let panel = fetch_part(&app, "llm-messages").await;
    assert!(
        panel.contains("configured_failure"),
        "the failure text must stay visible: {panel}"
    );
    let success = messages
        .iter()
        .find(|m| m.error_message.is_none())
        .expect("the second attempt is a success row");
    let record = fetch_body(&app, &format!("/fragment/llm-messages/{}", success.id)).await;
    assert!(
        record.contains("You listen."),
        "the record of the second attempt must carry the second narration: {record}"
    );
}

const SYSTEM_MARKER: &str = "SYSTEM-PROMPT-MARKER";
const USER_MARKER: &str = "USER-PROMPT-MARKER";
const RESPONSE_MARKER: &str = "PARSED-RESPONSE-MARKER";
const RAW_REQUEST_MARKER: &str = "RAW-REQUEST-MARKER";
const RAW_RESPONSE_MARKER: &str = "RAW-RESPONSE-MARKER";
const FAILURE_MARKER: &str = "FAILURE-TEXT-MARKER";

fn full_attempt(offset_secs: i64) -> LlmMessage {
    LlmMessage {
        id: 0,
        agent_name: "narrator".to_string(),
        backend_name: "Mock".to_string(),
        model_name: "mock-model".to_string(),
        raw_request_json: format!(
            r#"{{"request":"{RAW_REQUEST_MARKER}","messages":[{{"role":"system","content":"{SYSTEM_MARKER}"}},{{"role":"user","content":"{USER_MARKER}"}}]}}"#
        ),
        raw_response_json: format!(r#"{{"response":"{RAW_RESPONSE_MARKER}"}}"#),
        parsed_response: RESPONSE_MARKER.to_string(),
        error_message: None,
        created_at: Utc::now() + Duration::seconds(offset_secs),
        game: None,
        call_kind: None,
        unprompted_entries: Vec::new(),
    }
}

fn active_attempt(game: GameId, offset_secs: i64) -> LlmMessage {
    LlmMessage {
        game: Some(game),
        ..full_attempt(offset_secs)
    }
}

fn active_failed_attempt(game: GameId, offset_secs: i64) -> LlmMessage {
    LlmMessage {
        game: Some(game),
        ..failed_attempt(offset_secs)
    }
}

fn failed_attempt(offset_secs: i64) -> LlmMessage {
    LlmMessage {
        parsed_response: String::new(),
        raw_response_json: String::new(),
        error_message: Some(FAILURE_MARKER.to_string()),
        ..full_attempt(offset_secs)
    }
}

fn recorded_ids(state: &chronicler_engine::adapters::driving::http::AppState) -> Vec<i64> {
    state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed")
        .iter()
        .map(|message| message.id)
        .collect()
}

async fn get(app: &axum::Router, uri: &str) -> axum::response::Response<Body> {
    app.clone()
        .oneshot(Request::builder().uri(uri).body(Body::empty()).unwrap())
        .await
        .unwrap()
}

fn seed(storage: &Storage, messages: &[LlmMessage]) {
    for message in messages {
        storage
            .save_llm_message(message)
            .expect("seed an LLM message");
    }
}

// [docs/specs/llm_messages.md] SCENARIO: 33.3
#[tokio::test]
async fn test_llm_messages_list_sends_a_header_for_each_attempt_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let active = active_game_of(&state);
    seed(
        &storage,
        &[
            active_attempt(active, -10),
            active_failed_attempt(active, -5),
            LlmMessage {
                agent_name: "memory".to_string(),
                ..active_attempt(active, -1)
            },
        ],
    );
    let ids = recorded_ids(&state);
    assert_eq!(ids.len(), 3);

    let panel = fetch_part(&app, "llm-messages").await;

    assert!(
        !panel.contains("llm-messages-panel"),
        "the fragment is the content of the panel, and repeats no llm-messages-panel element: {panel}"
    );
    for id in &ids {
        assert!(
            panel.contains(&format!(r#"id="llm-msg-{id}""#)),
            "the card must carry its stable id: {panel}"
        );
        assert!(
            panel.contains(&format!(
                r##"hx-get="/fragment/llm-messages/{id}" hx-target="#edit-dialog-body" hx-swap="innerHTML""##
            )),
            "the Open control must load the record into the dialog: {panel}"
        );
    }
    assert!(
        panel.contains(r#"<span class="llm-message-agent">Narrator</span>"#)
            && panel.contains("Mock / mock-model"),
        "the header names the Role and the backend/model: {panel}"
    );
    assert!(
        panel.contains("llm-message-error"),
        "the failed attempt carries the error mark: {panel}"
    );
    assert!(
        panel.contains(r#"<span class="llm-message-agent">Story memory</span>"#)
            && panel.contains("Open the record of Story memory at"),
        "an attempt stored under the name memory shows the Role Story memory: {panel}"
    );
    assert!(
        !panel.contains(">memory<") && !panel.contains("of memory"),
        "the stored name does not reach the page text: {panel}"
    );
    for text in [
        SYSTEM_MARKER,
        USER_MARKER,
        RESPONSE_MARKER,
        RAW_REQUEST_MARKER,
        RAW_RESPONSE_MARKER,
        "Raw Request JSON",
        "<details",
    ] {
        assert!(
            !panel.contains(text),
            "the list sends no record text ({text}): {panel}"
        );
    }
}

// [docs/specs/llm_messages.md] SCENARIO: 33.4
#[tokio::test]
async fn test_llm_message_record_answers_the_full_record_as_a_dialog_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    seed(&storage, &[full_attempt(-10), failed_attempt(-5)]);
    let ids = recorded_ids(&state);
    seed(
        &storage,
        &[LlmMessage {
            agent_name: "memory".to_string(),
            ..full_attempt(-1)
        }],
    );
    let memory_id = *recorded_ids(&state)
        .iter()
        .find(|id| !ids.contains(id))
        .expect("the memory attempt is recorded");
    let memory_record = fetch_body(&app, &format!("/fragment/llm-messages/{memory_id}")).await;
    assert!(
        memory_record.contains(r#"<h2 id="edit-dialog-title">Story memory · "#),
        "the title shows the Role by its glossary name, not the stored name: {memory_record}"
    );

    let response = get(&app, &format!("/fragment/llm-messages/{}", ids[0])).await;
    assert_eq!(response.status(), StatusCode::OK);
    let record = response_body(response).await;

    assert!(
        record.contains("data-dialog-form") && record.contains(r#"<h2 id="edit-dialog-title">"#),
        "the record is a dialog fragment with the title that names the dialog: {record}"
    );
    assert!(
        record.contains("data-close-dialog"),
        "Close closes the dialog: {record}"
    );
    for text in [
        SYSTEM_MARKER,
        USER_MARKER,
        RESPONSE_MARKER,
        RAW_REQUEST_MARKER,
        RAW_RESPONSE_MARKER,
        "Mock / mock-model",
    ] {
        assert!(
            record.contains(text),
            "the record carries the whole attempt ({text}): {record}"
        );
    }
    assert!(
        !record.contains("<form") && !record.contains("<input") && !record.contains("<textarea"),
        "the record is read-only: {record}"
    );

    let failed = get(&app, &format!("/fragment/llm-messages/{}", ids[1])).await;
    assert_eq!(failed.status(), StatusCode::OK);
    let failed = response_body(failed).await;
    assert!(
        failed.contains(FAILURE_MARKER) && !failed.contains(RESPONSE_MARKER),
        "the record of a failed attempt carries its failure text and no response: {failed}"
    );
}

// [docs/specs/llm_messages.md] SCENARIO: 33.6
#[tokio::test]
async fn test_llm_message_record_shows_the_messages_of_the_payload_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let attempt = LlmMessage {
        raw_request_json: r#"{"messages":[
            {"role":"system","content":"MSG-ONE"},
            {"role":"user","content":"MSG-TWO"},
            {"role":"assistant","content":"MSG-THREE"},
            {"role":"user","content":"MSG-FOUR"}]}"#
            .to_string(),
        ..full_attempt(-10)
    };
    seed(&storage, &[attempt]);
    let ids = recorded_ids(&state);

    let record = fetch_body(&app, &format!("/fragment/llm-messages/{}", ids[0])).await;

    let labelled: Vec<usize> = [
        "<summary>System</summary>",
        "<summary>User</summary>",
        "<summary>Assistant</summary>",
    ]
    .iter()
    .map(|label| {
        record
            .find(label)
            .unwrap_or_else(|| panic!("the record shows {label}: {record}"))
    })
    .collect();
    assert!(
        labelled[0] < labelled[1] && labelled[1] < labelled[2],
        "{record}"
    );
    let positions: Vec<usize> = ["MSG-ONE", "MSG-TWO", "MSG-THREE", "MSG-FOUR"]
        .iter()
        .map(|text| {
            record
                .find(text)
                .unwrap_or_else(|| panic!("the record shows {text}: {record}"))
        })
        .collect();
    assert!(
        positions.windows(2).all(|pair| pair[0] < pair[1]),
        "in order: {record}"
    );
    assert!(record.contains("Raw Request JSON"), "{record}");
}

fn attempt_of(game: GameId, offset_secs: i64) -> LlmMessage {
    LlmMessage {
        game: Some(game),
        ..full_attempt(offset_secs)
    }
}

fn card_of(id: i64) -> String {
    format!(r#"id="llm-msg-{id}""#)
}

// [docs/specs/llm_messages.md] SCENARIO: 33.7
#[tokio::test]
async fn test_a_delete_of_a_game_removes_its_attempts_and_keeps_the_others_http() {
    let (app, state, storage, other_id) = two_game_app();
    let active = active_game_of(&state);
    seed(
        &storage,
        &[attempt_of(GameId(other_id), -10), attempt_of(active, -5)],
    );
    let [deleted_attempt, kept_attempt] = recorded_ids(&state)[..] else {
        panic!("two attempts are recorded");
    };

    let response = post_empty(&app, &format!("/games/{other_id}/delete")).await;
    assert_eq!(response.status(), StatusCode::OK);

    let panel = fetch_body(&app, "/screen?parts=llm-messages&llm_game=all").await;
    assert!(
        panel.contains(&card_of(kept_attempt)),
        "the attempt of the active Game stays: {panel}"
    );
    assert!(
        !panel.contains(&card_of(deleted_attempt)),
        "the attempt of the deleted Game goes with it: {panel}"
    );
}

// [docs/specs/llm_messages.md] SCENARIO: 33.8
#[tokio::test]
async fn test_a_reset_keeps_the_attempts_of_the_old_game_and_gives_them_to_the_new_game_http() {
    let (app, state, _storage) = app_with_script(ScriptedModel::new().turn("You look around."));
    let first = active_game_of(&state);
    let resp = post_action(&app, "look").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 1000).await, "action should complete");
    let ids = recorded_ids(&state);
    assert!(!ids.is_empty(), "the action made model calls");

    let resp = post_empty(&app, "/reset").await;
    assert!(resp.status().is_success());

    let reset = active_game_of(&state);
    assert_ne!(reset, first, "a reset makes a new Game");
    let panel = fetch_part(&app, "llm-messages").await;
    for id in &ids {
        assert!(
            panel.contains(&card_of(*id)),
            "the reset keeps attempt {id}: {panel}"
        );
    }
}

// [docs/specs/llm_messages.md] SCENARIO: 33.9
#[tokio::test]
async fn test_llm_messages_list_shows_only_the_50_newest_attempts_http() {
    let (app, state, storage) = app_with_script(ScriptedModel::new());
    let active = active_game_of(&state);
    let attempts: Vec<LlmMessage> = (0..60).map(|n| active_attempt(active, n - 60)).collect();
    seed(&storage, &attempts);
    let ids = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 100)
        .expect("list_latest_llm_messages should succeed")
        .iter()
        .map(|message| message.id)
        .collect::<Vec<_>>();
    assert_eq!(ids.len(), 60, "storage keeps all 60 attempts");

    let panel = fetch_part(&app, "llm-messages").await;

    let (oldest, newest) = ids.split_at(10);
    for id in newest {
        assert!(panel.contains(&card_of(*id)), "attempt {id} is shown");
    }
    for id in oldest {
        assert!(!panel.contains(&card_of(*id)), "attempt {id} is not shown");
    }
}

// [docs/specs/llm_messages.md] SCENARIO: 33.10
#[tokio::test]
async fn test_every_call_records_its_call_kind_and_shows_it_on_its_row_http() {
    let character = TestCharacter::named("character_1", "Test Character");
    let trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    let (app, state) = app_with_a_triggered_character(
        TestMap::single_room("room_1"),
        character,
        trigger,
        ScriptedModel::new()
            .narration("You look around.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("A chime rings out.")
            .after_narration(analysis_report(&["character_1"], None))
            .narration("I step closer.")
            .after_narration(analysis_report(&["character_1"], None))
            .options(
                "<suggestion>Ask about the chime</suggestion><suggestion>Step back</suggestion>",
            )
            .narration("A draft revision."),
    );

    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert!(
        post_action(&app, "/impersonate greet")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);
    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let last_id = state
        .game_view_query
        .story_messages(active_game_of(&state))
        .expect("story_messages should succeed")
        .last()
        .expect("story has messages")
        .id;
    let rewrite_resp = post_form(
        &app,
        "/rewrite",
        &format!("message={last_id}&request=Make%20it%20shorter"),
    )
    .await;
    assert!(rewrite_resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let recorded = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed");
    let recorded_pairs: Vec<(&str, Option<CallKind>)> = recorded
        .iter()
        .map(|m| (m.agent_name.as_str(), m.call_kind))
        .collect();
    assert_eq!(
        recorded_pairs,
        vec![
            ("narrator", Some(CallKind::Narration)),
            ("quantifier", Some(CallKind::Quantifier)),
            ("trigger", Some(CallKind::Event)),
            ("quantifier", Some(CallKind::Quantifier)),
            ("narrator", Some(CallKind::Impersonate)),
            ("quantifier", Some(CallKind::Quantifier)),
            ("options", Some(CallKind::Options)),
            ("narrator", Some(CallKind::Rewrite)),
        ]
    );

    let panel = fetch_part(&app, "llm-messages").await;
    for label in [
        r#"<span class="llm-message-kind">Narration</span>"#,
        r#"<span class="llm-message-kind">Quantifier</span>"#,
        r#"<span class="llm-message-kind">Event</span>"#,
        r#"<span class="llm-message-kind">Impersonate</span>"#,
        r#"<span class="llm-message-kind">Options</span>"#,
        r#"<span class="llm-message-kind">Rewrite</span>"#,
    ] {
        assert!(panel.contains(label), "panel must show {label}: {panel}");
    }

    let (mem_app, mem_state, _storage, _game) = story_at_a_cut_app(Arc::new(
        ScriptedModel::new()
            .story_memory(TALE_OF_THE_INN_ENTRIES)
            .turn("The scene moves on.")
            .story_memory(TALE_OF_THE_INN_ENTRIES),
    ));
    assert!(
        post_action(&mem_app, "continue")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&mem_state, 2000).await);
    let mem_recorded = mem_state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed");
    let mem_pairs: Vec<(&str, Option<CallKind>)> = mem_recorded
        .iter()
        .map(|m| (m.agent_name.as_str(), m.call_kind))
        .collect();
    assert_eq!(
        mem_pairs,
        vec![
            ("memory", Some(CallKind::StoryMemory)),
            ("narrator", Some(CallKind::Narration)),
            ("quantifier", Some(CallKind::Quantifier)),
            ("memory", Some(CallKind::StoryMemory)),
        ]
    );
    let mem_panel = fetch_part(&mem_app, "llm-messages").await;
    assert!(
        mem_panel.contains(r#"<span class="llm-message-kind">Story memory</span>"#),
        "panel must show Story memory kind: {mem_panel}"
    );
}

// [docs/specs/llm_messages.md] SCENARIO: 33.11
#[tokio::test]
async fn test_llm_messages_game_filter_defaults_to_active_and_switches_http() {
    let (app, state, storage, other_id) = two_game_app();
    let active = active_game_of(&state);
    let other = GameId(other_id);
    seed(
        &storage,
        &[
            LlmMessage {
                call_kind: Some(CallKind::Narration),
                ..attempt_of(active, -30)
            },
            LlmMessage {
                call_kind: Some(CallKind::Impersonate),
                ..attempt_of(other, -20)
            },
            LlmMessage {
                game: None,
                call_kind: Some(CallKind::Quantifier),
                ..full_attempt(-10)
            },
        ],
    );
    let active_msg = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::Game(active), 10)
        .unwrap()[0]
        .id;
    let other_msg = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::Game(other), 10)
        .unwrap()[0]
        .id;
    let all_msgs = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .unwrap();
    let deleted_msg = all_msgs
        .iter()
        .find(|m| m.game.is_none())
        .expect("deleted game message exists")
        .id;

    let default_panel = fetch_part(&app, "llm-messages").await;
    assert_eq!(
        selected_value(&default_panel, "llm-messages-game-filter"),
        active.to_string()
    );
    assert!(default_panel.contains(&card_of(active_msg)));
    assert!(!default_panel.contains(&card_of(other_msg)));
    assert!(!default_panel.contains(&card_of(deleted_msg)));

    let other_body = fetch_body(
        &app,
        &format!("/screen?parts=llm-messages&llm_game={other_id}"),
    )
    .await;
    assert_eq!(
        selected_value(&other_body, "llm-messages-game-filter"),
        other_id.to_string()
    );
    assert!(!other_body.contains(&card_of(active_msg)));
    assert!(other_body.contains(&card_of(other_msg)));
    assert!(!other_body.contains(&card_of(deleted_msg)));

    let all_body = fetch_body(&app, "/screen?parts=llm-messages&llm_game=all").await;
    assert_eq!(selected_value(&all_body, "llm-messages-game-filter"), "all");
    assert!(all_body.contains(&card_of(active_msg)));
    assert!(all_body.contains(&card_of(other_msg)));
    assert!(all_body.contains(&card_of(deleted_msg)));
    let option_values: Vec<String> = options_of_select(&all_body, "llm-messages-game-filter")
        .into_iter()
        .map(|opt| opt.value)
        .collect();
    assert!(option_values.contains(&"all".to_string()));
    assert!(option_values.contains(&active.to_string()));
    assert!(option_values.contains(&other_id.to_string()));

    let unknown_body = fetch_body(&app, "/screen?parts=llm-messages&llm_game=999999").await;
    assert_eq!(
        selected_value(&unknown_body, "llm-messages-game-filter"),
        active.to_string()
    );
    assert!(unknown_body.contains(&card_of(active_msg)));
    assert!(!unknown_body.contains(&card_of(other_msg)));
    assert!(!unknown_body.contains(&card_of(deleted_msg)));

    let no_game_storage = Arc::new(empty_sqlite_storage());
    seed(
        &no_game_storage,
        &[LlmMessage {
            game: None,
            call_kind: Some(CallKind::Quantifier),
            ..full_attempt(-10)
        }],
    );
    let (no_game_app, no_game_state) = TestAppBuilder::default_test()
        .storage(Arc::clone(&no_game_storage))
        .skip_seeding(true)
        .build_with_state();
    let no_game_msg = no_game_state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 10)
        .expect("query succeeds")[0]
        .id;
    for uri in [
        "/screen?parts=llm-messages",
        "/screen?parts=llm-messages&llm_game=999999",
    ] {
        let no_active_body = fetch_body(&no_game_app, uri).await;
        assert_eq!(
            selected_value(&no_active_body, "llm-messages-game-filter"),
            "all"
        );
        assert!(no_active_body.contains(&card_of(no_game_msg)));
    }
}

// [docs/specs/llm_messages.md] SCENARIO: 33.12
#[tokio::test]
async fn test_invalid_llm_game_query_answers_400_and_renders_nothing_http() {
    let (app, _state, _storage) = app_with_script(ScriptedModel::new());

    for value in ["0", "-1", "two", ""] {
        let (status, body) = fetch_answer(
            &app,
            &format!("/screen?parts=llm-messages&llm_game={value}"),
        )
        .await;
        assert_eq!(status, StatusCode::BAD_REQUEST, "llm_game={value:?}");
        assert!(
            body.contains("llm_game"),
            "llm_game={value:?}: the body names it: {body}"
        );
        assert!(
            !body.contains("<template"),
            "llm_game={value:?}: no part: {body}"
        );
    }
}

// [docs/specs/llm_messages.md] SCENARIO: 33.13
#[tokio::test]
async fn test_narration_and_event_show_non_error_unprompted_badge_and_keep_role_health_http() {
    let always_on = TestCharacter::named("character_1", "Test Character");
    let loaded_keyed = TestCharacter::named("katryn", "Katryn");
    let unloaded_keyed = TestCharacter::named("octal", "Octal <script>alert(1)</script>");
    let mut trigger =
        TestTrigger::times_met("character_1", "Test Character", ComparisonOperator::Eq, 0);
    trigger.loads.lore = vec!["seal".to_string()];
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "character_1".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            },
            CharacterMode {
                character_id: "octal".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Octal".to_string()],
            },
        ],
        entries: vec![
            LoreEntry {
                key: "seal".to_string(),
                name: "Broken Seal".to_string(),
                text: "Loaded by the trigger.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["seal".to_string()],
            },
            LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Unloaded vault lore.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            },
        ],
    };
    let data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .characters(vec![always_on, loaded_keyed, unloaded_keyed])
        .trigger(trigger)
        .lorebook(lorebook)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .narration("Test Character and Katryn whisper about Octal.")
            .after_narration(analysis_report(&["character_1"], None))
            .event_narration("The seal cracks inside the vault.")
            .after_narration(analysis_report(&["character_1"], None)),
    );
    let (app, state, _) = crate::support::app_wiring::app_with_data_and_script(data, model);

    let resp = post_action(&app, "Ask Katryn what happened.").await;
    assert!(resp.status().is_success());
    assert!(wait_settled(&state, 2000).await);

    let recorded = state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed");
    let narration_row = recorded
        .iter()
        .find(|m| m.call_kind == Some(CallKind::Narration))
        .expect("Narration row recorded");
    assert_eq!(
        narration_row.unprompted_entries,
        vec![UnpromptedEntry {
            kind: UnpromptedEntryKind::Character,
            key: "octal".to_string(),
            name: "Octal <script>alert(1)</script>".to_string(),
        }]
    );
    assert_eq!(narration_row.error_message, None);

    let event_row = recorded
        .iter()
        .find(|m| m.call_kind == Some(CallKind::Event))
        .expect("Event row recorded");
    assert_eq!(
        event_row.unprompted_entries,
        vec![UnpromptedEntry {
            kind: UnpromptedEntryKind::Lore,
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
        }]
    );
    assert_eq!(event_row.error_message, None);

    let panel = fetch_part(&app, "llm-messages").await;
    assert!(
        panel.contains(r#"<span class="llm-message-unprompted">UNPROMPTED: 1</span>"#),
        "panel shows non-error unprompted badge: {panel}"
    );
    assert!(
        panel.contains("Octal &#60;script&#62;alert(1)&#60;/script&#62;")
            && panel.contains("Obsidian Vault"),
        "panel lists unprompted entries and escapes HTML: {panel}"
    );
    assert!(
        !panel.contains("<script>alert(1)</script>"),
        "XSS script tag must be escaped: {panel}"
    );
    assert!(
        !panel.contains("Katryn") && !panel.contains("Broken Seal"),
        "prompt-loaded entries must not show as unprompted: {panel}"
    );
    assert!(
        !panel.contains("llm-message-error") && !panel.contains(">ERROR<"),
        "unprompted badge must not mark rows as errors: {panel}"
    );

    let narration_record = fetch_body(
        &app,
        &format!("/fragment/llm-messages/{}", narration_row.id),
    )
    .await;
    assert!(
        narration_record.contains("UNPROMPTED: 1")
            && narration_record.contains("Octal &#60;script&#62;alert(1)&#60;/script&#62;")
            && narration_record.contains("(octal)"),
        "record dialog shows unprompted badge and escaped entry list: {narration_record}"
    );
    assert!(
        !narration_record.contains("<script>alert(1)</script>")
            && !narration_record.contains("llm-message-failure"),
        "record escapes HTML and holds no failure block: {narration_record}"
    );

    let event_record = fetch_body(&app, &format!("/fragment/llm-messages/{}", event_row.id)).await;
    assert!(
        event_record.contains("UNPROMPTED: 1")
            && event_record.contains("Obsidian Vault")
            && event_record.contains("(vault)")
            && !event_record.contains("llm-message-failure"),
        "event record dialog shows unprompted badge and entry list with no failure: {event_record}"
    );

    let banner = fetch_part(&app, "failure-banner").await;
    assert!(
        banner.trim().is_empty(),
        "Role health stays healthy with no failure banner: {banner}"
    );
    let settings = fetch_part(&app, "settings").await;
    assert!(
        settings.contains("role-health healthy") && !settings.contains("role-health degraded"),
        "Narrator Role health remains Healthy: {settings}"
    );
}

// [docs/specs/llm_messages.md] SCENARIO: 33.14
#[tokio::test]
async fn test_non_narration_calls_record_no_unprompted_entries_http() {
    let always_on = TestCharacter::named("character_1", "Test Character");
    let unloaded_keyed = TestCharacter::named("katryn", "Katryn");
    let lorebook = Lorebook {
        character_modes: vec![
            CharacterMode {
                character_id: "character_1".to_string(),
                mode: EntryMode::AlwaysOn,
                keys: vec![],
            },
            CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            },
        ],
        entries: vec![LoreEntry {
            key: "vault".to_string(),
            name: "Obsidian Vault".to_string(),
            text: "Beneath the chapel.".to_string(),
            mode: EntryMode::Keyed,
            keys: vec!["vault".to_string()],
        }],
    };
    let data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .characters(vec![always_on, unloaded_keyed])
        .lorebook(lorebook)
        .build();
    let model = Arc::new(
        ScriptedModel::new()
            .options("<suggestion>Ask Katryn about the vault</suggestion>")
            .narration("I glance at Katryn beside the vault.")
            .after_narration(analysis_report_of_new_place(
                "vault",
                "Katryn guards the vault.",
            ))
            .narration("Draft naming Katryn and the vault."),
    );
    let (app, state, _) = crate::support::app_wiring::app_with_data_and_script(data, model);

    assert!(post_action(&app, "/options").await.status().is_success());
    assert!(wait_settled(&state, 2000).await);
    assert!(
        post_action(&app, "/impersonate hello")
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    let last_id = state
        .game_view_query
        .story_messages(active_game_of(&state))
        .expect("story_messages should succeed")
        .last()
        .expect("story has messages")
        .id;
    assert!(
        post_form(&app, "/rewrite", &format!("message={last_id}&request=Edit"))
            .await
            .status()
            .is_success()
    );
    assert!(wait_settled(&state, 2000).await);

    let mem_data = TestDataBuilder::default_test()
        .map(TestMap::single_room("room_1"))
        .characters(vec![
            TestCharacter::named("character_1", "Test Character"),
            TestCharacter::named("katryn", "Katryn"),
        ])
        .lorebook(Lorebook {
            character_modes: vec![CharacterMode {
                character_id: "katryn".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["Katryn".to_string()],
            }],
            entries: vec![LoreEntry {
                key: "vault".to_string(),
                name: "Obsidian Vault".to_string(),
                text: "Beneath the chapel.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["vault".to_string()],
            }],
        })
        .build();
    let mem_model = Arc::new(
        ScriptedModel::new()
            .story_memory(r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1", "place": "Inn", "took_part": [], "others": [], "what_happened": "Katryn saw the vault."}]}"#)
            .turn("The room stays quiet.")
            .story_memory(r#"{"entries": [{"from": 1, "to": 1, "time": "Day 1", "place": "Inn", "took_part": [], "others": [], "what_happened": "Katryn saw the vault."}]}"#),
    );
    let (mem_app, mem_state, _mem_storage, _mem_game) =
        crate::support::app_wiring::padded_story_app_over(
            mem_model,
            crate::support::app_wiring::story_connection(Some(
                crate::support::app_wiring::CUTTING_WINDOW,
            )),
            mem_data,
            empty_sqlite_storage(),
            crate::support::app_wiring::CUTTING_PADDING,
        );
    assert!(post_action(&mem_app, "wait").await.status().is_success());
    assert!(wait_settled(&mem_state, 2000).await);

    let mut seen_kinds = Vec::new();
    for (router, app_state) in [(&app, &state), (&mem_app, &mem_state)] {
        let recorded = app_state
            .game_view_query
            .list_latest_llm_messages(LlmMessagesFilter::All, 50)
            .expect("list_latest_llm_messages should succeed");
        for row in &recorded {
            if let Some(kind) = row.call_kind {
                seen_kinds.push(kind);
            }
            assert!(
                row.unprompted_entries.is_empty(),
                "call {:?} must record no unprompted entries: {:?}",
                row.call_kind,
                row.unprompted_entries
            );
            let detail = fetch_body(router, &format!("/fragment/llm-messages/{}", row.id)).await;
            assert!(
                !detail.contains("UNPROMPTED:"),
                "non-narration record {:?} must show no unprompted badge: {detail}",
                row.call_kind
            );
        }
        let panel = fetch_part(router, "llm-messages").await;
        assert!(
            !panel.contains("UNPROMPTED:") && !panel.contains("llm-message-unprompted"),
            "panel must show no unprompted badge for non-narration calls: {panel}"
        );
    }
    for expected in [
        CallKind::Options,
        CallKind::Impersonate,
        CallKind::Quantifier,
        CallKind::Rewrite,
        CallKind::StoryMemory,
    ] {
        assert!(
            seen_kinds.contains(&expected),
            "expected non-narration call {expected:?} in {seen_kinds:?}"
        );
    }
}
