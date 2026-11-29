//! Architecture guardrail test using arch-lint. It fails the build on any violation defined in `arch-lint.toml`. Run it with `cargo nextest run --test architecture`.
// The test builds the `Analyzer` itself instead of calling `arch_lint::check!()`. The macro always
// takes the project root as the analyzer root, so it ignores `analyzer.root` of the config and
// searches `target/` and `tmp/` too. Here the root is `src/`, as `analyzer.root` of the config says.

use std::path::{Component, Path};

use arch_lint::declarative::load_rules_from_toml;
use arch_lint::rules::Preset;
use arch_lint::{Analyzer, Config, Severity};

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

#[test]
fn arch_lint_check() {
    let project_root = Path::new(env!("CARGO_MANIFEST_DIR"));
    let config_text = std::fs::read_to_string(project_root.join(CONFIG_FILE))
        .unwrap_or_else(|error| panic!("cannot read {CONFIG_FILE}: {error}"));
    let config = Config::parse(&config_text)
        .unwrap_or_else(|error| panic!("cannot parse {CONFIG_FILE}: {error}"));
    let analyzed_root = config.analyzer.root.clone();
    let root_prefix = scope_path_prefix(&analyzed_root);
    let fail_on = fail_on_severity(&config);
    let preset = preset_from_config(&config);
    let layer_rules = load_rules_from_toml(&scope_patterns_for_both_path_forms(
        &config_text,
        &root_prefix,
    ))
    .unwrap_or_else(|error| panic!("declarative config error in {CONFIG_FILE}: {error}"));

    let mut builder = Analyzer::builder()
        .root(project_root.join(&analyzed_root))
        .config(config);
    for rule in preset.rules().into_iter().chain(layer_rules) {
        builder = builder.rule_box(rule);
    }
    let analyzer = builder
        .build()
        .unwrap_or_else(|error| panic!("arch-lint: cannot build the analyzer: {error}"));
    let result = analyzer
        .analyze()
        .unwrap_or_else(|error| panic!("arch-lint: analysis failed: {error}"));

    assert!(
        result.files_checked > 0,
        "arch-lint checked no file under `{}`, so no layer rule ran",
        analyzed_root.display()
    );
    if result.has_violations_at(fail_on) {
        panic!("{}", result.format_test_report(fail_on));
    }
}
