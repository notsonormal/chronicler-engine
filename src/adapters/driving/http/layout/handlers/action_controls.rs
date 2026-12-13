//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::application::generation::gate::Busy;

const SEND_LABEL: &str = r##"<svg class="icon" aria-hidden="true"><use href="#i-send"></use></svg> <span class="send-label-send">Send</span><span class="send-label-continue">Continue</span>"##;
const GENERATING_LABEL: &str = r##"<svg class="icon icon-spin" aria-hidden="true"><use href="#i-loader-circle"></use></svg> Generating…"##;
const AUTOPLAY_LABEL: &str =
    r##"<svg class="icon" aria-hidden="true"><use href="#i-play"></use></svg> Autoplay"##;
const STOP_BUTTON: &str = r##"<button type="button" id="stop-btn" hx-post="/status/reset-busy" hx-swap="none" hx-on::before-request="onStopBeforeRequest(event)" hx-on::after-request="onStopAfterRequest(event)"><svg class="icon" aria-hidden="true"><use href="#i-x"></use></svg> Stop</button>"##;

/// `#command-form` lives in the shell, so the button binds to it via `form`.
pub fn send_control_answer(busy: Option<&Busy>) -> String {
    let (disabled, label) = match busy {
        Some(busy) if busy.writes_ahead() => (" disabled", SEND_LABEL),
        Some(_) => (" disabled", GENERATING_LABEL),
        None => ("", SEND_LABEL),
    };
    let stop = match busy {
        Some(busy) if !busy.is_autoplay() => STOP_BUTTON,
        _ => "",
    };
    format!(
        r#"<button type="submit" id="submit-btn" form="command-form"{disabled}>{label}</button>{stop}"#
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
