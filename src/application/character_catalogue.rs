//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::Arc;

use crate::adapters::driven::storage::worlds::WorldWithMap;
use crate::adapters::driven::storage::{DeletedSeedKey, Storage};
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::domain::model::character::CharacterCard;
use crate::domain::model::utils::card_validation::{
    ensure_unique_card_name, validate_and_clean_relationships, validate_card_key,
    validate_card_name,
};

#[derive(Debug, Clone)]
pub struct CharacterFormContext {
    pub world_key: String,
    pub world_name: String,
    pub other_characters: Vec<(String, String)>,
    pub triggers: Vec<String>,
    pub character: Option<CharacterCard>,
}

#[derive(Debug, Clone)]
pub struct CharacterDeleteImpact {
    pub world_key: String,
    pub world_name: String,
    pub character_key: String,
    pub character_name: String,
    pub game_count: usize,
    pub trigger_names: Vec<String>,
    pub relationship_owners: Vec<String>,
}

#[derive(Clone)]
pub struct CharacterCatalogue {
    storage: Arc<Storage>,
}

impl CharacterCatalogue {
    pub fn new(storage: Arc<Storage>) -> Self {
        Self { storage }
    }

    pub fn new_character_context(
        &self,
        world_key: &str,
    ) -> Result<CharacterFormContext, ApplicationError> {
        let world = self.require_world(world_key)?;
        let characters = self.storage.list_characters(world.world_id)?;
        let other_characters = Self::sorted_other_characters(&characters, None);
        Ok(CharacterFormContext {
            world_key: world.world_card.key,
            world_name: world.world_card.name,
            other_characters,
            triggers: Vec::new(),
            character: None,
        })
    }

    pub fn edit_character_context(
        &self,
        world_key: &str,
        key: &str,
    ) -> Result<CharacterFormContext, ApplicationError> {
        let world = self.require_world(world_key)?;
        let characters = self.storage.list_characters(world.world_id)?;
        let Some(character) = characters.iter().find(|c| c.id == key).cloned() else {
            return Err(ApplicationError::not_found(MissingRecord::Character(Some(
                key.to_string(),
            ))));
        };
        let other_characters = Self::sorted_other_characters(&characters, Some(key));
        let triggers = Self::trigger_names_for(&world, key);
        Ok(CharacterFormContext {
            world_key: world.world_card.key,
            world_name: world.world_card.name,
            other_characters,
            triggers,
            character: Some(character),
        })
    }

    pub fn create_character(
        &self,
        world_key: &str,
        card: CharacterCard,
    ) -> Result<CharacterCard, ApplicationError> {
        let world = self.require_world(world_key)?;
        let id = validate_card_key(&card.id).map_err(ApplicationError::invalid)?;
        if self.storage.is_seed_deleted(DeletedSeedKey::Character {
            world_key,
            character_key: &id,
        })? {
            return Err(ApplicationError::invalid(format!(
                "Character key '{id}' was deleted and cannot be reused"
            )));
        }

        let card = self.prepare_card(world.world_id, id, None, card)?;
        self.storage.create_character(world.world_id, &card)?;
        Ok(card)
    }

    pub fn update_character(
        &self,
        world_key: &str,
        key: &str,
        card: CharacterCard,
    ) -> Result<CharacterCard, ApplicationError> {
        let world = self.require_world(world_key)?;
        let card = self.prepare_card(world.world_id, key.to_string(), Some(key), card)?;
        let updated = self.storage.update_character(world.world_id, &card)?;
        if !updated {
            return Err(ApplicationError::not_found(MissingRecord::Character(Some(
                key.to_string(),
            ))));
        }
        Ok(card)
    }

