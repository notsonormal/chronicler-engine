//! [DOC: docs/diataxis/reference/storage.md]

use rusqlite::Connection;

use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::settings::NarratorMode;
use crate::error::{DatabaseContext, EngineError};

// Compiled in: a migration runs inside Storage::open, which has no data directory.
// Seed texts follow data/prompt_presets/ rather than freezing historical snapshots,
// so any migration that runs a seed refresh writes the shipped text.
pub(super) const SYSTEM_DEFAULT_SEEDS: &[(&str, &str)] = &[
    (
        "system/default.json",
        include_str!("../../../../../data/prompt_presets/system/default.json"),
    ),
    (
        "system/if_default.json",
        include_str!("../../../../../data/prompt_presets/system/if_default.json"),
    ),
];

pub(super) const IMPERSONATE_NOVEL_SEED: (&str, &str) = (
    "impersonate/default.json",
    include_str!("../../../../../data/prompt_presets/impersonate/default.json"),
);

pub(super) const IF_IMPERSONATE_SEED: (&str, &str) = (
    "impersonate/if_default.json",
    include_str!("../../../../../data/prompt_presets/impersonate/if_default.json"),
);

#[derive(Clone, Copy)]
pub(super) struct SeedRefreshLabels {
    pub(super) migration: &'static str,
    pub(super) update_context: &'static str,
}

pub(super) fn update_built_in_default_seeds(
    conn: &Connection,
    seeds: &[(&str, &str)],
    labels: SeedRefreshLabels,
) -> Result<(), EngineError> {
    for (name, json) in seeds {
        let seed = parse_seed(name, json, labels.migration)?;
        update_built_in_default(conn, &seed, labels)?;
    }
    Ok(())
}

pub(super) fn parse_seed(
    name: &str,
    json: &str,
    migration_label: &str,
) -> Result<PromptPreset, EngineError> {
    serde_json::from_str(json).map_err(|e| {
        EngineError::Parse(format!(
            "{migration_label} reads data/prompt_presets/{name}: {e}"
        ))
    })
}

pub(super) fn allowed_modes_json(
    id: &str,
    modes: &[NarratorMode],
    migration_label: &str,
) -> Result<String, EngineError> {
    serde_json::to_string(modes).map_err(|e| {
        EngineError::Parse(format!(
            "{migration_label} serializes the allowed_modes of {id}: {e}"
        ))
    })
}

fn update_built_in_default(
    conn: &Connection,
    seed: &PromptPreset,
    labels: SeedRefreshLabels,
) -> Result<(), EngineError> {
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
            allowed_modes_json(&seed.id, &seed.allowed_modes, labels.migration)?,
        ],
    )
    .db_context(labels.update_context)?;
    Ok(())
}

#[cfg(test)]
pub(super) mod test_support {
    use rusqlite::{Connection, OptionalExtension};

    use super::parse_seed;
    use crate::domain::model::prompt_preset::PromptPreset;
    use crate::domain::model::settings::NarratorMode;

    #[derive(Debug, PartialEq, Eq)]
    pub(in super::super) struct StoredPreset {
        pub(in super::super) name: String,
        pub(in super::super) preset_type: String,
        pub(in super::super) role: Option<String>,
        pub(in super::super) instructions: Option<String>,
        pub(in super::super) writing_style: Option<String>,
        pub(in super::super) output_format: Option<String>,
        pub(in super::super) is_default: bool,
        pub(in super::super) allowed_modes: Vec<NarratorMode>,
        pub(in super::super) parameters: String,
        pub(in super::super) option_count: Option<i64>,
    }

    impl StoredPreset {
        pub(in super::super) fn of_seed(seed: &PromptPreset) -> Self {
            Self {
                name: seed.name.clone(),
                preset_type: seed.preset_type.as_str().to_string(),
                role: seed.role.clone(),
                instructions: seed.instructions.clone(),
                writing_style: seed.writing_style.clone(),
                output_format: seed.output_format.clone(),
                is_default: true,
                allowed_modes: seed.allowed_modes.clone(),
                parameters: serde_json::to_string(&seed.parameters).unwrap(),
                option_count: seed.option_count.map(i64::from),
            }
        }
    }

    pub(in super::super) fn parse_seed_for_test(name: &str, json: &str) -> PromptPreset {
        parse_seed(name, json, "seed test").unwrap()
    }

    pub(in super::super) fn insert_preset(
        conn: &Connection,
        id: &str,
        name: &str,
        preset_type: &str,
        is_default: bool,
    ) {
        conn.execute(
            "INSERT INTO prompt_presets
                 (id, name, preset_type, role, instructions, writing_style, output_format,
                  is_default, created_at, updated_at, allowed_modes)
             VALUES (?1, ?2, ?3, ?4, 'Old instructions', 'Old style', 'Old format', ?5,
                     '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z',
                     '[\"novel\",\"interactive_fiction\"]')",
            rusqlite::params![
                id,
                name,
                preset_type,
                format!("Old {preset_type} role"),
                if is_default { 1 } else { 0 },
            ],
        )
        .unwrap();
    }

    pub(in super::super) fn stored_preset(conn: &Connection, id: &str) -> Option<StoredPreset> {
        conn.query_row(
            "SELECT name, preset_type, role, instructions, writing_style, output_format,
                    is_default, allowed_modes, parameters, option_count
             FROM prompt_presets WHERE id = ?1",
            [id],
            |row| {
                let allowed_modes: String = row.get(7)?;
                let parameters: String = row.get(8)?;
                Ok(StoredPreset {
                    name: row.get(0)?,
                    preset_type: row.get(1)?,
                    role: row.get(2)?,
                    instructions: row.get(3)?,
                    writing_style: row.get(4)?,
                    output_format: row.get(5)?,
                    is_default: row.get::<_, i64>(6)? != 0,
                    allowed_modes: serde_json::from_str(&allowed_modes).unwrap(),
                    parameters,
                    option_count: row.get(9)?,
                })
            },
        )
        .optional()
        .unwrap()
    }
}
