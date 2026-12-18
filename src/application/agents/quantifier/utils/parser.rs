//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use serde::Deserialize;

use crate::application::agents::quantifier::types::{
    MovementParseResult, MovementType, QuantifierConfidence, QuantifierParseResult,
    QuantifierReading,
};
use crate::application::ports::llm_provider::LlmAnswer;
use crate::application::prompting::sanitize::json_object_in;
use crate::error::EngineError;

const ROOM_REPORT_FORMAT: &str = "a room report";

#[derive(Deserialize, Debug)]
struct QuantifierJsonResponse {
    /// An edited prompt preset can ask for `npcs_in_room`.
    #[serde(default, alias = "npcs_in_room")]
    characters_present: Vec<String>,
    #[serde(default)]
    movement: Option<MovementJson>,
    /// A wrong type reads as false, so a bad answer to this question never costs the
    /// Characters or the movement.
    #[serde(default, deserialize_with = "bool_or_false")]
    objective_done: bool,
}

fn bool_or_false<'de, D>(deserializer: D) -> Result<bool, D::Error>
where
    D: serde::Deserializer<'de>,
{
    let value = serde_json::Value::deserialize(deserializer)?;
    Ok(value.as_bool().unwrap_or(false))
}

struct JsonReport {
    character_ids: Vec<String>,
    movement: Option<MovementJson>,
    objective_done: bool,
}

#[derive(Deserialize, Debug, Clone)]
pub(crate) struct MovementJson {
    #[serde(rename = "type")]
    movement_type: Option<String>,
    destination: Option<String>,
    new_room_description: Option<String>,
}

fn known_ids_among(character_ids: Vec<String>, known_character_ids: &[String]) -> Vec<String> {
    character_ids
        .into_iter()
        .filter(|id| known_character_ids.contains(id))
        .collect()
}

fn read_character_ids_in_text(
    response: &str,
    known_character_ids: &[String],
) -> QuantifierParseResult {
    let text_ids = extract_character_ids_from_text(response, known_character_ids);
    let confidence = if text_ids.is_empty() {
        QuantifierConfidence::Low
    } else {
        QuantifierConfidence::Medium
    };
    QuantifierParseResult {
        character_ids: text_ids,
        confidence,
    }
}

fn try_parse_json_full(response: &str) -> Result<JsonReport, String> {
    let fenced = extract_json_from_code_fence(response);
    let shapes = [
        ("Direct", Some(response)),
        ("Code fence", fenced.as_deref()),
        ("Extracted", json_object_in(response)),
    ];
    let mut last_error = String::new();
    for (shape, text) in shapes {
        let Some(text) = text else { continue };
        match serde_json::from_str::<QuantifierJsonResponse>(text) {
            Ok(parsed) => {
                tracing::debug!(
                    "[Quantifier] {shape} JSON parsed: characters={:?}, movement={:?}",
                    parsed.characters_present,
                    parsed.movement
                );
                return Ok(JsonReport {
                    character_ids: parsed.characters_present,
                    movement: parsed.movement,
                    objective_done: parsed.objective_done,
                });
            }
            Err(e) => {
                tracing::debug!("[Quantifier] {shape} JSON parse failed: {}", e);
                last_error = e.to_string();
            }
        }
    }
    Err(last_error)
}

pub(crate) fn read_room_report(
    answer: &LlmAnswer,
    known_character_ids: &[String],
) -> Result<QuantifierReading, EngineError> {
    answer.refuse_if_cut_off()?;
    let (reading, json_error) = read_answer(&answer.text, known_character_ids);
    if !reading.characters.confidence.is_low() {
        return Ok(reading);
    }
    Err(answer.refused(
        ROOM_REPORT_FORMAT,
        format!(
            "{}, and no known Character id is in the text",
            json_error.unwrap_or_default()
        ),
    ))
}

fn extract_json_from_code_fence(response: &str) -> Option<String> {
    let start_marker = "```json";
    let end_marker = "```";

    let start_idx = response.find(start_marker)?;
    let content_start = start_idx + start_marker.len();
    let remaining = &response[content_start..];

    let end_idx = remaining.find(end_marker)?;
    Some(remaining[..end_idx].trim().to_string())
}

pub(crate) fn extract_character_ids_from_text(
    response: &str,
    known_character_ids: &[String],
) -> Vec<String> {
    let response_lower = response.to_lowercase();
    let mut found = Vec::new();

    for id in known_character_ids {
        if response_lower.contains(&id.to_lowercase()) {
            found.push(id.clone());
        }
    }

    found
}

/// Returns the reading and, when JSON parsing fell back to text scanning, the JSON error.
pub(crate) fn read_answer(
    response: &str,
    known_character_ids: &[String],
) -> (QuantifierReading, Option<String>) {
    let trimmed = response.trim();

    tracing::debug!(
        "[Quantifier Parser] Attempting to parse {} chars",
        trimmed.len()
    );
    let json_error = match try_parse_json_full(trimmed) {
        Ok(JsonReport {
            character_ids,
            movement: movement_json,
            objective_done,
        }) => {
            let valid_ids = known_ids_among(character_ids, known_character_ids);
            tracing::debug!(
                "[Quantifier Parser] JSON parsing succeeded: {} valid Characters ({:?})",
                valid_ids.len(),
                valid_ids
            );
            let movement = movement_json.map(|m| MovementParseResult {
                movement_type: m.movement_type.as_ref().and_then(|t| {
                    match t.to_lowercase().as_str() {
                        "entering" => Some(MovementType::Entering),
                        "leaving" => Some(MovementType::Leaving),
                        _ => None,
                    }
                }),
                destination: m.destination,
                new_room_description: m.new_room_description,
            });
            let reading = QuantifierReading {
                characters: QuantifierParseResult {
                    character_ids: valid_ids,
                    confidence: QuantifierConfidence::High,
                },
                movement: movement.unwrap_or_default(),
                objective_done,
            };
            return (reading, None);
        }
        Err(json_error) => json_error,
    };

    tracing::debug!("[Quantifier Parser] JSON failed, falling back to text extraction");
    let characters = read_character_ids_in_text(trimmed, known_character_ids);
    tracing::debug!(
        "[Quantifier Parser] Text extraction found {} Characters ({:?}) with {:?} confidence",
        characters.character_ids.len(),
        characters.character_ids,
        characters.confidence
    );
    let reading = QuantifierReading {
        characters,
        movement: MovementParseResult::default(),
        objective_done: false,
    };
    (reading, Some(json_error))
}
