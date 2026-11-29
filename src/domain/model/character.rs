//! [DOC: docs/diataxis/reference/storage.md]
//! Character sheet data and Character card definitions

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Relationship {
    pub with: String,
    #[serde(rename = "static")]
    pub static_text: String,
    #[serde(default)]
    pub dynamic: String,
}

impl Relationship {
    pub fn display_text(&self) -> &str {
        if self.dynamic.is_empty() {
            &self.static_text
        } else {
            &self.dynamic
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Default)]
pub struct CharacterSheet {
    pub name: String,
    pub description: String,
    pub personality: String,
    pub scenario: String,
    #[serde(default)]
    pub example_dialogue: String,
    #[serde(default)]
    pub summary: Option<String>,
    #[serde(default)]
    pub profile_image: Option<String>,
    #[serde(default)]
    pub headshot_image: Option<String>,
}

impl CharacterSheet {
    pub fn preferred_image(&self) -> Option<&str> {
        self.headshot_image
            .as_deref()
            .or(self.profile_image.as_deref())
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Default)]
pub struct PersonaCard {
    #[serde(default)]
    pub key: String,
    #[serde(flatten)]
    pub sheet: CharacterSheet,
    #[serde(default)]
    pub inventory: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct CharacterCard {
    pub id: String,
    #[serde(flatten)]
    pub sheet: CharacterSheet,
    #[serde(default)]
    pub inventory: Vec<String>,
    #[serde(default)]
    pub triggers: Vec<crate::domain::model::trigger::Trigger>,
    #[serde(default)]
    pub relationships: Vec<Relationship>,
}

impl CharacterCard {
    /// Every prompt renders its card lists through this, and the game rules check
    /// Triggers in this order. So the order a scene holds its cards in cannot
    /// change the prompt text or the Trigger that fires.
    pub fn in_id_order<'a>(
        cards: impl IntoIterator<Item = &'a CharacterCard>,
    ) -> Vec<&'a CharacterCard> {
        let mut ordered: Vec<&CharacterCard> = cards.into_iter().collect();
        ordered.sort_by(|left, right| left.id.cmp(&right.id));
        ordered
    }
}
