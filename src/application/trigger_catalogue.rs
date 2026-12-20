//! [DOC: docs/diataxis/reference/storage.md]

use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::world_catalogue::WorldCatalogue;
use crate::domain::model::trigger::{ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement};
use crate::domain::model::utils::card_validation::validate_card_key;
use crate::domain::model::world::WorldDetails;

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum TriggerMoveDirection {
    Up,
    Down,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct TriggerEdit {
    pub character_id: String,
    pub operator: ComparisonOperator,
    pub threshold: u32,
    pub room_id: Option<String>,
    pub repeat: bool,
    pub name: String,
    pub narration_prompt: String,
}

#[derive(Debug, Clone)]
pub struct TriggerFormContext {
    pub details: WorldDetails,
    pub trigger: Option<Trigger>,
}

/// The Triggers of a World. They are stored inside the World, in the order that decides which fires first.
#[derive(Clone)]
pub struct TriggerCatalogue {
    worlds: WorldCatalogue,
}

impl TriggerCatalogue {
    pub fn new(worlds: WorldCatalogue) -> Self {
        Self { worlds }
    }

    pub fn new_trigger_context(
        &self,
        world_key: &str,
    ) -> Result<TriggerFormContext, ApplicationError> {
        Ok(TriggerFormContext {
            details: self.require_details(world_key)?,
            trigger: None,
        })
    }

    pub fn edit_trigger_context(
        &self,
        world_key: &str,
        trigger_key: &str,
    ) -> Result<TriggerFormContext, ApplicationError> {
        let details = self.require_details(world_key)?;
        let trigger = details
            .world
            .triggers
            .iter()
            .find(|t| t.key == trigger_key)
            .cloned()
            .ok_or_else(|| {
                ApplicationError::not_found(MissingRecord::Trigger(Some(trigger_key.to_string())))
            })?;
        Ok(TriggerFormContext {
            details,
            trigger: Some(trigger),
        })
    }

    pub fn stored_trigger_name(&self, world_key: &str, trigger_key: &str) -> Option<String> {
        let (_, card, _) = self.worlds.get_world(world_key).ok().flatten()?;
        card.triggers
            .into_iter()
            .find(|t| t.key == trigger_key)?
            .narration
            .map(|narration| narration.name)
    }

    fn require_details(&self, world_key: &str) -> Result<WorldDetails, ApplicationError> {
        self.worlds.get_world_details(world_key)?.ok_or_else(|| {
            ApplicationError::not_found(MissingRecord::World(Some(world_key.to_string())))
        })
    }

    pub fn create_trigger(
        &self,
        world_key: &str,
        trigger: Trigger,
    ) -> Result<(), ApplicationError> {
        validate_card_key(&trigger.key, "Trigger").map_err(ApplicationError::invalid)?;
        trigger
            .validate_fields()
            .map_err(ApplicationError::invalid)?;
        let Some((world_id, mut world_card, map)) = self.worlds.get_world(world_key)? else {
            return Err(ApplicationError::not_found(MissingRecord::World(Some(
                world_key.to_string(),
            ))));
        };
        if world_card.triggers.iter().any(|t| t.key == trigger.key) {
            return Err(ApplicationError::already_exists(format!(
                "A Trigger with key '{}' already exists in {}.",
                trigger.key, world_card.name
            )));
        }
        world_card.triggers.push(trigger);
        self.worlds.update_world(world_id, world_card, map)
    }

    fn mutate_trigger<F>(
        &self,
        world_key: &str,
        trigger_key: &str,
        mutate: F,
    ) -> Result<(), ApplicationError>
    where
        F: FnOnce(&mut Vec<Trigger>, usize) -> Result<(), ApplicationError>,
    {
        let Some((world_id, mut world_card, map)) = self.worlds.get_world(world_key)? else {
            return Err(ApplicationError::not_found(MissingRecord::World(Some(
                world_key.to_string(),
            ))));
        };
        let Some(index) = world_card
            .triggers
            .iter()
            .position(|t| t.key == trigger_key)
        else {
            return Err(ApplicationError::not_found(MissingRecord::Trigger(Some(
                trigger_key.to_string(),
            ))));
        };
        mutate(&mut world_card.triggers, index)?;
        self.worlds.update_world(world_id, world_card, map)
    }

    pub fn update_trigger(
        &self,
        world_key: &str,
        trigger_key: &str,
        edit: TriggerEdit,
    ) -> Result<(), ApplicationError> {
        self.mutate_trigger(world_key, trigger_key, |triggers, index| {
            // The editor form holds no Region, load list, Objective condition or nudge. The Trigger keeps its own,
            // and a Room the form names replaces the Region, because a Trigger matches by one or the other.
            let stored = &triggers[index];
            let region_id = if edit.room_id.is_some() {
                None
            } else {
                stored.region_id.clone()
            };
            let narration = if stored.nudge.is_some() {
                None
            } else {
                Some(TriggerNarration {
                    name: edit.name,
                    narration_prompt: edit.narration_prompt,
                })
            };
            let updated = Trigger {
                key: trigger_key.to_string(),
                character_id: Some(edit.character_id),
                requirement: Some(TriggerRequirement {
                    operator: edit.operator,
                    threshold: edit.threshold,
                }),
                narration,
                repeat: edit.repeat,
                room_id: edit.room_id,
                region_id,
                loads: stored.loads.clone(),
                objective: stored.objective.clone(),
                after: stored.after,
                nudge: stored.nudge.clone(),
                every: stored.every,
            };
            updated
                .validate_fields()
                .map_err(ApplicationError::invalid)?;
            triggers[index] = updated;
            Ok(())
        })
    }

    pub fn delete_trigger(
        &self,
        world_key: &str,
        trigger_key: &str,
    ) -> Result<(), ApplicationError> {
        self.mutate_trigger(world_key, trigger_key, |triggers, index| {
            triggers.remove(index);
            Ok(())
        })
    }

    pub fn move_trigger(
        &self,
        world_key: &str,
        trigger_key: &str,
        direction: TriggerMoveDirection,
    ) -> Result<(), ApplicationError> {
        self.mutate_trigger(world_key, trigger_key, |triggers, index| {
            let target = match direction {
                TriggerMoveDirection::Up => index
                    .checked_sub(1)
                    .ok_or_else(|| ApplicationError::invalid("Trigger is already first."))?,
                TriggerMoveDirection::Down => {
                    if index + 1 >= triggers.len() {
                        return Err(ApplicationError::invalid("Trigger is already last."));
                    }
                    index + 1
                }
            };
            triggers.swap(index, target);
            Ok(())
        })
    }
}
