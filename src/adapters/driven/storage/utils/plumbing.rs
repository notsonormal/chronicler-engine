//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use super::built_in_default_seeds::{
    OBJECTIVE_CHECK_SEED, SYSTEM_DEFAULT_SEEDS, SeedRefreshLabels,
    insert_built_in_default_when_defaults_exist, update_built_in_default_seeds,
};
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
        apply: add_prompt_preset_response_length,
    },
    MigrationStep {
        version: 47,
        apply: add_persona_world_id_column,
    },
    MigrationStep {
        version: 48,
        apply: create_deleted_seeds_table,
    },
    MigrationStep {
        version: 49,
        apply: migrate_swipe_shape_and_triggers,
    },
    MigrationStep {
        version: 50,
        apply: migrate_minimal_card_fields,
    },
    MigrationStep {
        version: 51,
        apply: refresh_system_default_perspective,
    },
    MigrationStep {
        version: 52,
        apply: add_lorebook_and_unprompted_entries_columns,
    },
    MigrationStep {
        version: 53,
        apply: create_card_changes_table,
    },
    MigrationStep {
        version: 54,
        apply: create_images_table,
    },
    MigrationStep {
        version: 55,
        apply: add_world_objectives_column,
    },
    MigrationStep {
        version: 56,
        apply: add_world_story_frame_and_writing_style_columns,
    },
    MigrationStep {
        version: 57,
        apply: add_objective_check_preset_and_connection_columns,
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

pub(super) fn has_column(
    conn: &Connection,
    table: &str,
    column: &str,
    context: &'static str,
) -> Result<bool, EngineError> {
    Ok(conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?",
            [table, column],
            |row| row.get::<_, i64>(0),
        )
        .db_context(context)?
        > 0)
}

fn drop_llm_message_prompt_columns(conn: &Connection) -> Result<(), EngineError> {
    for column in ["system_prompt", "user_prompt"] {
        if has_column(
            conn,
            "llm_messages",
            column,
            "Migration 40 (drop_llm_message_prompt_columns) failed",
        )? {
            conn.execute_batch(&format!("ALTER TABLE llm_messages DROP COLUMN {column};"))
                .db_context("Migration 40 (drop_llm_message_prompt_columns) failed")?;
        }
    }
    Ok(())
}

fn add_llm_message_call_kind_column(conn: &Connection) -> Result<(), EngineError> {
    if !has_column(
        conn,
        "llm_messages",
        "call_kind",
        "Migration 44 (add_llm_message_call_kind_column) failed",
    )? {
        conn.execute_batch("ALTER TABLE llm_messages ADD COLUMN call_kind TEXT;")
            .db_context("Migration 44 (add_llm_message_call_kind_column) failed")?;
    }
    Ok(())
}

const MIGRATION_46_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: "Migration 46 (add_prompt_preset_response_length)",
    update_context: "Migration 46 (add_prompt_preset_response_length) updates a System default",
};

fn add_prompt_preset_response_length(conn: &Connection) -> Result<(), EngineError> {
    if !has_column(
        conn,
        "prompt_presets",
        "response_length",
        "Migration 46 (add_prompt_preset_response_length) failed",
    )? {
        conn.execute_batch("ALTER TABLE prompt_presets ADD COLUMN response_length TEXT;")
            .db_context("Migration 46 (add_prompt_preset_response_length) failed")?;
    }
    update_built_in_default_seeds(conn, SYSTEM_DEFAULT_SEEDS, MIGRATION_46_REFRESH)
}

fn add_persona_world_id_column(conn: &Connection) -> Result<(), EngineError> {
    if !has_column(
        conn,
        "personas",
        "world_id",
        "Migration 47 (add_persona_world_id_column) failed",
    )? {
        conn.execute_batch(
            "ALTER TABLE personas ADD COLUMN world_id INTEGER REFERENCES worlds(id) ON DELETE CASCADE;",
        )
        .db_context("Migration 47 (add_persona_world_id_column) failed")?;
    }
    conn.execute_batch("CREATE INDEX IF NOT EXISTS idx_personas_world ON personas(world_id);")
        .db_context("Migration 47 (add_persona_world_id_column) failed")?;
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
    .db_context("Migration 48 (create_deleted_seeds_table) failed")?;
    Ok(())
}

fn migrate_minimal_card_fields(conn: &Connection) -> Result<(), EngineError> {
    const CTX: &str = "Migration 50 (migrate_minimal_card_fields) failed";
    for table in ["characters", "personas"] {
        if has_column(conn, table, "summary", CTX)? {
            conn.execute_batch(&format!("ALTER TABLE {table} DROP COLUMN summary;"))
                .db_context(CTX)?;
        }
        if !has_column(conn, table, "secrets", CTX)? {
            conn.execute_batch(&format!(
                "ALTER TABLE {table} ADD COLUMN secrets TEXT NOT NULL DEFAULT '';"
            ))
            .db_context(CTX)?;
        }
    }
    Ok(())
}

const MIGRATION_51_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: "Migration 51 (refresh_system_default_perspective)",
    update_context: "Migration 51 (refresh_system_default_perspective) updates a System default",
};

fn refresh_system_default_perspective(conn: &Connection) -> Result<(), EngineError> {
    update_built_in_default_seeds(conn, SYSTEM_DEFAULT_SEEDS, MIGRATION_51_REFRESH)
}

