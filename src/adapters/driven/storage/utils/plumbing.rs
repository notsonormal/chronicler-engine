//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use crate::error::{DatabaseContext, EngineError};

pub(crate) fn parse_datetime(
    rfc3339: &str,
    field: &str,
) -> Result<chrono::DateTime<chrono::Utc>, EngineError> {
    chrono::DateTime::parse_from_rfc3339(rfc3339)
        .map_err(|e| EngineError::Parse(format!("Invalid {field}: {e}")))
        .map(|dt| dt.with_timezone(&chrono::Utc))
}

/// The version that `schema.sql` creates. Saved Games may be discarded on an update, so a
/// squash folds the steps into `schema.sql` and raises this version to the last step.
const BASE_VERSION: i32 = 38;

const BASE_SCHEMA: &str = include_str!("schema.sql");

pub(crate) struct MigrationStep {
    pub(crate) version: i32,
    pub(crate) apply: fn(&Connection) -> Result<(), EngineError>,
}

pub(crate) const MIGRATION_STEPS: &[MigrationStep] = &[];

const _: () = {
    let mut index = 0;
    while index < MIGRATION_STEPS.len() {
        assert!(
            MIGRATION_STEPS[index].version == BASE_VERSION + 1 + index as i32,
            "each step must follow the version before it, starting after BASE_VERSION"
        );
        index += 1;
    }
};

const LATEST_VERSION: i32 = BASE_VERSION + MIGRATION_STEPS.len() as i32;

pub(crate) fn run_migrations(conn: &Connection) -> Result<(), EngineError> {
    migrate_up_to(conn, MIGRATION_STEPS, LATEST_VERSION)
}

pub(crate) fn migrate_up_to(
    conn: &Connection,
    steps: &[MigrationStep],
    up_to: i32,
) -> Result<(), EngineError> {
    let version: i32 = conn
        .query_row("PRAGMA user_version", [], |row| row.get(0))
        .unwrap_or(0);

    if 0 < version && version < BASE_VERSION {
        return Err(EngineError::Config(format!(
            "the database schema version {version} is older than the base version \
             {BASE_VERSION} and cannot be migrated: delete the database file to start a new one"
        )));
    }

    // Batched to avoid one fsync per statement under default `synchronous=FULL`;
    // the single commit is still fsynced, so durability is unchanged.
    let tx = conn
        .unchecked_transaction()
        .db_context("Failed to begin migration")?;

    if version == 0 {
        tx.execute_batch(BASE_SCHEMA)
            .db_context("Failed to create the base schema")?;
        tx.pragma_update(None, "user_version", BASE_VERSION)
            .db_context("Failed to set user_version")?;
    }

    for due_step in steps
        .iter()
        .filter(|due_step| version < due_step.version && due_step.version <= up_to)
    {
        (due_step.apply)(&tx)?;
        tx.pragma_update(None, "user_version", due_step.version)
            .db_context("Failed to set user_version")?;
    }

    tx.commit().db_context("Failed to commit migrations")?;

    Ok(())
}
