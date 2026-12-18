//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::{HashMap, HashSet};

use crate::domain::model::character::CharacterCard;
use crate::domain::model::message::{Maker, Message, Swipe};
use crate::domain::model::scenario::StartingScenario;
use crate::domain::model::state::message_types::{MessageKind, MessageType};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;

const DEFAULT_START_ROOM_ID: &str = "start";

/// Every Message holds a Swipe, so a World with no Scenario opens on one empty Swipe under the
/// World description.
pub fn opening_message(
    world: &WorldCard,
    persona_name: &str,
    characters: &HashMap<String, CharacterCard>,
) -> Message {
    let known_character_ids: HashSet<String> = characters.keys().cloned().collect();
    let known_trigger_keys: HashSet<String> =
        world.triggers.iter().map(|t| t.key.clone()).collect();
    if world.scenarios.is_empty() {
        let mut state = SwipeState::starting(
            None,
            &known_character_ids,
            &known_trigger_keys,
            &world.lorebook,
            &world.objectives,
            DEFAULT_START_ROOM_ID,
        );
        record_direction_loads(&mut state, world, characters);
        let swipe = Swipe::new("", Maker::WorldOpening, state);
        return Message::new(MessageType::Narration, MessageKind::Narration, swipe);
    }
    let swipes = world
        .scenarios
        .iter()
        .map(|scenario| {
            opening_swipe(
                scenario,
                persona_name,
                &known_character_ids,
                &known_trigger_keys,
                characters,
                world,
            )
        })
        .collect();
    Message::with_swipes(
        MessageType::Narration,
        MessageKind::Narration,
        swipes,
        world.default_scenario_index(),
    )
}

fn opening_swipe(
    scenario: &StartingScenario,
    persona_name: &str,
    known_character_ids: &HashSet<String>,
    known_trigger_keys: &HashSet<String>,
    characters: &HashMap<String, CharacterCard>,
    world: &WorldCard,
) -> Swipe {
    let text = TemplateVars::new(persona_name).render(&scenario.text);
    let mut state = SwipeState::starting(
        Some(scenario),
        known_character_ids,
        known_trigger_keys,
        &world.lorebook,
        &world.objectives,
        &scenario.starting_room_id,
    );
    world.lorebook.record_matches_at(
        characters
            .iter()
            .map(|(id, card)| (id.as_str(), card.sheet.name.as_str())),
        &text,
        0,
        &mut state.loaded_entries,
    );
    record_direction_loads(&mut state, world, characters);
    Swipe::new(text, Maker::WorldOpening, state)
}

/// An Objective that the Game starts at loads the entries that its direction names at Message 0,
/// as an Objective that becomes current does later.
fn record_direction_loads(
    state: &mut SwipeState,
    world: &WorldCard,
    characters: &HashMap<String, CharacterCard>,
) {
    let Some(objective) = state
        .objective
        .as_ref()
        .and_then(|progress| progress.current(&world.objectives))
    else {
        return;
    };
    world.lorebook.record_matches_at(
        characters
            .iter()
            .map(|(id, card)| (id.as_str(), card.sheet.name.as_str())),
        &objective.direction,
        0,
        &mut state.loaded_entries,
    );
}

pub fn shown_world_description(world: &WorldCard, persona_name: &str) -> Option<String> {
    let description = TemplateVars::new(persona_name).render(&world.description);
    (!description.trim().is_empty()).then_some(description)
}
