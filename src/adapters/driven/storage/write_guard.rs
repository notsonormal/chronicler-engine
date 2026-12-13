//! [DOC: docs/diataxis/reference/storage.md]

use crate::adapters::driven::storage::core::WriteOverrides;
use crate::adapters::driven::storage::transaction::TxWrite;
use crate::error::EngineError;

/// Its fields are private to this file, so a write reaches the failure injection and
/// the record that the unit wrote only through `write`.
pub(super) struct WriteGuard {
    writes: WriteOverrides,
    wrote: bool,
}

impl WriteGuard {
    pub(super) fn new(writes: WriteOverrides) -> Self {
        Self {
            writes,
            wrote: false,
        }
    }

    /// Fails with the injected failure of `write` before `body` runs.
    pub(super) fn write<T>(
        &mut self,
        write: TxWrite,
        body: impl FnOnce() -> Result<T, EngineError>,
    ) -> Result<T, EngineError> {
        self.writes.fail_if_injected(write)?;
        let value = body()?;
        self.wrote = true;
        Ok(value)
    }

    pub(super) fn wrote(&self) -> bool {
        self.wrote
    }
}
