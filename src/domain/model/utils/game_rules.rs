//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::{BTreeSet, HashMap};

use crate::domain::model::agent::Kind;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::{EntryMode, LoadedEntryKey, Lorebook};
use crate::domain::model::map::MapDef;
use crate::domain::model::objective::{CompletedObjective, Objective};
use crate::domain::model::quantifier::{
    CharacterTransition, CharacterTransitions, CharacterTransitionType, QuantifierResult,
};
use crate::domain::model::state::event_record::EventRecord;
use crate::domain::model::state::objective_progress::ObjectiveState;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::template::TemplateVars;
use crate::domain::model::trigger::Trigger;
use crate::domain::model::utils::added_rooms::{add_room, room_id_named};
use crate::domain::model::utils::nudge_rules::nudge_narration_count;
pub use crate::domain::model::utils::nudge_rules::due_nudges;
use crate::domain::model::utils::objective_rules;
use crate::error::Result;
#[cfg(feature = "diagnostics")]
use crate::error::{EngineError, InternalError};

const ADDED_ROOM_FALLBACK_DESCRIPTION: &str = "A place you have never seen before.";

#[derive(Debug, Clone, Copy)]
pub struct GameWorld<'a> {
    pub map: &'a MapDef,
    pub characters: &'a HashMap<String, CharacterCard>,
    pub triggers: &'a [Trigger],
    pub objectives: &'a [Objective],
    pub lorebook: &'a Lorebook,
    pub persona_name: &'a str,
}

#[derive(Debug, Clone, PartialEq)]
pub struct RulesOutcome {
    pub state: SwipeState,
    /// Always `None` for `Kind::Event` generations, which never chain another Trigger.
    pub fired: Option<EventRecord>,
}

/// Triggers read `times_met` before Character events advance it; swapping suppresses
/// first-encounter Triggers.
///
/// Objective order: count (Narration only), mark `done_objectives`, evaluate Triggers, then
/// end `done_by` Triggers without an event Narration. Newly promoted `done_by` Triggers wait.
pub fn apply(
    mut state: SwipeState,
    result: &QuantifierResult,
    done_objectives: &[CompletedObjective],
    world: &GameWorld<'_>,
    kind: Kind,
    current_message: i64,
    kept_history_floor: i64,
) -> Result<RulesOutcome> {
    let is_event = kind == Kind::Event;
    let previous_character_ids = state.scene.characters_present.clone();
    // Nudges show against the Narration's starting state, so consume them and anchor their
    // first showing from that same state before movement, transitions, or counts advance.
    let due_on_start: Vec<(&Trigger, Option<u32>)> = if kind == Kind::Narration {
        due_nudges(&state, world)
            .into_iter()
            .map(|trigger| (trigger, nudge_narration_count(trigger, &state)))
            .collect()
    } else {
        Vec::new()
    };

    if !is_event {
        apply_movement_if_named(&mut state, result, world.map);
    }
    assert_state_consistency(&state, world.map, world.characters)?;

    state.scene.characters_present = result
        .present
        .iter()
        .filter(|id| world.characters.contains_key(id.as_str()))
        .cloned()
        .collect();

    if kind == Kind::Narration {
        state.narration_count = state.narration_count.saturating_add(1);
        objective_rules::count_narration(&mut state);
    }
    let held_back_done_by = objective_rules::mark_done_and_promote(
        &mut state,
        done_objectives,
        world,
        current_message,
        kept_history_floor,
    );

    let fired = if is_event {
        None
    } else {
        let matching = evaluate_triggers(&state, world, &held_back_done_by);
        let fired = apply_matching_triggers(
            &mut state,
            world,
            &matching,
            &due_on_start,
            current_message,
            kept_history_floor,
        );
        let ended_by_immediate_triggers =
            objectives_done_by_immediate_triggers(&state, &matching, world);
        if !ended_by_immediate_triggers.is_empty() {
            objective_rules::mark_done_and_promote(
                &mut state,
                &ended_by_immediate_triggers,
                world,
                current_message,
                kept_history_floor,
            );
        }
        fired
    };
    state.event_record = fired.clone();

    let events = CharacterTransitions::from_diff(&previous_character_ids, &result.present);
    apply_character_transitions(&mut state, &events.events);
    assert_state_consistency(&state, world.map, world.characters)?;

    Ok(RulesOutcome { state, fired })
}

/// Returns the keys of `Current` Objectives whose `done_by` matches `trigger_key`.
/// Called when an event Narration finishes saving its state (Decision 17).
pub fn objectives_done_by(
    state: &SwipeState,
    trigger_key: &str,
    objectives: &[Objective],
) -> Vec<CompletedObjective> {
    objectives
        .iter()
        .filter(|objective| {
            state.objectives.is_current(&objective.key)
                && objective.done_by.as_deref() == Some(trigger_key)
        })
        .map(|objective| CompletedObjective::without_quote(objective.key.clone()))
        .collect()
}

