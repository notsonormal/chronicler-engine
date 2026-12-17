//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::collections::{BTreeMap, BTreeSet};

use serde::{Deserialize, Deserializer, Serialize, Serializer};

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum EntryMode {
    #[default]
    AlwaysOn,
    Keyed,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct LoreEntry {
    pub key: String,
    pub name: String,
    pub text: String,
    pub mode: EntryMode,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub keys: Vec<String>,
}

impl LoreEntry {
    pub fn matches_text(&self, text: &str) -> bool {
        Lorebook::text_matches_any_key(text, &self.keys)
    }
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct CharacterMode {
    pub character_id: String,
    pub mode: EntryMode,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub keys: Vec<String>,
}

#[derive(Debug, Clone, PartialEq, Eq, Default, Serialize, Deserialize)]
pub struct Lorebook {
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub character_modes: Vec<CharacterMode>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub entries: Vec<LoreEntry>,
}

impl Lorebook {
    pub fn character_mode(&self, character_id: &str) -> EntryMode {
        self.character_modes
            .iter()
            .find(|mode| mode.character_id == character_id)
            .map_or(EntryMode::AlwaysOn, |mode| mode.mode)
    }

    pub fn is_character_keyed(&self, character_id: &str) -> bool {
        self.character_mode(character_id) == EntryMode::Keyed
    }

    pub fn character_keys(&self, character_id: &str, character_name: &str) -> Vec<String> {
        let configured: Vec<String> = self
            .character_modes
            .iter()
            .find(|mode| mode.character_id == character_id)
            .map(|mode| {
                mode.keys
                    .iter()
                    .filter(|key| !key.trim().is_empty())
                    .cloned()
                    .collect()
            })
            .unwrap_or_default();
        if configured.is_empty() {
            Self::default_character_keys(character_name)
        } else {
            configured
        }
    }

    pub fn default_character_keys(character_name: &str) -> Vec<String> {
        let full_name = character_name.trim();
        if full_name.is_empty() {
            return Vec::new();
        }
        let mut keys = Vec::new();
        if let Some(first_name) = full_name.split_whitespace().next() {
            if first_name != full_name {
                keys.push(first_name.to_string());
            }
        }
        keys.push(full_name.to_string());
        keys
    }

    pub fn entry(&self, key: &str) -> Option<&LoreEntry> {
        self.entries.iter().find(|entry| entry.key == key)
    }

    pub fn is_lore_keyed(&self, key: &str) -> bool {
        self.entry(key)
            .is_some_and(|entry| entry.mode == EntryMode::Keyed)
    }

    pub fn partition_entries(&self) -> (Vec<&LoreEntry>, Vec<&LoreEntry>) {
        self.entries
            .iter()
            .partition(|entry| entry.mode == EntryMode::AlwaysOn)
    }

    pub fn matches_character(&self, character_id: &str, character_name: &str, text: &str) -> bool {
        let keys = self.character_keys(character_id, character_name);
        Self::text_matches_any_key(text, &keys)
    }

    pub fn text_matches_any_key(text: &str, keys: &[String]) -> bool {
        keys.iter().any(|key| Self::text_matches_key(text, key))
    }

    pub fn text_matches_key(text: &str, key: &str) -> bool {
        let norm_text = Self::normalize_for_match(text);
        Self::normalized_text_matches_key(&norm_text, key)
    }

    pub fn normalized_text_matches_key(norm_text: &str, key: &str) -> bool {
        let norm_key = Self::normalize_for_match(key);
        if norm_key.is_empty() || norm_text.is_empty() {
            return false;
        }
        let mut search_from = 0;
        while let Some(rel_idx) = norm_text[search_from..].find(&norm_key) {
            let start = search_from + rel_idx;
            let end = start + norm_key.len();
            if Self::is_word_boundary(norm_text, start, end) {
                return true;
            }
            let step = norm_text[start..].chars().next().map_or(1, char::len_utf8);
            search_from = start + step;
        }
        false
    }

    pub fn matching_keyed_entries<'a>(
        &self,
        characters: impl IntoIterator<Item = (&'a str, &'a str)>,
        text: &str,
    ) -> BTreeSet<LoadedEntryKey> {
        let mut matches = BTreeSet::new();
        let norm_text = Self::normalize_for_match(text);
        if norm_text.is_empty() {
            return matches;
        }
        for (id, name) in characters {
            if !self.is_character_keyed(id) {
                continue;
            }
            let keys = self.character_keys(id, name);
            if keys
                .iter()
                .any(|key| Self::normalized_text_matches_key(&norm_text, key))
            {
                matches.insert(LoadedEntryKey::Character(id.to_string()));
            }
        }
        for entry in &self.entries {
            if entry.mode != EntryMode::Keyed {
                continue;
            }
            if entry
                .keys
                .iter()
                .any(|key| Self::normalized_text_matches_key(&norm_text, key))
            {
                matches.insert(LoadedEntryKey::Lore(entry.key.clone()));
            }
        }
        matches
    }

    pub fn record_matches_at<'a>(
        &self,
        characters: impl IntoIterator<Item = (&'a str, &'a str)>,
        text: &str,
        at_message: i64,
        loaded: &mut LoadedEntries,
    ) {
        for key in self.matching_keyed_entries(characters, text) {
            loaded.record_if_absent(key, at_message);
        }
    }

    pub fn unprompted_entries<'a>(
        &self,
        characters: impl IntoIterator<Item = (&'a str, &'a str)>,
        text: &str,
        prompted: &BTreeSet<LoadedEntryKey>,
    ) -> Vec<UnpromptedEntry> {
        let char_pairs: Vec<(&str, &str)> = characters.into_iter().collect();
        self.matching_keyed_entries(char_pairs.iter().copied(), text)
            .into_iter()
            .filter(|key| !prompted.contains(key))
            .filter_map(|key| match key {
                LoadedEntryKey::Character(id) => char_pairs
                    .iter()
                    .find(|(char_id, _)| *char_id == id)
                    .map(|(_, name)| UnpromptedEntry {
                        kind: UnpromptedEntryKind::Character,
                        key: id,
                        name: (*name).to_string(),
                    }),
                LoadedEntryKey::Lore(lore_key) => {
                    self.entry(&lore_key).map(|entry| UnpromptedEntry {
                        kind: UnpromptedEntryKind::Lore,
                        key: lore_key,
                        name: entry.name.clone(),
                    })
                }
            })
            .collect()
    }

    fn normalize_for_match(input: &str) -> String {
        let mut normalized = String::with_capacity(input.len());
        let mut pending_space = false;
        for ch in input.chars() {
            if ch.is_whitespace() {
                pending_space = !normalized.is_empty();
                continue;
            }
            if pending_space {
                normalized.push(' ');
                pending_space = false;
            }
            for lower in ch.to_lowercase() {
                normalized.push(lower);
            }
        }
        normalized
    }

    fn is_word_boundary(text: &str, start: usize, end: usize) -> bool {
        let prev_ok = text[..start]
            .chars()
            .next_back()
            .is_none_or(|ch| !ch.is_alphanumeric());
        let next_ok = text[end..]
            .chars()
            .next()
            .is_none_or(|ch| !ch.is_alphanumeric());
        prev_ok && next_ok
    }
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum LoadedEntryKey {
    Character(String),
    Lore(String),
}

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct LoadedEntries(BTreeMap<LoadedEntryKey, i64>);

