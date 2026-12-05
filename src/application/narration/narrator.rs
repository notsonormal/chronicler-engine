//! [DOC: docs/diataxis/reference/narrative/narration_system.md]
//! The narrator: the assembly and the model call a Job's narration needs

use std::sync::Arc;

use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::{
    TokenBudget, CHARS_PER_TOKEN, NEXT_INPUT_RESERVE_TOKENS,
};
use crate::application::prompting::{
    AssembledPrompt, CharacterContext, PromptAssembler, PromptContext, ReservedCut,
};
use crate::domain::model::agent::Cast;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::generation::Generation;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::map::Room;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::generation_status::{GenerationFailure, GenerationFailureKind};
use crate::domain::model::state::message_types::{MessageKind, MessageType, StoryRow};
use crate::domain::model::tail::Tail;
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Narrated {
    pub text: String,
    pub backend_name: String,
    pub model_name: String,
}

/// The values one narration reads. The narrate step loads them; the narrator holds
/// no storage.
pub struct NarrationValues<'a> {
    pub world: &'a WorldCard,
    /// Resolved posture: the Game's own, else the World's.
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: &'a Room,
    pub characters: CharacterContext<'a>,
    pub persona: &'a PersonaCard,
    pub history: &'a [StoryRow],
    pub input: Option<&'a str>,
    pub tail: &'a Tail,
    /// The memory entries of the active Swipes before the Job's place.
    pub memory_entries: &'a MemoryEntries,
}

/// The owned records of one narration, loaded in one step. The cut that the step
/// reserves, its story memory writer calls and its narrator call read the same load.
pub struct NarrationLoad {
    pub world: Arc<WorldCard>,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: Room,
    pub all_characters: Vec<CharacterCard>,
    pub characters_present: Vec<CharacterCard>,
    pub persona: Arc<PersonaCard>,
    pub history: Vec<StoryRow>,
    pub tail: Tail,
    pub memory_entries: MemoryEntries,
}

impl NarrationLoad {
    pub fn values<'a>(&'a self, input: Option<&'a str>) -> NarrationValues<'a> {
        NarrationValues {
            world: &self.world,
            narrative_perspective: self.narrative_perspective,
            narrative_tense: self.narrative_tense,
            room: &self.room,
            characters: CharacterContext {
                all_characters: &self.all_characters,
                characters_present: &self.characters_present,
            },
            persona: &self.persona,
            history: &self.history,
            input,
            tail: &self.tail,
            memory_entries: &self.memory_entries,
        }
    }

    pub fn cast(&self) -> Cast {
        Cast::new(&self.persona.sheet.name, &self.all_characters)
    }

    /// The typed Input of a Narration that the write ahead plans before the player
    /// types it, as the Message `id`. The cut reads an Input only through its size, so
    /// the text is filler of `NEXT_INPUT_RESERVE_TOKENS`.
    pub fn stand_in_input(id: u64) -> StoryRow {
        StoryRow {
            id,
            kind: MessageKind::TypedInput,
            message_type: MessageType::Input,
            timestamp: chrono::Utc::now(),
            text: "x".repeat(NEXT_INPUT_RESERVE_TOKENS * CHARS_PER_TOKEN),
            event_header: None,
            swipe_count: 1,
            active_swipe_index: 0,
        }
    }
}

pub struct Narrator {
    assembler: PromptAssembler,
    recorder: Arc<LlmCallRecorder>,
    impersonate_recorder: Arc<LlmCallRecorder>,
}

impl std::fmt::Debug for Narrator {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("Narrator")
            .field("provider", &self.recorder.provider_label())
            .finish_non_exhaustive()
    }
}

impl Narrator {
    pub fn new(
        assembler: PromptAssembler,
        recorder: Arc<LlmCallRecorder>,
        impersonate_recorder: Arc<LlmCallRecorder>,
    ) -> Self {
        Self {
            assembler,
            recorder,
            impersonate_recorder,
        }
    }

    #[cfg(feature = "testing")]
    pub fn recorder(&self) -> &Arc<LlmCallRecorder> {
        &self.recorder
    }

    fn recorder_for(&self, preset_type: PresetType) -> &Arc<LlmCallRecorder> {
        match preset_type {
            PresetType::Impersonate => &self.impersonate_recorder,
            _ => &self.recorder,
        }
    }

