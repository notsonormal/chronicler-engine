//! [DOC: docs/diataxis/reference/narrative/narration_system.md]

use std::fmt;

/// The token counts that a provider reports for one answer. A count is `None` when the provider
/// did not report it.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub struct TokenUsage {
    pub completion: Option<u64>,
    pub reasoning: Option<u64>,
}

/// A note for the end of a log or failure line: ` (120 completion tokens, 80 of them reasoning)`.
/// It is empty when the provider reported no completion count.
impl fmt::Display for TokenUsage {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match (self.completion, self.reasoning) {
            (Some(completion), Some(reasoning)) => {
                write!(
                    f,
                    " ({completion} completion tokens, {reasoning} of them reasoning)"
                )
            }
            (Some(completion), None) => write!(f, " ({completion} completion tokens)"),
            _ => Ok(()),
        }
    }
}
