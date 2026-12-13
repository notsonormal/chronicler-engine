use crate::{sweep, Files, Scope, SourceFile, SweepCheck, SweepRule, Violation, PARSE_RULE};

fn file(path: &str, content: &str) -> SourceFile {
    SourceFile {
        path: path.to_string(),
        content: content.to_string(),
    }
}

fn flag_every_text(path: &str, _content: &str) -> Vec<Violation> {
    vec![Violation::new(path, 1, "text rule")]
}

fn flag_every_tree(file: &crate::ParsedFile) -> Vec<Violation> {
    vec![Violation::new(&file.path, 1, "tree rule")]
}

fn rules() -> [SweepRule; 2] {
    [
        SweepRule {
            name: "every text",
            scope: Scope::TREE,
            check: SweepCheck::Text(flag_every_text),
        },
        SweepRule {
            name: "every tree",
            scope: Scope::TREE,
            check: SweepCheck::Tree(flag_every_tree),
        },
    ]
}

#[test]
fn a_file_that_does_not_parse_fails_the_sweep_once_with_its_error() {
    let found = sweep(
        vec![
            file("a.rs", "fn ok() {}\n"),
            file("broken.rs", "fn broken( {\n"),
        ],
        &rules(),
    );
    let (rule, violations) = &found[0];
    assert_eq!(*rule, PARSE_RULE);
    assert_eq!(violations.len(), 1);
    assert_eq!(violations[0].file, "broken.rs");
    assert!(
        violations[0].message.contains("could not parse"),
        "{}",
        violations[0].message
    );
}

#[test]
fn a_text_rule_still_reads_a_file_that_does_not_parse_and_a_tree_rule_does_not() {
    let found = sweep(
        vec![
            file("a.rs", "fn ok() {}\n"),
            file("broken.rs", "fn broken( {\n"),
        ],
        &rules(),
    );
    let files_of = |name: &str| -> Vec<String> {
        found
            .iter()
            .find(|(rule, _)| *rule == name)
            .map(|(_, violations)| violations.iter().map(|v| v.file.clone()).collect())
            .unwrap_or_default()
    };
    assert_eq!(files_of("every text"), vec!["a.rs", "broken.rs"]);
    assert_eq!(files_of("every tree"), vec!["a.rs"]);
}

#[test]
fn a_clean_tree_finds_nothing() {
    let rules = [SweepRule {
        name: "nothing",
        scope: Scope::TREE,
        check: SweepCheck::Trees(|_| Vec::new()),
    }];
    assert!(sweep(vec![file("a.rs", "fn ok() {}\n")], &rules).is_empty());
}

#[test]
fn a_scope_prefix_that_selects_no_file_fails_its_rule() {
    let rules = [SweepRule {
        name: "scoped",
        scope: Scope {
            under: &["a/", "nowhere/"],
            ..Scope::TREE
        },
        check: SweepCheck::Trees(|_| Vec::new()),
    }];
    let found = sweep(vec![file("a/ok.rs", "fn ok() {}\n")], &rules);
    assert_eq!(found.len(), 1);
    assert_eq!(found[0].0, "scoped");
    assert_eq!(found[0].1.len(), 1, "{:?}", found[0].1);
    let message = &found[0].1[0].message;
    assert!(
        message.contains("scoped guards nothing") && message.contains("`nowhere/`"),
        "{message}"
    );
}

#[test]
fn a_rule_reads_only_the_files_its_scope_selects() {
    let files = || {
        vec![
            file("a/one.rs", "fn ok() {}\n"),
            file("a/one_tests.rs", "fn ok() {}\n"),
            file("a/skipped/two.rs", "fn ok() {}\n"),
            file("b/three.rs", "fn ok() {}\n"),
        ]
    };
    let read_by = |scope: Scope| -> Vec<String> {
        let rules = [SweepRule {
            name: "scoped",
            scope,
            check: SweepCheck::Text(flag_every_text),
        }];
        sweep(files(), &rules)
            .into_iter()
            .flat_map(|(_, violations)| violations.into_iter().map(|v| v.file))
            .collect()
    };
    let under_a = |files: Files| Scope {
        under: &["a/"],
        except: &["a/skipped/"],
        files,
    };
    assert_eq!(
        read_by(under_a(Files::All)),
        vec!["a/one.rs", "a/one_tests.rs"]
    );
    assert_eq!(read_by(under_a(Files::Production)), vec!["a/one.rs"]);
    assert_eq!(read_by(under_a(Files::Tests)), vec!["a/one_tests.rs"]);
    assert_eq!(read_by(Scope::TREE).len(), 4);
}

#[test]
fn an_except_prefix_that_matches_no_file_fails_its_rule() {
    let rules = [SweepRule {
        name: "scoped",
        scope: Scope {
            under: &["a/"],
            except: &["a/gone/"],
            files: Files::All,
        },
        check: SweepCheck::Trees(|_| Vec::new()),
    }];
    let found = sweep(vec![file("a/ok.rs", "fn ok() {}\n")], &rules);
    assert_eq!(found.len(), 1);
    assert_eq!(found[0].0, "scoped");
    let message = &found[0].1[0].message;
    assert!(
        message.contains("scoped guards nothing") && message.contains("`a/gone/`"),
        "{message}"
    );
}

#[test]
#[should_panic(expected = "1 violation(s) found for probe")]
fn assert_violations_fails_on_a_violation() {
    crate::assert_violations(
        &[Violation::new("src/probe.rs", 1, "one violation")],
        "probe",
    );
}
