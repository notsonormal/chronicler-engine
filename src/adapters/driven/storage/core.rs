//! [DOC: docs/diataxis/reference/storage.md]

use std::collections::HashMap;
use std::sync::Mutex;
#[cfg(feature = "testing")]
use std::sync::Arc;

use crate::adapters::driven::storage::changes::ChangeRevision;
use crate::adapters::driven::storage::db::DbPool;
use crate::adapters::driven::storage::transaction::TxWrite;
use crate::domain::model::game::GameId;
use crate::error::{DatabaseContext, EngineError};
#[cfg(feature = "testing")]
use super::test_support::{CallPause, CallPauseState, TestFailureHandle, TestOverride};

pub struct Storage {
    backend: Mutex<BackendKind>,
    changes: ChangeRevision,
    #[cfg(feature = "testing")]
    pauses: Mutex<HashMap<StorageCall, Arc<CallPauseState>>>,
}

/// [TRIVIAL_ENUM]
#[derive(Clone)]
pub enum Backend {
    Sqlite { pool: DbPool },
}

/// [TRIVIAL_ENUM]
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum StorageCall {
    CountGamesUsingPreset,
    CountSavedGames,
    CreateWorld,
    DeletePreset,
    DeleteWorld,
    DocksGet,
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
    StoriesEntries,
    StoriesHasText,
    StoriesMessages,
    StoriesMemoryEntries,
    StoriesSwipeMemoryEntries,
    StoriesSwipeState,
    StoriesTail,
    StoriesWindow,
    TouchGameUpdatedAt,
    Transaction,
    UpdateSettings,
    UpdateWorld,
}

impl StorageCall {
    /// `Transaction` returns `false` because a transaction bumps the revision at commit only when it wrote.
    #[deny(clippy::wildcard_enum_match_arm)]
    const fn writes(self) -> bool {
        match self {
            Self::CreateWorld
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
            | Self::UpdateSettings
            | Self::UpdateWorld => true,
            Self::CountGamesUsingPreset
            | Self::CountSavedGames
            | Self::DocksGet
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
            | Self::StoriesEntries
            | Self::StoriesHasText
            | Self::StoriesMessages
            | Self::StoriesMemoryEntries
            | Self::StoriesSwipeMemoryEntries
            | Self::StoriesSwipeState
            | Self::StoriesTail
            | Self::StoriesWindow
            | Self::Transaction => false,
        }
    }
}

/// [TRIVIAL_ENUM]
pub enum BackendKind {
    Direct(Backend),
    #[cfg(feature = "testing")]
    Test {
        base: Box<Backend>,
        overrides: Arc<Mutex<HashMap<StorageCall, TestOverride>>>,
        writes: Arc<Mutex<HashMap<TxWrite, TestOverride>>>,
    },
}

/// [TRIVIAL_ENUM]
pub(crate) enum WriteOverrides {
    Direct,
    #[cfg(feature = "testing")]
    Test(Arc<Mutex<HashMap<TxWrite, TestOverride>>>),
}

impl WriteOverrides {
    #[cfg_attr(not(feature = "testing"), allow(unused_variables))]
    pub(crate) fn fail_if_injected(&self, write: TxWrite) -> Result<(), EngineError> {
        match self {
            Self::Direct => Ok(()),
            #[cfg(feature = "testing")]
            Self::Test(writes) => {
                match writes.lock().unwrap_or_else(|e| e.into_inner()).get(&write) {
                    Some(override_) => Err(override_.to_error()),
                    None => Ok(()),
                }
            }
        }
    }
}

