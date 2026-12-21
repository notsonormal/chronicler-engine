#![allow(clippy::expect_used)]

use std::collections::HashMap;
use std::collections::VecDeque;
use std::sync::{Arc, Condvar, Mutex};
use std::time::Duration;

use crate::adapters::driven::utils::mock::request_json;
use crate::application::prompting::token_budget::{message_tokens, SAFETY_MARGIN_TOKENS};
use crate::application::ports::llm_provider::{CallPurpose, LlmCallFailure, LlmCallResult, LlmProvider};
use crate::domain::model::agent::Role;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::error::{EngineError, LlmFailure, NarrationFailure};

/// Lets a support helper holding only the app spot a stray call without reaching the fake.
pub const STRAY_CALL_MARKER: &str = "did not script";

pub fn joined_text_of_parts(parts: &[PromptPart], wanted: impl Fn(PromptRole) -> bool) -> String {
    parts
        .iter()
        .filter(|part| wanted(part.role))
        .map(|part| part.text.as_str())
        .collect::<Vec<_>>()
        .join("\n\n")
}

#[derive(Clone, Debug)]
pub struct ModelCall {
    pub role: Role,
    pub parts: Vec<PromptPart>,
    pub settings: CallSettings,
}

impl ModelCall {
    pub fn system_prompt(&self) -> String {
        joined_text_of_parts(&self.parts, |role| role == PromptRole::System)
    }

    pub fn user_prompt(&self) -> String {
        joined_text_of_parts(&self.parts, |role| role != PromptRole::System)
    }

    pub fn assert_asks_for_the_room_left_in(&self, window: u32) {
        let prompt_tokens =
            message_tokens(&self.system_prompt()) + message_tokens(&self.user_prompt());
        assert_eq!(
            self.settings.max_tokens as usize,
            window as usize - prompt_tokens - SAFETY_MARGIN_TOKENS as usize,
            "the call asks for the window less its {prompt_tokens}-token prompt and the safety margin"
        );
    }
}

#[derive(Clone, Debug)]
enum Reply {
    /// The answer the call returns.
    Text(String),
    /// An answer the provider stopped at the answer limit.
    CutOff(String),
    /// The failure of a provider whose answer has no `content`.
    EmptyOnTheWire,
    /// A generation failure at the provider seam.
    Failed,
    /// An HTTP status failure from the provider.
    HttpFailure { status: u16, body: String },
    /// A call that ran past the call timeout of its Connection.
    TimedOut {
        timeout_secs: u32,
        elapsed_secs: u64,
    },
    /// A panic inside the model call.
    Panic(String),
}

struct Scripted {
    position: usize,
    reply: Reply,
    optional: bool,
}

#[derive(Default)]
struct Inner {
    replies: HashMap<Role, VecDeque<Scripted>>,
    scripted: HashMap<Role, usize>,
    last_pushed: Option<Role>,
    calls: Vec<ModelCall>,
    stray: Vec<Role>,
}

pub struct ScriptedModel {
    inner: Arc<Mutex<Inner>>,
    hold: Mutex<Option<(Role, Arc<HoldState>)>>,
}

impl Default for ScriptedModel {
    fn default() -> Self {
        Self::new()
    }
}

impl ScriptedModel {
    pub fn new() -> Self {
        Self {
            inner: Arc::new(Mutex::new(Inner::default())),
            hold: Mutex::new(None),
        }
    }

    #[must_use]
    pub fn turn(self, narration: impl Into<String>) -> Self {
        self.narration(narration)
            .after_narration(analysis_report(&[], None))
    }

    #[must_use]
    pub fn narration(self, text: impl Into<String>) -> Self {
        self.reply(Role::Narrator, text)
    }

    #[must_use]
    pub fn event_narration(self, text: impl Into<String>) -> Self {
        self.reply(Role::Trigger, text)
    }

    #[must_use]
    pub fn after_narration(self, text: impl Into<String>) -> Self {
        self.reply(Role::Quantifier, text)
    }

    #[must_use]
    pub fn objective_check(self, text: impl Into<String>) -> Self {
        self.reply(Role::ObjectiveCheck, text)
    }

    #[must_use]
    pub fn story_memory(self, text: impl Into<String>) -> Self {
        self.reply(Role::StoryMemory, text)
    }

