//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::num::NonZeroUsize;

use crate::error::EngineError;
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
    render_known_character_entry, render_non_blank_layer, render_present_relationships,
    sanitize_for_prompt, LAYER_SEPARATOR,
};
use crate::application::prompting::builders::story_memory::{render_story_memory_layer, MemorySpace};
use crate::application::prompting::types::{CharacterContext, RewriteBlock};
use crate::domain::model::rewrite::{ChatLine, DraftOf};

#[derive(Debug, Clone, PartialEq)]
pub struct AssembledPrompt {
    /// The system part first, then the user part with the blocks before the
    /// history, then one part for each history entry.
    pub parts: Vec<PromptPart>,
    pub max_tokens: u32,
}

#[derive(Debug, Clone)]
pub struct PromptContext<'a> {
    pub world: &'a WorldCard,
    /// Resolved game-first, with the world's posture as the fallback.
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: &'a Room,
    pub characters: CharacterContext<'a>,
    pub persona: &'a PersonaCard,
    pub user_message: &'a str,
    pub history: &'a [StoryRow],
    pub template_vars: TemplateVars,
    /// Transient: never persisted; rendered as the final prompt layer.
    pub guide: Option<String>,
    /// Drops the player-character layer; the impersonate preset supplies the voice.
    pub impersonate: bool,
    /// Oldest first.
    pub memory_entries: &'a MemoryEntries,
    pub authors_note: &'a str,
    /// Set for a Draft call: it closes the prompt in place of the Player Input and the
    /// Guide.
    pub rewrite: Option<RewriteBlock<'a>>,
}

#[derive(Default)]
pub struct PromptAssembler;

/// Reserved from the same inputs as the call that renders with it, before the story
/// memory writer adds entries.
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
    authors_note: &'a str,
    rewrite: Option<RewriteBlock<'a>>,
}

const HISTORY_OPEN: &str = "<ConversationHistory>\n";
const HISTORY_CLOSE: &str = "\n</ConversationHistory>";
const LAST_MESSAGE_OPEN: &str = "<LastMessage>\n";
const LAST_MESSAGE_CLOSE: &str = "\n</LastMessage>";
/// The user parts that exist whatever the history: the first one with the blocks
/// before the history, and a closing one with the blocks after it. The closing
/// part counts as a new part, the worst case, though it can join the last entry.
const FIXED_USER_PARTS: usize = 2;

