//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::types::Value;

use crate::adapters::driven::storage::core::WriteOverrides;
use crate::adapters::driven::storage::models::game::DbGame;
use crate::adapters::driven::storage::stories::StoryReads;
use crate::adapters::driven::storage::utils::{require_draft_of_game, require_message_of_game};
use crate::adapters::driven::storage::write_guard::WriteGuard;
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::domain::model::card_change::{CardChange, CardTarget};
use crate::domain::model::dock::{DockRecord, OptionsFailure};
use crate::domain::model::game::{GameSettingsSave, GameId, NewGame};
use crate::domain::model::message::{Message, Swipe, SwipeAt};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::state::generation_status::GenerationFailure;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::error::{DatabaseContext, EngineError, InternalError};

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
    CopyMemoryEntries,
    InsertCardChanges,
    CopyCardChanges,
    AddRewriteRequest,
    AddDraft,
    ShowDraft,
    MarkDraftUsed,
    SetGameFailure,
    SetGameSettings,
    PutDock,
    PutOptionsFailure,
    GiveLlmMessagesTo,
}

/// A unit opens only in `gate.rs`; a test gets its token from `test_support`.
#[derive(Clone)]
pub struct TxToken(());

impl TxToken {
    pub(crate) fn new() -> Self {
        Self(())
    }
}

