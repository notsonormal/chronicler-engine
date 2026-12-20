//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use axum::body::{Body, to_bytes};
use axum::extract::{MatchedPath, Request};
use axum::http::{StatusCode, header};
use axum::middleware::Next;
use axum::response::Response;

use super::error::error_fragment;
use crate::application::errors::MissingRecord;
use crate::application::generation::gate::NotAccepted;

const UNBUILT_TEXT_LIMIT_BYTES: usize = 64 * 1024;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum RefusalKind {
    /// A Job or an Autoplay run holds the Game.
    Busy,
    /// The request named a Game that is no longer active.
    GameChanged,
    /// The request named a Message that is no longer the last one.
    LastMessageChanged,
}

impl RefusalKind {
    fn reason(self) -> &'static str {
        match self {
            Self::Busy => "The Game is busy",
            Self::GameChanged => "The active Game changed",
            Self::LastMessageChanged => "The last Message changed",
        }
    }

    fn engine_line(self) -> String {
        match self {
            Self::Busy => NotAccepted::StillThinking.line(),
            Self::GameChanged => NotAccepted::GameChanged.line(),
            Self::LastMessageChanged => NotAccepted::LastMessageChanged.line(),
        }
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) enum AnswerOutcome {
    /// `409`: the engine did nothing for the request.
    Refused(RefusalKind),
    /// `404`: a dialog opener or an editor write named a record that is gone (create included when the parent is gone).
    NotFound,
    /// `400`: the request named a value or a state that the engine cannot use.
    Invalid,
    /// `413`: the request body is larger than the route accepts.
    TooLarge,
    /// `403`: the request came from another site.
    Forbidden,
    /// `500`: the engine failed.
    Failed,
}

impl AnswerOutcome {
    pub(crate) fn status(self) -> StatusCode {
        match self {
            Self::Refused(_) => StatusCode::CONFLICT,
            Self::NotFound => StatusCode::NOT_FOUND,
            Self::Invalid => StatusCode::BAD_REQUEST,
            Self::TooLarge => StatusCode::PAYLOAD_TOO_LARGE,
            Self::Forbidden => StatusCode::FORBIDDEN,
            Self::Failed => StatusCode::INTERNAL_SERVER_ERROR,
        }
    }
}

#[derive(Clone, Debug)]
pub struct ErrorAnswer {
    outcome: AnswerOutcome,
    message: Option<String>,
    detail: Option<String>,
    item: Option<String>,
}

impl ErrorAnswer {
    pub fn not_found(record: MissingRecord) -> Self {
        Self {
            outcome: AnswerOutcome::NotFound,
            message: Some(record.to_string()),
            detail: None,
            item: None,
        }
    }

    pub fn invalid(message: impl std::fmt::Display) -> Self {
        Self {
            outcome: AnswerOutcome::Invalid,
            message: Some(message.to_string()),
            detail: None,
            item: None,
        }
    }

    pub fn too_large(message: impl std::fmt::Display) -> Self {
        Self {
            outcome: AnswerOutcome::TooLarge,
            message: Some(message.to_string()),
            detail: None,
            item: None,
        }
    }

    pub fn failed(detail: impl std::fmt::Display) -> Self {
        Self {
            outcome: AnswerOutcome::Failed,
            message: None,
            detail: Some(detail.to_string()),
            item: None,
        }
    }

    pub fn forbidden(message: impl std::fmt::Display) -> Self {
        Self {
            outcome: AnswerOutcome::Forbidden,
            message: Some(message.to_string()),
            detail: None,
            item: None,
        }
    }

    pub fn with_item(mut self, item: Option<String>) -> Self {
        self.item = item;
        self
    }

    pub fn refused(kind: RefusalKind) -> Self {
        Self {
            outcome: AnswerOutcome::Refused(kind),
            message: None,
            detail: Some(kind.engine_line()),
            item: None,
        }
    }

    fn from_framework_rejection(status: StatusCode, text: &str) -> Self {
        let outcome = if status.is_server_error() {
            AnswerOutcome::Failed
        } else {
            AnswerOutcome::Invalid
        };
        let text = text.trim();
        Self {
            outcome,
            message: None,
            detail: (!text.is_empty()).then(|| text.to_string()),
            item: None,
        }
    }

    fn fallback_body(&self) -> String {
        match (&self.outcome, &self.message, &self.detail) {
            (AnswerOutcome::Refused(_), _, _) => String::new(),
            (_, Some(message), _) => error_fragment(message),
            (_, None, Some(detail)) => error_fragment(detail),
            (_, None, None) => String::new(),
        }
    }
}

