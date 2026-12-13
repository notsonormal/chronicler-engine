//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driven::text_check::IssueKind;

pub(crate) fn lint_kind_to_issue_kind(kind: harper_core::linting::LintKind) -> IssueKind {
    use harper_core::linting::LintKind as HK;
    match kind {
        HK::Spelling => IssueKind::Spelling,
        HK::Capitalization => IssueKind::Capitalization,
        HK::Formatting => IssueKind::Formatting,
        HK::Repetition => IssueKind::Style,
        HK::Readability => IssueKind::Style,
        HK::Enhancement => IssueKind::Grammar,
        HK::WordChoice => IssueKind::Grammar,
        HK::Style => IssueKind::Style,
        HK::Miscellaneous => IssueKind::Other,
    }
}

pub(crate) fn char_span_to_byte_span(
    text: &str,
    char_span: std::ops::Range<usize>,
) -> std::ops::Range<usize> {
    let mut byte_start = None;
    let mut byte_end = None;

    for (char_idx, (byte_idx, _)) in text.char_indices().enumerate() {
        if char_idx == char_span.start {
            byte_start = Some(byte_idx);
        }
        if char_idx == char_span.end {
            byte_end = Some(byte_idx);
            break;
        }
    }

    let start = byte_start.unwrap_or(0);
    let end = byte_end.unwrap_or(text.len());
    start..end
}

pub(crate) fn apply_suggestions(text: &str, lints: &[harper_core::linting::Lint]) -> String {
    let mut chars: Vec<char> = text.chars().collect();
    let mut sorted_lints: Vec<_> = lints.iter().collect();
    sorted_lints.sort_by_key(|l| std::cmp::Reverse(l.span.start));

    for lint in sorted_lints {
        let Some(suggestion) = lint.suggestions.first() else {
            continue;
        };
        // Lint spans are char-index ranges into the ORIGINAL text. A stale
        // lint (computed against a different text version) can land outside
        // `chars` and panic inside `suggestion.apply`. Skip the offending one
        // and keep applying the rest.
        if lint.span.start > lint.span.end || lint.span.end > chars.len() {
            tracing::warn!(
                "skipping harper suggestion: span {:?} out of bounds for text of {} chars",
                lint.span,
                chars.len(),
            );
            continue;
        }
        suggestion.apply(lint.span, &mut chars);
    }

    chars.into_iter().collect()
}

/// An ignored entry can be a name of several words, such as "The Rusty Anchor". The
/// dictionary holds single words, so each entry is split into its words. Harper reads a
/// possessive as a word of its own, so each word also gets its possessive form. The sorted,
/// deduplicated list is the cache key, so the same names in another order hit the cache.
pub(crate) fn dictionary_words(ignored_words: &[String]) -> Vec<String> {
    let mut words: Vec<String> = ignored_words
        .iter()
        .flat_map(|entry| entry.split(|c: char| !(c.is_alphanumeric() || is_apostrophe(c))))
        .map(|word| word.trim_matches(is_apostrophe))
        .map(|word| {
            word.strip_suffix("'s")
                .or_else(|| word.strip_suffix("\u{2019}s"))
                .unwrap_or(word)
        })
        .filter(|word| !word.is_empty())
        .flat_map(|word| [word.to_string(), format!("{word}'s")])
        .collect();
    words.sort();
    words.dedup();
    words
}

fn is_apostrophe(c: char) -> bool {
    c == '\'' || c == '\u{2019}'
}
