use std::sync::Arc;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::llm_message::{LlmMessage, LlmMessagesFilter};
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::domain::model::settings::AppSettings;
use chronicler_engine::test_support::{
    empty_sqlite_storage, seed_default_preset, sent_system_text, sent_user_text, ScriptedModel,
    TestDataBuilder, TestMap, TestPersona, TestWorld,
};

use super::{
    assert_accepted, assert_turn, between, chat_block, current_text_block, form_text, whole_prompt,
    Rewrite, DRAFT_ONE, DRAFT_TWO, NARRATION,
};
use crate::support::app_wiring::app_with_production_graph_over;
use crate::support::http_fixtures::{mock_connection, post_create_game, seed_offered_set, story_of};
use crate::support::http_requests::{fetch_part, fetch_status_label, post_form, wait_settled};

const LONGER: &str = "The old door opens with a long, slow creak.";

// [docs/specs/rewrite.md] SCENARIO: 47.1
#[tokio::test]
async fn test_a_request_writes_a_draft_and_the_story_stays_as_it_was() {
    let rewrite = Rewrite::after_a_narration(|model| model.narration(LONGER)).await;
    seed_offered_set(&rewrite.state, &["Knock", "Wait"]);
    let narration = rewrite.last().id;

    rewrite.ask(narration, "Make it longer").await;

    let panel = rewrite.panel(narration).await;
    assert!(
        panel.contains(&format!("<div class=\"rewrite-current\">{NARRATION}</div>")),
        "the panel shows the current text: {panel}"
    );
    assert_turn(&panel, 0, "Make it longer", Some(LONGER));
    let message = rewrite.message(narration);
    assert_eq!(message.swipes.len(), 1, "the Narration keeps 1 Swipe");
    assert_eq!(message.text(), NARRATION);
    assert_eq!(fetch_status_label(&rewrite.app).await, "Ready");
    let dock = fetch_part(&rewrite.app, "options-dock").await;
    assert!(
        dock.contains("Knock") && dock.contains("Wait"),
        "the dock shows the Options it showed before: {dock}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.2
#[tokio::test]
async fn test_the_draft_prompt_shows_the_story_as_a_retry_and_ends_with_the_closing_block() {
    let rewrite = Rewrite::new(ScriptedModel::new().turn(NARRATION).narration(DRAFT_ONE));
    rewrite
        .save_game_settings(|settings| {
            settings.authors_note = "Write in the present tense.".to_string();
        })
        .await;
    rewrite.act("open the door").await;
    let narration = rewrite.last().id;

    rewrite.ask(narration, "Make it longer").await;

    let call = rewrite.last_draft_call();
    let prompt = whole_prompt(&call);
    assert!(
        prompt.contains("You are a test narrator."),
        "the System preset: {prompt}"
    );
    assert!(
        prompt.contains("<CharacterCards>"),
        "the Character cards: {prompt}"
    );
    assert!(
        prompt.contains("<CharactersPresent>"),
        "the Characters present: {prompt}"
    );
    assert!(
        prompt.contains("Write in the present tense."),
        "the Author's Note: {prompt}"
    );
    let last = call.parts.last().expect("the call has parts");
    assert_eq!(
        between(&last.text, "<LastMessage>\n", "\n</LastMessage>"),
        "open the door",
        "the history ends with the Input: {prompt}"
    );
    assert_eq!(
        prompt.matches(NARRATION).count(),
        1,
        "the Narration shows only in <CurrentText>, as no history entry: {prompt}"
    );
    let closing = last.text.trim_end();
    assert!(
        closing.ends_with("</Rewrite>"),
        "the last block is <Rewrite>: {closing}"
    );
    assert_eq!(current_text_block(&call), NARRATION);
    assert_eq!(chat_block(&call), "<Request>Make it longer</Request>");
    assert!(
        !prompt.contains("<PlayerInput>") && !prompt.contains("<Guide>"),
        "no <PlayerInput> and no <Guide>: {prompt}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.3
#[tokio::test]
async fn test_a_comment_writes_a_draft_that_revises_the_shown_draft() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).narration(DRAFT_TWO)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Make it longer").await;

    rewrite.ask(narration, "Less dialogue").await;

    assert_eq!(
        chat_block(&rewrite.last_draft_call()),
        "<Request>Make it longer</Request>\n<Draft>Draft one.</Draft>\n<Request>Less dialogue</Request>"
    );
    let panel = rewrite.panel(narration).await;
    assert_turn(&panel, 0, "Make it longer", Some(DRAFT_ONE));
    assert_turn(&panel, 1, "Less dialogue", Some(DRAFT_TWO));
    assert_eq!(rewrite.message(narration).swipes.len(), 1);
}

// [docs/specs/rewrite.md] SCENARIO: 47.4
#[tokio::test]
async fn test_another_draft_from_the_same_point_leaves_the_drafts_of_the_last_request_out() {
    let rewrite =
        Rewrite::after_a_narration(|model| model.narration(DRAFT_ONE).narration(DRAFT_TWO)).await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Make it longer").await;

    rewrite.ask_again(narration).await;

    let chat = chat_block(&rewrite.last_draft_call());
    assert_eq!(chat, "<Request>Make it longer</Request>");
    assert!(!chat.contains(DRAFT_ONE), "{chat}");
    let panel = rewrite.panel(narration).await;
    assert_turn(&panel, 0, "Make it longer", Some(DRAFT_TWO));
    assert_eq!(rewrite.chat(narration).requests[0].drafts.len(), 2);
    assert!(
        panel.contains("<span class=\"rewrite-draft-counter\">2 / 2</span>"),
        "{panel}"
    );
}

// [docs/specs/rewrite.md] SCENARIO: 47.5
#[tokio::test]
async fn test_a_show_makes_another_draft_shown_and_the_next_comment_revises_it() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .narration(DRAFT_TWO)
            .narration("Draft three.")
    })
    .await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Make it longer").await;
    rewrite.ask_again(narration).await;
    let first = rewrite.draft_id(narration, DRAFT_ONE);

    assert_accepted(rewrite.show(narration, first).await, "POST /rewrite/show").await;

    let panel = rewrite.panel(narration).await;
    assert_turn(&panel, 0, "Make it longer", Some(DRAFT_ONE));
    assert!(
        panel.contains("<span class=\"rewrite-draft-counter\">1 / 2</span>"),
        "{panel}"
    );
    rewrite.ask(narration, "Shorter").await;
    let chat = chat_block(&rewrite.last_draft_call());
    assert_eq!(
        chat,
        "<Request>Make it longer</Request>\n<Draft>Draft one.</Draft>\n<Request>Shorter</Request>"
    );
    assert!(!chat.contains(DRAFT_TWO));
}

