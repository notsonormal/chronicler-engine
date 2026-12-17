//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::HashMap;

use serde::{Deserialize, Serialize};

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum ComparisonOperator {
    Eq,
    Lt,
    Gte,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct TriggerRequirement {
    pub operator: ComparisonOperator,
    pub threshold: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct TriggerNarration {
    pub name: String,
    pub narration_prompt: String,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize, PartialEq, Eq)]
pub struct TriggerLoads {
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub characters: Vec<String>,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub lore: Vec<String>,
}

impl TriggerLoads {
    pub fn is_empty(&self) -> bool {
        self.characters.is_empty() && self.lore.is_empty()
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct Trigger {
    pub key: String,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub character_id: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub requirement: Option<TriggerRequirement>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub narration: Option<TriggerNarration>,
    pub repeat: bool,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub room_id: Option<String>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub region_id: Option<String>,
    #[serde(default, skip_serializing_if = "TriggerLoads::is_empty")]
    pub loads: TriggerLoads,
}

impl Trigger {
    pub const MAX_KEY_CHARS: usize = 64;

    pub fn is_valid_key(key: &str) -> bool {
        let mut chars = key.chars();
        let Some(first) = chars.next() else {
            return false;
        };
        if !first.is_ascii_lowercase() {
            return false;
        }
        key.len() <= Self::MAX_KEY_CHARS
            && chars.all(|ch| ch.is_ascii_lowercase() || ch.is_ascii_digit() || ch == '_')
    }

    pub fn validate_key(key: &str) -> Result<(), String> {
        if key.is_empty() {
            return Err("Trigger key cannot be empty.".to_string());
        }
        if key.len() > Self::MAX_KEY_CHARS {
            return Err(format!(
                "Trigger key must be at most {} characters.",
                Self::MAX_KEY_CHARS
            ));
        }
        if !Self::is_valid_key(key) {
            return Err(
                "Trigger key must start with a lowercase letter (a-z) and contain only lowercase letters, digits, and '_'.".to_string(),
            );
        }
        Ok(())
    }

    /// The name of the narration, or the key of a Trigger that narrates nothing.
    pub fn display_name(&self) -> &str {
        self.narration
            .as_ref()
            .map_or(self.key.as_str(), |narration| narration.name.as_str())
    }

    pub fn validate_fields(&self) -> Result<(), String> {
        if let Some(narration) = &self.narration {
            if narration.name.trim().is_empty() {
                return Err("Trigger name cannot be empty.".to_string());
            }
            if narration.narration_prompt.trim().is_empty() {
                return Err("Trigger direction cannot be empty.".to_string());
            }
        }
        if self
            .character_id
            .as_ref()
            .is_some_and(|id| id.trim().is_empty())
        {
            return Err("Trigger Character cannot be empty.".to_string());
        }
        if let Some(requirement) = &self.requirement
            && requirement.operator == ComparisonOperator::Lt
            && requirement.threshold == 0
        {
            return Err("Trigger condition 'fewer than 0 times' can never be true.".to_string());
        }
        Ok(())
    }
}

#[derive(Debug, Clone, Default, Serialize, Deserialize, PartialEq)]
pub struct Encounter {
    /// The visits of the Character. A visit starts when the Character joins the Characters
    /// present, and the Characters present at the Scenario start make the first visit.
    pub times_met: u32,
    pub currently_meeting: bool,
}

#[derive(Debug, Clone, Default, Serialize, Deserialize, PartialEq)]
pub struct Encounters {
    pub characters: HashMap<String, Encounter>,
}

impl Encounters {
    pub fn increment_times_met(&mut self, character_id: &str) {
        let entry = self.characters.entry(character_id.to_string()).or_default();
        entry.times_met += 1;
    }

    pub fn set_currently_meeting(&mut self, character_id: &str, meeting: bool) {
        let entry = self.characters.entry(character_id.to_string()).or_default();
        entry.currently_meeting = meeting;
    }

    pub fn get_times_met(&self, character_id: &str) -> u32 {
        self.characters
            .get(character_id)
            .map(|s| s.times_met)
            .unwrap_or(0)
    }

    #[cfg(feature = "testing")]
    pub fn is_currently_meeting(&self, character_id: &str) -> bool {
        self.characters
            .get(character_id)
            .map(|s| s.currently_meeting)
            .unwrap_or(false)
    }

    pub fn check_condition(&self, character_id: &str, condition: &TriggerRequirement) -> bool {
        let times_met = self.get_times_met(character_id);
        match condition.operator {
            ComparisonOperator::Eq => times_met == condition.threshold,
            ComparisonOperator::Lt => times_met < condition.threshold,
            ComparisonOperator::Gte => times_met >= condition.threshold,
        }
    }
}
