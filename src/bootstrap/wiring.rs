//! [DOC: docs/diataxis/reference/startup.md]

use std::path::PathBuf;
use std::sync::Arc;

use crate::adapters::driven::llm::providers::{ChatCompletionsBackend, MockBackend};
use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::text_check::HarperTextChecker;
use crate::application::agents::memory::StoryMemoryWriter;
use crate::application::agents::AgentRunner;
use crate::application::character_catalogue::CharacterCatalogue;
use crate::application::connection_test_service::ConnectionTestService;
use crate::application::games::active::ActiveGame;
use crate::application::games::catalogue::GameCatalogue;
use crate::application::games::view_query::GameViewQuery;
use crate::application::generation::gate::GameWriter;
use crate::application::autoplay::pause::AutoplayPause;
use crate::application::generation::job_tasks::JobTasks;
use crate::application::llm_recorder::SaveLlmMessageFn;
use crate::application::llm_recorder::{LlmCallRecorder, ProviderResolver};
use crate::application::narration::Narrator;
use crate::application::image_catalogue::ImageCatalogue;
use crate::application::persona_catalogue::PersonaCatalogue;
use crate::application::pipeline::job::JobDeps;
use crate::application::prompting::PromptAssembler;
use crate::application::ports::llm_provider::LlmProvider;
use crate::application::prompt_preset_service::PromptPresetService;
use crate::application::settings_service::SettingsService;
use crate::application::world_catalogue::WorldCatalogue;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::error::Result;

fn provider_from_config(config: &LlmConnection) -> Arc<dyn LlmProvider> {
    match config.provider {
        LlmBackendType::Mock => Arc::new(MockBackend::new().with_model(config.model.as_str())),
        LlmBackendType::OpenRouter | LlmBackendType::Ollama | LlmBackendType::OpenCodeGo => {
            Arc::new(ChatCompletionsBackend::from_config(config))
        }
    }
}

fn recorder_with_storage(
    storage: Arc<Storage>,
    preset_type: PresetType,
    game_writer: GameWriter,
) -> Arc<LlmCallRecorder> {
    let resolver_storage = Arc::clone(&storage);
    let resolve: ProviderResolver = Arc::new(move || {
        let settings = resolver_storage.get_settings()?;
        let config = settings.connection_for(preset_type)?;
        config.check_api_key_available()?;
        tracing::info!(
            "Resolved LLM provider for {}: provider={}, model={}, api_key={}",
            AppSettings::slot_field(preset_type),
            config.provider.display_label(),
            config.model,
            if config.resolve_api_key().is_some() {
                "present"
            } else {
                "absent"
            }
        );
        Ok(provider_from_config(&config))
    });

    let save_fn: SaveLlmMessageFn =
        Arc::new(move |message: &LlmMessage| storage.save_llm_message(message));

    Arc::new(LlmCallRecorder::with_resolver(resolve, save_fn).with_game_writer(game_writer))
}

pub struct WiredApp {
    pub settings_service: SettingsService,
    pub prompt_preset_service: PromptPresetService,
    pub storage: Arc<Storage>,
    pub game_writer: GameWriter,
    pub game_catalogue: GameCatalogue,
    pub game_view_query: GameViewQuery,
    pub world_catalogue: WorldCatalogue,
    pub character_catalogue: CharacterCatalogue,
    pub persona_catalogue: PersonaCatalogue,
    pub image_catalogue: ImageCatalogue,
    pub job_deps: JobDeps,
    pub text_checker: Arc<HarperTextChecker>,
    pub connection_test_service: ConnectionTestService,
    pub seed_dirs: Vec<PathBuf>,
}