impl LoadedEntries {
    pub fn none() -> &'static Self {
        static NONE: LoadedEntries = LoadedEntries(BTreeMap::new());
        &NONE
    }

    pub fn empty_held() -> &'static BTreeSet<LoadedEntryKey> {
        static EMPTY: BTreeSet<LoadedEntryKey> = BTreeSet::new();
        &EMPTY
    }

    pub fn new() -> Self {
        Self::default()
    }

    pub fn keys(&self) -> impl Iterator<Item = &LoadedEntryKey> {
        self.0.keys()
    }

    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    pub fn len(&self) -> usize {
        self.0.len()
    }

    pub fn get(&self, key: &LoadedEntryKey) -> Option<i64> {
        self.0.get(key).copied()
    }

    pub fn contains_key(&self, key: &LoadedEntryKey) -> bool {
        self.0.contains_key(key)
    }

    pub fn iter(&self) -> impl Iterator<Item = (&LoadedEntryKey, &i64)> {
        self.0.iter()
    }

    pub fn record_if_absent(&mut self, key: LoadedEntryKey, at_message: i64) {
        self.0.entry(key).or_insert(at_message);
    }

    pub fn set_anchor(&mut self, key: LoadedEntryKey, at_message: i64) {
        self.0.insert(key, at_message);
    }

    pub fn entries_at(&self, message_id: i64) -> Vec<&LoadedEntryKey> {
        self.0
            .iter()
            .filter_map(|(key, &at)| (at == message_id).then_some(key))
            .collect()
    }
}

