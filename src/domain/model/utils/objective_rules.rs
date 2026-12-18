//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::BTreeSet;

use crate::domain::model::lorebook::LoadedEntryKey;
use crate::domain::model::objective::Objective;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::utils::game_rules::{record_trigger_loads, GameWorld};

/// The Objective that the state holds as current. A key that the World lacks is logged and
/// reads as no Objective, as a missing Character does.
pub(super) fn current<'a>(state: &SwipeState, world: &GameWorld<'a>) -> Option<&'a Objective> {
    let progress = state.objective.as_ref()?;
    let objective = progress.current(world.objectives);
    if objective.is_none() && progress.current_key().is_some() {
        tracing::warn!(
            reason = "missing_objective",
            "Objective skipped: the Swipe state names an Objective that the World lacks"
        );
    }
    objective
}

pub(super) fn count_narration(state: &mut SwipeState) {
    if let Some(progress) = state.objective.as_mut() {
        progress.count_narration();
    }
}

/// Moves to the next Objective and loads the entries that its direction names, anchored at the
/// Message that finished the earlier Objective. Returns the key of the Trigger that ends the
/// new Objective, if it has one.
pub(super) fn advance<'a>(
    state: &mut SwipeState,
    world: &GameWorld<'a>,
    current_message: i64,
    kept_history_floor: i64,
) -> Option<&'a str> {
    let next = state.objective.as_mut()?.advance(world.objectives)?;
    let named_by_direction = world.lorebook.matching_keyed_entries(
        world
            .characters
            .iter()
            .map(|(id, card)| (id.as_str(), card.sheet.name.as_str())),
        &next.direction,
    );
    record_trigger_loads(
        state,
        named_by_direction
            .into_iter()
            .collect::<Vec<LoadedEntryKey>>(),
        false,
        &BTreeSet::new(),
        &mut BTreeSet::new(),
        current_message,
        kept_history_floor,
    );
    next.done_by.as_deref()
}