    #[must_use]
    pub fn options(self, text: impl Into<String>) -> Self {
        self.reply(Role::Options, text)
    }

    #[must_use]
    pub fn reply(self, role: Role, text: impl Into<String>) -> Self {
        self.push(role, Reply::Text(text.into()));
        self
    }

    #[must_use]
    pub fn empty(self, role: Role) -> Self {
        self.push(role, Reply::Text(String::new()));
        self
    }

    #[must_use]
    pub fn empty_on_the_wire(self, role: Role) -> Self {
        self.push(role, Reply::EmptyOnTheWire);
        self
    }

    #[must_use]
    pub fn cut_off(self, role: Role, text: impl Into<String>) -> Self {
        self.push(role, Reply::CutOff(text.into()));
        self
    }

    #[must_use]
    pub fn failed(self, role: Role) -> Self {
        self.push(role, Reply::Failed);
        self
    }

    #[must_use]
    pub fn http_failure(self, role: Role, status: u16, body: impl Into<String>) -> Self {
        self.push(
            role,
            Reply::HttpFailure {
                status,
                body: body.into(),
            },
        );
        self
    }

    #[must_use]
    pub fn timed_out(self, role: Role, timeout_secs: u32, elapsed_secs: u64) -> Self {
        self.push(
            role,
            Reply::TimedOut {
                timeout_secs,
                elapsed_secs,
            },
        );
        self
    }

    #[must_use]
    pub fn fail_with_panic(self, role: Role, message: impl Into<String>) -> Self {
        self.push(role, Reply::Panic(message.into()));
        self
    }
    #[must_use]
    pub fn optional(self) -> Self {
        {
            let mut inner = self.inner.lock().expect("scripted model script lock");
            let role = inner
                .last_pushed
                .expect("ScriptedModel: `optional` follows a scripted reply");
            if let Some(last) = inner
                .replies
                .get_mut(&role)
                .and_then(|replies| replies.back_mut())
            {
                last.optional = true;
            }
        }
        self
    }

    fn push(&self, role: Role, reply: Reply) {
        let mut inner = self.inner.lock().expect("scripted model script lock");
        let count = inner.scripted.entry(role).or_default();
        let position = *count;
        *count += 1;
        inner.last_pushed = Some(role);
        inner.replies.entry(role).or_default().push_back(Scripted {
            position,
            reply,
            optional: false,
        });
    }

    pub fn calls(&self) -> Vec<ModelCall> {
        let inner = self.inner.lock().expect("scripted model call log lock");
        inner.calls.clone()
    }

    pub fn calls_of(&self, role: Role) -> Vec<ModelCall> {
        self.calls()
            .into_iter()
            .filter(|call| call.role == role)
            .collect()
    }

    pub fn reset_script(&self, next: Self) {
        assert!(
            self.hold
                .lock()
                .expect("scripted model hold lock")
                .is_none(),
            "ScriptedModel: release any hold before resetting the script"
        );
        self.assert_no_unscripted_calls();
        self.assert_no_unused_replies();
        let next_inner =
            std::mem::take(&mut *next.inner.lock().expect("scripted model script lock"));
        *self.inner.lock().expect("scripted model script lock") = next_inner;
    }

    pub fn assert_no_unscripted_calls(&self) {
        assert_no_strays(&self.inner);
    }

    pub fn assert_no_unused_replies(&self) {
        let inner = self.inner.lock().expect("scripted model unused lock");
        let mut unused = inner
            .replies
            .iter()
            .flat_map(|(role, replies)| {
                replies
                    .iter()
                    .filter(|scripted| !scripted.optional)
                    .map(move |scripted| {
                        let kind = match &scripted.reply {
                            Reply::Text(text) if text.is_empty() => "empty",
                            Reply::Text(_) => "text",
                            Reply::CutOff(_) => "cut off",
                            Reply::EmptyOnTheWire => "empty on the wire",
                            Reply::Failed => "failed",
                            Reply::HttpFailure { .. } => "http failure",
                            Reply::TimedOut { .. } => "timed out",
                            Reply::Panic(_) => "panic",
                        };
                        (role.agent_name(), scripted.position, kind)
                    })
            })
            .collect::<Vec<_>>();
        unused.sort_unstable();
        let seen = inner
            .calls
            .iter()
            .map(|call| call.role.agent_name())
            .collect::<Vec<_>>();
        assert!(
            unused.is_empty(),
            "ScriptedModel: no call used {} scripted repl(ies), as (role, position in the script of the role, kind): {unused:?}; its calls: {seen:?}",
            unused.len()
        );
    }

