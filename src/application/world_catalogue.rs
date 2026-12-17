//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::domain::model::map::MapDef;
use crate::domain::model::trigger::{ComparisonOperator, Trigger, TriggerNarration, TriggerRequirement};
use crate::domain::model::world::{WorldCard, WorldDetails};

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

#[derive(Clone)]
pub struct WorldCatalogue {
    storage: Arc<Storage>,
}

impl WorldCatalogue {
    pub fn new(storage: Arc<Storage>) -> Self {
        Self { storage }
    }

    pub fn list_worlds(&self) -> Result<Vec<WorldCard>, ApplicationError> {
        self.storage.list_worlds().map_err(Into::into)
    }

    pub fn list_world_details(&self) -> Result<Vec<WorldDetails>, ApplicationError> {
        let worlds = self.storage.list_worlds()?;
        let mut details = Vec::with_capacity(worlds.len());
        for card in worlds {
            let Some((world_id, world, map)) = self.get_world(&card.key)? else {
                continue;
            };
            let characters = self.storage.list_characters(world_id)?;
            details.push(WorldDetails {
                world,
                map,
                characters,
            });
        }
        Ok(details)
    }

    pub fn get_world(
        &self,
        key: &str,
    ) -> Result<Option<(i64, WorldCard, MapDef)>, ApplicationError> {
        self.storage
            .get_world(key)
            .map(|opt| opt.map(|w| (w.world_id, w.world_card, w.map)))
            .map_err(Into::into)
    }

    pub fn create_world(
        &self,
        world_card: WorldCard,
        map: MapDef,
    ) -> Result<i64, ApplicationError> {
        self.storage
            .create_world(&world_card, &map)
            .map_err(Into::into)
    }

    pub fn update_world(
        &self,
        id: i64,
        world_card: WorldCard,
        map: MapDef,
    ) -> Result<(), ApplicationError> {
        self.storage
            .update_world(id, &world_card, &map)
            .map_err(Into::into)
    }

    pub fn delete_world(&self, key: &str) -> Result<(), ApplicationError> {
        self.storage.delete_world(key).map_err(Into::into)
    }

    pub fn get_world_details(&self, key: &str) -> Result<Option<WorldDetails>, ApplicationError> {
        let Some((world_id, world, map)) = self.get_world(key)? else {
            return Ok(None);
        };
        let characters = self.storage.list_characters(world_id)?;
        Ok(Some(WorldDetails {
            world,
            map,
            characters,
        }))
    }

    pub fn create_trigger(
        &self,
        world_key: &str,
        trigger: Trigger,
    ) -> Result<(), ApplicationError> {
        Trigger::validate_key(&trigger.key).map_err(ApplicationError::invalid)?;
        trigger
            .validate_fields()
            .map_err(ApplicationError::invalid)?;
        let Some((world_id, mut world_card, map)) = self.get_world(world_key)? else {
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
        self.update_world(world_id, world_card, map)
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
        let Some((world_id, mut world_card, map)) = self.get_world(world_key)? else {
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
        self.update_world(world_id, world_card, map)
    }

    pub fn update_trigger(
        &self,
        world_key: &str,
        trigger_key: &str,
        edit: TriggerEdit,
    ) -> Result<(), ApplicationError> {
        self.mutate_trigger(world_key, trigger_key, |triggers, index| {
            // The editor form holds no Region or load list. The Trigger keeps its own, and a
            // Room the form names replaces the Region, because a Trigger matches by one or the other.
            let stored = &triggers[index];
            let region_id = if edit.room_id.is_some() {
                None
            } else {
                stored.region_id.clone()
            };
            let updated = Trigger {
                key: trigger_key.to_string(),
                character_id: Some(edit.character_id),
                requirement: Some(TriggerRequirement {
                    operator: edit.operator,
                    threshold: edit.threshold,
                }),
                narration: Some(TriggerNarration {
                    name: edit.name,
                    narration_prompt: edit.narration_prompt,
                }),
                repeat: edit.repeat,
                room_id: edit.room_id,
                region_id,
                loads: stored.loads.clone(),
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
