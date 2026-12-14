//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use super::built_in_default_seeds::{QUANTIFIER_SEED, SeedRefreshLabels, update_built_in_default_seeds};
use crate::error::EngineError;

const MIGRATION_44_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: "Migration 44 (refresh_quantifier_default)",
    update_context: "Migration 44 (refresh_quantifier_default) updates the Quantifier default",
};

/// The built-in Quantifier default learns to name a place that is not on the map and to
/// describe it. A Quantifier preset the player edited or saved on their own is not a built-in
/// default and stays as it is.
pub(crate) fn refresh_quantifier_default(conn: &Connection) -> Result<(), EngineError> {
    update_built_in_default_seeds(conn, &[QUANTIFIER_SEED], MIGRATION_44_REFRESH)
}
