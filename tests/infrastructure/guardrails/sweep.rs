//! The tree sweep: parse each file of a tree once, and run every whole-tree rule on that one parse.

use crate::{dead_scope_violation, print_violations, ParsedFile, SourceFile, Violation};

pub const PARSE_RULE: &str = "parse";

pub enum SweepCheck {
    /// The text of one file. It runs on every file, also on one that does not parse.
    Text(fn(&str, &str) -> Vec<Violation>),
    /// The syntax tree of one file.
    Tree(fn(&ParsedFile) -> Vec<Violation>),
    /// The text of every file at once.
    Texts(fn(&[SourceFile]) -> Vec<Violation>),
    /// The syntax tree of every file at once.
    Trees(fn(&[ParsedFile]) -> Vec<Violation>),
}

pub struct SweepRule {
    pub name: &'static str,
    /// The path prefix the rule guards. When no file of the tree is under it, the
    /// sweep fails, so a stale scope cannot pass by checking nothing.
    pub scope: Option<&'static str>,
    pub check: SweepCheck,
}

/// The violations of each rule that found any, in the order of `rules`. A file
/// that does not parse is one violation of [`PARSE_RULE`], and no syntax-tree rule
/// sees it.
///
/// A rule that panics is not caught: the test fails, and the line this writes
/// before each rule names the rule that ran last.
pub fn sweep(files: Vec<SourceFile>, rules: &[SweepRule]) -> Vec<(&'static str, Vec<Violation>)> {
    let mut parse_failures = Vec::new();
    let mut parsed = Vec::new();
    for file in &files {
        match ParsedFile::parse(&file.path, &file.content) {
            Ok(one) => parsed.push(one),
            Err(error) => parse_failures.push(Violation::error(
                &file.path,
                error.span().start().line,
                format!("the guardrail sweep could not parse this file: {error}"),
            )),
        }
    }

    let mut found = Vec::new();
    if !parse_failures.is_empty() {
        found.push((PARSE_RULE, parse_failures));
    }
    for rule in rules {
        eprintln!("guardrail sweep: running `{}`", rule.name);
        let mut violations = match rule.check {
            SweepCheck::Text(check) => files
                .iter()
                .flat_map(|file| check(&file.path, &file.content))
                .collect(),
            SweepCheck::Tree(check) => parsed.iter().flat_map(check).collect(),
            SweepCheck::Texts(check) => check(&files),
            SweepCheck::Trees(check) => check(&parsed),
        };
        if let Some(scope) = rule.scope {
            if !files.iter().any(|file| file.path.starts_with(scope)) {
                violations.push(dead_scope_violation(rule.name, scope));
            }
        }
        if !violations.is_empty() {
            found.push((rule.name, violations));
        }
    }
    found
}

pub fn assert_sweep(tree: &str, found: &[(&'static str, Vec<Violation>)]) {
    if found.is_empty() {
        return;
    }
    for (rule, violations) in found {
        eprintln!("--- {rule} ({} violation(s))", violations.len());
        print_violations(violations);
    }
    let rules: Vec<&str> = found.iter().map(|(rule, _)| *rule).collect();
    panic!(
        "the guardrail sweep of {tree} failed these rules: {}. See output above.",
        rules.join(", ")
    );
}
