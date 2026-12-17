//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::types::{FromSql, FromSqlError, FromSqlResult, ValueRef};
use serde::de::DeserializeOwned;

/// A TEXT column that holds one JSON value, decoded in the row read. This is the one place
/// of the storage adapter that parses a stored JSON column (a guardrail keeps it so); a
/// migration reads its own older shapes.
pub struct Json<T>(pub T);

impl<T: DeserializeOwned> FromSql for Json<T> {
    fn column_result(value: ValueRef<'_>) -> FromSqlResult<Self> {
        serde_json::from_str(value.as_str()?)
            .map(Json)
            .map_err(|error| FromSqlError::Other(Box::new(error)))
    }
}
