//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::application::errors::ApplicationError;
use crate::application::generation::gate::busy::{Busy, BusySnapshot, ScreenSnapshot, Status};
use crate::application::generation::gate::game_writer::GameWriter;
use crate::application::generation::gate::holder::Holder;
use crate::application::generation::gate::registry::BusyRegistry;
use crate::domain::model::game::{Game, GameId};
use crate::domain::model::state::generation_status::{GenerationFailure, Record};
use crate::error::EngineError;

impl GameWriter {
    fn status_from_loaded(holder: Option<&Holder>, row: Option<&Game>) -> Status {
        if let Some(holder) = holder.filter(|holder| holder.has_active_job()) {
            return Status::Busy(holder.busy());
        }
        if let Some(failure) = row.and_then(|game| game.failure.as_ref()) {
            return Status::Failed(failure.clone());
        }
        match holder {
            Some(holder) => Status::Busy(holder.busy()),
            None => Status::Idle,
        }
    }

    pub fn status(&self, game: GameId) -> Result<Status, EngineError> {
        self.hold(|holders, _opener| {
            let holder = holders.get(&game);
            if let Some(active) = holder.filter(|holder| holder.has_active_job()) {
                return Ok(Status::Busy(active.busy()));
            }
            let row = self.storage.get_game(game.0)?;
            Ok(Self::status_from_loaded(holder, row.as_ref()))
        })
    }

    pub fn busy(&self, game: GameId) -> Option<Busy> {
        self.hold(|holders, _opener| holders.get(&game).map(Holder::busy))
    }

    fn status_from_result(
        holder: Option<&Holder>,
        loaded: &Result<Option<Game>, EngineError>,
    ) -> Result<Status, GenerationFailure> {
        if let Some(active) = holder.filter(|holder| holder.has_active_job()) {
            return Ok(Status::Busy(active.busy()));
        }
        match loaded {
            Ok(game_row) => Ok(Self::status_from_loaded(holder, game_row.as_ref())),
            Err(error) => {
                tracing::error!("render_status_display: {error}");
                Err(GenerationFailure::unreadable(Record::Game, error))
            }
        }
    }

    pub fn screen_snapshot(&self, game: Option<GameId>) -> ScreenSnapshot {
        self.hold(|holders, _opener| {
            let busy = BusySnapshot {
                games: BusyRegistry::busy_of_each(holders),
            };
            let row = game.map(|game_id| self.storage.get_game(game_id.0));
            let status = match (game, row.as_ref()) {
                (Some(game_id), Some(loaded)) => {
                    Self::status_from_result(holders.get(&game_id), loaded)
                }
                _ => Ok(Status::Idle),
            };
            let active_game = row.map(|result| result.map_err(ApplicationError::from));
            ScreenSnapshot {
                busy,
                active_game,
                status,
            }
        })
    }
}
