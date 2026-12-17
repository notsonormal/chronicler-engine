//! [DOC: docs/diataxis/reference/storage.md]

/// The key and the name of a World, as a card editor shows where a card lives.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct WorldRef {
    pub key: String,
    pub name: String,
}
