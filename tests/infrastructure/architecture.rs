// The test builds the `Analyzer` itself instead of calling `arch_lint::check!()`. The macro always
// takes the project root as the analyzer root, so it ignores `analyzer.root` of the config and
// searches `target/` and `tmp/` too. Here the root is `src/`, as `analyzer.root` of the config says.

use std::path::{Component, Path};

use arch_lint::declarative::load_rules_from_toml;
use arch_lint::rules::Preset;
use arch_lint::{Analyzer, Config, LintResult, Severity};

const CONFIG_FILE: &str = "arch-lint.toml";

/// A scope pattern names files by the path from the project root (`src/domain/**`). The analyzer
/// computes the path of a file from its root, so with the root `src/` a file of the model scope has
/// the path `domain/model/x.rs`. The import side of a layer rule still resolves `crate::domain::x`
/// to `src/domain/x.rs`. Each pattern therefore also gets its form without `src/`, so both sides
/// of a rule match.
///
/// This mirrors the way arch-lint 0.4.3 resolves scopes (`resolve_target_scopes`). Check it again on
/// a crate upgrade.
fn scope_patterns_for_both_path_forms(config_text: &str, prefix: &str) -> String {
    let mut document: toml::Table = config_text
        .parse()
        .unwrap_or_else(|error| panic!("{CONFIG_FILE} is not valid TOML: {error}"));
    assert_no_inline_file_patterns(&document);
    let scopes = document
        .get_mut("scopes")
        .and_then(toml::Value::as_array_mut)
        .unwrap_or_else(|| panic!("{CONFIG_FILE} has no [[scopes]]"));
    for scope in scopes {
        let paths = scope
            .get_mut("paths")
            .and_then(toml::Value::as_array_mut)
            .unwrap_or_else(|| panic!("a scope of {CONFIG_FILE} has no `paths`"));
        let without_prefix: Vec<toml::Value> = paths
            .iter()
            .map(|path| {
                let path = path
                    .as_str()
                    .unwrap_or_else(|| panic!("a scope path of {CONFIG_FILE} is not a string"));
                path.strip_prefix(prefix).unwrap_or_else(|| {
                    panic!(
                        "scope path `{path}` of {CONFIG_FILE} must start with `{prefix}`. \
                         Only that form gets its second form without the prefix, so a path \
                         without it would make the layer rules that use the scope stop firing"
                    )
                })
            })
            .map(|path| toml::Value::String(path.to_owned()))
            .collect();
        paths.extend(without_prefix);
    }
    toml::to_string(&document).unwrap_or_else(|error| panic!("cannot write the config: {error}"))
}

/// Only the paths of `[[scopes]]` get the second path form. A rule with its own `files` list would
/// keep the form with the prefix and stop matching.
fn assert_no_inline_file_patterns(document: &toml::Table) {
    for section in ["restrict-use", "require-use"] {
        let has_inline_files = document
            .get(section)
            .and_then(toml::Value::as_array)
            .is_some_and(|rules| rules.iter().any(|rule| rule.get("files").is_some()));
        assert!(
            !has_inline_files,
            "[[{section}]] of {CONFIG_FILE} uses a `files` key. Name a `[[scopes]]` entry with \
             `scope` instead, because only scope paths get the second path form that the analyzer \
             root needs, and a `files` pattern would silently stop matching"
        );
    }
}

/// The preset and `fail_on` mirror `resolve_preset` and `resolve_fail_on` of arch-lint 0.4.3. Check
/// them again on a crate upgrade.
fn preset_from_config(config: &Config) -> Preset {
    match config.preset.as_deref().unwrap_or("recommended") {
        "recommended" => Preset::Recommended,
        "strict" => Preset::Strict,
        "minimal" => Preset::Minimal,
        other => panic!(
            "{CONFIG_FILE}: unknown preset `{other}`. Valid presets: recommended, strict, minimal"
        ),
    }
}

