use axum::http::StatusCode;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::llm_message::LlmMessagesFilter;

use super::http_requests::{fetch_part, response_body};

pub const STILL_THINKING: &str = "Still thinking...";

pub async fn assert_refused(response: axum::response::Response<axum::body::Body>, reason: &str) {
    let status = response.status();
    let body = response_body(response).await;
    assert_eq!(status, StatusCode::BAD_REQUEST, "the refusal: {body}");
    assert!(
        body.contains(reason),
        "the refusal names {reason:?}: {body}"
    );
}

pub fn assert_still_thinking(body: &str) {
    assert!(
        body.contains(STILL_THINKING),
        "the refusal must answer the wait state, got: {body}"
    );
}

pub fn llm_call_count(state: &AppState, agent_name: &str) -> usize {
    state
        .game_view_query
        .list_latest_llm_messages(LlmMessagesFilter::All, 50)
        .expect("list_latest_llm_messages should succeed")
        .into_iter()
        .filter(|message| message.agent_name == agent_name)
        .count()
}

pub fn assert_option_selected(html: &str, value: &str, msg: &str) {
    assert!(
        html.contains(&format!(r#"<option value="{value}" selected"#)),
        "{msg}: {html}"
    );
}

pub fn assert_story_log_ends_with_message(story_log: &str, message_id: u64, msg: &str) {
    let last_rendered = story_log
        .rsplit(r#"id="entry-"#)
        .next()
        .and_then(|rest| rest.split('"').next())
        .expect("the story log fragment renders entries");
    assert_eq!(last_rendered, message_id.to_string(), "{msg}: {story_log}");
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PendingInputHtml {
    pub timestamp: String,
    pub text: String,
    pub edit_disabled: bool,
}

pub fn pending_row_of(story_log: &str) -> Option<PendingInputHtml> {
    let after_last_saved = story_log
        .rfind(r#"id="entry-"#)
        .map_or(story_log, |start| &story_log[start..]);
    for chunk in after_last_saved.split(r#"<div class="log-entry "#).skip(1) {
        let entry = format!(r#"<div class="log-entry {chunk}"#);
        let tag_end = opening_tag_end(&entry);
        let opening = &entry[..tag_end];
        let Some(pending) = attribute_value(opening, "data-pending") else {
            continue;
        };
        assert!(
            attribute_value(opening, "data-id").is_none(),
            "a pending row must carry no data-id: {opening}"
        );
        assert_eq!(
            pending, "input",
            "only a typed Input renders pending: {opening}"
        );
        let log_type = chunk.split('"').next()?.trim();
        assert_eq!(log_type, "input", "a pending Input uses .input: {opening}");
        let body = &entry[tag_end + 1..];
        let timestamp = body
            .split(r#"<span class="timestamp">"#)
            .nth(1)
            .and_then(|rest| rest.split("</span>").next())
            .map(|raw| visible_text(raw).trim().to_string())?;
        let edit_disabled = button_tags_with_class(body, "edit-btn")
            .first()
            .is_some_and(|tag| tag.contains(" disabled"));
        let text = body
            .split(r#"<span class="text">"#)
            .nth(1)
            .and_then(|rest| rest.split("</span>").next())
            .map(|raw| visible_text(raw).trim().to_string())?;
        return Some(PendingInputHtml {
            timestamp,
            text,
            edit_disabled,
        });
    }
    None
}

/// Requires a single trailing `</div>` so a line nested inside a `.log-entry` does not match.
pub fn story_memory_line_of(story_log: &str) -> Option<String> {
    let after_last_entry = story_log
        .rfind(r#"class="log-entry"#)
        .map_or(story_log, |start| &story_log[start..]);
    let line = after_last_entry
        .split(r#"<div class="story-memory-line""#)
        .nth(1)?;
    if line.matches("</div>").count() != 1 || !line.trim_end().ends_with("</div>") {
        return None;
    }
    Some(visible_text(line).trim().to_string())
}

pub fn status_error_message(fragment: &str) -> &str {
    let marker = r#"<pre class="error-detail-raw">"#;
    let start = fragment
        .find(marker)
        .map(|i| i + marker.len())
        .unwrap_or_else(|| panic!("expected a status error disclosure, got: {fragment}"));
    let rest = &fragment[start..];
    rest.split("</pre>").next().unwrap_or(rest)
}

pub fn attribute_value(opening_tag: &str, name: &str) -> Option<String> {
    let marker = format!(" {name}=\"");
    let start = opening_tag.find(&marker)? + marker.len();
    let length = opening_tag[start..].find('"')?;
    Some(unescape(&opening_tag[start..start + length]))
}

fn unescape(text: &str) -> String {
    text.replace("&quot;", "\"")
        .replace("&#34;", "\"")
        .replace("&#39;", "'")
        .replace("&lt;", "<")
        .replace("&gt;", ">")
        .replace("&amp;", "&")
}

fn opening_tag_end(markup: &str) -> usize {
    let mut quote: Option<char> = None;
    for (offset, character) in markup.char_indices() {
        if Some(character) == quote {
            quote = None;
        } else if quote.is_none() && (character == '"' || character == '\'') {
            quote = Some(character);
        } else if quote.is_none() && character == '>' {
            return offset;
        }
    }
    panic!("an opening tag must close: {markup}");
}

/// Drops everything between `<` and `>`: the templates escape both in text nodes.
fn visible_text(markup: &str) -> String {
    let mut text = String::new();
    let mut inside_tag = false;
    for character in markup.chars() {
        match character {
            '<' => inside_tag = true,
            '>' => inside_tag = false,
            _ if !inside_tag => text.push(character),
            _ => {}
        }
    }
    text
}

pub fn icon_buttons_without_matching_name(html: &str) -> Vec<String> {
    const CLOSE: &str = "</button>";
    let mut offenders = Vec::new();
    let mut rest = html;
    while let Some(start) = rest.find("<button") {
        let button = &rest[start..];
        let opening_end = opening_tag_end(button);
        let close = button.find(CLOSE).expect("a button must close");
        let opening_tag = &button[..=opening_end];
        if visible_text(&button[opening_end + 1..close])
            .trim()
            .is_empty()
        {
            let label = attribute_value(opening_tag, "aria-label");
            let tooltip = attribute_value(opening_tag, "title");
            let named = label.as_deref().is_some_and(|name| !name.trim().is_empty());
            let says_the_same = tooltip.is_none() || tooltip == label;
            if !named || !says_the_same {
                offenders.push(opening_tag.to_string());
            }
        }
        rest = &button[close + CLOSE.len()..];
    }
    offenders
}

pub fn svgs_not_hidden_from_assistive_technology(html: &str) -> Vec<String> {
    html.match_indices("<svg")
        .map(|(start, _)| {
            let svg = &html[start..];
            svg[..=opening_tag_end(svg)].to_string()
        })
        .filter(|opening_tag| {
            attribute_value(opening_tag, "aria-hidden").as_deref() != Some("true")
        })
        .collect()
}

fn icon_ids(markup: &str, marker: &str) -> Vec<String> {
    const PREFIX: &str = "i-";
    assert!(
        marker.ends_with(PREFIX),
        "the marker must end with `{PREFIX}`"
    );
    markup
        .match_indices(marker)
        .map(|(start, found)| {
            let name = &markup[start + found.len()..];
            name[..name.find('"').expect("an icon id must close")].to_string()
        })
        .collect()
}

pub fn referenced_icons(html: &str) -> Vec<String> {
    icon_ids(html, "href=\"#i-")
}

pub fn defined_icons(shell: &str) -> Vec<String> {
    icon_ids(shell, "<symbol id=\"i-")
}

pub fn opening_tag_of_id(html: &str, id: &str) -> Option<String> {
    let marker = format!("id=\"{id}\"");
    let at = html.find(&marker)?;
    let start = html[..at].rfind('<')?;
    let end = at + html[at..].find('>')?;
    Some(html[start..=end].to_string())
}

pub struct ActionControls {
    pub send: String,
    pub more_actions: String,
    pub autoplay_start: String,
    pub autoplay: String,
}

#[derive(Debug, Clone, Copy, Default)]
pub struct ActionControlExpectations {
    pub send_disabled: bool,
    pub more_actions_disabled: bool,
    pub autoplay_disabled: bool,
}

pub async fn fetch_action_controls(app: &axum::Router) -> ActionControls {
    ActionControls {
        send: fetch_part(app, "send-control").await,
        more_actions: fetch_part(app, "more-actions-control").await,
        autoplay_start: fetch_part(app, "autoplay-start-control").await,
        autoplay: fetch_part(app, "autoplay-controls").await,
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum StopShown {
    Nowhere,
    ReplacesSend,
    BesideSend,
    InAutoplayPart,
}

fn assert_submit_btn(send: &str, send_disabled: bool, label: &str) {
    let send_tag = opening_tag_of_id(send, "submit-btn")
        .unwrap_or_else(|| panic!("{label}: the send part renders #submit-btn: {send}"));
    assert!(
        send_tag.contains(r#"form="command-form""#),
        "{label}: Send submits #command-form: {send_tag}"
    );
    assert_eq!(
        send_tag.contains(" disabled"),
        send_disabled,
        "{label}: Send disabled: {send_tag}"
    );
}

pub fn assert_action_controls(
    controls: &ActionControls,
    expectations: ActionControlExpectations,
    stop_shown: StopShown,
    label: &str,
) {
    let ActionControls {
        send,
        more_actions,
        autoplay_start,
        autoplay,
    } = controls;
    let more_tag = opening_tag_of_id(more_actions, "more-actions-btn").unwrap_or_else(|| {
        panic!("{label}: the more-actions part renders #more-actions-btn: {more_actions}")
    });
    assert_eq!(
        more_tag.contains(" disabled"),
        expectations.more_actions_disabled,
        "{label}: More actions disabled: {more_tag}"
    );
    let autoplay_tag = opening_tag_of_id(autoplay_start, "autoplay-btn").unwrap_or_else(|| {
        panic!("{label}: the autoplay-start part renders #autoplay-btn: {autoplay_start}")
    });
    assert!(
        autoplay_tag.contains(r#"form="autoplay-form""#),
        "{label}: Autoplay submits #autoplay-form: {autoplay_tag}"
    );
    assert_eq!(
        autoplay_tag.contains(" disabled"),
        expectations.autoplay_disabled,
        "{label}: Autoplay disabled: {autoplay_tag}"
    );
    assert!(
        !send.contains("autoplay-btn") && !send.contains("more-actions-btn"),
        "{label}: the send part holds no Autoplay or More actions: {send}"
    );
    assert!(
        !autoplay.contains("submit-btn") && !autoplay.contains("more-actions-btn"),
        "{label}: the autoplay part holds no Send or More actions: {autoplay}"
    );
    let send_stop = opening_tag_of_id(send, "stop-btn");
    let autoplay_stop = opening_tag_of_id(autoplay, "stop-btn");
    let shown = match (send_stop, autoplay_stop) {
        (None, None) => {
            assert_submit_btn(send, expectations.send_disabled, label);
            StopShown::Nowhere
        }
        (Some(stop), None) => {
            assert_stop_posts_the_stop(&stop, label);
            if opening_tag_of_id(send, "submit-btn").is_some() {
                assert_submit_btn(send, expectations.send_disabled, label);
                StopShown::BesideSend
            } else {
                StopShown::ReplacesSend
            }
        }
        (None, Some(stop)) => {
            assert_stop_posts_the_stop(&stop, label);
            assert_submit_btn(send, expectations.send_disabled, label);
            StopShown::InAutoplayPart
        }
        (Some(_), Some(_)) => panic!("{label}: both parts render Stop: {send} {autoplay}"),
    };
    assert_eq!(
        shown, stop_shown,
        "{label}: where Stop renders: {send} {autoplay}"
    );
}

fn assert_stop_posts_the_stop(stop: &str, label: &str) {
    assert!(
        stop.contains(r#"hx-post="/status/reset-busy""#),
        "{label}: Stop posts to /status/reset-busy: {stop}"
    );
}

pub fn button_tags_with_class(html: &str, class: &str) -> Vec<String> {
    html.split("<button")
        .skip(1)
        .filter_map(|rest| rest.split('>').next())
        .filter(|tag| tag.contains(class))
        .map(|tag| tag.to_string())
        .collect()
}

pub fn story_changing_controls(story_log: &str) -> Vec<(&'static str, Vec<String>)> {
    let swipe_buttons = |label: &str| -> Vec<String> {
        button_tags_with_class(story_log, "swipe-btn")
            .into_iter()
            .filter(|tag| tag.contains(&format!("aria-label=\"{label}\"")))
            .collect()
    };
    vec![
        ("Edit", button_tags_with_class(story_log, "edit-btn")),
        ("Delete", button_tags_with_class(story_log, "delete-btn")),
        ("Previous swipe", swipe_buttons("Previous swipe")),
        ("Retry", swipe_buttons("Retry")),
        ("Rewrite", button_tags_with_class(story_log, "rewrite-btn")),
        ("Room", button_tags_with_class(story_log, "room-btn")),
    ]
}

pub fn assert_controls(controls: &[(&'static str, Vec<String>)], disabled: bool, label: &str) {
    for (kind, tags) in controls {
        assert!(
            !tags.is_empty(),
            "{label}: the story log offers a {kind} control"
        );
        for tag in tags {
            assert_eq!(
                tag.contains(" disabled"),
                disabled,
                "{label}: {kind}: {tag}"
            );
        }
    }
}
