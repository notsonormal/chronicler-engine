//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use super::built_in_default_seeds::{QUANTIFIER_SEED, SeedRefreshLabels, update_built_in_default_seeds};
use crate::error::EngineError;

const MIGRATION_44_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: "Migration 44 (refresh_quantifier_default)",
    update_context: "Migration 44 (refresh_quantifier_default) updates the Quantifier default",
};

/// Updates only the built-in Quantifier default; a preset the player edited or saved on their own is left as it is.
pub(crate) fn refresh_quantifier_default(conn: &Connection) -> Result<(), EngineError> {
    update_built_in_default_seeds(conn, &[QUANTIFIER_SEED], MIGRATION_44_REFRESH)
}