fn objectives_done_by_immediate_triggers(
    state: &SwipeState,
    matching: &[&Trigger],
    world: &GameWorld<'_>,
) -> Vec<CompletedObjective> {
    let mut ended = Vec::new();
    for objective in state.objectives.current_objectives(world.objectives) {
        let Some(done_by) = objective.done_by.as_deref() else {
            continue;
        };
        let Some(trigger) = world.triggers.iter().find(|trigger| trigger.key == done_by) else {
            tracing::warn!(
                objective_key = %objective.key,
                trigger_key = %done_by,
                reason = "missing_done_by_trigger",
                "Objective cannot end: the World has no Trigger with the key of its done_by"
            );
            continue;
        };
        let matched = matching.iter().any(|matched| matched.key == done_by);
        // Decision 17: a `done_by` Trigger with an event Narration ends its Objective in the
        // event Narration's Swipe state, never in the matching Narration's state.
        if matched && trigger.narration.is_none() {
            ended.push(CompletedObjective::without_quote(objective.key.clone()));
        }
    }
    ended
}

fn apply_movement_if_named(state: &mut SwipeState, result: &QuantifierResult, map: &MapDef) {
    let Some(destination) = result
        .destination
        .as_deref()
        .map(str::trim)
        .filter(|destination| !destination.is_empty())
    else {
        return;
    };
    let room_before = state.movement.current_room_id.clone();
    attempt_movement(
        state,
        destination,
        result.new_room_description.as_deref(),
        map,
    );
    if state.movement.current_room_id != room_before {
        state.movement.player_chosen_room = false;
    }
}

fn apply_matching_triggers(
    state: &mut SwipeState,
    world: &GameWorld<'_>,
    matching: &[&Trigger],
    due_on_start: &[(&Trigger, Option<u32>)],
    current_message: i64,
    kept_history_floor: i64,
) -> Option<EventRecord> {
    let previously_held = std::mem::take(&mut state.held_by_repeating_triggers);
    let mut new_held = BTreeSet::new();
    let mut fired_event = None;

    for (trigger, start_count) in due_on_start {
        let loaded = resolved_trigger_loads(trigger, world);
        record_trigger_loads(
            state,
            loaded,
            trigger.every.is_some(),
            &previously_held,
            &mut new_held,
            current_message,
            kept_history_floor,
        );
        if trigger.every.is_some() {
            if let Some(count) = *start_count {
                state
                    .nudge_first_shown
                    .entry(trigger.key.clone())
                    .or_insert(count);
            }
        } else {
            state.fired_triggers.insert(trigger.key.clone());
        }
    }

    for trigger in matching {
        let loaded = resolved_trigger_loads(trigger, world);
        record_trigger_loads(
            state,
            loaded,
            trigger.repeat,
            &previously_held,
            &mut new_held,
            current_message,
            kept_history_floor,
        );
        if let Some(narration) = &trigger.narration {
            if fired_event.is_none() {
                fired_event = Some(EventRecord {
                    trigger_key: trigger.key.clone(),
                    repeat: trigger.repeat,
                    header_name: narration.name.clone(),
                    direction: TemplateVars::new(world.persona_name)
                        .render(&narration.narration_prompt),
                });
            }
        } else if !trigger.repeat {
            state.fired_triggers.insert(trigger.key.clone());
        }
    }

    state.held_by_repeating_triggers = new_held;
    fired_event
}

fn resolved_trigger_loads(trigger: &Trigger, world: &GameWorld<'_>) -> Vec<LoadedEntryKey> {
    let mut keys = Vec::new();
    for character_id in &trigger.loads.characters {
        if !world.characters.contains_key(character_id) {
            tracing::warn!(
                trigger_key = %trigger.key,
                character_id = %character_id,
                reason = "missing_loaded_character",
                "Trigger load skipped: Character is missing from the World"
            );
            continue;
        }
        if world.lorebook.is_character_keyed(character_id) {
            keys.push(LoadedEntryKey::Character(character_id.clone()));
        }
    }
    for lore_key in &trigger.loads.lore {
        let Some(entry) = world.lorebook.entry(lore_key) else {
            tracing::warn!(
                trigger_key = %trigger.key,
                lore_key = %lore_key,
                reason = "missing_loaded_lore",
                "Trigger load skipped: lore entry is missing from the World"
            );
            continue;
        };
        if entry.mode == EntryMode::Keyed {
            keys.push(LoadedEntryKey::Lore(lore_key.clone()));
        }
    }
    keys
}

