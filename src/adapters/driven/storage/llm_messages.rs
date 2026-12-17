//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::{DatabaseContext, EngineError};
use crate::adapters::driven::storage::{Backend, Storage, StorageCall};
use crate::adapters::driven::storage::models::llm_message::DbLlmMessage;
use crate::domain::model::agent::Role;
use crate::domain::model::llm_message::{LlmMessage, LlmMessagesFilter};

/// About four 100-Cycle Autoplay runs fit.
pub const LLM_MESSAGE_RETENTION_LIMIT: usize = 1_000;

const LLM_MESSAGE_COLUMNS: &str = "id, agent_name, backend_name, model_name, raw_request_json, \
     raw_response_json, parsed_response, error_message, created_at, game_id, call_kind, \
     unprompted_entries";

impl Storage {
    pub fn save_llm_message(&self, message: &LlmMessage) -> Result<(), EngineError> {
        self.with_backend_mut(StorageCall::SaveLlmMessage, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let db_msg = DbLlmMessage::from(message);
                // A call can end after a delete or a reset removed its Game. The row
                // then keeps no Game instead of failing the foreign key.
                conn.execute(
                    "INSERT INTO llm_messages
                     (agent_name, backend_name, model_name, raw_request_json, raw_response_json,
                      parsed_response, error_message, created_at, game_id, call_kind,
                      unprompted_entries)
                     VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8,
                             (SELECT id FROM games WHERE id = ?9), ?10, ?11)",
                    rusqlite::params![
                        db_msg.agent_name,
                        db_msg.backend_name,
                        db_msg.model_name,
                        db_msg.raw_request_json,
                        db_msg.raw_response_json,
                        db_msg.parsed_response,
                        db_msg.error_message,
                        db_msg.created_at,
                        db_msg.game_id,
                        db_msg.call_kind,
                        db_msg.unprompted_entries,
                    ],
                )
                .db_context("Failed to save LLM message")?;

                conn.execute(
                    "DELETE FROM llm_messages
                     WHERE id NOT IN (
                         SELECT id FROM llm_messages ORDER BY created_at DESC, id DESC LIMIT ?1
                     )
                     AND id NOT IN (
                         SELECT MAX(id) FROM llm_messages GROUP BY agent_name
                     )",
                    [LLM_MESSAGE_RETENTION_LIMIT as i64],
                )
                .db_context("Failed to prune LLM messages")?;

                Ok(())
            }
        })
    }

    pub fn get_llm_message(&self, id: i64) -> Result<Option<LlmMessage>, EngineError> {
        self.with_backend_mut(StorageCall::GetLlmMessage, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let mut stmt = conn
                    .prepare(&format!(
                        "SELECT {LLM_MESSAGE_COLUMNS} FROM llm_messages WHERE id = ?1"
                    ))
                    .db_context("Failed to prepare the LLM message query")?;
                Self::read_one_llm_message(&mut stmt, [id])
            }
        })
    }

    pub fn newest_llm_message_of_role(
        &self,
        role: Role,
    ) -> Result<Option<LlmMessage>, EngineError> {
        self.with_backend_mut(
            StorageCall::NewestLlmMessageOfRole,
            |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    let mut stmt = conn
                        .prepare(&format!(
                            "SELECT {LLM_MESSAGE_COLUMNS} FROM llm_messages
                         WHERE agent_name = ?1
                         ORDER BY created_at DESC, id DESC
                         LIMIT 1"
                        ))
                        .db_context("Failed to prepare the newest LLM message query")?;
                    Self::read_one_llm_message(&mut stmt, [role.agent_name()])
                }
            },
        )
    }

    pub fn list_latest_llm_messages(
        &self,
        filter: LlmMessagesFilter,
        limit: usize,
    ) -> Result<Vec<LlmMessage>, EngineError> {
        self.with_backend_mut(
            StorageCall::ListLatestLlmMessages,
            |backend| match backend {
                Backend::Sqlite { pool } => {
                    let conn = pool.conn();
                    let mut messages = match filter {
                        LlmMessagesFilter::All => {
                            let mut stmt = conn
                                .prepare(&format!(
                                    "SELECT {LLM_MESSAGE_COLUMNS} FROM llm_messages
                                     ORDER BY created_at DESC, id DESC
                                     LIMIT ?1"
                                ))
                                .db_context("Failed to prepare the LLM messages query")?;
                            Self::read_llm_messages(&mut stmt, [limit as i64])?
                        }
                        LlmMessagesFilter::Game(game_id) => {
                            let mut stmt = conn
                                .prepare(&format!(
                                    "SELECT {LLM_MESSAGE_COLUMNS} FROM llm_messages
                                     WHERE game_id = ?1
                                     ORDER BY created_at DESC, id DESC
                                     LIMIT ?2"
                                ))
                                .db_context("Failed to prepare the LLM messages query")?;
                            Self::read_llm_messages(
                                &mut stmt,
                                rusqlite::params![game_id.0 as i64, limit as i64],
                            )?
                        }
                    };
                    messages.reverse();
                    Ok(messages)
                }
            },
        )
    }

    fn read_one_llm_message(
        stmt: &mut rusqlite::Statement<'_>,
        params: impl rusqlite::Params,
    ) -> Result<Option<LlmMessage>, EngineError> {
        Ok(Self::read_llm_messages(stmt, params)?.into_iter().next())
    }

    fn read_llm_messages(
        stmt: &mut rusqlite::Statement<'_>,
        params: impl rusqlite::Params,
    ) -> Result<Vec<LlmMessage>, EngineError> {
        let rows = stmt
            .query_map(params, DbLlmMessage::from_row)
            .db_context("Failed to query LLM messages")?;
        let mut messages = Vec::new();
        for row in rows {
            let db_msg = row.db_context("Failed to read LLM message row")?;
            messages.push(LlmMessage::try_from(&db_msg)?);
        }
        Ok(messages)
    }
}
