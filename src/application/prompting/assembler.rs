//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::borrow::Cow;
use std::num::NonZeroUsize;

use crate::error::EngineError;
use crate::domain::model::card_change::CardChanges;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::history_cut::HistoryCut;
use crate::domain::model::map::Room;
use crate::domain::model::prompt_part::{PromptPart, PromptRole};
use crate::domain::model::prompt_preset::PromptPreset;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::message_types::{StoryRow, MessageType};
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;
use crate::application::prompting::token_budget::{
    estimate_tokens, message_tokens, TokenBudget, MESSAGE_OVERHEAD_TOKENS,
};
use crate::application::prompting::builders::sections::{
    build_post_history_prompt, build_system_prompt, render_authors_note,
    render_character_cards_block, render_characters_present_names, render_named_description_layer,
    render_non_blank_layer, render_persona_block, render_persona_extras_block, sanitize_for_prompt,
    DRAMATIC_IRONY_CLOSING_LINE, LAYER_SEPARATOR,
};
use crate::application::prompting::builders::story_memory::{render_story_memory_layer, MemorySpace};
use crate::application::prompting::types::{CharacterContext, RewriteBlock};
use crate::domain::model::rewrite::{ChatLine, DraftOf};

#[derive(Debug, Clone, PartialEq)]
pub struct AssembledPrompt {
    pub parts: Vec<PromptPart>,
    pub max_tokens: u32,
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
        let (parts, max_tokens) =
            Self::renderer(context, preset, global_rules).render_and_fit(budget, reserved)?;
        Ok(AssembledPrompt { parts, max_tokens })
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
        preset: &'a PromptPreset,
        global_rules: &'a [String],
    ) -> LayerRenderer<'a> {
        let template_vars = context
            .template_vars
            .clone()
            .with_perspective_and_tense(context.narrative_perspective, context.narrative_tense)
            .with_response_length(preset.response_length.unwrap_or_default());

        let system_prompt = build_system_prompt(preset, global_rules, &template_vars);
        let post_history_prompt = build_post_history_prompt(preset, &template_vars);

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
            authors_note: context.authors_note,
            rewrite: context.rewrite,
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
            card_changes: CardChanges::none(),
            authors_note: "",
            rewrite: None,
        }
    }

    pub fn with_rewrite(mut self, rewrite: RewriteBlock<'a>) -> Self {
        self.rewrite = Some(rewrite);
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

struct ResolvedCards<'a> {
    all_characters: Cow<'a, [CharacterCard]>,
    persona: Cow<'a, PersonaCard>,
    template_vars: Cow<'a, TemplateVars>,
    system_prompt: Cow<'a, str>,
    post_history_prompt: Cow<'a, str>,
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
    authors_note: &'a str,
    rewrite: Option<RewriteBlock<'a>>,
}

