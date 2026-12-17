//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::collections::BTreeSet;
use std::num::NonZeroUsize;

use crate::error::EngineError;
use crate::domain::model::character::PersonaCard;
use crate::domain::model::history_cut::HistoryCut;
use crate::domain::model::lorebook::{EntryMode, LoadedEntries, LoadedEntryKey};
use crate::domain::model::map::Room;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::message_types::{StoryRow, MessageType};
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;
use crate::application::prompting::token_budget::{
    estimate_tokens, message_tokens, TokenBudget, CHARS_PER_TOKEN, MESSAGE_OVERHEAD_TOKENS,
};
use crate::application::prompting::builders::sections::{
    always_on_character_ids, build_post_history_prompt, build_system_prompt, render_authors_note,
    render_character_card_with_partners, render_characters_present_names, render_loaded_lore_block,
    render_memory_entry, render_named_description_layer, render_non_blank_layer,
    render_persona_block, render_persona_extras_block, render_world_knowledge_layers,
    sanitize_for_prompt, WorldKnowledgeLayers, LAYER_SEPARATOR, LOADED_LORE_ADDED_HEADER,
    LOADED_LORE_POST_CUT_HEADER,
};
use crate::application::prompting::builders::story_memory::{render_story_memory_fit, MemorySpace};
use crate::application::prompting::types::{CharacterContext, RewriteBlock};
use crate::domain::model::rewrite::{ChatLine, DraftOf};

#[derive(Debug, Clone, PartialEq)]
pub struct AssembledPrompt {
    pub parts: Vec<PromptPart>,
    pub max_tokens: u32,
    pub prompted_entries: BTreeSet<LoadedEntryKey>,
}

#[derive(Debug, Clone)]
pub struct PromptContext<'a> {
    pub world: &'a WorldCard,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: &'a Room,
    pub characters: CharacterContext<'a>,
    pub persona: &'a PersonaCard,
    pub user_message: &'a str,
    pub history: &'a [StoryRow],
    pub template_vars: TemplateVars,
    pub guide: Option<String>,
    /// When true, the impersonate preset supplies the Persona's profile and scene instructions.
    pub impersonate: bool,
    pub memory_entries: &'a MemoryEntries,
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub authors_note: &'a str,
    pub rewrite: Option<RewriteBlock<'a>>,
}

#[derive(Default)]
pub struct PromptAssembler;

/// Must come from the same prompt inputs as the `assemble` call, except `memory_entries`.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReservedCut {
    cut: HistoryCut,
    entry_tokens: Vec<usize>,
    memory_space: MemorySpace,
}

impl ReservedCut {
    pub fn cut(&self) -> &HistoryCut {
        &self.cut
    }

    pub fn entry_tokens(&self) -> &[usize] {
        &self.entry_tokens
    }
}

impl PromptAssembler {
    pub fn assemble(
        &self,
        context: &PromptContext,
        preset: &PromptPreset,
        global_rules: &[String],
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<AssembledPrompt, EngineError> {
        let (parts, max_tokens, prompted_entries) =
            Self::renderer(context, preset, global_rules).render_and_fit(budget, reserved)?;
        Ok(AssembledPrompt {
            parts,
            max_tokens,
            prompted_entries,
        })
    }

    pub fn reserve_cut(
        &self,
        context: &PromptContext,
        preset: &PromptPreset,
        global_rules: &[String],
        budget: TokenBudget,
    ) -> ReservedCut {
        Self::renderer(context, preset, global_rules).reserve_cut(budget)
    }

    fn renderer<'a>(
        context: &'a PromptContext<'a>,
        preset: &PromptPreset,
        global_rules: &[String],
    ) -> LayerRenderer<'a> {
        let template_vars = context
            .template_vars
            .clone()
            .with_perspective_and_tense(context.narrative_perspective, context.narrative_tense)
            .with_response_length(preset.response_length.unwrap_or_default());

        let system_prompt = build_system_prompt(preset, global_rules, &template_vars);
        let post_history_prompt = build_post_history_prompt(preset, &template_vars);
        let world_knowledge = render_world_knowledge_layers(
            context.world,
            context.characters.all_characters,
            context.loaded_entries,
            &template_vars,
        );
        let always_on_ids =
            always_on_character_ids(context.characters.all_characters, &context.world.lorebook);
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

