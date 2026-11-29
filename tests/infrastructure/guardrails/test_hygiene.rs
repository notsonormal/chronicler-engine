//! Test hygiene guardrail: no bare sleep in a test without a comment that gives its reason.

use syn::spanned::Spanned;
use syn::visit::Visit;

use crate::{ParsedFile, Violation};

/// Rejects a `sleep(..)` call in a test that has no `//` comment on the line above it.
/// The caller picks the test files and exempts the wait helpers in `tests/test_utils/`.
pub fn check_sleep_has_reason(file: &ParsedFile) -> Vec<Violation> {
    let path = file.path.as_str();
    let mut visitor = SleepCalls::default();
    visitor.visit_file(&file.ast);
    let lines: Vec<&str> = file.content.lines().collect();
    visitor
        .lines
        .into_iter()
        .filter(|&line| !has_comment_above(&lines, line))
        .map(|line| {
            Violation::error(
                path,
                line,
                "Bare sleep in a test. Wait on the condition with a helper in \
                 `tests/test_utils/` (`wait.rs`, `browser.rs`, `server.rs`, \
                 `htmx_settle.rs`), or put a `//` comment with the reason on the line above.",
            )
        })
        .collect()
}

/// `line` is 1-based; the line above it must be a `//` comment.
fn has_comment_above(lines: &[&str], line: usize) -> bool {
    line >= 2
        && lines
            .get(line - 2)
            .is_some_and(|above| above.trim_start().starts_with("//"))
}

#[derive(Default)]
struct SleepCalls {
    lines: Vec<usize>,
}

impl<'ast> Visit<'ast> for SleepCalls {
    fn visit_expr_call(&mut self, node: &'ast syn::ExprCall) {
        if let syn::Expr::Path(callee) = node.func.as_ref() {
            if callee
                .path
                .segments
                .last()
                .is_some_and(|segment| segment.ident == "sleep")
            {
                self.lines.push(node.span().start().line);
            }
        }
        syn::visit::visit_expr_call(self, node);
    }
}
