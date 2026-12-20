//! [DOC: docs/diataxis/reference/startup.md]

use std::{fs, path::Path};

use crate::error::EngineError;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::map::MapDef;
use crate::domain::model::objective::Objective;
use crate::domain::model::trigger::Trigger;
use crate::domain::model::world::{WorldCard, WorldManifest};
use crate::adapters::driven::storage::{DeletedSeedKey, Storage};

fn read_json_file<T: serde::de::DeserializeOwned>(path: &Path) -> crate::error::Result<T> {
    let json = fs::read_to_string(path).map_err(|e| EngineError::DataLoad {
        path: path.display().to_string(),
        source: Box::new(EngineError::Io(format!(
            "read_to_string {}: {e}",
            path.display()
        ))),
    })?;
    serde_json::from_str(&json).map_err(|e| EngineError::DataLoad {
        path: path.display().to_string(),
        source: Box::new(e.into()),
    })
}

/// Every seed file but `data/settings.json` is skipped when malformed, so one bad
/// file costs only itself.
pub(crate) fn read_seed_file<T: serde::de::DeserializeOwned>(path: &Path) -> Option<T> {
    read_json_file(path)
        .inspect_err(|e| tracing::warn!("Skipping seed file: {e}"))
        .ok()
}

pub(crate) fn seed_game_data(
    storage: &Storage,
    data_dir: &std::path::Path,
) -> crate::error::Result<()> {
    let worlds_dir = data_dir.join("worlds");
    if worlds_dir.is_dir() {
        seed_worlds(storage, data_dir, &worlds_dir)?;
    }

    let personas_dir = data_dir.join("personas");
    if personas_dir.is_dir() {
        seed_personas(storage, &personas_dir)?;
    }

    Ok(())
}

pub(crate) fn seed_settings(
    storage: &Storage,
    data_dir: &std::path::Path,
) -> crate::error::Result<()> {
    use crate::domain::model::settings::AppSettings;

    let settings_file = data_dir.join("settings.json");
    if !settings_file.exists() {
        tracing::info!(
            "Settings seed file not found: {} — using built-in defaults",
            settings_file.display()
        );
        return Ok(());
    }

    let settings: AppSettings = read_json_file(&settings_file)?;

    // A Connection slot that names no Connection would otherwise seed and fail later,
    // mid-generation.
    settings.check_connection_slots()?;

    storage.seed_settings(&settings)?;
    tracing::info!("Settings seeded from {}", settings_file.display());
    Ok(())
}

fn seed_worlds(
    storage: &Storage,
    data_dir: &std::path::Path,
    worlds_dir: &std::path::Path,
) -> crate::error::Result<()> {
    for entry in std::fs::read_dir(worlds_dir)? {
        let entry = entry?;
        let world_dir = entry.path();
        if !world_dir.is_dir() {
            continue;
        }
        process_world_dir(storage, &world_dir, data_dir)?;
    }
    Ok(())
}

fn process_world_dir(
    storage: &Storage,
    world_dir: &Path,
    data_dir: &Path,
) -> crate::error::Result<()> {
    let world_json = world_dir.join("world.json");
    if !world_json.exists() {
        return Ok(());
    }

    let Some(manifest) = read_seed_file::<WorldManifest>(&world_json) else {
        return Ok(());
    };
    let world_key = manifest.id.clone();
    if storage.is_seed_deleted(DeletedSeedKey::World(&world_key))? {
        return Ok(());
    }
    let characters_dir = manifest.characters_dir.clone();

    let world_with_map = storage.get_world(&world_key)?;
    let world_id = match world_with_map {
        Some(existing) => existing.world_id,
        None => {
            let map_file = manifest.map_file.clone();
            let mut world_card: WorldCard = manifest.into();
            let triggers_path = world_dir.join("triggers.json");
            if triggers_path.exists() {
                if let Some(triggers) = read_seed_file::<Vec<Trigger>>(&triggers_path) {
                    world_card.triggers = triggers;
                }
            }
            let objectives_path = world_dir.join("objectives.json");
            if objectives_path.exists() {
                if let Some(objectives) = read_seed_file::<Vec<Objective>>(&objectives_path) {
                    world_card.objectives = objectives;
                }
            }
            let lorebook_path = world_dir.join("lorebook.json");
            if lorebook_path.exists() {
                if let Some(lorebook) = read_seed_file::<Lorebook>(&lorebook_path) {
                    world_card.lorebook = lorebook;
                }
            }
            let map_path = world_dir.join(&map_file);
            let Some(map) = read_seed_file::<MapDef>(&map_path) else {
                return Ok(());
            };
            storage.seed_world(&world_card, &map)?
        }
    };

    let chars_group = if characters_dir.is_empty() {
        world_key.as_str()
    } else {
        characters_dir.as_str()
    };
    let chars_dir = data_dir.join("characters").join(chars_group);
    if chars_dir.is_dir() {
        seed_world_characters(storage, world_id, &world_key, &chars_dir)?;
    }

    let personas_dir = data_dir.join("personas").join(&world_key);
    if personas_dir.is_dir() {
        seed_persona_dir(storage, &personas_dir, Some((world_id, world_key.as_str())))?;
    }
    Ok(())
}

