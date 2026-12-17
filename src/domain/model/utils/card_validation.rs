//! [DOC: docs/diataxis/reference/storage.md]

use std::collections::HashSet;

use crate::domain::model::character::{CharacterSheet, Relationship};
use crate::domain::model::utils::name_is_available;

/// Outcome of validating and normalizing a card sheet before persistence.
/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum CardPrepareError {
    Invalid(String),
    AlreadyExists(String),
}

pub fn prepare_card_sheet<'a>(
    key: &str,
    except_key: Option<&str>,
    mut sheet: CharacterSheet,
    same_place_names: impl IntoIterator<Item = (&'a str, &'a str)>,
    key_taken: bool,
    kind_label: &str,
    scope_phrase: &str,
) -> Result<CharacterSheet, CardPrepareError> {
    let name = validate_card_name(&sheet.name).map_err(CardPrepareError::Invalid)?;
    ensure_unique_card_name(
        same_place_names,
        &name,
        except_key,
        kind_label,
        scope_phrase,
    )
    .map_err(CardPrepareError::AlreadyExists)?;
    if except_key.is_none() && key_taken {
        return Err(CardPrepareError::AlreadyExists(format!(
            "A {kind_label} with key '{key}' already exists"
        )));
    }
    sheet.name = name;
    sheet.profile_image = sheet.profile_image.filter(|s| !s.is_empty());
    sheet.headshot_image = sheet.headshot_image.filter(|s| !s.is_empty());
    Ok(sheet)
}

pub const MAX_CARD_KEY_LEN: usize = 64;

/// Checks `^[a-z][a-z0-9_]{0,63}$`.
pub fn is_valid_card_key(key: &str) -> bool {
    let bytes = key.as_bytes();
    if bytes.is_empty() || bytes.len() > MAX_CARD_KEY_LEN {
        return false;
    }
    if !bytes[0].is_ascii_lowercase() {
        return false;
    }
    bytes[1..]
        .iter()
        .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || *b == b'_')
}

pub fn validate_card_key(key: &str) -> Result<String, String> {
    if key.is_empty() {
        return Err("Key cannot be empty".to_string());
    }
    if !is_valid_card_key(key) {
        return Err(
            "Key must start with a lowercase letter and use only lowercase letters, digits, and underscores (max 64 characters)"
                .to_string(),
        );
    }
    Ok(key.to_string())
}

pub fn validate_card_name(name: &str) -> Result<String, String> {
    let trimmed = name.trim();
    if trimmed.is_empty() {
        return Err("Name cannot be empty".to_string());
    }
    Ok(trimmed.to_string())
}

pub fn ensure_unique_card_name<'a>(
    existing: impl IntoIterator<Item = (&'a str, &'a str)>,
    candidate: &str,
    except_id: Option<&str>,
    kind_label: &str,
    scope_phrase: &str,
) -> Result<(), String> {
    if !name_is_available(existing, candidate, except_id) {
        return Err(format!(
            "A {kind_label} named '{}' already exists {scope_phrase}",
            candidate.trim()
        ));
    }
    Ok(())
}

pub fn clean_inventory(raw: &str) -> Vec<String> {
    raw.lines()
        .map(str::trim)
        .filter(|line| !line.is_empty())
        .map(ToOwned::to_owned)
        .collect()
}

pub fn parse_relationships_json(raw: &str) -> Result<Vec<Relationship>, String> {
    if raw.trim().is_empty() {
        return Ok(Vec::new());
    }
    serde_json::from_str::<Vec<Relationship>>(raw)
        .map_err(|_| "Relationships field is malformed".to_string())
}

fn normalize_relationship_row(
    self_key: &str,
    rel: Relationship,
    seen: &mut HashSet<String>,
) -> Result<Option<Relationship>, String> {
    let with = rel.with.trim();
    let static_text = rel.static_text.trim();
    if with.is_empty() && static_text.is_empty() {
        return Ok(None);
    }
    if with.is_empty() {
        return Err("Choose a Character for each relationship".to_string());
    }
    if static_text.is_empty() {
        return Err(format!("Relationship with '{with}' needs a description"));
    }
    if with == self_key {
        return Err("A Character cannot have a relationship with herself".to_string());
    }
    if !seen.insert(with.to_string()) {
        return Err(format!("Duplicate relationship with '{with}'"));
    }
    Ok(Some(Relationship {
        with: with.to_string(),
        static_text: static_text.to_string(),
    }))
}

pub fn validate_and_clean_relationships(
    self_key: &str,
    relationships: Vec<Relationship>,
) -> Result<Vec<Relationship>, String> {
    let mut seen = HashSet::new();
    let mut cleaned = Vec::new();
    for rel in relationships {
        if let Some(normalized) = normalize_relationship_row(self_key, rel, &mut seen)? {
            cleaned.push(normalized);
        }
    }
    Ok(cleaned)
}
