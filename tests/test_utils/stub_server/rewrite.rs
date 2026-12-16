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

pub(super) async fn rewrite_request(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteRequestForm>,
) -> Response<Body> {
    maybe_hold_xhr(&state).await;
    if let Some(outcome) = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .outcome_override
    {
        return outcome.answer();
    }
    let Some(message_id) = form.message else {
        return names_no_message();
    };
    if let Some(refusal) = refuse_unless_last_message(&state, message_id) {
        return refusal;
    }
    let text = form.request.unwrap_or_default();
    if text.trim().is_empty() {
        return invalid_answer(ChatRefusal::EmptyRequest.line());
    }
    let mut rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
    let request_id = rewrite.alloc_id();
    let draft_text = rewrite.take_draft_text();
    let hold_draft = rewrite.hold_next_draft;
    let chat = rewrite.chats.entry(message_id).or_default();
    if hold_draft {
        chat.requests.push(ChatRequest {
            id: request_id,
            text,
            drafts: Vec::new(),
            shown: None,
        });
        rewrite.pending_draft = Some((message_id, draft_text));
        drop(rewrite);
        *state.status.lock().expect("stub status lock poisoned") =
            StubStatus::Step(Step::WritingDraft);
    } else {
        let draft_id = rewrite.alloc_id();
        let chat = rewrite.chats.entry(message_id).or_default();
        chat.requests.push(ChatRequest {
            id: request_id,
            text,
            drafts: vec![Draft {
                id: draft_id,
                text: draft_text,
                used: false,
            }],
            shown: Some(0),
        });
        drop(rewrite);
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn rewrite_new_draft(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteRequestForm>,
) -> Response<Body> {
    if let Some(outcome) = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .outcome_override
    {
        return outcome.answer();
    }
    let Some(message_id) = form.message else {
        return names_no_message();
    };
    if let Some(refusal) = refuse_unless_last_message(&state, message_id) {
        return refusal;
    }
    let mut rewrite = state.rewrite.lock().expect("stub rewrite lock poisoned");
    let has_last = rewrite
        .chats
        .get(&message_id)
        .is_some_and(|chat| !chat.requests.is_empty());
    if !has_last {
        return invalid_answer(ChatRefusal::NoRequestYet.line());
    }
    let draft_text = rewrite.take_draft_text();
    let hold_draft = rewrite.hold_next_draft;
    if hold_draft {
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
            .expect("last request checked above");
        last.drafts.push(Draft {
            id: draft_id,
            text: draft_text,
            used: false,
        });
        last.shown = Some(last.drafts.len() - 1);
        drop(rewrite);
    }
    state.bump();
    (StatusCode::OK, "").into_response()
}

pub(super) async fn rewrite_show(
    State(state): State<Arc<StubState>>,
    Form(form): Form<RewriteDraftForm>,
) -> Response<Body> {
    if let Some(outcome) = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .outcome_override
    {
        return outcome.answer();
    }
    let Some(message_id) = form.message else {
        return names_no_message();
    };
    let Some(draft_id) = form.draft else {
        return invalid_answer("The request names no Draft");
    };
    if let Some(refusal) = refuse_unless_last_message(&state, message_id) {
        return refusal;
    }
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
    if let Some(outcome) = state
        .rewrite
        .lock()
        .expect("stub rewrite lock poisoned")
        .outcome_override
    {
        return outcome.answer();
    }
    let Some(message_id) = form.message else {
        return names_no_message();
    };
    let Some(draft_id) = form.draft else {
        return invalid_answer("The request names no Draft");
    };
    if let Some(refusal) = refuse_unless_last_message(&state, message_id) {
        return refusal;
    }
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
