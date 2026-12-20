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

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(tag = "state", rename_all = "snake_case")]
pub enum DebugObjectiveState {
    Waiting,
    Current { narrations: u32 },
    Done,
    Skipped,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct DebugObjectiveView {
    pub key: String,
    #[serde(flatten)]
    pub progress: DebugObjectiveState,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub quote: Option<String>,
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
    /// Every Objective of the World, in the World's list order, with its lifecycle state
    /// and Narration count when current.
    pub objectives: Vec<DebugObjectiveView>,
    pub narration_history_tail: Vec<StoryRow>,
    pub narration_history_length: usize,
    pub added_rooms: Vec<String>,
    pub added_room_count: usize,
    pub last_error: Option<String>,
    pub backend_name: Option<String>,
    pub model_name: Option<String>,
    pub current_options: Vec<String>,
}
