//! [DOC: docs/diataxis/reference/storage.md]

use std::collections::HashMap;

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct MapDef {
    pub overworld: Overworld,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct Overworld {
    pub id: String,
    pub name: String,
    pub regions: Vec<Region>,
}

impl MapDef {
    pub fn rooms(&self) -> impl Iterator<Item = &Room> {
        self.rooms_with_region().map(|(_, room)| room)
    }

    /// Every Room of the map next to the Region that holds it.
    pub fn rooms_with_region(&self) -> impl Iterator<Item = (&Region, &Room)> {
        self.overworld
            .regions
            .iter()
            .flat_map(|region| region.rooms.iter().map(move |room| (region, room)))
    }

    pub fn get_room_by_id(&self, room_id: &str) -> Option<&Room> {
        self.rooms().find(|room| room.id == room_id)
    }

    pub fn region_of_room(&self, room_id: &str) -> Option<&Region> {
        self.overworld
            .regions
            .iter()
            .find(|region| region.rooms.iter().any(|room| room.id == room_id))
    }

    pub fn region_by_id(&self, region_id: &str) -> Option<&Region> {
        self.overworld
            .regions
            .iter()
            .find(|region| region.id == region_id)
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Region {
    pub id: String,
    pub name: String,
    pub rooms: Vec<Room>,
}

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Room {
    pub id: String,
    pub name: String,
    pub description: String,
    pub exits: HashMap<Direction, String>,
    #[serde(default)]
    pub items: Vec<String>,
    #[serde(default)]
    pub image_path: Option<String>,
    #[serde(default)]
    pub navigation_description: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub region_id: Option<String>,
}

impl Room {
    pub fn added(
        id: impl Into<String>,
        name: &str,
        description: &str,
        region_id: Option<String>,
    ) -> Self {
        Self {
            id: id.into(),
            name: name.to_string(),
            description: description.to_string(),
            exits: HashMap::new(),
            items: vec![],
            image_path: None,
            navigation_description: None,
            region_id,
        }
    }
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, PartialEq, Eq, Hash, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Direction {
    North,
    South,
    East,
    West,
    Up,
    Down,
}