    /// The provider and model the next narration would use.
    pub fn backend_info(&self) -> (String, String) {
        match self.recorder.provider() {
            Ok(p) => (p.name().to_string(), p.model().to_string()),
            Err(e) => (format!("<unresolved: {e}>"), "<unresolved>".to_string()),
        }
    }

    fn assemble(
        &self,
        context: &PromptContext,
        preset: &PromptPreset,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<AssembledPrompt, EngineError> {
        self.assembler.assemble(
            context,
            preset,
            &context.world.global_rules,
            budget,
            reserved,
        )
    }

    /// The reserved cut that `narrate` renders with. It must come from the same inputs
    /// as that call, and before the story memory writer adds entries.
    pub fn reserve_cut(
        &self,
        generation: &Generation,
        values: &NarrationValues,
        preset: &PromptPreset,
        budget: TokenBudget,
    ) -> ReservedCut {
        let user_message = Self::user_message(generation, values);
        let context = Self::context(generation, values, &user_message);
        self.assembler
            .reserve_cut(&context, preset, &context.world.global_rules, budget)
    }

    /// The prompt rules of each kind live here: the user message, the guide and the
    /// Impersonate flag. The role is the one whose health the call feeds: the
    /// narrator's own for a generation, and the Trigger's for an event Narration.
    pub fn narrate(
        &self,
        generation: &Generation,
        values: &NarrationValues,
        preset: &PromptPreset,
        call: &CallSettings,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<Narrated, GenerationFailure> {
        let role = generation.kind().role();
        let user_message = Self::user_message(generation, values);
        let context = Self::context(generation, values, &user_message);
        let assembled = self
            .assemble(&context, preset, budget, reserved)
            .map_err(|e| GenerationFailure::from_engine_error(&e))?;

        tracing::info!("Narration LLM call (agent={})", role.agent_name());
        let narration_result = self
            .recorder_for(generation.preset_type())
            .complete(
                role.agent_name(),
                &assembled.parts,
                &CallSettings {
                    max_tokens: assembled.max_tokens,
                    ..call.clone()
                },
            )
            .map_err(|e| GenerationFailure::from_engine_error(&e))?;
        tracing::info!("Narration complete");

        let text = narration_result.text;
        if text.trim().is_empty() {
            return Err(GenerationFailure::new(
                GenerationFailureKind::EmptyText,
                "the answer was empty",
            ));
        }

        Ok(Narrated {
            text,
            backend_name: narration_result.backend_name,
            model_name: narration_result.model_name,
        })
    }

    fn context<'a>(
        generation: &Generation,
        values: &NarrationValues<'a>,
        user_message: &'a str,
    ) -> PromptContext<'a> {
        let context = PromptContext::new(
            values.world,
            values.narrative_perspective,
            values.narrative_tense,
            values.room,
            values.characters,
            values.persona,
            user_message,
            values.history,
        )
        .with_memory_entries(values.memory_entries);
        match generation {
            Generation::Impersonate { .. } => context.with_impersonate(true),
            Generation::Narration { guide } => context.with_guide(guide.clone()),
            Generation::InputRetry | Generation::Event(_) => context,
        }
    }

    /// The Player's direction for an Impersonate, the Input's own text for the Retry
    /// of a typed Input, the Trigger's continuation prompt for an event, and otherwise the
    /// Input the new text follows: the request's own text, or the Input that ends
    /// the window.
    fn user_message(generation: &Generation, values: &NarrationValues) -> String {
        match generation {
            Generation::Impersonate { direction } => direction.clone().unwrap_or_default(),
            Generation::InputRetry => values.tail.last.text().to_string(),
            Generation::Event(record) => {
                Self::continuation_user_message(values.history, &record.direction)
            }
            Generation::Narration { .. } => match values.input {
                Some(text) if !text.is_empty() => text.to_string(),
                _ => Self::previous_input(values.history)
                    .unwrap_or_default()
                    .to_string(),
            },
        }
    }

    fn continuation_user_message(history: &[StoryRow], direction: &str) -> String {
        let previous = history
            .last()
            .map(|entry| entry.text.as_str())
            .unwrap_or("");
        format!(
            "Previous narration:\n{previous}\n\nTrigger direction: {direction}\n\n\
             Continue the scene naturally, incorporating the trigger event into the narrative. \
             Do NOT repeat or contradict what was already described. Build naturally on the existing scene."
        )
    }

    fn previous_input(history: &[StoryRow]) -> Option<&str> {
        history
            .last()
            .filter(|entry| matches!(entry.message_type, MessageType::Input))
            .map(|entry| entry.text.as_str())
    }
}
