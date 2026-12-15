//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use pulldown_cmark::{CowStr, Event, Options, Parser, Tag, TagEnd, html};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum ImagesShown {
    /// The text of the World's author: every image shows, a local path or a remote address.
    All,
    /// Any other text: no image shows.
    None,
}

impl ImagesShown {
    fn shows(self) -> bool {
        self == Self::All
    }
}

/// An image that does not show leaves nothing: no alt text, and no empty paragraph
/// where it stood alone on its line. A link to an address that is not a web address
/// keeps only its words, because a `javascript:` link runs in the dashboard on a click.
pub(crate) fn markdown_to_html(text: &str, images: ImagesShown) -> String {
    let mut html_output = String::new();
    html::push_html(&mut html_output, sanitized_events(text, images).into_iter());
    html_output
}

/// The text as the one line that a button can hold. Emphasis, strong text, strikethrough,
/// code and the curly-quote tags stay. A link gives way to its words and an image leaves
/// nothing. A block end, a hard break and a rule each become one space.
pub(crate) fn markdown_to_inline_html(text: &str) -> String {
    let mut events: Vec<Event<'static>> = Vec::new();
    let mut ends_with_separator = false;
    for event in sanitized_events(text, ImagesShown::None) {
        let separator = match &event {
            Event::Start(Tag::Emphasis | Tag::Strong | Tag::Strikethrough)
            | Event::End(TagEnd::Emphasis | TagEnd::Strong | TagEnd::Strikethrough)
            | Event::Text(_)
            | Event::Code(_)
            | Event::SoftBreak
            | Event::InlineHtml(_) => {
                ends_with_separator = false;
                events.push(event);
                continue;
            }
            Event::End(TagEnd::Link) => false,
            Event::End(_) | Event::HardBreak | Event::Rule => true,
            _ => false,
        };
        if separator && !ends_with_separator {
            events.push(Event::Text(" ".into()));
            ends_with_separator = true;
        }
    }
    let mut html_output = String::new();
    html::push_html(&mut html_output, events.into_iter());
    html_output.trim().to_string()
}

fn sanitized_events(text: &str, images: ImagesShown) -> Vec<Event<'static>> {
    let mut image_shown: Option<bool> = None;
    let mut links_kept: Vec<bool> = Vec::new();
    let mut events: Vec<Event<'static>> = Vec::new();
    for event in Parser::new_ext(text, Options::ENABLE_SMART_PUNCTUATION) {
        match (&event, image_shown) {
            (Event::Start(Tag::Link { dest_url, .. }), None) => {
                let kept = is_web_address(dest_url);
                links_kept.push(kept);
                if kept {
                    events.push(event.into_static());
                }
            }
            (Event::End(TagEnd::Link), None) => {
                if links_kept.pop().unwrap_or(true) {
                    events.push(event.into_static());
                }
            }
            (Event::Start(Tag::Image { .. }), _) => {
                let shown = images.shows();
                image_shown = Some(shown);
                if shown {
                    events.push(event.into_static());
                }
            }
            (Event::End(TagEnd::Image), Some(shown)) => {
                image_shown = None;
                if shown {
                    events.push(event.into_static());
                }
            }
            // The alt text of an image is plain text: no quote tags inside it.
            (_, Some(true)) => events.push(event.into_static()),
            (_, Some(false)) => {}
            (Event::End(TagEnd::Paragraph), None) => {
                while matches!(events.last(), Some(Event::SoftBreak)) {
                    events.pop();
                }
                if matches!(events.last(), Some(Event::Start(Tag::Paragraph))) {
                    events.pop();
                } else {
                    events.push(event.into_static());
                }
            }
            (_, None) => events.extend(sanitize_markdown_event(event)),
        }
    }
    events
}

fn is_web_address(address: &str) -> bool {
    ["http://", "https://"].iter().any(|scheme| {
        address
            .get(..scheme.len())
            .is_some_and(|start| start.eq_ignore_ascii_case(scheme))
    })
}

fn sanitize_markdown_event(event: Event<'_>) -> Vec<Event<'static>> {
    match event {
        Event::Text(text) => render_quote_events(&text),
        Event::Html(raw_html) | Event::InlineHtml(raw_html) => {
            vec![Event::Text(raw_html.to_string().into())]
        }
        safe_event => vec![safe_event.into_static()],
    }
}

fn render_quote_events(text: &str) -> Vec<Event<'static>> {
    let mut events = Vec::new();
    let mut text_start = 0;

    for (quote_index, character) in text.char_indices() {
        let quote_tag = match character {
            '\u{201C}' => "<q>",
            '\u{201D}' => "</q>",
            _ => continue,
        };
        if text_start < quote_index {
            events.push(Event::Text(text[text_start..quote_index].to_owned().into()));
        }
        events.push(Event::InlineHtml(CowStr::from(quote_tag).into_static()));
        text_start = quote_index + character.len_utf8();
    }

    if text_start < text.len() {
        events.push(Event::Text(text[text_start..].to_owned().into()));
    }
    events
}
