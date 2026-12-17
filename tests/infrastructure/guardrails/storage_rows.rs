//! The path from a stored row to a domain value has one JSON decoder, and test
//! support writes records only through the storage API.

use crate::Violation;

pub const STORAGE_SCOPE: &str = "adapters/driven/storage/";

/// A stored JSON column is read as `Json<T>` in the row read (`utils/json_column.rs`). A
/// parse of a column in another place is a second path from a row to a value, with its own
/// error text. A migration reads the older shapes of a column and a seed reads a file, so
/// neither is a row read.
pub fn check_stored_json_is_read_by_json_column(path: &str, content: &str) -> Vec<Violation> {
    if path.ends_with("_migration.rs") {
        return Vec::new();
    }
    let mut violations = Vec::new();
    for (index, line) in content.lines().enumerate() {
        let trimmed = line.trim_start();
        if trimmed.starts_with("//") {
            continue;
        }
        if trimmed.contains("serde_json::from_") {
            violations.push(Violation::new(
                path,
                index + 1,
                "the storage adapter parses JSON by hand. Read the column as `Json<T>` in the row read, so a stored value has one decoder.",
            ));
        }
    }
    violations
}

const STORAGE_BYPASS_NEEDLES: &[&str] = &[
    "DbPool",
    ".conn()",
    ".with_conn(",
    "::with_conn(",
    ".with_conn_and_writes(",
    "::with_conn_and_writes(",
    "write_game_row",
];

const RAW_SQL_WRITE_WORDS: &[&str] = &["insert into", "update ", "delete from"];

/// Requires test support to write records through `Storage` methods and `Tx`. A raw SQL
/// write, `DbPool`, a direct `.conn()` call, or a storage-internal connection helper
/// bypasses the write guard and can create a row that production code cannot reach. A read
/// through `Storage::with_connection` is allowed, but a write statement inside its closure
/// is not.
pub fn check_test_support_writes_through_storage(path: &str, content: &str) -> Vec<Violation> {
    let mut violations = Vec::new();
    for (index, line) in content.lines().enumerate() {
        let trimmed = line.trim_start();
        if trimmed.starts_with("//") {
            continue;
        }
        let lowered = trimmed.to_lowercase();
        let sql_write = RAW_SQL_WRITE_WORDS
            .iter()
            .find(|needle| lowered.contains(**needle))
            .copied();
        let bypass = STORAGE_BYPASS_NEEDLES
            .iter()
            .find(|needle| trimmed.contains(**needle))
            .copied();
        if let Some(found) = sql_write.or(bypass) {
            violations.push(Violation::new(
                path,
                index + 1,
                format!(
                    "test support bypasses the storage write path with `{found}`. Create rows \
                     through a `Storage` method and `Tx`, so the write guard and transaction \
                     run."
                ),
            ));
        }
    }
    violations
}
