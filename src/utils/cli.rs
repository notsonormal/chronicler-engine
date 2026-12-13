//! [DOC: docs/diataxis/reference/startup.md]

#![allow(clippy::print_stdout, clippy::print_stderr)]

use std::{
    fs,
    net::IpAddr,
    path::{Path, PathBuf},
};

use clap::Parser;

use crate::error::EngineError;
use crate::domain::model::world::WorldManifest;

#[derive(Parser, Debug)]
#[command(name = "chronicler-engine")]
#[command(version = "0.1.0")]
#[command(about = "Text adventure engine with HTMX dashboard")]
pub struct Args {
    #[arg(long, default_value = "redmist_estate")]
    pub world: String,

    #[arg(long, default_value = "julian")]
    pub persona: String,

    #[arg(long)]
    pub list_worlds: bool,

    #[arg(long, default_value = "3000")]
    pub port: u16,

    // All interfaces, so a server in a container is reachable through a published
    // or forwarded port. `--host 127.0.0.1` limits it to the local machine.
    #[arg(long, default_value = "0.0.0.0")]
    pub host: IpAddr,

    /// Where the SQLite database lives: a folder that holds `chronicler_<port>.db`, or a path
    /// that ends in `.db` and names the file. A relative path starts at the working directory.
    // The default is outside the build output, so `cargo clean` keeps the Games, the API keys
    // and the edited presets.
    #[arg(long, default_value = "db")]
    pub db: PathBuf,

    /// A folder laid out as `data/` whose Worlds, Characters and Personas are seeded too. The
    /// flag can repeat.
    // The test fixtures live in `tests/data/`, so a normal run never shows them.
    #[arg(long = "seed-dir")]
    pub seed_dirs: Vec<PathBuf>,
}

impl Args {
    pub fn database_path(&self) -> PathBuf {
        if self.db.extension().is_some_and(|ext| ext == "db") {
            self.db.clone()
        } else {
            self.db.join(format!("chronicler_{}.db", self.port))
        }
    }
}

pub fn parse_args() -> Args {
    Args::parse()
}

/// The server reads `data/` from its working directory, as it serves `assets/` from there.
pub const ENGINE_DATA_DIR: &str = "data";

pub fn scan_worlds(data_dir: &Path) -> crate::error::Result<Vec<(String, String)>> {
    let worlds_dir = data_dir.join("worlds");
    if !worlds_dir.exists() {
        return Ok(vec![]);
    }
    discover_worlds_in_dir(&worlds_dir)
}

fn discover_worlds_in_dir(dir: &Path) -> crate::error::Result<Vec<(String, String)>> {
    let entries = fs::read_dir(dir)
        .map_err(|e| EngineError::Io(format!("read_dir {}: {e}", dir.display())))?;
    let parsed: Vec<Option<(String, String)>> = entries
        .map(|entry_result| {
            let entry = entry_result
                .map_err(|e| EngineError::Io(format!("read_dir_entry {}: {e}", dir.display())))?;
            Ok(parse_world_at(&entry.path()))
        })
        .collect::<crate::error::Result<Vec<_>>>()?;
    Ok(parsed.into_iter().flatten().collect())
}

fn parse_world_at(path: &Path) -> Option<(String, String)> {
    if !path.is_dir() {
        return None;
    }
    let world_file = path.join("world.json");
    if !world_file.exists() {
        return None;
    }
    let json = fs::read_to_string(&world_file).ok()?;
    let manifest = serde_json::from_str::<WorldManifest>(&json).ok()?;
    Some((manifest.id.clone(), manifest.name.clone()))
}

pub fn list_available_worlds() -> crate::error::Result<()> {
    let worlds = scan_worlds(Path::new(ENGINE_DATA_DIR))?;

    if worlds.is_empty() {
        println!("No worlds found in data/worlds/");
    } else {
        println!("Available worlds:");
        for (id, name) in &worlds {
            println!("  {id} - {name}");
        }
    }

    Ok(())
}