    /// Holds only the next call for `role`; later calls pass through unblocked.
    #[must_use]
    pub fn hold(&self, role: Role) -> ModelHold {
        let state = Arc::new(HoldState {
            script: Arc::clone(&self.inner),
            sync: Mutex::new(HoldSync::default()),
            cv: Condvar::new(),
        });
        let mut hold = self.hold.lock().expect("scripted model hold lock");
        assert!(
            hold.is_none(),
            "ScriptedModel: a hold is already in place; release it before holding again"
        );
        *hold = Some((role, Arc::clone(&state)));
        ModelHold { state }
    }

    fn block_if_held(&self, role: Role) -> Option<Arc<HoldState>> {
        let state = {
            let mut hold = self.hold.lock().expect("scripted model hold lock");
            match hold.as_ref() {
                Some((held_role, state)) if *held_role == role => {
                    let state = Arc::clone(state);
                    *hold = None;
                    state
                }
                _ => return None,
            }
        };
        let mut sync = state.sync.lock().expect("scripted model hold wait lock");
        sync.started = true;
        state.cv.notify_all();
        while !sync.released {
            sync = state.cv.wait(sync).expect("scripted model hold wait");
        }
        drop(sync);
        Some(state)
    }

    fn next_reply(&self, call: &ModelCall) -> Result<Reply, EngineError> {
        let mut inner = self.inner.lock().expect("scripted model script lock");
        inner.calls.push(call.clone());
        let reply = inner
            .replies
            .get_mut(&call.role)
            .and_then(VecDeque::pop_front);
        match reply {
            Some(scripted) => Ok(scripted.reply),
            None => {
                inner.stray.push(call.role);
                let seen = inner
                    .calls
                    .iter()
                    .map(|call| call.role.agent_name())
                    .collect::<Vec<_>>();
                Err(EngineError::Config(format!(
                    "ScriptedModel: the test {STRAY_CALL_MARKER} a {} call; its calls so far: {seen:?}",
                    call.role.agent_name()
                )))
            }
        }
    }
}

impl LlmProvider for ScriptedModel {
    fn model(&self) -> &str {
        "scripted"
    }

    fn name(&self) -> &str {
        "Scripted"
    }

    // jscpd:ignore-start the signature of the port method, which each provider repeats
    fn complete(
        &self,
        purpose: CallPurpose,
        prompt: &[PromptPart],
        settings: &CallSettings,
    ) -> Result<LlmCallResult, LlmCallFailure> {
        // jscpd:ignore-end
        #[allow(clippy::panic)]
        let CallPurpose::Role(role) = purpose else {
            panic!("ScriptedModel: only a Role calls the model, not {purpose:?}");
        };
        let call = ModelCall {
            role,
            parts: prompt.to_vec(),
            settings: settings.clone(),
        };
        let fired = self.block_if_held(role);
        let reply = self.next_reply(&call);
        if let Some(state) = fired {
            state.mark_taken();
        }
        let (text, stopped_at_limit) = match reply.map_err(LlmCallFailure::from)? {
            Reply::Text(text) => (text, false),
            Reply::CutOff(text) => (text, true),
            Reply::EmptyOnTheWire => {
                return Err(LlmCallFailure {
                    raw_request_json: request_json(prompt),
                    ..LlmCallFailure::from(EngineError::Llm(LlmFailure::EmptyResponse {
                        raw_response: "{\"choices\":[{\"message\":{\"content\":null}}]}"
                            .to_string(),
                        finish_reason: Some("stop".to_string()),
                    }))
                });
            }
            Reply::Failed => {
                return Err(LlmCallFailure {
                    raw_request_json: request_json(prompt),
                    ..LlmCallFailure::from(EngineError::Narration(NarrationFailure::Generation {
                        stage: "scripted",
                        reason: "configured_failure",
                    }))
                });
            }
            Reply::HttpFailure { status, body } => {
                return Err(LlmCallFailure {
                    raw_request_json: request_json(prompt),
                    ..LlmCallFailure::from(EngineError::Llm(LlmFailure::Http { status, body }))
                });
            }
            Reply::TimedOut {
                timeout_secs,
                elapsed_secs,
            } => {
                return Err(LlmCallFailure {
                    raw_request_json: request_json(prompt),
                    ..LlmCallFailure::from(EngineError::Llm(LlmFailure::Timeout {
                        timeout_secs,
                        elapsed_secs,
                    }))
                });
            }
            #[allow(clippy::panic)]
            Reply::Panic(message) => panic!("{message}"),
        };
        Ok(LlmCallResult {
            text: text.clone(),
            stopped_at_limit,
            raw_request_json: request_json(prompt),
            raw_response_json: format!("{{\"content\":\"{text}\"}}"),
            backend_name: self.name().to_string(),
            model_name: self.model().to_string(),
            purpose,
        })
    }
}