pub(super) fn record_trigger_loads(
    state: &mut SwipeState,
    entries: Vec<LoadedEntryKey>,
    repeat: bool,
    previously_held: &BTreeSet<LoadedEntryKey>,
    new_held: &mut BTreeSet<LoadedEntryKey>,
    current_message: i64,
    kept_history_floor: i64,
) {
    for key in entries {
        let should_reanchor = match state.loaded_entries.get(&key) {
            None => true,
            Some(at) => at < kept_history_floor && (!repeat || !previously_held.contains(&key)),
        };
        if should_reanchor {
            state
                .loaded_entries
                .set_anchor(key.clone(), current_message);
        }
        if repeat {
            new_held.insert(key);
        }
    }
}

fn attempt_movement(
    state: &mut SwipeState,
    destination: &str,
    new_room_description: Option<&str>,
    map: &MapDef,
) {
    let room_id = room_id_named(state, map, destination).unwrap_or_else(|| {
        let description = new_room_description
            .map(str::trim)
            .filter(|description| !description.is_empty())
            .unwrap_or(ADDED_ROOM_FALLBACK_DESCRIPTION);
        let region_id = state.current_region_id(map).map(str::to_string);
        add_room(state, map, destination, description, region_id)
    });
    state.movement.current_room_id = room_id;
}

fn apply_character_transitions(state: &mut SwipeState, events: &[CharacterTransition]) {
    for event in events {
        match event.event_type {
            CharacterTransitionType::Entered => {
                state
                    .encounters
                    .set_currently_meeting(&event.character_id, true);
                state.encounters.increment_times_met(&event.character_id);
            }
            CharacterTransitionType::Left => {
                state
                    .encounters
                    .set_currently_meeting(&event.character_id, false);
            }
        }
    }
}

fn evaluate_triggers<'a>(
    state: &SwipeState,
    world: &GameWorld<'a>,
    held_back_done_by: &BTreeSet<&str>,
) -> Vec<&'a Trigger> {
    let current_region_id = state.current_region_id(world.map);
    world
        .triggers
        .iter()
        .filter(|trigger| trigger.nudge.is_none())
        .filter(|trigger| !held_back_done_by.contains(trigger.key.as_str()))
        .filter(|trigger| {
            if !trigger.repeat && state.fired_triggers.contains(&trigger.key) {
                tracing::debug!(
                    trigger_key = %trigger.key,
                    character_id = %trigger.character_id.as_deref().unwrap_or(""),
                    trigger = %trigger.display_name(),
                    reason = "already_fired",
                    "Trigger skipped"
                );
                return false;
            }
            trigger_condition_matches(trigger, state, current_region_id, world)
        })
        .collect()
}

pub(super) fn trigger_condition_matches(
    trigger: &Trigger,
    state: &SwipeState,
    current_region_id: Option<&str>,
    world: &GameWorld<'_>,
) -> bool {
    let trigger_name = trigger.display_name();
    let char_label = trigger.character_id.as_deref().unwrap_or("");

    if trigger.room_id.is_some() && trigger.region_id.is_some() {
        tracing::warn!(
            trigger_key = %trigger.key,
            reason = "both_room_and_region",
            "Trigger skipped: both room_id and region_id are set"
        );
        return false;
    }
    if !matches_objective(trigger, state, world) {
        return false;
    }
    if !matches_character_requirement(trigger, state, world, trigger_name) {
        return false;
    }
    if !matches_room(trigger, state, world, char_label, trigger_name) {
        return false;
    }
    if !matches_region(trigger, current_region_id, world, char_label, trigger_name) {
        return false;
    }
    true
}

fn matches_objective(trigger: &Trigger, state: &SwipeState, world: &GameWorld<'_>) -> bool {
    let Some(objective_key) = trigger.objective.as_deref() else {
        if trigger.after.is_some() {
            tracing::warn!(
                trigger_key = %trigger.key,
                reason = "after_without_objective",
                "Trigger skipped: after needs an Objective"
            );
            return false;
        }
        return true;
    };
    if !world
        .objectives
        .iter()
        .any(|objective| objective.key == objective_key)
    {
        tracing::warn!(
            trigger_key = %trigger.key,
            objective_key = %objective_key,
            reason = "missing_objective",
            "Trigger skipped: the World has no Objective with its key"
        );
        return false;
    }
    let Some(ObjectiveState::Current { narrations, .. }) = state.objectives.get(objective_key)
    else {
        tracing::debug!(
            trigger_key = %trigger.key,
            reason = "objective_not_current",
            "Trigger skipped"
        );
        return false;
    };
    let met = *narrations >= trigger.after.unwrap_or(0);
    if !met {
        tracing::debug!(
            trigger_key = %trigger.key,
            reason = "objective_not_reached",
            "Trigger skipped"
        );
    }
    met
}

