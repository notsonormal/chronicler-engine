//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
//! Options output parsing — accepts both seeded prompt shapes.

use once_cell::sync::Lazy;
use regex::Regex;

use crate::application::ports::llm_provider::LlmCallResult;
use crate::error::EngineError;

const OPTIONS_FORMAT: &str =
    "options as `<suggestion>` tags, a numbered list or `Suggestion N:` lines";

/// The patterns are compile-time constants, so an invalid one is a programmer error.
#[allow(clippy::expect_used)]
fn compile(pattern: &str) -> Regex {
    Regex::new(pattern).expect("valid regex")
}

/// `<suggestion>...</suggestion>` tags (the default seed's shape).
static RE_SUGGESTION_TAG: Lazy<Regex> =
    Lazy::new(|| compile(r"(?is)<suggestion>(.*?)</suggestion>"));
/// Numbered list lines (`1. text`) (the Roadway seed's shape).
static RE_NUMBERED_LINE: Lazy<Regex> = Lazy::new(|| compile(r"(?m)^\s*\d+[.)]\s+(.+?)\s*$"));
/// `Suggestion N: text` (the CYOA extension's documented fallback).
static RE_SUGGESTION_PREFIX: Lazy<Regex> =
    Lazy::new(|| compile(r"(?im)suggestion\s+\d+\s*:\s*(.+?)\s*$"));

/// The first shape that yields any item wins, so one answer never mixes shapes.
pub fn parse_options(response: &str, count: u32) -> Vec<String> {
    let take = count.max(1) as usize;
    for regex in [&RE_SUGGESTION_TAG, &RE_NUMBERED_LINE, &RE_SUGGESTION_PREFIX] {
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
pub fn read_options(answer: &LlmCallResult, count: u32) -> Result<Vec<String>, EngineError> {
    let options = parse_options(&answer.text, count);
    if options.is_empty() {
        return Err(answer.refused(OPTIONS_FORMAT, "the answer has none of these shapes"));
    }
    Ok(options)
}
