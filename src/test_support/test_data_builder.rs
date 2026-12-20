#![allow(clippy::expect_used)]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::game::GameId;
use crate::domain::model::lorebook::Lorebook;
use crate::domain::model::map::{MapDef, Overworld, Region, Room};
use crate::domain::model::objective::Objective;
use crate::domain::model::trigger::Trigger;
use crate::domain::model::world::WorldCard;

pub struct TestDataBuilder {
    world: WorldCard,
    map: MapDef,
    persona: PersonaCard,
    characters: Vec<CharacterCard>,
    room_characters: Vec<String>,
}

impl TestDataBuilder {
    pub fn default_test() -> Self {
        let world = WorldCard {
            key: "test".to_string(),
            name: "Test World".to_string(),
            description: "A test world".to_string(),
            scenarios: vec![crate::domain::model::scenario::StartingScenario {
                id: "test_intro".to_string(),
                name: "Test World Introduction".to_string(),
                description: "A simple test scenario for validation".to_string(),
                starting_room_id: "room_1".to_string(),
                text: "Welcome to the Test World, {{user}}! You find yourself in a cozy room with wooden beams and a warm fire. The smell of fresh bread fills the air. A friendly innkeeper behind the bar glances your way and smiles."
                    .to_string(),
                characters_present: vec!["character_1".to_string()],
                fired_triggers: vec![],
                objectives: vec![],
            }],
            ..Default::default()
        };

        let test_room = Room {
            id: "room_1".to_string(),
            name: "Test Room".to_string(),
            description: "A test room for component tests.".to_string(),
            image_path: Some("data/images/test_room.png".to_string()),
            exits: std::collections::HashMap::new(),
            items: vec![],
            navigation_description: None,
            region_id: None,
        };

        let map = MapDef {
            overworld: Overworld {
                id: "test_overworld".to_string(),
                name: "Test Overworld".to_string(),
                regions: vec![Region {
                    id: "region_1".to_string(),
                    name: "Test Region".to_string(),
                    rooms: vec![test_room],
                }],
            },
        };

        let persona = PersonaCard {
            key: "test_player".to_string(),
            sheet: crate::domain::model::character::CharacterSheet {
                name: "Test Player".to_string(),
                description: "A test player".to_string(),
                personality: "Brave".to_string(),
                scenario: "Test scenario.".to_string(),
                example_dialogue: "Hello!".to_string(),
                secrets: String::new(),
                profile_image: None,
                headshot_image: None,
            },
            inventory: vec![],
            relationships: vec![],
        };

        let characters = vec![CharacterCard {
            id: "character_1".to_string(),
            sheet: crate::domain::model::character::CharacterSheet {
                name: "Test Character".to_string(),
                description: "A test Character".to_string(),
                personality: "Friendly".to_string(),
                scenario: "Test scenario.".to_string(),
                example_dialogue: "Hello there!".to_string(),
                secrets: String::new(),
                profile_image: Some("data/images/character.png".to_string()),
                headshot_image: Some("data/images/character_headshot.png".to_string()),
            },
            inventory: vec![],
            relationships: vec![],
        }];

        Self {
            world,
            map,
            persona,
            characters,
            room_characters: vec!["character_1".to_string()],
        }
    }

    pub fn world(mut self, world: WorldCard) -> Self {
        self.world = world;
        self
    }

    pub fn map(mut self, map: MapDef) -> Self {
        self.map = map;
        self
    }

    pub fn persona(mut self, persona: PersonaCard) -> Self {
        self.persona = persona;
        self
    }

    pub fn character(mut self, character: CharacterCard) -> Self {
        self.characters.push(character);
        self
    }

    pub fn characters(mut self, characters: Vec<CharacterCard>) -> Self {
        self.characters = characters;
        self
    }

    pub fn room_character(mut self, character_id: &str) -> Self {
        self.room_characters.push(character_id.to_string());
        self
    }

    pub fn trigger(mut self, trigger: Trigger) -> Self {
        self.world.triggers.push(trigger);
        self
    }

    pub fn triggers(mut self, triggers: Vec<Trigger>) -> Self {
        self.world.triggers = triggers;
        self
    }

    pub fn objectives(mut self, objectives: Vec<Objective>) -> Self {
        self.world.objectives = objectives;
        self
    }

    /// The Objective that a Game of the first Scenario starts at.
    pub fn starting_objective(mut self, key: &str) -> Self {
        self.world.scenarios[0].objectives = vec![key.to_string()];
        self
    }

    pub fn lorebook(mut self, lorebook: Lorebook) -> Self {
        self.world.lorebook = lorebook;
        self
    }

    /// Appends rather than replacing so the default starting room (`room_1`) stays reachable.
    pub fn room(mut self, room: Room) -> Self {
        let region = self
            .map
            .overworld
            .regions
            .get_mut(0)
            .expect("test map has at least one region");
        region.rooms.push(room);
        self
    }

    pub fn build(self) -> TestData {
        TestData {
            world: Arc::new(self.world),
            map: Arc::new(self.map),
            persona: Arc::new(self.persona),
            characters: self.characters,
            room_characters: self.room_characters,
        }
    }
}

#[derive(Clone)]
pub struct TestData {
    pub world: Arc<WorldCard>,
    pub map: Arc<MapDef>,
    pub persona: Arc<PersonaCard>,
    pub characters: Vec<CharacterCard>,
    pub room_characters: Vec<String>,
}

impl TestData {
    pub fn seed_into(&self, storage: &Storage) -> GameId {
        let world_id = storage
            .seed_world(&self.world, &self.map)
            .expect("test setup: seed world");
        storage
            .seed_persona(&self.persona.key, None, &self.persona)
            .expect("test setup: seed persona");
        for character in &self.characters {
            storage
                .seed_character(world_id, character)
                .expect("test setup: seed character");
        }
        crate::test_support::seed_game_row(
            storage,
            &crate::test_support::test_new_game(
                &self.world.name,
                &self.world.key,
                &self.persona.key,
                "Test Game",
            ),
        )
    }

    pub fn find_character(&self, id: &str) -> Option<&CharacterCard> {
        self.characters.iter().find(|n| n.id == id)
    }

    pub fn world_key(&self) -> String {
        self.world.key.clone()
    }

    pub fn player_name(&self) -> String {
        self.persona.sheet.name.clone()
    }
}
