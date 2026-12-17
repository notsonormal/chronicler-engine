//! [DOC: docs/diataxis/reference/game_flow.md]
//!
//! The only file that makes a `TxToken`. The `busy` field of `BusyRegistry` is private to this
//! file, so no sibling reaches the lock: Rust hides a private field from the parent module and
//! from every sibling. A sibling gets the lock only through `BusyRegistry::hold`.

use std::collections::HashMap;
use std::sync::{Arc, Mutex};

use crate::adapters::driven::storage::{Storage, Tx, TxToken};
use crate::application::generation::gate::busy::Busy;
use crate::application::generation::gate::holder::Holders;
use crate::domain::model::game::{GameId, NewGame};
use crate::error::EngineError;

pub(super) struct BusyRegistry {
    busy: Mutex<Holders>,
}

impl BusyRegistry {
    pub(super) fn new() -> Self {
        Self {
            busy: Mutex::new(HashMap::new()),
        }
    }

    /// `f` must not take the `ActiveGame` mutex: the lock order is in the doc of `ActiveGame`.
    /// The busy state is memory only, so its change bumps the revision here.
    pub(super) fn hold<T>(
        &self,
        storage: &Arc<Storage>,
        f: impl FnOnce(&mut Holders, &TxOpener) -> T,
    ) -> T {
        let opener = TxOpener {
            storage: Arc::clone(storage),
            token: TxToken::new(),
        };
        let mut busy = self
            .busy
            .lock()
            .unwrap_or_else(|poisoned| poisoned.into_inner());
        let before = Self::busy_of_each(&busy);
        let result = f(&mut busy, &opener);
        if Self::busy_of_each(&busy) != before {
            storage.changes().bump();
        }
        result
    }

    pub(super) fn busy_of_each(holders: &Holders) -> HashMap<GameId, Busy> {
        holders
            .iter()
            .filter_map(|(game, holder)| Some((*game, holder.busy()?)))
            .collect()
    }
}

/// Only `BusyRegistry::hold` makes one, so every transaction of record writes opens
/// inside a hold.
pub(super) struct TxOpener {
    storage: Arc<Storage>,
    token: TxToken,
}

impl TxOpener {
    pub(super) fn open<T>(
        &self,
        game: GameId,
        f: impl FnOnce(&mut Tx<'_>) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        self.storage.transaction(game, self.token.clone(), f)
    }

    pub(super) fn open_new_game<T>(
        &self,
        new: &NewGame,
        f: impl FnOnce(GameId, &mut Tx<'_>) -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        self.storage
            .transaction_new_game(new, self.token.clone(), f)
    }
}
