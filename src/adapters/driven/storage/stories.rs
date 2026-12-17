//! [DOC: docs/diataxis/reference/storage.md]

use crate::adapters::driven::storage::models::message::DbMessage;
use crate::adapters::driven::storage::models::swipe::DbSwipe;
use crate::adapters::driven::storage::utils::{parse_datetime, require_message_of_game};
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::domain::model::card_change::{
    CardChange, CardChangeField, CardChangeOrigin, CardChanges, CardTarget,
};
use crate::domain::model::game::GameId;
use crate::domain::model::message::{Maker, Message, SwipeAt};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::tail::Tail;
use crate::error::{DatabaseContext, EngineError, InternalError};

/// The biggest story read there is: the callers that take the whole story pass it,
/// and the assembler drops the oldest Messages to fit the connection's budget.
pub const STORY_LIMIT: usize = i32::MAX as usize;

const ENTRY_COLUMNS: &str = "m.id, m.message_type, m.kind, m.timestamp, COALESCE(s.text, ''), s.event_header, \
     (SELECT COUNT(*) FROM message_swipes WHERE message_id = m.id), m.active_swipe_index, s.maker";
// The index of the column after `ENTRY_COLUMNS`: keep it equal to the columns that `story_row` reads.
const ENTRY_COLUMN_COUNT: usize = 9;
const MEMORY_ENTRY_COLUMNS: &str = "e.from_message, e.to_message, e.story_time, e.place, \
     e.took_part, e.others, e.what_happened";
const CARD_CHANGE_COLUMNS: &str = "c.card_kind, c.card_character_id, c.field, \
     c.with_kind, c.with_character_id, c.replaces_text, c.new_text, c.origin, c.source_message";
const ENTRY_FROM: &str = "FROM messages m \
     LEFT JOIN message_swipes s ON s.message_id = m.id AND s.swipe_index = m.active_swipe_index";

pub struct StoryWindowRead {
    pub entries: Vec<(StoryRow, SwipeState)>,
    pub retrigger_allowed: bool,
    pub holds_the_first_message: bool,
}

pub struct StoryReads<'a> {
    storage: &'a Storage,
}

impl Storage {
    pub fn stories(&self) -> StoryReads<'_> {
        StoryReads { storage: self }
    }
}

