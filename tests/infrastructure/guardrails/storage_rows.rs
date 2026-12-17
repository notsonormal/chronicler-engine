//! The path from a stored row to a domain value has one JSON decoder.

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
