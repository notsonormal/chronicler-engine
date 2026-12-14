//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::{Connection, OptionalExtension};

use super::built_in_default_seeds::{
    IF_IMPERSONATE_SEED, IMPERSONATE_NOVEL_SEED, SYSTEM_DEFAULT_SEEDS, SeedRefreshLabels,
    insert_built_in_default_when_defaults_exist, update_built_in_default_seeds,
};
use crate::error::{DatabaseContext, EngineError};

// The ids as they stood when this migration shipped. A migration records a step already taken,
// so it names its ids itself instead of following a later edit of the defaults module (seed texts
// still follow data/prompt_presets/; see built_in_default_seeds).
const NOVEL_IMPERSONATE_DEFAULT_ID: &str = "impersonate_default";
const IF_IMPERSONATE_DEFAULT_ID: &str = "impersonate_if_default";
const INTERACTIVE_FICTION_MODE: &str = "interactive_fiction";

const MIGRATION_41_LABEL: &str =
    "Migration 41 (rewrite_default_presets_and_add_interactive_fiction_impersonate)";
const MIGRATION_41_REFRESH: SeedRefreshLabels = SeedRefreshLabels {
    migration: MIGRATION_41_LABEL,
    update_context: "Migration 41 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
                     updates a default",
};

pub(crate) fn rewrite_default_presets_and_add_interactive_fiction_impersonate(
    conn: &Connection,
) -> Result<(), EngineError> {
    update_built_in_default_seeds(conn, SYSTEM_DEFAULT_SEEDS, MIGRATION_41_REFRESH)?;
    update_built_in_default_seeds(conn, &[IMPERSONATE_NOVEL_SEED], MIGRATION_41_REFRESH)?;

    insert_built_in_default_when_defaults_exist(
        conn,
        IF_IMPERSONATE_SEED,
        IF_IMPERSONATE_DEFAULT_ID,
        MIGRATION_41_LABEL,
    )?;

    move_interactive_fiction_games_to_the_if_impersonate_default(conn)?;
    move_the_interactive_fiction_bundle(conn)?;
    Ok(())
}

fn move_interactive_fiction_games_to_the_if_impersonate_default(
    conn: &Connection,
) -> Result<(), EngineError> {
    conn.execute(
        "UPDATE games SET active_impersonate_prompt_preset_id = ?1
         WHERE narrator_mode = ?2 AND active_impersonate_prompt_preset_id = ?3",
        rusqlite::params![
            IF_IMPERSONATE_DEFAULT_ID,
            INTERACTIVE_FICTION_MODE,
            NOVEL_IMPERSONATE_DEFAULT_ID,
        ],
    )
    .db_context(
        "Migration 41 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         moves the IF Games",
    )?;
    Ok(())
}

fn move_the_interactive_fiction_bundle(conn: &Connection) -> Result<(), EngineError> {
    let stored: Option<String> = conn
        .query_row(
            "SELECT mode_preset_registry FROM settings WHERE id = 1",
            [],
            |row| row.get(0),
        )
        .optional()
        .db_context(
            "Migration 41 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
             reads the settings",
        )?;
    let Some(stored) = stored else {
        return Ok(());
    };

    let mut registry: serde_json::Value = serde_json::from_str(&stored).map_err(|e| {
        EngineError::Parse(format!("Migration 41 reads the mode_preset_registry: {e}"))
    })?;
    let Some(bundles) = registry.as_array_mut() else {
        return Ok(());
    };

    let mut moved = false;
    for bundle in bundles {
        let Some(bundle) = bundle.as_object_mut() else {
            continue;
        };
        let is_default_if_bundle = bundle.get("mode").and_then(|mode| mode.as_str())
            == Some(INTERACTIVE_FICTION_MODE)
            && bundle
                .get("impersonate_prompt_preset_id")
                .and_then(|id| id.as_str())
                == Some(NOVEL_IMPERSONATE_DEFAULT_ID);
        if is_default_if_bundle {
            bundle.insert(
                "impersonate_prompt_preset_id".to_string(),
                serde_json::Value::String(IF_IMPERSONATE_DEFAULT_ID.to_string()),
            );
            moved = true;
        }
    }
    if !moved {
        return Ok(());
    }

    conn.execute(
        "UPDATE settings SET mode_preset_registry = ?1 WHERE id = 1",
        rusqlite::params![registry.to_string()],
    )
    .db_context(
        "Migration 41 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         writes the settings",
    )?;
    Ok(())
}