impl Storage {
    pub fn new_sqlite(pool: DbPool) -> Self {
        Self {
            backend: Mutex::new(BackendKind::Direct(Backend::Sqlite { pool })),
            changes: ChangeRevision::new(),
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

    /// Test support: reads through the direct connection, bypassing call overrides.
    #[cfg(feature = "testing")]
    pub fn with_connection<T>(
        &self,
        read: impl FnOnce(&rusqlite::Connection) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        let backend = match self.backend.lock() {
            Ok(guard) => guard,
            Err(poisoned) => poisoned.into_inner(),
        };
        let inner = match &*backend {
            BackendKind::Direct(backend) => backend,
            BackendKind::Test { base, .. } => base.as_ref(),
        };
        match inner {
            Backend::Sqlite { pool } => read(&pool.conn()),
        }
    }

    #[cfg(feature = "testing")]
    pub fn with_failure(self, call: StorageCall, override_: TestOverride) -> Self {
        self.add_failure(call, override_);
        self
    }

    #[cfg(feature = "testing")]
    pub fn with_test_failures(self) -> (Self, TestFailureHandle) {
        let overrides = Arc::new(Mutex::new(HashMap::new()));
        let writes = Arc::new(Mutex::new(HashMap::new()));
        let storage = self.with_overrides(Arc::clone(&overrides), Arc::clone(&writes));
        (storage, TestFailureHandle { overrides, writes })
    }

    #[cfg(feature = "testing")]
    pub fn add_failure(&self, call: StorageCall, override_: TestOverride) {
        let mut backend = match self.backend.lock() {
            Ok(guard) => guard,
            Err(poisoned) => poisoned.into_inner(),
        };
        let direct = match &*backend {
            BackendKind::Test { overrides, .. } => {
                overrides
                    .lock()
                    .unwrap_or_else(|e| e.into_inner())
                    .insert(call, override_);
                return;
            }
            BackendKind::Direct(direct) => direct.clone(),
        };
        let mut overrides = HashMap::new();
        overrides.insert(call, override_);
        *backend = BackendKind::Test {
            base: Box::new(direct),
            overrides: Arc::new(Mutex::new(overrides)),
            writes: Arc::new(Mutex::new(HashMap::new())),
        };
    }

    #[cfg(feature = "testing")]
    fn with_overrides(
        self,
        overrides: Arc<Mutex<HashMap<StorageCall, TestOverride>>>,
        writes: Arc<Mutex<HashMap<TxWrite, TestOverride>>>,
    ) -> Self {
        let changes = self.changes;
        let backend = match self.backend.into_inner() {
            Ok(b) => b,
            Err(poisoned) => poisoned.into_inner(),
        };
        let base = match backend {
            BackendKind::Direct(other) => Box::new(other),
            BackendKind::Test { base, .. } => {
                debug_assert!(
                    false,
                    "with_overrides called on Storage already in Test mode; existing overrides silently dropped"
                );
                base
            }
        };
        Self {
            backend: Mutex::new(BackendKind::Test {
                base,
                overrides,
                writes,
            }),
            changes,
            pauses: self.pauses,
        }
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

    pub(crate) fn with_backend_mut<F, T>(&self, call: StorageCall, f: F) -> Result<T, EngineError>
    where
        F: FnOnce(&mut Backend) -> Result<T, EngineError>,
    {
        self.with_backend_writes(call, |backend, _writes| f(backend))
    }

    #[allow(unused_variables)]
    pub(crate) fn with_backend_writes<F, T>(
        &self,
        call: StorageCall,
        f: F,
    ) -> Result<T, EngineError>
    where
        F: FnOnce(&mut Backend, WriteOverrides) -> Result<T, EngineError>,
    {
        #[cfg(feature = "testing")]
        self.wait_if_paused(call);

        let mut backend = match self.backend.lock() {
            Ok(guard) => guard,
            Err(poisoned) => poisoned.into_inner(),
        };
        let result = match &mut *backend {
            BackendKind::Direct(inner) => f(inner, WriteOverrides::Direct),
            #[cfg(feature = "testing")]
            BackendKind::Test {
                overrides,
                base,
                writes,
            } => {
                if let Some(override_) = overrides
                    .lock()
                    .unwrap_or_else(|e| e.into_inner())
                    .get(&call)
                {
                    return Err(override_.to_error());
                }
                f(base.as_mut(), WriteOverrides::Test(Arc::clone(writes)))
            }
        };
        // Bumped while the backend lock is held: a load that reads the committed data
        // waits for the lock, so it never sees a new revision with the old data.
        if result.is_ok() && call.writes() {
            self.changes.bump();
        }
        result
    }
}

impl Storage {
    pub fn touch_game_updated_at(&self, game_id: GameId) -> Result<(), EngineError> {
        self.with_backend_mut(StorageCall::TouchGameUpdatedAt, |backend| match backend {
            Backend::Sqlite { pool } => {
                let conn = pool.conn();
                let now = chrono::Utc::now().to_rfc3339();
                conn.execute(
                    "UPDATE games SET updated_at = ?1 WHERE id = ?2",
                    rusqlite::params![&now, game_id.0 as i64],
                )
                .db_context("Failed to touch the game")?;
                Ok(())
            }
        })
    }
}
