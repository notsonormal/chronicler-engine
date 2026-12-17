//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::Arc;

use crate::adapters::driven::storage::{DeletedSeedKey, Storage, worlds::WorldWithMap};
use crate::application::utils::card_copy::{
    CopyContext, CopyKeyRule, CopyPlace, CopyTarget, choose_copy_key,
};
use crate::application::errors::{ApplicationError, MissingRecord};
use crate::application::portrait_upload::PortraitUploads;
use crate::domain::model::{
    character::{Persona, PersonaCard},
    utils::card_validation::{prepare_card_sheet, validate_card_key},
};

#[derive(Debug, Clone)]
pub struct PersonaFormContext {
    pub world: Option<(String, String)>,
    pub persona: Option<PersonaCard>,
}

#[derive(Clone)]
pub struct PersonaCatalogue {
    storage: Arc<Storage>,
}

impl PersonaCatalogue {
    pub fn new(storage: Arc<Storage>) -> Self {
        Self { storage }
    }

    fn require_world(&self, world_key: &str) -> Result<WorldWithMap, ApplicationError> {
        ApplicationError::missing_world(world_key, self.storage.get_world(world_key)?)
    }

    pub fn list_personas(&self) -> Result<Vec<Persona>, ApplicationError> {
        self.storage.list_personas().map_err(Into::into)
    }

    pub fn get_persona(&self, key: &str) -> Result<Option<Persona>, ApplicationError> {
        self.storage.get_persona(key).map_err(Into::into)
    }

    pub fn new_world_persona_context(
        &self,
        world_key: &str,
    ) -> Result<PersonaFormContext, ApplicationError> {
        let world = self.require_world(world_key)?;
        Ok(PersonaFormContext {
            world: Some((world.world_card.key, world.world_card.name)),
            persona: None,
        })
    }

    pub fn new_free_persona_context(&self) -> PersonaFormContext {
        PersonaFormContext {
            world: None,
            persona: None,
        }
    }

    pub fn edit_world_persona_context(
        &self,
        world_key: &str,
        key: &str,
    ) -> Result<PersonaFormContext, ApplicationError> {
        let world = self.require_world(world_key)?;
        let persona = self.require_persona_in_place(Some(world_key), key)?;
        Ok(PersonaFormContext {
            world: Some((world.world_card.key, world.world_card.name)),
            persona: Some(persona.card),
        })
    }

    pub fn edit_free_persona_context(
        &self,
        key: &str,
    ) -> Result<PersonaFormContext, ApplicationError> {
        let persona = self.require_persona_in_place(None, key)?;
        Ok(PersonaFormContext {
            world: None,
            persona: Some(persona.card),
        })
    }

    pub fn persona_copy_context(
        &self,
        source_world_key: Option<&str>,
        source_key: &str,
    ) -> Result<CopyContext, ApplicationError> {
        let source_world = source_world_key
            .map(|world_key| self.require_world(world_key))
            .transpose()?;
        let source = self.require_persona_in_place(source_world_key, source_key)?;
        let mut targets: Vec<CopyTarget> = self
            .storage
            .list_worlds()?
            .into_iter()
            .filter(|world| source_world_key != Some(world.key.as_str()))
            .map(|world| CopyTarget {
                world_key: Some(world.key),
                label: world.name,
            })
            .collect();
        if source_world_key.is_some() {
            targets.push(CopyTarget {
                world_key: None,
                label: "Free Personas".to_string(),
            });
        }
        Ok(CopyContext {
            source_place: match source_world {
                Some(world) => CopyPlace::World {
                    key: world.world_card.key,
                    name: world.world_card.name,
                },
                None => CopyPlace::Free,
            },
            source_key: source.card.key,
            source_name: source.card.sheet.name,
            targets,
        })
    }

    pub fn create_persona(
        &self,
        world_key: Option<&str>,
        card: PersonaCard,
        uploads: PortraitUploads,
    ) -> Result<Persona, ApplicationError> {
        self.create_persona_in(world_key, card, None, uploads)
    }

    pub fn copy_persona(
        &self,
        source_world_key: Option<&str>,
        source_key: &str,
        target_world_key: Option<&str>,
    ) -> Result<Persona, ApplicationError> {
        if let Some(world_key) = source_world_key {
            self.require_world(world_key)?;
        }
        let source = self.require_persona_in_place(source_world_key, source_key)?;
        let target_world = target_world_key
            .map(|world_key| self.require_world(world_key))
            .transpose()?;
        if source_world_key == target_world_key {
            return Err(ApplicationError::invalid(
                "A Persona cannot be copied into her own place",
            ));
        }
        let key = choose_copy_key(&source.card.key, CopyKeyRule::AlwaysSuffix, |candidate| {
            self.key_is_taken(candidate)
        })?;
        let scope_phrase = match target_world.as_ref() {
            Some(world) => format!("in the World \"{}\"", world.world_card.name),
            None => Self::scope_phrase(target_world_key).to_string(),
        };
        let mut card = source.card;
        card.key = key;
        self.create_persona_in(
            target_world_key,
            card,
            Some(scope_phrase),
            PortraitUploads::default(),
        )
    }

