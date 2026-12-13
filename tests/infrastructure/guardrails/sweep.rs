use crate::{guards_nothing, print_violations, ParsedFile, SourceFile, Violation};

pub const PARSE_RULE: &str = "parse";

pub enum SweepCheck {
    /// The text of one file. It runs on every file, also on one that does not parse.
    Text(fn(&str, &str) -> Vec<Violation>),
    /// The syntax tree of one file.
    Tree(fn(&ParsedFile) -> Vec<Violation>),
    /// The syntax tree of every file at once.
    Trees(fn(&[&ParsedFile]) -> Vec<Violation>),
}

/// Which kind of file a rule reads.
pub enum Files {
    /// Every file.
    All,
    /// Every file but a `_tests.rs` file.
    Production,
    /// The `_tests.rs` files only.
    Tests,
}

/// The files of a tree that a rule reads. The sweep selects them, so a rule reads
/// every file it is given and cannot forget its own filter.
pub struct Scope {
    /// The path prefixes the rule guards; empty is the whole tree. A prefix that
    /// selects no file fails the sweep, so a stale scope cannot pass by checking
    /// nothing.
    pub under: &'static [&'static str],
    pub except: &'static [&'static str],
    pub files: Files,
}

impl Scope {
    pub const TREE: Scope = Scope {
        under: &[],
        except: &[],
        files: Files::All,
    };

    pub fn selects(&self, path: &str) -> bool {
        let is_test = path.ends_with("_tests.rs");
        let kind = match self.files {
            Files::All => true,
            Files::Production => !is_test,
            Files::Tests => is_test,
        };
        kind && (self.under.is_empty() || self.under.iter().any(|under| path.starts_with(under)))
            && !self.except.iter().any(|except| path.starts_with(except))
    }
}

pub struct SweepRule {
    pub name: &'static str,
    pub scope: Scope,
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
            Err(error) => parse_failures.push(Violation::new(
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
        let selected_files = files.iter().filter(|file| rule.scope.selects(&file.path));
        let selected_trees = parsed.iter().filter(|file| rule.scope.selects(&file.path));
        let mut violations: Vec<Violation> = match rule.check {
            SweepCheck::Text(check) => selected_files
                .clone()
                .flat_map(|file| check(&file.path, &file.content))
                .collect(),
            SweepCheck::Tree(check) => selected_trees.flat_map(check).collect(),
            SweepCheck::Trees(check) => check(&selected_trees.collect::<Vec<_>>()),
        };
        for under in rule.scope.under {
            if !selected_files
                .clone()
                .any(|file| file.path.starts_with(under))
            {
                violations.push(guards_nothing(
                    under,
                    rule.name,
                    format!("its scope `{under}` selects no file"),
                ));
            }
        }
        for except in rule.scope.except {
            if !files.iter().any(|file| file.path.starts_with(except)) {
                violations.push(guards_nothing(
                    except,
                    rule.name,
                    format!("its exception `{except}` matches no file"),
                ));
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