        LayerRenderer {
            world: context.world,
            room: context.room,
            characters: context.characters,
            persona: context.persona,
            user_message: context.user_message,
            history: context.history,
            system_prompt,
            post_history_prompt,
            template_vars,
            guide: context.guide.as_deref(),
            impersonate: context.impersonate,
            memory_entries: context.memory_entries,
            loaded_entries: context.loaded_entries,
            held_by_repeating_triggers: context.held_by_repeating_triggers,
            authors_note: context.authors_note,
            rewrite: context.rewrite,
            world_knowledge,
            always_on_ids,
            opening_matches,
            steering_matches,
            history_matches,
            memory_entry_matches,
        }
    }
}

impl<'a> PromptContext<'a> {
    #[allow(clippy::too_many_arguments)]
    pub fn new(
        world: &'a WorldCard,
        narrative_perspective: NarrativePerspective,
        narrative_tense: NarrativeTense,
        room: &'a Room,
        characters: CharacterContext<'a>,
        persona: &'a PersonaCard,
        user_message: &'a str,
        history: &'a [StoryRow],
    ) -> PromptContext<'a> {
        PromptContext {
            world,
            narrative_perspective,
            narrative_tense,
            room,
            characters,
            persona,
            user_message,
            history,
            template_vars: TemplateVars::from_persona(persona),
            guide: None,
            impersonate: false,
            memory_entries: MemoryEntries::none(),
            loaded_entries: LoadedEntries::none(),
            held_by_repeating_triggers: LoadedEntries::empty_held(),
            authors_note: "",
            rewrite: None,
        }
    }

    pub fn with_loaded_entries(mut self, loaded_entries: &'a LoadedEntries) -> Self {
        self.loaded_entries = loaded_entries;
        self
    }

    pub fn with_held_by_repeating_triggers(mut self, held: &'a BTreeSet<LoadedEntryKey>) -> Self {
        self.held_by_repeating_triggers = held;
        self
    }

    pub fn with_rewrite(mut self, rewrite: RewriteBlock<'a>) -> Self {
        self.rewrite = Some(rewrite);
        self
    }

    pub fn with_memory_entries(mut self, memory_entries: &'a MemoryEntries) -> Self {
        self.memory_entries = memory_entries;
        self
    }

    pub fn with_authors_note(mut self, authors_note: &'a str) -> Self {
        self.authors_note = authors_note;
        self
    }

    pub fn with_guide(mut self, guide: Option<String>) -> Self {
        self.guide = guide;
        self
    }

    pub fn with_impersonate(mut self, impersonate: bool) -> Self {
        self.impersonate = impersonate;
        if impersonate {
            self.guide = None;
        }
        self
    }
}

struct LayerRenderer<'a> {
    world: &'a WorldCard,
    room: &'a Room,
    characters: CharacterContext<'a>,
    persona: &'a crate::domain::model::character::PersonaCard,
    user_message: &'a str,
    history: &'a [StoryRow],
    system_prompt: String,
    post_history_prompt: String,
    template_vars: TemplateVars,
    guide: Option<&'a str>,
    impersonate: bool,
    memory_entries: &'a MemoryEntries,
    loaded_entries: &'a LoadedEntries,
    held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    authors_note: &'a str,
    rewrite: Option<RewriteBlock<'a>>,
    world_knowledge: WorldKnowledgeLayers,
    always_on_ids: BTreeSet<String>,
    opening_matches: BTreeSet<LoadedEntryKey>,
    steering_matches: BTreeSet<LoadedEntryKey>,
    history_matches: Vec<BTreeSet<LoadedEntryKey>>,
    memory_entry_matches: Vec<BTreeSet<LoadedEntryKey>>,
}

struct LorePlacements {
    before_zero: Vec<LoadedEntryKey>,
    per_kept: Vec<Vec<LoadedEntryKey>>,
}

