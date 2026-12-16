use std::collections::{HashMap, VecDeque};
use std::sync::Arc;

use askama::Template;
use axum::body::Body;
use axum::extract::{Form, State};
use axum::http::StatusCode;
use axum::response::{IntoResponse, Response};
use serde::Deserialize;

use chronicler_engine::adapters::driving::http::rewrite::templates::{
    RewritePanelTemplate, RewritePanelView,
};
use chronicler_engine::adapters::driving::http::utils::answer_words::RefusalKind;
use chronicler_engine::adapters::driving::http::utils::error::{failed_answer, invalid_answer};
use chronicler_engine::adapters::driving::http::utils::handler_helpers::names_no_message;
use chronicler_engine::adapters::driving::http::utils::response::refused;
use chronicler_engine::application::games::view_query::RewritePanel;
use chronicler_engine::domain::model::rewrite::{ChatRefusal, ChatRequest, Draft, RewriteChat};
use chronicler_engine::domain::model::state::generation_status::{GenerationFailureKind, Step};

use super::{refuse_unless_last_message, story_entries, stub_busy, StubState, StubStatus};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum StubRewriteOutcome {
    Refused,
    Invalid,
    Failed,
}

impl StubRewriteOutcome {
    fn answer(self) -> Response<Body> {
        match self {
            Self::Refused => refused(RefusalKind::Busy),
            Self::Invalid => invalid_answer(ChatRefusal::EmptyRequest.line()),
            Self::Failed => failed_answer("Stub rewrite failure"),
        }
    }
}

pub(super) struct StubRewrite {
    chats: HashMap<u64, RewriteChat>,
    next_id: u64,
    hold_xhr: bool,
    hold_next_draft: bool,
    queued_drafts: VecDeque<String>,
    pending_draft: Option<(u64, String)>,
    outcome_override: Option<StubRewriteOutcome>,
}

impl StubRewrite {
    pub(super) fn new() -> Self {
        Self {
            chats: HashMap::new(),
            next_id: 1,
            hold_xhr: false,
            hold_next_draft: false,
            queued_drafts: VecDeque::new(),
            pending_draft: None,
            outcome_override: None,
        }
    }

    fn alloc_id(&mut self) -> u64 {
        let id = self.next_id;
        self.next_id += 1;
        id
    }

    fn take_draft_text(&mut self) -> String {
        self.queued_drafts
            .pop_front()
            .unwrap_or_else(|| "A stub Draft.".to_string())
    }
}

#[derive(Clone)]
pub struct StubRewriteHandle {
    pub(super) state: Arc<StubState>,
}

impl StubRewriteHandle {
    pub fn set_outcome(&self, outcome: Option<StubRewriteOutcome>) {
        self.state
            .rewrite
            .lock()
            .expect("stub rewrite lock poisoned")
            .outcome_override = outcome;
    }

    pub fn queue_draft(&self, text: &str) {
        self.state
            .rewrite
            .lock()
            .expect("stub rewrite lock poisoned")
            .queued_drafts
            .push_back(text.to_string());
    }

    pub fn hold_xhr(&self, hold: bool) {
        self.state
            .rewrite
            .lock()
            .expect("stub rewrite lock poisoned")
            .hold_xhr = hold;
    }

    pub fn release_xhr(&self) {
        self.state.rewrite_xhr_permits.add_permits(1);
    }

    pub fn set_hold_next_draft(&self, hold: bool) {
        self.state
            .rewrite
            .lock()
            .expect("stub rewrite lock poisoned")
            .hold_next_draft = hold;
    }

    pub fn complete_pending_draft(&self) {
        let mut rewrite = self
            .state
            .rewrite
            .lock()
            .expect("stub rewrite lock poisoned");
        let (message_id, text) = rewrite
            .pending_draft
            .take()
            .expect("no pending stub Draft to complete");
        let draft_id = rewrite.alloc_id();
        let request = rewrite
            .chats
            .get_mut(&message_id)
            .and_then(|chat| chat.requests.last_mut())
            .expect("pending Draft has a request");
        request.drafts.push(Draft {
            id: draft_id,
            text,
            used: false,
        });
        request.shown = Some(request.drafts.len() - 1);
        drop(rewrite);
        *self.state.status.lock().expect("stub status lock poisoned") = StubStatus::Idle;
        self.state.bump();
    }

    pub fn fail_pending_draft(&self, detail: &str) {
        self.state
            .rewrite
            .lock()
            .expect("stub rewrite lock poisoned")
            .pending_draft = None;
        *self.state.status.lock().expect("stub status lock poisoned") =
            StubStatus::Error(GenerationFailureKind::Other, detail.to_string());
        self.state.bump();
    }
}

#[derive(Deserialize)]
pub(super) struct RewriteRequestForm {
    #[serde(default)]
    message: Option<u64>,
    #[serde(default)]
    request: Option<String>,
}

#[derive(Deserialize)]
pub(super) struct RewriteDraftForm {
    #[serde(default)]
    message: Option<u64>,
    #[serde(default)]
    draft: Option<u64>,
}