/// Calling `Storage` inside a transaction closure deadlocks on the backend mutex held by `Tx`.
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
        let (setting_columns, setting_values): (Vec<&str>, Vec<Value>) =
            DbGame::settings_columns(&request.settings)
                .into_iter()
                .unzip();
        let mut columns = vec![
            "world_name",
            "world_key",
            "persona_key",
            "name",
            "display_name",
            "created_at",
            "updated_at",
        ];
        columns.extend(setting_columns);
        let mut values: Vec<Value> = vec![
            Value::Text(request.world_name.clone()),
            Value::Text(request.world_key.clone()),
            Value::Text(request.persona_key.clone()),
            Value::Text(request.name.clone()),
            Value::Text(request.display_name()),
            Value::Text(now.clone()),
            Value::Text(now),
        ];
        values.extend(setting_values);
        let placeholders = vec!["?"; columns.len()].join(", ");
        conn.execute(
            &format!(
                "INSERT INTO games ({}) VALUES ({placeholders})",
                columns.join(", ")
            ),
            rusqlite::params_from_iter(values),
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

    /// The move shares the transaction of the delete, because a transaction holds the backend
    /// mutex: a model call of this Game's Job writes `llm_messages` through that mutex, so its
    /// save cannot land between the move and the cascade of the delete.
    pub fn give_llm_messages_to(&mut self, new_game: GameId) -> Result<(), EngineError> {
        self.write(TxWrite::GiveLlmMessagesTo, |conn, game| {
            conn.execute(
                "UPDATE llm_messages SET game_id = ?1 WHERE game_id = ?2",
                rusqlite::params![new_game.0 as i64, game.0 as i64],
            )
            .db_context("Failed to move the LLM messages to the new Game")?;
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

    pub fn insert_message_with_swipes(&mut self, message: &Message) -> Result<u64, EngineError> {
        let message_id = self.insert_message(message)?;
        for (swipe, entry) in message.swipes.iter().enumerate() {
            self.insert_swipe(
                SwipeAt {
                    message: message_id,
                    swipe,
                },
                entry,
            )?;
        }
        Ok(message_id)
    }

    /// Appends rather than replacing so write-ahead calls persist entries incrementally in order.
    pub fn insert_memory_entries(
        &mut self,
        at: SwipeAt,
        entries: &[MemoryEntry],
    ) -> Result<(), EngineError> {
        self.write(TxWrite::InsertMemoryEntries, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            Self::append_memory_entries(conn, at, entries)
        })
    }

    pub fn copy_memory_entries(
        &mut self,
        from: SwipeAt,
        to: SwipeAt,
        before_message: u64,
    ) -> Result<(), EngineError> {
        self.write(TxWrite::CopyMemoryEntries, |conn, game| {
            require_message_of_game(conn, from.message, game)?;
            require_message_of_game(conn, to.message, game)?;
            let entries = StoryReads::swipe_memory_entries_of(conn, from, before_message)?;
            Self::append_memory_entries(conn, to, &entries)
        })
    }

    fn append_memory_entries(
        conn: &rusqlite::Connection,
        at: SwipeAt,
        entries: &[MemoryEntry],
    ) -> Result<(), EngineError> {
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
    }

    /// Appends rather than replacing so write-ahead calls persist card changes incrementally in order.
    pub fn insert_card_changes(
        &mut self,
        at: SwipeAt,
        changes: &[CardChange],
    ) -> Result<(), EngineError> {
        self.write(TxWrite::InsertCardChanges, |conn, game| {
            require_message_of_game(conn, at.message, game)?;
            Self::append_card_changes(conn, game, at, changes)
        })
    }

    pub fn copy_card_changes(
        &mut self,
        from: SwipeAt,
        to: SwipeAt,
        before_message: u64,
    ) -> Result<(), EngineError> {
        self.write(TxWrite::CopyCardChanges, |conn, game| {
            require_message_of_game(conn, from.message, game)?;
            require_message_of_game(conn, to.message, game)?;
            let changes = StoryReads::swipe_card_changes_of(conn, from, before_message)?;
            Self::append_card_changes(conn, game, to, &changes)
        })
    }

    fn append_card_changes(
        conn: &rusqlite::Connection,
        game: GameId,
        at: SwipeAt,
        changes: &[CardChange],
    ) -> Result<(), EngineError> {
        if changes.is_empty() {
            return Ok(());
        }
        let swipe_id: i64 = conn
            .query_row(
                "SELECT id FROM message_swipes WHERE message_id = ?1 AND swipe_index = ?2",
                rusqlite::params![at.message as i64, at.swipe as i64],
                |row| row.get(0),
            )
            .db_context("Failed to locate the swipe for card changes")?;
        let next_position: i64 = conn
            .query_row(
                "SELECT COALESCE(MAX(position) + 1, 0) FROM card_changes WHERE swipe_id = ?1",
                rusqlite::params![swipe_id],
                |row| row.get(0),
            )
            .db_context("Failed to read the next card change position")?;
        let mut insert = conn
            .prepare(
                "INSERT INTO card_changes \
                 (game_id, swipe_id, position, origin, source_message, card_kind, card_character_id, \
                  field, with_kind, with_character_id, replaces_text, new_text) \
                 VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?9, ?10, ?11, ?12)",
            )
            .db_context("Failed to prepare the card change")?;
        for (offset, change) in changes.iter().enumerate() {
            let (card_kind, card_char_id) = Self::card_target_columns(&change.target);
            let (with_kind, with_char_id) =
                change.field.with_target().map_or((None, None), |target| {
                    let (kind, id) = Self::card_target_columns(target);
                    (Some(kind), id)
                });
            insert
                .execute(rusqlite::params![
                    game.0 as i64,
                    swipe_id,
                    next_position + offset as i64,
                    change.origin.as_str(),
                    change.source_message.map(|id| id as i64),
                    card_kind,
                    card_char_id,
                    change.field.as_str(),
                    with_kind,
                    with_char_id,
                    &change.replaces,
                    &change.text,
                ])
                .db_context("Failed to insert the card change")?;
        }
        Ok(())
    }

    fn card_target_columns(target: &CardTarget) -> (&'static str, Option<&str>) {
        (target.card_kind(), target.character_id())
    }

    pub fn add_rewrite_request(&mut self, message: u64, text: &str) -> Result<u64, EngineError> {
        self.write(TxWrite::AddRewriteRequest, |conn, game| {
            require_message_of_game(conn, message, game)?;
            conn.execute(
                "INSERT INTO rewrite_rows (message_id, request_id, text) VALUES (?1, NULL, ?2)",
                rusqlite::params![message as i64, text],
            )
            .db_context("Failed to add the request")?;
            Ok(conn.last_insert_rowid() as u64)
        })
    }

    pub fn add_draft(&mut self, message: u64, text: &str) -> Result<u64, EngineError> {
        self.write(TxWrite::AddDraft, |conn, game| {
            require_message_of_game(conn, message, game)?;
            let request: i64 = conn
                .query_row(
                    "SELECT MAX(id) FROM rewrite_rows WHERE message_id = ?1 AND request_id IS NULL",
                    rusqlite::params![message as i64],
                    |row| row.get::<_, Option<i64>>(0),
                )
                .db_context("Failed to find the last request")?
                .ok_or_else(|| {
                    EngineError::Internal(InternalError::new(format!(
                        "the chat of message {message} has no request"
                    )))
                })?;
            conn.execute(
                "INSERT INTO rewrite_rows (message_id, request_id, text) VALUES (?1, ?2, ?3)",
                rusqlite::params![message as i64, request, text],
            )
            .db_context("Failed to add the Draft")?;
            let draft = conn.last_insert_rowid() as u64;
            Self::write_shown_draft(conn, draft)?;
            Ok(draft)
        })
    }

    pub fn show_draft(&mut self, draft: u64) -> Result<(), EngineError> {
        self.write(TxWrite::ShowDraft, |conn, game| {
            require_draft_of_game(conn, draft, game)?;
            Self::write_shown_draft(conn, draft)
        })
    }

    pub fn mark_draft_used(&mut self, draft: u64) -> Result<(), EngineError> {
        self.write(TxWrite::MarkDraftUsed, |conn, game| {
            require_draft_of_game(conn, draft, game)?;
            conn.execute(
                "UPDATE rewrite_rows SET used = 1 WHERE id = ?1",
                rusqlite::params![draft as i64],
            )
            .db_context("Failed to mark the Draft used")?;
            Ok(())
        })
    }

    fn write_shown_draft(conn: &rusqlite::Connection, draft: u64) -> Result<(), EngineError> {
        conn.execute(
            "UPDATE rewrite_rows SET shown = (id = ?1) \
             WHERE request_id = (SELECT request_id FROM rewrite_rows WHERE id = ?1)",
            rusqlite::params![draft as i64],
        )
        .db_context("Failed to show the Draft")?;
        Ok(())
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

    fn require_game_row_affected(affected: usize, game: GameId) -> Result<(), EngineError> {
        if affected == 0 {
            return Err(EngineError::GameNotFound(game.0));
        }
        Ok(())
    }

    pub fn set_game_failure(
        &mut self,
        failure: Option<&GenerationFailure>,
    ) -> Result<(), EngineError> {
        self.write(TxWrite::SetGameFailure, |conn, game| {
            let affected = conn
                .execute(
                    "UPDATE games SET failure = ?1 WHERE id = ?2",
                    rusqlite::params![
                        failure.map(serde_json::to_string).transpose()?,
                        game.0 as i64
                    ],
                )
                .db_context("Failed to set the failure line")?;
            Self::require_game_row_affected(affected, game)
        })
    }

    pub fn set_game_settings(&mut self, save: &GameSettingsSave) -> Result<(), EngineError> {
        self.write(TxWrite::SetGameSettings, |conn, game| {
            let now = chrono::Utc::now().to_rfc3339();
            let id = game.0 as i64;
            let GameSettingsSave {
                display_name,
                settings,
            } = save;
            let (setting_columns, setting_values): (Vec<&str>, Vec<Value>) =
                DbGame::settings_columns(settings).into_iter().unzip();
            let assignments = setting_columns
                .iter()
                .map(|column| format!("{column}=?"))
                .collect::<Vec<_>>()
                .join(", ");
            let mut values = vec![Value::Text(display_name.as_str().to_string())];
            values.extend(setting_values);
            values.extend([Value::Text(now), Value::Integer(id)]);
            let affected = conn
                .execute(
                    &format!(
                        "UPDATE games SET display_name=?, {assignments}, updated_at=? WHERE id=?"
                    ),
                    rusqlite::params_from_iter(values),
                )
                .db_context("Failed to update the Game settings")?;
            Self::require_game_row_affected(affected, game)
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

    fn commit(self) -> Result<bool, EngineError> {
        self.conn
            .commit()
            .db_context("Failed to commit transaction")?;
        Ok(self.guard.wrote())
    }
}

/// [TRIVIAL_ENUM]
enum UnitGame<'a> {
    Existing(GameId),
    New(&'a NewGame),
}

impl Storage {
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
                if tx.commit()? {
                    self.changes().bump();
                }
                Ok(value)
            }
        })
    }
}
