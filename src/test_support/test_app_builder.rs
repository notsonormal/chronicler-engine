#![allow(clippy::expect_used)]

use std::collections::HashSet;
use std::path::PathBuf;
use std::sync::Arc;

use axum::Router;

use crate::application::agents::AgentRunner;
use crate::application::generation::gate::GameWriter;
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::pipeline::job::JobDeps;
use crate::test_support::context::{configured_runner, make_test_job_deps};
use crate::test_support::fixtures::make_test_recorder_with_writer;
use crate::test_support::scripted_model::ScriptedModel;
use crate::bootstrap::wiring::build_app_graph_with_writer;
use crate::domain::model::game::GameId;
use crate::domain::model::settings::AppSettings;
use crate::domain::model::state::generation_status::GenerationFailure;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::adapters::driving::http::builders::router::build_router;
use crate::adapters::driving::http::AppState;
use crate::adapters::driven::storage::Storage;
use crate::test_support::test_data_builder::TestData;

pub struct TestAppBuilder {
    test_data: Option<TestData>,
    failure: Option<GenerationFailure>,
    settings: AppSettings,
    storage: Option<Arc<Storage>>,
    job_deps: Option<JobDeps>,
    model: Option<Arc<ScriptedModel>>,
    agents_factory: Option<Box<dyn FnOnce(Arc<LlmCallRecorder>) -> AgentRunner>>,
    skip_seeding: bool,
    active_game: Option<GameId>,
    seed_dirs: Vec<PathBuf>,
}

impl TestAppBuilder {
    pub fn default_test() -> Self {
        Self {
            test_data: Some(
                crate::test_support::test_data_builder::TestDataBuilder::default_test().build(),
            ),
            failure: None,
            settings: AppSettings::default(),
            storage: None,
            job_deps: None,
            model: None,
            agents_factory: None,
            skip_seeding: false,
            active_game: None,
            seed_dirs: Vec::new(),
        }
    }

    pub fn with_data(data: TestData) -> Self {
        Self {
            test_data: Some(data),
            ..Self::default_test()
        }
    }

    pub fn data(mut self, data: TestData) -> Self {
        self.test_data = Some(data);
        self
    }

    pub fn default_app() -> Router {
        Self::default_test().build()
    }

    pub fn failure(mut self, failure: GenerationFailure) -> Self {
        self.failure = Some(failure);
        self
    }

    pub fn settings(mut self, settings: AppSettings) -> Self {
        self.settings = settings;
        self
    }

    pub fn storage(mut self, storage: Arc<Storage>) -> Self {
        self.storage = Some(storage);
        self
    }

    /// Overwrites `job_deps.storage` with this builder's storage; pass the same `Arc` via `.storage(...)` when the test mutates storage the Job reads.
    pub fn job_deps(mut self, job_deps: JobDeps) -> Self {
        self.job_deps = Some(job_deps);
        self
    }

    pub fn model(mut self, model: Arc<ScriptedModel>) -> Self {
        self.model = Some(model);
        self
    }

    pub fn agents(
        mut self,
        agents: impl FnOnce(Arc<LlmCallRecorder>) -> AgentRunner + 'static,
    ) -> Self {
        self.agents_factory = Some(Box::new(agents));
        self
    }

    pub fn skip_seeding(mut self, value: bool) -> Self {
        self.skip_seeding = value;
        self
    }

    pub fn active_game(mut self, game_id: GameId) -> Self {
        self.active_game = Some(game_id);
        self
    }

    pub fn seed_dirs(mut self, dirs: Vec<PathBuf>) -> Self {
        self.seed_dirs = dirs;
        self
    }

    pub fn build(self) -> Router {
        let (app_state, _storage) = self.build_service_with_storage();
        build_router(app_state)
    }

    pub fn build_with_state(self) -> (Router, AppState) {
        let (app_state, _storage) = self.build_service_with_storage();
        (build_router(app_state.clone()), app_state)
    }

    fn seed_opening(
        storage: &Arc<Storage>,
        game_id: GameId,
        data: &TestData,
        state: &SwipeState,
    ) -> crate::error::Result<()> {
        let characters = data
            .characters
            .iter()
            .map(|character| (character.id.clone(), character.clone()))
            .collect();
        storage.transaction(game_id, crate::test_support::tx_token(), |tx| {
            let mut opening = crate::domain::model::utils::opening::opening_message(
                &data.world,
                &data.persona.sheet.name,
                &characters,
            );
            opening.swipes[opening.active_swipe_index].state = state.clone();
            tx.insert_message_with_swipes(&opening)?;
            Ok(())
        })
    }

    pub fn build_service(self) -> AppState {
        let (app_state, _storage) = self.build_service_with_storage();
        app_state
    }

    pub fn build_service_with_storage(mut self) -> (AppState, Arc<Storage>) {
        let test_data = self.test_data.expect(
            "test setup: TestAppBuilder requires test_data (use default_test() or with_data())",
        );

        let storage = match self.storage.take() {
            Some(s) => s,
            None => Arc::new(crate::test_support::empty_sqlite_storage()),
        };

        crate::test_support::seed_default_preset(&storage);

        let seeded_game = if self.skip_seeding {
            None
        } else {
            Some(test_data.seed_into(&storage))
        };

        let starting_room = test_data
            .map
            .overworld
            .regions
            .first()
            .and_then(|r| r.rooms.first())
            .map(|r| r.id.clone())
            .unwrap_or_else(|| "room_1".to_string());

        let known_character_ids: HashSet<String> = test_data
            .characters
            .iter()
            .map(|character| character.id.clone())
            .collect();
        let known_trigger_keys: HashSet<String> = test_data
            .world
            .triggers
            .iter()
            .map(|trigger| trigger.key.clone())
            .collect();
        let mut state = SwipeState::starting(
            None,
            &known_character_ids,
            &known_trigger_keys,
            &test_data.world.lorebook,
            &test_data.world.objectives,
            &starting_room,
        );

        for character in test_data
            .characters
            .iter()
            .filter(|n| test_data.room_characters.contains(&n.id))
        {
            state.scene.characters_present.push(character.id.clone());
        }

        if let Some(game_id) = seeded_game {
            let _ = Self::seed_opening(&storage, game_id, &test_data, &state);
        }

        let _ = storage.save_settings(&self.settings);
        let game_writer = GameWriter::new(Arc::clone(&storage));
        let mut job_deps_override = self.job_deps.take();
        if job_deps_override.is_none() {
            if let Some(model) = self.model.take() {
                let recorder = make_test_recorder_with_writer(
                    model,
                    Arc::clone(&storage),
                    game_writer.clone(),
                );
                let runner = match self.agents_factory.take() {
                    Some(build) => build(Arc::clone(&recorder)),
                    None => configured_runner(Arc::clone(&recorder)),
                };
                job_deps_override =
                    Some(make_test_job_deps(Arc::clone(&storage), recorder, runner));
            }
        }

        let game_id = self.active_game.or(seeded_game);
        let wired = build_app_graph_with_writer(
            Arc::clone(&storage),
            game_writer,
            job_deps_override,
            game_id,
            self.seed_dirs,
        )
        .expect("build_app_graph_for_tests should succeed");

        if let (Some(game_id), Some(failure)) = (game_id, self.failure.take()) {
            let _ = storage.transaction(game_id, crate::test_support::tx_token(), |tx| {
                tx.set_game_failure(Some(&failure))
            });
        }

        (AppState::from_wired(wired), storage)
    }
}
