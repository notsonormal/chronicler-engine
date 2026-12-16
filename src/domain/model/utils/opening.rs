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
    if world.scenarios.is_empty() {
        let state = SwipeState::starting(None, &known_character_ids, DEFAULT_START_ROOM_ID);
        let swipe = Swipe::new("", Maker::WorldOpening, state);
        return Message::new(MessageType::Narration, MessageKind::Narration, swipe);
    }
    let swipes = world
        .scenarios
        .iter()
        .map(|scenario| opening_swipe(scenario, persona_name, &known_character_ids))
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
) -> Swipe {
    let text = TemplateVars::new(persona_name).render(&scenario.text);
    let state = SwipeState::starting(
        Some(scenario),
        known_character_ids,
        &scenario.starting_room_id,
    );
    Swipe::new(text, Maker::WorldOpening, state)
}

/// The World description as the player reads it above the opening, with the opening's
/// template variables.
pub fn shown_world_description(world: &WorldCard, persona_name: &str) -> Option<String> {
    let description = TemplateVars::new(persona_name).render(&world.description);
    (!description.trim().is_empty()).then_some(description)
}