pub fn answer_response(answer: ErrorAnswer) -> Response<Body> {
    let mut response = Response::new(Body::from(answer.fallback_body()));
    *response.status_mut() = answer.outcome.status();
    response.extensions_mut().insert(answer);
    response
}

pub fn item_named(name: &str) -> Option<String> {
    let name = name.trim();
    (!name.is_empty()).then(|| name.to_string())
}

pub struct RouteWords {
    pub route: &'static str,
    pub noun: &'static str,
    pub predicate: &'static str,
}

impl RouteWords {
    const fn new(route: &'static str, noun: &'static str, predicate: &'static str) -> Self {
        Self {
            route,
            noun,
            predicate,
        }
    }
}

pub const ANSWER_WORDS: &[RouteWords] = &[
    RouteWords::new("/action", "Action", "was not sent"),
    RouteWords::new("/action/check", "Action", "was not sent"),
    RouteWords::new("/autoplay", "Autoplay run", "did not start"),
    RouteWords::new("/swipe/new", "Retry", "was not started"),
    RouteWords::new("/retrigger", "retrigger", "was not started"),
    RouteWords::new("/reset", "Game", "was not reset"),
    RouteWords::new("/message/:id/swipe/:index", "Swipe", "was not switched"),
    RouteWords::new("/message/:id/room", "Room", "was not changed"),
    RouteWords::new("/history/:id", "edit", "was not saved"),
    RouteWords::new("/history/delete", "Message", "was not deleted"),
    RouteWords::new("/rewrite", "Draft", "was not started"),
    RouteWords::new("/rewrite/new-draft", "Draft", "was not started"),
    RouteWords::new("/rewrite/show", "Draft", "was not shown"),
    RouteWords::new("/rewrite/use", "Draft", "was not used"),
    RouteWords::new("/status/reset-busy", "Generation", "was not stopped"),
    RouteWords::new("/games", "Game", "was not started"),
    RouteWords::new("/games/:id/switch", "Game", "was not switched"),
    RouteWords::new("/games/:id/delete", "Game", "was not deleted"),
    RouteWords::new("/games/:id/settings", "Game settings", "were not saved"),
    RouteWords::new("/worlds", "World", "was not created"),
    RouteWords::new("/worlds/:key", "World", "was not saved"),
    RouteWords::new("/worlds/:key/delete", "World", "was not deleted"),
    RouteWords::new("/worlds/:key/triggers", "Trigger", "was not created"),
    RouteWords::new(
        "/worlds/:key/triggers/:trigger_key",
        "Trigger",
        "was not saved",
    ),
    RouteWords::new(
        "/worlds/:key/triggers/:trigger_key/delete",
        "Trigger",
        "was not deleted",
    ),
    RouteWords::new(
        "/worlds/:key/triggers/:trigger_key/move",
        "Trigger",
        "was not moved",
    ),
    RouteWords::new(
        "/worlds/:world_key/characters",
        "Character",
        "was not created",
    ),
    RouteWords::new(
        "/worlds/:world_key/characters/:key",
        "Character",
        "was not saved",
    ),
    RouteWords::new(
        "/worlds/:world_key/characters/:key/delete",
        "Character",
        "was not deleted",
    ),
    RouteWords::new(
        "/worlds/:world_key/characters/:key/copy",
        "Character",
        "was not copied",
    ),
    RouteWords::new("/worlds/:world_key/personas", "Persona", "was not created"),
    RouteWords::new(
        "/worlds/:world_key/personas/:key",
        "Persona",
        "was not saved",
    ),
    RouteWords::new(
        "/worlds/:world_key/personas/:key/delete",
        "Persona",
        "was not deleted",
    ),
    RouteWords::new("/personas", "Persona", "was not created"),
    RouteWords::new("/personas/:key", "Persona", "was not saved"),
    RouteWords::new("/personas/:key/delete", "Persona", "was not deleted"),
    RouteWords::new(
        "/worlds/:world_key/personas/:key/copy",
        "Persona",
        "was not copied",
    ),
    RouteWords::new("/personas/:key/copy", "Persona", "was not copied"),
    RouteWords::new("/connections/add", "Connection", "was not saved"),
    RouteWords::new("/connections/:id/edit", "Connection", "was not saved"),
    RouteWords::new("/connections/test", "Connection", "was not tested"),
    RouteWords::new("/connections/:id/test", "Connection", "was not tested"),
    RouteWords::new("/connections/:id/delete", "Connection", "was not deleted"),
    RouteWords::new("/connections/set-narrator", "Narrator", "was not changed"),
    RouteWords::new(
        "/connections/set-quantifier",
        "Quantifier",
        "was not changed",
    ),
    RouteWords::new(
        "/connections/set-objective-check",
        "Objective check",
        "was not changed",
    ),
    RouteWords::new(
        "/settings/text-check",
        "text-check setting",
        "was not saved",
    ),
    RouteWords::new("/prompt-presets", "preset", "was not saved"),
    RouteWords::new("/prompt-presets/:id", "preset", "was not saved"),
    RouteWords::new("/prompt-presets/:id/delete", "preset", "was not deleted"),
    RouteWords::new(
        "/prompt-presets/:id/duplicate",
        "preset",
        "was not duplicated",
    ),
    RouteWords::new(
        "/prompt-presets/:id/mode-default",
        "preset",
        "was not made Mode default",
    ),
    RouteWords::new("/fragment/games/new", "form", "was not opened"),
    RouteWords::new("/fragment/games/:id/settings", "form", "was not opened"),
    RouteWords::new("/fragment/worlds/new", "form", "was not opened"),
    RouteWords::new("/worlds/:key/edit", "form", "was not opened"),
    RouteWords::new(
        "/fragment/worlds/:key/triggers/new",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:key/triggers/:trigger_key/edit",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/characters/new",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/characters/:key/edit",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/characters/:key/delete",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/characters/:key/copy",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/personas/new",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/personas/:key/edit",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/worlds/:world_key/personas/:key/copy",
        "form",
        "was not opened",
    ),
    RouteWords::new("/fragment/personas/new", "form", "was not opened"),
    RouteWords::new("/fragment/personas/:key/copy", "form", "was not opened"),
    RouteWords::new("/fragment/personas/:key/edit", "form", "was not opened"),
    RouteWords::new("/fragment/connections/new", "form", "was not opened"),
    RouteWords::new("/fragment/connections/:id/edit", "form", "was not opened"),
    RouteWords::new("/fragment/prompt-presets/new", "form", "was not opened"),
    RouteWords::new(
        "/fragment/prompt-presets/:id/edit",
        "form",
        "was not opened",
    ),
    RouteWords::new(
        "/fragment/prompt-presets/:id/view",
        "form",
        "was not opened",
    ),
    RouteWords::new("/fragment/llm-messages/:id", "form", "was not opened"),
    RouteWords::new("/fragment/message/:id/room", "form", "was not opened"),
    RouteWords::new("/debug/is_busy", "busy state", "was not read"),
];