// [docs/specs/rewrite.md] SCENARIO: 47.6
#[tokio::test]
async fn test_only_the_last_request_offers_the_draft_arrows_and_every_draft_its_use() {
    let rewrite = Rewrite::after_a_narration(|model| {
        model
            .narration(DRAFT_ONE)
            .narration(DRAFT_TWO)
            .narration("Draft three.")
            .narration("Draft four.")
    })
    .await;
    let narration = rewrite.last().id;
    rewrite.ask(narration, "Make it longer").await;
    rewrite.ask_again(narration).await;
    rewrite.ask(narration, "Shorter").await;
    rewrite.ask_again(narration).await;

    let panel = rewrite.panel(narration).await;
    let turns = super::turns(&panel);
    assert_eq!(turns.len(), 2, "{panel}");
    assert_turn(&panel, 0, "Make it longer", Some(DRAFT_TWO));
    assert!(
        !turns[0].contains("rewrite-draft-arrow") && !turns[0].contains("rewrite-draft-counter"),
        "the first request shows no Draft arrows: {}",
        turns[0]
    );
    assert_turn(&panel, 1, "Shorter", Some("Draft four."));
    assert!(
        turns[1].contains("rewrite-draft-prev")
            && turns[1].contains("rewrite-draft-new")
            && turns[1].contains("<span class=\"rewrite-draft-counter\">2 / 2</span>"),
        "the last request shows the Draft arrows: {}",
        turns[1]
    );
    for turn in turns {
        assert_eq!(turn.matches("rewrite-draft-text").count(), 1, "{turn}");
        assert!(
            turn.contains("class=\"rewrite-use\""),
            "a Use control: {turn}"
        );
    }
}