    fn create_persona_in(
        &self,
        world_key: Option<&str>,
        card: PersonaCard,
        scope_phrase: Option<String>,
        uploads: PortraitUploads,
    ) -> Result<Persona, ApplicationError> {
        let world = world_key.map(|wk| self.require_world(wk)).transpose()?;
        let world_id = world.as_ref().map(|w| w.world_id);
        let key = validate_card_key(&card.key).map_err(ApplicationError::invalid)?;
        if self.key_is_taken(&key)? {
            if self
                .storage
                .is_seed_deleted(DeletedSeedKey::Persona(&key))?
            {
                return Err(ApplicationError::invalid(format!(
                    "Persona key '{key}' was deleted and cannot be reused"
                )));
            }
            return Err(ApplicationError::already_exists(format!(
                "A Persona with key '{key}' already exists"
            )));
        }
        let scope_phrase =
            scope_phrase.unwrap_or_else(|| Self::scope_phrase(world_key).to_string());
        let mut card = self.prepare_card(world_key, key, None, card, &scope_phrase)?;
        let images = uploads.attach_to(&mut card.sheet)?;
        self.storage.create_persona(world_id, &card, &images)?;
        Ok(Persona {
            card,
            world_key: world.map(|w| w.world_card.key),
        })
    }

    pub fn update_persona(
        &self,
        world_key: Option<&str>,
        key: &str,
        card: PersonaCard,
        uploads: PortraitUploads,
    ) -> Result<Persona, ApplicationError> {
        let world = world_key.map(|wk| self.require_world(wk)).transpose()?;
        let world_id = world.as_ref().map(|w| w.world_id);
        let mut card = self.prepare_card(
            world_key,
            key.to_string(),
            Some(key),
            card,
            Self::scope_phrase(world_key),
        )?;
        let images = uploads.attach_to(&mut card.sheet)?;
        let updated = self.storage.update_persona(world_id, &card, &images)?;
        if !updated {
            return Err(ApplicationError::not_found(MissingRecord::Persona(Some(
                key.to_string(),
            ))));
        }
        Ok(Persona {
            card,
            world_key: world.map(|w| w.world_card.key),
        })
    }

    pub fn delete_persona(
        &self,
        world_key: Option<&str>,
        key: &str,
    ) -> Result<(), ApplicationError> {
        let world = world_key.map(|wk| self.require_world(wk)).transpose()?;
        let world_id = world.as_ref().map(|w| w.world_id);
        let deleted = self.storage.delete_persona(world_id, key)?;
        if !deleted {
            return Err(ApplicationError::not_found(MissingRecord::Persona(Some(
                key.to_string(),
            ))));
        }
        Ok(())
    }

    fn require_persona_in_place(
        &self,
        world_key: Option<&str>,
        key: &str,
    ) -> Result<Persona, ApplicationError> {
        let Some(persona) = self.storage.get_persona(key)? else {
            return Err(ApplicationError::not_found(MissingRecord::Persona(Some(
                key.to_string(),
            ))));
        };
        if persona.world_key.as_deref() != world_key {
            return Err(ApplicationError::not_found(MissingRecord::Persona(Some(
                key.to_string(),
            ))));
        }
        Ok(persona)
    }

    fn key_is_taken(&self, key: &str) -> Result<bool, ApplicationError> {
        if self
            .storage
            .list_personas()?
            .iter()
            .any(|p| p.card.key == key)
        {
            return Ok(true);
        }
        Ok(self.storage.is_seed_deleted(DeletedSeedKey::Persona(key))?)
    }

    fn scope_phrase(world_key: Option<&str>) -> &'static str {
        if world_key.is_some() {
            "in this World"
        } else {
            "among Free Personas"
        }
    }

    fn prepare_card(
        &self,
        world_key: Option<&str>,
        key: String,
        except_key: Option<&str>,
        mut card: PersonaCard,
        scope_phrase: &str,
    ) -> Result<PersonaCard, ApplicationError> {
        let existing = self.storage.list_personas()?;
        if let Some(target_key) = except_key
            && !existing
                .iter()
                .any(|p| p.card.key == target_key && p.world_key.as_deref() == world_key)
        {
            return Err(ApplicationError::not_found(MissingRecord::Persona(Some(
                target_key.to_string(),
            ))));
        }

        let same_place = existing
            .iter()
            .filter(|p| p.world_key.as_deref() == world_key)
            .map(|p| (p.card.key.as_str(), p.card.sheet.name.as_str()));
        let sheet = prepare_card_sheet(
            &key,
            except_key,
            card.sheet,
            same_place,
            false,
            "Persona",
            scope_phrase,
        )?;

        card.key = key;
        card.sheet = sheet;
        Ok(card)
    }
}
