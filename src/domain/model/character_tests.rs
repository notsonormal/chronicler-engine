use crate::domain::model::character::{CharacterCard, PersonaCard};

#[test]
fn test_character_card_serde() {
    let json = r#"{
        "id": "carla",
        "name": "Carla",
        "description": "Guard",
        "personality": "Strict",
        "scenario": "Guarding",
        "profile_image": "data/images/carla.png"
    }"#;
    let character: CharacterCard = serde_json::from_str(json).unwrap();
    assert_eq!(character.id, "carla");
    assert_eq!(character.sheet.name, "Carla");
    assert_eq!(
        character.sheet.profile_image,
        Some("data/images/carla.png".to_string())
    );
}

#[test]
fn test_player_card_serde() {
    let json = r#"{
        "name": "Julian",
        "description": "Heir",
        "personality": "Determined",
        "scenario": "Estate",
        "inventory": ["key"]
    }"#;
    let player: PersonaCard = serde_json::from_str(json).unwrap();
    assert_eq!(player.sheet.name, "Julian");
    assert_eq!(player.inventory.len(), 1);
    assert_eq!(player.sheet.profile_image, None);
}

#[test]
fn test_character_card_headshot_image() {
    let json = r#"{
        "id": "carla",
        "name": "Carla",
        "description": "Guard",
        "personality": "Strict",
        "scenario": "Guarding",
        "profile_image": "data/images/carla.png",
        "headshot_image": "data/images/carla_headshot.png"
    }"#;
    let character: CharacterCard = serde_json::from_str(json).unwrap();
    assert_eq!(
        character.sheet.headshot_image,
        Some("data/images/carla_headshot.png".to_string())
    );
}

#[test]
fn test_character_card_headshot_image_none() {
    let json = r#"{
        "id": "carla",
        "name": "Carla",
        "description": "Guard",
        "personality": "Strict",
        "scenario": "Guarding",
        "profile_image": "data/images/carla.png"
    }"#;
    let character: CharacterCard = serde_json::from_str(json).unwrap();
    assert_eq!(character.sheet.headshot_image, None);
    assert_eq!(
        character.sheet.profile_image,
        Some("data/images/carla.png".to_string())
    );
}

#[test]
fn test_player_card_headshot_image() {
    let json = r#"{
        "name": "Julian",
        "description": "Heir",
        "personality": "Determined",
        "scenario": "Estate",
        "profile_image": "data/images/julian_profile.png",
        "headshot_image": "data/images/julian_headshot.png"
    }"#;
    let player: PersonaCard = serde_json::from_str(json).unwrap();
    assert_eq!(
        player.sheet.headshot_image,
        Some("data/images/julian_headshot.png".to_string())
    );
}

#[test]
fn test_character_card_relationships_deserialize() {
    let json = r#"{
        "id": "carla",
        "name": "Carla",
        "description": "Guard",
        "personality": "Strict",
        "scenario": "Guarding",
        "relationships": [
            {"with": "gabriella", "static": "Carla distrusts Gabriella.", "dynamic": "open hostility"}
        ]
    }"#;
    let character: CharacterCard = serde_json::from_str(json).unwrap();
    assert_eq!(character.relationships.len(), 1);
    assert_eq!(character.relationships[0].with, "gabriella");
    assert_eq!(
        character.relationships[0].static_text,
        "Carla distrusts Gabriella."
    );
    assert_eq!(character.relationships[0].dynamic, "open hostility");
}

#[test]
fn test_character_card_relationships_default_empty() {
    let json = r#"{
        "id": "carla",
        "name": "Carla",
        "description": "Guard",
        "personality": "Strict",
        "scenario": "Guarding"
    }"#;
    let character: CharacterCard = serde_json::from_str(json).unwrap();
    assert!(character.relationships.is_empty());
}
