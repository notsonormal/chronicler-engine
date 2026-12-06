//! [DOC: docs/diataxis/reference/storage.md]

use crate::adapters::driven::storage::core::WriteOverrides;
use crate::adapters::driven::storage::utils::require_message_of_game;
use crate::adapters::driven::storage::write_guard::WriteGuard;
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::domain::model::change::ChangeKind;
use crate::domain::model::dock::{DockRecord, OptionsFailure};
use crate::domain::model::game::{GameSettingsChange, GameId, NewGame};
use crate::domain::model::message::{Message, Swipe, SwipeAt};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::state::generation_status::GenerationFailure;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::error::{DatabaseContext, EngineError};

/// [TRIVIAL_ENUM]
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum TxWrite {
    InsertGame,
    DeleteGame,
    InsertMessage,
    SetActiveSwipe,
    DeleteMessage,
    InsertSwipe,
    SetSwipeText,
    SetSwipeState,
    InsertMemoryEntries,
    SetGameFailure,
    SetGameSettings,
    PutDock,
    PutOptionsFailure,
}

/// A unit opens only in `gate.rs`; a test gets its token from `test_support`.
#[derive(Clone)]
pub struct TxToken(());

impl TxToken {
    pub(crate) fn new() -> Self {
        Self(())
    }
}

/// Every write goes to the Game the `Tx` holds, so no write can reach another Game. A
/// `Storage` call inside the closure deadlocks on the backend mutex the unit holds.
pub struct Tx<'a> {
    conn: rusqlite::Transaction<'a>,
    guard: WriteGuard,
    game: GameId,
}

impl<'a> Tx<'a> {
    pub(crate) fn new(
        conn: rusqlite::Transaction<'a>,
        writes: WriteOverrides,
        game: GameId,
    ) -> Self {
        Self {
            conn,
            guard: WriteGuard::new(writes),
            game,
        }
    }

    pub(crate) fn create(
        conn: rusqlite::Transaction<'a>,
        writes: WriteOverrides,
        request: &NewGame,
    ) -> Result<Self, EngineError> {
        let mut guard = WriteGuard::new(writes);
        let game = guard.write(TxWrite::InsertGame, || Self::write_game_row(&conn, request))?;
        Ok(Self { conn, guard, game })
    }

    pub(crate) fn write_game_row(
        conn: &rusqlite::Connection,
        request: &NewGame,
    ) -> Result<GameId, EngineError> {
        let now = chrono::Utc::now().to_rfc3339();
        let display_name = request.display_name();
        conn.execute(
            "INSERT INTO games (world_name, world_key, persona_key, persona_name, name, display_name, created_at, updated_at, narrator_mode, narrative_perspective, narrative_tense, active_system_prompt_preset_id, active_quantifier_prompt_preset_id, active_impersonate_prompt_preset_id, active_options_prompt_preset_id, options_always_on) \
                 VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?7, ?8, ?9, ?10, ?11, ?12, ?13, ?14, ?15)",
            rusqlite::params![
                request.world_name,
                request.world_key,
                request.persona_key,
                request.persona_name,
                request.name,
                display_name,
                &now,
                request.settings.narrator_mode.as_str(),
                request.settings.narrative_perspective.as_str(),
                request.settings.narrative_tense.as_str(),
                request.settings.presets.system_id,
                request.settings.presets.quantifier_id,
                request.settings.presets.impersonate_id,
                request.settings.presets.options_id,
                request.settings.options_always_on as i64,
            ],
        )
        .db_context("Failed to create game")?;
        Ok(GameId(conn.last_insert_rowid() as u64))
    }

    fn write<T>(
        &mut self,
        write: TxWrite,
        body: impl FnOnce(&rusqlite::Connection, GameId) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        let (conn, game) = (&*self.conn, self.game);
        self.guard.write(write, || body(conn, game))
    }

