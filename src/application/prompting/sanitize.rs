//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::sync::LazyLock;

use regex::Regex;

use crate::domain::model::prompt_part::PromptPart;

/// Every model call passes here because the model cannot see Markdown images, so callers leave them in stored text.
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

pub fn json_object_in(text: &str) -> Option<&str> {
    let start = text.find('{')?;
    let end = text.rfind('}')?;
    text.get(start..=end)
}

pub fn json_array_in(text: &str) -> Option<&str> {
    let start = text.find('[')?;
    let end = text.rfind(']')?;
    text.get(start..=end)
}

pub(crate) fn extract_json_from_code_fence(response: &str) -> Option<&str> {
    let start_marker = "```json";
    let end_marker = "```";
    let start_idx = response.find(start_marker)?;
    let remaining = &response[start_idx + start_marker.len()..];
    let end_idx = remaining.find(end_marker)?;
    Some(remaining[..end_idx].trim())
}
