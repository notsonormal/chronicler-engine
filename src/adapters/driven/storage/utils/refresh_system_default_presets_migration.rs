//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use super::built_in_default_seeds::{
    SYSTEM_DEFAULT_SEEDS, SeedRefreshLabels, update_built_in_default_seeds,
};
use crate::error::EngineError;

const MIGRATION_42_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: "Migration 42 (refresh_system_default_presets)",
    update_context: "Migration 42 (refresh_system_default_presets) updates a default",
};

pub(crate) fn refresh_system_default_presets(conn: &Connection) -> Result<(), EngineError> {
    update_built_in_default_seeds(conn, SYSTEM_DEFAULT_SEEDS, MIGRATION_42_REFRESH)
}
