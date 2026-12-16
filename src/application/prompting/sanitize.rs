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

#[allow(clippy::expect_used)]
pub fn sanitize_llm_output(text: &str) -> String {
    static RE_LEADING_CHANNEL: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"^\s*<channel\|>").expect("valid regex"));
    static RE_THOUGHT_BLOCK: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"(?s)<thought>.*?</thought>").expect("valid regex"));
    static RE_CHANNEL_THOUGHT: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"(?s)<\|channel>thought.*?<channel\|>").expect("valid regex"));
    static RE_TURN_MARKERS: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"<\|turn>model|<turn\|>|<\|turn>").expect("valid regex"));
    static RE_LINE_BREAK_TAG: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"(?i)<\s*/?\s*br\s*/?\s*>").expect("valid regex"));

    let result = RE_LEADING_CHANNEL.replace(text, "");
    let result = RE_THOUGHT_BLOCK.replace_all(&result, "");
    let result = RE_CHANNEL_THOUGHT.replace_all(&result, "");
    let result = RE_TURN_MARKERS.replace_all(&result, "");
    let result = RE_LINE_BREAK_TAG.replace_all(&result, " ");

    result
        .lines()
        .map(|line| line.trim_start())
        .collect::<Vec<_>>()
        .join("\n")
        .trim()
        .to_string()
}

/// Drops a code fence and any text around the one JSON object an answer holds.
pub fn json_object_in(text: &str) -> Option<&str> {
    let start = text.find('{')?;
    let end = text.rfind('}')?;
    text.get(start..=end)
}