/// The scope paths name files from the project root, so the prefix is the analyzer root with a
/// slash (`src/`).
fn scope_path_prefix(analyzed_root: &Path) -> String {
    assert!(
        analyzed_root.is_relative(),
        "`analyzer.root` of {CONFIG_FILE} must be a path inside the project"
    );
    let parts: Vec<_> = analyzed_root
        .components()
        .filter_map(|part| match part {
            Component::Normal(name) => name.to_str(),
            _ => None,
        })
        .collect();
    assert!(
        !parts.is_empty(),
        "`analyzer.root` of {CONFIG_FILE} must be a folder below the project root, such as `./src`"
    );
    format!("{}/", parts.join("/"))
}

fn fail_on_severity(config: &Config) -> Severity {
    match config.fail_on.as_deref().unwrap_or("error") {
        "error" => Severity::Error,
        "warning" => Severity::Warning,
        "info" => Severity::Info,
        other => {
            panic!("{CONFIG_FILE}: unknown fail_on `{other}`. Valid values: error, warning, info")
        }
    }
}

fn project_config_text() -> String {
    let project_root = Path::new(env!("CARGO_MANIFEST_DIR"));
    std::fs::read_to_string(project_root.join(CONFIG_FILE))
        .unwrap_or_else(|error| panic!("cannot read {CONFIG_FILE}: {error}"))
}

/// Runs the rules of `config_text` over the `analyzer.root` folder of `project_root`, and returns
/// the parsed config with the result.
fn analyze(project_root: &Path, config_text: &str) -> (LintResult, Severity, Config) {
    let config = Config::parse(config_text)
        .unwrap_or_else(|error| panic!("cannot parse {CONFIG_FILE}: {error}"));
    let analyzed_root = config.analyzer.root.clone();
    let root_prefix = scope_path_prefix(&analyzed_root);
    let fail_on = fail_on_severity(&config);
    let preset = preset_from_config(&config);
    let layer_rules = load_rules_from_toml(&scope_patterns_for_both_path_forms(
        config_text,
        &root_prefix,
    ))
    .unwrap_or_else(|error| panic!("declarative config error in {CONFIG_FILE}: {error}"));

    let mut builder = Analyzer::builder()
        .root(project_root.join(&analyzed_root))
        .config(config.clone());
    for rule in preset.rules().into_iter().chain(layer_rules) {
        builder = builder.rule_box(rule);
    }
    let analyzer = builder
        .build()
        .unwrap_or_else(|error| panic!("arch-lint: cannot build the analyzer: {error}"));
    let result = analyzer
        .analyze()
        .unwrap_or_else(|error| panic!("arch-lint: analysis failed: {error}"));
    (result, fail_on, config)
}

#[test]
fn arch_lint_check() {
    let project_root = Path::new(env!("CARGO_MANIFEST_DIR"));
    let (result, fail_on, config) = analyze(project_root, &project_config_text());

    assert_eq!(
        config.analyzer.root,
        Path::new("./src"),
        "`analyzer.root` of {CONFIG_FILE} must be `./src`: the layer rules name the files of \
         `src/`, and a wider root also scans `target/` and `tmp/`"
    );
    assert!(
        config
            .analyzer
            .exclude
            .iter()
            .any(|glob| glob == "**/*_tests.rs"),
        "`analyzer.exclude` of {CONFIG_FILE} must hold `**/*_tests.rs`: arch-lint 0.4.3 cannot \
         distinguish a test fake (e.g. Storage::new_in_memory()) from a production leak"
    );
    assert!(
        result.files_checked > 0,
        "arch-lint checked no file under `{}`, so no layer rule ran",
        config.analyzer.root.display()
    );
    if result.has_violations_at(fail_on) {
        panic!("{}", result.format_test_report(fail_on));
    }
}