pub(super) fn render_rewrite_panel_html(state: &StubState, message: Option<u64>) -> String {
    let Some(message_id) = message else {
        return String::new();
    };
    let entry = story_entries(state)
        .into_iter()
        .find(|entry| entry.id == message_id);
    let view = entry.map(|entry| {
        let rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
        let chat = rewrite.chats.get(&message_id).cloned().unwrap_or_default();
        let writing = rewrite
            .pending_draft
            .as_ref()
            .is_some_and(|(pending_id, _)| *pending_id == message_id);
        drop(rewrite);
        let busy = stub_busy(state).is_some();
        RewritePanelView::new(
            message_id,
            RewritePanel {
                current_text: entry.text,
                chat,
                writing,
                busy,
            },
        )
    });
    RewritePanelTemplate { view }
        .render()
        .expect("render stub rewrite panel")
}

async fn maybe_hold_xhr(state: &StubState) {
    let held = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .hold_xhr;
    if held {
        state
            .rewrite_xhr_permits
            .acquire()
            .await
            .expect("stub rewrite xhr gate closed")
            .forget();
    }
}

fn check_rewrite_target(
    state: &StubState,
    message: Option<u64>,
) -> Result<u64, Box<Response<Body>>> {
    if let Some(outcome) = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .outcome_override
    {
        return Err(Box::new(outcome.answer()));
    }
    let message_id = message.ok_or_else(|| Box::new(names_no_message()))?;
    if let Some(refusal) = refuse_unless_last_message(state, message_id) {
        return Err(Box::new(refusal));
    }
    Ok(message_id)
}

fn check_rewrite_draft_target(
    state: &StubState,
    form: &RewriteDraftForm,
) -> Result<(u64, u64), Box<Response<Body>>> {
    let message_id = check_rewrite_target(state, form.message)?;
    let draft_id = form
        .draft
        .ok_or_else(|| Box::new(invalid_answer("The request names no Draft")))?;
    Ok((message_id, draft_id))
}

fn finish_draft_generation(state: &StubState, message_id: u64) -> Response<Body> {
    let mut rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
    let draft_text = rewrite.take_draft_text();
    if rewrite.hold_next_draft {
        rewrite.pending_draft = Some((message_id, draft_text));
        drop(rewrite);
        *state.status.lock().expect("stub status lock poisoned") =
            StubStatus::Step(Step::WritingDraft);
    } else {
        let draft_id = rewrite.alloc_id();
        let last = rewrite
            .chats
            .get_mut(&message_id)
            .and_then(|chat| chat.requests.last_mut())
            .expect("target request exists before drafting");
        last.drafts.push(Draft {
            id: draft_id,
            text: draft_text,
            used: false,
        });
        last.shown = Some(last.drafts.len() - 1);
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn rewrite_request(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteRequestForm>,
) -> Response<Body> {
    maybe_hold_xhr(&state).await;
    let message_id = match check_rewrite_target(&state, form.message) {
        Ok(id) => id,
        Err(response) => return *response,
    };
    let text = form.request.unwrap_or_default();
    if text.trim().is_empty() {
        return invalid_answer(ChatRefusal::EmptyRequest.line());
    }
    let mut rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
    let request_id = rewrite.alloc_id();
    rewrite
        .chats
        .entry(message_id)
        .or_default()
        .requests
        .push(ChatRequest {
            id: request_id,
            text,
            drafts: Vec::new(),
            shown: None,
        });
    drop(rewrite);
    finish_draft_generation(&state, message_id)
}

pub(super) async fn rewrite_new_draft(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteRequestForm>,
) -> Response<Body> {
    let message_id = match check_rewrite_target(&state, form.message) {
        Ok(id) => id,
        Err(response) => return *response,
    };
    let has_last = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .chats
        .get(&message_id)
        .is_some_and(|chat| !chat.requests.is_empty());
    if !has_last {
        return invalid_answer(ChatRefusal::NoRequestYet.line());
    }
    finish_draft_generation(&state, message_id)
}

pub(super) async fn rewrite_show(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteDraftForm>,
) -> Response<Body> {
    let (message_id, draft_id) = match check_rewrite_draft_target(&state, &form) {
        Ok(ids) => ids,
        Err(response) => return *response,
    };
    let mut rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
    let Some(last) = rewrite
        .chats
        .get_mut(&message_id)
        .and_then(|chat| chat.requests.last_mut())
    else {
        return invalid_answer(ChatRefusal::NoRequestYet.line());
    };
    let Some(index) = last.drafts.iter().position(|draft| draft.id == draft_id) else {
        return invalid_answer(ChatRefusal::DraftNotFound.line());
    };
    last.shown = Some(index);
    drop(rewrite);
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn rewrite_use(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteDraftForm>,
) -> Response<Body> {
    let (message_id, draft_id) = match check_rewrite_draft_target(&state, &form) {
        Ok(ids) => ids,
        Err(response) => return *response,
    };
    let mut rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
    let Some(chat) = rewrite.chats.get_mut(&message_id) else {
        return invalid_answer(ChatRefusal::DraftNotFound.line());
    };
    let mut found = false;
    for request in &mut chat.requests {
        for draft in &mut request.drafts {
            draft.used = draft.id == draft_id;
            if draft.used {
                found = true;
            }
        }
    }
    if !found {
        return invalid_answer(ChatRefusal::DraftNotFound.line());
    }
    drop(rewrite);
    state.bump();
    (StatusCode::OK, "").into_response()
}
