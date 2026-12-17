//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::collections::BTreeSet;

use crate::application::prompting::builders::sections::{
    render_character_card_with_partners, render_loaded_lore_block, render_memory_entry,
    LOADED_LORE_ADDED_HEADER,
};
use crate::application::prompting::token_budget::CHARS_PER_TOKEN;
use crate::application::prompting::PromptContext;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;

pub(crate) struct LorePlacements {
    pub at_opening: Vec<LoadedEntryKey>,
    pub per_kept: Vec<Vec<LoadedEntryKey>>,
}

pub(crate) struct LoreScan {
    opening_matches: BTreeSet<LoadedEntryKey>,
    steering_matches: BTreeSet<LoadedEntryKey>,
    history_matches: Vec<BTreeSet<LoadedEntryKey>>,
    memory_entry_matches: Vec<BTreeSet<LoadedEntryKey>>,
}

impl LoreScan {
    pub(crate) fn of(context: &PromptContext<'_>) -> Self {
        let char_pairs: Vec<(&str, &str)> = context
            .characters
            .all_characters
            .iter()
            .map(|c| (c.id.as_str(), c.sheet.name.as_str()))
            .collect();
        let scan_text = |text: &str| {
            context
                .world
                .lorebook
                .matching_keyed_entries(char_pairs.iter().copied(), text)
        };
        let history_matches: Vec<BTreeSet<LoadedEntryKey>> = context
            .history
            .iter()
            .map(|row| scan_text(&row.text))
            .collect();
        let opening_matches = history_matches.first().cloned().unwrap_or_default();
        let steering_matches = match (
            context.guide.as_deref(),
            context.impersonate && context.rewrite.is_none(),
        ) {
            (Some(guide), _) => scan_text(guide),
            (None, true) if !context.user_message.is_empty() => scan_text(context.user_message),
            _ => BTreeSet::new(),
        };
        let memory_entry_matches = context
            .memory_entries
            .entries()
            .iter()
            .map(|entry| scan_text(&render_memory_entry(entry)))
            .collect();
        Self {
            opening_matches,
            steering_matches,
            history_matches,
            memory_entry_matches,
        }
    }
}

pub(crate) struct LorePlacer<'a> {
    pub world: &'a WorldCard,
    pub all_characters: &'a [CharacterCard],
    pub history: &'a [StoryRow],
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub template_vars: &'a TemplateVars,
    pub scan: &'a LoreScan,
}

