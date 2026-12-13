use std::sync::Arc;

use axum::body::Body;
use axum::http::StatusCode;
use axum::response::Response;
use chronicler_engine::adapters::driven::storage::Storage;
use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::agent::Role;
use chronicler_engine::domain::model::game::{GameId, GameSettings};
use chronicler_engine::domain::model::message::Message;
use chronicler_engine::domain::model::rewrite::RewriteChat;
use chronicler_engine::test_support::{active_game_of, ModelCall, ScriptedModel, TestData};

use crate::support::app_wiring::{app_with_data_and_script, app_with_script};
use crate::support::http_fixtures::{active_game, game_settings_body, story_of};
use crate::support::http_requests::{
    fetch_answer, post_action, post_form, response_body, templates_of, wait_settled,
};

mod failures;
mod panel;
mod refusals;
mod story;
mod using;
mod writing;

pub(crate) const NARRATION: &str = "The door creaks open.";
pub(crate) const DRAFT_ONE: &str = "Draft one.";
pub(crate) const DRAFT_TWO: &str = "Draft two.";

pub(crate) struct Rewrite {
    pub app: axum::Router,
    pub state: AppState,
    pub model: Arc<ScriptedModel>,
}

impl Rewrite {
    pub fn new(model: ScriptedModel) -> Self {
        let model = Arc::new(model);
        let (app, state, _storage) = app_with_script(Arc::clone(&model));
        Self { app, state, model }
    }

    pub fn over(data: TestData, model: ScriptedModel) -> Self {
        let model = Arc::new(model);
        let (app, state, _storage) = app_with_data_and_script(data, Arc::clone(&model));
        Self { app, state, model }
    }

    pub async fn after_a_narration(later: impl FnOnce(ScriptedModel) -> ScriptedModel) -> Self {
        let rewrite = Self::new(later(ScriptedModel::new().turn(NARRATION)));
        rewrite.act("open the door").await;
        rewrite
    }

    pub fn storage(&self) -> &Storage {
        &self.state.job_deps.storage
    }

    pub fn game(&self) -> GameId {
        active_game_of(&self.state)
    }

    pub async fn act(&self, command: &str) {
        assert!(post_action(&self.app, command).await.status().is_success());
        self.settle().await;
    }

    pub async fn settle(&self) {
        assert!(
            wait_settled(&self.state, 5000).await,
            "the Job should settle"
        );
    }

    pub fn story(&self) -> Vec<Message> {
        story_of(&self.state)
    }

    pub fn last(&self) -> Message {
        self.story().pop().expect("the Game holds a story")
    }

    pub fn message(&self, id: u64) -> Message {
        self.story()
            .into_iter()
            .find(|message| message.id == id)
            .expect("the story holds the Message")
    }

    pub fn room(&self) -> String {
        self.state
            .game_view_query
            .get_debug_state(self.game())
            .expect("the debug state reads")
            .current_room_id
    }

    pub async fn draft(&self, message: u64, request: &str, text: &str) -> u64 {
        self.ask(message, request).await;
        self.draft_id(message, text)
    }

    pub async fn rewrite(&self, message: u64, request: &str) -> Response<Body> {
        post_form(
            &self.app,
            "/rewrite",
            &format!("message={message}&request={}", form_text(request)),
        )
        .await
    }

    pub async fn new_draft(&self, message: u64) -> Response<Body> {
        post_form(
            &self.app,
            "/rewrite/new-draft",
            &format!("message={message}"),
        )
        .await
    }

    pub async fn show(&self, message: u64, draft: u64) -> Response<Body> {
        post_form(
            &self.app,
            "/rewrite/show",
            &format!("message={message}&draft={draft}"),
        )
        .await
    }

    pub async fn use_draft(&self, message: u64, draft: u64) -> Response<Body> {
        post_form(
            &self.app,
            "/rewrite/use",
            &format!("message={message}&draft={draft}"),
        )
        .await
    }

    pub async fn ask(&self, message: u64, request: &str) {
        assert_accepted(self.rewrite(message, request).await, "POST /rewrite").await;
        self.settle().await;
    }

    pub async fn ask_again(&self, message: u64) {
        assert_accepted(self.new_draft(message).await, "POST /rewrite/new-draft").await;
        self.settle().await;
    }

