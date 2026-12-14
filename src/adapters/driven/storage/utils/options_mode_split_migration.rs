//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::{Connection, OptionalExtension};

use super::built_in_default_seeds::{
    IF_OPTIONS_SEED, OPTIONS_NOVEL_SEED, SeedRefreshLabels,
    insert_built_in_default_when_defaults_exist, update_built_in_default_seeds,
};
use crate::error::{DatabaseContext, EngineError};

// The ids as they stood when this migration shipped. A migration records a step already taken,
// so it names its ids itself instead of following a later edit of the defaults module (seed texts
// still follow data/prompt_presets/; see built_in_default_seeds).
const NOVEL_OPTIONS_DEFAULT_ID: &str = "options_default";
const IF_OPTIONS_DEFAULT_ID: &str = "options_if_default";
const NOVEL_MODE: &str = "novel";
const INTERACTIVE_FICTION_MODE: &str = "interactive_fiction";

const MIGRATION_43_LABEL: &str = "Migration 43 (split_options_presets_by_mode)";
const MIGRATION_43_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: MIGRATION_43_LABEL,
    update_context: "Migration 43 (split_options_presets_by_mode) updates the Options default",
};

/// Options presets become per-Mode: the settings-level Options default moves into the bundle
/// of each Mode, and Interactive Fiction gets a default preset of its own.
pub(crate) fn split_options_presets_by_mode(conn: &Connection) -> Result<(), EngineError> {
    update_built_in_default_seeds(conn, &[OPTIONS_NOVEL_SEED], MIGRATION_43_REFRESH)?;
    insert_built_in_default_when_defaults_exist(
        conn,
        IF_OPTIONS_SEED,
        IF_OPTIONS_DEFAULT_ID,
        MIGRATION_43_LABEL,
    )?;
    move_the_options_default_into_the_bundles(conn)?;
    move_interactive_fiction_games_to_the_if_options_default(conn)?;
    drop_the_settings_level_options_default(conn)?;
    Ok(())
}

fn move_the_options_default_into_the_bundles(conn: &Connection) -> Result<(), EngineError> {
    let stored: Option<(String, String)> = conn
        .query_row(
            "SELECT mode_preset_registry, active_options_prompt_preset_id
             FROM settings WHERE id = 1",
            [],
            |row| Ok((row.get(0)?, row.get(1)?)),
        )
        .optional()
        .db_context("Migration 43 (split_options_presets_by_mode) reads the settings")?;
    let Some((stored_registry, old_options_default)) = stored else {
        return Ok(());
    };

    let mut registry: serde_json::Value = serde_json::from_str(&stored_registry).map_err(|e| {
        EngineError::Parse(format!(
            "{MIGRATION_43_LABEL} reads the mode_preset_registry: {e}"
        ))
    })?;
    let Some(bundles) = registry.as_array_mut() else {
        return Ok(());
    };

    let interactive_fiction_choice = if old_options_default == NOVEL_OPTIONS_DEFAULT_ID {
        IF_OPTIONS_DEFAULT_ID
    } else {
        old_options_default.as_str()
    };
    for bundle in bundles {
        let Some(bundle) = bundle.as_object_mut() else {
            continue;
        };
        let choice = match bundle.get("mode").and_then(|mode| mode.as_str()) {
            Some(INTERACTIVE_FICTION_MODE) => interactive_fiction_choice,
            None | Some(NOVEL_MODE) => old_options_default.as_str(),
            Some(_) => continue,
        };
        bundle.insert(
            "options_prompt_preset_id".to_string(),
            serde_json::Value::String(choice.to_string()),
        );
    }

    conn.execute(
        "UPDATE settings SET mode_preset_registry = ?1 WHERE id = 1",
        rusqlite::params![registry.to_string()],
    )
    .db_context("Migration 43 (split_options_presets_by_mode) writes the settings")?;
    Ok(())
}

fn move_interactive_fiction_games_to_the_if_options_default(
    conn: &Connection,
) -> Result<(), EngineError> {
    conn.execute(
        "UPDATE games SET active_options_prompt_preset_id = ?1
         WHERE narrator_mode = ?2 AND active_options_prompt_preset_id = ?3",
        rusqlite::params![
            IF_OPTIONS_DEFAULT_ID,
            INTERACTIVE_FICTION_MODE,
            NOVEL_OPTIONS_DEFAULT_ID,
        ],
    )
    .db_context("Migration 43 (split_options_presets_by_mode) moves the IF Games")?;
    Ok(())
}

fn drop_the_settings_level_options_default(conn: &Connection) -> Result<(), EngineError> {
    let has_column: bool = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('settings')
             WHERE name = 'active_options_prompt_preset_id'",
            [],
            |row| row.get::<_, i64>(0),
        )
        .db_context("Migration 43 (split_options_presets_by_mode) reads the settings columns")?
        > 0;
    if has_column {
        conn.execute_batch("ALTER TABLE settings DROP COLUMN active_options_prompt_preset_id;")
            .db_context("Migration 43 (split_options_presets_by_mode) drops the column")?;
    }
    Ok(())
}