fn slot_settings() -> AppSettings {
    AppSettings {
        connections: vec![
            mock_connection("conn-a", "model-a"),
            mock_connection("conn-b", "model-b"),
        ],
        narration_connection_id: "conn-a".into(),
        quantifier_connection_id: "conn-a".into(),
        impersonate_connection_id: Some("conn-b".into()),
        ..AppSettings::default()
    }
}

async fn production_game() -> (axum::Router, AppState) {
    let storage = Arc::new(empty_sqlite_storage());
    storage
        .seed_world(&TestWorld::minimal(), &TestMap::single_room("start"))
        .expect("the World seeds");
    let persona = TestPersona::standard();
    storage
        .seed_persona(&persona.key, None, &persona)
        .expect("the Persona seeds");
    seed_default_preset(&storage);
    let (app, state, _storage) = app_with_production_graph_over(storage, slot_settings());
    let created = post_create_game(&app, &state, "test", "hero").await;
    assert!(created.status().is_success(), "the Game is created");
    assert!(wait_settled(&state, 2000).await, "the create settles");
    (app, state)
}

async fn settled_post(app: &axum::Router, state: &AppState, uri: &str, body: &str) {
    let response = post_form(app, uri, body).await;
    assert!(response.status().is_success(), "POST {uri} is accepted");
    assert!(wait_settled(state, 2000).await, "POST {uri} settles");
}

fn newest_narrator_record(state: &AppState) -> LlmMessage {
    state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 20)
        .expect("the LLM messages read back")
        .into_iter()
        .filter(|message| message.agent_name == "narrator")
        .max_by_key(|message| message.id)
        .expect("a narrator call is recorded")
}

async fn draft_record_of(app: &axum::Router, state: &AppState, request: &str) -> String {
    let last = story_of(state).pop().expect("a story").id;
    settled_post(
        app,
        state,
        "/rewrite",
        &format!("message={last}&request={}", form_text(request)),
    )
    .await;
    let record = newest_narrator_record(state);
    let prompt = format!("{}\n{}", sent_system_text(&record), sent_user_text(&record));
    assert!(prompt.contains("<Rewrite>"), "the Draft call: {prompt}");
    format!("{}\n{prompt}", record.model_name)
}

const SYSTEM_MARK: &str = "You are a test";
const IMPERSONATE_MARK: &str = "You are writing as";

