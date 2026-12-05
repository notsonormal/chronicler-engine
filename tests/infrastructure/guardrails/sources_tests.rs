use crate::sources::*;
use crate::{parsed, Violation};

fn messages(violations: &[Violation]) -> Vec<&str> {
    violations
        .iter()
        .map(|violation| violation.message.as_str())
        .collect()
}

const DENY_WITH_RATIONALES: &str = "\
#![deny(
    // Prevent panics in production.
    clippy::unwrap_used,
    // No debug prints.
    clippy::dbg_macro
)]
";

#[test]
fn check_clippy_deny_rationales_allows_a_lint_with_a_rationale() {
    let violations = check_clippy_deny_rationales("src/lib.rs", DENY_WITH_RATIONALES);
    assert!(violations.is_empty(), "{:?}", messages(&violations));
}

#[test]
fn check_clippy_deny_rationales_flags_a_lint_with_no_rationale() {
    let source =
        "#![deny(\n    // Prevent panics.\n    clippy::unwrap_used,\n    clippy::dbg_macro\n)]\n";
    let violations = check_clippy_deny_rationales("src/lib.rs", source);
    assert_eq!(violations.len(), 1, "{:?}", messages(&violations));
    assert_eq!(violations[0].line, 4);
    assert_eq!(
        violations[0].message,
        "the denied lint `clippy::dbg_macro` has no rationale. Put a `//` comment line above it \
         that says why the lint is denied."
    );
}

#[test]
fn check_clippy_deny_rationales_does_not_share_one_rationale_between_two_lints() {
    let source = "#![deny(\n    // Prevent panics.\n    clippy::unwrap_used,\n    clippy::expect_used,\n)]\n";
    let violations = check_clippy_deny_rationales("src/lib.rs", source);
    assert_eq!(violations.len(), 1, "{:?}", messages(&violations));
    assert!(violations[0].message.contains("clippy::expect_used"));
}

#[test]
fn check_clippy_deny_rationales_flags_two_lints_on_one_line() {
    let source =
        "#![deny(\n    // Prevent panics.\n    clippy::unwrap_used, clippy::expect_used,\n)]\n";
    let violations = check_clippy_deny_rationales("src/lib.rs", source);
    assert_eq!(violations.len(), 1, "{:?}", messages(&violations));
    assert_eq!(violations[0].line, 3);
    assert_eq!(
        violations[0].message,
        "the deny block line `clippy::unwrap_used, clippy::expect_used,` is not one lint name. \
         Write one lint per line, its rationale on the `//` line above."
    );
}

#[test]
fn check_clippy_deny_rationales_flags_a_rationale_after_the_lint() {
    let source = "#![deny(\n    clippy::unwrap_used, // Prevent panics.\n)]\n";
    let violations = check_clippy_deny_rationales("src/lib.rs", source);
    assert_eq!(violations.len(), 1, "{:?}", messages(&violations));
    assert_eq!(violations[0].line, 2);
    assert!(
        violations[0]
            .message
            .contains("one lint per line, its rationale on the `//` line above"),
        "{:?}",
        messages(&violations)
    );
}

#[test]
fn check_clippy_deny_rationales_flags_a_missing_deny_block() {
    let violations = check_clippy_deny_rationales("src/lib.rs", "pub mod error;\n");
    assert_eq!(violations.len(), 1);
    assert_eq!(
        violations[0].message,
        "the `#![deny(...)]` block of lint attributes is not in this file. Restore the block, \
         or point this guardrail at the file that holds it."
    );
}

#[test]
fn check_guardrail_checks_documented_allows_a_documented_check() {
    let file = parsed(
        "infrastructure/guardrails/g.rs",
        "/// Requires a thing.\n#[allow(dead_code)]\npub fn check_thing() {}\n\
         fn check_private() {}\npub fn helper() {}\n",
    );
    let violations = check_guardrail_checks_documented(&file);
    assert!(violations.is_empty(), "{:?}", messages(&violations));
}

#[test]
fn check_guardrail_checks_documented_flags_a_check_with_no_doc() {
    let file = parsed(
        "infrastructure/guardrails/g.rs",
        "// Only a plain comment.\npub fn check_thing() {}\n\n///\npub fn check_empty_doc() {}\n",
    );
    let violations = check_guardrail_checks_documented(&file);
    let lines: Vec<usize> = violations.iter().map(|violation| violation.line).collect();
    assert_eq!(lines, vec![2, 5], "{:?}", messages(&violations));
    assert_eq!(
        violations[0].message,
        "the guardrail check `check_thing` has no `///` doc comment. Add one above it that says \
         what the check requires."
    );
}

#[test]
fn check_guardrail_checks_documented_skips_mod_rs_tests_and_other_folders() {
    let undocumented = "pub fn check_thing() {}\n";
    for path in [
        "infrastructure/guardrails/mod.rs",
        "infrastructure/guardrails/x_tests.rs",
        "http/check.rs",
    ] {
        let violations = check_guardrail_checks_documented(&parsed(path, undocumented));
        assert!(violations.is_empty(), "{path}: {:?}", messages(&violations));
    }
}
