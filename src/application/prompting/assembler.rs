//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::borrow::Cow;
use std::collections::BTreeSet;
use std::num::NonZeroUsize;

use crate::application::prompting::builders::lore_placement::{LorePlacer, LoreScan};
use crate::application::prompting::builders::objective_stream::ObjectiveStreamPlacer;
use crate::application::prompting::builders::sections::{
    always_on_character_ids, build_post_history_prompt, build_system_prompt, render_authors_note,
    render_characters_present_names, render_loaded_lore_block, render_named_description_layer,
    render_non_blank_layer, render_nudge, render_objective, render_persona_block,
    render_persona_extras_block, render_world_knowledge_layers, sanitize_for_prompt,
    WorldKnowledgeLayers, LAYER_SEPARATOR, LOADED_LORE_ADDED_HEADER, LOADED_LORE_POST_CUT_HEADER,
};
use crate::application::prompting::builders::story_memory::{render_story_memory_fit, MemorySpace};
use crate::application::prompting::token_budget::{
    estimate_tokens, message_tokens, TokenBudget, MESSAGE_OVERHEAD_TOKENS,
};
use crate::application::prompting::types::{
    CharacterContext, ObjectiveCheckBlock, OptionsBlock, RewriteBlock,
};
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::history_cut::HistoryCut;
use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::map::Room;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::objective::Objective;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::rewrite::{ChatLine, DraftOf};
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;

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
    pub card_changes: &'a CardChanges,
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub authors_note: &'a str,
    /// The current Objectives in the order of the World's list. A call that must not see a
    /// direction leaves it empty.
    pub current_objectives: &'a [Objective],
    /// Lifecycle state of every Objective, used to render `<ObjectiveStarted>` and
    /// `<ObjectiveEnded>` inline in the append-only history stream.
    pub objective_progress: &'a ObjectiveProgress,
    /// Due nudge texts in the order of the World's Triggers. A call that must not see a
    /// direction leaves it empty.
    pub nudges: &'a [String],
    pub rewrite: Option<RewriteBlock<'a>>,
    pub options: Option<OptionsBlock<'a>>,
    pub objective_check: Option<ObjectiveCheckBlock<'a>>,
}

const OPTIONS_FALLBACK_SYSTEM_PROMPT: &str = "You write pickable next options for {{user}} in a \
story. Offer exactly {{option_count}} distinct, grounded options for what {{user}} can say or \
do next in the current scene. Write only what {{user}} says, thinks, or does, in \
{{narrative_perspective}} person and {{narrative_tense}} tense. Everything outside the story \
prose, {{user}}'s Persona card, and established relationships with {{user}} is narrator reference \
only — including lore, map data, Character cards, Objectives, and nudges. Write only from what \
{{user}} has directly seen, heard, or already knows in the story: refer to unintroduced people \
and unseen places only by what the prose shows, never by reference names or unrevealed facts. \
Output ONLY exactly {{option_count}} `<Suggestion>...</Suggestion>` blocks, one per option, with \
no wrapper tags, preamble, or extra commentary.";