    pub async fn use_and_settle(&self, message: u64, draft: u64) {
        assert_accepted(self.use_draft(message, draft).await, "POST /rewrite/use").await;
        self.settle().await;
    }

    pub fn chat(&self, message: u64) -> RewriteChat {
        self.state
            .game_view_query
            .rewrite_panel(self.game(), message)
            .expect("the panel reads")
            .expect("the story holds the Message")
            .chat
    }

    pub fn draft_id(&self, message: u64, text: &str) -> u64 {
        self.chat(message)
            .requests
            .iter()
            .flat_map(|request| &request.drafts)
            .find(|draft| draft.text == text)
            .unwrap_or_else(|| panic!("the chat holds the Draft {text:?}"))
            .id
    }

    pub async fn panel(&self, message: u64) -> String {
        panel_of(&self.app, message).await
    }

    pub fn draft_calls(&self) -> Vec<ModelCall> {
        self.model
            .calls()
            .into_iter()
            .filter(|call| call.role == Role::Narrator && call.user_prompt().contains("<Rewrite>"))
            .collect()
    }

    pub fn last_draft_call(&self) -> ModelCall {
        self.draft_calls().pop().expect("a Draft call")
    }

    pub fn calls_of(&self, role: Role) -> usize {
        self.model
            .calls()
            .iter()
            .filter(|call| call.role == role)
            .count()
    }

    pub async fn save_game_settings(&self, change: impl FnOnce(&mut GameSettings)) {
        let game = active_game(&self.state);
        let mut settings = game.settings.clone();
        change(&mut settings);
        let response = post_form(
            &self.app,
            &format!("/games/{}/settings", game.id),
            &game_settings_body(&game.display_name, &settings),
        )
        .await;
        assert!(
            response.status().is_success(),
            "the Save of the Game settings should succeed"
        );
    }
}

pub(crate) fn form_text(text: &str) -> String {
    text.replace(' ', "+")
}

pub(crate) async fn assert_accepted(response: Response<Body>, label: &str) {
    assert_eq!(response.status(), StatusCode::OK, "{label} is accepted");
    assert_eq!(response_body(response).await, "", "{label}: an empty body");
}

pub(crate) async fn panel_of(app: &axum::Router, message: u64) -> String {
    let (status, body) = fetch_answer(
        app,
        &format!("/screen?parts=rewrite-panel&rewrite_message={message}"),
    )
    .await;
    assert_eq!(status, StatusCode::OK, "the panel part renders: {body}");
    let mut templates = templates_of(&body);
    assert_eq!(templates.len(), 1, "one template in {body}");
    templates.remove(0).1
}

pub(crate) fn turns(panel: &str) -> Vec<&str> {
    panel.split("<li class=\"rewrite-turn\">").skip(1).collect()
}

pub(crate) fn assert_turn(panel: &str, index: usize, request: &str, draft: Option<&str>) {
    let turns = turns(panel);
    let turn = turns
        .get(index)
        .unwrap_or_else(|| panic!("the panel has a turn {index}: {panel}"));
    assert!(
        turn.contains(&format!("<div class=\"rewrite-request\">{request}</div>")),
        "turn {index} shows the request {request:?}: {turn}"
    );
    match draft {
        Some(text) => assert!(
            turn.contains(&format!("<div class=\"rewrite-draft-text\">{text}</div>")),
            "turn {index} shows the Draft {text:?}: {turn}"
        ),
        None => assert!(
            !turn.contains("rewrite-draft-text"),
            "turn {index} shows no Draft: {turn}"
        ),
    }
}

pub(crate) fn between<'a>(text: &'a str, open: &str, close: &str) -> &'a str {
    let start = text
        .find(open)
        .unwrap_or_else(|| panic!("{open} is in: {text}"))
        + open.len();
    let end = start
        + text[start..]
            .find(close)
            .unwrap_or_else(|| panic!("{close} is in: {text}"));
    &text[start..end]
}

pub(crate) fn chat_block(call: &ModelCall) -> String {
    between(&call.user_prompt(), "<Chat>\n", "\n</Chat>").to_string()
}

pub(crate) fn current_text_block(call: &ModelCall) -> String {
    between(&call.user_prompt(), "<CurrentText>\n", "\n</CurrentText>").to_string()
}

pub(crate) fn whole_prompt(call: &ModelCall) -> String {
    format!("{}\n{}", call.system_prompt(), call.user_prompt())
}
