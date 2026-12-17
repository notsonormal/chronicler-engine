//! Copies of a server rule in the dashboard: the markup of the error disclosure, the
//! slash-command palette and the `<option>` lists. Each check keeps one writer of a
//! fact, or compares the copy with the writer.

use std::sync::LazyLock;

use regex::Regex;

use crate::{guards_nothing, line_of, Violation};

static OPTION_WITH_LITERAL_VALUE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r#"<option\s+value=\\?"[^{"\\]"#).expect("option pattern"));

/// An `<option>` whose value is a literal in a Rust template string is a copy of an
/// enum's ids. The list comes from the domain type through `SelectOptionView`, so the
/// ids and the labels have one writer.
pub fn check_option_values_come_from_a_view(path: &str, content: &str) -> Vec<Violation> {
    OPTION_WITH_LITERAL_VALUE
        .find_iter(content)
        .map(|found| {
            Violation::new(
                path,
                line_of(content, found.start()),
                "an `<option>` with a literal value. Build the list from the domain type with a `SelectOptionView` and `select_options_html`, so the ids have one writer.",
            )
        })
        .collect()
}

static SLASH_COMMAND: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r#"cmd:\s*"(/[^"]*)""#).expect("slash command pattern"));

/// Every command that the palette offers is one that the engine parses as a command.
pub fn check_slash_commands_are_engine_commands(
    path: &str,
    script: &str,
    is_engine_command: impl Fn(&str) -> bool,
) -> Vec<Violation> {
    let offered: Vec<_> = SLASH_COMMAND.captures_iter(script).collect();
    if offered.is_empty() {
        return vec![guards_nothing(
            path,
            "the slash palette rule",
            "the script lists no `cmd: \"/...\"` entry",
        )];
    }
    offered
        .iter()
        .filter(|entry| !is_engine_command(&entry[1]))
        .map(|entry| {
            let whole = entry.get(0).expect("whole match");
            Violation::new(
                path,
                line_of(script, whole.start()),
                format!(
                    "the palette offers `{}` and `Action::parse` does not read it as an engine command. The narrator would get it as player text.",
                    &entry[1]
                ),
            )
        })
        .collect()
}

static CLASS_OF_DISCLOSURE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r#"class=\\?["']error-"#).expect("disclosure class pattern"));

/// The disclosure is cloned from the shell template, never written as markup in a script.
pub fn check_scripts_build_no_disclosure_markup(path: &str, script: &str) -> Vec<Violation> {
    CLASS_OF_DISCLOSURE
        .find_iter(script)
        .map(|found| {
            Violation::new(
                path,
                line_of(script, found.start()),
                "the script writes `class=\"error-...\"` markup. Clone the `error-disclosure` template of the shell, so the disclosure has one markup.",
            )
        })
        .collect()
}

const DISCLOSURE_TEMPLATE_OPEN: &str = "<template id=\"error-disclosure\">";

/// What differs between two renders of one disclosure: the ids and the texts.
fn disclosure_shape(markup: &str) -> String {
    static IDS: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r#"\s(?:id|aria-controls)="[^"]*""#).expect("id pattern"));
    static TEXTS: LazyLock<Regex> = LazyLock::new(|| {
        Regex::new(r#"(<span class="error-disclosure-text">|<pre class="error-detail-raw">)[^<]*"#)
            .expect("text pattern")
    });
    TEXTS
        .replace_all(&IDS.replace_all(markup, ""), "$1")
        .into_owned()
}

/// The `error-disclosure` template of the shell has the markup that the server writes
/// for a disclosure, so a script that clones it shows what the server shows.
/// `server_markup` is one render of `error_disclosure` with a detail.
pub fn check_disclosure_template_matches_the_server(
    path: &str,
    index_html: &str,
    server_markup: &str,
) -> Vec<Violation> {
    let Some(start) = index_html.find(DISCLOSURE_TEMPLATE_OPEN) else {
        return vec![guards_nothing(
            path,
            "the disclosure template rule",
            "the shell has no `<template id=\"error-disclosure\">`",
        )];
    };
    let body_start = start + DISCLOSURE_TEMPLATE_OPEN.len();
    let Some(length) = index_html[body_start..].find("</template>") else {
        return vec![Violation::new(
            path,
            line_of(index_html, start),
            "the `error-disclosure` template is never closed.",
        )];
    };
    let in_shell = disclosure_shape(&index_html[body_start..body_start + length]);
    let on_server = disclosure_shape(server_markup);
    if in_shell == on_server {
        return Vec::new();
    }
    vec![Violation::new(
        path,
        line_of(index_html, start),
        format!(
            "the `error-disclosure` template differs from the markup of `error_disclosure`.\n  shell:  {in_shell}\n  server: {on_server}"
        ),
    )]
}