const HISTORY_OPEN: &str = "<ConversationHistory>\n";
const HISTORY_CLOSE: &str = "\n</ConversationHistory>";
const LAST_MESSAGE_OPEN: &str = "<LastMessage>\n";
const LAST_MESSAGE_CLOSE: &str = "\n</LastMessage>";
/// Before-history user part plus worst-case separate after-history part (which joins a trailing user entry).
const FIXED_USER_PARTS: usize = 2;

impl<'a> LayerRenderer<'a> {
    fn render_and_fit(
        &self,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<(Vec<PromptPart>, u32, BTreeSet<LoadedEntryKey>), EngineError> {
        let system = self.render_system_layer();
        let system_tokens = message_tokens(&system);
        let entries = self.render_history_entries();
        let (parts, prompted_entries) = self.render_prompt_inner(
            &system,
            &entries,
            reserved.cut.kept_from(),
            reserved.memory_space,
            false,
        );

        let tokens_after_system = Self::tokens_after_system(&parts);
        let max_tokens = budget.response_tokens(system_tokens, tokens_after_system)?;
        Ok((parts, max_tokens, prompted_entries))
    }

    fn reserve_cut(&self, budget: TokenBudget) -> ReservedCut {
        let system = self.render_system_layer();
        let system_tokens = message_tokens(&system);
        let entries = self.render_history_entries();
        self.cut_of(&system, &entries, budget, system_tokens)
    }

    fn render_history_entries(&self) -> Vec<PromptPart> {
        self.history
            .iter()
            .map(|e| self.render_history_entry(e))
            .collect()
    }

    fn cut_of(
        &self,
        system: &str,
        entries: &[PromptPart],
        budget: TokenBudget,
        system_tokens: usize,
    ) -> ReservedCut {
        let unreserved_space = budget.history_space(system_tokens, self.fixed_tokens());
        let unreserved =
            self.cut_with_reserve(system, entries, budget, system_tokens, MemorySpace::NoBlock);
        // With nothing dropped the history starts at the first Message, so the hold-back
        // keeps every entry out, even one written ahead, and a block would only repeat
        // the opening.
        if unreserved.cut.blocks().is_empty() {
            return unreserved;
        }
        // Half: a large window leaves the history its full size, and a small window
        // splits the room, so the history never drops to zero.
        let reserve = MemorySpace::of(unreserved_space / 2);
        self.cut_with_reserve(system, entries, budget, system_tokens, reserve)
    }

    /// The history keeps priority: the block gets only the room the kept history leaves,
    /// up to `reserve`.
    fn cut_with_reserve(
        &self,
        system: &str,
        entries: &[PromptPart],
        budget: TokenBudget,
        system_tokens: usize,
        reserve: MemorySpace,
    ) -> ReservedCut {
        let entry_tokens: Vec<usize> = entries.iter().map(|e| message_tokens(&e.text)).collect();
        let space = budget.history_space(system_tokens, self.fixed_tokens() + reserve.tokens());
        let mut cut = HistoryCut::of(&entry_tokens, space);

        // A part outside the space (a long Player Input) can still pass the input limit. The
        // guard never counts the cut with every Message dropped: its truncation marker can
        // outweigh one short Message, and the search needs each Message to add.
        let guard_memory_space = match reserve {
            MemorySpace::NoBlock => MemorySpace::NoBlock,
            // One token is less than any entry: the block renders with the opening alone.
            MemorySpace::Block(_) => MemorySpace::Block(NonZeroUsize::MIN),
        };
        let allowed_tokens = budget.input_limit().saturating_sub(system_tokens);
        cut.drop_until_fits(|kept_from| {
            let parts = self.render_prompt(system, entries, kept_from, guard_memory_space);
            Self::tokens_after_system(&parts) <= allowed_tokens
        });
        // Counted in the whole tokens of each part, as the input limit counts them,
        // so the rounding of a part cannot push the list over the limit.
        let room_tokens = budget.input_limit().saturating_sub(
            system_tokens
                + Self::tokens_after_system(
                    &self
                        .render_prompt_inner(
                            system,
                            entries,
                            cut.kept_from(),
                            MemorySpace::NoBlock,
                            reserve != MemorySpace::NoBlock,
                        )
                        .0,
                ),
        );
        ReservedCut {
            cut,
            entry_tokens,
            memory_space: reserve.at_most(room_tokens),
        }
    }

    fn tokens_after_system(parts: &[PromptPart]) -> usize {
        parts
            .iter()
            .skip(1)
            .map(|part| message_tokens(&part.text))
            .sum()
    }

    /// The Player Input and the Guide stay out of it: a new Input changes them.
    fn fixed_tokens(&self) -> usize {
        let tags = format!("{HISTORY_OPEN}{HISTORY_CLOSE}{LAST_MESSAGE_OPEN}{LAST_MESSAGE_CLOSE}");
        let mut after = self.fixed_after_layers();
        after.push(self.world_knowledge.closing_line.to_string());
        estimate_tokens(&Self::join_layers(self.before_layers()))
            + estimate_tokens(&Self::join_layers(after))
            + estimate_tokens(&tags)
            + FIXED_USER_PARTS * MESSAGE_OVERHEAD_TOKENS
    }

    fn render_prompt(
        &self,
        system: &str,
        entries: &[PromptPart],
        kept_from: usize,
        memory_space: MemorySpace,
    ) -> Vec<PromptPart> {
        self.render_prompt_inner(system, entries, kept_from, memory_space, false)
            .0
    }

    fn render_prompt_inner(
        &self,
        system: &str,
        entries: &[PromptPart],
        kept_from: usize,
        memory_space: MemorySpace,
        exclude_persistent_post_cut_from_kept: bool,
    ) -> (Vec<PromptPart>, BTreeSet<LoadedEntryKey>) {
        let kept = entries.get(kept_from..).unwrap_or_default();
        let first_kept = self.history.get(kept_from).map(|row| row.id);
        let (story_memory, post_cut_lore, handled_before_kept) = self
            .build_story_memory_and_post_cut(
                kept_from,
                first_kept,
                memory_space,
                exclude_persistent_post_cut_from_kept,
            );
        let placements = self.resolve_lore_placements(kept_from, first_kept, &handled_before_kept);

        let mut visible_partners = self.always_on_ids.clone();
        let mut before = self.before_layers();
        if !placements.before_zero.is_empty() {
            Self::extend_visible_partners(&mut visible_partners, &placements.before_zero);
            before.push(render_loaded_lore_block(
                self.world,
                self.characters.all_characters,
                &placements.before_zero,
                &visible_partners,
                LOADED_LORE_ADDED_HEADER,
                &self.template_vars,
            ));
        }
        before.push(story_memory);
        if !handled_before_kept.is_empty() {
            Self::extend_visible_partners(&mut visible_partners, &handled_before_kept);
        }
        if !post_cut_lore.is_empty() {
            before.push(post_cut_lore);
        }
        if kept.is_empty() {
            before.push(Self::empty_history_layer(entries.is_empty()));
        }

        let per_kept_blocks =
            self.render_per_kept_blocks(&placements.per_kept, &mut visible_partners);
        let mut prompted_entries: BTreeSet<LoadedEntryKey> = placements
            .before_zero
            .iter()
            .chain(handled_before_kept.iter())
            .chain(placements.per_kept.iter().flat_map(|keys| keys.iter()))
            .filter(|key| self.renders_keyed_entry(key))
            .cloned()
            .collect();
        let mut parts = vec![
            PromptPart::system(system),
            PromptPart::user(Self::join_layers(before)),
        ];
        Self::append_wrapped_kept(&mut parts, Self::wrap_history(kept), per_kept_blocks);
        let after = Self::join_layers(self.after_layers(kept.last()));
        if after.is_empty() {
            return (parts, std::mem::take(&mut prompted_entries));
        }
        // Avoids two consecutive user messages.
        match parts.last_mut() {
            Some(last) if last.role == PromptRole::User => {
                last.text = format!("{}\n\n{after}", last.text);
            }
            _ => parts.push(PromptPart::user(after)),
        }
        (parts, prompted_entries)
    }

    fn renders_keyed_entry(&self, key: &LoadedEntryKey) -> bool {
        match key {
            LoadedEntryKey::Character(id) => {
                self.is_keyed_entry(key)
                    && self.characters.all_characters.iter().any(|c| c.id == *id)
            }
            LoadedEntryKey::Lore(_) => self.is_keyed_entry(key),
        }
    }

    fn build_story_memory_and_post_cut(
        &self,
        kept_from: usize,
        first_kept: Option<u64>,
        memory_space: MemorySpace,
        exclude_persistent_post_cut_from_kept: bool,
    ) -> (String, String, BTreeSet<LoadedEntryKey>) {
        if kept_from == 0 {
            let shown = self.memory_entries.shown_before(first_kept);
            let (mem, _, _) =
                render_story_memory_fit(self.history, &shown, memory_space, |_| (String::new(), 0));
            return (mem, String::new(), BTreeSet::new());
        }
        let shown = self.memory_entries.shown_before(first_kept);
        let shown_indices: Vec<usize> = self
            .memory_entries
            .entries()
            .iter()
            .enumerate()
            .filter(|(_, entry)| first_kept.is_none_or(|fk| entry.from < fk))
            .map(|(idx, _)| idx)
            .collect();
        if memory_space == MemorySpace::NoBlock {
            let excluded = if exclude_persistent_post_cut_from_kept {
                self.post_cut_keys(first_kept, &[])
            } else {
                BTreeSet::new()
            };
            return (String::new(), String::new(), excluded);
        }
        let persistent_keys = self.post_cut_keys(first_kept, &[]);
        let base_placements = self.resolve_lore_placements(kept_from, first_kept, &persistent_keys);
        let mut base_partners_before_kept = self.always_on_ids.clone();
        Self::extend_visible_partners(&mut base_partners_before_kept, &base_placements.before_zero);
        Self::extend_visible_partners(&mut base_partners_before_kept, &persistent_keys);

        let (story_memory, post_cut_lore, chosen_dropped) =
            render_story_memory_fit(self.history, &shown, memory_space, |dropped| {
                let keys = self.post_cut_keys(first_kept, &shown_indices[dropped..]);
                let mut partners = self.always_on_ids.clone();
                Self::extend_visible_partners(&mut partners, &keys);
                let block = render_loaded_lore_block(
                    self.world,
                    self.characters.all_characters,
                    &keys,
                    &partners,
                    LOADED_LORE_POST_CUT_HEADER,
                    &self.template_vars,
                );
                let extra_tokens = self.extra_partner_delta_tokens(
                    &base_placements,
                    &base_partners_before_kept,
                    &persistent_keys,
                    &keys,
                );
                (block, extra_tokens)
            });
        let chosen_keys = self.post_cut_keys(first_kept, &shown_indices[chosen_dropped..]);
        (story_memory, post_cut_lore, chosen_keys)
    }

    fn extra_partner_delta_tokens(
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
        let Some(character) = self.characters.all_characters.iter().find(|c| c.id == *id) else {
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
            self.characters.all_characters,
            Some(with_candidate_partners),
            &self.template_vars,
        )
        .chars()
        .count();
        let base_len = render_character_card_with_partners(
            character,
            self.characters.all_characters,
            Some(base_partners),
            &self.template_vars,
        )
        .chars()
        .count();
        with_len.saturating_sub(base_len)
    }

    fn post_cut_keys(
        &self,
        first_kept: Option<u64>,
        visible_memory_indices: &[usize],
    ) -> BTreeSet<LoadedEntryKey> {
        let mut keys = BTreeSet::new();
        for key in self.loaded_entries.keys() {
            let Some(at_message) = self.loaded_entries.get(key) else {
                continue;
            };
            if !self.is_keyed_entry(key) || first_kept.is_some_and(|fk| at_message >= fk as i64) {
                continue;
            }
            let in_memory = visible_memory_indices
                .iter()
                .any(|&idx| self.memory_entry_matches[idx].contains(key));
            if self.opening_matches.contains(key)
                || self.held_by_repeating_triggers.contains(key)
                || in_memory
            {
                keys.insert(key.clone());
            }
        }
        keys
    }

    fn resolve_lore_placements(
        &self,
        kept_from: usize,
        first_kept: Option<u64>,
        handled_before_kept: &BTreeSet<LoadedEntryKey>,
    ) -> LorePlacements {
        let kept_rows = &self.history[kept_from..];
        let mut before_zero = Vec::new();
        let mut per_kept = vec![Vec::new(); kept_rows.len()];
        for key in self.loaded_entries.keys() {
            let Some(at_message) = self.loaded_entries.get(key) else {
                continue;
            };
            if !self.is_keyed_entry(key) || handled_before_kept.contains(key) {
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
                before_zero.push(key.clone());
                continue;
            }
            if let Some(pos) = (0..kept_rows.len())
                .find(|&pos| self.history_matches[kept_from + pos].contains(key))
            {
                per_kept[pos].push(key.clone());
                continue;
            }
            if self.steering_matches.contains(key) && !kept_rows.is_empty() {
                per_kept[kept_rows.len() - 1].push(key.clone());
            }
        }
        LorePlacements {
            before_zero,
            per_kept,
        }
    }

    fn render_per_kept_blocks(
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
                    self.characters.all_characters,
                    keys,
                    visible_partners,
                    LOADED_LORE_ADDED_HEADER,
                    &self.template_vars,
                )
            })
            .collect()
    }

    fn append_wrapped_kept(
        parts: &mut Vec<PromptPart>,
        wrapped: Vec<PromptPart>,
        per_kept_blocks: Vec<String>,
    ) {
        let mut pending_lore: Option<String> = None;
        for (mut part, lore) in wrapped.into_iter().zip(per_kept_blocks) {
            if let Some(pending) = pending_lore.take() {
                if part.role == PromptRole::User {
                    part.text = format!("{pending}\n\n{}", part.text);
                } else {
                    parts.push(PromptPart::user(pending));
                }
            }
            if !lore.is_empty() && part.role == PromptRole::User {
                part.text = format!("{}\n\n{lore}", part.text);
            } else if !lore.is_empty() {
                pending_lore = Some(lore);
            }
            parts.push(part);
        }
        if let Some(pending) = pending_lore {
            parts.push(PromptPart::user(pending));
        }
    }

    fn is_keyed_entry(&self, key: &LoadedEntryKey) -> bool {
        match key {
            LoadedEntryKey::Character(id) => self.world.lorebook.is_character_keyed(id),
            LoadedEntryKey::Lore(lore_key) => self
                .world
                .lorebook
                .entry(lore_key)
                .is_some_and(|entry| entry.mode == EntryMode::Keyed),
        }
    }

    fn extend_visible_partners<'k>(
        visible_partners: &mut BTreeSet<String>,
        keys: impl IntoIterator<Item = &'k LoadedEntryKey>,
    ) {
        for key in keys {
            if let LoadedEntryKey::Character(id) = key {
                visible_partners.insert(id.clone());
            }
        }
    }

    fn before_layers(&self) -> Vec<String> {
        vec![
            self.render_character_cards_layer(),
            self.render_persona_layer(),
            self.render_world_info_layer(),
        ]
    }

    fn fixed_after_layers(&self) -> Vec<String> {
        vec![
            self.render_game_state_layer(),
            self.render_characters_present_layer(),
            self.render_authors_note_layer(),
            self.post_history_prompt.clone(),
        ]
    }

    fn after_layers(&self, last_kept: Option<&PromptPart>) -> Vec<String> {
        if let Some(rewrite) = &self.rewrite {
            let mut layers = self.fixed_after_layers();
            layers.push(self.world_knowledge.closing_line.to_string());
            layers.push(self.render_rewrite_layer(rewrite));
            return layers;
        }
        let input_in_history = last_kept.is_some_and(|entry| {
            entry.role == PromptRole::User && entry.text.trim() == self.user_message.trim()
        });
        let mut layers = self.fixed_after_layers();
        if !input_in_history {
            layers.push(self.render_user_layer());
        }
        layers.push(self.render_guide_layer());
        layers.push(self.world_knowledge.closing_line.to_string());
        layers
    }

    fn wrap_history(kept: &[PromptPart]) -> Vec<PromptPart> {
        let mut messages = kept.to_vec();
        let Some(last) = messages.len().checked_sub(1) else {
            return messages;
        };
        if last > 0 {
            messages[0].text = format!("{HISTORY_OPEN}{}", messages[0].text);
            messages[last - 1].text = format!("{}{HISTORY_CLOSE}", messages[last - 1].text);
        }
        messages[last].text = format!(
            "{LAST_MESSAGE_OPEN}{}{LAST_MESSAGE_CLOSE}",
            messages[last].text
        );
        messages
    }

    fn join_layers(layers: impl IntoIterator<Item = String>) -> String {
        layers
            .into_iter()
            .filter(|s| !s.is_empty())
            .collect::<Vec<_>>()
            .join(LAYER_SEPARATOR)
            .trim_end()
            .to_string()
    }

    fn render_system_layer(&self) -> String {
        self.system_prompt.clone()
    }

    fn render_game_state_layer(&self) -> String {
        if self.room.description.trim().is_empty() {
            return format!(
                "<GameState>\nCurrent Room: {}\n</GameState>\n",
                self.room.name
            );
        }
        self.render_named_description_layer(
            "GameState",
            "Current Room",
            &self.room.name,
            &self.room.description,
        )
    }

    fn render_named_description_layer(
        &self,
        tag: &'static str,
        label: &str,
        name: &str,
        description: &str,
    ) -> String {
        render_named_description_layer(tag, label, name, description, &self.template_vars)
    }

    fn render_character_cards_layer(&self) -> String {
        self.world_knowledge.character_cards.clone()
    }

    fn render_characters_present_layer(&self) -> String {
        render_characters_present_names(self.characters.characters_present)
    }

    fn render_authors_note_layer(&self) -> String {
        render_authors_note(self.authors_note, &self.template_vars)
    }

    fn render_persona_layer(&self) -> String {
        if !self.impersonate {
            return render_persona_block(self.persona, &self.template_vars);
        }
        render_persona_extras_block(self.persona, &self.template_vars)
    }

    fn render_world_info_layer(&self) -> String {
        self.world_knowledge.world_lore.clone()
    }

    fn render_history_entry(&self, entry: &StoryRow) -> PromptPart {
        let role = match entry.message_type {
            MessageType::Narration => PromptRole::Assistant,
            MessageType::Input => PromptRole::User,
            MessageType::System => PromptRole::System,
        };
        PromptPart {
            role,
            text: entry.text.clone(),
        }
    }

    fn empty_history_layer(no_history_yet: bool) -> String {
        let body = if no_history_yet {
            "(No history yet - this is the start of the conversation)"
        } else {
            "(History truncated to fit context window)"
        };
        format!("{HISTORY_OPEN}{body}{HISTORY_CLOSE}\n")
    }

    fn render_user_layer(&self) -> String {
        let sanitized = sanitize_for_prompt(self.user_message);
        render_non_blank_layer("<PlayerInput>", "", &sanitized, "</PlayerInput>")
    }

    fn render_rewrite_layer(&self, rewrite: &RewriteBlock) -> String {
        let message = match rewrite.of {
            DraftOf::Narration => "a Narration",
            DraftOf::Input => "an Input of {{user}}, written as {{user}}",
        };
        let task = self.template_vars.render(&format!(
            "Write a new text of the last Message of the story. That Message is {message}. \
             Keep what happens in it. Change only what the request asks for, and keep the rest \
             word for word. A request about the whole text, such as a new tone or style, may \
             change every sentence."
        ));
        let chat = rewrite
            .chat
            .iter()
            .map(|line| match line {
                ChatLine::Request(text) => {
                    format!("<Request>{}</Request>", sanitize_for_prompt(text))
                }
                ChatLine::Draft(text) => format!("<Draft>{text}</Draft>"),
            })
            .collect::<Vec<_>>()
            .join("\n");
        format!(
            "<Rewrite>\n{task}\n<CurrentText>\n{}\n</CurrentText>\n<Chat>\n{chat}\n</Chat>\n\
             Follow the last Request. If a Draft comes before it, revise that Draft. Answer with \
             the new text only, with no title and no comment.\n</Rewrite>\n",
            rewrite.current_text
        )
    }

    fn render_guide_layer(&self) -> String {
        render_non_blank_layer(
            "<Guide>",
            "Take the following into special consideration for your next message: ",
            self.guide.unwrap_or_default().trim(),
            "</Guide>",
        )
    }
}
