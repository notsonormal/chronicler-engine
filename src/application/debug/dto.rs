//! [DOC: docs/diataxis/reference/frontend/http_routes.md]

use std::collections::{BTreeSet, HashMap};

use serde::Serialize;

use crate::domain::model::lorebook::{LoadedEntries, LoadedEntryKey};
use crate::domain::model::state::generation_status::{GenerationFailure, Step};
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::trigger::Encounter;

#[derive(Debug, Clone, PartialEq, Serialize)]
pub enum DebugStatus {
    /// No Job runs and the last one did not fail.
    Idle,
    /// A Job runs.
    Busy,
    /// The last Job failed, and the Game keeps the failure.
    Failed(GenerationFailure),
}

#[derive(Clone, Serialize)]
pub struct DebugStateView {
    pub current_room_id: String,
    pub characters_present: Vec<String>,
    pub generation_status: DebugStatus,
    pub step: Option<Step>,
    pub encounters: HashMap<String, Encounter>,
    pub fired_triggers: BTreeSet<String>,
    pub loaded_entries: LoadedEntries,
    pub held_by_repeating_triggers: BTreeSet<LoadedEntryKey>,
    /// The key of the current Objective, `None` when none is current.
    pub objective: Option<String>,
    /// The Narrations since the current Objective became current.
    pub objective_narrations: Option<u32>,
    pub narration_history_tail: Vec<StoryRow>,
    pub narration_history_length: usize,
    pub added_rooms: Vec<String>,
    pub added_room_count: usize,
    pub last_error: Option<String>,
    pub backend_name: Option<String>,
    pub model_name: Option<String>,
    pub current_options: Vec<String>,
}
