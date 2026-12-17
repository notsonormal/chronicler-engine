//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::sync::Mutex;

use serde::Deserialize;

use crate::application::ports::llm_provider::LlmCallResult;
use crate::application::prompting::sanitize::json_object_in;
use crate::domain::model::agent::StoryMemoryHookInput;
use crate::domain::model::card_change::{
    CardChange, CardChangeField, CardChangeOrigin, CardTarget, MemoryWrite,
};
use crate::domain::model::memory_entry::MemoryEntry;
use crate::error::{EngineError, LlmFailure};

const MEMORY_ENTRIES_FORMAT: &str = "memory entries";
pub(crate) const SCENE_STARTS_FORMAT: &str =
    "scene starts that are Messages of the call, in story order";
pub(crate) const CARD_CHANGES_FORMAT: &str = "card changes";

#[derive(Deserialize)]
struct Answer {
    entries: Vec<AnswerEntry>,
}

/// The prompt asks for `to` as well, but the engine sets each range from the scene starts.
#[derive(Deserialize)]
struct AnswerEntry {
    from: u64,
    time: String,
    place: String,
    took_part: Vec<String>,
    others: Vec<String>,
    what_happened: String,
}

struct ParsedCardChange {
    card: String,
    field: String,
    with: Option<String>,
    replaces: String,
    text: String,
    message: u64,
}

pub struct MemoryEntriesAnswer<'a> {
    input: &'a StoryMemoryHookInput<'a>,
}

impl<'a> MemoryEntriesAnswer<'a> {
    pub fn new(input: &'a StoryMemoryHookInput<'a>) -> Self {
        Self { input }
    }

    /// A cut-off answer loses its newest scenes, so it is refused whole.
    /// `valid_entries` captures the valid scene entries of the latest attempt so try-2
    /// card-change refusals can keep the scenes while dropping invalid card changes.
    pub fn read(
        &self,
        answer: &LlmCallResult,
        valid_entries: &Mutex<Option<Vec<MemoryEntry>>>,
    ) -> Result<MemoryWrite, EngineError> {
        if let Ok(mut guard) = valid_entries.lock() {
            *guard = None;
        }
        let text = answer.text.trim();
        if text.is_empty() {
            return Err(LlmFailure::EmptyResponse {
                raw_response: answer.raw_response_json.clone(),
                finish_reason: None,
            }
            .into());
        }
        if answer.stopped_at_limit {
            return Err(LlmFailure::AnswerTooLong {
                raw_response: answer.raw_response_json.clone(),
            }
            .into());
        }
        let value = Self::json_value_in(text)
            .map_err(|reason| answer.refused(MEMORY_ENTRIES_FORMAT, reason))?;
        let scenes = Self::scenes_in(&value)
            .map_err(|reason| answer.refused(MEMORY_ENTRIES_FORMAT, reason))?;
        self.check_starts(&scenes)
            .map_err(|reason| answer.refused(SCENE_STARTS_FORMAT, reason))?;
        let entries = self.with_ranges(scenes);
        if let Ok(mut guard) = valid_entries.lock() {
            *guard = Some(entries.clone());
        }
        let card_changes = self
            .read_card_changes(&value, &entries)
            .map_err(|reason| answer.refused(CARD_CHANGES_FORMAT, reason))?;
        Ok(MemoryWrite {
            entries,
            card_changes,
        })
    }

    fn json_value_in(text: &str) -> Result<serde_json::Value, String> {
        let body = json_object_in(text).ok_or("the answer holds no JSON object")?;
        // A struct refuses a key written twice; a `Value` keeps the last value of it.
        serde_json::from_str::<serde_json::Value>(body).map_err(|e| e.to_string())
    }

    fn scenes_in(value: &serde_json::Value) -> Result<Vec<AnswerEntry>, String> {
        let parsed = serde_json::from_value::<Answer>(value.clone()).map_err(|e| e.to_string())?;
        if parsed.entries.is_empty() {
            return Err("the answer has no entry".to_string());
        }
        Ok(parsed.entries)
    }

    /// Message ids have gaps after a delete, so a later start must be an id of the
    /// call, not only a number inside its range.
    fn check_starts(&self, scenes: &[AnswerEntry]) -> Result<(), String> {
        let is_message = |id: u64| self.input.leaving().iter().any(|row| row.id == id);
        let mut previous = self.input.oldest();
        for start in scenes.iter().skip(1).map(|scene| scene.from) {
            if !is_message(start) {
                return Err(format!("scene start #{start} is no Message of the call"));
            }
            if start <= previous {
                return Err(format!(
                    "scene start #{start} does not come after #{previous}"
                ));
            }
            previous = start;
        }
        Ok(())
    }

    fn with_ranges(&self, scenes: Vec<AnswerEntry>) -> Vec<MemoryEntry> {
        let leaving = self.input.leaving();
        let starts: Vec<u64> = scenes.iter().map(|scene| scene.from).collect();
        scenes
            .into_iter()
            .enumerate()
            .map(|(index, scene)| {
                let from = if index == 0 {
                    self.input.oldest()
                } else {
                    scene.from
                };
                let to = starts.get(index + 1).map_or(self.input.newest(), |next| {
                    leaving
                        .iter()
                        .take_while(|row| row.id < *next)
                        .last()
                        .map_or(from, |row| row.id)
                });
                MemoryEntry {
                    from,
                    to,
                    time: scene.time,
                    place: scene.place,
                    took_part: scene.took_part,
                    others: scene.others,
                    what_happened: scene.what_happened,
                }
            })
            .collect()
    }

