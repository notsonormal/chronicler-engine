use crate::application::agents::quantifier::parser::read_answer;
use crate::application::agents::quantifier::types::{
    MovementType, QuantifierConfidence, QuantifierParseResult, QuantifierReading,
};
use crate::application::ports::llm_provider::{LlmAnswer, NonEmptyText};
use crate::error::{EngineError, LlmFailure};

use super::parser::read_room_report;

fn reading_of(response: &str, known_character_ids: &[String]) -> QuantifierReading {
    read_answer(response, known_character_ids).0
}

fn characters_of(response: &str, known_character_ids: &[String]) -> QuantifierParseResult {
    reading_of(response, known_character_ids).characters
}

#[test]
fn test_parse_json_response() {
    let response = r#"{"characters_present": ["carla", "gabriella"]}"#;
    let known_ids = vec![
        "carla".to_string(),
        "gabriella".to_string(),
        "guard".to_string(),
    ];

    let result = characters_of(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_json_with_markdown_code_fence() {
    let response = "```json\n{\"characters_present\": [\"carla\"]}\n```";
    let known_ids = vec!["carla".to_string(), "gabriella".to_string()];

    let result = characters_of(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_a_brace_outside_the_code_fence_does_not_stop_the_fence_from_reading() {
    // `{the scene}` spans first `{` to last `}`, breaking the extracted shape so only the fence succeeds.
    let response = "I read {the scene} as follows:\n```json\n{\"characters_present\": [\"carla\"], \"movement\": {\"type\": \"leaving\", \"destination\": \"tavern\"}}\n```";

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
    assert_eq!(result.movement.movement_type, Some(MovementType::Leaving));
    assert_eq!(result.movement.destination, Some("tavern".to_string()));
}

#[test]
fn test_parse_json_embedded_in_text() {
    let response = "Based on the context, the Characters present are:\n{\"characters_present\": [\"carla\"]}\nThat's who I see.";
    let known_ids = vec!["carla".to_string()];

    let result = characters_of(response, &known_ids);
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

    let result = characters_of(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.confidence, QuantifierConfidence::Medium);
}

#[test]
fn test_parse_filters_unknown_characters() {
    let response = r#"{"characters_present": ["carla", "harry", "gabriella"]}"#;
    let known_ids = vec!["carla".to_string(), "gabriella".to_string()];

    let result = characters_of(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_empty_response() {
    let response = r#"{"characters_present": []}"#;
    let known_ids = vec!["carla".to_string()];

    let result = characters_of(response, &known_ids);
    assert!(result.character_ids.is_empty());
    assert_eq!(result.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_completely_invalid_response() {
    let response = "I don't understand the question.";
    let known_ids = vec!["carla".to_string()];

    let result = characters_of(response, &known_ids);
    assert!(result.character_ids.is_empty());
    assert_eq!(result.confidence, QuantifierConfidence::Low);
}

#[test]
fn test_parse_text_fallback_case_insensitive() {
    let response = "Carla follows the player into the hall.";
    let known_ids = vec!["carla".to_string()];

    let result = characters_of(response, &known_ids);
    assert_eq!(result.character_ids, vec!["carla"]);
    assert_eq!(result.confidence, QuantifierConfidence::Medium);
}

#[test]
fn test_parse_json_empty_array() {
    let response = r#"{"characters_present": []}"#;
    let known_ids: Vec<String> = vec![];

    let result = characters_of(response, &known_ids);
    assert!(result.character_ids.is_empty());
}

#[test]
fn test_the_parser_grades_json_text_and_noise_differently() {
    let high_result = characters_of(
        r#"{"characters_present": ["carla"]}"#,
        &["carla".to_string()],
    );
    assert_eq!(high_result.confidence, QuantifierConfidence::High);

    let medium_result = characters_of("Carla is here.", &["carla".to_string()]);
    assert_eq!(medium_result.confidence, QuantifierConfidence::Medium);

    let low_result = characters_of("Random text.", &["carla".to_string()]);
    assert_eq!(low_result.confidence, QuantifierConfidence::Low);
}

#[test]
fn test_parse_quantifier_response_no_movement() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": null}}"#;

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, None);
}

#[test]
fn test_parse_movement_entering_with_destination() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "entering", "destination": "entrance_hall"}}"#;

    let result = reading_of(response, &["carla".to_string()]);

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

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.movement.movement_type, Some(MovementType::Leaving));
    assert_eq!(result.movement.destination, Some("tavern".to_string()));
}

#[test]
fn test_parse_movement_no_movement_field() {
    let response = r#"{"characters_present": ["carla"]}"#;

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, None);
}

#[test]
fn test_parse_movement_empty_movement_object() {
    let response = r#"{"characters_present": ["carla"], "movement": {}}"#;

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, None);
}

#[test]
fn test_parse_movement_unknown_type_becomes_none() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "teleporting", "destination": "castle"}}"#;

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, Some("castle".to_string()));
}

#[test]
fn test_parse_movement_case_insensitive_type() {
    let response = r#"{"characters_present": ["carla"], "movement": {"type": "ENTERING", "destination": "hall"}}"#;

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.movement.movement_type, Some(MovementType::Entering));
}

#[test]
fn test_parse_movement_text_fallback_no_movement() {
    let response = "carla is standing in the room.";
    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::Medium);
    assert_eq!(result.movement.movement_type, None);
}

