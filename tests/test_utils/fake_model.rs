//! Answers the model calls of a test engine from a script, where the built-in Mock
//! answers at once and alike every time.

use std::collections::{HashMap, VecDeque};
use std::sync::{Arc, Mutex};

use axum::extract::State;
use axum::http::StatusCode;
use axum::response::{IntoResponse, Response};
use axum::routing::post;
use axum::{Json, Router};
use tokio::sync::Semaphore;

use super::server::{add_connection, set_connection_role};

/// The engine routes by model name, so two names keep the Quantifier calls apart from
/// the Narrator, Trigger and Options calls of one Connection.
const NARRATION_MODEL: &str = "fake-narration";
const QUANTIFIER_MODEL: &str = "fake-quantifier";

/// The Quantifier report of a scene where nobody is present and nobody moves.
const NOBODY_PRESENT: &str = r#"{"characters_present": [], "movement": null}"#;

const OPTIONS_ANSWER: &str = "<suggestion>Look around.</suggestion>\
<suggestion>Wait a moment.</suggestion><suggestion>Walk on.</suggestion>";

#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum FakeCall {
    /// A Narrator or Trigger call that writes a Narration.
    Narration,
    /// The Narrator call of a Draft Job: its prompt holds the `<Rewrite>` block.
    Draft,
    Quantifier,
    Options,
}

impl FakeCall {
    fn of(model: &str, prompt: &str) -> Self {
        if model == QUANTIFIER_MODEL {
            FakeCall::Quantifier
        } else if prompt.contains("<Rewrite>") {
            FakeCall::Draft
        } else if prompt.contains("<suggestion>") {
            FakeCall::Options
        } else {
            FakeCall::Narration
        }
    }
}

enum Answer {
    Text(String),
    /// Answers only after `FakeModel::release`, so a test can hold a model call open.
    Held(String),
    Failure,
}

#[derive(Default)]
struct Script {
    queued: HashMap<FakeCall, VecDeque<Answer>>,
    defaults: HashMap<FakeCall, String>,
    received: HashMap<FakeCall, usize>,
}

impl Script {
    fn next(&mut self, call: FakeCall) -> Answer {
        let count = self.received.entry(call).or_default();
        *count += 1;
        let number = *count;
        self.queued
            .get_mut(&call)
            .and_then(VecDeque::pop_front)
            .unwrap_or_else(|| match self.defaults.get(&call) {
                Some(text) => Answer::Text(text.clone()),
                None => Answer::Text(Self::default_text(call, number)),
            })
    }

    fn default_text(call: FakeCall, number: usize) -> String {
        match call {
            FakeCall::Narration => format!("The story goes on, part {number}."),
            FakeCall::Draft => format!("A Draft, number {number}."),
            FakeCall::Quantifier => NOBODY_PRESENT.to_string(),
            FakeCall::Options => OPTIONS_ANSWER.to_string(),
        }
    }
}

struct Shared {
    script: Mutex<Script>,
    release: Semaphore,
}

pub struct FakeModel {
    shared: Arc<Shared>,
    server: tokio::task::JoinHandle<()>,
}

impl FakeModel {
    /// Points the narration and the Quantifier Connections of the engine on `port` at a
    /// new fake. Run after `wait_for_server`.
    pub async fn wire(port: u16) -> Self {
        let shared = Arc::new(Shared {
            script: Mutex::new(Script::default()),
            release: Semaphore::new(0),
        });
        let listener = tokio::net::TcpListener::bind(("127.0.0.1", 0))
            .await
            .expect("bind the fake model");
        let model_port = listener.local_addr().expect("fake model address").port();
        let app = Router::new()
            .route("/chat/completions", post(answer))
            .with_state(Arc::clone(&shared));
        let server = tokio::spawn(async move {
            let _ = axum::serve(listener, app).await;
        });
        let base_url = format!("http://127.0.0.1:{model_port}");
        let narration = add_connection(
            port,
            "test-fake-narration",
            "ollama",
            NARRATION_MODEL,
            &base_url,
        )
        .await;
        let quantifier = add_connection(
            port,
            "test-fake-quantifier",
            "ollama",
            QUANTIFIER_MODEL,
            &base_url,
        )
        .await;
        set_connection_role(port, "set-narrator", &narration).await;
        set_connection_role(port, "set-quantifier", &quantifier).await;
        Self { shared, server }
    }

    fn queue(&self, call: FakeCall, answer: Answer) {
        self.script()
            .queued
            .entry(call)
            .or_default()
            .push_back(answer);
    }

    fn script(&self) -> std::sync::MutexGuard<'_, Script> {
        self.shared
            .script
            .lock()
            .unwrap_or_else(|poisoned| poisoned.into_inner())
    }

    /// A call with nothing queued still answers, with a default text.
    pub fn answer(&self, call: FakeCall, text: &str) {
        self.queue(call, Answer::Text(text.to_string()));
    }

    pub fn answer_by_default(&self, call: FakeCall, text: &str) {
        self.script().defaults.insert(call, text.to_string());
    }

    pub fn hold(&self, call: FakeCall, text: &str) {
        self.queue(call, Answer::Held(text.to_string()));
    }

    pub fn fail(&self, call: FakeCall) {
        self.queue(call, Answer::Failure);
    }

    pub fn release(&self) {
        self.shared.release.add_permits(1);
    }
}

/// A held call still open at the end of a test answers, so the engine ends its call.
impl Drop for FakeModel {
    fn drop(&mut self) {
        self.shared.release.close();
        self.server.abort();
    }
}

async fn answer(
    State(shared): State<Arc<Shared>>,
    Json(body): Json<serde_json::Value>,
) -> Response {
    let model = body["model"].as_str().unwrap_or_default();
    let call = FakeCall::of(model, &body["messages"].to_string());
    let answer = shared
        .script
        .lock()
        .unwrap_or_else(|poisoned| poisoned.into_inner())
        .next(call);
    let text = match answer {
        Answer::Text(text) => text,
        Answer::Held(text) => {
            if let Ok(permit) = shared.release.acquire().await {
                permit.forget();
            }
            text
        }
        Answer::Failure => {
            return (
                StatusCode::INTERNAL_SERVER_ERROR,
                "The fake model failed this call.",
            )
                .into_response();
        }
    };
    Json(serde_json::json!({
        "choices": [{ "message": { "role": "assistant", "content": text }, "finish_reason": "stop" }]
    }))
    .into_response()
}