    pub fn delete_game(&mut self) -> Result<(), EngineError> {
        self.write(TxWrite::DeleteGame, |conn, game| {
            conn.execute(
                "DELETE FROM games WHERE id = ?1",
                rusqlite::params![game.0 as i64],
            )
            .db_context("Failed to delete game")?;
            Ok(())
        })
    }

    pub fn insert_message(&mut self, message: &Message) -> Result<u64, EngineError> {
        self.write(TxWrite::InsertMessage, |conn, game| {
            let message_type_json = serde_json::to_string(&message.message_type)?;
            conn.execute(
                "INSERT INTO messages (game_id, message_type, kind, timestamp, active_swipe_index)
                 VALUES (?1, ?2, ?3, ?4, ?5)",
                rusqlite::params![
                    game.0 as i64,
                    message_type_json,
                    serde_json::to_string(&message.kind)?,
                    message.timestamp.to_rfc3339(),
                    message.active_swipe_index as i64,
                ],
            )
            .db_context("Failed to insert message")?;
            Ok(conn.last_insert_rowid() as u64)
        })
    }

    pub fn set_active_swipe(&mut self, at: SwipeAt) -> Result<(), EngineError> {
        self.write(TxWrite::SetActiveSwipe, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            conn.execute(
                "UPDATE messages SET active_swipe_index = ?1 WHERE id = ?2",
                rusqlite::params![at.swipe as i64, at.message as i64],
            )
            .db_context("Failed to set the active swipe")?;
            Ok(())
        })
    }

    pub fn delete_message(&mut self, message: u64) -> Result<(), EngineError> {
        self.write(TxWrite::DeleteMessage, |conn, game| {
            require_message_of_game(conn, message, game)?;
            conn.execute(
                "DELETE FROM messages WHERE id = ?1",
                rusqlite::params![message as i64],
            )
            .db_context("Failed to delete message")?;
            Ok(())
        })
    }

    pub fn insert_swipe(&mut self, at: SwipeAt, swipe: &Swipe) -> Result<(), EngineError> {
        self.write(TxWrite::InsertSwipe, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            conn.execute(
                "INSERT INTO message_swipes (message_id, swipe_index, text, event_header, impersonated, guide_text, impersonate_direction, state, maker)
                 VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9)",
                rusqlite::params![
                    at.message as i64,
                    at.swipe as i64,
                    &swipe.text,
                    swipe.event_header.as_deref(),
                    if swipe.impersonated { 1 } else { 0 },
                    swipe.guide_text.as_deref(),
                    swipe.impersonate_direction.as_deref(),
                    serde_json::to_string(&swipe.state)?,
                    serde_json::to_string(&swipe.maker)?,
                ],
            )
            .db_context("Failed to insert swipe")?;
            Ok(())
        })
    }

    /// Appends after the entries the Swipe already holds, so the entries that the write
    /// ahead saves call by call read back in the order they were written.
    pub fn insert_memory_entries(
        &mut self,
        at: SwipeAt,
        entries: &[MemoryEntry],
    ) -> Result<(), EngineError> {
        self.write(TxWrite::InsertMemoryEntries, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            let next_position: i64 = conn
                .query_row(
                    "SELECT COALESCE(MAX(e.position) + 1, 0) FROM memory_entries e \
                     JOIN message_swipes s ON s.id = e.swipe_id \
                     WHERE s.message_id = ?1 AND s.swipe_index = ?2",
                    rusqlite::params![at.message as i64, at.swipe as i64],
                    |row| row.get(0),
                )
                .db_context("Failed to read the next memory entry position")?;
            let mut insert = conn
                .prepare(
                    "INSERT INTO memory_entries \
                     (swipe_id, position, from_message, to_message, story_time, place, took_part, others, what_happened) \
                     VALUES ((SELECT id FROM message_swipes WHERE message_id = ?1 AND swipe_index = ?2), \
                             ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10)",
                )
                .db_context("Failed to prepare the memory entry")?;
            for (offset, entry) in entries.iter().enumerate() {
                insert
                    .execute(rusqlite::params![
                        at.message as i64,
                        at.swipe as i64,
                        next_position + offset as i64,
                        entry.from as i64,
                        entry.to as i64,
                        &entry.time,
                        &entry.place,
                        serde_json::to_string(&entry.took_part)?,
                        serde_json::to_string(&entry.others)?,
                        &entry.what_happened,
                    ])
                    .db_context("Failed to insert the memory entry")?;
            }
            Ok(())
        })
    }

    pub fn set_swipe_text(&mut self, at: SwipeAt, text: &str) -> Result<(), EngineError> {
        self.write(TxWrite::SetSwipeText, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            conn.execute(
                "UPDATE message_swipes SET text = ?1 WHERE message_id = ?2 AND swipe_index = ?3",
                rusqlite::params![text, at.message as i64, at.swipe as i64],
            )
            .db_context("Failed to set the swipe text")?;
            Ok(())
        })
    }

    pub fn set_swipe_state(&mut self, at: SwipeAt, state: &SwipeState) -> Result<(), EngineError> {
        self.write(TxWrite::SetSwipeState, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            conn.execute(
                "UPDATE message_swipes SET state = ?1 WHERE message_id = ?2 AND swipe_index = ?3",
                rusqlite::params![
                    serde_json::to_string(state)?,
                    at.message as i64,
                    at.swipe as i64,
                ],
            )
            .db_context("Failed to set the swipe state")?;
            Ok(())
        })
    }

    pub fn set_game_failure(
        &mut self,
        failure: Option<&GenerationFailure>,
    ) -> Result<(), EngineError> {
        self.write(TxWrite::SetGameFailure, |conn, game| {
            conn.execute(
                "UPDATE games SET failure = ?1 WHERE id = ?2",
                rusqlite::params![
                    failure.map(serde_json::to_string).transpose()?,
                    game.0 as i64
                ],
            )
            .db_context("Failed to set the failure line")?;
            Ok(())
        })
    }

    pub fn set_game_settings(&mut self, change: &GameSettingsChange) -> Result<(), EngineError> {
        self.write(TxWrite::SetGameSettings, |conn, game| {
            let now = chrono::Utc::now().to_rfc3339();
            let id = game.0 as i64;
            let affected = match change {
                GameSettingsChange::Posture { perspective, tense } => conn.execute(
                    "UPDATE games SET narrative_perspective=?, narrative_tense=?, updated_at=? WHERE id=?",
                    rusqlite::params![perspective.as_str(), tense.as_str(), &now, id],
                ),
                GameSettingsChange::Mode {
                    mode,
                    system_id,
                    quantifier_id,
                    impersonate_id,
                    perspective,
                } => conn.execute(
                    "UPDATE games SET narrator_mode=?, narrative_perspective=?, active_system_prompt_preset_id=?, active_quantifier_prompt_preset_id=?, active_impersonate_prompt_preset_id=?, updated_at=? WHERE id=?",
                    rusqlite::params![
                        mode.as_str(),
                        perspective.as_str(),
                        system_id,
                        quantifier_id,
                        impersonate_id,
                        &now,
                        id,
                    ],
                ),
                GameSettingsChange::Presets(selection) => conn.execute(
                    "UPDATE games SET active_system_prompt_preset_id=?, active_quantifier_prompt_preset_id=?, active_impersonate_prompt_preset_id=?, active_options_prompt_preset_id=?, updated_at=? WHERE id=?",
                    rusqlite::params![
                        selection.system_id,
                        selection.quantifier_id,
                        selection.impersonate_id,
                        selection.options_id,
                        &now,
                        id,
                    ],
                ),
                GameSettingsChange::DisplayNameAndSettings {
                    display_name,
                    settings,
                } => conn.execute(
                    "UPDATE games SET display_name=?, narrator_mode=?, narrative_perspective=?, narrative_tense=?, active_system_prompt_preset_id=?, active_quantifier_prompt_preset_id=?, active_impersonate_prompt_preset_id=?, active_options_prompt_preset_id=?, options_always_on=?, updated_at=? WHERE id=?",
                    rusqlite::params![
                        display_name.as_str(),
                        settings.narrator_mode.as_str(),
                        settings.narrative_perspective.as_str(),
                        settings.narrative_tense.as_str(),
                        settings.presets.system_id,
                        settings.presets.quantifier_id,
                        settings.presets.impersonate_id,
                        settings.presets.options_id,
                        settings.options_always_on as i64,
                        &now,
                        id,
                    ],
                ),
            }
            .db_context("Failed to update the Game settings")?;
            if affected == 0 {
                return Err(EngineError::GameNotFound(game.0));
            }
            Ok(())
        })
    }

    pub fn put_dock(&mut self, record: &DockRecord) -> Result<(), EngineError> {
        self.write(TxWrite::PutDock, |conn, game| {
            Self::write_dock(conn, game, record)
        })
    }

    pub fn put_options_failure(&mut self, failure: &OptionsFailure) -> Result<(), EngineError> {
        self.write(TxWrite::PutOptionsFailure, |conn, game| {
            conn.execute(
                "INSERT INTO game_docks (game_id, notice) VALUES (?1, ?2) \
                 ON CONFLICT(game_id) DO UPDATE SET notice = excluded.notice",
                rusqlite::params![game.0 as i64, serde_json::to_string(failure)?],
            )
            .db_context("Failed to write the Options failure")?;
            Ok(())
        })
    }

    fn write_dock(
        conn: &rusqlite::Connection,
        game: GameId,
        record: &DockRecord,
    ) -> Result<(), EngineError> {
        let offered = serde_json::to_string(&record.offered)?;
        conn.execute(
            "INSERT OR REPLACE INTO game_docks (game_id, offered, notice) VALUES (?1, ?2, ?3)",
            rusqlite::params![
                game.0 as i64,
                offered,
                record
                    .failure
                    .as_ref()
                    .map(serde_json::to_string)
                    .transpose()?,
            ],
        )
        .db_context("Failed to write the dock record")?;
        Ok(())
    }

    fn commit(self) -> Result<Vec<ChangeKind>, EngineError> {
        self.conn
            .commit()
            .db_context("Failed to commit transaction")?;
        Ok(self.guard.into_changed())
    }
}

