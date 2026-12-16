//! [DOC: docs/diataxis/reference/storage.md]

use crate::error::EngineError;
use crate::domain::model::generation_parameters::GenerationParameters;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::settings::{NarratorMode, ResponseLength};

pub struct DbPromptPreset {
    pub id: String,
    pub name: String,
    pub preset_type: String,
    pub role: Option<String>,
    pub instructions: Option<String>,
    pub writing_style: Option<String>,
    pub output_format: Option<String>,
    pub is_default: i64,
    pub created_at: String,
    pub updated_at: String,
    pub allowed_modes: String, // JSON: Vec<NarratorMode>
    pub parameters: String,    // JSON: GenerationParameters
    pub option_count: Option<i64>,
    pub response_length: Option<String>,
}

impl DbPromptPreset {
    pub fn from_row(row: &rusqlite::Row<'_>) -> rusqlite::Result<Self> {
        Ok(DbPromptPreset {
            id: row.get(0)?,
            name: row.get(1)?,
            preset_type: row.get(2)?,
            role: row.get(3)?,
            instructions: row.get(4)?,
            writing_style: row.get(5)?,
            output_format: row.get(6)?,
            is_default: row.get(7)?,
            created_at: row.get(8)?,
            updated_at: row.get(9)?,
            allowed_modes: row.get(10)?,
            parameters: row.get(11)?,
            option_count: row.get(12)?,
            response_length: row.get(13)?,
        })
    }

    pub(crate) fn into_preset(self) -> Result<PromptPreset, EngineError> {
        let preset_type =
            PresetType::try_from(self.preset_type.as_str()).map_err(EngineError::Parse)?;
        let allowed_modes: Vec<NarratorMode> = serde_json::from_str(&self.allowed_modes)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize allowed_modes: {e}")))?;
        let parameters: GenerationParameters = serde_json::from_str(&self.parameters)
            .map_err(|e| EngineError::Parse(format!("Failed to deserialize parameters: {e}")))?;
        let option_count = self
            .option_count
            .map(|count| {
                u32::try_from(count).map_err(|_| {
                    EngineError::Parse(format!("Invalid option_count in the database: {count}"))
                })
            })
            .transpose()?;
        let response_length = self
            .response_length
            .as_deref()
            .map(ResponseLength::parse_or_default);
        Ok(PromptPreset {
            id: self.id,
            name: self.name,
            role: self.role,
            instructions: self.instructions,
            writing_style: self.writing_style,
            output_format: self.output_format,
            allowed_modes,
            is_default: self.is_default != 0,
            preset_type,
            parameters,
            option_count,
            response_length,
        })
    }
}
