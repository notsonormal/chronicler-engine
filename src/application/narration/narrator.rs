//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::borrow::Cow;
use std::collections::BTreeSet;
use std::sync::Arc;

use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::{TokenBudget, CHARS_PER_TOKEN, STAND_IN_INPUT_TOKENS};
use crate::application::prompting::{
    AssembledPrompt, CharacterContext, PromptAssembler, PromptContext, ReservedCut, RewriteBlock,
};
use crate::domain::model::agent::{Cast, Kind, Role};
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::generation::Generation;
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::history_cut::LeavingMessages;
use crate::domain::model::llm_message::CallKind;
use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::map::Room;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::rewrite::DraftOf;
use crate::domain::model::memory_entry::MemoryEntries;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::generation_status::{GenerationFailure, GenerationFailureKind};
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::tail::Tail;
use crate::domain::model::world::WorldCard;
use crate::error::{EngineError, NarrationFailure};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Narrated {
    pub text: String,
    pub backend_name: String,
    pub model_name: String,
}

pub struct NarrationValues<'a> {
    pub world: &'a WorldCard,
    /// Resolved Perspective and Tense: the Game's own, else the World's.
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: &'a Room,
    pub characters: CharacterContext<'a>,
    pub persona: &'a PersonaCard,
    pub history: &'a [StoryRow],
    pub input: Option<&'a str>,
    pub memory_entries: &'a MemoryEntries,
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub authors_note: &'a str,
}

/// The reserved cut, the story memory writer calls and the narrator call of one step must
/// read the same load.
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
    pub loaded_entries: LoadedEntries,
    pub held_by_repeating_triggers: BTreeSet<LoadedEntryKey>,
    pub authors_note: String,
}

impl NarrationValues<'_> {
    pub fn cast(&self) -> Cast {
        Cast::new(&self.persona.sheet.name, self.characters.all_characters)
    }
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
            memory_entries: &self.memory_entries,
            loaded_entries: &self.loaded_entries,
            held_by_repeating_triggers: &self.held_by_repeating_triggers,
            authors_note: &self.authors_note,
        }
    }

    pub fn cast(&self) -> Cast {
        self.values(None).cast()
    }

    pub fn history_with_input(&self, input: Option<&StoryRow>) -> Cow<'_, [StoryRow]> {
        match input {
            Some(row) => Cow::Owned([self.history.as_slice(), std::slice::from_ref(row)].concat()),
            None => Cow::Borrowed(&self.history),
        }
    }

    /// Exclude any in-memory pending Input at the end of `reserved.entry_tokens()` from the memory writer.
    pub fn saved_leaving_calls(
        &self,
        reserved: &ReservedCut,
        call_tokens: usize,
    ) -> Vec<LeavingMessages<'_>> {
        let saved_messages = self.history.len().min(reserved.entry_tokens().len());
        LeavingMessages::writer_calls(
            &self.history[..saved_messages],
            &reserved.entry_tokens()[..saved_messages],
            reserved.cut(),
            &self.memory_entries,
            call_tokens,
        )
    }

    /// The cut reads an Input only through its size, so the stand-in text is filler.
    pub fn stand_in_input(id: u64) -> StoryRow {
        StoryRow::typed_input(id, "x".repeat(STAND_IN_INPUT_TOKENS * CHARS_PER_TOKEN))
    }
}