/// [TRIVIAL_ENUM]
enum UnitGame<'a> {
    Existing(GameId),
    New(&'a NewGame),
}

impl Storage {
    /// An `Err` or a panic from `f` rolls the unit back.
    pub fn transaction<F, T>(&self, game: GameId, _token: TxToken, f: F) -> Result<T, EngineError>
    where
        F: FnOnce(&mut Tx<'_>) -> Result<T, EngineError>,
    {
        self.run_transaction(UnitGame::Existing(game), |_, tx| f(tx))
    }

    pub fn transaction_new_game<F, T>(
        &self,
        request: &NewGame,
        _token: TxToken,
        f: F,
    ) -> Result<T, EngineError>
    where
        F: FnOnce(GameId, &mut Tx<'_>) -> Result<T, EngineError>,
    {
        self.run_transaction(UnitGame::New(request), f)
    }

    fn run_transaction<F, T>(&self, unit_game: UnitGame<'_>, f: F) -> Result<T, EngineError>
    where
        F: FnOnce(GameId, &mut Tx<'_>) -> Result<T, EngineError>,
    {
        self.with_backend_writes(StorageCall::Transaction, |backend, writes| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let unit = conn
                    .unchecked_transaction()
                    .db_context("Failed to begin transaction")?;
                let mut tx = match unit_game {
                    UnitGame::Existing(game) => Tx::new(unit, writes, game),
                    UnitGame::New(request) => Tx::create(unit, writes, request)?,
                };
                let game = tx.game;
                let value = f(game, &mut tx)?;
                let changed = tx.commit()?;
                self.changes().raise_unit(game, &changed);
                Ok(value)
            }
        })
    }
}
