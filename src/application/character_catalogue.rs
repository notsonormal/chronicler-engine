//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::adapters::driven::storage::DeletedSeedKey;
use crate::adapters::driven::storage::worlds::WorldWithMap;
use crate::application::utils::card_copy::{
    CopyContext, CopyKeyRule, CopyPlace, CopyTarget, choose_copy_key,
};
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::portrait_upload::PortraitUploads;
use crate::domain::model::character::CharacterCard;
use crate::domain::model::utils::card_validation::{
    prepare_card_sheet, validate_and_clean_relationships, validate_card_key,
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
        let character = self.require_character(&world, key)?;
        let characters = self.storage.list_characters(world.world_id)?;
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

    pub fn character_copy_context(
        &self,
        source_world_key: &str,
        source_key: &str,
    ) -> Result<CopyContext, ApplicationError> {
        let world = self.require_world(source_world_key)?;
        let source = self.require_character(&world, source_key)?;
        let targets = self
            .storage
            .list_worlds()?
            .into_iter()
            .filter(|target| target.key != source_world_key)
            .map(|target| CopyTarget {
                world_key: Some(target.key),
                label: target.name,
            })
            .collect();
        Ok(CopyContext {
            source_place: CopyPlace::World {
                key: world.world_card.key,
                name: world.world_card.name,
            },
            source_key: source.id,
            source_name: source.sheet.name,
            targets,
        })
    }

    pub fn create_character(
        &self,
        world_key: &str,
        card: CharacterCard,
        uploads: PortraitUploads,
    ) -> Result<CharacterCard, ApplicationError> {
        self.create_character_in(world_key, card, Self::scope_phrase(), uploads)
    }

    pub fn copy_character(
        &self,
        source_world_key: &str,
        source_key: &str,
        target_world_key: &str,
    ) -> Result<CharacterCard, ApplicationError> {
        let source_world = self.require_world(source_world_key)?;
        let source = self.require_character(&source_world, source_key)?;
        let target_world = self.require_world(target_world_key)?;
        if source_world_key == target_world_key {
            return Err(ApplicationError::invalid(
                "A Character cannot be copied into her own World",
            ));
        }
        let source_key = source.id.as_str();
        let key = choose_copy_key(source_key, CopyKeyRule::KeepBaseIfFree, |candidate| {
            if candidate != source_key
                && source.relationships.iter().any(|rel| rel.with == candidate)
            {
                return Ok(true);
            }
            self.key_is_taken(&target_world, candidate)
        })?;
        let mut card = source;
        card.id = key;
        let scope_phrase = format!("in the World \"{}\"", target_world.world_card.name);
        self.create_character_in(
            target_world_key,
            card,
            &scope_phrase,
            PortraitUploads::default(),
        )
    }

    fn create_character_in(
        &self,
        world_key: &str,
        card: CharacterCard,
        scope_phrase: &str,
        uploads: PortraitUploads,
    ) -> Result<CharacterCard, ApplicationError> {
        let world = self.require_world(world_key)?;
        let id = validate_card_key(&card.id).map_err(ApplicationError::invalid)?;
        if self.key_is_taken(&world, &id)? {
            if self.storage.is_seed_deleted(DeletedSeedKey::Character {
                world_key,
                character_key: &id,
            })? {
                return Err(ApplicationError::invalid(format!(
                    "Character key '{id}' was deleted and cannot be reused"
                )));
            }
            return Err(ApplicationError::already_exists(format!(
                "A Character with key '{id}' already exists"
            )));
        }

        let mut card = self.prepare_card(world.world_id, id, None, card, scope_phrase)?;
        let images = uploads.attach_to(&mut card.sheet)?;
        self.storage
            .create_character(world.world_id, &card, &images)?;
        Ok(card)
    }

    pub fn update_character(
        &self,
        world_key: &str,
        key: &str,
        card: CharacterCard,
        uploads: PortraitUploads,
    ) -> Result<CharacterCard, ApplicationError> {
        let world = self.require_world(world_key)?;
        let mut card = self.prepare_card(
            world.world_id,
            key.to_string(),
            Some(key),
            card,
            Self::scope_phrase(),
        )?;
        let images = uploads.attach_to(&mut card.sheet)?;
        let updated = self
            .storage
            .update_character(world.world_id, &card, &images)?;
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
        let character = self.require_character(&world, key)?;
        let characters = self.storage.list_characters(world.world_id)?;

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
            character_key: character.id.clone(),
            character_name: character.sheet.name.clone(),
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
        scope_phrase: &str,
    ) -> Result<CharacterCard, ApplicationError> {
        let existing = self.storage.list_characters(world_id)?;
        if let Some(target_key) = except_id
            && !existing.iter().any(|c| c.id == target_key)
        {
            return Err(ApplicationError::not_found(MissingRecord::Character(Some(
                target_key.to_string(),
            ))));
        }

        let same_place = existing
            .iter()
            .map(|c| (c.id.as_str(), c.sheet.name.as_str()));
        let sheet = prepare_card_sheet(
            &key,
            except_id,
            card.sheet,
            same_place,
            false,
            "Character",
            scope_phrase,
        )?;

        let raw_relationships = std::mem::take(&mut card.relationships);
        let relationships = validate_and_clean_relationships(&key, raw_relationships)
            .map_err(ApplicationError::invalid)?;
        card.id = key;
        card.sheet = sheet;
        card.relationships = relationships;
        Ok(card)
    }

    fn key_is_taken(&self, world: &WorldWithMap, key: &str) -> Result<bool, ApplicationError> {
        if self
            .storage
            .list_characters(world.world_id)?
            .iter()
            .any(|c| c.id == key)
        {
            return Ok(true);
        }
        Ok(self.storage.is_seed_deleted(DeletedSeedKey::Character {
            world_key: &world.world_card.key,
            character_key: key,
        })?)
    }

    fn require_character(
        &self,
        world: &WorldWithMap,
        key: &str,
    ) -> Result<CharacterCard, ApplicationError> {
        self.storage
            .list_characters(world.world_id)?
            .into_iter()
            .find(|c| c.id == key)
            .ok_or_else(|| {
                ApplicationError::not_found(MissingRecord::Character(Some(key.to_string())))
            })
    }

    fn require_world(&self, world_key: &str) -> Result<WorldWithMap, ApplicationError> {
        ApplicationError::missing_world(world_key, self.storage.get_world(world_key)?)
    }

    fn scope_phrase() -> &'static str {
        "in this World"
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
            .filter(|t| t.character_id.as_deref() == Some(character_key))
            .filter_map(|t| t.narration.as_ref().map(|narration| narration.name.clone()))
            .collect()
    }
}
