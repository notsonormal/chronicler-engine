use crate::model_markers::check_names_no_chat_template_marker;

#[test]
fn test_check_names_no_chat_template_marker_rejects_each_marker_with_its_line() {
    let source = "fn clean() {}\nlet open = \"<|channel>thought\";\n// a comment on </thought>\nlet re = r\"^\\s*<channel\\|>\";\n";
    let violations = check_names_no_chat_template_marker("application/prompting/probe.rs", source);
    let found: Vec<(usize, bool)> = violations
        .iter()
        .map(|violation| (violation.line, violation.message.contains("<|channel>")))
        .collect();
    assert_eq!(
        found,
        vec![(2, true), (3, false), (4, false)],
        "{violations:?}"
    );
}

#[test]
fn test_check_names_no_chat_template_marker_accepts_the_agents_own_tags() {
    let source = "const TAG: &str = \"<suggestion>\";\nlet line = \"<br> is not a marker\";\n";
    assert!(check_names_no_chat_template_marker("application/agents/probe.rs", source).is_empty());
}
