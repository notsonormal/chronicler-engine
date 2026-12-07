//! [DOC: docs/diataxis/reference/game_flow.md]

use std::sync::Arc;

use crate::application::errors::ApplicationError;
use crate::error::EngineError;
use crate::application::games::active::ActiveGame;
use crate::adapters::driven::storage::worlds::WorldWithMap;
use crate::domain::model::character::PersonaCard;
use crate::domain::model::world::WorldCard;
use crate::domain::model::game::{
    DisplayName, Game, GameId, GameSettings, GameSettingsSave, GameSettingsDefaults, NewGame,
    PresetSelection,
};
use crate::domain::model::saved_games_page::{SavedGamesPage, SAVED_GAMES_PAGE_SIZE};
use crate::domain::model::settings::NarratorMode;
use crate::domain::model::utils::game_name::generate_game_name;
use crate::adapters::driven::storage::Storage;
use crate::application::generation::gate::{GameWriter, NotAccepted};

#[derive(Clone)]
pub struct GameCatalogue {
    storage: Arc<Storage>,
    game_writer: GameWriter,
    active_game: Arc<ActiveGame>,
}

impl GameCatalogue {
    pub fn new(
        storage: Arc<Storage>,
        game_writer: GameWriter,
        active_game: Arc<ActiveGame>,
        initial_game: Option<GameId>,
    ) -> Result<Self, EngineError> {
        if let Some(initial_game) = initial_game {
            active_game.lock().set(initial_game)?;
        }
        Ok(Self {
            storage,
            game_writer,
            active_game,
        })
    }

    pub fn create_game(
        &self,
        world_key: &str,
        persona_key: &str,
        display_name: Option<&str>,
        settings: Option<GameSettings>,
    ) -> Result<u64, ApplicationError> {
        let storage = &self.storage;
        let world_with_map = storage
            .get_world(world_key)?
            .ok_or_else(|| ApplicationError::validation("World not found"))?;
        let player = storage
            .get_persona(persona_key)?
            .ok_or_else(|| ApplicationError::validation("Persona not found"))?;
        let existing_names: Vec<String> = storage
            .list_games()?
            .iter()
            .map(|g| g.name.clone())
            .collect();
        let world_settings = self
            .settings_defaults()?
            .of_world(&world_with_map.world_card);
        let settings = match settings {
            Some(chosen) => {
                self.check_presets(
                    world_settings.narrator_mode,
                    &world_settings.presets,
                    chosen.narrator_mode,
                    &chosen.presets,
                )?;
                chosen
            }
            None => world_settings,
        };
        let chosen_display_name = display_name
            .and_then(DisplayName::parse)
            .map(DisplayName::into_string);
        let name = generate_game_name(&world_with_map.world_card.name, &existing_names);
        let request = Self::new_game_request(
            &world_with_map,
            &player,
            world_key,
            persona_key,
            name,
            settings,
            chosen_display_name,
        );

        // The pointer moves only after the create landed, so a failed create leaves the
        // previous Game active.
        let mut pointer = self.active_game.lock();
        let new_id = self.game_writer.create(&request)?;
        pointer.set_new(new_id);

        Ok(new_id.0)
    }

    pub fn switch_game(&self, id: u64) -> Result<(), ApplicationError> {
        let mut pointer = self.active_game.lock();
        if self.storage.get_game(id)?.is_none() {
            return Err(ApplicationError::validation("Game not found"));
        }

        pointer.set(GameId(id))?;
        Ok(())
    }

    pub fn delete_game(&self, id: u64) -> Result<(), ApplicationError> {
        let pointer = self.active_game.lock();
        if pointer.get() == Some(GameId(id)) {
            return Err(ApplicationError::validation(
                "Cannot delete the active game",
            ));
        }
        self.game_writer.delete(GameId(id))?;
        Ok(())
    }

    pub fn list_games(&self) -> Result<Vec<Game>, ApplicationError> {
        self.storage.list_games().map_err(Into::into)
    }

    pub fn saved_games_page(
        &self,
        active: Option<GameId>,
        requested_page: u64,
    ) -> Result<SavedGamesPage, ApplicationError> {
        let total = self.storage.count_saved_games(active)?;
        let page = SavedGamesPage::clamp_page(requested_page, total);
        let games = self.storage.list_saved_games_page(
            active,
            SAVED_GAMES_PAGE_SIZE,
            (page - 1) * SAVED_GAMES_PAGE_SIZE,
        )?;
        Ok(SavedGamesPage {
            games,
            page,
            page_count: SavedGamesPage::page_count_of(total),
        })
    }

    /// In the order of the Games tab.
    pub fn newest_saved_games(
        &self,
        active: GameId,
        count: u64,
    ) -> Result<Vec<Game>, ApplicationError> {
        self.storage
            .list_saved_games_page(Some(active), count, 0)
            .map_err(Into::into)
    }

    pub fn game(&self, id: GameId) -> Result<Option<Game>, ApplicationError> {
        self.storage.get_game(id.0).map_err(Into::into)
    }

    pub fn newest_game_of_world(
        &self,
        world_key: &str,
    ) -> Result<Option<GameId>, ApplicationError> {
        self.storage
            .newest_game_of_world(world_key)
            .map_err(Into::into)
    }

    pub fn active_game_id(&self) -> Option<GameId> {
        self.active_game.get()
    }

