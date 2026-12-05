use harper_core::linting::{Lint, Suggestion};
use harper_core::Span;

use crate::adapters::driven::utils::harper::{apply_suggestions, char_span_to_byte_span};

#[test]
fn char_span_to_byte_span_multibyte_boundary() {
    assert_eq!(char_span_to_byte_span("aébc", 1..3), 1..4);
    assert_eq!(char_span_to_byte_span("aébc", 0..1), 0..1);
}

fn lint_with(span: Span, suggestion: Suggestion) -> Lint {
    Lint {
        span,
        suggestions: vec![suggestion],
        ..Lint::default()
    }
}

#[test]
fn apply_suggestions_skips_out_of_bounds_spans() {
    // A stale lint can carry a span past the end of the text.
    let lints = [
        lint_with(
            Span::new(0, 5),
            Suggestion::ReplaceWith("world".chars().collect()),
        ),
        lint_with(
            Span::new(10, 100),
            Suggestion::ReplaceWith("X".chars().collect()),
        ),
    ];
    assert_eq!(apply_suggestions("hello", &lints), "world");
}

#[test]
fn apply_suggestions_applies_an_empty_span_lint_as_an_insertion() {
    let lints = [lint_with(
        Span::new(3, 3),
        Suggestion::ReplaceWith(vec!['X']),
    )];
    assert_eq!(apply_suggestions("hello", &lints), "helXlo");
}