fn words_of_route(route: &str) -> Option<&'static RouteWords> {
    ANSWER_WORDS.iter().find(|row| row.route == route)
}

fn capitalised(sentence: &str) -> String {
    let mut characters = sentence.chars();
    match characters.next() {
        Some(first) => first.to_uppercase().chain(characters).collect(),
        None => String::new(),
    }
}

fn first_line(answer: &ErrorAnswer, words: &RouteWords) -> String {
    let named = match &answer.item {
        Some(item) => format!("{} \"{item}\"", words.noun),
        None => words.noun.to_string(),
    };
    let what = format!("the {named} {}", words.predicate);
    match answer.outcome {
        AnswerOutcome::Refused(kind) => format!("{}, so {what}.", kind.reason()),
        AnswerOutcome::NotFound | AnswerOutcome::Invalid | AnswerOutcome::TooLarge => {
            match &answer.message {
                Some(message) => {
                    let message = message.trim();
                    let stop = if message.ends_with('.') { "" } else { "." };
                    format!("{}: {message}{stop}", capitalised(&what))
                }
                None => format!("{}.", capitalised(&what)),
            }
        }
        AnswerOutcome::Forbidden | AnswerOutcome::Failed => format!("{}.", capitalised(&what)),
    }
}

fn body_of(answer: &ErrorAnswer, words: &RouteWords) -> String {
    let first = first_line(answer, words);
    match &answer.detail {
        Some(detail) => error_fragment(format!("{first}\n{detail}")),
        None => error_fragment(first),
    }
}

pub async fn describe_answers(request: Request, next: Next) -> Response {
    let words = request
        .extensions()
        .get::<MatchedPath>()
        .and_then(|matched| words_of_route(matched.as_str()));
    let response = next.run(request).await;
    let status = response.status();
    if !(status.is_client_error() || status.is_server_error()) {
        return response;
    }
    let built = response.extensions().get::<ErrorAnswer>().cloned();
    let Some(words) = words else {
        return response;
    };
    let (mut parts, body) = response.into_parts();
    let answer = match built {
        Some(answer) => answer,
        None => {
            let bytes = to_bytes(body, UNBUILT_TEXT_LIMIT_BYTES)
                .await
                .unwrap_or_default();
            ErrorAnswer::from_framework_rejection(status, &String::from_utf8_lossy(&bytes))
        }
    };
    parts.headers.remove(header::CONTENT_LENGTH);
    Response::from_parts(parts, Body::from(body_of(&answer, words)))
}