    pub fn active_game(&self) -> Result<Option<Game>, ApplicationError> {
        let Some(id) = self.active_game.get() else {
            return Ok(None);
        };
        self.storage.get_game(id.0).map_err(Into::into)
    }

    /// The sort is stable, so the Worlds after the first keep the order by name of storage.
    pub fn worlds_for_new_game(&self) -> Result<Vec<WorldCard>, ApplicationError> {
        let mut worlds = self.storage.list_worlds()?;
        if let Some(game) = self.active_game()? {
            worlds.sort_by_key(|world| world.key != game.world_key);
        }
        Ok(worlds)
    }

    /// The form's values are final: the dialog script already applied any Mode change to the
    /// presets and the Perspective.
    pub fn save_game_settings(
        &self,
        id: u64,
        display_name: &str,
        settings: GameSettings,
    ) -> Result<Game, ApplicationError> {
        let display_name = Self::required_display_name(display_name)?;
        let game = self.require_game(id)?;
        self.check_presets(
            game.narrator_mode,
            &PresetSelection::of_game(&game),
            settings.narrator_mode,
            &settings.presets,
        )?;
        self.write_game_settings(
            game,
            GameSettingsSave {
                display_name,
                settings,
            },
        )
    }

    fn required_display_name(text: &str) -> Result<DisplayName, ApplicationError> {
        DisplayName::parse(text)
            .ok_or_else(|| ApplicationError::validation("The Display name cannot be empty"))
    }

    /// An unchanged id under an unchanged Mode skips the check, so a form saves even when
    /// its stored preset is stale or deleted. A Mode change checks each Mode-tagged preset,
    /// because the new Mode may not allow it.
    fn check_presets(
        &self,
        stored_mode: NarratorMode,
        stored: &PresetSelection,
        mode: NarratorMode,
        chosen: &PresetSelection,
    ) -> Result<(), ApplicationError> {
        let mode_changed = mode != stored_mode;
        for ((preset_type, new_id), (_, base_id)) in chosen.slots().into_iter().zip(stored.slots())
        {
            let mode_tagged = preset_type.is_mode_tagged();
            if new_id == base_id && !(mode_changed && mode_tagged) {
                continue;
            }
            let preset = self.storage.get_preset(new_id)?.ok_or_else(|| {
                ApplicationError::validation(format!("Preset not found: {new_id}"))
            })?;
            if mode_tagged && !preset.allows(mode) {
                return Err(ApplicationError::validation(format!(
                    "Preset not allowed for {} mode: {}",
                    mode.as_str(),
                    preset.name
                )));
            }
        }
        Ok(())
    }

    fn write_game_settings(
        &self,
        mut game: Game,
        save: GameSettingsSave,
    ) -> Result<Game, ApplicationError> {
        self.game_writer
            .save_game_settings(GameId(game.id), &save)?;
        save.apply_to(&mut game);
        Ok(game)
    }

    fn require_game(&self, id: u64) -> Result<Game, ApplicationError> {
        self.storage
            .get_game(id)?
            .ok_or_else(|| ApplicationError::validation("Game not found"))
    }

    pub fn reset(&self, current_id: GameId) -> Result<(), ApplicationError> {
        let storage = &self.storage;
        let game = storage
            .get_game(current_id.0)?
            .ok_or_else(|| ApplicationError::validation("Game not found"))?;
        let world_key = game.world_key.clone();
        let persona_key = game.persona_key.clone();

        let world_with_map = storage
            .get_world(&world_key)?
            .ok_or_else(|| ApplicationError::validation("World not found"))?;
        let player = storage
            .get_persona(&persona_key)?
            .ok_or_else(|| ApplicationError::validation("Persona not found"))?;

        // The fresh Game replaces the old one, so the old name counts as free.
        let existing_names: Vec<String> = storage
            .list_games()?
            .into_iter()
            .filter(|g| g.world_key == world_key && g.id != current_id.0)
            .map(|g| g.name)
            .collect();

        let new_name = generate_game_name(&world_with_map.world_card.name, &existing_names);
        let request = Self::new_game_request(
            &world_with_map,
            &player,
            &world_key,
            &persona_key,
            new_name,
            GameSettings::of_game(&game),
            Some(game.display_name.clone()),
        );
        let mut pointer = self.active_game.lock();
        // A switch or a create since the request read `current_id` chose another Game; the
        // reset must neither rebuild it nor move the pointer away from it.
        if pointer.get() != Some(current_id) {
            return Err(ApplicationError::NotAccepted(NotAccepted::GameChanged));
        }
        // The pointer moves only after the replace landed, so a failed replace leaves the old
        // Game active.
        let new_id = self.game_writer.replace(current_id, &request)?;
        pointer.set_new(new_id);
        Ok(())
    }

    fn new_game_request(
        world: &WorldWithMap,
        persona: &PersonaCard,
        world_key: &str,
        persona_key: &str,
        name: String,
        settings: GameSettings,
        chosen_display_name: Option<String>,
    ) -> NewGame {
        NewGame {
            world_name: world.world_card.name.clone(),
            world_key: world_key.to_string(),
            persona_key: persona_key.to_string(),
            persona_name: persona.sheet.name.clone(),
            name,
            chosen_display_name,
            settings,
        }
    }

    pub fn settings_defaults(&self) -> Result<GameSettingsDefaults, ApplicationError> {
        let app_settings = self.storage.get_settings()?;
        Ok(GameSettingsDefaults::new(
            app_settings.mode_preset_registry,
            app_settings.active_options_prompt_preset_id,
        ))
    }
}
