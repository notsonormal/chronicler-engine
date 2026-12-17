//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::errors::ApplicationError;
use crate::domain::model::map::MapDef;
use crate::domain::model::world::{WorldCard, WorldDetails};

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
}
