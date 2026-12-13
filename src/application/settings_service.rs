//! [DOC: docs/diataxis/reference/architecture_system.md]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::errors::{ApplicationError, MissingRecord, Refusal};
use crate::domain::model::settings::{AppSettings, LlmConnection};
use crate::domain::model::utils::name_is_available;
use crate::error::{EngineError, Result};

#[derive(Clone)]
pub struct SettingsService {
    storage: Arc<Storage>,
}

impl SettingsService {
    pub fn new(storage: Arc<Storage>) -> Self {
        Self { storage }
    }

    pub fn get_settings(&self) -> Result<AppSettings> {
        self.storage.get_settings()
    }

    pub fn update_settings<T, F>(&self, f: F) -> Result<T>
    where
        F: FnOnce(&mut AppSettings) -> Result<T>,
    {
        self.storage.update_settings(f)
    }

    pub fn update_settings_checked<T, F>(&self, f: F) -> std::result::Result<T, ApplicationError>
    where
        F: FnOnce(&mut AppSettings) -> std::result::Result<T, Refusal>,
    {
        let mut refusal = None;
        let outcome = self.storage.update_settings(|settings| match f(settings) {
            Ok(value) => Ok(value),
            Err(rejected) => {
                refusal = Some(rejected);
                Err(EngineError::Validation(String::new()))
            }
        });
        if let Some(rejected) = refusal {
            return Err(ApplicationError::Refused(rejected));
        }
        outcome.map_err(Into::into)
    }

    pub fn add_connection(
        &self,
        connection: LlmConnection,
    ) -> std::result::Result<AppSettings, ApplicationError> {
        self.update_settings_checked(|settings| {
            Self::ensure_connection_name_available(settings, &connection.name, None)?;
            settings.connections.push(connection.clone());
            Ok(settings.clone())
        })
    }

    pub fn update_connection<F>(
        &self,
        id: &str,
        edit: F,
    ) -> std::result::Result<(LlmConnection, bool, bool), ApplicationError>
    where
        F: FnOnce(&mut LlmConnection),
    {
        self.update_settings_checked(|settings| {
            let is_narrator = settings.narration_connection_id == id;
            let is_quantifier = settings.quantifier_connection_id == id;
            let (name, updated) = {
                let connection = settings
                    .find_connection_mut(id)
                    .ok_or(Refusal::NotFound(MissingRecord::Connection))?;
                edit(connection);
                (connection.name.clone(), connection.clone())
            };
            Self::ensure_connection_name_available(settings, &name, Some(id))?;
            Ok((updated, is_narrator, is_quantifier))
        })
    }

    fn ensure_connection_name_available(
        settings: &AppSettings,
        name: &str,
        except_id: Option<&str>,
    ) -> std::result::Result<(), Refusal> {
        let available = name_is_available(
            settings
                .connections
                .iter()
                .map(|connection| (connection.id.as_str(), connection.name.as_str())),
            name,
            except_id,
        );
        if available {
            Ok(())
        } else {
            Err(Refusal::AlreadyExists(format!(
                "A connection named '{}' already exists",
                name.trim()
            )))
        }
    }
}
