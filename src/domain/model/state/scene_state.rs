//! [DOC: docs/diataxis/reference/game_flow.md]

use serde::{Deserialize, Serialize};

#[derive(Debug, Default, Clone, PartialEq, Serialize, Deserialize)]
pub struct SceneState {
    #[serde(default)]
    pub characters_present: Vec<String>,
}
