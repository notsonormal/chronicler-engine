//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

mod parts;
mod screen;

pub use self::parts::screen_part_names;
pub use self::screen::{parse_llm_game_query, screen_handler};
