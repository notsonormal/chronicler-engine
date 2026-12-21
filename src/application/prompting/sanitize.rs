//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::sync::LazyLock;

use regex::Regex;

use crate::domain::model::prompt_part::PromptPart;

/// The prompt with no Markdown image in any part: the model cannot see a picture.
/// Every model call passes here, so no reader of a World description or a story
/// text takes the images out itself.
pub fn sanitize_prompt(prompt: &[PromptPart]) -> Vec<PromptPart> {
    prompt
        .iter()
        .map(|part| PromptPart {
            role: part.role,
            text: without_images(&part.text),
        })
        .collect()
}

/// The blank lines after an image go with it, so an image line between two
/// paragraphs leaves one blank line between them.
#[allow(clippy::expect_used)]
fn without_images(text: &str) -> String {
    static RE_IMAGE: LazyLock<Regex> = LazyLock::new(|| {
        Regex::new(r"!\[[^\]\n]*\]\([^\s()]+\)[ \t]*(\r?\n[ \t]*)*").expect("valid regex")
    });
    RE_IMAGE.replace_all(text, "").into_owned()
}

/// Drops a code fence and any text around the one JSON object an answer holds.
pub fn json_object_in(text: &str) -> Option<&str> {
    let start = text.find('{')?;
    let end = text.rfind('}')?;
    text.get(start..=end)
}

/// Drops a code fence and any text around the JSON array an answer holds.
pub fn json_array_in(text: &str) -> Option<&str> {
    let start = text.find('[')?;
    let end = text.rfind(']')?;
    text.get(start..=end)
}

/// Extracts the trimmed body of the first ```` ```json ```` code fence in `response`.
pub(crate) fn extract_json_from_code_fence(response: &str) -> Option<&str> {
    let start_marker = "```json";
    let end_marker = "```";
    let start_idx = response.find(start_marker)?;
    let remaining = &response[start_idx + start_marker.len()..];
    let end_idx = remaining.find(end_marker)?;
    Some(remaining[..end_idx].trim())
}
