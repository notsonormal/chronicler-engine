//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::utils::response::html_escape;
use crate::adapters::driving::http::view_models::{SafeHtml, SelectOptionView};

/// Renders an `<option>` list from `SelectOptionView`s, so the selects that
/// use it share one escaping and markup path. The game templates build their
/// own option lists. It is plain string building, not a template, so it has no
/// render failure to report.
pub(crate) fn select_options_html(options: Vec<SelectOptionView>) -> SafeHtml {
    let html = options
        .iter()
        .map(|option| {
            let selected = if option.selected { " selected" } else { "" };
            format!(
                "<option value=\"{}\"{selected}>{}</option>\n",
                html_escape(&option.value),
                html_escape(&option.label)
            )
        })
        .collect();
    SafeHtml::new(html)
}

/// Sentence punctuation directly before the ellipsis would read as the end of the
/// field rather than a cut, so it goes first — with any space it sat behind.
pub(crate) fn truncated_preview(text: &str) -> String {
    const MAX_PREVIEW_CHARS: usize = 120;
    const TRAILING_PUNCTUATION: [char; 6] = ['.', ',', ';', ':', '!', '?'];
    let text = text.replace('\n', " ");
    let text = text.trim();
    if text.chars().count() <= MAX_PREVIEW_CHARS {
        return text.to_string();
    }
    let head: String = text.chars().take(MAX_PREVIEW_CHARS).collect();
    let words = match head.rsplit_once(' ') {
        Some((words, _)) => words,
        None => head.as_str(),
    };
    let words =
        words.trim_end_matches(|c: char| c.is_whitespace() || TRAILING_PUNCTUATION.contains(&c));
    format!("{words}…")
}
