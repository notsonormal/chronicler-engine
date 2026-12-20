//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::collections::{BTreeSet, HashMap};

use serde::{Deserialize, Serialize};

use crate::domain::model::card_change::CardChanges;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::history_cut::LeavingMessages;
use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::map::{MapDef, Room};
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::objective::Objective;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::state::generation_status::Step;
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::world::WorldCard;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Role {
    /// Writes a generation's Narration.
    Narrator,
    /// Reads a generation's new text and gives the Quantifier result.
    Quantifier,
    /// Reads the story and checks which unended Objectives have happened.
    ObjectiveCheck,
    /// Offers Options to pick from.
    Options,
    /// Fires the configured trigger conditions.
    Trigger,
    /// Writes the memory entries of the Messages that leave the history.
    StoryMemory,
}

impl Role {
    pub const ALL: [Role; 6] = [
        Role::Narrator,
        Role::Quantifier,
        Role::ObjectiveCheck,
        Role::Options,
        Role::Trigger,
        Role::StoryMemory,
    ];

    pub const fn agent_name(self) -> &'static str {
        match self {
            Role::Narrator => "narrator",
            Role::Quantifier => "quantifier",
            Role::ObjectiveCheck => "objective_check",
            Role::Options => "options",
            Role::Trigger => "trigger",
            Role::StoryMemory => "memory",
        }
    }

    pub fn from_agent_name(name: &str) -> Option<Role> {
        Role::ALL.into_iter().find(|role| role.agent_name() == name)
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Kind {
    /// A player Action or a Retry of one.
    Narration,
    /// The narrator writing the player's next Message as the Persona.
    Impersonate,
    /// A Trigger's continuation narration.
    Event,
    /// A Draft of the last Message, which the story does not hold until the player uses it.
    Draft,
}

impl Kind {
    pub fn step(self) -> Step {
        match self {
            Self::Event => Step::GeneratingEvent,
            Self::Draft => Step::WritingDraft,
            Self::Narration => Step::Narrating,
            Self::Impersonate => Step::WritingImpersonateInput,
        }
    }

    pub fn role(self) -> Role {
        match self {
            Self::Event => Role::Trigger,
            Self::Narration | Self::Impersonate | Self::Draft => Role::Narrator,
        }
    }

    pub fn saves_a_narration(self) -> bool {
        matches!(self, Self::Narration | Self::Event)
    }
}

pub const AGENT_HISTORY_WINDOW: usize = 4;

pub struct WorldView<'a> {
    pub world: &'a WorldCard,
    /// `None` when the state names a room the map does not know.
    pub room: Option<&'a Room>,
    pub added_rooms: &'a HashMap<String, Room>,
    pub map: &'a MapDef,
    pub persona: &'a PersonaCard,
    pub characters: &'a HashMap<String, CharacterCard>,
    pub present: Vec<CharacterCard>,
    pub loaded_entries: &'a LoadedEntries,
    /// The current Objectives in the order of the World's list.
    pub current_objectives: Vec<&'a Objective>,
}

pub const NAMELESS_PERSONA_LABEL: &str = "Player";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Cast {
    persona_name: String,
    character_names: Vec<String>,
}

impl Cast {
    pub fn new(persona_name: &str, characters: &[CharacterCard]) -> Self {
        let character_names = CharacterCard::in_id_order(characters)
            .into_iter()
            .map(|character| character.sheet.name.clone())
            .collect();
        Self {
            persona_name: persona_name.to_string(),
            character_names,
        }
    }

    pub fn persona_name(&self) -> &str {
        &self.persona_name
    }

    pub fn label_for(name: &str) -> &str {
        if name.trim().is_empty() {
            NAMELESS_PERSONA_LABEL
        } else {
            name
        }
    }

    pub fn persona_label(&self) -> &str {
        Self::label_for(&self.persona_name)
    }

    pub fn character_names(&self) -> &[String] {
        &self.character_names
    }
}

pub struct StoryMemoryHookInput<'a> {
    pub previous_entry: Option<&'a MemoryEntry>,
    pub cast: &'a Cast,
    pub characters: &'a [CharacterCard],
    pub persona: &'a PersonaCard,
    pub story_frame: &'a str,
    pub writing_style: &'a str,
    leaving: LeavingMessages<'a>,
}

impl<'a> StoryMemoryHookInput<'a> {
    pub fn new(
        previous_entry: Option<&'a MemoryEntry>,
        cast: &'a Cast,
        characters: &'a [CharacterCard],
        persona: &'a PersonaCard,
        story_frame: &'a str,
        writing_style: &'a str,
        leaving: LeavingMessages<'a>,
    ) -> Self {
        Self {
            previous_entry,
            cast,
            characters,
            persona,
            story_frame,
            writing_style,
            leaving,
        }
    }

    pub fn leaving(&self) -> &'a [StoryRow] {
        self.leaving.rows()
    }

    pub fn oldest(&self) -> u64 {
        self.leaving.oldest()
    }

    pub fn newest(&self) -> u64 {
        self.leaving.newest()
    }
}

pub struct HookInput<'a> {
    pub text: Option<&'a str>,
    pub story: &'a [StoryRow],
    pub world: &'a WorldView<'a>,
}

pub struct OptionsHookInput<'a> {
    pub world: &'a WorldCard,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: &'a Room,
    pub all_characters: &'a [CharacterCard],
    pub characters_present: &'a [CharacterCard],
    pub persona: &'a PersonaCard,
    pub history: &'a [StoryRow],
    // jscpd:ignore-start OptionsHookInput mirrors the prompt fields of NarrationValues across the domain boundary
    pub memory_entries: &'a MemoryEntries,
    pub card_changes: &'a CardChanges,
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub authors_note: &'a str,
    pub current_objectives: &'a [Objective],
    pub objective_progress: &'a ObjectiveProgress,
    pub due_nudges: &'a [String],
    // jscpd:ignore-end
    pub direction: Option<&'a str>,
}

pub struct ObjectiveCheckHookInput<'a> {
    pub world: &'a WorldCard,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
    pub room: &'a Room,
    pub all_characters: &'a [CharacterCard],
    pub characters_present: &'a [CharacterCard],
    pub persona: &'a PersonaCard,
    pub history: &'a [StoryRow],
    pub memory_entries: &'a MemoryEntries,
    pub card_changes: &'a CardChanges,
    pub loaded_entries: &'a LoadedEntries,
    pub held_by_repeating_triggers: &'a BTreeSet<LoadedEntryKey>,
    pub authors_note: &'a str,
    pub objective_progress: &'a ObjectiveProgress,
}

#[derive(Clone, Debug, PartialEq)]
#[cfg_attr(any(test, feature = "testing"), derive(Default))]
pub struct AgentSettings {
    pub preset: Option<String>,
    pub call: CallSettings,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct AgentConfig {
    pub name: String,
    pub agent_type: String,
    pub enabled: bool,
}

impl AgentConfig {
    pub fn defaults() -> Vec<Self> {
        vec![
            Self {
                name: "quantifier".to_string(),
                agent_type: "quantifier".to_string(),
                enabled: true,
            },
            Self {
                name: "objective_check".to_string(),
                agent_type: "objective_check".to_string(),
                enabled: true,
            },
            Self {
                name: "options".to_string(),
                agent_type: "options".to_string(),
                enabled: true,
            },
        ]
    }
}

#[derive(Clone, Debug, PartialEq)]
pub struct OfferedSet(pub Vec<String>);
