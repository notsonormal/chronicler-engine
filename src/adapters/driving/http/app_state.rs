//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use std::path::PathBuf;
use askama::Template;

use crate::adapters::driving::http::builders::headers::failure_banner_html;
use crate::adapters::driving::http::templates::{
    LlmMessageRecordTemplate, LlmMessagesTemplate, NarrationLogTemplate, OptionsDockTemplate,
    VisualSidebarTemplate,
};
use crate::adapters::driving::http::view_models::{
    CharacterPortraitView, OptionsDockViewModel, VisualSidebarViewModel,
};
use crate::application::action_check::ActionCheck;
use crate::application::character_catalogue::CharacterCatalogue;
use crate::application::connection_test_service::ConnectionTestService;
use crate::application::errors::ApplicationError;
use crate::application::games::catalogue::GameCatalogue;
use crate::application::games::view_query::GameViewQuery;
use crate::application::generation::gate::{Busy, GameWriter};
use crate::application::image_catalogue::ImageCatalogue;
use crate::application::persona_catalogue::PersonaCatalogue;
use crate::application::pipeline::job::JobDeps;
use crate::application::prompt_preset_service::PromptPresetService;
use crate::application::settings_service::SettingsService;
use crate::application::trigger_catalogue::TriggerCatalogue;
use crate::application::world_catalogue::WorldCatalogue;
use crate::bootstrap::wiring::WiredApp;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_message::LlmMessagesFilter;
use crate::domain::model::settings::AppSettings;
use crate::error::{EngineError, Result as EngineResult};

const LLM_MESSAGES_PANEL_SIZE: usize = 50;

#[derive(Clone)]
pub struct AppState {
    pub settings_service: SettingsService,
    pub prompt_preset_service: PromptPresetService,
    pub world_catalogue: WorldCatalogue,
    pub trigger_catalogue: TriggerCatalogue,
    pub character_catalogue: CharacterCatalogue,
    pub persona_catalogue: PersonaCatalogue,
    pub image_catalogue: ImageCatalogue,
    pub action_check: ActionCheck,
    pub connection_test_service: ConnectionTestService,
    pub game_writer: GameWriter,
    pub job_deps: JobDeps,
    pub game_catalogue: GameCatalogue,
    pub game_view_query: GameViewQuery,
    pub seed_dirs: Vec<PathBuf>,
}

impl AppState {
    pub fn from_wired(wired: WiredApp) -> Self {
        AppState {
            settings_service: wired.settings_service,
            prompt_preset_service: wired.prompt_preset_service,
            world_catalogue: wired.world_catalogue,
            trigger_catalogue: wired.trigger_catalogue,
            character_catalogue: wired.character_catalogue,
            persona_catalogue: wired.persona_catalogue,
            image_catalogue: wired.image_catalogue,
            action_check: wired.action_check,
            connection_test_service: wired.connection_test_service,
            game_writer: wired.game_writer,
            job_deps: wired.job_deps,
            game_catalogue: wired.game_catalogue,
            game_view_query: wired.game_view_query,
            seed_dirs: wired.seed_dirs,
        }
    }

    pub fn settings(&self) -> EngineResult<AppSettings> {
        self.settings_service.get_settings()
    }

    #[cfg(feature = "testing")]
    pub fn with_connection_test_provider(
        mut self,
        provider_factory: crate::application::ports::llm_provider::ProviderFactory,
    ) -> Self {
        self.connection_test_service = self
            .connection_test_service
            .with_provider_factory(provider_factory);
        self
    }

    fn template_error(name: &str, e: impl std::fmt::Display) -> ApplicationError {
        EngineError::Template(format!("Failed to render {name}: {e}")).into()
    }

    pub fn render_failure_banner(&self) -> Result<String, ApplicationError> {
        let roles = self.game_view_query.role_health()?;
        Ok(failure_banner_html(&roles))
    }

    pub fn render_story_log(
        &self,
        game_id: GameId,
        busy: Option<&Busy>,
    ) -> Result<String, ApplicationError> {
        let window = self.game_view_query.story_window(game_id)?;
        NarrationLogTemplate::new(&window, game_id, busy)
            .render()
            .map_err(|e| Self::template_error("story log", e))
    }

    pub fn render_visual_sidebar(&self, game_id: GameId) -> Result<String, ApplicationError> {
        let (room_name, image_path) = self.game_view_query.get_current_room_view(game_id)?;

        let character_data = self.game_view_query.get_character_headshots(game_id)?;

        let character_portraits: Vec<CharacterPortraitView> = character_data
            .into_iter()
            .map(|(image_path, name)| CharacterPortraitView { image_path, name })
            .collect();

        let vm = VisualSidebarViewModel::new(image_path, room_name, character_portraits);
        let template = VisualSidebarTemplate::new(vm);
        template
            .render()
            .map_err(|e| Self::template_error("visual sidebar", e))
    }

    pub fn render_options_dock(
        &self,
        game_id: GameId,
        is_busy: bool,
    ) -> Result<String, ApplicationError> {
        let dock = self.game_view_query.dock(game_id)?;

        let vm = OptionsDockViewModel::new(dock.offered, is_busy, dock.failure);
        let template = OptionsDockTemplate::new(vm);
        template
            .render()
            .map_err(|e| Self::template_error("options dock", e))
    }

    pub fn render_llm_messages(
        &self,
        active_game: Option<GameId>,
        llm_messages_filter: Option<LlmMessagesFilter>,
    ) -> Result<String, ApplicationError> {
        let games = self.game_catalogue.list_games()?;
        let game_choices: Vec<(GameId, &str)> = games
            .iter()
            .map(|game| (GameId(game.id), game.display_name.as_str()))
            .collect();
        let filter = LlmMessagesFilter::resolve(llm_messages_filter, active_game, |id| {
            game_choices.iter().any(|(known_id, _)| *known_id == id)
        });
        let messages = self
            .game_view_query
            .list_latest_llm_messages(filter, LLM_MESSAGES_PANEL_SIZE)?;

        let template = LlmMessagesTemplate::new(&messages, &game_choices, active_game, filter);
        template
            .render()
            .map_err(|e| Self::template_error("LLM messages", e))
    }

    /// Retention removes the oldest records, so a valid id can be missing.
    pub fn render_llm_message_record(&self, id: i64) -> Result<Option<String>, ApplicationError> {
        let message = self.game_view_query.llm_message(id)?;
        message
            .map(|message| {
                LlmMessageRecordTemplate::new(&message)
                    .render()
                    .map_err(|e| Self::template_error("LLM message", e))
            })
            .transpose()
    }
}