#[test]
fn test_parse_movement_json_invalid_characters_filtered() {
    let response = r#"{"characters_present": ["carla", "unknown_character", "gabriella"], "movement": {"type": "entering"}}"#;

    let result = reading_of(response, &["carla".to_string(), "gabriella".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla", "gabriella"]);
    assert_eq!(result.characters.confidence, QuantifierConfidence::High);
}

#[test]
fn test_parse_response_json_with_movement_null_type() {
    let response =
        r#"{"characters_present": ["carla"], "movement": {"type": null, "destination": "hall"}}"#;

    let result = reading_of(response, &["carla".to_string()]);

    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert_eq!(result.movement.movement_type, None);
    assert_eq!(result.movement.destination, Some("hall".to_string()));
}

#[test]
fn test_objective_done_reads_true_when_the_answer_says_true_and_false_otherwise() {
    let known = ["carla".to_string()];
    let said = |field: &str| {
        reading_of(
            &format!(r#"{{"characters_present": ["carla"], "movement": null{field}}}"#),
            &known,
        )
    };

    assert!(said(r#", "objective_done": true"#).objective_done);
    assert!(!said(r#", "objective_done": false"#).objective_done);
    assert!(!said("").objective_done, "an absent field reads false");
    for wrong_type in [r#""yes""#, "1", "null", r#"["true"]"#, r#"{"a": true}"#] {
        let result = said(&format!(r#", "objective_done": {wrong_type}"#));
        assert!(!result.objective_done, "{wrong_type} reads false");
        assert_eq!(
            result.characters.character_ids,
            vec!["carla"],
            "{wrong_type} keeps the Characters"
        );
    }
}

#[test]
fn test_objective_done_reads_from_the_list_form_of_the_answer() {
    let known = ["carla".to_string()];

    let result = reading_of(r#"[["carla"], null, true]"#, &known);

    assert!(result.objective_done);
    assert_eq!(result.characters.character_ids, vec!["carla"]);
    assert!(!reading_of(r#"[["carla"], null]"#, &known).objective_done);
}

#[test]
fn test_objective_done_reads_false_when_the_answer_is_only_text() {
    let result = reading_of(
        "carla is here and the objective is done",
        &["carla".to_string()],
    );

    assert!(!result.objective_done);
}

#[test]
fn test_the_description_of_a_new_place_is_read_beside_its_destination() {
    let response = r#"{"characters_present": [], "movement": {"type": "entering", "destination": "Salt Lane Chandlery", "new_room_description": "A cramped shop that smells of tar."}}"#;

    let result = reading_of(response, &[]);

    assert_eq!(
        result.movement.destination,
        Some("Salt Lane Chandlery".to_string())
    );
    assert_eq!(
        result.movement.new_room_description,
        Some("A cramped shop that smells of tar.".to_string())
    );
}

#[test]
fn test_an_answer_without_a_description_reads_none() {
    let response =
        r#"{"characters_present": [], "movement": {"type": "entering", "destination": "hall"}}"#;

    assert_eq!(
        reading_of(response, &[]).movement.new_room_description,
        None
    );
}

/// The eval loop scores Quantifier answers with a Python copy of this reader
/// (`scripts/eval/quantifier.py`). Its test reads the same fixture, so a change here
/// that the copy does not follow fails one of the two tests.
const ENGINE_READINGS_FIXTURE: &str = concat!(
    env!("CARGO_MANIFEST_DIR"),
    "/scripts/tests/fixtures/eval/quantifier_answers_issue73.jsonl"
);

fn engine_reading_as_json(text: &str, known_character_ids: &[String]) -> serde_json::Value {
    let sanitized =
        crate::adapters::driven::llm::model_workarounds::ModelWorkarounds::clean_answer(text);
    let (reading, json_error) = read_answer(&sanitized, known_character_ids);
    let movement_type = reading.movement.movement_type.map(|kind| match kind {
        MovementType::Entering => "Entering",
        MovementType::Leaving => "Leaving",
    });
    serde_json::json!({
        "character_ids": reading.characters.character_ids,
        "movement_type": movement_type,
        "destination": reading.movement.destination,
        "new_room_description": reading.movement.new_room_description,
        "json_error": json_error,
        "refused": reading.characters.confidence.is_low(),
        "objective_done": reading.objective_done,
    })
}

#[test]
fn the_engine_reads_each_fixture_answer_as_the_fixture_says() {
    let fixture = std::fs::read_to_string(ENGINE_READINGS_FIXTURE).unwrap_or_default();
    let rows: Vec<serde_json::Value> = fixture
        .lines()
        .filter_map(|line| serde_json::from_str(line).ok())
        .collect();

    let mismatches: Vec<String> = rows
        .iter()
        .filter_map(|row| {
            let text = row["text"].as_str().unwrap_or_default();
            let known: Vec<String> =
                serde_json::from_value(row["known_character_ids"].clone()).unwrap_or_default();
            let actual = engine_reading_as_json(text, &known);
            (actual != row["reading"]).then(|| format!("{text:?} reads as {actual}"))
        })
        .collect();

    assert_eq!(rows.len(), fixture.lines().count());
    assert!(rows.len() > 126, "the fixture holds {} rows", rows.len());
    assert_eq!(mismatches, Vec::<String>::new());
}

#[test]
fn test_read_room_report_refuses_stopped_at_limit_before_parsing() {
    let answer = LlmAnswer {
        text: NonEmptyText::new(r#"{"characters_present": ["carla"]}"#.to_string())
            .expect("the text is not blank"),
        stopped_at_limit: true,
        raw_response_json: r#"{"finish_reason":"length"}"#.to_string(),
        backend_name: "Mock".to_string(),
        model_name: "mock".to_string(),
    };

    let err = read_room_report(&answer, &["carla".to_string()])
        .expect_err("a cut answer must be refused before parsing");

    assert!(
        matches!(err, EngineError::Llm(LlmFailure::AnswerTooLong { .. })),
        "expected AnswerTooLong for a cut answer, got: {err:?}"
    );
}
