//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

pub mod check_result;
pub mod harper_text_checker;

pub use self::check_result::{CheckIssue, CheckResult, IssueKind};
pub use self::harper_text_checker::HarperTextChecker;
#[cfg(test)]
mod harper_text_checker_tests;
