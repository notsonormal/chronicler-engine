use crate::application::agents::quantifier::parser::read_answer;
use crate::application::agents::quantifier::types::{
    MovementType, QuantifierConfidence, QuantifierParseResult, QuantifierReading,
};

fn parse_with_movement(response: &str, known_character_ids: &[String]) -> QuantifierReading {
    read_answer(response, known_character_ids).0
}

fn extract_characters(response: &str, known_character_ids: &[String]) -> QuantifierParseResult {
    parse_with_movement(response, known_character_ids).characters
}

#[test]
fn test_parse_json_response() {
    let response = r#"{"characters_present": ["carla", "gabriella"]}"#;
    let known_ids = vec![
        "carla".to_string(),
        "gabriella".to_string(),
        "guard".to_string(),
    ];

    let result = extract_characters(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_json_with_markdown_code_fence() {
    let response = "```json\n{\"characters_present\": [\"carla\"]}\n```";
    let known_ids = vec!["carla".to_string(), "gabriella".to_string()];

    let result = extract_characters(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_a_brace_outside_the_code_fence_does_not_stop_the_fence_from_reading() {
    // The extracted shape spans the first `{` to the last `}`, so a brace in the prose
    // before the fence breaks it. Only the fence shape still reads this answer as JSON.
    let response = "I read {the scene} as follows:\n```json\n{\"characters_present\": [\"carla\"], \"movement\": {\"type\": \"leaving\", \"destination\": \"tavern\"}}\n```";

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
    assert_eq!(result.movement.movement_type, Some(MovementType::Leaving));
    assert_eq!(result.movement.destination, Some("tavern".to_string()));
}

#[test]
fn test_parse_json_embedded_in_text() {
    let response = "Based on the context, the Characters present are:\n{\"characters_present\": [\"carla\"]}\nThat's who I see.";
    let known_ids = vec!["carla".to_string()];

    let result = extract_characters(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_text_fallback() {
    let response = "Both Carla and Gabriella are in the room.";
    let known_ids = vec![
        "carla".to_string(),
        "gabriella".to_string(),
        "guard".to_string(),
    ];

    let result = extract_characters(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.confidence, QuantifierConfidence::Medium);
}

#[test]
fn test_parse_filters_unknown_characters() {
    let response = r#"{"characters_present": ["carla", "harry", "gabriella"]}"#;
    let known_ids = vec!["carla".to_string(), "gabriella".to_string()];

    let result = extract_characters(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_empty_response() {
    let response = r#"{"characters_present": []}"#;
    let known_ids = vec!["carla".to_string()];

    let result = extract_characters(response, &known_ids);
    assert!(result.character_ids.is_empty());
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_completely_invalid_response() {
    let response = "I don't understand the question.";
    let known_ids = vec!["carla".to_string()];

    let result = extract_characters(response, &known_ids);
    assert!(result.character_ids.is_empty());
    assert_eq!(result.confidence, QuantifierConfidence::Low);
}

#[test]
fn test_parse_text_fallback_case_insensitive() {
    let response = "Carla follows the player into the hall.";
    let known_ids = vec!["carla".to_string()];

    let result = extract_characters(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla"]);
    assert_eq!(result.confidence, QuantifierConfidence::Medium);
}

#[test]
fn test_parse_json_empty_array() {
    let response = r#"{"characters_present": []}"#;
    let known_ids: Vec<String> = vec![];

    let result = extract_characters(response, &known_ids);
    assert!(result.character_ids.is_empty());
}

#[test]
fn test_the_parser_grades_json_text_and_noise_differently() {
    let high_result = extract_characters(
        r#"{"characters_present": ["carla"]}"#,
        &["carla".to_string()],
    );
    assert_eq!(high_result.confidence, QuantifierConfidence::High);

    let medium_result = extract_characters("Carla is here.", &["carla".to_string()]);
    assert_eq!(medium_result.confidence, QuantifierConfidence::Medium);

    let low_result = extract_characters("Random text.", &["carla".to_string()]);
    assert_eq!(low_result.confidence, QuantifierConfidence::Low);
}

#[test]
fn test_parse_quantifier_response_no_movement() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": null}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, None);
}

#[test]
fn test_parse_movement_entering_with_destination() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "entering", "destination": "entrance_hall"}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, Some(MovementType::Entering));
    assert_eq!(
        result.movement.destination,
        Some("entrance_hall".to_string())
    );
}

#[test]
fn test_parse_movement_leaving_with_destination() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "leaving", "destination": "tavern"}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.movement.movement_type, Some(MovementType::Leaving));
    assert_eq!(result.movement.destination, Some("tavern".to_string()));
}

#[test]
fn test_parse_movement_no_movement_field() {
    let response = r#"{"characters_present": ["carla"]}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, None);
}

#[test]
fn test_parse_movement_empty_movement_object() {
    let response = r#"{"characters_present": ["carla"], "movement": {}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, None);
}

#[test]
fn test_parse_movement_unknown_type_becomes_none() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "teleporting", "destination": "castle"}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, Some("castle".to_string()));
}

#[test]
fn test_parse_movement_case_insensitive_type() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "ENTERING", "destination": "hall"}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.movement.movement_type, Some(MovementType::Entering));
}

#[test]
fn test_parse_movement_text_fallback_no_movement() {
    let response = "carla is standing in the room.";
    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::Medium);
    assert_eq!(result.movement.movement_type, None);
}

#[test]
fn test_parse_movement_json_invalid_characters_filtered() {
    let response = r#"{"characters_present": ["carla", "unknown_character", "gabriella"], "movement": {"type": "entering"}}"#;

    let result = parse_with_movement(response, &["carla".to_string(), "gabriella".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_response_json_with_movement_null_type() {
    let response =
        r#"{"characters_present": ["carla"], "movement": {"type": null, "destination": "hall"}}"#;

    let result = parse_with_movement(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, Some("hall".to_string()));
}
