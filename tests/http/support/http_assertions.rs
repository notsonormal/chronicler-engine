use std::sync::Arc;

use axum::http::StatusCode;

use chronicler_engine::adapters::driving::http::AppState;
use chronicler_engine::domain::model::state::message_types::MessageType;
use chronicler_engine::test_support::ScriptedModel;

use super::app_wiring::app_with_model;
use super::http_fixtures::story_of;
use super::http_requests::{post_action, post_on_message, response_body, wait_settled};

pub const STILL_THINKING: &str = "Still thinking...";

/// A refusal: the refused status, and the answer names the reason.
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

/// Read through the forensics seam, so a test pins what the Game recorded, not the
/// fake's own call log.
pub fn llm_call_count(state: &AppState, agent_name: &str) -> usize {
    state
        .game_view_query
        .list_latest_llm_messages(50)
        .expect("list_latest_llm_messages should succeed")
        .into_iter()
        .filter(|message| message.agent_name == agent_name)
        .count()
}

/// The selected option is the only server-observable proof that a stored
/// posture (or mode) reached the rendered form; an unselected select renders
/// the same shell whatever the stored value is.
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

/// The words of the story memory line when it is the last element of the story log,
/// after its last entry, and `None` otherwise. Inside an entry, the line would be
/// followed by the closing tag of that entry.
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

/// Only a button with no visible text depends on its `aria-label` for a name.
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

/// The two parts of the action controls, as the client fetches them: the body of
/// `GET /screen?parts=send-control` and the content of `GET /screen?parts=autoplay-controls`.
pub struct ActionControls {
    pub send: String,
    pub autoplay: String,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum StopShown {
    Nowhere,
    BesideSend,
    InAutoplayPart,
}

pub fn assert_action_controls(
    controls: &ActionControls,
    send_disabled: bool,
    autoplay_disabled: bool,
    stop_shown: StopShown,
    label: &str,
) {
    let ActionControls { send, autoplay } = controls;
    let send_tag = opening_tag_of_id(send, "submit-btn")
        .unwrap_or_else(|| panic!("{label}: the send part renders #submit-btn: {send}"));
    let autoplay_tag = opening_tag_of_id(autoplay, "autoplay-btn")
        .unwrap_or_else(|| panic!("{label}: the autoplay part renders #autoplay-btn: {autoplay}"));
    assert!(
        send_tag.contains(r#"form="command-form""#),
        "{label}: Send submits #command-form: {send_tag}"
    );
    assert!(
        autoplay_tag.contains(r#"form="autoplay-form""#),
        "{label}: Autoplay submits #autoplay-form: {autoplay_tag}"
    );
    assert_eq!(
        send_tag.contains(" disabled"),
        send_disabled,
        "{label}: Send disabled: {send_tag}"
    );
    assert_eq!(
        autoplay_tag.contains(" disabled"),
        autoplay_disabled,
        "{label}: Autoplay disabled: {autoplay_tag}"
    );
    assert!(
        !send.contains("autoplay-btn"),
        "{label}: the send part holds no Autoplay: {send}"
    );
    assert!(
        !autoplay.contains("submit-btn"),
        "{label}: the autoplay part holds no Send: {autoplay}"
    );
    let shown = match (
        opening_tag_of_id(send, "stop-btn"),
        opening_tag_of_id(autoplay, "stop-btn"),
    ) {
        (None, None) => StopShown::Nowhere,
        (Some(stop), None) => {
            assert_stop_posts_the_stop(&stop, label);
            StopShown::BesideSend
        }
        (None, Some(stop)) => {
            assert_stop_posts_the_stop(&stop, label);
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

pub async fn assert_a_stale_message_is_refused(uri: &str, sentence: &str) {
    let model = Arc::new(ScriptedModel::new().turn("You look around."));
    let (app, state) = app_with_model(Arc::clone(&model));
    assert!(post_action(&app, "look").await.status().is_success());
    assert!(wait_settled(&state, 2000).await, "the Job settles");
    let story = || {
        story_of(&state)
            .iter()
            .map(|message| (message.id, message.swipes.len()))
            .collect::<Vec<_>>()
    };
    let before = story();
    let input = story_of(&state)
        .iter()
        .find(|message| message.message_type == MessageType::Input)
        .expect("the story holds the Input")
        .id;

    let response = post_on_message(&app, uri, input).await;

    assert_eq!(response.status(), StatusCode::CONFLICT, "POST {uri}");
    let body = response_body(response).await;
    assert!(body.contains(sentence), "POST {uri}: {body}");
    assert!(
        body.contains("The page showed a Message that is no longer the last one."),
        "POST {uri}: {body}"
    );
    assert_eq!(story(), before, "the refused request wrote nothing");
}

pub fn button_tags_with_class(html: &str, class: &str) -> Vec<String> {
    html.split("<button")
        .skip(1)
        .filter_map(|rest| rest.split('>').next())
        .filter(|tag| tag.contains(class))
        .map(|tag| tag.to_string())
        .collect()
}

/// The Edit, Delete, Previous swipe, Retry, Rewrite and Room buttons of a story log, by kind.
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