fn add_lorebook_and_unprompted_entries_columns(conn: &Connection) -> Result<(), EngineError> {
    const CTX: &str = "Migration 52 (add_lorebook_and_unprompted_entries_columns) failed";
    if !has_column(conn, "worlds", "lorebook", CTX)? {
        conn.execute_batch("ALTER TABLE worlds ADD COLUMN lorebook TEXT NOT NULL DEFAULT '{}';")
            .db_context(CTX)?;
    }
    if !has_column(conn, "llm_messages", "unprompted_entries", CTX)? {
        conn.execute_batch(
            "ALTER TABLE llm_messages ADD COLUMN unprompted_entries TEXT NOT NULL DEFAULT '[]';",
        )
        .db_context(CTX)?;
    }
    Ok(())
}

fn add_world_objectives_column(conn: &Connection) -> Result<(), EngineError> {
    const CTX: &str = "Migration 55 (add_world_objectives_column) failed";
    if !has_column(conn, "worlds", "objectives", CTX)? {
        conn.execute_batch("ALTER TABLE worlds ADD COLUMN objectives TEXT NOT NULL DEFAULT '[]';")
            .db_context(CTX)?;
    }
    Ok(())
}

fn add_world_story_frame_and_writing_style_columns(conn: &Connection) -> Result<(), EngineError> {
    const CTX: &str = "Migration 56 (add_world_story_frame_and_writing_style_columns) failed";
    for column in ["story_frame", "writing_style"] {
        if !has_column(conn, "worlds", column, CTX)? {
            conn.execute_batch(&format!(
                "ALTER TABLE worlds ADD COLUMN {column} TEXT NOT NULL DEFAULT '';"
            ))
            .db_context(CTX)?;
        }
    }
    Ok(())
}

fn add_objective_check_preset_and_connection_columns(conn: &Connection) -> Result<(), EngineError> {
    const CTX: &str = "Migration 57 (add_objective_check_preset_and_connection_columns) failed";
    if !has_column(
        conn,
        "games",
        "active_objective_check_prompt_preset_id",
        CTX,
    )? {
        conn.execute_batch(
            "ALTER TABLE games ADD COLUMN active_objective_check_prompt_preset_id TEXT NOT NULL DEFAULT 'objective_check_default';",
        )
        .db_context(CTX)?;
    }
    if !has_column(conn, "settings", "objective_check_connection_id", CTX)? {
        conn.execute_batch("ALTER TABLE settings ADD COLUMN objective_check_connection_id TEXT;")
            .db_context(CTX)?;
    }
    ensure_objective_check_agent_config(conn, CTX)?;
    insert_built_in_default_when_defaults_exist(
        conn,
        OBJECTIVE_CHECK_SEED,
        crate::domain::model::utils::settings_defaults::DEFAULT_OBJECTIVE_CHECK_PROMPT_PRESET_ID,
        CTX,
    )
}

fn ensure_objective_check_agent_config(
    conn: &Connection,
    ctx: &'static str,
) -> Result<(), EngineError> {
    use super::json_column::Json;
    use crate::domain::model::agent::AgentConfig;

    let Json(mut configs) =
        match conn.query_row("SELECT agents FROM settings WHERE id = 1", [], |row| {
            row.get::<_, Json<Vec<AgentConfig>>>(0)
        }) {
            Ok(configs) => configs,
            Err(rusqlite::Error::QueryReturnedNoRows) => return Ok(()),
            Err(e) => return Err(e).db_context(ctx),
        };
    if configs.is_empty()
        || configs
            .iter()
            .any(|config| config.agent_type == "objective_check")
    {
        return Ok(());
    }
    configs.push(AgentConfig {
        name: "objective_check".to_string(),
        agent_type: "objective_check".to_string(),
        enabled: true,
    });
    let updated = serde_json::to_string(&configs)
        .map_err(|e| EngineError::Parse(format!("{ctx}: failed to serialize agents: {e}")))?;
    conn.execute("UPDATE settings SET agents = ?1 WHERE id = 1", [updated])
        .db_context(ctx)?;
    Ok(())
}

fn create_card_changes_table(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch(
        "CREATE TABLE IF NOT EXISTS card_changes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            game_id INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
            swipe_id INTEGER REFERENCES message_swipes(id) ON DELETE CASCADE,
            position INTEGER NOT NULL,
            origin TEXT NOT NULL CHECK (origin IN ('writer', 'person')),
            source_message INTEGER,
            card_kind TEXT NOT NULL CHECK (card_kind IN ('character', 'persona')),
            card_character_id TEXT,
            field TEXT NOT NULL CHECK (field IN ('role', 'scenario', 'secrets', 'relationship')),
            with_kind TEXT CHECK (with_kind IN ('character', 'persona')),
            with_character_id TEXT,
            replaces_text TEXT NOT NULL,
            new_text TEXT NOT NULL
        );
        CREATE INDEX IF NOT EXISTS idx_card_changes_game ON card_changes(game_id, id);
        CREATE INDEX IF NOT EXISTS idx_card_changes_swipe ON card_changes(swipe_id, position);",
    )
    .db_context("Migration 53 (create_card_changes_table) failed")?;
    Ok(())
}

fn create_images_table(conn: &Connection) -> Result<(), EngineError> {
    conn.execute_batch(
        "CREATE TABLE IF NOT EXISTS images (
            hash TEXT PRIMARY KEY,
            content_type TEXT NOT NULL,
            bytes BLOB NOT NULL,
            created_at TEXT NOT NULL
        );",
    )
    .db_context("Migration 54 (create_images_table) failed")?;
    Ok(())
}
