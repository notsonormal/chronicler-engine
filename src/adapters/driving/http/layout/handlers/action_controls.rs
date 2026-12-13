//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::application::generation::gate::Busy;

const SEND_LABEL: &str =
    r##"<svg class="icon" aria-hidden="true"><use href="#i-send"></use></svg> Send"##;
const GENERATING_LABEL: &str = r##"<svg class="icon icon-spin" aria-hidden="true"><use href="#i-loader-circle"></use></svg> Generating…"##;
const AUTOPLAY_LABEL: &str =
    r##"<svg class="icon" aria-hidden="true"><use href="#i-play"></use></svg> Autoplay"##;
const STOP_BUTTON: &str = r##"<button type="button" id="stop-btn" hx-post="/status/reset-busy" hx-swap="none"><svg class="icon" aria-hidden="true"><use href="#i-x"></use></svg> Stop</button>"##;

/// During write-ahead the Narration is already on screen, so Send keeps its own label rather than "Generating…".
pub fn send_control_answer(busy: Option<&Busy>) -> String {
    let (disabled, label) = match busy {
        Some(busy) if busy.writes_ahead() => (" disabled", SEND_LABEL),
        Some(_) => (" disabled", GENERATING_LABEL),
        None => ("", SEND_LABEL),
    };
    format!(
        r#"<button type="submit" id="submit-btn" form="command-form"{disabled}>{label}</button>"#
    )
}

pub fn autoplay_controls_answer(busy: Option<&Busy>) -> String {
    let disabled = if busy.is_some() { " disabled" } else { "" };
    let stop = if busy.is_some_and(Busy::is_autoplay) {
        STOP_BUTTON
    } else {
        ""
    };
    format!(
        r#"<button type="submit" id="autoplay-btn" form="autoplay-form" title="Let the engine play the Persona for this many cycles"{disabled}>{AUTOPLAY_LABEL}</button>{stop}"#
    )
}
