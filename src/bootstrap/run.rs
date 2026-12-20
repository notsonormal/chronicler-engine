//! [DOC: docs/diataxis/reference/startup.md]

use std::sync::Arc;

use crate::utils::cli::{Args, ENGINE_DATA_DIR, list_available_worlds};
use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::storage::db::DbPool;
use crate::adapters::driving::http::ServerConfig;
use crate::application::errors::ApplicationError;
use crate::application::games::active::ActiveGame;
use crate::application::games::catalogue::GameCatalogue;
use crate::bootstrap::load::{read_seed_file, seed_game_data, seed_settings};
use crate::bootstrap::wiring::{WiredApp, build_app_graph};
use crate::domain::model::game::GameId;
use crate::error::EngineError;

struct PreparedData {
    storage: Arc<Storage>,
    active_game_id: GameId,
}

struct StateResources {
    runtime: tokio::runtime::Runtime,
    wired: WiredApp,
}

pub fn run(args: Args) -> crate::error::Result<()> {
    if args.list_worlds {
        list_available_worlds()?;
        return Ok(());
    }

    let data = prepare_data(&args)?;
    let config = ServerConfig {
        host: args.host,
        port: args.port,
    };
    let state = prepare_state(&data, &args.seed_dirs)?;
    start_server(state, config)?;
    Ok(())
}

fn prepare_data(args: &Args) -> crate::error::Result<PreparedData> {
    let data_dir = std::path::PathBuf::from(ENGINE_DATA_DIR);
    let db_path = args.database_path();
    if let Some(db_folder) = db_path.parent().filter(|p| !p.as_os_str().is_empty()) {
        std::fs::create_dir_all(db_folder).map_err(|e| {
            EngineError::Io(format!(
                "create the database folder {}: {e}",
                db_folder.display()
            ))
        })?;
    }
    let db_path_text = db_path.to_str().ok_or_else(|| {
        EngineError::Config(format!(
            "the database path {} is not UTF-8",
            db_path.display()
        ))
    })?;
    let db_pool = DbPool::new(db_path_text)?;
    tracing::info!("Database: {}", db_path.display());
    let storage = Arc::new(Storage::new_sqlite(db_pool));

    if let Err(e) = ensure_presets(&storage, &data_dir) {
        tracing::warn!("Failed to seed prompt presets: {e}");
    }

    for seed_dir in std::iter::once(&data_dir).chain(&args.seed_dirs) {
        if let Err(e) = seed_game_data(&storage, seed_dir) {
            tracing::warn!("Failed to seed game data from {}: {e}", seed_dir.display());
        }
    }

    seed_settings(&storage, &data_dir)?;

    let world_with_map = match storage.get_world(&args.world)? {
        Some(w) => w,
        None => {
            let all_worlds = storage.list_worlds()?;
            if all_worlds.is_empty() {
                return Err(EngineError::Config(
                    "No worlds available in database".to_string(),
                ));
            }
            tracing::warn!(
                "World '{}' not found, falling back to '{}'",
                args.world,
                all_worlds[0].key
            );
            storage.require_world(&all_worlds[0].key)?
        }
    };

    let persona_key =
        resolve_boot_persona(&storage, &world_with_map.world_card.key, &args.persona)?;
    let active_game_id = resolve_boot_game(&storage, &world_with_map.world_card.key, &persona_key)?;
    Ok(PreparedData {
        storage,
        active_game_id,
    })
}

pub(super) fn resolve_boot_persona(
    storage: &Storage,
    world_key: &str,
    requested_key: &str,
) -> crate::error::Result<String> {
    let requested = storage.get_persona(requested_key)?;
    if let Some(persona) = requested
        .as_ref()
        .filter(|persona| persona.fits_world(world_key))
    {
        return Ok(persona.card.key.clone());
    }

    let personas = storage.list_personas()?;
    let fallback = personas
        .iter()
        .find(|persona| persona.belongs_to_world(world_key))
        .or_else(|| personas.iter().find(|persona| persona.is_free()));
    let Some(chosen) = fallback else {
        return Err(EngineError::Config(format!(
            "No personas available for world '{world_key}'"
        )));
    };

    match requested
        .as_ref()
        .and_then(|persona| persona.world_key.as_deref())
    {
        Some(owner_world) => tracing::warn!(
            "Persona '{requested_key}' belongs to world '{owner_world}' and does not fit boot world '{world_key}', falling back to '{}'",
            chosen.card.key
        ),
        None => tracing::warn!(
            "Persona '{requested_key}' was not found for boot world '{world_key}', falling back to '{}'",
            chosen.card.key
        ),
    }
    Ok(chosen.card.key.clone())
}

pub(super) fn resolve_boot_game(
    storage: &Arc<Storage>,
    world_key: &str,
    persona_key: &str,
) -> crate::error::Result<GameId> {
    let catalogue = GameCatalogue::new(
        Arc::clone(storage),
        crate::application::generation::gate::GameWriter::new(Arc::clone(storage)),
        Arc::new(ActiveGame::new(Arc::clone(storage))),
        None,
    )?;
    let game_id =
        super::init_game::resolve_game_id(&catalogue, world_key, persona_key).map_err(|err| {
            match err {
                ApplicationError::Engine(engine) => engine,
                other => EngineError::Config(other.to_string()),
            }
        })?;
    match storage.get_game(game_id.0) {
        Ok(Some(game)) => tracing::info!(
            "Starting on game '{}' (id={game_id}) with persona '{persona_key}'",
            game.name
        ),
        Ok(None) => tracing::warn!("Starting on game {game_id}, which has no row"),
        Err(e) => tracing::warn!("Failed to read the Game {game_id} at boot: {e}"),
    }
    Ok(game_id)
}

