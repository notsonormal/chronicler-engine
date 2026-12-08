//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use askama::Template;

/// The header of the screen: the title of the page and the line that names the active
/// Game.
#[derive(Template)]
#[template(
    source = r##"<span class="game-title">Chronicler Engine</span><span class="game-name">{{ line }}</span>"##,
    ext = "html"
)]
pub struct HeaderTemplate {
    pub line: String,
}
