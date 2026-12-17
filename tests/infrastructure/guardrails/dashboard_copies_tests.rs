use crate::dashboard_copies::{
    check_disclosure_template_matches_the_server, check_option_values_come_from_a_view,
    check_scripts_build_no_disclosure_markup, check_slash_commands_are_engine_commands,
};

#[test]
fn test_check_option_values_rejects_a_literal_value() {
    let source = "const T: &str = r#\"<select>\n<option value=\"spell\" selected>Spell</option></select>\"#;\n";
    let violations = check_option_values_come_from_a_view("adapters/driving/http/x.rs", source);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].line, 2);
}

#[test]
fn test_check_option_values_accepts_a_value_from_the_template_data() {
    let source = "<option value=\"{{ room.id }}\">{{ room.name }}</option>\n<option value=\"{{ opt.value }}\"{% if opt.selected %} selected{% endif %}>x</option>";
    assert!(check_option_values_come_from_a_view("adapters/driving/http/x.rs", source).is_empty());
}

const PALETTE: &str = "const SLASH_COMMANDS = [\n  { cmd: \"/guide\", desc: \"a\" },\n  { cmd: \"/gone\", desc: \"b\" },\n];\n";

#[test]
fn test_check_slash_commands_rejects_a_command_the_engine_does_not_read() {
    let violations = check_slash_commands_are_engine_commands(
        "assets/dashboard-slash-menu.js",
        PALETTE,
        |command| command == "/guide",
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("/gone"));
}

#[test]
fn test_check_slash_commands_accepts_commands_the_engine_reads() {
    assert!(
        check_slash_commands_are_engine_commands("assets/dashboard-slash-menu.js", PALETTE, |_| {
            true
        })
        .is_empty()
    );
}

#[test]
fn test_check_slash_commands_guards_nothing_when_the_script_lists_none() {
    let violations = check_slash_commands_are_engine_commands(
        "assets/dashboard-slash-menu.js",
        "const SLASH_COMMANDS = [];\n",
        |_| true,
    );
    assert_eq!(violations.len(), 1);
}

#[test]
fn test_check_scripts_build_no_disclosure_markup_rejects_markup_in_a_string() {
    let script = "slot.innerHTML = '<div class=\"error-disclosure\">' + x;\n";
    assert_eq!(
        check_scripts_build_no_disclosure_markup("assets/dashboard-errors.js", script).len(),
        1
    );
}

#[test]
fn test_check_scripts_build_no_disclosure_markup_accepts_selectors() {
    let script = "place.querySelector(\".error-disclosure-text\");\nel.classList.add(\"error-disclosure-plain\");\n";
    assert!(
        check_scripts_build_no_disclosure_markup("assets/dashboard-errors.js", script).is_empty()
    );
}

const SERVER: &str = "<div class=\"error-disclosure\"><span class=\"error-disclosure-message\"><span class=\"error-disclosure-text\">Line</span></span><button type=\"button\" class=\"error-details-toggle\" aria-expanded=\"false\" aria-controls=\"p\" data-keep=\"aria-expanded\">Details</button><div class=\"error-detail-popover\" id=\"p\" hidden data-keep=\"hidden style\"><pre class=\"error-detail-raw\">raw</pre></div></div>";

fn shell_with(template: &str) -> String {
    format!("<body><template id=\"error-disclosure\">{template}</template></body>")
}

#[test]
fn test_check_disclosure_template_accepts_the_markup_of_the_server() {
    let template = SERVER
        .replace(" aria-controls=\"p\"", "")
        .replace(" id=\"p\"", "")
        .replace(">Line<", "><")
        .replace(">raw<", "><");
    assert!(
        check_disclosure_template_matches_the_server(
            "assets/index.html",
            &shell_with(&template),
            SERVER
        )
        .is_empty()
    );
}

#[test]
fn test_check_disclosure_template_rejects_a_changed_class() {
    let template = SERVER.replace("error-details-toggle", "error-toggle");
    let violations = check_disclosure_template_matches_the_server(
        "assets/index.html",
        &shell_with(&template),
        SERVER,
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
}

#[test]
fn test_check_disclosure_template_rejects_whitespace_between_the_tags() {
    let template = SERVER.replace("</span><button", "</span>\n  <button");
    let violations = check_disclosure_template_matches_the_server(
        "assets/index.html",
        &shell_with(&template),
        SERVER,
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
}

#[test]
fn test_check_disclosure_template_guards_nothing_without_the_template() {
    let violations =
        check_disclosure_template_matches_the_server("assets/index.html", "<body></body>", SERVER);
    assert_eq!(violations.len(), 1);
}