impl<'a> LayerRenderer<'a> {
    fn render_and_fit(
        &self,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<(Vec<PromptPart>, u32), EngineError> {
        let system = self.render_system_layer();
        let system_tokens = message_tokens(&system);
        let entries = self.render_history_entries();
        let parts = self.render_prompt(
            &system,
            &entries,
            reserved.cut.kept_from(),
            reserved.memory_space,
        );

        let tokens_after_system = Self::tokens_after_system(&parts);
        let max_tokens = budget.response_tokens(system_tokens, tokens_after_system)?;
        Ok((parts, max_tokens))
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
                + Self::tokens_after_system(&self.render_prompt(
                    system,
                    entries,
                    cut.kept_from(),
                    MemorySpace::NoBlock,
                )),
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
        estimate_tokens(&Self::join_layers(self.before_layers()))
            + estimate_tokens(&Self::join_layers(self.fixed_after_layers()))
            + estimate_tokens(&tags)
            + FIXED_USER_PARTS * MESSAGE_OVERHEAD_TOKENS
    }

    /// The blocks after the history join the last history entry when it is a user
    /// message, so that two user messages never follow each other.
    fn render_prompt(
        &self,
        system: &str,
        entries: &[PromptPart],
        kept_from: usize,
        memory_space: MemorySpace,
    ) -> Vec<PromptPart> {
        let kept = entries.get(kept_from..).unwrap_or_default();
        let first_kept = self.history.get(kept_from).map(|row| row.id);
        let mut before = self.before_layers();
        before.push(render_story_memory_layer(
            self.history,
            &self.memory_entries.shown_before(first_kept),
            memory_space,
        ));
        if kept.is_empty() {
            before.push(Self::empty_history_layer(entries.is_empty()));
        }
        let mut parts = vec![
            PromptPart::system(system),
            PromptPart::user(Self::join_layers(before)),
        ];
        parts.extend(Self::wrap_history(kept));
        let after = Self::join_layers(self.after_layers(kept.last()));
        if after.is_empty() {
            return parts;
        }
        match parts.last_mut() {
            Some(last) if last.role == PromptRole::User => {
                last.text = format!("{}\n\n{after}", last.text);
            }
            _ => parts.push(PromptPart::user(after)),
        }
        parts
    }

    fn before_layers(&self) -> Vec<String> {
        vec![
            self.render_known_characters_layer(),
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
        let description = self.template_vars.render(description);
        format!("<{tag}>\n{label}: {name}\n\n{description}\n\n</{tag}>\n")
    }

    fn render_known_characters_layer(&self) -> String {
        let mut output = String::new();

        output.push_str("<KnownCharacters>");
        if self.characters.all_characters.is_empty() {
            output.push_str("No characters in this world.\n");
        } else {
            for character in CharacterCard::in_id_order(self.characters.all_characters) {
                output.push_str(&render_known_character_entry(
                    character,
                    &self.template_vars,
                ));
            }
        }
        output.push_str("</KnownCharacters>\n");
        output
    }

    fn render_characters_present_layer(&self) -> String {
        let mut output = String::new();
        let present_ids: std::collections::HashSet<_> = self
            .characters
            .characters_present
            .iter()
            .map(|n| n.id.as_str())
            .collect();

        output.push_str("<CharactersPresent>");
        if self.characters.characters_present.is_empty() {
            output.push_str("No Characters are present in this Room.\n");
        } else {
            for character in CharacterCard::in_id_order(self.characters.characters_present) {
                output.push_str("--- ");
                output.push_str(&character.sheet.name);
                output.push_str(" ---\n");
                output.push_str("Description: ");
                output.push_str(&self.template_vars.render(&character.sheet.description));
                output.push('\n');
                output.push_str("Personality: ");
                output.push_str(&self.template_vars.render(&character.sheet.personality));
                output.push('\n');
                if !character.sheet.scenario.is_empty() {
                    // The card field's own name, not the glossary's Scenario
                    // (the start of a Game): the label is text for the model.
                    output.push_str("Scenario: ");
                    output.push_str(&self.template_vars.render(&character.sheet.scenario));
                    output.push('\n');
                }

                let relations_block = render_present_relationships(
                    character,
                    self.characters.all_characters,
                    &present_ids,
                    &self.template_vars,
                );
                if let Some(relations_block) = relations_block {
                    output.push_str(&relations_block);
                }

                output.push('\n');
            }
        }
        output.push_str("</CharactersPresent>\n");

        output
    }

    fn render_authors_note_layer(&self) -> String {
        render_authors_note(self.authors_note, &self.template_vars)
    }

    fn render_persona_layer(&self) -> String {
        if self.impersonate {
            return String::new();
        }
        let mut output = String::from("<Persona>\n");
        output.push_str("Name: ");
        output.push_str(&self.persona.sheet.name);
        output.push_str("\n\n");
        output.push_str("Description: ");
        output.push_str(&self.template_vars.render(&self.persona.sheet.description));
        output.push_str("\n\n");
        output.push_str("Personality: ");
        output.push_str(&self.template_vars.render(&self.persona.sheet.personality));
        output.push_str("\n\n");
        output.push_str("Background: ");
        output.push_str(&self.template_vars.render(&self.persona.sheet.scenario));
        output.push('\n');

        output.push_str("</Persona>\n");
        output
    }

    fn render_world_info_layer(&self) -> String {
        self.render_named_description_layer(
            "WorldLore",
            "World",
            &self.world.name,
            &self.world.description,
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

    /// The wording is fixed in code, as the Guide's is. Only the request is player text,
    /// so only it is sanitized.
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