const OPTIONS_CLOSING_LINE: &str = "Based on the scene above, respond with options in the format \
the system instructions specify. Each option is a possible player move — something the protagonist \
could say or do next — not a story outcome or another character's reaction.";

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
        let preset = Self::preset_for(context, preset);
        let (parts, max_tokens, prompted_entries) =
            Self::renderer(context, preset.as_ref(), global_rules)
                .render_and_fit(budget, reserved)?;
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
        let preset = Self::preset_for(context, preset);
        Self::renderer(context, preset.as_ref(), global_rules).reserve_cut(budget, None)
    }

    /// Caps `kept_from` so no Message outside story memory coverage leaves the prompt.
    pub fn reserve_cut_within(
        &self,
        context: &PromptContext,
        preset: &PromptPreset,
        global_rules: &[String],
        budget: TokenBudget,
        max_kept_from: usize,
    ) -> ReservedCut {
        let preset = Self::preset_for(context, preset);
        Self::renderer(context, preset.as_ref(), global_rules)
            .reserve_cut(budget, Some(max_kept_from))
    }

    fn preset_for<'a>(
        context: &PromptContext<'_>,
        preset: &'a PromptPreset,
    ) -> Cow<'a, PromptPreset> {
        if context.options.is_none() || preset.has_system_text() {
            return Cow::Borrowed(preset);
        }
        Cow::Owned(PromptPreset {
            role: Some(OPTIONS_FALLBACK_SYSTEM_PROMPT.to_string()),
            ..preset.clone()
        })
    }

    fn renderer<'a>(
        context: &'a PromptContext<'a>,
        preset: &'a PromptPreset,
        global_rules: &'a [String],
    ) -> LayerRenderer<'a> {
        let mut template_vars = context
            .template_vars
            .clone()
            .with_perspective_and_tense(context.narrative_perspective, context.narrative_tense)
            .with_response_length(preset.response_length.unwrap_or_default())
            .with_story_frame_and_writing_style(
                &context.world.story_frame,
                &context.world.writing_style,
            );
        if let Some(options) = context.options {
            template_vars = template_vars.with_option_count(options.option_count);
        }

        let system_prompt = build_system_prompt(preset, global_rules, &template_vars);
        let post_history_prompt = build_post_history_prompt(preset, &template_vars);
        let world_knowledge = render_world_knowledge_layers(
            context.world,
            context.characters.all_characters,
            &template_vars,
        );
        let always_on_ids =
            always_on_character_ids(context.characters.all_characters, &context.world.lorebook);
        let lore_scan = LoreScan::of(context);

        LayerRenderer {
            preset,
            global_rules,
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
            card_changes: context.card_changes,
            loaded_entries: context.loaded_entries,
            held_by_repeating_triggers: context.held_by_repeating_triggers,
            authors_note: context.authors_note,
            current_objectives: context.current_objectives,
            objective_progress: context.objective_progress,
            nudges: context.nudges,
            rewrite: context.rewrite,
            options: context.options,
            objective_check: context.objective_check,
            world_knowledge,
            always_on_ids,
            lore_scan,
        }
    }
}

impl<'a> PromptContext<'a> {
    pub fn empty_held() -> &'static BTreeSet<LoadedEntryKey> {
        static EMPTY: BTreeSet<LoadedEntryKey> = BTreeSet::new();
        &EMPTY
    }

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
            card_changes: CardChanges::none(),
            loaded_entries: LoadedEntries::none(),
            held_by_repeating_triggers: Self::empty_held(),
            authors_note: "",
            current_objectives: &[],
            objective_progress: ObjectiveProgress::none(),
            nudges: &[],
            rewrite: None,
            options: None,
            objective_check: None,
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

    pub fn with_options(mut self, options: OptionsBlock<'a>) -> Self {
        self.options = Some(options);
        self
    }

    pub fn with_objective_check(mut self, objective_check: ObjectiveCheckBlock<'a>) -> Self {
        self.objective_check = Some(objective_check);
        self.current_objectives = &[];
        self.nudges = &[];
        self
    }

    pub fn with_memory_entries(mut self, memory_entries: &'a MemoryEntries) -> Self {
        self.memory_entries = memory_entries;
        self
    }

    pub fn with_card_changes(mut self, card_changes: &'a CardChanges) -> Self {
        self.card_changes = card_changes;
        self
    }

    pub fn with_authors_note(mut self, authors_note: &'a str) -> Self {
        self.authors_note = authors_note;
        self
    }

    pub fn with_objectives(mut self, objectives: &'a [Objective]) -> Self {
        self.current_objectives = objectives;
        self
    }

    pub fn with_objective_progress(mut self, progress: &'a ObjectiveProgress) -> Self {
        self.objective_progress = progress;
        self
    }

    pub fn with_nudges(mut self, nudges: &'a [String]) -> Self {
        self.nudges = nudges;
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
            self.current_objectives = &[];
            self.nudges = &[];
        }
        self
    }
}

struct ResolvedCards<'a> {
    all_characters: Cow<'a, [CharacterCard]>,
    persona: Cow<'a, PersonaCard>,
    template_vars: Cow<'a, TemplateVars>,
    system_prompt: Cow<'a, str>,
    post_history_prompt: Cow<'a, str>,
    world_knowledge: Cow<'a, WorldKnowledgeLayers>,
}

