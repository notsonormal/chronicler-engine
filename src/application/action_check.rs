//! [DOC: docs/diataxis/reference/architecture_system.md]

use std::sync::Arc;

use crate::application::games::view_query::GameViewQuery;
use crate::application::ports::text_checker::{CheckResult, TextChecker};
use crate::application::settings_service::SettingsService;
use crate::domain::model::action::Action;
use crate::domain::model::game::GameId;
use crate::domain::model::generation::JobRequest;
use crate::domain::model::template::TemplateVars;

/// What to do with an Action that the player typed.
#[derive(Debug)]
pub enum SendDecision {
    /// The check found issues: show them and send nothing yet.
    Preview(CheckResult),
    /// No issue was found, or no check runs: start the Job now.
    Send(JobRequest),
}

/// The one home of the rule "check the typed Action, or send it at once". The check only
/// advises, so a failed read never holds the Action back.
#[derive(Clone)]
pub struct ActionCheck {
    settings_service: SettingsService,
    game_view_query: GameViewQuery,
    text_checker: Arc<dyn TextChecker>,
}

impl ActionCheck {
    pub fn new(
        settings_service: SettingsService,
        game_view_query: GameViewQuery,
        text_checker: Arc<dyn TextChecker>,
    ) -> Self {
        Self {
            settings_service,
            game_view_query,
            text_checker,
        }
    }

    pub fn before_send(&self, game_id: GameId, command: &str) -> SendDecision {
        let action = Action::parse(command);
        if action.is_engine_command() {
            return SendDecision::Send(action.into());
        }
        match self.issues_of(game_id, command) {
            Some(check_result) => SendDecision::Preview(check_result),
            None => SendDecision::Send(action.into()),
        }
    }

    fn issues_of(&self, game_id: GameId, command: &str) -> Option<CheckResult> {
        let settings = match self.settings_service.get_settings() {
            Ok(settings) => settings.text_check,
            Err(e) => {
                tracing::error!("Failed to read settings for text check: {e}");
                return None;
            }
        };
        let check = settings.mode.enabled()?;
        let game_names = match self.game_view_query.game_names(game_id) {
            Ok(names) => names,
            Err(e) => {
                tracing::error!("Failed to read the Game names for text check: {e}");
                Default::default()
            }
        };
        let text = TemplateVars::replace_user_placeholder(command, &game_names.persona_name);
        let ignored_words = [settings.ignored_words, game_names.ignored_names].concat();
        self.text_checker.check(&text, check, &ignored_words)
    }
}