/// Stray calls fail on `Drop` (on the test thread) because a panic inside `complete` is caught by `Job::run` on the blocking thread.
impl Drop for ScriptedModel {
    fn drop(&mut self) {
        if !std::thread::panicking() {
            self.assert_no_unscripted_calls();
            self.assert_no_unused_replies();
        }
    }
}

#[derive(Default)]
struct HoldSync {
    started: bool,
    released: bool,
    /// Set after `next_reply` pops the answer, so a test can order two held calls.
    taken: bool,
}

struct HoldState {
    script: Arc<Mutex<Inner>>,
    sync: Mutex<HoldSync>,
    cv: Condvar,
}

fn assert_no_strays(inner: &Mutex<Inner>) {
    let inner = inner.lock().expect("scripted model stray lock");
    assert!(
        inner.stray.is_empty(),
        "ScriptedModel: the test did not script {} call(s): {:?}",
        inner.stray.len(),
        inner.stray
    );
}

pub struct ModelHold {
    state: Arc<HoldState>,
}

impl ModelHold {
    /// Safe to block the calling thread because the held call runs on the blocking pool, not a runtime worker.
    pub fn wait_started(&self, timeout_ms: u64) -> bool {
        let sync = self.state.sync.lock().expect("scripted model hold lock");
        let (sync, _) = self
            .state
            .cv
            .wait_timeout_while(sync, Duration::from_millis(timeout_ms), |sync| {
                !sync.started
            })
            .expect("scripted model hold wait");
        sync.started
    }

    pub fn wait_taken(&self, timeout_ms: u64) -> bool {
        let sync = self.state.sync.lock().expect("scripted model hold lock");
        let (sync, _) = self
            .state
            .cv
            .wait_timeout_while(sync, Duration::from_millis(timeout_ms), |sync| !sync.taken)
            .expect("scripted model hold wait");
        sync.taken
    }

    pub fn release(&self) {
        let mut sync = self.state.sync.lock().expect("scripted model hold lock");
        sync.released = true;
        self.state.cv.notify_all();
    }
}

impl HoldState {
    fn mark_taken(&self) {
        let mut sync = self.sync.lock().expect("scripted model hold lock");
        sync.taken = true;
        self.cv.notify_all();
    }
}

/// Always release on drop so a panicking test does not strand the held blocking-pool call.
impl Drop for ModelHold {
    fn drop(&mut self) {
        self.release();
        if !std::thread::panicking() {
            assert_no_strays(&self.state.script);
        }
    }
}

pub fn analysis_report_of_new_place(destination: &str, description: &str) -> String {
    serde_json::json!({
        "characters_present": [],
        "movement": {
            "type": "entering",
            "destination": destination,
            "new_room_description": description,
        },
    })
    .to_string()
}

pub fn analysis_report(characters_present: &[&str], movement_destination: Option<&str>) -> String {
    let characters = characters_present
        .iter()
        .map(|id| format!("\"{id}\""))
        .collect::<Vec<_>>()
        .join(", ");
    let movement = match movement_destination {
        Some(destination) => {
            format!("{{\"type\": \"Entering\", \"destination\": \"{destination}\"}}")
        }
        None => "null".to_string(),
    };
    format!("{{\"characters_present\": [{characters}], \"movement\": {movement}}}")
}
