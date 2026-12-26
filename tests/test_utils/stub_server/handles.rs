use super::*;

#[derive(Clone)]
pub struct StubLifecycleHandle {
    pub(super) addr: SocketAddr,
    pub(super) shutdown: Arc<std::sync::Mutex<Option<tokio::sync::oneshot::Sender<()>>>>,
    pub(super) state: Arc<StubState>,
}

impl StubLifecycleHandle {
    pub fn addr(&self) -> SocketAddr {
        self.addr
    }

    pub fn stop(&self) {
        if let Some(tx) = self
            .shutdown
            .lock()
            .expect("stub shutdown lock poisoned")
            .take()
        {
            let _ = tx.send(());
        }
    }

    pub async fn restart(&self) {
        let listener = tokio::net::TcpListener::bind(self.addr)
            .await
            .unwrap_or_else(|e| panic!("rebind stub on {}: {e}", self.addr));
        let tx = serve_stub(listener, Arc::clone(&self.state));
        *self.shutdown.lock().expect("stub shutdown lock poisoned") = Some(tx);
    }
}

#[derive(Clone)]
pub struct StubChangesHandle {
    pub(super) state: Arc<StubState>,
}

impl StubChangesHandle {
    pub fn bump(&self) {
        self.state.bump();
    }

    pub fn set_server(&self, server: &str) {
        self.state
            .changes
            .lock()
            .expect("stub changes lock poisoned")
            .snapshot
            .server = server.to_string();
    }

    pub fn set_game(&self, game: Option<u64>) {
        let mut changes = self
            .state
            .changes
            .lock()
            .expect("stub changes lock poisoned");
        changes.game = game;
        changes.snapshot.revision += 1;
    }

    pub fn game_headers(&self, path: &str) -> Vec<Option<String>> {
        self.state.request_layers.game_headers(path)
    }

    /// Leaves the screen and revision on the previous Game to simulate a page that has not asked since a switch.
    pub fn set_game_of_requests(&self, game: u64) {
        self.state.request_layers.set_game_of_requests(game);
    }

    pub fn asks(&self) -> usize {
        self.state
            .change_asks
            .load(std::sync::atomic::Ordering::SeqCst)
    }

    /// Counts failed loads too; `key` is a part name (`games`), `/screen`, or a `/fragment/` path.
    pub fn loads(&self, key: &str) -> usize {
        self.state
            .loads
            .lock()
            .expect("stub load counts lock poisoned")
            .get(key)
            .copied()
            .unwrap_or(0)
    }

    pub fn screen_requests(&self) -> Vec<Vec<String>> {
        self.state
            .screen_requests
            .lock()
            .expect("stub screen requests lock poisoned")
            .clone()
    }

    pub fn set_loads_failing(&self, failing: bool) {
        self.state
            .loads_failing
            .store(failing, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_story_log_delay_ms(&self, millis: u64) {
        self.state
            .story_log_delay_ms
            .store(millis, std::sync::atomic::Ordering::SeqCst);
    }
}

#[derive(Clone)]
pub struct StubGamesHandle {
    pub(super) state: Arc<StubState>,
}

impl StubGamesHandle {
    pub fn set_game_settings_saves_failing(&self, failing: bool) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .settings_saves_failing = failing;
    }

    pub fn set_game_settings_saves_refused(&self, refused: bool) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .settings_saves_refused = refused;
    }

    pub fn set_switches_refused(&self, refused: bool) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .switches_refused = refused;
    }

    pub fn set_run_held(&self, game_id: Option<u64>) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .run_held = game_id;
        self.state.bump();
    }

    pub fn set_saved_games(&self, count: u64) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .saved = (1..=count)
            .map(|number| (100 + number, format!("Saga {number:02}")))
            .collect();
        self.state.bump();
    }

    pub fn set_reset_succeeds(&self, succeeds: bool) {
        self.state
            .reset_succeeds
            .store(succeeds, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_create_succeeds(&self, succeeds: bool) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .create_succeeds = succeeds;
    }

    pub fn set_new_game_personas(&self, personas: Vec<PersonaChoiceView>) {
        self.state
            .games
            .lock()
            .expect("stub games lock poisoned")
            .new_game_personas = personas;
    }
}

#[derive(Clone)]
pub struct StubLlmHandle {
    pub(super) state: Arc<StubState>,
}