impl StoryReads<'_> {
    /// Reads the last two Messages and their Swipe states, and nothing else.
    pub fn tail(&self, game: GameId) -> Result<Option<Tail>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesTail, |backend| match backend {
                Backend::Sqlite { pool } => Self::read_tail(&pool.conn(), game),
            })
    }

    /// The newest `limit` entries, oldest first, each with its active Swipe state, and
    /// whether the end of the story allows a Retrigger. One connection holds every
    /// read, so no write lands between them.
    pub fn window(&self, game: GameId, limit: usize) -> Result<StoryWindowRead, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesWindow, |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    let entries = Self::window_entries_of(&conn, game, limit)?;
                    let tail = Self::read_tail(&conn, game)?;
                    let retrigger_allowed = tail.as_ref().is_some_and(Tail::retrigger_allowed);
                    let holds_the_first_message =
                        tail.is_some_and(|tail| tail.count == entries.len());
                    Ok(StoryWindowRead {
                        entries,
                        retrigger_allowed,
                        holds_the_first_message,
                    })
                }
            })
    }

    fn read_tail(conn: &rusqlite::Connection, game: GameId) -> Result<Option<Tail>, EngineError> {
        let count = Self::message_count(conn, game)?;
        if count == 0 {
            return Ok(None);
        }
        let ids = Self::last_message_ids(conn, game, 2)?;
        let Some(last_id) = ids.last().copied() else {
            return Ok(None);
        };

        let last = Self::load_message(conn, last_id)?;
        let state_before_last = match ids.iter().rev().nth(1) {
            Some(before_id) => {
                let at = SwipeAt {
                    message: *before_id as u64,
                    swipe: Self::active_swipe_index(conn, *before_id)?,
                };
                Self::load_swipe_state(conn, at)?.map(|state| (at, state))
            }
            None => None,
        };

        Ok(Some(Tail {
            last,
            state_before_last,
            count,
        }))
    }

    pub fn swipe_state(
        &self,
        game: GameId,
        at: SwipeAt,
    ) -> Result<Option<SwipeState>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesSwipeState, |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    require_message_of_game(&conn, at.message, game)?;
                    Self::load_swipe_state(&conn, at)
                }
            })
    }

    /// Every Message of the story with all its Swipes, oldest first, and no Swipe
    /// state beyond the one each Swipe holds.
    #[cfg(feature = "testing")]
    pub fn messages(&self, game: GameId) -> Result<Vec<Message>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesMessages, |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    let ids = Self::last_message_ids(&conn, game, STORY_LIMIT)?;
                    ids.into_iter()
                        .map(|id| Self::load_message(&conn, id))
                        .collect()
                }
            })
    }

    pub fn active_swipe(&self, game: GameId, message: u64) -> Result<Option<SwipeAt>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesActiveSwipe, |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    match conn.query_row(
                        "SELECT active_swipe_index FROM messages WHERE id = ?1 AND game_id = ?2",
                        rusqlite::params![message as i64, game.0 as i64],
                        |row| row.get::<_, i64>(0),
                    ) {
                        Ok(swipe) => Ok(Some(SwipeAt {
                            message,
                            swipe: swipe as usize,
                        })),
                        Err(rusqlite::Error::QueryReturnedNoRows) => Ok(None),
                        Err(e) => Err(e).db_context("Failed to read the active swipe"),
                    }
                }
            })
    }

    pub fn has_text(&self, game: GameId) -> Result<bool, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesHasText, |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    let found: i64 = conn
                        .query_row(
                            "SELECT EXISTS(SELECT 1 FROM messages m \
                             JOIN message_swipes s ON s.message_id = m.id AND s.swipe_index = m.active_swipe_index \
                             WHERE m.game_id = ?1 AND TRIM(COALESCE(s.text, '')) <> '')",
                            rusqlite::params![game.0 as i64],
                            |row| row.get(0),
                        )
                        .db_context("Failed to read the story text")?;
                    Ok(found != 0)
                }
            })
    }

    /// The `limit` newest Messages before `before` (exclusive), oldest first, and no
    /// Swipe state.
    pub fn entries(
        &self,
        game: GameId,
        before: Option<u64>,
        limit: usize,
    ) -> Result<Vec<StoryRow>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesEntries, |backend| match backend {
                Backend::Sqlite { pool } => Self::entries_of(&pool.conn(), game, before, limit),
            })
    }

    /// The memory entries of the active Swipes of the Messages before `before` (exclusive),
    /// oldest first.
    pub fn memory_entries(
        &self,
        game: GameId,
        before: Option<u64>,
    ) -> Result<MemoryEntries, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesMemoryEntries, |backend| match backend {
                Backend::Sqlite { pool } => Self::memory_entries_of(&pool.conn(), game, before),
            })
    }

    /// The memory entries of the Swipe at `at` whose Messages all come before `before`,
    /// oldest first. An entry that covers the Message `before` itself tells its old text.
    pub fn memory_entries_of_swipe(
        &self,
        game: GameId,
        at: SwipeAt,
        before: u64,
    ) -> Result<Vec<MemoryEntry>, EngineError> {
        self.storage
            .with_backend_mut(
                StorageCall::StoriesSwipeMemoryEntries,
                |backend| match backend {
                    Backend::Sqlite { pool } => {
                        let conn = pool.conn();
                        require_message_of_game(&conn, at.message, game)?;
                        Self::swipe_memory_entries_of(&conn, at, before)
                    }
                },
            )
    }

    pub(super) fn swipe_memory_entries_of(
        conn: &rusqlite::Connection,
        at: SwipeAt,
        before: u64,
    ) -> Result<Vec<MemoryEntry>, EngineError> {
        Self::read_memory_entries(
            conn,
            &format!(
                "SELECT {MEMORY_ENTRY_COLUMNS} FROM memory_entries e \
                 JOIN message_swipes s ON s.id = e.swipe_id \
                 WHERE s.message_id = ?1 AND s.swipe_index = ?2 AND e.to_message < ?3 \
                 ORDER BY e.position"
            ),
            rusqlite::params![at.message as i64, at.swipe as i64, before as i64],
        )
    }

    fn memory_entries_of(
        conn: &rusqlite::Connection,
        game: GameId,
        before: Option<u64>,
    ) -> Result<MemoryEntries, EngineError> {
        Self::read_memory_entries(
            conn,
            &format!(
                "SELECT {MEMORY_ENTRY_COLUMNS} FROM memory_entries e \
                 JOIN message_swipes s ON s.id = e.swipe_id \
                 JOIN messages m ON m.id = s.message_id AND s.swipe_index = m.active_swipe_index \
                 WHERE m.game_id = ?1 AND m.id < ?2 \
                 ORDER BY m.id, e.position"
            ),
            rusqlite::params![game.0 as i64, Self::before_bound(before)],
        )
        .map(MemoryEntries::new)
    }

    fn read_memory_entries(
        conn: &rusqlite::Connection,
        sql: &str,
        params: impl rusqlite::Params,
    ) -> Result<Vec<MemoryEntry>, EngineError> {
        let mut stmt = conn
            .prepare(sql)
            .db_context("Failed to prepare the memory entries")?;
        let rows = stmt
            .query_map(params, |row| {
                Ok((
                    row.get::<_, i64>(0)? as u64,
                    row.get::<_, i64>(1)? as u64,
                    row.get::<_, String>(2)?,
                    row.get::<_, String>(3)?,
                    row.get::<_, String>(4)?,
                    row.get::<_, String>(5)?,
                    row.get::<_, String>(6)?,
                ))
            })
            .db_context("Failed to read the memory entries")?;

        let mut entries = Vec::new();
        for row in rows {
            let (from, to, time, place, took_part, others, what_happened) =
                row.db_context("Failed to read a memory entry")?;
            entries.push(MemoryEntry {
                from,
                to,
                time,
                place,
                took_part: serde_json::from_str(&took_part)?,
                others: serde_json::from_str(&others)?,
                what_happened,
            });
        }
        Ok(entries)
    }

    /// Reads active-Swipe writer changes before `before` plus all person edits in write order.
    pub fn card_changes(
        &self,
        game: GameId,
        before: Option<u64>,
    ) -> Result<CardChanges, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::StoriesCardChanges, |backend| match backend {
                Backend::Sqlite { pool } => Self::card_changes_of(&pool.conn(), game, before),
            })
    }

    /// Mirrors `memory_entries_of_swipe` for Draft/UseDraft so a change inside a rewritten
    /// Message's own scene is not copied beside an entry that excludes that scene.
    pub fn card_changes_of_swipe(
        &self,
        game: GameId,
        at: SwipeAt,
        before: u64,
    ) -> Result<Vec<CardChange>, EngineError> {
        self.storage.with_backend_mut(
            StorageCall::StoriesSwipeCardChanges,
            |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    require_message_of_game(&conn, at.message, game)?;
                    Self::swipe_card_changes_of(&conn, at, before)
                }
            },
        )
    }

    pub(super) fn swipe_card_changes_of(
        conn: &rusqlite::Connection,
        at: SwipeAt,
        before: u64,
    ) -> Result<Vec<CardChange>, EngineError> {
        Self::read_card_changes(
            conn,
            &format!(
                "SELECT {CARD_CHANGE_COLUMNS} FROM card_changes c \
                 JOIN message_swipes s ON s.id = c.swipe_id \
                 WHERE s.message_id = ?1 AND s.swipe_index = ?2 \
                   AND c.source_message IS NOT NULL AND c.source_message < ?3 \
                   AND (NOT EXISTS (SELECT 1 FROM memory_entries e WHERE e.swipe_id = s.id) \
                        OR EXISTS (SELECT 1 FROM memory_entries e \
                                   WHERE e.swipe_id = s.id \
                                     AND e.to_message < ?3 \
                                     AND e.from_message <= c.source_message \
                                     AND c.source_message <= e.to_message)) \
                 ORDER BY c.position ASC, c.id ASC"
            ),
            rusqlite::params![at.message as i64, at.swipe as i64, before as i64],
        )
    }

    fn card_changes_of(
        conn: &rusqlite::Connection,
        game: GameId,
        before: Option<u64>,
    ) -> Result<CardChanges, EngineError> {
        Self::read_card_changes(
            conn,
            &format!(
                "SELECT {CARD_CHANGE_COLUMNS} FROM card_changes c \
                 LEFT JOIN message_swipes s ON s.id = c.swipe_id \
                 LEFT JOIN messages m ON m.id = s.message_id AND s.swipe_index = m.active_swipe_index \
                 WHERE c.game_id = ?1 \
                   AND (c.swipe_id IS NULL OR (m.id IS NOT NULL AND m.id < ?2)) \
                 ORDER BY c.id ASC"
            ),
            rusqlite::params![game.0 as i64, Self::before_bound(before)],
        )
        .map(CardChanges::new)
    }

    fn read_card_changes(
        conn: &rusqlite::Connection,
        sql: &str,
        params: impl rusqlite::Params,
    ) -> Result<Vec<CardChange>, EngineError> {
        let mut stmt = conn
            .prepare(sql)
            .db_context("Failed to prepare the card changes")?;
        let rows = stmt
            .query_map(params, |row| {
                Ok((
                    row.get::<_, String>(0)?,
                    row.get::<_, Option<String>>(1)?,
                    row.get::<_, String>(2)?,
                    row.get::<_, Option<String>>(3)?,
                    row.get::<_, Option<String>>(4)?,
                    row.get::<_, String>(5)?,
                    row.get::<_, String>(6)?,
                    row.get::<_, String>(7)?,
                    row.get::<_, Option<i64>>(8)?,
                ))
            })
            .db_context("Failed to read the card changes")?;

        let mut changes = Vec::new();
        for row in rows {
            let (
                card_kind,
                card_character_id,
                field_name,
                with_kind,
                with_character_id,
                replaces,
                text,
                origin_name,
                source_message,
            ) = row.db_context("Failed to read a card change")?;
            let target = CardTarget::from_storage(&card_kind, card_character_id)
                .map_err(EngineError::Parse)?;
            let with = match with_kind {
                Some(kind) => Some(
                    CardTarget::from_storage(&kind, with_character_id)
                        .map_err(EngineError::Parse)?,
                ),
                None => None,
            };
            let field =
                CardChangeField::from_parts(&field_name, with).map_err(EngineError::Parse)?;
            let origin = CardChangeOrigin::parse(&origin_name).map_err(EngineError::Parse)?;
            changes.push(CardChange {
                target,
                field,
                replaces,
                text,
                origin,
                source_message: source_message.map(|id| id as u64),
            });
        }
        Ok(changes)
    }

    fn entries_of(
        conn: &rusqlite::Connection,
        game: GameId,
        before: Option<u64>,
        limit: usize,
    ) -> Result<Vec<StoryRow>, EngineError> {
        let mut stmt = conn
            .prepare(&format!(
                "SELECT {ENTRY_COLUMNS} {ENTRY_FROM} WHERE m.game_id = ?1 AND m.id < ?2 \
                 ORDER BY m.id DESC LIMIT ?3"
            ))
            .db_context("Failed to prepare the story entries")?;
        let rows = stmt
            .query_map(
                rusqlite::params![game.0 as i64, Self::before_bound(before), limit as i64],
                Self::story_row,
            )
            .db_context("Failed to read the story entries")?;

        let mut entries: Vec<StoryRow> = rows
            .collect::<Result<Vec<_>, _>>()
            .db_context("Failed to read a story entry")?;
        entries.reverse();
        Ok(entries)
    }

    fn window_entries_of(
        conn: &rusqlite::Connection,
        game: GameId,
        limit: usize,
    ) -> Result<Vec<(StoryRow, SwipeState)>, EngineError> {
        let mut stmt = conn
            .prepare(&format!(
                "SELECT {ENTRY_COLUMNS}, s.state {ENTRY_FROM} WHERE m.game_id = ?1 \
                 ORDER BY m.id DESC LIMIT ?2"
            ))
            .db_context("Failed to prepare the story window")?;
        let rows = stmt
            .query_map(rusqlite::params![game.0 as i64, limit as i64], |row| {
                Ok((
                    Self::story_row(row)?,
                    row.get::<_, Option<String>>(ENTRY_COLUMN_COUNT)?,
                ))
            })
            .db_context("Failed to read the story window")?;

        let mut entries = Vec::new();
        for row in rows {
            let (entry, state_json) = row.db_context("Failed to read a story window entry")?;
            let state_json = state_json.ok_or_else(|| {
                EngineError::Internal(InternalError::new(format!(
                    "message {} has no swipe",
                    entry.id
                )))
            })?;
            entries.push((entry, serde_json::from_str(&state_json)?));
        }
        entries.reverse();
        Ok(entries)
    }

    fn before_bound(before: Option<u64>) -> i64 {
        before.map(|id| id as i64).unwrap_or(i64::MAX)
    }

    fn story_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<StoryRow> {
        Ok(StoryRow {
            id: row.get::<_, i64>(0)? as u64,
            message_type: row.get(1)?,
            kind: row.get(2)?,
            timestamp: parse_datetime(&row.get::<_, String>(3)?, "message timestamp").map_err(
                |e| {
                    rusqlite::Error::FromSqlConversionFailure(
                        3,
                        rusqlite::types::Type::Text,
                        Box::new(e),
                    )
                },
            )?,
            text: row.get(4)?,
            event_header: row.get(5)?,
            swipe_count: row.get::<_, i64>(6)? as usize,
            active_swipe_index: row.get::<_, i64>(7)? as usize,
            maker: Self::maker_of(row, 8)?,
        })
    }

    /// A Message with no Swipe has no maker either: that broken record fails here.
    fn maker_of(row: &rusqlite::Row<'_>, column: usize) -> rusqlite::Result<Maker> {
        let maker_json: String = row.get(column)?;
        serde_json::from_str(&maker_json).map_err(|e| {
            rusqlite::Error::FromSqlConversionFailure(
                column,
                rusqlite::types::Type::Text,
                Box::new(e),
            )
        })
    }

    fn message_count(conn: &rusqlite::Connection, game: GameId) -> Result<usize, EngineError> {
        let count: i64 = conn
            .query_row(
                "SELECT COUNT(*) FROM messages WHERE game_id = ?1",
                rusqlite::params![game.0 as i64],
                |row| row.get(0),
            )
            .db_context("Failed to count the story")?;
        Ok(count as usize)
    }

    fn last_message_ids(
        conn: &rusqlite::Connection,
        game: GameId,
        limit: usize,
    ) -> Result<Vec<i64>, EngineError> {
        let mut stmt = conn
            .prepare(
                "SELECT id FROM (SELECT id FROM messages WHERE game_id = ?1 ORDER BY id DESC LIMIT ?2) ORDER BY id ASC",
            )
            .db_context("Failed to prepare the story ids")?;
        let rows = stmt
            .query_map(rusqlite::params![game.0 as i64, limit as i64], |row| {
                row.get::<_, i64>(0)
            })
            .db_context("Failed to read the story ids")?;
        rows.collect::<Result<Vec<_>, _>>()
            .db_context("Failed to read a story id")
    }

    fn load_message(conn: &rusqlite::Connection, id: i64) -> Result<Message, EngineError> {
        let db_message = conn
            .query_row(
                "SELECT id, game_id, message_type, kind, timestamp, active_swipe_index FROM messages WHERE id = ?1",
                rusqlite::params![id],
                DbMessage::from_row,
            )
            .db_context("Failed to read the message")?;
        let swipes = Self::load_swipe_rows(conn, id)?;
        Message::try_from((&db_message, &swipes[..]))
    }

    fn load_swipe_rows(
        conn: &rusqlite::Connection,
        message: i64,
    ) -> Result<Vec<DbSwipe>, EngineError> {
        let mut stmt = conn
            .prepare(
                "SELECT id, message_id, swipe_index, text, event_header, impersonated, guide_text, impersonate_direction, state, maker
                 FROM message_swipes WHERE message_id = ?1 ORDER BY swipe_index ASC",
            )
            .db_context("Failed to prepare the swipe rows")?;
        let rows = stmt
            .query_map(rusqlite::params![message], DbSwipe::from_row)
            .db_context("Failed to read the swipe rows")?;
        rows.collect::<Result<Vec<_>, _>>()
            .db_context("Failed to read a swipe row")
    }

    fn load_swipe_state(
        conn: &rusqlite::Connection,
        at: SwipeAt,
    ) -> Result<Option<SwipeState>, EngineError> {
        let state_json = match conn.query_row(
            "SELECT state FROM message_swipes WHERE message_id = ?1 AND swipe_index = ?2",
            rusqlite::params![at.message as i64, at.swipe as i64],
            |row| row.get::<_, String>(0),
        ) {
            Ok(json) => json,
            Err(rusqlite::Error::QueryReturnedNoRows) => return Ok(None),
            Err(other) => {
                return Err(other).db_context("Failed to read the swipe state");
            }
        };
        Ok(Some(serde_json::from_str(&state_json)?))
    }

    fn active_swipe_index(conn: &rusqlite::Connection, message: i64) -> Result<usize, EngineError> {
        let index: i64 = conn
            .query_row(
                "SELECT active_swipe_index FROM messages WHERE id = ?1",
                rusqlite::params![message],
                |row| row.get(0),
            )
            .db_context("Failed to read the active swipe index")?;
        Ok(index as usize)
    }
}
