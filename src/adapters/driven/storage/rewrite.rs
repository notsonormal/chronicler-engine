//! [DOC: docs/diataxis/reference/storage.md]

use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::domain::model::game::GameId;
use crate::domain::model::rewrite::{ChatRequest, Draft, RewriteChat};
use crate::error::{DatabaseContext, EngineError};
use rusqlite::OptionalExtension;

pub struct RewriteReads<'a> {
    storage: &'a Storage,
}

impl Storage {
    pub fn rewrite(&self) -> RewriteReads<'_> {
        RewriteReads { storage: self }
    }
}

/// A Message with its chat, as the Rewrite panel shows it.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MessageChat {
    /// The text of the active Swipe of the Message.
    pub current_text: String,
    pub is_last: bool,
    pub chat: RewriteChat,
}

struct RewriteRow {
    id: u64,
    request: Option<u64>,
    text: String,
    shown: bool,
    used: bool,
}

impl RewriteReads<'_> {
    /// The chat of `message`, which is empty when the Message has none. `None` when the
    /// story of `game` does not hold the Message: it is gone, with its chat.
    pub fn chat(&self, game: GameId, message: u64) -> Result<Option<RewriteChat>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::RewriteChat, |backend| match backend {
                Backend::Sqlite { pool } => Self::chat_of(&pool.conn(), game, message),
            })
    }

    /// The Message with its chat. `None` when the story of `game` does not hold the
    /// Message. One connection holds every read, so no write lands between them.
    pub fn message_chat(
        &self,
        game: GameId,
        message: u64,
    ) -> Result<Option<MessageChat>, EngineError> {
        self.storage
            .with_backend_mut(StorageCall::RewriteMessageChat, |backend| match backend {
                Backend::Sqlite { pool } => Self::message_chat_of(&pool.conn(), game, message),
            })
    }

    fn message_chat_of(
        conn: &rusqlite::Connection,
        game: GameId,
        message: u64,
    ) -> Result<Option<MessageChat>, EngineError> {
        let found = conn
            .query_row(
                "SELECT s.text, m.id = (SELECT MAX(id) FROM messages WHERE game_id = ?2) \
                 FROM messages m JOIN message_swipes s \
                 ON s.message_id = m.id AND s.swipe_index = m.active_swipe_index \
                 WHERE m.id = ?1 AND m.game_id = ?2",
                rusqlite::params![message as i64, game.0 as i64],
                |row| Ok((row.get::<_, String>(0)?, row.get::<_, bool>(1)?)),
            )
            .optional()
            .db_context("Failed to read the message of the chat")?;
        let Some((current_text, is_last)) = found else {
            return Ok(None);
        };
        let chat = Self::rows_of(conn, message)?;
        Ok(Some(MessageChat {
            current_text,
            is_last,
            chat,
        }))
    }

    fn chat_of(
        conn: &rusqlite::Connection,
        game: GameId,
        message: u64,
    ) -> Result<Option<RewriteChat>, EngineError> {
        let held: i64 = conn
            .query_row(
                "SELECT COUNT(*) FROM messages WHERE id = ?1 AND game_id = ?2",
                rusqlite::params![message as i64, game.0 as i64],
                |row| row.get(0),
            )
            .db_context("Failed to find the message of the chat")?;
        if held == 0 {
            return Ok(None);
        }
        Ok(Some(Self::rows_of(conn, message)?))
    }

    fn rows_of(conn: &rusqlite::Connection, message: u64) -> Result<RewriteChat, EngineError> {
        let mut stmt = conn
            .prepare(
                "SELECT id, request_id, text, shown, used FROM rewrite_rows \
                 WHERE message_id = ?1 ORDER BY id",
            )
            .db_context("Failed to prepare the chat")?;
        let rows = stmt
            .query_map(rusqlite::params![message as i64], |row| {
                Ok(RewriteRow {
                    id: row.get::<_, i64>(0)? as u64,
                    request: row.get::<_, Option<i64>>(1)?.map(|id| id as u64),
                    text: row.get(2)?,
                    shown: row.get::<_, i64>(3)? != 0,
                    used: row.get::<_, i64>(4)? != 0,
                })
            })
            .db_context("Failed to read the chat")?
            .collect::<Result<Vec<_>, _>>()
            .db_context("Failed to read a rewrite row")?;
        Ok(Self::chat_from(rows))
    }

    /// Ids only grow, so a Draft comes after its request in id order.
    fn chat_from(rows: Vec<RewriteRow>) -> RewriteChat {
        let mut chat = RewriteChat::default();
        for row in rows {
            match row.request {
                None => chat.requests.push(ChatRequest {
                    id: row.id,
                    text: row.text,
                    drafts: Vec::new(),
                    shown: None,
                }),
                Some(request) => {
                    let Some(owner) = chat.requests.iter_mut().find(|r| r.id == request) else {
                        continue;
                    };
                    if row.shown {
                        owner.shown = Some(owner.drafts.len());
                    }
                    owner.drafts.push(Draft {
                        id: row.id,
                        text: row.text,
                        used: row.used,
                    });
                }
            }
        }
        chat
    }
}
