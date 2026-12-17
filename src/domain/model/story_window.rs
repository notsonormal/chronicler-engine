//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::tail::LastMessageControls;

/// The entries are oldest first, and the last one is the last Message of the story.
#[derive(Debug, Clone, PartialEq)]
pub struct StoryWindow {
    pub entries: Vec<StoryWindowEntry>,
    /// What the last entry's controls offer. It is absent when the window has no entry.
    pub last_controls: Option<LastMessageControls>,
    /// The World description that the window shows above the opening Narration,
    /// with its template variables filled. It is absent when the opening has left
    /// the window, and when the description is empty.
    pub world_description: Option<String>,
    /// The Room name of the last Message's active Swipe, shown on its Room button even
    /// when the entry has no Room heading of its own.
    pub current_room_name: Option<String>,
}

#[derive(Debug, Clone, PartialEq)]
pub struct StoryWindowEntry {
    pub row: StoryRow,
    pub room_header: Option<String>,
}

impl StoryWindow {
    /// Expects `room_names` oldest first; a `None` entry resets the run so the next named entry shows its header.
    pub fn room_headers(room_names: &[Option<String>]) -> Vec<Option<String>> {
        let mut before: Option<&String> = None;
        room_names
            .iter()
            .map(|name| {
                let shown = match name {
                    Some(name) if before != Some(name) => Some(name.clone()),
                    _ => None,
                };
                before = name.as_ref();
                shown
            })
            .collect()
    }
}
