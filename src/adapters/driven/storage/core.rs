//! [DOC: docs/diataxis/reference/storage.md]

#[cfg(feature = "testing")]
use std::collections::HashMap;
#[cfg(feature = "testing")]
use std::sync::{Arc, Mutex};

use crate::adapters::driven::storage::changes::ChangeRevision;
use crate::adapters::driven::storage::db::DbPool;
use crate::adapters::driven::storage::transaction::TxWrite;
use crate::domain::model::game::GameId;
use crate::error::{DatabaseContext, EngineError};
#[cfg(feature = "testing")]
use super::test_support::{CallPause, CallPauseState, TestFailureHandle, TestOverride};

pub struct Storage {
    pool: DbPool,
    changes: ChangeRevision,
    #[cfg(feature = "testing")]
    failures: TestFailureHandle,
    #[cfg(feature = "testing")]
    pauses: Mutex<HashMap<StorageCall, Arc<CallPauseState>>>,
}

/// [TRIVIAL_ENUM]
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum StorageCall {
    CountGamesUsingPreset,
    CountSavedGames,
    CountWorldGames,
    CreateCharacter,
    CreateWorld,
    DeleteCharacter,
    DeletePreset,
    DeleteWorld,
    DocksGet,
    GetCharacter,
    GetGame,
    GetLlmMessage,
    GetPersona,
    GetPreset,
    GetSettings,
    GetWorld,
    IsSeedDeleted,
    ListCharacters,
    ListGames,
    ListLatestLlmMessages,
    ListPersonas,
    ListPresets,
    ListSavedGames,
    ListWorlds,
    RewriteChat,
    RewriteMessageChat,
    NewestGameOfWorld,
    NewestLlmMessageOfRole,
    RecordDeletedSeed,
    SaveLlmMessage,
    SavePreset,
    SaveSettings,
    SeedCharacter,
    SeedGameRow,
    SeedPersona,
    SeedSettings,
    SeedWorld,
    StoriesActiveSwipe,
    StoriesCardChanges,
    StoriesEntries,
    StoriesHasText,
    StoriesMessages,
    StoriesMemoryEntries,
    StoriesSwipeCardChanges,
    StoriesSwipeMemoryEntries,
    StoriesSwipeState,
    StoriesTail,
    StoriesWindow,
    TouchGameUpdatedAt,
    Transaction,
    UpdateCharacter,
    UpdateSettings,
    UpdateWorld,
}

impl StorageCall {
    /// `Transaction` returns `false` because a transaction bumps the revision at commit only when it wrote.
    #[deny(clippy::wildcard_enum_match_arm)]
    const fn writes(self) -> bool {
        match self {
            Self::CreateCharacter
            | Self::CreateWorld
            | Self::DeleteCharacter
            | Self::DeletePreset
            | Self::DeleteWorld
            | Self::RecordDeletedSeed
            | Self::SaveLlmMessage
            | Self::SavePreset
            | Self::SaveSettings
            | Self::SeedCharacter
            | Self::SeedGameRow
            | Self::SeedPersona
            | Self::SeedSettings
            | Self::SeedWorld
            | Self::TouchGameUpdatedAt
            | Self::UpdateCharacter
            | Self::UpdateSettings
            | Self::UpdateWorld => true,
            Self::CountGamesUsingPreset
            | Self::CountSavedGames
            | Self::CountWorldGames
            | Self::DocksGet
            | Self::GetCharacter
            | Self::GetGame
            | Self::GetLlmMessage
            | Self::GetPersona
            | Self::GetPreset
            | Self::GetSettings
            | Self::GetWorld
            | Self::IsSeedDeleted
            | Self::ListCharacters
            | Self::ListGames
            | Self::ListLatestLlmMessages
            | Self::ListPersonas
            | Self::ListPresets
            | Self::ListSavedGames
            | Self::ListWorlds
            | Self::RewriteChat
            | Self::RewriteMessageChat
            | Self::NewestGameOfWorld
            | Self::NewestLlmMessageOfRole
            | Self::StoriesActiveSwipe
            | Self::StoriesCardChanges
            | Self::StoriesEntries
            | Self::StoriesHasText
            | Self::StoriesMessages
            | Self::StoriesMemoryEntries
            | Self::StoriesSwipeCardChanges
            | Self::StoriesSwipeMemoryEntries
            | Self::StoriesSwipeState
            | Self::StoriesTail
            | Self::StoriesWindow
            | Self::Transaction => false,
        }
    }
}

