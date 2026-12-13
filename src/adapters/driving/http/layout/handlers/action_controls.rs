//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::AppState;
use crate::application::games::view_query::Status;
use crate::application::generation::gate::Busy;
use crate::domain::model::game::GameId;

const SEND_LABEL: &str =
    r##"<svg class="icon" aria-hidden="true"><use href="#i-send"></use></svg> Send"##;
const GENERATING_LABEL: &str = r##"<svg class="icon icon-spin" aria-hidden="true"><use href="#i-loader-circle"></use></svg> Generating…"##;
const AUTOPLAY_LABEL: &str =
    r##"<svg class="icon" aria-hidden="true"><use href="#i-play"></use></svg> Autoplay"##;

/// `data-autoplay` marks the Stop of a run: the stylesheet keys the action area's swap
/// on it.
fn stop_button(busy: &Busy) -> String {
    let autoplay = if busy.is_autoplay() {
        " data-autoplay"
    } else {
        ""
    };
    format!(
        r##"<button type="button" id="stop-btn" hx-post="/status/reset-busy" hx-swap="none"{autoplay}><svg class="icon" aria-hidden="true"><use href="#i-x"></use></svg> Stop</button>"##
    )
}

/// During a write ahead the Narration is already on screen and the player waits for
/// nothing, so Send keeps its own label; the story memory line alone names the write.
/// `#command-form` lives in the shell, outside this fragment.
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
    let stop = busy
        .filter(|busy| matches!(busy, Busy::Autoplay { .. } | Busy::Draft(_)))
        .map(stop_button)
        .unwrap_or_default();
    format!(
        r#"<button type="submit" id="autoplay-btn" form="autoplay-form" title="Let the engine play the Persona for this many cycles"{disabled}>{AUTOPLAY_LABEL}</button>{stop}"#
    )
}

/// A Game that cannot be read renders idle; the status display reports the failure.
fn busy_of_game(state: &AppState, game: Option<GameId>) -> Option<Busy> {
    game.and_then(|game_id| match state.game_view_query.status(game_id) {
        Ok(Status::Busy(busy)) => Some(busy),
        Ok(Status::Failed(_) | Status::Idle) | Err(_) => None,
    })
}

pub fn render_send_control(state: &AppState, game: Option<GameId>) -> String {
    send_control_answer(busy_of_game(state, game).as_ref())
}

pub fn render_autoplay_controls(state: &AppState, game: Option<GameId>) -> String {
    autoplay_controls_answer(busy_of_game(state, game).as_ref())
}
