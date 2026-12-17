//! [DOC: docs/diataxis/reference/storage.md]

use crate::application::errors::ApplicationError;
use crate::application::utils::world_ref::WorldRef;
use crate::domain::model::utils::card_validation::MAX_CARD_KEY_LEN;

/// `world_key` is `None` for Free Personas.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct CopyTarget {
    pub world_key: Option<String>,
    pub label: String,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum CopyPlace {
    /// A World Persona or Character in the named World.
    World(WorldRef),
    /// A Free Persona that belongs to no World.
    Free,
}

impl CopyPlace {
    pub fn world_key(&self) -> Option<&str> {
        match self {
            Self::World(world) => Some(&world.key),
            Self::Free => None,
        }
    }

    pub fn world_name(&self) -> Option<&str> {
        match self {
            Self::World(world) => Some(&world.name),
            Self::Free => None,
        }
    }
}

pub fn persona_place_label(world_name: Option<&str>) -> String {
    match world_name {
        Some(name) => format!("World Persona of {name}"),
        None => "Free Persona (no World)".to_string(),
    }
}

#[derive(Debug, Clone)]
pub struct CopyContext {
    pub source_place: CopyPlace,
    pub source_key: String,
    pub source_name: String,
    pub targets: Vec<CopyTarget>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CopyKeyRule {
    /// Characters keep their key if it is free in the target World.
    KeepBaseIfFree,
    /// Personas always take a suffix because Persona keys are unique across all Personas.
    AlwaysSuffix,
}

/// A suffixed key is truncated to fit the 64-character key limit, without a trailing `_` before the suffix.
pub fn choose_copy_key(
    base: &str,
    rule: CopyKeyRule,
    mut is_taken: impl FnMut(&str) -> Result<bool, ApplicationError>,
) -> Result<String, ApplicationError> {
    if rule == CopyKeyRule::KeepBaseIfFree && !is_taken(base)? {
        return Ok(base.to_string());
    }
    let mut suffix = 2u64;
    loop {
        let suffix_text = format!("_{suffix}");
        let max_prefix = MAX_CARD_KEY_LEN.saturating_sub(suffix_text.len());
        let prefix: String = base.chars().take(max_prefix).collect();
        let prefix = prefix.trim_end_matches('_');
        let candidate = format!("{prefix}{suffix_text}");
        if !is_taken(&candidate)? {
            return Ok(candidate);
        }
        suffix += 1;
    }
}
