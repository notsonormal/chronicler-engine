//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::trigger::Trigger;
use crate::domain::model::utils::game_rules::{trigger_condition_matches, GameWorld};

/// Returns every nudge Trigger that is due to show in the prompt for `state`, in World Trigger
/// order. Shares `trigger_condition_matches` with `evaluate_triggers`.
pub fn due_nudges<'a>(state: &SwipeState, world: &GameWorld<'a>) -> Vec<&'a Trigger> {
    let current_region_id = state.current_region_id(world.map);
    world
        .triggers
        .iter()
        .filter(|trigger| nudge_is_due(trigger, state, current_region_id, world))
        .collect()
}

pub(super) fn nudge_narration_count(trigger: &Trigger, state: &SwipeState) -> Option<u32> {
    match trigger.objective.as_deref() {
        Some(objective_key) => state.objectives.current_narrations(objective_key),
        None => Some(state.narration_count),
    }
}

fn nudge_is_due(
    trigger: &Trigger,
    state: &SwipeState,
    current_region_id: Option<&str>,
    world: &GameWorld<'_>,
) -> bool {
    if trigger
        .nudge
        .as_deref()
        .is_none_or(|text| text.trim().is_empty())
    {
        return false;
    }
    if let Some(every) = trigger.every {
        if every == 0 {
            tracing::warn!(
                trigger_key = %trigger.key,
                reason = "invalid_nudge_every",
                "Nudge Trigger skipped: every must be at least 1"
            );
            return false;
        }
        if !trigger_condition_matches(trigger, state, current_region_id, world) {
            return false;
        }
        let Some(count) = nudge_narration_count(trigger, state) else {
            return false;
        };
        return match state.nudge_first_shown.get(&trigger.key) {
            None => true,
            Some(&first) => count >= first && (count - first) % every == 0,
        };
    }
    if state.fired_triggers.contains(&trigger.key) {
        tracing::debug!(
            trigger_key = %trigger.key,
            character_id = %trigger.character_id.as_deref().unwrap_or(""),
            trigger = %trigger.display_name(),
            reason = "already_fired",
            "Nudge Trigger skipped"
        );
        return false;
    }
    trigger_condition_matches(trigger, state, current_region_id, world)
}
