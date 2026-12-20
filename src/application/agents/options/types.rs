//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::application::agents::room_context::AgentRoomContext;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::LoadedEntries;
use crate::domain::model::objective::Objective;
use crate::domain::model::settings::{NarrativePerspective, NarrativeTense};
use crate::domain::model::world::WorldCard;

#[derive(Clone)]
pub struct OptionsPromptContext<'a> {
    pub world: &'a WorldCard,
    pub all_characters: &'a [CharacterCard],
    pub loaded_entries: &'a LoadedEntries,
    pub room_context: AgentRoomContext<'a>,
    pub options_prompt_override: Option<String>,
    pub option_count: u32,
    pub authors_note: &'a str,
    pub objective: Option<&'a Objective>,
    pub direction: Option<&'a str>,
    pub narrative_perspective: NarrativePerspective,
    pub narrative_tense: NarrativeTense,
}