impl StubLlmHandle {
    pub fn record_message(&self) {
        self.state
            .llm_message_count
            .fetch_add(1, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    /// Panel keeps its loaded rows while the record detail route answers 404.
    pub fn prune_records(&self) {
        self.state
            .llm_records_pruned
            .store(true, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn add_message(
        &self,
        game: Option<chronicler_engine::domain::model::game::GameId>,
        call_kind: Option<chronicler_engine::domain::model::llm_message::CallKind>,
        agent_name: &str,
        model_name: &str,
    ) {
        let mut extra = self
            .state
            .llm_extra_messages
            .lock()
            .expect("stub llm extra messages lock poisoned");
        let id = 100 + extra.len() as i64;
        extra.push(chronicler_engine::domain::model::llm_message::LlmMessage {
            id,
            agent_name: agent_name.to_string(),
            backend_name: "Mock".to_string(),
            model_name: model_name.to_string(),
            raw_request_json: "{}".to_string(),
            raw_response_json: "{}".to_string(),
            parsed_response: "extra".to_string(),
            error_message: None,
            created_at: chrono::Utc::now(),
            game,
            call_kind,
            unprompted_entries: Vec::new(),
        });
        drop(extra);
        self.state.bump();
    }
}

#[derive(Clone)]
pub struct StubStoryLogHandle {
    pub(super) state: Arc<StubState>,
}

impl StubStoryLogHandle {
    pub fn set_author_images(&self, shown: bool) {
        self.state
            .author_images
            .store(shown, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn set_extra_oldest(&self, present: bool) {
        self.state
            .extra_oldest
            .store(present, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn set_long_story(&self, present: bool) {
        self.state
            .long_story
            .store(present, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn set_event_narration(&self, present: bool) {
        self.state
            .event_narration
            .store(present, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn append_narration(&self, text: &str) {
        *self
            .state
            .newest_narration
            .lock()
            .expect("stub narration lock poisoned") = Some(text.to_string());
        self.state.bump();
    }

    pub fn append_to_newest(&self, addition: &str) {
        *self
            .state
            .newest_addition
            .lock()
            .expect("stub addition lock poisoned") = Some(addition.to_string());
        self.state.bump();
    }

    /// Does not bump revision, so the slow image hits the next fresh screen load until `release_slow_image`.
    pub fn show_a_slow_picture_in_the_opening(&self) {
        self.state
            .slow_image_opening
            .store(true, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn release_slow_image(&self) {
        self.state.slow_image_permits.add_permits(1);
    }

    pub fn clear_slow_picture_and_addition(&self) {
        self.state
            .slow_image_opening
            .store(false, std::sync::atomic::Ordering::SeqCst);
        *self
            .state
            .newest_addition
            .lock()
            .expect("stub addition lock poisoned") = None;
        self.state.bump();
    }

    pub fn remove_newest(&self) {
        self.state
            .deleted
            .store(true, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn last_entry_text(&self) -> String {
        super::story_entries(&self.state)
            .last()
            .expect("stub story has an entry")
            .text
            .clone()
    }
}

#[derive(Clone)]
pub struct StubOptionsHandle {
    pub(super) state: Arc<StubState>,
}

impl StubOptionsHandle {
    pub fn show_the_dock(&self, shown: bool) {
        self.state
            .dock_options_live
            .store(shown, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn serve_alternate_set(&self, alternate: bool) {
        self.state
            .dock_options_alt
            .store(alternate, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn set_failure(&self, failed: bool) {
        self.state
            .options_failed
            .store(failed, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }
}

#[derive(Clone)]
pub struct StubSaveHandle {
    pub(super) state: Arc<StubState>,
}

impl StubSaveHandle {
    pub fn set_save_succeeds(&self, succeeds: bool) {
        self.state
            .save_succeeds
            .store(succeeds, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn saved_texts(&self) -> Vec<String> {
        self.state
            .saved_texts
            .lock()
            .expect("stub saved texts lock poisoned")
            .clone()
    }

    pub fn set_save_invalid(&self, invalid: bool) {
        self.state
            .save_invalid
            .store(invalid, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_save_invalid_422(&self, invalid_422: bool) {
        self.state
            .save_invalid_422
            .store(invalid_422, std::sync::atomic::Ordering::SeqCst);
    }

    /// Connection Add and Edit refuse by default until armed.
    pub fn set_connection_saves_succeed(&self, succeeds: bool) {
        self.state
            .connection_saves_succeed
            .store(succeeds, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_role_saves_keep_stored_value(&self, keeps: bool) {
        self.state
            .role_saves_keep_stored_value
            .store(keeps, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_role_saves_failing(&self, failing: bool) {
        self.state
            .role_saves_failing
            .store(failing, std::sync::atomic::Ordering::SeqCst);
    }

    /// Role saves commit and bump revision immediately, while holding the HTTP response until
    /// `release_role_save_answer`.
    pub fn hold_role_save_answers(&self) {
        self.state
            .role_save_answers_held
            .store(true, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn release_role_save_answer(&self) {
        self.state.role_save_answer_permits.add_permits(1);
    }

    pub fn set_story_writes_refused_as_busy(&self, refused: bool) {
        self.state
            .story_writes_refused_as_busy
            .store(refused, std::sync::atomic::Ordering::SeqCst);
    }

    /// Retry and retrigger fail until armed; when accepted, their Job holds the Game and updates busy state.
    pub fn set_generation_requests_accepted(&self, accepted: bool) {
        self.state
            .generation_requests_accepted
            .store(accepted, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_delete_succeeds(&self, succeeds: bool) {
        self.state
            .delete_succeeds
            .store(succeeds, std::sync::atomic::Ordering::SeqCst);
    }
}

#[derive(Clone)]
pub struct StubRowDeleteHandle {
    pub(super) state: Arc<StubState>,
}

impl StubRowDeleteHandle {
    /// Preset deletes refuse and world deletes fail by default until armed.
    pub fn set_row_deletes_succeed(&self, succeeds: bool) {
        self.state
            .row_deletes_succeed
            .store(succeeds, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_world_delete_refused(&self, refused: bool) {
        self.state
            .world_delete_refused
            .store(refused, std::sync::atomic::Ordering::SeqCst);
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ScreenAnswerPace {
    Whole,
    Trickle,
    StallAfterStart,
}

#[derive(Clone)]
pub struct StubFailureHandle {
    pub(super) state: Arc<StubState>,
}

impl StubFailureHandle {
    pub fn set_header_degraded(&self, degraded: bool) {
        self.set_degraded_roles(super::stub_roles(degraded));
    }

    pub fn set_degraded_roles(
        &self,
        roles: Vec<chronicler_engine::application::games::view_query::RoleHealth>,
    ) {
        *self
            .state
            .degraded_roles
            .lock()
            .expect("stub degraded roles lock poisoned") = roles;
        self.state.bump();
    }

    pub fn set_asks_and_loads_failing(&self, failing: bool) {
        self.state
            .asks_and_loads_failing
            .store(failing, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_asks_held(&self, held: bool) {
        self.state
            .asks_held
            .store(held, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_screen_loads_held(&self, held: bool) {
        self.state
            .screen_loads_held
            .store(held, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_screen_answer_pace(&self, pace: ScreenAnswerPace) {
        *self
            .state
            .screen_answer_pace
            .lock()
            .expect("stub screen pace lock poisoned") = pace;
    }

    /// Every panel loads once per page load, or when its section opens, so arming
    /// this has no effect on a panel that has loaded.
    pub fn set_panel_loads_failing(&self, failing: bool) {
        self.state
            .panel_loads_failing
            .store(failing, std::sync::atomic::Ordering::SeqCst);
    }

    pub fn set_preset_card_refused(&self, refused: bool) {
        self.state
            .preset_card_refused
            .store(refused, std::sync::atomic::Ordering::SeqCst);
    }
}

#[derive(Clone)]
pub struct StubSwipeHandle {
    pub(super) state: Arc<StubState>,
}

impl StubSwipeHandle {
    pub fn set_two_swipes(&self) {
        self.state
            .two_swipes
            .store(true, std::sync::atomic::Ordering::SeqCst);
        self.state.bump();
    }

    pub fn set_switch_failing(&self) {
        self.state
            .switch_fails
            .store(true, std::sync::atomic::Ordering::SeqCst);
    }
}

#[derive(Clone)]
pub struct StubStatusHandle {
    pub(super) state: Arc<StubState>,
}

impl StubStatusHandle {
    pub fn set(&self, status: StubStatus) {
        *self.state.status.lock().expect("stub status lock poisoned") = status;
        self.state.bump();
    }
}

#[derive(Clone)]
pub struct StubRetriggerHandle {
    pub(super) state: Arc<StubState>,
}

#[derive(Clone)]
pub struct StubActionHandle {
    pub(super) state: Arc<StubState>,
}

impl StubActionHandle {
    pub fn set_outcome(&self, outcome: StubActionOutcome) {
        *self
            .state
            .action_outcome
            .lock()
            .expect("stub action outcome lock poisoned") = outcome;
    }

    pub fn count(&self) -> usize {
        self.state
            .action_requests
            .load(std::sync::atomic::Ordering::SeqCst)
    }

    pub fn last_command(&self) -> String {
        self.state
            .last_command
            .lock()
            .expect("stub last command lock poisoned")
            .clone()
    }
}

impl StubRetriggerHandle {
    pub fn count(&self) -> usize {
        self.state
            .retrigger_requests
            .load(std::sync::atomic::Ordering::SeqCst)
    }
}