// [docs/specs/rewrite.md] SCENARIO: 47.7
#[tokio::test]
async fn test_a_draft_of_a_narration_uses_the_system_preset_and_of_an_input_the_impersonate_slot() {
    let (app, state) = production_game().await;
    settled_post(&app, &state, "/action", "command=look").await;
    let record = draft_record_of(&app, &state, "Shorter").await;
    assert!(record.starts_with("model-a\n"), "Connection A: {record}");
    assert!(record.contains(SYSTEM_MARK), "{record}");
    assert!(!record.contains(IMPERSONATE_MARK), "{record}");
    assert!(record.contains("That Message is a Narration."), "{record}");
    assert!(record.contains("<CharacterCards>"), "{record}");
    assert!(record.contains("<CharactersPresent>"), "{record}");
    assert!(
        record.contains("Secrets work as dramatic irony:"),
        "{record}"
    );

    let (typed_app, typed_state) = production_game().await;
    settled_post(&typed_app, &typed_state, "/action", "command=I+walk+north.").await;
    let narration = story_of(&typed_state).pop().expect("a story").id;
    settled_post(
        &typed_app,
        &typed_state,
        "/history/delete",
        &format!("message={narration}"),
    )
    .await;
    let (impersonate_app, impersonate_state) = production_game().await;
    settled_post(
        &impersonate_app,
        &impersonate_state,
        "/action",
        "command=/impersonate+I+walk+north.",
    )
    .await;

    let persona = TestPersona::standard().sheet.name;
    for (label, app, state) in [
        ("a typed Input", &typed_app, &typed_state),
        ("an Impersonate Input", &impersonate_app, &impersonate_state),
    ] {
        let last = story_of(state).pop().expect("a story");
        assert_eq!(last.message_type, MessageType::Input, "{label} is last");
        let record = draft_record_of(app, state, "Say it with more fear").await;
        assert!(
            record.starts_with("model-b\n"),
            "{label}: Connection B: {record}"
        );
        assert!(record.contains(IMPERSONATE_MARK), "{label}: {record}");
        assert!(!record.contains(SYSTEM_MARK), "{label}: {record}");
        assert!(
            record.contains("<CharacterCards>"),
            "{label}: Input Draft reads loaded <CharacterCards> per Decision 4: {record}"
        );
        assert!(
            record.contains("Secrets work as dramatic irony:"),
            "{label}: Input Draft keeps dramatic-irony closing line per Decision 4: {record}"
        );
        assert!(
            record.contains("<CharactersPresent>"),
            "{label}: Input Draft keeps present names: {record}"
        );
        assert!(
            record.contains(&format!(
                "That Message is an Input of {persona}, written as {persona}."
            )),
            "{label}: {record}"
        );
    }
}

// [docs/specs/rewrite.md] SCENARIO: 47.8
#[tokio::test]
async fn test_a_draft_of_the_opening_reads_the_new_authors_note_and_shows_the_opening_once() {
    let rewrite = Rewrite::new(ScriptedModel::new().narration(DRAFT_ONE));
    rewrite
        .save_game_settings(|settings| settings.authors_note = "A cold, grey style.".to_string())
        .await;
    let opening = rewrite.last();
    assert_eq!(rewrite.story().len(), 1, "the story holds only its opening");

    rewrite.ask(opening.id, "Fit the new style").await;

    let call = rewrite.last_draft_call();
    let prompt = whole_prompt(&call);
    assert!(prompt.contains("A cold, grey style."), "{prompt}");
    let opening_text = opening.text().to_string();
    assert_eq!(
        prompt.matches(opening_text.as_str()).count(),
        1,
        "the opening shows once: {prompt}"
    );
    assert_eq!(current_text_block(&call), opening_text);
    assert!(!prompt.contains("<StoryMemory>"), "{prompt}");
    assert_eq!(
        call.parts.len(),
        2,
        "the system part and the closing part, with no history entry: {:?}",
        call.parts
    );
    let after = rewrite.message(opening.id);
    assert_eq!(after.swipes.len(), 1);
    assert_eq!(after.text(), opening_text);
}

// [docs/specs/rewrite.md] SCENARIO: 47.71
#[tokio::test]
async fn test_a_rewrite_request_replaces_user_placeholder_while_filtering_other_macros() {
    let data = TestDataBuilder::default_test()
        .persona(TestPersona::named("Julian"))
        .build();
    let rewrite = Rewrite::over(
        data,
        ScriptedModel::new().turn(NARRATION).narration(DRAFT_ONE),
    );
    rewrite.act("open the door").await;
    let narration = rewrite.last().id;

    rewrite
        .ask(narration, "Have {{user}} speak like {{system}}")
        .await;

    let panel = rewrite.panel(narration).await;
    assert_turn(
        &panel,
        0,
        "Have Julian speak like {{system}}",
        Some(DRAFT_ONE),
    );
    let chat = chat_block(&rewrite.last_draft_call());
    assert_eq!(chat, "<Request>Have Julian speak like [FILTERED]</Request>");
}
