//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;

use crate::domain::model::agent::Kind;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::map::MapDef;
use crate::domain::model::quantifier::{
    CharacterTransition, CharacterTransitions, CharacterTransitionType, QuantifierResult,
};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::state::event_record::{EventRecord, TriggerRef};
use crate::domain::model::template::TemplateVars;
use crate::domain::model::trigger::Trigger;
use crate::domain::model::utils::added_rooms::{add_room, room_id_named};
use crate::error::Result;
#[cfg(feature = "diagnostics")]
use crate::error::{EngineError, InternalError};

/// For an answer that names a new place and gives no description.
const ADDED_ROOM_FALLBACK_DESCRIPTION: &str = "A place you have never seen before.";

#[derive(Debug, Clone, Copy)]
pub struct GameWorld<'a> {
    pub map: &'a MapDef,
    pub characters: &'a HashMap<String, CharacterCard>,
    pub persona_name: &'a str,
}

/// The rules write no story: the caller saves `state` and, when `fired` is set,
/// orders the event generation.
#[derive(Debug, Clone, PartialEq)]
pub struct RulesOutcome {
    pub state: SwipeState,
    /// The Trigger that fired, with its direction rendered. An event generation fires none.
    pub fired: Option<EventRecord>,
}

/// An event generation moves nobody and fires no Trigger; every other kind runs
/// movement, the Characters present, the Trigger and the encounters. `Err` is the
/// contradiction of the consistency check, on the state the rules leave.
///
/// The Trigger reads `times_met` before the Character events advance it; swapping the
/// two suppresses every first-encounter Trigger.
pub fn apply(
    mut state: SwipeState,
    result: &QuantifierResult,
    world: &GameWorld<'_>,
    kind: Kind,
) -> Result<RulesOutcome> {
    let is_event = kind == Kind::Event;
    let previous_character_ids: Vec<String> = state
        .scene
        .characters_present
        .iter()
        .map(|character| character.id.clone())
        .collect();

    if !is_event {
        let destination = result.destination.as_deref().map(str::trim);
        if let Some(destination) = destination.filter(|destination| !destination.is_empty()) {
            attempt_movement(
                &mut state,
                destination,
                result.new_room_description.as_deref(),
                world.map,
            );
        }
    }
    assert_state_consistency(&state, world.map, world.characters)?;

    state.scene.characters_present = result
        .present
        .iter()
        .filter_map(|id| world.characters.get(id).cloned())
        .collect();

    let fired = if is_event {
        None
    } else {
        fired_trigger(&state, world)
    };
    state.event_record = fired.clone();

    let events = CharacterTransitions::from_diff(&previous_character_ids, &result.present);
    apply_character_transitions(&mut state, &events.events);
    assert_state_consistency(&state, world.map, world.characters)?;

    Ok(RulesOutcome { state, fired })
}

fn fired_trigger(state: &SwipeState, world: &GameWorld<'_>) -> Option<EventRecord> {
    evaluate_triggers(state, world.characters)
        .into_iter()
        .next()
        .map(|(character, trigger, index)| EventRecord {
            trigger: TriggerRef {
                character_id: character.id,
                trigger_idx: index,
                trigger_name: trigger.narration.name.clone(),
                trigger_repeat: trigger.repeat,
            },
            header_name: trigger.narration.name,
            direction: TemplateVars::new(world.persona_name)
                .render(&trigger.narration.narration_prompt),
        })
}

/// The player walks to the Room the destination names, else to a new added Room. The
/// description is read only for the new Room.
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
        add_room(state, map, destination, description)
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

/// The results follow the Characters in the order of their id, then the Triggers of each
/// Character in file order, so one state fires the same Trigger on every read of the World.
/// Each result carries the Trigger's index on its Character's Trigger list.
fn evaluate_triggers(
    state: &SwipeState,
    characters: &HashMap<String, CharacterCard>,
) -> Vec<(CharacterCard, Trigger, usize)> {
    let current_room_id = &state.movement.current_room_id;
    let mut results = Vec::new();

    for character in CharacterCard::in_id_order(characters.values()) {
        for (index, trigger) in character.triggers.iter().enumerate() {
            if trigger
                .room_id
                .as_deref()
                .is_some_and(|room_id| room_id != current_room_id)
            {
                tracing::debug!(
                    character_id = %character.id,
                    trigger = %trigger.narration.name,
                    reason = "room_mismatch",
                    "Trigger skipped"
                );
                continue;
            }

            if !state
                .encounters
                .check_condition(&character.id, &trigger.requirement)
            {
                tracing::debug!(
                    character_id = %character.id,
                    trigger = %trigger.narration.name,
                    reason = "condition_not_met",
                    "Trigger skipped"
                );
                continue;
            }

            if !trigger.repeat && state.encounters.is_trigger_fired(&character.id, index) {
                tracing::debug!(
                    character_id = %character.id,
                    trigger = %trigger.narration.name,
                    reason = "already_fired",
                    "Trigger skipped"
                );
                continue;
            }

            results.push((character.clone(), trigger.clone(), index));
        }
    }

    results
}

/// The "last Narration after last player Input" ordering over the story is not
/// a global invariant: `POST /history/delete` legitimately pops a trailing
/// Narration, so a state whose last Message is an Input is a valid rest state.
/// This check therefore omits it.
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
    for character in &state.scene.characters_present {
        if !characters.contains_key(&character.id) {
            return Err(EngineError::Internal(InternalError::new(format!(
                "characters_present contains Character '{}' which is not in the characters map",
                character.id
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
