//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::{BTreeSet, HashMap};

use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::{LoadedEntryKey, Lorebook};
use crate::domain::model::objective::{CompletedObjective, Objective};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::utils::game_rules::{record_trigger_loads, GameWorld};

pub(super) fn count_narration(state: &mut SwipeState) {
    state.objectives.count_narration();
}

/// Logs a warning for each `Current` Objective key in `state` that the World lacks.
pub(super) fn warn_missing_current(state: &SwipeState, objectives: &[Objective]) {
    for (key, obj_state) in state.objectives.iter() {
        if obj_state.is_current() && !objectives.iter().any(|objective| objective.key == key) {
            tracing::warn!(
                objective_key = %key,
                reason = "missing_objective",
                "Objective skipped: the Swipe state names an Objective that the World lacks"
            );
        }
    }
}

/// Records any keyed entries matched in `objective.direction` when `objective` becomes current
/// at `current_message`. Objective `material` is rendered directly inside `<ObjectiveStarted>`
/// (and post-cut re-inclusion while current), never inserted into `state.loaded_entries`.
pub(super) fn record_objective_start_loads(
    state: &mut SwipeState,
    objective: &Objective,
    lorebook: &Lorebook,
    characters: &HashMap<String, CharacterCard>,
    current_message: i64,
    kept_history_floor: i64,
) {
    let mut keys: BTreeSet<LoadedEntryKey> = lorebook.matching_keyed_entries(
        characters
            .iter()
            .map(|(id, card)| (id.as_str(), card.sheet.name.as_str())),
        &objective.direction,
    );
    for lore_key in &objective.material {
        keys.remove(&LoadedEntryKey::Lore(lore_key.clone()));
        if lorebook.entry(lore_key).is_none() {
            tracing::warn!(
                objective_key = %objective.key,
                lore_key = %lore_key,
                reason = "missing_material_lore",
                "Objective material skipped: lore entry is missing from the World"
            );
        }
    }
    record_trigger_loads(
        state,
        keys.into_iter().collect(),
        false,
        &BTreeSet::new(),
        &mut BTreeSet::new(),
        current_message,
        kept_history_floor,
    );
}

/// Marks `done` Objectives as `Done`, skips their unended dependencies, and promotes ready
/// `Waiting` Objectives at `current_message`.
/// Returns newly promoted Objectives' `done_by` keys so they wait for the next apply.
pub(super) fn mark_done_and_promote<'a>(
    state: &mut SwipeState,
    done: &[CompletedObjective],
    world: &GameWorld<'a>,
    current_message: i64,
    kept_history_floor: i64,
) -> BTreeSet<&'a str> {
    warn_missing_current(state, world.objectives);
    let promoted = state
        .objectives
        .mark_done_and_promote(world.objectives, done, current_message);
    let mut held_back_done_by = BTreeSet::new();
    for objective in promoted {
        record_objective_start_loads(
            state,
            objective,
            world.lorebook,
            world.characters,
            current_message,
            kept_history_floor,
        );
        if let Some(done_by) = objective.done_by.as_deref() {
            held_back_done_by.insert(done_by);
        }
    }
    held_back_done_by
}
