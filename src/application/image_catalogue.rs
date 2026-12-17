//! [DOC: docs/diataxis/reference/storage.md]

use std::sync::Arc;

use crate::adapters::driven::storage::Storage;
use crate::application::errors::ApplicationError;
use crate::domain::model::stored_image::StoredImage;

#[derive(Clone)]
pub struct ImageCatalogue {
    storage: Arc<Storage>,
}

impl ImageCatalogue {
    pub fn new(storage: Arc<Storage>) -> Self {
        Self { storage }
    }

    pub fn get_image(&self, hash: &str) -> Result<Option<StoredImage>, ApplicationError> {
        self.storage.get_image(hash).map_err(Into::into)
    }

    /// The paths that a portrait slot can pick, oldest upload first.
    pub fn list_upload_paths(&self) -> Result<Vec<String>, ApplicationError> {
        let hashes = self.storage.list_image_hashes()?;
        Ok(hashes
            .into_iter()
            .map(|hash| StoredImage::path_for(&hash))
            .collect())
    }
}
