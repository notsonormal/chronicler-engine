//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::{HashMap, HashSet};

use crate::domain::model::character::CharacterCard;
use crate::domain::model::lorebook::Lorebook;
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
        let state = SwipeState::starting(
            None,
            &known_character_ids,
            &known_trigger_keys,
            &world.lorebook,
            DEFAULT_START_ROOM_ID,
        );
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
                &world.lorebook,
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
    lorebook: &Lorebook,
) -> Swipe {
    let text = TemplateVars::new(persona_name).render(&scenario.text);
    let mut state = SwipeState::starting(
        Some(scenario),
        known_character_ids,
        known_trigger_keys,
        lorebook,
        &scenario.starting_room_id,
    );
    lorebook.record_matches_at(
        characters
            .iter()
            .map(|(id, card)| (id.as_str(), card.sheet.name.as_str())),
        &text,
        0,
        &mut state.loaded_entries,
    );
    Swipe::new(text, Maker::WorldOpening, state)
}

pub fn shown_world_description(world: &WorldCard, persona_name: &str) -> Option<String> {
    let description = TemplateVars::new(persona_name).render(&world.description);
    (!description.trim().is_empty()).then_some(description)
}