fn seed_world_characters(
    storage: &Storage,
    world_id: i64,
    world_key: &str,
    chars_dir: &Path,
) -> crate::error::Result<()> {
    let existing_chars: std::collections::HashSet<String> = storage
        .list_characters(world_id)?
        .into_iter()
        .map(|c| c.id)
        .collect();
    for char_entry in std::fs::read_dir(chars_dir)? {
        let char_entry = char_entry?;
        let path = char_entry.path();
        if path.extension().and_then(|s| s.to_str()) != Some("json") {
            continue;
        }
        let Some(character) = read_seed_file::<CharacterCard>(&path) else {
            continue;
        };
        let deleted_key = DeletedSeedKey::Character {
            world_key,
            character_key: &character.id,
        };
        if !existing_chars.contains(&character.id) && !storage.is_seed_deleted(deleted_key)? {
            storage.seed_character(world_id, &character)?;
            tracing::info!("Seeded character: {}", character.id);
        }
    }
    Ok(())
}

fn seed_persona_dir(
    storage: &Storage,
    dir: &Path,
    world: Option<(i64, &str)>,
) -> crate::error::Result<()> {
    for entry in std::fs::read_dir(dir)? {
        let entry = entry?;
        seed_persona_file(storage, &entry.path(), world)?;
    }
    Ok(())
}

fn seed_persona_file(
    storage: &Storage,
    path: &Path,
    world: Option<(i64, &str)>,
) -> crate::error::Result<()> {
    if path.extension().and_then(|e| e.to_str()) != Some("json") {
        return Ok(());
    }
    let Some(key) = path
        .file_stem()
        .and_then(|s| s.to_str())
        .filter(|s| !s.is_empty())
    else {
        return Ok(());
    };
    if storage.is_seed_deleted(DeletedSeedKey::Persona(key))? {
        return Ok(());
    }
    if let Some(existing) = storage.get_persona(key)? {
        let expected_world = world.map(|(_, world_key)| world_key);
        if existing.world_key.as_deref() != expected_world {
            tracing::warn!(
                "Skipping persona seed {}: key '{key}' already exists",
                path.display()
            );
        }
        return Ok(());
    }
    let Some(persona) = read_seed_file::<PersonaCard>(path) else {
        return Ok(());
    };
    storage.seed_persona(key, world.map(|(world_id, _)| world_id), &persona)?;
    tracing::info!("Seeded persona: {key}");
    Ok(())
}

fn seed_personas(storage: &Storage, personas_dir: &std::path::Path) -> crate::error::Result<()> {
    for entry in std::fs::read_dir(personas_dir)? {
        let entry = entry?;
        let path = entry.path();
        if path.is_dir() {
            warn_if_unknown_persona_folder(storage, &path)?;
            continue;
        }
        seed_persona_file(storage, &path, None)?;
    }
    Ok(())
}

fn warn_if_unknown_persona_folder(storage: &Storage, path: &Path) -> crate::error::Result<()> {
    let Some(folder_name) = path.file_name().and_then(|s| s.to_str()) else {
        return Ok(());
    };
    if storage.get_world(folder_name)?.is_none()
        && !storage.is_seed_deleted(DeletedSeedKey::World(folder_name))?
    {
        tracing::warn!(
            "Skipping persona folder {}: no World with key '{folder_name}'",
            path.display()
        );
    }
    Ok(())
}