#[derive(Default, Serialize, Deserialize)]
struct SerializedLoadedEntries {
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    characters: BTreeMap<String, i64>,
    #[serde(default, skip_serializing_if = "BTreeMap::is_empty")]
    lore: BTreeMap<String, i64>,
}

impl Serialize for LoadedEntries {
    fn serialize<S>(&self, serializer: S) -> Result<S::Ok, S::Error>
    where
        S: Serializer,
    {
        let mut wire = SerializedLoadedEntries::default();
        for (key, &at_message) in &self.0 {
            match key {
                LoadedEntryKey::Character(id) => {
                    wire.characters.insert(id.clone(), at_message);
                }
                LoadedEntryKey::Lore(lore_key) => {
                    wire.lore.insert(lore_key.clone(), at_message);
                }
            }
        }
        wire.serialize(serializer)
    }
}

impl<'de> Deserialize<'de> for LoadedEntries {
    fn deserialize<D>(deserializer: D) -> Result<Self, D::Error>
    where
        D: Deserializer<'de>,
    {
        let wire = SerializedLoadedEntries::deserialize(deserializer)?;
        let mut entries = BTreeMap::new();
        for (id, at_message) in wire.characters {
            entries.insert(LoadedEntryKey::Character(id), at_message);
        }
        for (key, at_message) in wire.lore {
            entries.insert(LoadedEntryKey::Lore(key), at_message);
        }
        Ok(Self(entries))
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct LoreCharacter {
    pub id: String,
    pub name: String,
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum UnpromptedEntryKind {
    Character,
    Lore,
}

impl UnpromptedEntryKind {
    pub const fn as_str(self) -> &'static str {
        match self {
            Self::Character => "character",
            Self::Lore => "lore",
        }
    }

    pub const fn label(self) -> &'static str {
        match self {
            Self::Character => "Character",
            Self::Lore => "Lore",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq, PartialOrd, Ord, Hash, Serialize, Deserialize)]
pub struct UnpromptedEntry {
    pub kind: UnpromptedEntryKind,
    pub key: String,
    pub name: String,
}

/// Keyed-matching inputs resolved from the active World before a save starts.
#[derive(Debug, Clone, Default)]
pub struct LoreScanner {
    lorebook: Lorebook,
    characters: Vec<LoreCharacter>,
}

impl LoreScanner {
    pub fn new(lorebook: Lorebook, characters: Vec<LoreCharacter>) -> Self {
        Self {
            lorebook,
            characters,
        }
    }

    pub fn record_matches_at(&self, text: &str, at_message: i64, loaded: &mut LoadedEntries) {
        if !text.trim().is_empty() {
            let pairs = self
                .characters
                .iter()
                .map(|character| (character.id.as_str(), character.name.as_str()));
            self.lorebook
                .record_matches_at(pairs, text, at_message, loaded);
        }
    }
}
