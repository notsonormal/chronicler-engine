//! [DOC: docs/diataxis/reference/storage.md]

use chrono::{DateTime, Utc};
use crate::error::{EngineError, InternalError};
use crate::domain::model::message::{Message, Swipe};
use crate::adapters::driven::storage::models::message::DbMessage;
use crate::adapters::driven::storage::models::swipe::DbSwipe;

impl From<DbSwipe> for Swipe {
    fn from(db_swipe: DbSwipe) -> Self {
        Swipe {
            text: db_swipe.text,
            event_header: db_swipe.event_header,
            impersonated: db_swipe.impersonated != 0,
            guide_text: db_swipe.guide_text,
            impersonate_direction: db_swipe.impersonate_direction,
            state: db_swipe.state.0,
            maker: db_swipe.maker.0,
        }
    }
}

impl TryFrom<(DbMessage, Vec<DbSwipe>)> for Message {
    type Error = EngineError;

    fn try_from((db, swipes): (DbMessage, Vec<DbSwipe>)) -> Result<Self, Self::Error> {
        let timestamp = DateTime::parse_from_rfc3339(&db.timestamp)
            .map_err(|e| EngineError::Parse(format!("Failed to parse message timestamp: {e}")))?
            .with_timezone(&Utc);

        let mut message = Message::from_db(
            db.id as u64,
            db.message_type.0,
            db.kind.0,
            timestamp,
            db.active_swipe_index as usize,
        );

        if swipes.is_empty() {
            return Err(EngineError::Internal(InternalError::new(format!(
                "message {} has no swipe",
                db.id
            ))));
        }
        for db_swipe in swipes {
            message.swipes.push(Swipe::from(db_swipe));
        }
        message.ensure_valid_swipe_index();

        Ok(message)
    }
}
