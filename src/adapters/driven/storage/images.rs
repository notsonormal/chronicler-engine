//! [DOC: docs/diataxis/reference/storage.md]

use chrono::Utc;
use rusqlite::{Connection, OptionalExtension};

use crate::adapters::driven::storage::{Storage, StorageCall};
use crate::domain::model::character::CharacterSheet;
use crate::domain::model::stored_image::{StoredImage, UPLOAD_PATH_PREFIX};
use crate::error::{DatabaseContext, EngineError};

impl Storage {
    pub fn get_image(&self, hash: &str) -> Result<Option<StoredImage>, EngineError> {
        self.with_conn(StorageCall::GetImage, |conn| {
            conn.query_row(
                "SELECT hash, content_type, bytes FROM images WHERE hash = ?",
                [hash],
                |row| {
                    Ok(StoredImage {
                        hash: row.get(0)?,
                        content_type: row.get(1)?,
                        bytes: row.get(2)?,
                    })
                },
            )
            .optional()
            .db_context("Failed to read the image")
        })
    }

    pub fn list_image_hashes(&self) -> Result<Vec<String>, EngineError> {
        self.with_conn(StorageCall::ListImages, |conn| {
            let mut stmt = conn
                .prepare("SELECT hash FROM images ORDER BY created_at, hash")
                .db_context("Failed to prepare the images query")?;
            stmt.query_map([], |row| row.get(0))
                .db_context("Failed to query the images")?
                .collect::<Result<Vec<String>, _>>()
                .db_context("Failed to read an image hash")
        })
    }

    /// One transaction for the save of a card: it stores the new images, refuses a sheet that
    /// names a missing upload, runs `write`, and drops the images that no card names. `write`
    /// answers whether it changed a row. When it did not, the transaction rolls back, so a
    /// refused save stores no image.
    pub(super) fn write_card_with_images(
        conn: &Connection,
        sheet: &CharacterSheet,
        images: &[StoredImage],
        write: impl FnOnce(&rusqlite::Transaction<'_>) -> Result<bool, EngineError>,
    ) -> Result<bool, EngineError> {
        let tx = conn
            .unchecked_transaction()
            .db_context("Failed to begin the card save")?;
        Self::insert_images_in(&tx, images)?;
        Self::require_named_uploads_in(&tx, sheet)?;
        if !write(&tx)? {
            return Ok(false);
        }
        Self::delete_unused_images_in(&tx)?;
        tx.commit().db_context("Failed to commit the card save")?;
        Ok(true)
    }

    /// The same bytes hash to the same row, so a second upload of a file stores nothing new.
    fn insert_images_in(conn: &Connection, images: &[StoredImage]) -> Result<(), EngineError> {
        let now = Utc::now().to_rfc3339();
        for image in images {
            conn.execute(
                "INSERT OR IGNORE INTO images (hash, content_type, bytes, created_at)
                 VALUES (?1, ?2, ?3, ?4)",
                rusqlite::params![image.hash, image.content_type, image.bytes, now],
            )
            .db_context("Failed to store the image")?;
        }
        Ok(())
    }

    /// Refuses a sheet whose image field names an upload that no row holds, such as a made-up
    /// path or an upload that a delete removed while the editor was open. It runs after the
    /// save's own uploads are inserted, so those count as stored.
    fn require_named_uploads_in(
        conn: &Connection,
        sheet: &CharacterSheet,
    ) -> Result<(), EngineError> {
        for (slot, field) in [
            ("headshot", &sheet.headshot_image),
            ("profile picture", &sheet.profile_image),
        ] {
            let Some(hash) = field
                .as_deref()
                .and_then(|path| path.strip_prefix(UPLOAD_PATH_PREFIX))
            else {
                continue;
            };
            let stored = conn
                .query_row("SELECT 1 FROM images WHERE hash = ?", [hash], |_| Ok(()))
                .optional()
                .db_context("Failed to look up the image")?
                .is_some();
            if !stored {
                return Err(EngineError::Validation(format!(
                    "The {slot} image is no longer stored. Choose a file or another image again"
                )));
            }
        }
        Ok(())
    }

    /// Counts the image fields of every Character in every World and every Persona, because a
    /// copy shares the images of its source.
    pub(super) fn delete_unused_images_in(conn: &Connection) -> Result<(), EngineError> {
        conn.execute(
            "DELETE FROM images WHERE ?1 || hash NOT IN (
                SELECT profile_image FROM characters WHERE profile_image IS NOT NULL
                UNION SELECT headshot_image FROM characters WHERE headshot_image IS NOT NULL
                UNION SELECT profile_image FROM personas WHERE profile_image IS NOT NULL
                UNION SELECT headshot_image FROM personas WHERE headshot_image IS NOT NULL
            )",
            [UPLOAD_PATH_PREFIX],
        )
        .db_context("Failed to delete the unused images")?;
        Ok(())
    }
}
