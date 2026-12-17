use crate::domain::model::map::{Direction, MapDef, Overworld, Region, Room};

#[test]
fn test_map_serde() {
    let json = r#"{
        "overworld": {
            "id": "ow_1",
            "name": "World",
            "regions": [
                {
                    "id": "reg_1",
                    "name": "Start",
                    "rooms": [
                        {
                            "id": "room_1",
                            "name": "Tavern",
                            "description": "A tavern.",
                            "exits": {
                                "north": "room_2"
                            },
                            "image_path": "data/images/tavern.png"
                        }
                    ]
                }
            ]
        }
    }"#;

    let map: MapDef = serde_json::from_str(json).unwrap();
    assert_eq!(map.overworld.id, "ow_1");
    assert_eq!(
        map.overworld.regions[0].rooms[0]
            .exits
            .get(&Direction::North)
            .unwrap(),
        "room_2"
    );
    assert_eq!(
        map.overworld.regions[0].rooms[0].image_path,
        Some("data/images/tavern.png".to_string())
    );
}

#[test]
fn map_def_finds_region_of_room_and_region_by_id() {
    let map = MapDef {
        overworld: Overworld {
            id: "ow".to_string(),
            name: "World".to_string(),
            regions: vec![
                Region {
                    id: "mall".to_string(),
                    name: "Mall".to_string(),
                    rooms: vec![Room::added("fountain", "Fountain", "Water.", None)],
                },
                Region {
                    id: "valley".to_string(),
                    name: "Valley".to_string(),
                    rooms: vec![Room::added("gate", "Gate", "Iron gate.", None)],
                },
            ],
        },
    };

    assert_eq!(
        map.region_of_room("fountain").map(|r| r.id.as_str()),
        Some("mall")
    );
    assert_eq!(
        map.region_of_room("gate").map(|r| r.id.as_str()),
        Some("valley")
    );
    assert!(map.region_of_room("missing").is_none());
    assert_eq!(
        map.region_by_id("valley").map(|r| r.name.as_str()),
        Some("Valley")
    );
    assert!(map.region_by_id("missing").is_none());
}

#[test]
fn added_room_region_id_omits_when_none_and_roundtrips_when_some() {
    let plain = Room::added("added_a", "A", "d", None);
    let plain_json = serde_json::to_value(&plain).unwrap();
    assert!(plain_json.get("region_id").is_none());

    let in_region = Room::added("added_b", "B", "d", Some("valley".to_string()));
    let json = serde_json::to_string(&in_region).unwrap();
    let decoded: Room = serde_json::from_str(&json).unwrap();
    assert_eq!(decoded.region_id.as_deref(), Some("valley"));
}