struct LayerRenderer<'a> {
    preset: &'a PromptPreset,
    global_rules: &'a [String],
    world: &'a WorldCard,
    room: &'a Room,
    characters: CharacterContext<'a>,
    persona: &'a PersonaCard,
    user_message: &'a str,
    history: &'a [StoryRow],
    system_prompt: String,
    post_history_prompt: String,
    template_vars: TemplateVars,
    guide: Option<&'a str>,
    impersonate: bool,
    memory_entries: &'a MemoryEntries,
    card_changes: &'a CardChanges,
    loaded_entries: &'a LoadedEntries,
    held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    authors_note: &'a str,
    current_objectives: &'a [Objective],
    objective_progress: &'a ObjectiveProgress,
    nudges: &'a [String],
    rewrite: Option<RewriteBlock<'a>>,
    options: Option<OptionsBlock<'a>>,
    objective_check: Option<ObjectiveCheckBlock<'a>>,
    world_knowledge: WorldKnowledgeLayers,
    always_on_ids: BTreeSet<String>,
    lore_scan: LoreScan,
}

const HISTORY_OPEN: &str = "<ConversationHistory>\n";
const HISTORY_CLOSE: &str = "\n</ConversationHistory>";
const LAST_MESSAGE_OPEN: &str = "<LatestMessage>\n";
const LAST_MESSAGE_CLOSE: &str = "\n</LatestMessage>";
/// Before-history user part plus worst-case separate after-history part (which joins a trailing user entry).
const FIXED_USER_PARTS: usize = 2;

