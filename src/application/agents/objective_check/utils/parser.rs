//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::collections::BTreeSet;

use serde_json::Value;

use crate::application::ports::llm_provider::LlmAnswer;
use crate::application::prompting::sanitize::json_array_in;
use crate::domain::model::objective::{CompletedObjective, ObjectiveCheckResult};
use crate::error::EngineError;

const OBJECTIVE_CHECK_FORMAT: &str = "a JSON list of objective checks";

fn extract_json_from_code_fence(response: &str) -> Option<String> {
    let start_marker = "```json";
    let end_marker = "```";
    let start_idx = response.find(start_marker)?;
    let remaining = &response[start_idx + start_marker.len()..];
    let end_idx = remaining.find(end_marker)?;
    Some(remaining[..end_idx].trim().to_string())
}

fn parse_json_array(response: &str) -> Result<Vec<Value>, String> {
    let fenced = extract_json_from_code_fence(response);
    let shapes = [
        Some(response.trim()),
        fenced.as_deref(),
        json_array_in(response),
    ];
    let mut last_error = "the answer contains no JSON list".to_string();
    for text in shapes.into_iter().flatten() {
        match serde_json::from_str::<Value>(text) {
            Ok(Value::Array(items)) => return Ok(items),
            Ok(_) => last_error = "expected a JSON array".to_string(),
            Err(error) => last_error = error.to_string(),
        }
    }
    Err(last_error)
}

/// Parses an Objective check answer into the Objectives whose `done` field is the JSON boolean
/// `true`. A missing or blank `quote` keeps the Objective done with `quote: None`.
pub(crate) fn read_objective_check(
    answer: &LlmAnswer,
    asked_keys: &[String],
) -> Result<ObjectiveCheckResult, EngineError> {
    answer.refuse_if_cut_off()?;
    let items = parse_json_array(&answer.text)
        .map_err(|detail| answer.refused(OBJECTIVE_CHECK_FORMAT, detail))?;

    let allowed: BTreeSet<&str> = asked_keys.iter().map(String::as_str).collect();
    let mut seen: BTreeSet<String> = BTreeSet::new();
    let mut done = Vec::new();

    for item in items {
        let Some(object) = item.as_object() else {
            return Err(answer.refused(
                OBJECTIVE_CHECK_FORMAT,
                "each list item must be a JSON object",
            ));
        };
        let Some(key) = object.get("key").and_then(Value::as_str) else {
            return Err(answer.refused(
                OBJECTIVE_CHECK_FORMAT,
                "each list item must hold a string `key`",
            ));
        };
        // Only JSON boolean `true` counts as done (never `"true"`, `1`, etc.).
        if object.get("done") != Some(&Value::Bool(true)) {
            continue;
        }
        if !allowed.contains(key) {
            tracing::warn!(
                objective_key = %key,
                reason = "unknown_or_unasked_objective",
                "Objective check returned a key that was not asked about; ignoring"
            );
            continue;
        }
        if !seen.insert(key.to_string()) {
            continue;
        }
        let quote = object
            .get("quote")
            .and_then(Value::as_str)
            .map(str::trim)
            .filter(|text| !text.is_empty())
            .map(str::to_string);
        done.push(CompletedObjective {
            key: key.to_string(),
            quote,
        });
    }

    Ok(ObjectiveCheckResult { done })
}
