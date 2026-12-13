//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::adapters::driving::http::AppState;
use crate::application::games::view_query::Status;
use crate::application::generation::gate::Busy;
use crate::domain::model::game::GameId;

/// The stylesheet shows one of the two words: "Continue" while `#command-input` is empty,
/// since an empty Send narrates on from the story, and "Send" once it holds text.
const SEND_LABEL: &str = r##"<svg class="icon" aria-hidden="true"><use href="#i-send"></use></svg> <span class="send-label-send">Send</span><span class="send-label-continue">Continue</span>"##;
const GENERATING_LABEL: &str = r##"<svg class="icon icon-spin" aria-hidden="true"><use href="#i-loader-circle"></use></svg> Generating…"##;
const AUTOPLAY_LABEL: &str =
    r##"<svg class="icon" aria-hidden="true"><use href="#i-play"></use></svg> Autoplay"##;
const STOP_BUTTON: &str = r##"<button type="button" id="stop-btn" hx-post="/status/reset-busy" hx-swap="none" hx-on::after-request="onStopAfterRequest(event)"><svg class="icon" aria-hidden="true"><use href="#i-x"></use></svg> Stop</button>"##;

/// `#command-form` lives in the shell, so the button names it through `form`. During the
/// write ahead the Narration is on screen, so Send keeps its own label. A single Job shows
/// Stop beside Send; an Autoplay run shows it in the autoplay part.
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

/// `#autoplay-form` lives in the shell, outside this fragment, so the button names it
/// through `form`.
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

/// An unreadable Game renders idle: the engine refuses what it cannot take, and the
/// status display reports the read failure.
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