pub(crate) struct WriteOverrides {
    #[cfg(feature = "testing")]
    failures: TestFailureHandle,
}

impl WriteOverrides {
    #[cfg_attr(not(feature = "testing"), allow(unused_variables))]
    pub(crate) fn fail_if_injected(&self, write: TxWrite) -> Result<(), EngineError> {
        #[cfg(feature = "testing")]
        if let Some(error) = self.failures.write_failure_of(write) {
            return Err(error);
        }
        Ok(())
    }
}

impl Storage {
    pub fn new_sqlite(pool: DbPool) -> Self {
        Self {
            pool,
            changes: ChangeRevision::new(),
            #[cfg(feature = "testing")]
            failures: TestFailureHandle::new(),
            #[cfg(feature = "testing")]
            pauses: Mutex::new(HashMap::new()),
        }
    }

    pub fn changes(&self) -> &ChangeRevision {
        &self.changes
    }

    #[cfg(any(test, feature = "testing"))]
    #[allow(clippy::expect_used)]
    pub fn new_in_memory() -> Self {
        let pool = DbPool::new(":memory:").expect("open a SQLite :memory: database");
        Self::new_sqlite(pool)
    }

    #[cfg(feature = "testing")]
    pub fn with_failure(self, call: StorageCall, override_: TestOverride) -> Self {
        self.add_failure(call, override_);
        self
    }

    #[cfg(feature = "testing")]
    pub fn with_test_failures(self) -> (Self, TestFailureHandle) {
        let handle = self.failures.clone();
        (self, handle)
    }

    #[cfg(feature = "testing")]
    pub fn add_failure(&self, call: StorageCall, override_: TestOverride) {
        self.failures.set(call, override_);
    }

    #[cfg(feature = "testing")]
    pub fn pause_next(&self, call: StorageCall) -> CallPause {
        let (pause, state) = CallPause::pair();
        self.pauses
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .insert(call, state);
        pause
    }

    #[cfg(feature = "testing")]
    fn wait_if_paused(&self, call: StorageCall) {
        let pause = self
            .pauses
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .remove(&call);
        if let Some(pause) = pause {
            pause.block();
        }
    }

    pub(super) fn is_unique_violation(error: &rusqlite::Error) -> bool {
        matches!(
            error,
            rusqlite::Error::SqliteFailure(err, _)
                if err.code == rusqlite::ErrorCode::ConstraintViolation
                    && err.extended_code == rusqlite::ffi::SQLITE_CONSTRAINT_UNIQUE
        )
    }

    pub(crate) fn with_conn<F, T>(&self, call: StorageCall, f: F) -> Result<T, EngineError>
    where
        F: FnOnce(&rusqlite::Connection) -> Result<T, EngineError>,
    {
        self.with_conn_and_writes(call, |conn, _writes| f(conn))
    }

    #[cfg(feature = "testing")]
    fn write_overrides(&self) -> WriteOverrides {
        WriteOverrides {
            failures: self.failures.clone(),
        }
    }

    #[cfg(not(feature = "testing"))]
    fn write_overrides(&self) -> WriteOverrides {
        WriteOverrides {}
    }

    pub(crate) fn with_conn_and_writes<F, T>(
        &self,
        call: StorageCall,
        f: F,
    ) -> Result<T, EngineError>
    where
        F: FnOnce(&rusqlite::Connection, WriteOverrides) -> Result<T, EngineError>,
    {
        #[cfg(feature = "testing")]
        self.wait_if_paused(call);

        #[cfg(feature = "testing")]
        if let Some(error) = self.failures.failure_of(call) {
            return Err(error);
        }

        let conn = self.pool.conn();
        let result = f(&conn, self.write_overrides());
        // Bumped while the connection lock is held: a load that reads the committed data
        // waits for the lock, so it never sees a new revision with the old data.
        if result.is_ok() && call.writes() {
            self.changes.bump();
        }
        result
    }
}

impl Storage {
    pub fn touch_game_updated_at(&self, game_id: GameId) -> Result<(), EngineError> {
        self.with_conn(StorageCall::TouchGameUpdatedAt, |conn| {
            let now = chrono::Utc::now().to_rfc3339();
            conn.execute(
                "UPDATE games SET updated_at = ?1 WHERE id = ?2",
                rusqlite::params![&now, game_id.0 as i64],
            )
            .db_context("Failed to touch the game")?;
            Ok(())
        })
    }
}
