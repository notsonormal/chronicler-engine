//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use crate::domain::model::template::TemplateVars;

pub(crate) fn wrap_xml(content: &str, tag: &str) -> String {
    let indented = content
        .lines()
        .map(|line| {
            if line.is_empty() {
                line.to_string()
            } else {
                format!("    {line}")
            }
        })
        .collect::<Vec<_>>()
        .join("\n");
    format!("<{tag}>\n{indented}\n</{tag}>")
}

pub(crate) fn render_global_rules_xml(
    global_rules: &[String],
    template_vars: Option<&TemplateVars>,
) -> Option<String> {
    if global_rules.is_empty() {
        return None;
    }
    let rules_text = global_rules
        .iter()
        .map(|rule| match template_vars {
            Some(vars) => format!("- {}", vars.render(rule)),
            None => format!("- {rule}"),
        })
        .collect::<Vec<_>>()
        .join("\n");
    Some(wrap_xml(&rules_text, "global_rules"))
}
