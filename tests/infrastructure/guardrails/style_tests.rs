//! Tests for `style.rs` guardrail.

use crate::style::*;

#[test]
fn check_long_comment_runs_flags_a_visual_divider() {
    let violations =
        check_long_comment_runs("src/example.rs", "// === Section ===\nlet value = 1;\n");
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("Separator comment"));
}

#[test]
fn check_long_comment_runs_allows_a_plain_comment() {
    let violations = check_long_comment_runs(
        "src/example.rs",
        "// Explains the next step.\nlet value = 1;\n",
    );
    assert!(violations.is_empty());
}

#[test]
fn check_long_comment_runs_flags_five_consecutive_comments() {
    let content = "// one\n// two\n// three\n// four\n// five\nlet value = 1;\n";
    let violations = check_long_comment_runs("src/example.rs", content);
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("Long comment run"));
}

#[test]
fn check_long_comment_runs_flags_a_divider_inside_a_cfg_test_block() {
    let content = "#[cfg(test)]\nmod tests {\n    // === Section ===\n}\n";
    let violations = check_long_comment_runs("src/example.rs", content);
    assert_eq!(violations.len(), 1);
    assert_eq!(violations[0].line, 3);
}

#[test]
fn check_long_comment_runs_allows_four_consecutive_comments() {
    let content = "// one\n// two\n// three\n// four\nlet value = 1;\n";
    let violations = check_long_comment_runs("src/example.rs", content);
    assert!(violations.is_empty());
}