/// The imports of the model probe file, each with the rule or the denied scope that must flag
/// it. They cover each crate that `model-has-no-runtime-or-io` denies, a bare `use tokio;` for
/// its `**` pattern, and the denied scopes `driven-llm`, `driven-text-check`, `bootstrap` and
/// `test-support` of the model rule. The scopes `server`, `narrative`, `application`, `storage`
/// and `storage-models` have no probe line. The line of each import is its index in this list
/// plus one.
const IMPURE_MODEL_IMPORTS: &[(&str, &str)] = &[
    ("use tokio::sync::Mutex;", "model-has-no-runtime-or-io"),
    ("use tokio;", "model-has-no-runtime-or-io"),
    ("use axum::Router;", "model-has-no-runtime-or-io"),
    ("use std::fs::read_to_string;", "model-has-no-runtime-or-io"),
    ("use std::net::TcpStream;", "model-has-no-runtime-or-io"),
    ("use reqwest::Client;", "model-has-no-runtime-or-io"),
    ("use rusqlite::Connection;", "model-has-no-runtime-or-io"),
    (
        "use crate::adapters::driven::llm::providers::LlmProbe;",
        "driven-llm",
    ),
    (
        "use crate::adapters::driven::text_check::TextCheckProbe;",
        "driven-text-check",
    ),
    ("use crate::bootstrap::wiring::WiringProbe;", "bootstrap"),
    (
        "use crate::test_support::fixtures::FixtureProbe;",
        "test-support",
    ),
];

/// The imports of the application probe file, each with the adapter scope that the application
/// rule denies. The line of each import is its index in this list plus one.
const APPLICATION_ADAPTER_IMPORTS: &[(&str, &str)] = &[
    (
        "use crate::adapters::driven::llm::providers::LlmProbe;",
        "driven-llm",
    ),
    (
        "use crate::adapters::driven::text_check::TextCheckProbe;",
        "driven-text-check",
    ),
];

fn write_probe(project: &Path, folder: &str, lines: &[&str]) {
    let folder = project.join(folder);
    std::fs::create_dir_all(&folder).unwrap();
    std::fs::write(folder.join("probe.rs"), lines.join("\n") + "\n").unwrap();
}

#[test]
fn arch_lint_flags_each_impure_import_of_a_model_file() {
    let project = tempfile::tempdir().unwrap();
    let mut source: Vec<&str> = IMPURE_MODEL_IMPORTS.iter().map(|(line, _)| *line).collect();
    source.push("use std::sync::Mutex as AllowedMutex;");
    write_probe(project.path(), "src/domain/model", &source);

    let (result, fail_on, _) = analyze(project.path(), &project_config_text());

    for (index, (import, expected)) in IMPURE_MODEL_IMPORTS.iter().enumerate() {
        let line = index + 1;
        let flagged = result.violations.iter().any(|violation| {
            violation.location.line == line
                && violation.severity >= fail_on
                && (violation.rule == *expected
                    || violation.message.contains(&format!("scope `{expected}`")))
        });
        assert!(
            flagged,
            "`{import}` in a model file must fail `{expected}`; got {:#?}",
            result.violations
        );
    }
    let allowed_line = IMPURE_MODEL_IMPORTS.len() + 1;
    assert!(
        result
            .violations
            .iter()
            .all(|violation| violation.location.line != allowed_line),
        "`std::sync` is allowed in a model file; got {:#?}",
        result.violations
    );
}

/// Each import goes on its own line, so the line of a violation names its import.
fn assert_each_import_fails_deny_rule(folder: &str, from_scope: &str, imports: &[(&str, &str)]) {
    let project = tempfile::tempdir().unwrap();
    let source: Vec<&str> = imports.iter().map(|(line, _)| *line).collect();
    write_probe(project.path(), folder, &source);

    let (result, fail_on, _) = analyze(project.path(), &project_config_text());

    for (index, (import, denied_scope)) in imports.iter().enumerate() {
        let line = index + 1;
        let expected = format!("scope `{from_scope}` \u{2192} scope `{denied_scope}`");
        let flagged = result.violations.iter().any(|violation| {
            violation.location.line == line
                && violation.severity >= fail_on
                && violation.message.contains(&expected)
        });
        assert!(
            flagged,
            "`{import}` in a `{from_scope}` file must fail its rule ({expected}); got {:#?}",
            result.violations
        );
    }
}

#[test]
fn arch_lint_flags_each_adapter_import_of_an_application_file() {
    assert_each_import_fails_deny_rule(
        "src/application",
        "application",
        APPLICATION_ADAPTER_IMPORTS,
    );
}

#[test]
fn arch_lint_flags_a_text_check_adapter_import_of_an_http_file() {
    assert_each_import_fails_deny_rule(
        "src/adapters/driving/http",
        "server",
        &[(
            "use crate::adapters::driven::text_check::TextCheckProbe;",
            "driven-text-check",
        )],
    );
}