const HISTORY_OPEN: &str = "<ConversationHistory>\n";
const HISTORY_CLOSE: &str = "\n</ConversationHistory>";
const LAST_MESSAGE_OPEN: &str = "<LastMessage>\n";
const LAST_MESSAGE_CLOSE: &str = "\n</LastMessage>";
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
        ResolvedCards {
            all_characters: Cow::Owned(applied.characters),
            persona: Cow::Owned(applied.persona),
            template_vars: Cow::Owned(vars),
            system_prompt: Cow::Owned(system_prompt),
            post_history_prompt: Cow::Owned(post_history_prompt),
        }
    }

    fn render_and_fit(
        &self,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<(Vec<PromptPart>, u32), EngineError> {
        let entries = self.render_history_entries();
        let parts = self.render_prompt(&entries, reserved.cut.kept_from(), reserved.memory_space);
        let system_tokens = message_tokens(&parts[0].text);
        let tokens_after_system = Self::tokens_after_system(&parts);
        let max_tokens = budget.response_tokens(system_tokens, tokens_after_system)?;
        Ok((parts, max_tokens))
    }

    fn reserve_cut(&self, budget: TokenBudget) -> ReservedCut {
        let initial_kept = self.history.first().map(|row| row.id);
        let initial = self.resolve_cards(initial_kept);
        let system_tokens = message_tokens(&initial.system_prompt);
        let entries = self.render_history_entries();
        self.cut_of(&initial, &entries, budget, system_tokens)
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
    ) -> ReservedCut {
        let fixed_tokens = self.fixed_tokens(initial);
        let unreserved_space = budget.history_space(system_tokens, fixed_tokens);
        let unreserved = self.cut_with_reserve(
            entries,
            budget,
            fixed_tokens,
            system_tokens,
            MemorySpace::NoBlock,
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
        self.cut_with_reserve(entries, budget, fixed_tokens, system_tokens, reserve)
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
        // Counted in the whole tokens of each part, as the input limit counts them,
        // so the rounding of a part cannot push the list over the limit.
        let room_parts = self.render_prompt(entries, cut.kept_from(), MemorySpace::NoBlock);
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
        if !self.impersonate {
            after.push(DRAMATIC_IRONY_CLOSING_LINE.to_string());
        }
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
        let kept = entries.get(kept_from..).unwrap_or_default();
        let first_kept = self.history.get(kept_from).map(|row| row.id);
        let resolved = self.resolve_cards(first_kept);
        let mut before = self.before_layers(&resolved);
        before.push(render_story_memory_layer(
            self.history,
            &self.memory_entries.shown_before(first_kept),
            memory_space,
        ));
        if kept.is_empty() {
            before.push(Self::empty_history_layer(entries.is_empty()));
        }
        let mut parts = vec![
            PromptPart::system(resolved.system_prompt.as_ref()),
            PromptPart::user(Self::join_layers(before)),
        ];
        parts.extend(Self::wrap_history(kept));
        let after = Self::join_layers(self.after_layers(&resolved, kept.last()));
        if after.is_empty() {
            return parts;
        }
        // Avoids two consecutive user messages.
        match parts.last_mut() {
            Some(last) if last.role == PromptRole::User => {
                last.text = format!("{}\n\n{after}", last.text);
            }
            _ => parts.push(PromptPart::user(after)),
        }
        parts
    }

    fn before_layers(&self, resolved: &ResolvedCards<'_>) -> Vec<String> {
        vec![
            self.render_character_cards_layer(resolved),
            self.render_persona_layer(resolved),
            self.render_world_info_layer(&resolved.template_vars),
        ]
    }

    fn fixed_after_layers(&self, resolved: &ResolvedCards<'_>) -> Vec<String> {
        vec![
            self.render_game_state_layer(&resolved.template_vars),
            self.render_characters_present_layer(),
            self.render_authors_note_layer(&resolved.template_vars),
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
            if !self.impersonate {
                layers.push(DRAMATIC_IRONY_CLOSING_LINE.to_string());
            }
            layers.push(self.render_rewrite_layer(rewrite, &resolved.template_vars));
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
        if !self.impersonate {
            layers.push(DRAMATIC_IRONY_CLOSING_LINE.to_string());
        }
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
        if self.impersonate {
            return String::new();
        }
        render_character_cards_block(&resolved.all_characters, &resolved.template_vars)
    }

    fn render_characters_present_layer(&self) -> String {
        render_characters_present_names(self.characters.characters_present)
    }

    fn render_authors_note_layer(&self, vars: &TemplateVars) -> String {
        render_authors_note(self.authors_note, vars)
    }

    fn render_persona_layer(&self, resolved: &ResolvedCards<'_>) -> String {
        if !self.impersonate {
            return render_persona_block(&resolved.persona, &resolved.template_vars);
        }
        render_persona_extras_block(&resolved.persona, &resolved.template_vars)
    }

    fn render_world_info_layer(&self, vars: &TemplateVars) -> String {
        render_named_description_layer(
            "WorldLore",
            "World",
            &self.world.name,
            &self.world.description,
            vars,
        )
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
}