fn prepare_state(
    data: &PreparedData,
    seed_dirs: &[std::path::PathBuf],
) -> crate::error::Result<StateResources> {
    let runtime = tokio::runtime::Runtime::new()
        .map_err(|e| EngineError::Io(format!("runtime_new {}: {e}", "tokio_runtime")))?;

    let wired = build_app_graph(
        Arc::clone(&data.storage),
        Some(data.active_game_id),
        seed_dirs.to_vec(),
    )?;

    Ok(StateResources { runtime, wired })
}

fn start_server(state: StateResources, config: ServerConfig) -> crate::error::Result<()> {
    let StateResources { runtime, wired } = state;
    let (_addr, server) = runtime.block_on(
        crate::adapters::driving::http::run_server_with_config(wired, config),
    )?;
    runtime
        .block_on(server)
        .map_err(|e| EngineError::Config(format!("Server stopped: {e}")))??;
    Ok(())
}

pub(crate) fn ensure_presets(
    storage: &crate::adapters::driven::storage::Storage,
    data_dir: &std::path::Path,
) -> crate::error::Result<()> {
    use crate::domain::model::prompt_preset::PresetType;

    for preset_type in [
        PresetType::System,
        PresetType::Quantifier,
        PresetType::ObjectiveCheck,
        PresetType::Impersonate,
        PresetType::Options,
    ] {
        let dir = data_dir.join("prompt_presets").join(preset_type.as_str());
        if !dir.exists() {
            tracing::info!("Prompt preset seed directory not found: {}", dir.display());
            continue;
        }

        let existing_ids: std::collections::HashSet<String> = storage
            .list_presets(preset_type)?
            .into_iter()
            .map(|p| p.id)
            .collect();

        for entry in std::fs::read_dir(&dir)? {
            let entry = entry?;
            let path = entry.path();
            process_preset_file(storage, &path, &existing_ids, preset_type)?;
        }
    }

    Ok(())
}

fn seed_field<T: serde::de::DeserializeOwned + Default>(
    seed: &serde_json::Value,
    key: &str,
    path: &std::path::Path,
) -> Option<T> {
    match seed.get(key) {
        None | Some(serde_json::Value::Null) => Some(T::default()),
        Some(value) => serde_json::from_value(value.clone())
            .inspect_err(|e| {
                tracing::warn!(
                    "Skipping prompt preset seed {}: invalid {key}: {e}",
                    path.display()
                );
            })
            .ok(),
    }
}

fn process_preset_file(
    storage: &Storage,
    path: &std::path::Path,
    existing_ids: &std::collections::HashSet<String>,
    preset_type: crate::domain::model::prompt_preset::PresetType,
) -> Result<(), crate::error::EngineError> {
    use crate::domain::model::prompt_preset::PromptPreset;
    use crate::domain::model::settings::NarratorMode;
    use crate::domain::model::utils::settings_defaults;

    if path.extension().and_then(|s| s.to_str()) != Some("json") {
        return Ok(());
    }
    let Some(seed) = read_seed_file::<serde_json::Value>(path) else {
        return Ok(());
    };

    let allowed_modes = match seed.get("allowed_modes") {
        None | Some(serde_json::Value::Null) => settings_defaults::default_allowed_modes(),
        Some(value) => {
            serde_json::from_value::<Vec<NarratorMode>>(value.clone()).unwrap_or_else(|e| {
                tracing::warn!(
                    "Invalid allowed_modes in {}: {e}; allowing all modes",
                    path.display()
                );
                settings_defaults::default_allowed_modes()
            })
        }
    };

    let Some(parameters) = seed_field(&seed, "parameters", path) else {
        return Ok(());
    };
    let Some(option_count) = seed_field(&seed, "option_count", path) else {
        return Ok(());
    };
    let Some(response_length) = seed_field(&seed, "response_length", path) else {
        return Ok(());
    };

    let id = seed["id"].as_str().unwrap_or("default").to_string();
    let preset = PromptPreset {
        id: id.clone(),
        name: seed["name"].as_str().unwrap_or("Default").to_string(),
        role: seed["role"].as_str().map(|s| s.to_string()),
        instructions: seed["instructions"].as_str().map(|s| s.to_string()),
        writing_style: seed["writing_style"].as_str().map(|s| s.to_string()),
        output_format: seed["output_format"].as_str().map(|s| s.to_string()),
        allowed_modes,
        is_default: seed
            .get("is_default")
            .and_then(|v| v.as_bool())
            .unwrap_or(true),
        preset_type,
        parameters,
        option_count,
        response_length,
    };
    if let Err(refusal) = preset.validate() {
        tracing::warn!("Skipping prompt preset seed {}: {refusal}", path.display());
        return Ok(());
    }

    if existing_ids.contains(&id) {
        if let Ok(Some(existing)) = storage.get_preset(&id) {
            let has_content = existing.role.is_some()
                || existing.instructions.is_some()
                || existing.writing_style.is_some()
                || existing.output_format.is_some();
            if !has_content {
                let mut preset = preset;
                preset.allowed_modes = existing.allowed_modes;
                storage.save_preset(&preset)?;
                tracing::info!("Updated {} prompt preset: {}", preset_type.as_str(), id);
            }
        }
        return Ok(());
    }
    storage.save_preset(&preset)?;
    tracing::info!("Seeded {} prompt preset: {}", preset_type.as_str(), id);
    Ok(())
}
