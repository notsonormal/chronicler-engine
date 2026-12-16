//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use super::interactive_fiction_impersonate_migration::rewrite_default_presets_and_add_interactive_fiction_impersonate;
use super::options_mode_split_migration::split_options_presets_by_mode;
use super::refresh_quantifier_default_migration::refresh_quantifier_default;
use super::refresh_system_default_presets_migration::refresh_system_default_presets;
use super::swipe_shape_and_triggers_migration::migrate_swipe_shape_and_triggers;
use crate::error::{DatabaseContext, EngineError};

pub(crate) fn parse_datetime(
    rfc3339: &str,
    field: &str,
) -> Result<chrono::DateTime<chrono::Utc>, EngineError> {
    chrono::DateTime::parse_from_rfc3339(rfc3339)
        .map_err(|e| EngineError::Parse(format!("Invalid {field}: {e}")))
        .map(|dt| dt.with_timezone(&chrono::Utc))
}

pub(crate) const BASE_VERSION: i32 = 38;

const BASE_SCHEMA: &str = include_str!("schema.sql");

pub(crate) struct MigrationStep {
    pub(crate) version: i32,
    pub(crate) apply: fn(&Connection) -> Result<(), EngineError>,
}

pub(crate) const MIGRATION_STEPS: &[MigrationStep] = &[
    MigrationStep {
        version: 39,
        apply: create_rewrite_chats,
    },
    MigrationStep {
        version: 40,
        apply: drop_llm_message_prompt_columns,
    },
    MigrationStep {
        version: 41,
        apply: rewrite_default_presets_and_add_interactive_fiction_impersonate,
    },
    MigrationStep {
        version: 42,
        apply: refresh_system_default_presets,
    },
    MigrationStep {
        version: 43,
        apply: split_options_presets_by_mode,
    },
    MigrationStep {
        version: 44,
        apply: add_llm_message_call_kind_column,
    },
    MigrationStep {
        version: 45,
        apply: refresh_quantifier_default,
    },
    MigrationStep {
        version: 46,
        apply: add_persona_world_id_column,
    },
    MigrationStep {
        version: 47,
        apply: create_deleted_seeds_table,
    },
    MigrationStep {
        version: 48,
        apply: migrate_swipe_shape_and_triggers,
    },
];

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

pub(crate) const LATEST_VERSION: i32 = BASE_VERSION + MIGRATION_STEPS.len() as i32;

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

    if version > up_to {
        return Err(EngineError::Config(format!(
            "the database schema version {version} is newer than this binary supports \
             (version {up_to}): upgrade the binary to open this database"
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

fn create_rewrite_chats(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch(
        "CREATE TABLE IF NOT EXISTS rewrite_rows (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
            request_id INTEGER REFERENCES rewrite_rows(id) ON DELETE CASCADE,
            text TEXT NOT NULL,
            shown INTEGER NOT NULL DEFAULT 0,
            used INTEGER NOT NULL DEFAULT 0
        );
        CREATE INDEX IF NOT EXISTS idx_rewrite_rows_message ON rewrite_rows(message_id);",
    )
    .db_context("Migration 39 (create_rewrite_chats) failed")?;
    Ok(())
}

fn drop_llm_message_prompt_columns(conn: &Connection) -> Result<(), EngineError> {
    for column in ["system_prompt", "user_prompt"] {
        let has_column: bool = conn
            .query_row(
                "SELECT COUNT(*) FROM pragma_table_info('llm_messages') WHERE name = ?",
                [column],
                |row| row.get::<_, i64>(0),
            )
            .db_context("Migration 40 (drop_llm_message_prompt_columns) failed")?
            > 0;
        if has_column {
            conn.execute_batch(&format!("ALTER TABLE llm_messages DROP COLUMN {column};"))
                .db_context("Migration 40 (drop_llm_message_prompt_columns) failed")?;
        }
    }
    Ok(())
}

fn add_llm_message_call_kind_column(conn: &Connection) -> Result<(), EngineError> {
    let has_column: bool = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('llm_messages') WHERE name = 'call_kind'",
            [],
            |row| row.get::<_, i64>(0),
        )
        .db_context("Migration 44 (add_llm_message_call_kind_column) failed")?
        > 0;
    if !has_column {
        conn.execute_batch("ALTER TABLE llm_messages ADD COLUMN call_kind TEXT;")
            .db_context("Migration 44 (add_llm_message_call_kind_column) failed")?;
    }
    Ok(())
}

fn add_persona_world_id_column(conn: &Connection) -> Result<(), EngineError> {
    let has_column: bool = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('personas') WHERE name = 'world_id'",
            [],
            |row| row.get::<_, i64>(0),
        )
        .db_context("Migration 46 (add_persona_world_id_column) failed")?
        > 0;
    if !has_column {
        conn.execute_batch(
            "ALTER TABLE personas ADD COLUMN world_id INTEGER REFERENCES worlds(id) ON DELETE CASCADE;",
        )
        .db_context("Migration 46 (add_persona_world_id_column) failed")?;
    }
    conn.execute_batch("CREATE INDEX IF NOT EXISTS idx_personas_world ON personas(world_id);")
        .db_context("Migration 46 (add_persona_world_id_column) failed")?;
    Ok(())
}

fn create_deleted_seeds_table(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch(
        "CREATE TABLE IF NOT EXISTS deleted_seeds (
            kind TEXT NOT NULL CHECK (kind IN ('world', 'character', 'persona')),
            world_key TEXT NOT NULL DEFAULT '',
            record_key TEXT NOT NULL,
            deleted_at TEXT NOT NULL,
            PRIMARY KEY (kind, world_key, record_key)
        );",
    )
    .db_context("Migration 47 (create_deleted_seeds_table) failed")?;
    Ok(())
}