fn matches_character_requirement(
    trigger: &Trigger,
    state: &SwipeState,
    world: &GameWorld<'_>,
    trigger_name: &str,
) -> bool {
    match (
        trigger.character_id.as_deref(),
        trigger.requirement.as_ref(),
    ) {
        (None, None) => true,
        (Some(character_id), Some(requirement)) => {
            if !world.characters.contains_key(character_id) {
                tracing::warn!(
                    trigger_key = %trigger.key,
                    character_id = %character_id,
                    reason = "missing_character",
                    "Trigger skipped: Character is missing from the World"
                );
                return false;
            }
            if !state.encounters.check_condition(character_id, requirement) {
                tracing::debug!(
                    trigger_key = %trigger.key,
                    character_id = %character_id,
                    trigger = %trigger_name,
                    reason = "condition_not_met",
                    "Trigger skipped"
                );
                return false;
            }
            true
        }
        _ => {
            tracing::warn!(
                trigger_key = %trigger.key,
                reason = "unpaired_character_requirement",
                "Trigger skipped: character_id and requirement must both be set or both omitted"
            );
            false
        }
    }
}

fn matches_room(
    trigger: &Trigger,
    state: &SwipeState,
    world: &GameWorld<'_>,
    char_label: &str,
    trigger_name: &str,
) -> bool {
    let Some(room_id) = trigger.room_id.as_deref() else {
        return true;
    };
    if world.map.get_room_by_id(room_id).is_none() {
        tracing::warn!(
            trigger_key = %trigger.key,
            room_id = %room_id,
            reason = "missing_room",
            "Trigger skipped: Room is missing from the World map"
        );
        return false;
    }
    if room_id != state.movement.current_room_id {
        tracing::debug!(
            trigger_key = %trigger.key,
            character_id = %char_label,
            trigger = %trigger_name,
            reason = "room_mismatch",
            "Trigger skipped"
        );
        return false;
    }
    true
}

fn matches_region(
    trigger: &Trigger,
    current_region_id: Option<&str>,
    world: &GameWorld<'_>,
    char_label: &str,
    trigger_name: &str,
) -> bool {
    let Some(region_id) = trigger.region_id.as_deref() else {
        return true;
    };
    if world.map.region_by_id(region_id).is_none() {
        tracing::warn!(
            trigger_key = %trigger.key,
            region_id = %region_id,
            reason = "missing_region",
            "Trigger skipped: Region is missing from the World map"
        );
        return false;
    }
    if current_region_id != Some(region_id) {
        tracing::debug!(
            trigger_key = %trigger.key,
            character_id = %char_label,
            trigger = %trigger_name,
            reason = "region_mismatch",
            "Trigger skipped"
        );
        return false;
    }
    true
}

#[cfg(feature = "diagnostics")]
pub(crate) fn assert_state_consistency(
    state: &SwipeState,
    map: &MapDef,
    characters: &HashMap<String, CharacterCard>,
) -> Result<()> {
    assert_room_exists(state, map)?;
    assert_character_consistency(state, characters)?;
    assert_encounters_consistency(state, characters)?;
    Ok(())
}

#[cfg(not(feature = "diagnostics"))]
pub(crate) fn assert_state_consistency(
    _state: &SwipeState,
    _map: &MapDef,
    _characters: &HashMap<String, CharacterCard>,
) -> Result<()> {
    Ok(())
}

#[cfg(feature = "diagnostics")]
fn assert_room_exists(state: &SwipeState, map: &MapDef) -> Result<()> {
    if state.room(map).is_none() {
        return Err(EngineError::Internal(InternalError::new(format!(
            "current_room_id '{}' not found in map or added_rooms",
            state.movement.current_room_id
        ))));
    }
    Ok(())
}

#[cfg(feature = "diagnostics")]
fn assert_character_consistency(
    state: &SwipeState,
    characters: &HashMap<String, CharacterCard>,
) -> Result<()> {
    for character_id in &state.scene.characters_present {
        if !characters.contains_key(character_id) {
            return Err(EngineError::Internal(InternalError::new(format!(
                "characters_present contains Character '{character_id}' which is not in the characters map",
            ))));
        }
    }
    Ok(())
}

#[cfg(feature = "diagnostics")]
fn assert_encounters_consistency(
    state: &SwipeState,
    characters: &HashMap<String, CharacterCard>,
) -> Result<()> {
    for character_id in state.encounters.characters.keys() {
        if !characters.contains_key(character_id) {
            return Err(EngineError::Internal(InternalError::new(format!(
                "encounters references unknown Character '{character_id}'"
            ))));
        }
    }
    Ok(())
}
