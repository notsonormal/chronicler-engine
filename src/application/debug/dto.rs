//! [DOC: docs/diataxis/reference/frontend/http_routes.md]

use std::collections::{BTreeSet, HashMap};

use serde::Serialize;

use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::state::generation_status::{GenerationStatus, Step};
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::trigger::Encounter;

#[derive(Clone, Serialize)]
pub struct DebugStateView {
    pub current_room_id: String,
    pub characters_present: Vec<String>,
    pub generation_status: GenerationStatus,
    pub step: Option<Step>,
    pub encounters: HashMap<String, Encounter>,
    pub fired_triggers: BTreeSet<String>,
    pub loaded_entries: LoadedEntries,
    pub held_by_repeating_triggers: BTreeSet<LoadedEntryKey>,
    pub narration_history_tail: Vec<StoryRow>,
    pub narration_history_length: usize,
    pub added_rooms: Vec<String>,
    pub added_room_count: usize,
    pub last_error: Option<String>,
    pub backend_name: Option<String>,
    pub model_name: Option<String>,
    pub current_options: Vec<String>,
}