/// What one narrator call writes. A Draft call reads the view of a Retry of the Message,
/// so both go through one path.
#[derive(Clone, Copy)]
pub enum Writing<'a> {
    /// A text of the story.
    Generation(&'a Generation),
    /// A Draft, which the story does not hold.
    Draft(RewriteBlock<'a>),
}

impl Writing<'_> {
    pub fn kind(self) -> Kind {
        match self {
            Self::Generation(generation) => generation.kind(),
            Self::Draft(_) => Kind::Draft,
        }
    }

    fn role(self) -> Role {
        self.kind().role()
    }

    pub fn preset_type(self) -> PresetType {
        match self {
            Self::Generation(generation) => generation.preset_type(),
            Self::Draft(rewrite) => rewrite.of.preset_type(),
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

    /// Must receive the same `writing`, `values`, `preset`, and `budget` as `narrate` (before memory-writer additions).
    pub fn reserve_cut(
        &self,
        writing: Writing,
        values: &NarrationValues,
        preset: &PromptPreset,
        budget: TokenBudget,
    ) -> ReservedCut {
        let user_message = Self::user_message(writing, values);
        let loaded_for_call = Self::loaded_for_call(writing, values);
        let context = Self::context(writing, values, &user_message, loaded_for_call.as_ref());
        self.assembler
            .reserve_cut(&context, preset, &context.world.global_rules, budget)
    }

    pub fn narrate(
        &self,
        writing: Writing,
        values: &NarrationValues,
        preset: &PromptPreset,
        call: &CallSettings,
        budget: TokenBudget,
        reserved: &ReservedCut,
    ) -> Result<Narrated, GenerationFailure> {
        let role = writing.role();
        let user_message = Self::user_message(writing, values);
        let loaded_for_call = Self::loaded_for_call(writing, values);
        let context = Self::context(writing, values, &user_message, loaded_for_call.as_ref());
        let assembled = self
            .assemble(&context, preset, budget, reserved)
            .map_err(|e| GenerationFailure::from_engine_error(&e))?;

        let track_unprompted = matches!(writing.kind(), Kind::Narration | Kind::Event);
        let prompted_entries = assembled.prompted_entries;

        tracing::info!("Narration LLM call (agent={})", role.agent_name());
        let (narration_result, ()) = self
            .recorder_for(writing.preset_type())
            .complete_judged_with(
                role.agent_name(),
                CallKind::from(writing.kind()),
                &assembled.parts,
                &CallSettings {
                    max_tokens: assembled.max_tokens,
                    ..call.clone()
                },
                |result| {
                    if result.text.trim().is_empty() {
                        Err(EngineError::Narration(NarrationFailure::Generation {
                            stage: "narration",
                            reason: "empty_text",
                        }))
                    } else {
                        Ok(())
                    }
                },
                |result, message| {
                    if track_unprompted {
                        message.unprompted_entries = values.world.lorebook.unprompted_entries(
                            Self::character_pairs(values),
                            &result.text,
                            &prompted_entries,
                        );
                    }
                },
            )
            .map_err(|e| match &e {
                EngineError::Narration(NarrationFailure::Generation {
                    reason: "empty_text",
                    ..
                }) => {
                    GenerationFailure::new(GenerationFailureKind::EmptyText, "the answer was empty")
                }
                _ => GenerationFailure::from_engine_error(&e),
            })?;
        tracing::info!("Narration complete");

        Ok(Narrated {
            text: narration_result.text,
            backend_name: narration_result.backend_name,
            model_name: narration_result.model_name,
        })
    }

    fn character_pairs<'a>(
        values: &'a NarrationValues<'a>,
    ) -> impl Iterator<Item = (&'a str, &'a str)> {
        values
            .characters
            .all_characters
            .iter()
            .map(|c| (c.id.as_str(), c.sheet.name.as_str()))
    }

    fn loaded_for_call<'a>(
        writing: Writing<'a>,
        values: &'a NarrationValues<'a>,
    ) -> Cow<'a, LoadedEntries> {
        let scan_text = match (writing, values.input) {
            (_, Some(text)) if !text.is_empty() => Some(text),
            (Writing::Generation(Generation::Narration { guide }), None) => guide.as_deref(),
            (Writing::Generation(Generation::Impersonate { direction }), None) => {
                direction.as_deref()
            }
            _ => None,
        };
        let Some(text) = scan_text.filter(|text| !text.trim().is_empty()) else {
            return Cow::Borrowed(values.loaded_entries);
        };
        let mut loaded = values.loaded_entries.clone();
        let anchor = values.history.last().map_or(0, |row| row.id as i64);
        values.world.lorebook.record_matches_at(
            Self::character_pairs(values),
            text,
            anchor,
            &mut loaded,
        );
        Cow::Owned(loaded)
    }

    fn context<'a>(
        writing: Writing<'a>,
        values: &'a NarrationValues<'a>,
        user_message: &'a str,
        loaded_entries: &'a LoadedEntries,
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
        .with_memory_entries(values.memory_entries)
        .with_loaded_entries(loaded_entries)
        .with_held_by_repeating_triggers(values.held_by_repeating_triggers)
        .with_authors_note(values.authors_note);
        let generation = match writing {
            Writing::Generation(generation) => generation,
            Writing::Draft(rewrite) => {
                return context
                    .with_impersonate(rewrite.of == DraftOf::Input)
                    .with_rewrite(rewrite);
            }
        };
        match generation {
            Generation::Impersonate { .. } => context.with_impersonate(true),
            Generation::Narration { guide } => context.with_guide(guide.clone()),
            Generation::Event(_) | Generation::TypedInputDraft => context,
        }
    }

    /// A Draft call shows no Player Input: its closing block holds the request.
    fn user_message(writing: Writing, values: &NarrationValues) -> String {
        let Writing::Generation(generation) = writing else {
            return String::new();
        };
        match generation {
            Generation::Impersonate { direction } => direction.clone().unwrap_or_default(),
            Generation::Event(record) => {
                Self::continuation_user_message(values.history, &record.direction)
            }
            Generation::Narration { .. } => match values.input {
                Some(text) if !text.is_empty() => text.to_string(),
                _ => Self::previous_input(values.history)
                    .unwrap_or_default()
                    .to_string(),
            },
            Generation::TypedInputDraft => String::new(),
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
