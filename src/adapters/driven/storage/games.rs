//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::{DatabaseContext, EngineError};
use crate::domain::model::game::{Game, GameId};
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::adapters::driven::storage::models::game::DbGame;

impl Storage {
    pub fn list_games(&self) -> Result<Vec<Game>, EngineError> {
        self.query_games(
            StorageCall::ListGames,
            "ORDER BY g.updated_at DESC, g.id DESC",
            &[],
        )
    }

    pub fn list_saved_games_page(
        &self,
        active: Option<GameId>,
        limit: u64,
        offset: u64,
    ) -> Result<Vec<Game>, EngineError> {
        let active_id = active.map(|id| id.0 as i64);
        let limit_i64 = limit as i64;
        let offset_i64 = offset as i64;
        self.query_games(
            StorageCall::ListSavedGames,
            "WHERE g.id IS NOT ?1
             ORDER BY g.updated_at DESC, g.id DESC
             LIMIT ?2 OFFSET ?3",
            &[&active_id, &limit_i64, &offset_i64],
        )
    }

    pub fn count_saved_games(&self, active: Option<GameId>) -> Result<u64, EngineError> {
        self.with_backend_mut(StorageCall::CountSavedGames, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let count: i64 = conn
                    .query_row(
                        "SELECT COUNT(*) FROM games WHERE id IS NOT ?1",
                        rusqlite::params![active.map(|id| id.0 as i64)],
                        |row| row.get(0),
                    )
                    .db_context("Failed to count saved games")?;
                Ok(count as u64)
            }
        })
    }

    pub fn get_game(&self, id: u64) -> Result<Option<Game>, EngineError> {
        let game_id = id as i64;
        let mut games =
            self.query_games(StorageCall::GetGame, "WHERE g.id = ?1 LIMIT 1", &[&game_id])?;
        Ok(games.pop())
    }

    fn query_games(
        &self,
        call: StorageCall,
        sql_tail: &str,
        params: &[&dyn rusqlite::ToSql],
    ) -> Result<Vec<Game>, EngineError> {
        self.with_backend_mut(call, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let mut stmt = conn
                    .prepare(&format!(
                        "SELECT {columns}
                         FROM games g
                         LEFT JOIN personas p ON g.persona_key = p.key
                         {sql_tail}",
                        columns = DbGame::COLUMNS,
                    ))
                    .db_context("Failed to prepare game query")?;

                let db_games: Vec<DbGame> = stmt
                    .query_map(params, DbGame::from_row)
                    .db_context("Failed to query games")?
                    .collect::<Result<Vec<_>, _>>()
                    .db_context("Failed to read game row")?;

                db_games.iter().map(DbGame::to_game).collect()
            }
        })
    }

    pub fn require_game(&self, id: u64) -> Result<Game, EngineError> {
        self.get_game(id)?
            .ok_or_else(|| EngineError::GameNotFound(id))
    }

    pub fn newest_game_of_world(&self, world_key: &str) -> Result<Option<GameId>, EngineError> {
        self.with_backend_mut(StorageCall::NewestGameOfWorld, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let mut stmt = conn
                    .prepare(
                        "SELECT id
                         FROM games
                         WHERE world_key = ?1
                         ORDER BY updated_at DESC, id DESC
                         LIMIT 1",
                    )
                    .db_context("Failed to prepare newest game")?;
                let result = stmt.query_row(rusqlite::params![world_key], |row| {
                    Ok(GameId(row.get::<_, i64>(0)? as u64))
                });
                match result {
                    Ok(game_id) => Ok(Some(game_id)),
                    Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
                    Err(e) => Err(e).db_context("Failed to read the newest game of the world"),
                }
            }
        })
    }

    pub fn count_games_using_preset(&self, preset_id: &str) -> Result<usize, EngineError> {
        self.with_backend_mut(
            StorageCall::CountGamesUsingPreset,
            |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    let count: i64 = conn
                        .query_row(
                            "SELECT COUNT(*) FROM games
                         WHERE active_system_prompt_preset_id = ?1
                            OR active_quantifier_prompt_preset_id = ?1
                            OR active_impersonate_prompt_preset_id = ?1
                            OR active_options_prompt_preset_id = ?1",
                            [preset_id],
                            |row| row.get(0),
                        )
                        .db_context("Failed to count the games that use the preset")?;
                    Ok(count as usize)
                }
            },
        )
    }
}