impl<'a> LayerRenderer<'a> {
    fn resolve_cards(&'a self, first_kept: Option<u64>) -> ResolvedCards<'a> {
        let shown = self.card_changes.shown_before(first_kept);
        if shown.is_empty() {
            return ResolvedCards {
                all_characters: Cow::Borrowed(self.characters.all_characters),
                persona: Cow::Borrowed(self.persona),
                template_vars: Cow::Borrowed(&self.template_vars),
                system_prompt: Cow::Borrowed(&self.system_prompt),
                post_history_prompt: Cow::Borrowed(&self.post_history_prompt),
                world_knowledge: Cow::Borrowed(&self.world_knowledge),
            };
        }
        let applied = shown.apply(self.characters.all_characters, self.persona);
        let mut vars = self.template_vars.clone();
        vars.user = applied.persona.sheet.name.clone();
        vars.persona_description = applied.persona.sheet.description.clone();
        vars.persona_personality = applied.persona.sheet.personality.clone();
        vars.persona_background = applied.persona.sheet.scenario.clone();
        let system_prompt = build_system_prompt(self.preset, self.global_rules, &vars);
        let post_history_prompt = build_post_history_prompt(self.preset, &vars);
        let world_knowledge = render_world_knowledge_layers(self.world, &applied.characters, &vars);
        ResolvedCards {
            all_characters: Cow::Owned(applied.characters),
            persona: Cow::Owned(applied.persona),
            template_vars: Cow::Owned(vars),
            system_prompt: Cow::Owned(system_prompt),
            post_history_prompt: Cow::Owned(post_history_prompt),
            world_knowledge: Cow::Owned(world_knowledge),
        }
    }

    fn render_and_fit(
        &self,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<(Vec<PromptPart>, u32, BTreeSet<LoadedEntryKey>), EngineError> {
        let entries = self.render_history_entries();
        let (parts, prompted_entries) = self.render_prompt_inner(
            &entries,
            reserved.cut.kept_from(),
            reserved.memory_space,
            false,
        );
        let system_tokens = message_tokens(&parts[0].text);

        let tokens_after_system = Self::tokens_after_system(&parts);
        let max_tokens = budget.response_tokens(system_tokens, tokens_after_system)?;
        Ok((parts, max_tokens, prompted_entries))
    }

    fn reserve_cut(&self, budget: TokenBudget, max_kept_from: Option<usize>) -> ReservedCut {
        let initial_kept = self.history.first().map(|row| row.id);
        let initial = self.resolve_cards(initial_kept);
        let system_tokens = message_tokens(&initial.system_prompt);
        let entries = self.render_history_entries();
        self.cut_of(&initial, &entries, budget, system_tokens, max_kept_from)
    }

    fn render_history_entries(&self) -> Vec<PromptPart> {
        self.history
            .iter()
            .map(|e| self.render_history_entry(e))
            .collect()
    }

    fn cut_of(
        &self,
        initial: &ResolvedCards<'_>,
        entries: &[PromptPart],
        budget: TokenBudget,
        system_tokens: usize,
        max_kept_from: Option<usize>,
    ) -> ReservedCut {
        let fixed_tokens = self.fixed_tokens(initial);
        let unreserved_space = budget.history_space(system_tokens, fixed_tokens);
        let unreserved = self.cut_with_reserve(
            entries,
            budget,
            fixed_tokens,
            system_tokens,
            MemorySpace::NoBlock,
            max_kept_from,
        );
        // With nothing dropped the history starts at the first Message, so the hold-back
        // keeps every entry out, even one written ahead, and a block would only repeat
        // the opening.
        if unreserved.cut.blocks().is_empty() {
            return unreserved;
        }
        // Half: a large window leaves the history its full size, and a small window
        // splits the room, so the history never drops to zero.
        let reserve = MemorySpace::of(unreserved_space / 2);
        self.cut_with_reserve(
            entries,
            budget,
            fixed_tokens,
            system_tokens,
            reserve,
            max_kept_from,
        )
    }

    /// The history keeps priority: the block gets only the room the kept history leaves,
    /// up to `reserve`.
    fn cut_with_reserve(
        &self,
        entries: &[PromptPart],
        budget: TokenBudget,
        fixed_tokens: usize,
        system_tokens: usize,
        reserve: MemorySpace,
        max_kept_from: Option<usize>,
    ) -> ReservedCut {
        let entry_tokens: Vec<usize> = entries.iter().map(|e| message_tokens(&e.text)).collect();
        let space = budget.history_space(system_tokens, fixed_tokens + reserve.tokens());
        let mut cut = HistoryCut::of(&entry_tokens, space);

        // A part outside the space (a long Player Input) can still pass the input limit. The
        // guard never counts the cut with every Message dropped: its truncation marker can
        // outweigh one short Message, and the search needs each Message to add.
        let guard_memory_space = match reserve {
            MemorySpace::NoBlock => MemorySpace::NoBlock,
            // One token is less than any entry: the block renders with the opening alone.
            MemorySpace::Block(_) => MemorySpace::Block(NonZeroUsize::MIN),
        };
        cut.drop_until_fits(|kept_from| {
            let parts = self.render_prompt(entries, kept_from, guard_memory_space);
            let allowed = budget
                .input_limit()
                .saturating_sub(message_tokens(&parts[0].text));
            Self::tokens_after_system(&parts) <= allowed
        });
        if let Some(limit) = max_kept_from {
            cut.clamp_kept_from(limit);
        }
        // Counted in the whole tokens of each part, as the input limit counts them,
        // so the rounding of a part cannot push the list over the limit.
        let room_parts = self
            .render_prompt_inner(
                entries,
                cut.kept_from(),
                MemorySpace::NoBlock,
                reserve != MemorySpace::NoBlock,
            )
            .0;
        let room_tokens = budget.input_limit().saturating_sub(
            message_tokens(&room_parts[0].text) + Self::tokens_after_system(&room_parts),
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
    fn fixed_tokens(&self, resolved: &ResolvedCards<'_>) -> usize {
        let tags = format!("{HISTORY_OPEN}{HISTORY_CLOSE}{LAST_MESSAGE_OPEN}{LAST_MESSAGE_CLOSE}");
        let mut after = self.fixed_after_layers(resolved);
        after.push(resolved.world_knowledge.closing_line.to_string());
        estimate_tokens(&Self::join_layers(self.before_layers(resolved)))
            + estimate_tokens(&Self::join_layers(after))
            + estimate_tokens(&tags)
            + FIXED_USER_PARTS * MESSAGE_OVERHEAD_TOKENS
    }

    fn render_prompt(
        &self,
        entries: &[PromptPart],
        kept_from: usize,
        memory_space: MemorySpace,
    ) -> Vec<PromptPart> {
        self.render_prompt_inner(entries, kept_from, memory_space, false)
            .0
    }

    fn lore_placer<'r>(&'r self, resolved: &'r ResolvedCards<'_>) -> LorePlacer<'r> {
        LorePlacer {
            world: self.world,
            all_characters: &resolved.all_characters,
            history: self.history,
            loaded_entries: self.loaded_entries,
            held_by_repeating_triggers: self.held_by_repeating_triggers,
            template_vars: &resolved.template_vars,
            scan: &self.lore_scan,
        }
    }

    fn render_prompt_inner(
        &self,
        entries: &[PromptPart],
        kept_from: usize,
        memory_space: MemorySpace,
        exclude_persistent_post_cut_from_kept: bool,
    ) -> (Vec<PromptPart>, BTreeSet<LoadedEntryKey>) {
        let kept = entries.get(kept_from..).unwrap_or_default();
        let first_kept = self.history.get(kept_from).map(|row| row.id);
        let resolved = self.resolve_cards(first_kept);
        let placer = self.lore_placer(&resolved);
        let (story_memory, post_cut_lore, handled_before_kept) = self
            .build_story_memory_and_post_cut(
                &placer,
                &resolved,
                kept_from,
                first_kept,
                memory_space,
                exclude_persistent_post_cut_from_kept,
            );
        let placements =
            placer.resolve_lore_placements(kept_from, first_kept, &handled_before_kept);
        let objective_placements = ObjectiveStreamPlacer {
            world: self.world,
            history: self.history,
            progress: self.objective_progress,
            template_vars: &resolved.template_vars,
        }
        .resolve(kept_from, first_kept);

        let mut visible_partners = self.always_on_ids.clone();
        let mut before = self.before_layers(&resolved);
        if !placements.at_opening.is_empty() {
            LorePlacer::extend_visible_partners(&mut visible_partners, &placements.at_opening);
            before.push(render_loaded_lore_block(
                self.world,
                &resolved.all_characters,
                &placements.at_opening,
                &visible_partners,
                LOADED_LORE_ADDED_HEADER,
                &resolved.template_vars,
            ));
        }
        before.extend(objective_placements.at_opening);
        before.push(story_memory);
        if !handled_before_kept.is_empty() {
            LorePlacer::extend_visible_partners(&mut visible_partners, &handled_before_kept);
        }
        if !post_cut_lore.is_empty() {
            before.push(post_cut_lore);
        }
        before.extend(objective_placements.post_cut);
        if kept.is_empty() {
            before.push(Self::empty_history_layer(entries.is_empty()));
        }

        let mut per_kept_blocks =
            placer.render_per_kept_blocks(&placements.per_kept, &mut visible_partners);
        for (lore_block, objective_block) in per_kept_blocks
            .iter_mut()
            .zip(objective_placements.per_kept)
        {
            if objective_block.is_empty() {
                continue;
            }
            if lore_block.is_empty() {
                *lore_block = objective_block;
            } else {
                *lore_block = format!("{lore_block}\n{objective_block}");
            }
        }
        let mut prompted_entries: BTreeSet<LoadedEntryKey> = placements
            .at_opening
            .iter()
            .chain(handled_before_kept.iter())
            .chain(placements.per_kept.iter().flat_map(|keys| keys.iter()))
            .filter(|key| placer.renders_keyed_entry(key))
            .cloned()
            .collect();
        prompted_entries.extend(objective_placements.prompted_entries);
        let mut parts = vec![
            PromptPart::system(resolved.system_prompt.as_ref()),
            PromptPart::user(Self::join_layers(before)),
        ];
        Self::append_wrapped_kept(&mut parts, Self::wrap_history(kept), per_kept_blocks);
        let after = Self::join_layers(self.after_layers(&resolved, kept.last()));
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

    fn build_story_memory_and_post_cut(
        &self,
        placer: &LorePlacer<'_>,
        resolved: &ResolvedCards<'_>,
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
                placer.post_cut_keys(first_kept, &[])
            } else {
                BTreeSet::new()
            };
            return (String::new(), String::new(), excluded);
        }
        let persistent_keys = placer.post_cut_keys(first_kept, &[]);
        let base_placements =
            placer.resolve_lore_placements(kept_from, first_kept, &persistent_keys);
        let mut base_partners_before_kept = self.always_on_ids.clone();
        LorePlacer::extend_visible_partners(
            &mut base_partners_before_kept,
            &base_placements.at_opening,
        );
        LorePlacer::extend_visible_partners(&mut base_partners_before_kept, &persistent_keys);

        let (story_memory, post_cut_lore, chosen_dropped) =
            render_story_memory_fit(self.history, &shown, memory_space, |dropped| {
                let keys = placer.post_cut_keys(first_kept, &shown_indices[dropped..]);
                let mut partners = self.always_on_ids.clone();
                LorePlacer::extend_visible_partners(&mut partners, &keys);
                let block = render_loaded_lore_block(
                    self.world,
                    &resolved.all_characters,
                    &keys,
                    &partners,
                    LOADED_LORE_POST_CUT_HEADER,
                    &resolved.template_vars,
                );
                let extra_tokens = placer.extra_partner_delta_tokens(
                    &base_placements,
                    &base_partners_before_kept,
                    &persistent_keys,
                    &keys,
                );
                (block, extra_tokens)
            });
        let chosen_keys = placer.post_cut_keys(first_kept, &shown_indices[chosen_dropped..]);
        (story_memory, post_cut_lore, chosen_keys)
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

    fn before_layers(&self, resolved: &ResolvedCards<'_>) -> Vec<String> {
        vec![
            self.render_character_cards_layer(resolved),
            self.render_persona_layer(resolved),
            self.render_world_info_layer(resolved),
        ]
    }

    fn fixed_after_layers(&self, resolved: &ResolvedCards<'_>) -> Vec<String> {
        let include_directions = self.objective_check.is_none();
        vec![
            self.render_game_state_layer(&resolved.template_vars),
            self.render_characters_present_layer(),
            self.render_authors_note_layer(&resolved.template_vars),
            if include_directions {
                self.render_objective_layer(&resolved.template_vars)
            } else {
                String::new()
            },
            if include_directions {
                self.render_nudge_layer(&resolved.template_vars)
            } else {
                String::new()
            },
            resolved.post_history_prompt.as_ref().to_string(),
        ]
    }

    fn after_layers(
        &self,
        resolved: &ResolvedCards<'_>,
        last_kept: Option<&PromptPart>,
    ) -> Vec<String> {
        if let Some(rewrite) = &self.rewrite {
            let mut layers = self.fixed_after_layers(resolved);
            layers.push(resolved.world_knowledge.closing_line.to_string());
            layers.push(self.render_rewrite_layer(rewrite, &resolved.template_vars));
            return layers;
        }
        if let Some(options) = &self.options {
            let mut layers = self.fixed_after_layers(resolved);
            layers.push(Self::render_options_direction(options.direction));
            layers.push(resolved.world_knowledge.closing_line.to_string());
            layers.push(OPTIONS_CLOSING_LINE.to_string());
            return layers;
        }
        if let Some(objective_check) = &self.objective_check {
            let mut layers = self.fixed_after_layers(resolved);
            layers.push(objective_check.question.to_string());
            return layers;
        }
        let input_in_history = last_kept.is_some_and(|entry| {
            entry.role == PromptRole::User && entry.text.trim() == self.user_message.trim()
        });
        let mut layers = self.fixed_after_layers(resolved);
        if !input_in_history {
            layers.push(self.render_user_layer());
        }
        layers.push(self.render_guide_layer());
        layers.push(resolved.world_knowledge.closing_line.to_string());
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

    fn render_game_state_layer(&self, vars: &TemplateVars) -> String {
        if self.room.description.trim().is_empty() {
            return format!(
                "<GameState>\nCurrent Room: {}\n</GameState>\n",
                self.room.name
            );
        }
        render_named_description_layer(
            "GameState",
            "Current Room",
            &self.room.name,
            &self.room.description,
            vars,
        )
    }

    fn render_character_cards_layer(&self, resolved: &ResolvedCards<'_>) -> String {
        resolved.world_knowledge.character_cards.clone()
    }

    fn render_characters_present_layer(&self) -> String {
        render_characters_present_names(self.characters.characters_present)
    }

    fn render_authors_note_layer(&self, vars: &TemplateVars) -> String {
        render_authors_note(self.authors_note, vars)
    }

    fn render_objective_layer(&self, vars: &TemplateVars) -> String {
        render_objective(self.current_objectives, vars)
    }

    fn render_nudge_layer(&self, vars: &TemplateVars) -> String {
        render_nudge(self.nudges, vars)
    }

    fn render_persona_layer(&self, resolved: &ResolvedCards<'_>) -> String {
        if !self.impersonate {
            return render_persona_block(&resolved.persona, &resolved.template_vars);
        }
        render_persona_extras_block(&resolved.persona, &resolved.template_vars)
    }

    fn render_world_info_layer(&self, resolved: &ResolvedCards<'_>) -> String {
        resolved.world_knowledge.world_lore.clone()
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

    fn render_rewrite_layer(&self, rewrite: &RewriteBlock, vars: &TemplateVars) -> String {
        let message = match rewrite.of {
            DraftOf::Narration => "a Narration",
            DraftOf::Input => "an Input of {{user}}, written as {{user}}",
        };
        let task = vars.render(&format!(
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

    fn render_options_direction(direction: Option<&str>) -> String {
        let sanitized = sanitize_for_prompt(direction.unwrap_or_default().trim());
        render_non_blank_layer(
            "<Direction>",
            "Take the following into special consideration for these options: ",
            sanitized.trim(),
            "</Direction>",
        )
    }
}
