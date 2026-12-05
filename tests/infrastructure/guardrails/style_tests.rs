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

#[test]
fn check_task_references_flags_each_task_word_in_each_comment_form() {
    let content = "// TODO: split this\n\
                   /// Kept until the dock rework, see ticket 12.\n\
                   //! See issue #42.\n\
                   let value = 1; // plain\n\
                   // ticket 7 asked for it\n\
                   // fixme later\n\
                   // xxx\n\
                   // From review: keep the lock\n\
                   // per review\n\
                   // the wayfinder plan\n";
    let violations = check_task_references("src/example.rs", content);
    let lines: Vec<usize> = violations.iter().map(|violation| violation.line).collect();
    assert_eq!(lines, vec![1, 2, 3, 5, 6, 7, 8, 9, 10], "{violations:?}");
    assert_eq!(
        violations[0].message,
        "comment references a task (`TODO`): a task reference rots once the task \
         closes. Put it in the commit message or the issue under `work/`, and \
         keep only the lasting reason in the comment"
    );
}

#[test]
fn check_task_references_flags_a_trailing_comment() {
    let violations =
        check_task_references("src/example.rs", "let value = 1;\nlet x = 1; // TODO fix\n");
    let lines: Vec<usize> = violations.iter().map(|violation| violation.line).collect();
    assert_eq!(lines, vec![2], "{violations:?}");
}

#[test]
fn check_task_references_allows_a_double_slash_inside_a_string() {
    let content = "let url = \"http://x\"; \n\
                   let quoted = \"a \\\" // TODO\";\n";
    let violations = check_task_references("src/example.rs", content);
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn check_task_references_flags_a_comment_that_cites_a_one_off_issue() {
    let violations = check_task_references(
        "src/example.rs",
        "// The order is decided in work/issues/ready/07-x.md.\n",
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("`work/issues/`"));
}

#[test]
fn check_task_references_allows_code_and_lasting_comments() {
    let content = "let todo_list = vec![\"TODO\"];\n\
                   // The issuer of the token is the gate.\n\
                   // A reviewer reads this; the tissue is fine.\n\
                   // Retries are added for each failed call.\n";
    let violations = check_task_references("src/example.rs", content);
    assert!(violations.is_empty(), "{violations:?}");
}