    pub fn delete_impact(
        &self,
        world_key: &str,
        key: &str,
    ) -> Result<CharacterDeleteImpact, ApplicationError> {
        let world = self.require_world(world_key)?;
        let characters = self.storage.list_characters(world.world_id)?;
        let Some(card) = characters.iter().find(|c| c.id == key) else {
            return Err(ApplicationError::not_found(MissingRecord::Character(Some(
                key.to_string(),
            ))));
        };

        let game_count = self.storage.count_world_games(world_key)?;
        let trigger_names = Self::trigger_names_for(&world, key);
        let mut relationship_owners: Vec<String> = characters
            .iter()
            .filter(|c| c.id != key && c.relationships.iter().any(|r| r.with == key))
            .map(|c| c.sheet.name.clone())
            .collect();
        relationship_owners
            .sort_by(|left, right| (left.to_lowercase(), left).cmp(&(right.to_lowercase(), right)));

        Ok(CharacterDeleteImpact {
            world_key: world.world_card.key,
            world_name: world.world_card.name,
            character_key: card.id.clone(),
            character_name: card.sheet.name.clone(),
            game_count,
            trigger_names,
            relationship_owners,
        })
    }

    pub fn delete_character(&self, world_key: &str, key: &str) -> Result<(), ApplicationError> {
        let world = self.require_world(world_key)?;
        let deleted = self
            .storage
            .delete_character(world.world_id, world_key, key)?;
        if !deleted {
            return Err(ApplicationError::not_found(MissingRecord::Character(Some(
                key.to_string(),
            ))));
        }
        Ok(())
    }

    fn prepare_card(
        &self,
        world_id: i64,
        key: String,
        except_id: Option<&str>,
        mut card: CharacterCard,
    ) -> Result<CharacterCard, ApplicationError> {
        let existing = self.storage.list_characters(world_id)?;
        if let Some(target_key) = except_id
            && !existing.iter().any(|c| c.id == target_key)
        {
            return Err(ApplicationError::not_found(MissingRecord::Character(Some(
                target_key.to_string(),
            ))));
        }

        let name = validate_card_name(&card.sheet.name).map_err(ApplicationError::invalid)?;
        let existing_pairs = existing
            .iter()
            .map(|c| (c.id.as_str(), c.sheet.name.as_str()));
        ensure_unique_card_name(
            existing_pairs,
            &name,
            except_id,
            "Character",
            "in this World",
        )
        .map_err(ApplicationError::already_exists)?;
        if except_id.is_none() && existing.iter().any(|c| c.id == key) {
            return Err(ApplicationError::already_exists(format!(
                "A Character with key '{key}' already exists"
            )));
        }

        let raw_relationships = std::mem::take(&mut card.relationships);
        let relationships = validate_and_clean_relationships(&key, raw_relationships)
            .map_err(ApplicationError::invalid)?;
        card.id = key;
        card.sheet.name = name;
        card.sheet.profile_image = card.sheet.profile_image.filter(|s| !s.is_empty());
        card.sheet.headshot_image = card.sheet.headshot_image.filter(|s| !s.is_empty());
        card.relationships = relationships;
        Ok(card)
    }

    fn require_world(&self, world_key: &str) -> Result<WorldWithMap, ApplicationError> {
        self.storage.get_world(world_key)?.ok_or_else(|| {
            ApplicationError::not_found(MissingRecord::World(Some(world_key.to_string())))
        })
    }

    fn sorted_other_characters(
        characters: &[CharacterCard],
        except_key: Option<&str>,
    ) -> Vec<(String, String)> {
        let mut others: Vec<(String, String)> = characters
            .iter()
            .filter(|c| except_key != Some(c.id.as_str()))
            .map(|c| (c.id.clone(), c.sheet.name.clone()))
            .collect();
        others.sort_by(|left, right| {
            (left.1.to_lowercase(), &left.0).cmp(&(right.1.to_lowercase(), &right.0))
        });
        others
    }

    fn trigger_names_for(world: &WorldWithMap, character_key: &str) -> Vec<String> {
        world
            .world_card
            .triggers
            .iter()
            .filter(|t| t.character_id == character_key)
            .map(|t| t.narration.name.clone())
            .collect()
    }
}