fn build_wired_app(
    storage: Arc<Storage>,
    game_writer: GameWriter,
    recorder: Arc<LlmCallRecorder>,
    impersonate_recorder: Arc<LlmCallRecorder>,
    agent_runner: AgentRunner,
    initial_game: Option<GameId>,
    seed_dirs: Vec<PathBuf>,
) -> Result<WiredApp> {
    let active_game = Arc::new(ActiveGame::new(Arc::clone(&storage)));

    let settings_service = SettingsService::new(Arc::clone(&storage));
    let prompt_preset_service = PromptPresetService::new(Arc::clone(&storage));
    let connection_test_service =
        ConnectionTestService::new(settings_service.clone(), Arc::new(provider_from_config));
    let world_catalogue = WorldCatalogue::new(Arc::clone(&storage));
    let character_catalogue = CharacterCatalogue::new(Arc::clone(&storage));
    let persona_catalogue = PersonaCatalogue::new(Arc::clone(&storage));
    let image_catalogue = ImageCatalogue::new(Arc::clone(&storage));
    let game_catalogue = GameCatalogue::new(
        Arc::clone(&storage),
        game_writer.clone(),
        Arc::clone(&active_game),
        initial_game,
    )?;
    let game_view_query = GameViewQuery::new(Arc::clone(&storage), game_writer.clone());
    tracing::info!("Narrator: provider={}", recorder.provider_label());
    let job_deps = JobDeps {
        story_memory_writer: Arc::new(StoryMemoryWriter::new(Arc::clone(&recorder))),
        narrator: Arc::new(Narrator::new(
            PromptAssembler,
            recorder,
            impersonate_recorder,
        )),
        agent_runner: Arc::new(agent_runner),
        storage: Arc::clone(&storage),
        tasks: Arc::new(JobTasks::default()),
        pause: Arc::new(AutoplayPause::default()),
    };
    Ok(WiredApp {
        settings_service,
        prompt_preset_service,
        storage,
        game_writer,
        game_catalogue,
        game_view_query,
        world_catalogue,
        character_catalogue,
        persona_catalogue,
        image_catalogue,
        job_deps,
        text_checker: Arc::new(HarperTextChecker::new()),
        connection_test_service,
        seed_dirs,
    })
}

pub fn build_app_graph(
    storage: Arc<Storage>,
    initial_game: Option<GameId>,
    seed_dirs: Vec<PathBuf>,
) -> Result<WiredApp> {
    let settings = storage.get_settings()?;
    // Fail fast on a dangling reference at boot: the resolvers would otherwise
    // defer the error to the first generation.
    settings.check_connection_slots()?;

    let game_writer = GameWriter::new(Arc::clone(&storage));
    let narration_recorder = recorder_with_storage(
        Arc::clone(&storage),
        PresetType::System,
        game_writer.clone(),
    );
    let quantifier_recorder = recorder_with_storage(
        Arc::clone(&storage),
        PresetType::Quantifier,
        game_writer.clone(),
    );
    let impersonate_recorder = recorder_with_storage(
        Arc::clone(&storage),
        PresetType::Impersonate,
        game_writer.clone(),
    );
    let options_recorder = recorder_with_storage(
        Arc::clone(&storage),
        PresetType::Options,
        game_writer.clone(),
    );
    let agent_runner = AgentRunner::from_configs(
        &settings.agents,
        Arc::clone(&quantifier_recorder),
        options_recorder,
    );
    build_wired_app(
        storage,
        game_writer,
        narration_recorder,
        impersonate_recorder,
        agent_runner,
        initial_game,
        seed_dirs,
    )
}

#[cfg(feature = "testing")]
pub fn build_app_graph_for_tests(
    storage: Arc<Storage>,
    job_deps_override: Option<JobDeps>,
    initial_game: Option<GameId>,
    seed_dirs: Vec<PathBuf>,
) -> Result<WiredApp> {
    build_app_graph_with_writer(
        Arc::clone(&storage),
        GameWriter::new(storage),
        job_deps_override,
        initial_game,
        seed_dirs,
    )
}

#[cfg(feature = "testing")]
pub fn build_app_graph_with_writer(
    storage: Arc<Storage>,
    game_writer: GameWriter,
    job_deps_override: Option<JobDeps>,
    initial_game: Option<GameId>,
    seed_dirs: Vec<PathBuf>,
) -> Result<WiredApp> {
    let settings = storage.get_settings()?;
    let mock_provider: Arc<dyn LlmProvider> = Arc::new(MockBackend::new());
    let recorder = crate::test_support::make_test_recorder_with_writer(
        Arc::clone(&mock_provider),
        Arc::clone(&storage),
        game_writer.clone(),
    );
    let agent_runner = if job_deps_override.is_some() {
        AgentRunner::default()
    } else {
        let options_recorder = recorder_with_storage(
            Arc::clone(&storage),
            PresetType::Options,
            game_writer.clone(),
        );
        AgentRunner::from_configs(&settings.agents, Arc::clone(&recorder), options_recorder)
    };

    let mut wired = build_wired_app(
        storage,
        game_writer,
        Arc::clone(&recorder),
        recorder,
        agent_runner,
        initial_game,
        seed_dirs,
    )?;

    if let Some(job_deps) = job_deps_override {
        wired.job_deps = JobDeps {
            storage: Arc::clone(&wired.storage),
            ..job_deps
        };
    }

    Ok(wired)
}
