//! [DOC: docs/diataxis/reference/storage.md]

use std::collections::HashMap;
use std::sync::{Arc, Condvar, Mutex};

use crate::adapters::driven::storage::core::StorageCall;
use crate::adapters::driven::storage::transaction::TxWrite;
use crate::error::{EngineError, InternalError};

pub struct TestOverride {
    kind: ErrorKind,
    message: String,
}

/// [TRIVIAL_ENUM]
#[derive(Clone, Copy)]
pub(crate) enum ErrorKind {
    Config,
    Internal,
}

#[derive(Clone)]
pub struct TestFailureHandle {
    overrides: Arc<Mutex<HashMap<StorageCall, TestOverride>>>,
    writes: Arc<Mutex<HashMap<TxWrite, TestOverride>>>,
}

impl TestFailureHandle {
    pub(super) fn new() -> Self {
        Self {
            overrides: Arc::new(Mutex::new(HashMap::new())),
            writes: Arc::new(Mutex::new(HashMap::new())),
        }
    }

    pub(super) fn failure_of(&self, call: StorageCall) -> Option<EngineError> {
        self.overrides
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .get(&call)
            .map(TestOverride::to_error)
    }

    pub(super) fn write_failure_of(&self, write: TxWrite) -> Option<EngineError> {
        self.writes
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .get(&write)
            .map(TestOverride::to_error)
    }

    pub fn set(&self, call: StorageCall, override_: TestOverride) {
        self.overrides
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .insert(call, override_);
    }

    pub fn set_write(&self, write: TxWrite, override_: TestOverride) {
        self.writes
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .insert(write, override_);
    }

    pub fn clear(&self, call: StorageCall) {
        self.overrides
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .remove(&call);
    }

    pub fn clear_all(&self) {
        self.overrides
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .clear();
        self.writes
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .clear();
    }
}

impl TestOverride {
    pub fn config(message: impl Into<String>) -> Self {
        Self {
            kind: ErrorKind::Config,
            message: message.into(),
        }
    }

    pub fn internal(message: impl Into<String>) -> Self {
        Self {
            kind: ErrorKind::Internal,
            message: message.into(),
        }
    }

    pub(crate) fn to_error(&self) -> EngineError {
        match self.kind {
            ErrorKind::Config => EngineError::Config(self.message.clone()),
            ErrorKind::Internal => EngineError::Internal(InternalError::new(self.message.clone())),
        }
    }
}

pub struct CallPause {
    state: Arc<CallPauseState>,
}

pub(crate) struct CallPauseState {
    entered: Mutex<bool>,
    entered_cv: Condvar,
    released: Mutex<bool>,
    released_cv: Condvar,
}

impl CallPauseState {
    pub(crate) fn block(&self) {
        {
            let mut entered = self.entered.lock().unwrap_or_else(|e| e.into_inner());
            *entered = true;
            self.entered_cv.notify_all();
        }
        let released = self.released.lock().unwrap_or_else(|e| e.into_inner());
        let _guard = self
            .released_cv
            .wait_while(released, |done| !*done)
            .unwrap_or_else(|e| e.into_inner());
    }
}

impl CallPause {
    pub(crate) fn pair() -> (Self, Arc<CallPauseState>) {
        let state = Arc::new(CallPauseState {
            entered: Mutex::new(false),
            entered_cv: Condvar::new(),
            released: Mutex::new(false),
            released_cv: Condvar::new(),
        });
        (
            Self {
                state: Arc::clone(&state),
            },
            state,
        )
    }

    pub fn wait_entered(&self, timeout_ms: u64) -> bool {
        let entered = self.state.entered.lock().unwrap_or_else(|e| e.into_inner());
        let (entered, _) = self
            .state
            .entered_cv
            .wait_timeout_while(
                entered,
                std::time::Duration::from_millis(timeout_ms),
                |seen| !*seen,
            )
            .unwrap_or_else(|e| e.into_inner());
        *entered
    }

    pub fn release(&self) {
        let mut released = self
            .state
            .released
            .lock()
            .unwrap_or_else(|e| e.into_inner());
        *released = true;
        self.state.released_cv.notify_all();
    }
}

impl Drop for CallPause {
    fn drop(&mut self) {
        self.release();
    }
}
