//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::{Connection, OptionalExtension};

use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;
use crate::error::{DatabaseContext, EngineError};

// The ids as they stood when this migration shipped. A migration records a step already taken,
// so it names its ids itself instead of following a later edit of the defaults module.
const NOVEL_IMPERSONATE_DEFAULT_ID: &str = "impersonate_default";
const IF_IMPERSONATE_DEFAULT_ID: &str = "impersonate_if_default";
const INTERACTIVE_FICTION_MODE: &str = "interactive_fiction";

// Compiled in: a migration runs inside Storage::open, which has no data directory.
pub(super) const REWRITTEN_DEFAULT_SEEDS: &[(&str, &str)] = &[
    (
        "system/default.json",
        include_str!("../../../../../data/prompt_presets/system/default.json"),
    ),
    (
        "system/if_default.json",
        include_str!("../../../../../data/prompt_presets/system/if_default.json"),
    ),
    (
        "impersonate/default.json",
        include_str!("../../../../../data/prompt_presets/impersonate/default.json"),
    ),
];

pub(super) const IF_IMPERSONATE_SEED: (&str, &str) = (
    "impersonate/if_default.json",
    include_str!("../../../../../data/prompt_presets/impersonate/if_default.json"),
);

pub(crate) fn rewrite_default_presets_and_add_interactive_fiction_impersonate(
    conn: &Connection,
) -> Result<(), EngineError> {
    for (name, json) in REWRITTEN_DEFAULT_SEEDS {
        let seed = parse_seed(name, json)?;
        update_built_in_default(conn, &seed)?;
    }

    if a_built_in_default_is_stored(conn)? {
        insert_if_impersonate_default(conn)?;
    }

    move_interactive_fiction_games_to_the_if_impersonate_default(conn)?;
    move_the_interactive_fiction_bundle(conn)?;
    Ok(())
}

pub(super) fn parse_seed(name: &str, json: &str) -> Result<PromptPreset, EngineError> {
    serde_json::from_str(json).map_err(|e| {
        EngineError::Parse(format!(
            "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
             reads data/prompt_presets/{name}: {e}"
        ))
    })
}

fn allowed_modes_json(id: &str, modes: &[NarratorMode]) -> Result<String, EngineError> {
    serde_json::to_string(modes).map_err(|e| {
        EngineError::Parse(format!(
            "Migration 40 serializes the allowed_modes of {id}: {e}"
        ))
    })
}

fn update_built_in_default(conn: &Connection, seed: &PromptPreset) -> Result<(), EngineError> {
    conn.execute(
        "UPDATE prompt_presets
         SET name = ?2, role = ?3, instructions = ?4, writing_style = ?5, output_format = ?6,
             allowed_modes = ?7
         WHERE id = ?1 AND is_default = 1",
        rusqlite::params![
            seed.id,
            seed.name,
            seed.role,
            seed.instructions,
            seed.writing_style,
            seed.output_format,
            allowed_modes_json(&seed.id, &seed.allowed_modes)?,
        ],
    )
    .db_context(
        "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         updates a default",
    )?;
    Ok(())
}

fn a_built_in_default_is_stored(conn: &Connection) -> Result<bool, EngineError> {
    conn.query_row(
        "SELECT EXISTS(SELECT 1 FROM prompt_presets WHERE is_default = 1)",
        [],
        |row| row.get(0),
    )
    .db_context(
        "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         reads the defaults",
    )
}

fn insert_if_impersonate_default(conn: &Connection) -> Result<(), EngineError> {
    let (name, json) = IF_IMPERSONATE_SEED;
    let seed = parse_seed(name, json)?;
    if seed.id != IF_IMPERSONATE_DEFAULT_ID {
        return Err(EngineError::Parse(format!(
            "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
             expects data/prompt_presets/{name} to hold the preset {IF_IMPERSONATE_DEFAULT_ID}, \
             but it holds {}",
            seed.id
        )));
    }

    let seed_name = a_free_impersonate_name(conn, &seed.name)?;
    let parameters = serde_json::to_string(&seed.parameters).map_err(|e| {
        EngineError::Parse(format!(
            "Migration 40 serializes the parameters of {IF_IMPERSONATE_DEFAULT_ID}: {e}"
        ))
    })?;
    let now = chrono::Utc::now().to_rfc3339();

    conn.execute(
        "INSERT OR IGNORE INTO prompt_presets
             (id, name, preset_type, role, instructions, writing_style, output_format, is_default,
              created_at, updated_at, allowed_modes, parameters, option_count)
         VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, 1, ?8, ?8, ?9, ?10, ?11)",
        rusqlite::params![
            seed.id,
            seed_name,
            seed.preset_type.as_str(),
            seed.role,
            seed.instructions,
            seed.writing_style,
            seed.output_format,
            now,
            allowed_modes_json(&seed.id, &seed.allowed_modes)?,
            parameters,
            seed.option_count,
        ],
    )
    .db_context(
        "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         inserts the IF default",
    )?;
    Ok(())
}

/// The preset list shows one name once per preset type, so a preset the player already named
/// like the seed pushes the new built-in onto a suffix instead of clashing with it.
fn a_free_impersonate_name(conn: &Connection, wanted: &str) -> Result<String, EngineError> {
    if !an_impersonate_preset_holds(conn, wanted)? {
        return Ok(wanted.to_string());
    }
    let mut number = 1;
    loop {
        let candidate = match number {
            1 => format!("{wanted} (default)"),
            number => format!("{wanted} (default {number})"),
        };
        if !an_impersonate_preset_holds(conn, &candidate)? {
            return Ok(candidate);
        }
        number += 1;
    }
}

fn an_impersonate_preset_holds(conn: &Connection, name: &str) -> Result<bool, EngineError> {
    conn.query_row(
        "SELECT EXISTS(SELECT 1 FROM prompt_presets
                       WHERE preset_type = 'impersonate' AND id != ?2 AND LOWER(name) = LOWER(?1))",
        rusqlite::params![name, IF_IMPERSONATE_DEFAULT_ID],
        |row| row.get(0),
    )
    .db_context(
        "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         reads the Impersonate names",
    )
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
        "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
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
            "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
             reads the settings",
        )?;
    let Some(stored) = stored else {
        return Ok(());
    };

    let mut registry: serde_json::Value = serde_json::from_str(&stored).map_err(|e| {
        EngineError::Parse(format!("Migration 40 reads the mode_preset_registry: {e}"))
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
        "Migration 40 (rewrite_default_presets_and_add_interactive_fiction_impersonate) \
         writes the settings",
    )?;
    Ok(())
}
