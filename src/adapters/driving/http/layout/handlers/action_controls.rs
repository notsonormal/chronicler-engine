//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::application::generation::gate::Busy;

const CONTINUE_TOOLTIP: &str = "Continue — the narrator writes what happens next (Enter)";
const SEND_AUTOPLAY_BUSY_TOOLTIP: &str = "Send — unavailable while Autoplay is running";
const STOP_TOOLTIP: &str = "Stop the generation";
const MORE_ACTIONS_TOOLTIP: &str = "More actions";
const MORE_ACTIONS_BUSY_TOOLTIP: &str = "More actions — unavailable while the narrator is writing";
const AUTOPLAY_TOOLTIP: &str = "Let the engine play the Persona for this many cycles";
const AUTOPLAY_BUSY_TOOLTIP: &str = "Autoplay — unavailable while a Job is running";

const SEND_ICONS: &str = r##"<svg class="icon send-icon-send" aria-hidden="true"><use href="#i-send"></use></svg><svg class="icon send-icon-continue" aria-hidden="true"><use href="#i-chevrons-right"></use></svg>"##;

fn stop_button(extra_class: &str, label: &str) -> String {
    format!(
        r##"<button type="button" id="stop-btn" class="icon-btn stop{extra_class}" hx-post="/status/reset-busy" hx-swap="none" hx-on::before-request="onStopBeforeRequest(event)" hx-on::after-request="onStopAfterRequest(event)" title="{STOP_TOOLTIP}" aria-label="{STOP_TOOLTIP}"><svg class="icon" aria-hidden="true"><use href="#i-square"></use></svg>{label}</button>"##
    )
}

fn send_button(disabled: &str, label: &str) -> String {
    format!(
        r##"<button type="submit" id="submit-btn" class="icon-btn primary" form="command-form" data-keep="title aria-label" title="{label}" aria-label="{label}"{disabled}>{SEND_ICONS}</button>"##
    )
}

/// `#command-form` lives in the shell, so the button binds to it via `form`.
pub fn send_control_answer(busy: Option<&Busy>) -> String {
    match busy {
        None => send_button("", CONTINUE_TOOLTIP),
        Some(busy) if busy.is_send_free() => {
            format!(
                "{}{}",
                send_button("", CONTINUE_TOOLTIP),
                stop_button("", "")
            )
        }
        Some(busy) if busy.is_autoplay() => send_button(" disabled", SEND_AUTOPLAY_BUSY_TOOLTIP),
        Some(_) => stop_button("", ""),
    }
}

pub fn more_actions_control_answer(busy: Option<&Busy>) -> String {
    let locked = busy.is_some_and(|b| !b.is_send_free());
    let disabled = if locked { " disabled" } else { "" };
    let label = if locked {
        MORE_ACTIONS_BUSY_TOOLTIP
    } else {
        MORE_ACTIONS_TOOLTIP
    };
    format!(
        r##"<button type="button" id="more-actions-btn" class="icon-btn" aria-haspopup="menu" aria-expanded="false" aria-controls="more-actions-menu" data-keep="aria-expanded" title="{label}" aria-label="{label}"{disabled}><svg class="icon" aria-hidden="true"><use href="#i-ellipsis"></use></svg></button>"##
    )
}

/// `#autoplay-form` lives inside the More actions menu in the shell.
pub fn autoplay_start_control_answer(busy: Option<&Busy>) -> String {
    let disabled = if busy.is_some() { " disabled" } else { "" };
    let label = if busy.is_some() {
        AUTOPLAY_BUSY_TOOLTIP
    } else {
        AUTOPLAY_TOOLTIP
    };
    format!(
        r#"<button type="submit" id="autoplay-btn" form="autoplay-form" title="{label}" aria-label="{label}"{disabled}>Start</button>"#
    )
}

pub fn autoplay_controls_answer(busy: Option<&Busy>) -> String {
    if busy.is_some_and(Busy::is_autoplay) {
        stop_button(" autoplay-stop", " Stop")
    } else {
        String::new()
    }
}
