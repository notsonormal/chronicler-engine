//! [DOC: docs/diataxis/reference/storage.md]

use sha2::{Digest, Sha256};

use crate::application::errors::ApplicationError;
use crate::domain::model::character::CharacterSheet;
use crate::domain::model::stored_image::StoredImage;

pub const MAX_PORTRAIT_BYTES: usize = 10 * 1024 * 1024;

/// The files that one card save carries, one per portrait slot. An upload takes the place of
/// the stored image that the same slot holds.
#[derive(Debug, Default)]
pub struct PortraitUploads {
    pub headshot: Option<Vec<u8>>,
    pub profile: Option<Vec<u8>>,
}

impl PortraitUploads {
    /// Checks every file before it changes the sheet, so a refused file leaves nothing to store.
    pub fn attach_to(
        self,
        sheet: &mut CharacterSheet,
    ) -> Result<Vec<StoredImage>, ApplicationError> {
        let headshot = self
            .headshot
            .map(|bytes| Self::check(bytes, "headshot"))
            .transpose()?;
        let profile = self
            .profile
            .map(|bytes| Self::check(bytes, "profile picture"))
            .transpose()?;
        let mut stored = Vec::new();
        if let Some(image) = headshot {
            sheet.headshot_image = Some(image.path());
            stored.push(image);
        }
        if let Some(image) = profile {
            sheet.profile_image = Some(image.path());
            stored.push(image);
        }
        Ok(stored)
    }

    fn check(bytes: Vec<u8>, slot: &str) -> Result<StoredImage, ApplicationError> {
        if bytes.len() > MAX_PORTRAIT_BYTES {
            return Err(ApplicationError::invalid(format!(
                "The {slot} image is larger than {} MB",
                MAX_PORTRAIT_BYTES / (1024 * 1024)
            )));
        }
        let Some(content_type) = Self::content_type_of(&bytes) else {
            return Err(ApplicationError::invalid(format!(
                "The {slot} image must be a PNG, JPEG or WebP file"
            )));
        };
        let hash = Sha256::digest(&bytes)
            .iter()
            .map(|byte| format!("{byte:02x}"))
            .collect();
        Ok(StoredImage {
            hash,
            content_type: content_type.to_string(),
            bytes,
        })
    }

    /// The type comes from the bytes and never from the file name or the part's own claim.
    fn content_type_of(bytes: &[u8]) -> Option<&'static str> {
        if bytes.starts_with(b"\x89PNG\r\n\x1a\n") {
            Some("image/png")
        } else if bytes.starts_with(&[0xFF, 0xD8, 0xFF]) {
            Some("image/jpeg")
        } else if bytes.len() >= 12 && bytes.starts_with(b"RIFF") && &bytes[8..12] == b"WEBP" {
            Some("image/webp")
        } else {
            None
        }
    }
}
