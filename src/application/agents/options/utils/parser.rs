//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::LazyLock;

use regex::Regex;

use crate::application::ports::llm_provider::LlmAnswer;
use crate::error::EngineError;

const OPTIONS_FORMAT: &str =
    "options as `<Suggestion>` tags, a numbered list or `Suggestion N:` lines";

/// The patterns are compile-time constants, so an invalid one is a programmer error.
#[allow(clippy::expect_used)]
fn compile(pattern: &str) -> Regex {
    Regex::new(pattern).expect("valid regex")
}

// Matched separately because models sometimes omit inner or trailing `</Suggestion>` tags.
static RE_SUGGESTION_OPEN: LazyLock<Regex> = LazyLock::new(|| compile(r"(?i)<Suggestion>"));
static RE_SUGGESTION_CLOSE: LazyLock<Regex> = LazyLock::new(|| compile(r"(?i)</Suggestion>"));
/// Numbered list lines (`1. text`) (the Roadway seed's shape).
static RE_NUMBERED_LINE: LazyLock<Regex> =
    LazyLock::new(|| compile(r"(?m)^\s*\d+[.)]\s+(.+?)\s*$"));
/// `Suggestion N: text` (the CYOA extension's documented fallback).
static RE_SUGGESTION_PREFIX: LazyLock<Regex> =
    LazyLock::new(|| compile(r"(?im)suggestion\s+\d+\s*:\s*(.+?)\s*$"));

fn parse_suggestion_tags(response: &str, take: usize) -> Vec<String> {
    let opens: Vec<_> = RE_SUGGESTION_OPEN.find_iter(response).collect();
    if opens.len() == 1 && !RE_SUGGESTION_CLOSE.is_match(&response[opens[0].end()..]) {
        return Vec::new();
    }
    opens
        .iter()
        .enumerate()
        .filter_map(|(index, open)| {
            let end = opens
                .get(index + 1)
                .map_or(response.len(), |next| next.start());
            let body = &response[open.end()..end];
            let body = match RE_SUGGESTION_CLOSE.find(body) {
                Some(close) => &body[..close.start()],
                None => body,
            };
            let trimmed = body.trim();
            (!trimmed.is_empty()).then(|| trimmed.to_string())
        })
        .take(take)
        .collect()
}

/// The first shape that yields any item wins, so one answer never mixes shapes.
pub fn parse_options(response: &str, count: u32) -> Vec<String> {
    let take = count.max(1) as usize;
    let tagged = parse_suggestion_tags(response, take);
    if !tagged.is_empty() {
        return tagged;
    }
    for regex in [&RE_NUMBERED_LINE, &RE_SUGGESTION_PREFIX] {
        let items: Vec<String> = regex
            .captures_iter(response)
            .filter_map(|captures| captures.get(1).map(|m| m.as_str().trim().to_string()))
            .filter(|item| !item.is_empty())
            .take(take)
            .collect();
        if !items.is_empty() {
            return items;
        }
    }
    Vec::new()
}

/// An answer with no option is refused, so the call record shows it as a failed call.
pub fn read_options(answer: &LlmAnswer, count: u32) -> Result<Vec<String>, EngineError> {
    let options = parse_options(&answer.text, count);
    if options.is_empty() {
        return Err(answer.refused(OPTIONS_FORMAT, "the answer has none of these shapes"));
    }
    Ok(options)
}
