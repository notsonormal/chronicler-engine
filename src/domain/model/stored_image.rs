//! [DOC: docs/diataxis/reference/storage.md]

/// A card's image field holds this prefix and the hash for an upload. Any other value names a seed image.
pub const UPLOAD_PATH_PREFIX: &str = "/images/";

/// An uploaded portrait: the bytes of a file and the hash of those bytes.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct StoredImage {
    pub hash: String,
    pub content_type: String,
    pub bytes: Vec<u8>,
}

impl StoredImage {
    pub fn path(&self) -> String {
        Self::path_for(&self.hash)
    }

    pub fn path_for(hash: &str) -> String {
        format!("{UPLOAD_PATH_PREFIX}{hash}")
    }
}
