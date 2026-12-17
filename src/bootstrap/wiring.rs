//! [DOC: docs/diataxis/reference/startup.md]

use std::path::PathBuf;
use std::sync::Arc;

use crate::adapters::driven::llm::model_workarounds::ProviderWithWorkarounds;
use crate::adapters::driven::llm::providers::{ChatCompletionsBackend, MockBackend};
use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::text_check::HarperTextChecker;
use crate::application::action_check::ActionCheck;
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
use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::narration::Narrator;
use crate::application::image_catalogue::ImageCatalogue;
use crate::application::persona_catalogue::PersonaCatalogue;
use crate::application::pipeline::job::JobDeps;
use crate::application::prompting::PromptAssembler;
use crate::application::ports::llm_provider::LlmProvider;
use crate::application::prompt_preset_service::PromptPresetService;
use crate::application::settings_service::SettingsService;
use crate::application::trigger_catalogue::TriggerCatalogue;
use crate::application::world_catalogue::WorldCatalogue;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::settings::LlmConnection;
use crate::error::Result;

fn provider_from_config(config: &LlmConnection) -> Result<Arc<dyn LlmProvider>> {
    config.check_api_key_available()?;
    let transport: Arc<dyn LlmProvider> = match config.provider {
        LlmBackendType::Mock => Arc::new(MockBackend::new().with_model(config.model.as_str())),
        LlmBackendType::OpenRouter | LlmBackendType::Ollama | LlmBackendType::OpenCodeGo => {
            Arc::new(ChatCompletionsBackend::from_config(config))
        }
    };
    Ok(Arc::new(ProviderWithWorkarounds::new(transport, config)))
}

fn recorder_with_storage(storage: Arc<Storage>, game_writer: GameWriter) -> Arc<LlmCallRecorder> {
    let save_fn: SaveLlmMessageFn =
        Arc::new(move |message: &LlmMessage| storage.save_llm_message(message));

    Arc::new(
        LlmCallRecorder::new(Arc::new(provider_from_config), save_fn).with_game_writer(game_writer),
    )
}

pub struct WiredApp {
    pub settings_service: SettingsService,
    pub prompt_preset_service: PromptPresetService,
    pub storage: Arc<Storage>,
    pub game_writer: GameWriter,
    pub game_catalogue: GameCatalogue,
    pub game_view_query: GameViewQuery,
    pub world_catalogue: WorldCatalogue,
    pub trigger_catalogue: TriggerCatalogue,
    pub character_catalogue: CharacterCatalogue,
    pub persona_catalogue: PersonaCatalogue,
    pub image_catalogue: ImageCatalogue,
    pub job_deps: JobDeps,
    pub action_check: ActionCheck,
    pub connection_test_service: ConnectionTestService,
    pub seed_dirs: Vec<PathBuf>,
}

fn build_wired_app(
    storage: Arc<Storage>,
    game_writer: GameWriter,
    recorder: Arc<LlmCallRecorder>,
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
    let trigger_catalogue = TriggerCatalogue::new(world_catalogue.clone());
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
    let action_check = ActionCheck::new(
        settings_service.clone(),
        game_view_query.clone(),
        Arc::new(HarperTextChecker::new()),
    );
    let job_deps = JobDeps {
        story_memory_writer: Arc::new(StoryMemoryWriter::new(Arc::clone(&recorder))),
        narrator: Arc::new(Narrator::new(PromptAssembler, recorder)),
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
        trigger_catalogue,
        character_catalogue,
        persona_catalogue,
        image_catalogue,
        job_deps,
        action_check,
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
    // Fail fast on a dangling reference at boot: the call plans would otherwise
    // defer the error to the first generation.
    settings.check_connection_slots()?;

    let game_writer = GameWriter::new(Arc::clone(&storage));
    let recorder = recorder_with_storage(Arc::clone(&storage), game_writer.clone());
    let agent_runner = AgentRunner::from_configs(&settings.agents, Arc::clone(&recorder));
    build_wired_app(
        storage,
        game_writer,
        recorder,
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
        AgentRunner::from_configs(&settings.agents, Arc::clone(&recorder))
    };

    let mut wired = build_wired_app(
        storage,
        game_writer,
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
