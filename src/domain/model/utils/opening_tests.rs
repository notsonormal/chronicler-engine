use std::collections::HashMap;

use crate::domain::model::utils::opening::opening_message;
use crate::domain::model::world::WorldCard;

#[test]
fn a_world_without_scenarios_opens_on_one_empty_swipe_in_the_start_room() {
    let world = WorldCard {
        name: "Test World".to_string(),
        ..Default::default()
    };

    let opening = opening_message(&world, "Julian", &HashMap::new());

    assert_eq!(opening.swipes.len(), 1);
    assert_eq!(opening.active_swipe_index, 0);
    assert_eq!(opening.swipes[0].text, "");
    assert_eq!(opening.swipes[0].state.movement.current_room_id, "start");
}

#[test]
fn scenario_opening_text_loads_named_keyed_entries_at_message_zero() {
    use crate::domain::model::lorebook::{
        CharacterMode, EntryMode, LoadedEntryKey, LoreEntry, Lorebook,
    };
    use crate::domain::model::scenario::StartingScenario;
    use crate::test_support::TestCharacter;

    let mut world = WorldCard {
        name: "Test World".to_string(),
        lorebook: Lorebook {
            character_modes: vec![
                CharacterMode {
                    character_id: "laurie".to_string(),
                    mode: EntryMode::AlwaysOn,
                    keys: vec![],
                },
                CharacterMode {
                    character_id: "katryn".to_string(),
                    mode: EntryMode::Keyed,
                    keys: vec![],
                },
            ],
            entries: vec![LoreEntry {
                key: "rosa_gate".to_string(),
                name: "ROSA Gate".to_string(),
                text: "Sealed gate.".to_string(),
                mode: EntryMode::Keyed,
                keys: vec!["the iron gate".to_string()],
            }],
        },
        scenarios: vec![StartingScenario {
            id: "s1".to_string(),
            name: "Start".to_string(),
            description: String::new(),
            starting_room_id: "start".to_string(),
            text: "{{user}} and Laurie pass Katryn at the iron gate.".to_string(),
            characters_present: vec!["laurie".to_string()],
            fired_triggers: vec![],
            objective: None,
        }],
        ..Default::default()
    };
    world.default_scenario_id = Some("s1".to_string());
    let characters = [
        TestCharacter::named("laurie", "Laurie"),
        TestCharacter::named("katryn", "Katryn Vance"),
    ]
    .into_iter()
    .map(|c| (c.id.clone(), c))
    .collect();

    let opening = opening_message(&world, "Julian", &characters);
    let loaded = &opening.swipes[0].state.loaded_entries;
    assert_eq!(
        loaded.get(&LoadedEntryKey::Character("katryn".to_string())),
        Some(0)
    );
    assert_eq!(
        loaded.get(&LoadedEntryKey::Lore("rosa_gate".to_string())),
        Some(0)
    );
    assert_eq!(
        loaded.get(&LoadedEntryKey::Character("laurie".to_string())),
        None
    );
}