impl LorePlacer<'_> {
    pub(crate) fn renders_keyed_entry(&self, key: &LoadedEntryKey) -> bool {
        match key {
            LoadedEntryKey::Character(id) => {
                self.world.lorebook.is_keyed_entry(key)
                    && self.all_characters.iter().any(|c| c.id == *id)
            }
            LoadedEntryKey::Lore(_) => self.world.lorebook.is_keyed_entry(key),
        }
    }

    pub(crate) fn extra_partner_delta_tokens(
        &self,
        base_placements: &LorePlacements,
        base_partners_before_kept: &BTreeSet<String>,
        persistent_keys: &BTreeSet<LoadedEntryKey>,
        candidate_keys: &BTreeSet<LoadedEntryKey>,
    ) -> usize {
        let extra_char_ids: BTreeSet<&str> = candidate_keys
            .iter()
            .filter(|key| !persistent_keys.contains(*key))
            .filter_map(|key| match key {
                LoadedEntryKey::Character(id) => Some(id.as_str()),
                LoadedEntryKey::Lore(_) => None,
            })
            .collect();
        if extra_char_ids.is_empty() {
            return 0;
        }
        let mut base_partners = base_partners_before_kept.clone();
        let mut with_candidate_partners = base_partners_before_kept.clone();
        Self::extend_visible_partners(&mut with_candidate_partners, candidate_keys);
        let mut extra_tokens = 0;
        for keys in &base_placements.per_kept {
            Self::extend_visible_partners(&mut base_partners, keys);
            Self::extend_visible_partners(&mut with_candidate_partners, keys);
            let pos_delta_chars: usize = keys
                .iter()
                .filter(|key| !candidate_keys.contains(*key))
                .map(|key| {
                    self.card_partner_delta_chars(
                        key,
                        &extra_char_ids,
                        &base_partners,
                        &with_candidate_partners,
                    )
                })
                .sum();
            if pos_delta_chars > 0 {
                extra_tokens += pos_delta_chars.div_ceil(CHARS_PER_TOKEN);
            }
        }
        extra_tokens
    }

    fn card_partner_delta_chars(
        &self,
        key: &LoadedEntryKey,
        extra_char_ids: &BTreeSet<&str>,
        base_partners: &BTreeSet<String>,
        with_candidate_partners: &BTreeSet<String>,
    ) -> usize {
        let LoadedEntryKey::Character(id) = key else {
            return 0;
        };
        let Some(character) = self.all_characters.iter().find(|c| c.id == *id) else {
            return 0;
        };
        if !character
            .relationships
            .iter()
            .any(|rel| extra_char_ids.contains(rel.with.as_str()))
        {
            return 0;
        }
        let with_len = render_character_card_with_partners(
            character,
            self.all_characters,
            Some(with_candidate_partners),
            self.template_vars,
        )
        .chars()
        .count();
        let base_len = render_character_card_with_partners(
            character,
            self.all_characters,
            Some(base_partners),
            self.template_vars,
        )
        .chars()
        .count();
        with_len.saturating_sub(base_len)
    }

    pub(crate) fn post_cut_keys(
        &self,
        first_kept: Option<u64>,
        visible_memory_indices: &[usize],
    ) -> BTreeSet<LoadedEntryKey> {
        let mut keys = BTreeSet::new();
        for key in self.loaded_entries.keys() {
            let Some(at_message) = self.loaded_entries.get(key) else {
                continue;
            };
            if !self.world.lorebook.is_keyed_entry(key)
                || first_kept.is_some_and(|fk| at_message >= fk as i64)
            {
                continue;
            }
            let in_memory = visible_memory_indices
                .iter()
                .any(|&idx| self.scan.memory_entry_matches[idx].contains(key));
            if self.scan.opening_matches.contains(key)
                || self.held_by_repeating_triggers.contains(key)
                || in_memory
            {
                keys.insert(key.clone());
            }
        }
        keys
    }

    pub(crate) fn resolve_lore_placements(
        &self,
        kept_from: usize,
        first_kept: Option<u64>,
        handled_before_kept: &BTreeSet<LoadedEntryKey>,
    ) -> LorePlacements {
        let kept_rows = &self.history[kept_from..];
        let mut at_opening = Vec::new();
        let mut per_kept = vec![Vec::new(); kept_rows.len()];
        for key in self.loaded_entries.keys() {
            let Some(at_message) = self.loaded_entries.get(key) else {
                continue;
            };
            if !self.world.lorebook.is_keyed_entry(key) || handled_before_kept.contains(key) {
                continue;
            }
            if first_kept.is_some_and(|fk| at_message >= fk as i64) {
                let target = kept_rows
                    .iter()
                    .position(|row| row.id as i64 >= at_message)
                    .or_else(|| kept_rows.len().checked_sub(1));
                if let Some(pos) = target {
                    per_kept[pos].push(key.clone());
                }
                continue;
            }
            if kept_from == 0 {
                at_opening.push(key.clone());
                continue;
            }
            if let Some(pos) = (0..kept_rows.len())
                .find(|&pos| self.scan.history_matches[kept_from + pos].contains(key))
            {
                per_kept[pos].push(key.clone());
                continue;
            }
            if self.scan.steering_matches.contains(key) && !kept_rows.is_empty() {
                per_kept[kept_rows.len() - 1].push(key.clone());
            }
        }
        LorePlacements {
            at_opening,
            per_kept,
        }
    }

    pub(crate) fn render_per_kept_blocks(
        &self,
        per_kept: &[Vec<LoadedEntryKey>],
        visible_partners: &mut BTreeSet<String>,
    ) -> Vec<String> {
        per_kept
            .iter()
            .map(|keys| {
                if keys.is_empty() {
                    return String::new();
                }
                Self::extend_visible_partners(visible_partners, keys);
                render_loaded_lore_block(
                    self.world,
                    self.all_characters,
                    keys,
                    visible_partners,
                    LOADED_LORE_ADDED_HEADER,
                    self.template_vars,
                )
            })
            .collect()
    }

    pub(crate) fn extend_visible_partners<'k>(
        visible_partners: &mut BTreeSet<String>,
        keys: impl IntoIterator<Item = &'k LoadedEntryKey>,
    ) {
        for key in keys {
            if let LoadedEntryKey::Character(id) = key {
                visible_partners.insert(id.clone());
            }
        }
    }
}
