//! [DOC: docs/diataxis/reference/game_flow.md]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::debug::DebugStateView;
use crate::application::errors::ApplicationError;
use crate::application::generation::gate::{Busy, BusySnapshot, GameWriter, NotAccepted};
use crate::domain::model::agent::Role;
use crate::domain::model::change::RevisionSnapshot;
use crate::domain::model::dock::DockRecord;
use crate::domain::model::game::GameId;
use crate::domain::model::llm_message::LlmMessage;
use crate::domain::model::message::Message;
use crate::domain::model::rewrite::RewriteChat;
use crate::domain::model::state::generation_status::{GenerationFailure, GenerationStatus};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::story_window::{StoryWindow, StoryWindowEntry};
use crate::domain::model::utils::opening::shown_world_description;
use crate::error::EngineError;

const STORY_WINDOW_SIZE: usize = 50;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RoleHealth {
    pub role: Role,
    pub backend_model: Option<String>,
    pub last_error: Option<String>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RewritePanel {
    pub current_text: String,
    pub chat: RewriteChat,
    /// A Draft Job is running for this Message (only possible when it is the last Message).
    pub writing: bool,
    pub busy: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RoomPickerItem {
    pub id: String,
    pub name: String,
    pub description: String,
}

impl RoomPickerItem {
    fn of_room(room: &crate::domain::model::map::Room) -> Self {
        Self {
            id: room.id.clone(),
            name: room.name.clone(),
            description: room.description.clone(),
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RoomPicker {
    pub message_id: u64,
    pub current_room_id: String,
    pub map_rooms: Vec<RoomPickerItem>,
    pub added_rooms: Vec<RoomPickerItem>,
}

pub enum Status {
    /// A Job runs or an Autoplay run holds the Game.
    Busy(Busy),
    /// The Game holds a failure line.
    Failed(GenerationFailure),
    /// Nothing runs and no line stands.
    Idle,
}

#[derive(Debug, Clone, Default)]
pub struct GameNames {
    pub persona_name: String,
    pub ignored_names: Vec<String>,
}

#[derive(Clone)]
pub struct GameViewQuery {
    storage: Arc<Storage>,
    writer: GameWriter,
}

impl GameViewQuery {
    pub fn new(storage: Arc<Storage>, writer: GameWriter) -> Self {
        Self { storage, writer }
    }

    pub fn get_current_room_view(
        &self,
        game_id: GameId,
    ) -> Result<(String, Option<String>), ApplicationError> {
        let storage = &self.storage;
        let game = storage.require_game(game_id.0)?;
        let world_with_map = storage.require_world(&game.world_key)?;
        let world = &world_with_map.world_card;
        let map = &world_with_map.map;
        let state = self.current_state(game_id)?;
        let room_id = &state.movement.current_room_id;
        let room = state
            .room(map)
            .ok_or_else(|| ApplicationError::from(EngineError::RoomNotFound(room_id.clone())))?;

        let image_path = room
            .image_path
            .clone()
            .or_else(|| world.default_room_image.clone());

        Ok((room.name.clone(), image_path))
    }

    fn current_state(&self, game_id: GameId) -> Result<SwipeState, ApplicationError> {
        self.storage
            .stories()
            .tail(game_id)?
            .and_then(|tail| tail.current_state().cloned())
            .ok_or_else(|| {
                ApplicationError::from(EngineError::Internal(crate::error::InternalError::new(
                    "stories_tail: the current state is missing",
                )))
            })
    }

    pub fn get_character_headshots(
        &self,
        game_id: GameId,
    ) -> Result<Vec<(String, String)>, ApplicationError> {
        let storage = &self.storage;
        let game = storage.require_game(game_id.0)?;
        let world_with_map = storage.require_world(&game.world_key)?;
        let characters_list = storage.list_characters(world_with_map.world_id)?;

        let character_ids: Vec<String> = self
            .current_state(game_id)?
            .scene
            .characters_present
            .iter()
            .map(|character| character.id.clone())
            .collect();

        let character_data: Vec<(String, String)> = character_ids
            .iter()
            .filter_map(|id| {
                let character = characters_list
                    .iter()
                    .find(|character| &character.id == id)?;
                let image_path = character.sheet.preferred_image()?.to_string();
                let name = character.sheet.name.clone();
                Some((image_path, name))
            })
            .collect();

        Ok(character_data)
    }

    pub fn game_names(&self, game_id: GameId) -> Result<GameNames, ApplicationError> {
        let game = self.storage.require_game(game_id.0)?;
        let world_with_map = self.storage.require_world(&game.world_key)?;
        let characters = self.storage.list_characters(world_with_map.world_id)?;
        let state = self.current_state(game_id)?;

        let map_rooms = world_with_map.map.rooms();
        let added_rooms = state.movement.dynamic_rooms.values();
        let persona_name = game.persona_name.clone();
        let ignored_names = [game.world_name, game.persona_name]
            .into_iter()
            .chain(characters.into_iter().map(|character| character.sheet.name))
            .chain(map_rooms.chain(added_rooms).map(|room| room.name.clone()))
            .collect();
        Ok(GameNames {
            persona_name,
            ignored_names,
        })
    }

    pub fn get_debug_state(&self, game_id: GameId) -> Result<DebugStateView, ApplicationError> {
        let state = self.current_state(game_id)?;
        let tail = self.storage.stories().tail(game_id)?;
        let count = tail.as_ref().map(|tail| tail.count).unwrap_or(0);
        let history_tail = self.storage.stories().entries(game_id, None, 5)?;
        let status = self.status(game_id)?;
        let (generation_status, step, last_error) = match status {
            Status::Busy(busy) => (GenerationStatus::Busy, busy.step().cloned(), None),
            Status::Failed(failure) => (
                GenerationStatus::Failed(failure.clone()),
                None,
                Some(failure.raw),
            ),
            Status::Idle => (GenerationStatus::Idle, None, None),
        };

        Ok(DebugStateView {
            current_room_id: state.movement.current_room_id.clone(),
            characters_present: state
                .scene
                .characters_present
                .iter()
                .map(|character| character.id.clone())
                .collect(),
            generation_status,
            step,
            encounters: state.encounters.characters.clone(),
            narration_history_tail: history_tail,
            narration_history_length: count,
            dynamic_rooms: state.movement.dynamic_rooms.keys().cloned().collect(),
            dynamic_room_count: state.movement.dynamic_rooms.len(),
            last_error,
            backend_name: None,
            model_name: None,
            current_options: self.dock(game_id)?.offered,
        })
    }

    pub fn story_window(&self, game_id: GameId) -> Result<StoryWindow, ApplicationError> {
        let read = self.storage.stories().window(game_id, STORY_WINDOW_SIZE)?;
        if read.entries.is_empty() {
            return Ok(StoryWindow {
                entries: Vec::new(),
                retrigger_allowed: read.retrigger_allowed,
                world_description: None,
                current_room_name: None,
            });
        }
        let game = self.storage.require_game(game_id.0)?;
        let world = self.storage.require_world(&game.world_key)?;
        let room_names: Vec<Option<String>> = read
            .entries
            .iter()
            .map(|(_, state)| state.room(&world.map).map(|room| room.name.clone()))
            .collect();
        let current_room_name = room_names.last().cloned().flatten();
        let world_description = read
            .holds_the_first_message
            .then(|| shown_world_description(&world.world_card, &game.persona_name))
            .flatten();
        let entries = read
            .entries
            .into_iter()
            .zip(StoryWindow::room_headers(&room_names))
            .map(|((row, _), room_header)| StoryWindowEntry { row, room_header })
            .collect();
        Ok(StoryWindow {
            entries,
            retrigger_allowed: read.retrigger_allowed,
            world_description,
            current_room_name,
        })
    }

    pub fn room_picker(
        &self,
        game_id: GameId,
        message: u64,
    ) -> Result<RoomPicker, ApplicationError> {
        let Some(tail) = self.storage.stories().tail(game_id)? else {
            return Err(ApplicationError::NotAccepted(
                NotAccepted::LastMessageChanged,
            ));
        };
        if tail.last.id != message {
            return Err(ApplicationError::NotAccepted(
                NotAccepted::LastMessageChanged,
            ));
        }
        let state = tail.current_state().ok_or_else(|| {
            ApplicationError::from(EngineError::Internal(crate::error::InternalError::new(
                "stories_tail: the current state is missing",
            )))
        })?;
        let game = self.storage.require_game(game_id.0)?;
        let world = self.storage.require_world(&game.world_key)?;
        let map_rooms = world.map.rooms().map(RoomPickerItem::of_room).collect();
        let mut added_rooms: Vec<RoomPickerItem> = state
            .movement
            .dynamic_rooms
            .values()
            .map(RoomPickerItem::of_room)
            .collect();
        added_rooms.sort_by(|a, b| a.name.cmp(&b.name).then_with(|| a.id.cmp(&b.id)));
        Ok(RoomPicker {
            message_id: tail.last.id,
            current_room_id: state.movement.current_room_id.clone(),
            map_rooms,
            added_rooms,
        })
    }

    #[cfg(feature = "testing")]
    pub fn story_messages(&self, game_id: GameId) -> Result<Vec<Message>, ApplicationError> {
        self.storage.stories().messages(game_id).map_err(Into::into)
    }

    pub fn rewrite_panel_with_busy(
        &self,
        game_id: GameId,
        message: u64,
        busy: Option<&Busy>,
    ) -> Result<Option<RewritePanel>, ApplicationError> {
        let Some(read) = self.storage.rewrite().message_chat(game_id, message)? else {
            return Ok(None);
        };
        Ok(Some(RewritePanel {
            current_text: read.current_text,
            chat: read.chat,
            writing: read.is_last && matches!(busy, Some(Busy::Draft(_))),
            busy: busy.is_some(),
        }))
    }

    #[cfg(feature = "testing")]
    pub fn rewrite_panel(
        &self,
        game_id: GameId,
        message: u64,
    ) -> Result<Option<RewritePanel>, ApplicationError> {
        let busy = self.writer.busy(game_id);
        self.rewrite_panel_with_busy(game_id, message, busy.as_ref())
    }

    pub fn dock(&self, game_id: GameId) -> Result<DockRecord, ApplicationError> {
        Ok(self.storage.docks().get(game_id)?.unwrap_or_default())
    }

    pub fn status(&self, game_id: GameId) -> Result<Status, EngineError> {
        if let Some(busy) = self.writer.busy(game_id) {
            return Ok(Status::Busy(busy));
        }
        let failure = self
            .storage
            .get_game(game_id.0)?
            .and_then(|game| game.failure);
        Ok(match failure {
            Some(failure) => Status::Failed(failure),
            None => Status::Idle,
        })
    }

    pub fn revision_snapshot(&self) -> RevisionSnapshot {
        self.storage.changes().snapshot()
    }

    pub fn busy(&self, game_id: GameId) -> Option<Busy> {
        self.writer.busy(game_id)
    }

    pub fn busy_snapshot(&self) -> BusySnapshot {
        self.writer.busy_snapshot()
    }

    pub fn list_latest_llm_messages(
        &self,
        limit: usize,
    ) -> Result<Vec<LlmMessage>, ApplicationError> {
        self.storage
            .list_latest_llm_messages(limit)
            .map_err(Into::into)
    }

    pub fn llm_message(&self, id: i64) -> Result<Option<LlmMessage>, ApplicationError> {
        self.storage.get_llm_message(id).map_err(Into::into)
    }

    pub fn role_health(&self) -> Result<Vec<RoleHealth>, ApplicationError> {
        Role::ALL
            .iter()
            .map(|role| {
                let newest = self.storage.newest_llm_message_of_role(*role)?;
                Ok(RoleHealth {
                    role: *role,
                    backend_model: newest
                        .as_ref()
                        .map(|m| format!("{} {}", m.backend_name, m.model_name)),
                    last_error: newest.and_then(|m| m.error_message),
                })
            })
            .collect()
    }
}