    fn read_card_changes(
        &self,
        value: &serde_json::Value,
        entries: &[MemoryEntry],
    ) -> Result<Vec<CardChange>, String> {
        let Some(raw_changes) = value.get("card_changes") else {
            return Ok(Vec::new());
        };
        let items = raw_changes
            .as_array()
            .ok_or("the answer has no list of card changes")?;
        let mut parsed = Vec::with_capacity(items.len());
        for (offset, item) in items.iter().enumerate() {
            parsed.push(Self::parse_change_item(offset + 1, item)?);
        }
        self.apply_and_validate_changes(parsed, entries)
    }

    fn parse_change_item(
        index: usize,
        item: &serde_json::Value,
    ) -> Result<ParsedCardChange, String> {
        let obj = item
            .as_object()
            .ok_or_else(|| format!("change {index} is not an object"))?;
        let card = Self::required_str(obj, index, "card")?;
        let field = Self::required_str(obj, index, "field")?;
        let replaces = Self::required_str(obj, index, "replaces")?;
        let text = Self::required_str(obj, index, "text")?;
        let message = obj
            .get("message")
            .and_then(serde_json::Value::as_u64)
            .ok_or_else(|| format!("change {index} names no Message number"))?;
        if !matches!(
            field.as_str(),
            "role" | "scenario" | "secrets" | "relationship"
        ) {
            return Err(format!(
                "change {index} names the field `{field}`, which cannot change"
            ));
        }
        let with = Self::parse_with_field(obj, index, &field)?;
        Ok(ParsedCardChange {
            card,
            field,
            with,
            replaces,
            text,
            message,
        })
    }

    fn required_str(
        obj: &serde_json::Map<String, serde_json::Value>,
        index: usize,
        key: &str,
    ) -> Result<String, String> {
        obj.get(key)
            .and_then(serde_json::Value::as_str)
            .map(str::to_string)
            .ok_or_else(|| format!("change {index} has no text `{key}`"))
    }

    fn parse_with_field(
        obj: &serde_json::Map<String, serde_json::Value>,
        index: usize,
        field: &str,
    ) -> Result<Option<String>, String> {
        if field != "relationship" {
            return Ok(None);
        }
        obj.get("with")
            .and_then(serde_json::Value::as_str)
            .map(|value| Some(value.to_string()))
            .ok_or_else(|| {
                format!("change {index} changes a relationship line and names no person")
            })
    }

    fn apply_and_validate_changes(
        &self,
        parsed: Vec<ParsedCardChange>,
        entries: &[MemoryEntry],
    ) -> Result<Vec<CardChange>, String> {
        let mut working_chars = self.input.characters.to_vec();
        let mut working_persona = self.input.persona.clone();
        let persona_label = self.input.cast.persona_label();
        let mut applied = Vec::new();

        for (offset, item) in parsed.into_iter().enumerate() {
            let index = offset + 1;
            let Some(candidate) = self.build_candidate(index, &item, entries)? else {
                continue;
            };
            let placed = candidate
                .apply_or_place_in_cards(&mut working_chars, &mut working_persona, persona_label)
                .map_err(|reason| format!("change {index}: {reason}"))?;
            applied.push(placed);
        }

        Ok(applied)
    }

    fn build_candidate(
        &self,
        index: usize,
        item: &ParsedCardChange,
        entries: &[MemoryEntry],
    ) -> Result<Option<CardChange>, String> {
        let target = self
            .resolve_target(&item.card)
            .ok_or_else(|| format!("change {index} names `{}`, who has no card", item.card))?;
        let has_message = self
            .input
            .leaving()
            .iter()
            .any(|row| row.id == item.message);
        if !has_message {
            return Err(format!(
                "change {index} names #{}, outside #{} to #{}",
                item.message,
                self.input.oldest(),
                self.input.newest()
            ));
        }
        let Some(scene) = entries
            .iter()
            .find(|entry| entry.from <= item.message && item.message <= entry.to)
        else {
            tracing::debug!(
                "Dropping card change {index} for {}: no scene entry holds #{}",
                item.card,
                item.message
            );
            return Ok(None);
        };
        if !scene.took_part.iter().any(|name| name == &item.card) {
            tracing::debug!(
                "Dropping card change {index}: {} did not take part in scene #{} to #{}",
                item.card,
                scene.from,
                scene.to
            );
            return Ok(None);
        }
        let with_target = item.with.as_deref().map(|name| {
            self.resolve_target(name)
                .unwrap_or_else(|| CardTarget::Character(name.to_string()))
        });
        let field = CardChangeField::from_parts(&item.field, with_target)?;
        Ok(Some(CardChange {
            target,
            field,
            replaces: item.replaces.clone(),
            text: item.text.clone(),
            origin: CardChangeOrigin::Writer,
            source_message: Some(item.message),
        }))
    }

    fn resolve_target(&self, name: &str) -> Option<CardTarget> {
        if name == self.input.cast.persona_label() {
            return Some(CardTarget::Persona);
        }
        self.input
            .characters
            .iter()
            .find(|character| character.sheet.name == name)
            .map(|character| CardTarget::Character(character.id.clone()))
    }
}
