//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::borrow::Cow;
use std::collections::BTreeSet;
use std::sync::Arc;

use crate::application::llm_recorder::LlmCallRecorder;
use crate::application::prompting::token_budget::{TokenBudget, CHARS_PER_TOKEN, STAND_IN_INPUT_TOKENS};
use crate::application::prompting::{
    AssembledPrompt, CharacterContext, PromptAssembler, PromptContext, ReservedCut, RewriteBlock,
};
use crate::domain::model::agent::{Cast, Kind, Role, StoryHookInput};
use crate::domain::model::card_change::CardChanges;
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
use crate::domain::model::objective::Objective;
use crate::domain::model::settings::{LlmConnection, NarrativePerspective, NarrativeTense};
use crate::domain::model::state::generation_status::GenerationFailure;
use crate::domain::model::state::message_types::{MessageType, StoryRow};
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::tail::Tail;
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;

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
    pub card_changes: &'a CardChanges,
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub authors_note: &'a str,
    pub current_objectives: &'a [Objective],
    pub objective_progress: &'a ObjectiveProgress,
    pub due_nudges: &'a [String],
}

/// The reserved cut and the story memory writer calls of one Step must read the same load.
/// The narrator Step loads its own and takes the cut from the Step before it.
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
    pub card_changes: CardChanges,
    pub loaded_entries: LoadedEntries,
    pub held_by_repeating_triggers: BTreeSet<LoadedEntryKey>,
    pub authors_note: String,
    pub current_objectives: Vec<Objective>,
    pub objective_progress: ObjectiveProgress,
    pub due_nudges: Vec<String>,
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
            card_changes: &self.card_changes,
            loaded_entries: &self.loaded_entries,
            held_by_repeating_triggers: &self.held_by_repeating_triggers,
            authors_note: &self.authors_note,
            current_objectives: &self.current_objectives,
            objective_progress: &self.objective_progress,
            due_nudges: &self.due_nudges,
        }
    }

    pub fn cast(&self) -> Cast {
        self.values(None).cast()
    }

    pub fn story_hook_input(&self) -> StoryHookInput<'_> {
        StoryHookInput {
            world: &self.world,
            narrative_perspective: self.narrative_perspective,
            narrative_tense: self.narrative_tense,
            room: &self.room,
            all_characters: &self.all_characters,
            characters_present: &self.characters_present,
            persona: &self.persona,
            history: &self.history,
            memory_entries: &self.memory_entries,
            card_changes: &self.card_changes,
            loaded_entries: &self.loaded_entries,
            held_by_repeating_triggers: &self.held_by_repeating_triggers,
            authors_note: &self.authors_note,
            objective_progress: &self.objective_progress,
        }
    }

    pub fn history_with_input(&self, input: Option<&StoryRow>) -> Cow<'_, [StoryRow]> {
        match input {
            Some(row) => Cow::Owned([self.history.as_slice(), std::slice::from_ref(row)].concat()),
            None => Cow::Borrowed(&self.history),
        }
    }

    /// Exclude pending in-memory Input at end of `reserved.entry_tokens()` from the memory writer.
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

/// A Draft call reads the view of a Retry of the Message, so both go through one path.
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
}

impl std::fmt::Debug for Narrator {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("Narrator").finish_non_exhaustive()
    }
}

impl Narrator {
    pub fn new(assembler: PromptAssembler, recorder: Arc<LlmCallRecorder>) -> Self {
        Self {
            assembler,
            recorder,
        }
    }

    #[cfg(feature = "testing")]
    pub fn recorder(&self) -> &Arc<LlmCallRecorder> {
        &self.recorder
    }

    pub fn backend_info(&self, connection: &LlmConnection) -> (String, String) {
        match self.recorder.provider_for(connection) {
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

    /// `narrate` takes the cut that this reserves, with its own load of `values`, `preset`
    /// and `budget`: a Settings, preset or World edit between them reaches `narrate`, not this cut.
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
            .recorder
            .complete_judged_with(
                role,
                CallKind::from(writing.kind()),
                &assembled.parts,
                &CallSettings {
                    max_tokens: assembled.max_tokens,
                    ..call.clone()
                },
                |_| Ok(()),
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
            .map_err(|e| GenerationFailure::from_engine_error(&e))?;
        tracing::info!("Narration complete");

        Ok(Narrated {
            text: narration_result.text.into_string(),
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
        .with_card_changes(values.card_changes)
        .with_loaded_entries(loaded_entries)
        .with_held_by_repeating_triggers(values.held_by_repeating_triggers)
        .with_authors_note(values.authors_note)
        .with_objectives(values.current_objectives)
        .with_objective_progress(values.objective_progress)
        .with_nudges(values.due_nudges);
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
            Generation::Event(_) => context,
            // A Draft of typed input writes a player attempt, which no direction steers.
            Generation::TypedInputDraft => context.with_objectives(&[]).with_nudges(&[]),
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
