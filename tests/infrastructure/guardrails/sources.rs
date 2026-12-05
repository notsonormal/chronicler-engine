use std::sync::LazyLock;

use regex::Regex;

use crate::{ParsedFile, Violation};

static DENY_BLOCK: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(?s)#!\[deny\((.*?)\)\]").expect("deny block"));
static LINT_LINE: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"^[A-Za-z_][A-Za-z0-9_:]*,?\s*$").expect("lint line"));

/// Requires a `//` rationale on the comment line above each lint of the `#![deny(...)]` block of `src/lib.rs`, one lint per line, and fails when the block cannot be found. Any other line of the block that is not blank and not a `//` comment fails, so a line the check cannot read is never skipped.
pub fn check_clippy_deny_rationales(path: &str, source: &str) -> Vec<Violation> {
    let Some(block) = DENY_BLOCK.captures(source).and_then(|found| found.get(1)) else {
        return vec![Violation::error(
            path,
            1,
            "the `#![deny(...)]` block of lint attributes is not in this file. Restore the block, \
             or point this guardrail at the file that holds it.",
        )];
    };
    let first_line = source[..block.start()].matches('\n').count() + 1;
    let mut violations = Vec::new();
    let mut rationale = String::new();
    for (index, raw) in block.as_str().lines().enumerate() {
        let line = raw.trim();
        if let Some(comment) = line.strip_prefix("//") {
            rationale = comment.trim().to_string();
        } else if line.is_empty() {
            continue;
        } else if !LINT_LINE.is_match(line) {
            violations.push(Violation::error(
                path,
                first_line + index,
                format!(
                    "the deny block line `{line}` is not one lint name. Write one lint per line, \
                     its rationale on the `//` line above."
                ),
            ));
            rationale.clear();
        } else {
            if rationale.is_empty() {
                violations.push(Violation::error(
                    path,
                    first_line + index,
                    format!(
                        "the denied lint `{}` has no rationale. Put a `//` comment line above it \
                         that says why the lint is denied.",
                        line.trim_end_matches(',').trim()
                    ),
                ));
            }
            rationale.clear();
        }
    }
    violations
}

/// The folder of the guardrail checks, relative to `tests/`.
pub const GUARDRAIL_CHECKS_SCOPE: &str = "infrastructure/guardrails/";

/// Requires a `///` doc comment with text on each public `check_*` function of a guardrail file: a file under `GUARDRAIL_CHECKS_SCOPE` that is not `mod.rs` and not a `*_tests.rs` file.
pub fn check_guardrail_checks_documented(file: &ParsedFile) -> Vec<Violation> {
    let name = file.path.rsplit('/').next().unwrap_or(&file.path);
    let is_check_file = file.path.starts_with(GUARDRAIL_CHECKS_SCOPE)
        && name != "mod.rs"
        && !name.ends_with("_tests.rs");
    if !is_check_file {
        return Vec::new();
    }
    file.ast
        .items
        .iter()
        .filter_map(|item| match item {
            syn::Item::Fn(function) if matches!(function.vis, syn::Visibility::Public(_)) => {
                Some(function)
            }
            _ => None,
        })
        .filter(|function| function.sig.ident.to_string().starts_with("check_"))
        .filter(|function| !has_doc_text(&function.attrs))
        .map(|function| {
            Violation::error(
                &file.path,
                function.sig.ident.span().start().line,
                format!(
                    "the guardrail check `{}` has no `///` doc comment. Add one above it that says \
                     what the check requires.",
                    function.sig.ident
                ),
            )
        })
        .collect()
}

fn has_doc_text(attrs: &[syn::Attribute]) -> bool {
    attrs.iter().any(|attr| {
        let syn::Meta::NameValue(pair) = &attr.meta else {
            return false;
        };
        let syn::Expr::Lit(syn::ExprLit {
            lit: syn::Lit::Str(text),
            ..
        }) = &pair.value
        else {
            return false;
        };
        attr.path().is_ident("doc") && !text.value().trim().is_empty()
    })
}
