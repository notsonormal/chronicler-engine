pub mod answer_words;
pub mod core_boundaries;
pub mod enums;
pub mod free_fn;
pub mod inherent_impl;
pub mod layers;
pub mod nesting;
pub mod screen;
pub mod sources;
pub mod structure;
pub mod style;
pub mod sweep;
pub mod test_hygiene;
pub mod walker_rows;
pub mod walkers;

#[allow(dead_code)]
#[path = "../../test_utils/screen_part_table.rs"]
mod screen_part_table;

pub use answer_words::*;
pub use core_boundaries::*;
pub use inherent_impl::*;
pub use enums::*;
pub use free_fn::*;
pub use layers::*;
pub use nesting::*;
pub use screen::*;
pub use sources::*;
pub use structure::*;
pub use style::*;
pub use sweep::*;
pub use test_hygiene::*;
pub use walker_rows::*;
pub use walkers::*;

#[cfg(test)]
mod answer_words_tests;

#[cfg(test)]
mod core_boundaries_tests;

#[cfg(test)]
mod inherent_impl_tests;

#[cfg(test)]
mod free_fn_tests;

#[cfg(test)]
mod screen_tests;

#[cfg(test)]
mod test_hygiene_tests;

#[cfg(test)]
mod sources_tests;

#[cfg(test)]
mod structure_tests;

#[cfg(test)]
mod registry_tests;

#[cfg(test)]
mod style_tests;

#[cfg(test)]
mod sweep_tests;

#[cfg(test)]
mod walker_tests;

/// A `src/` or `tests/` file, with the path relative to that tree.
pub struct SourceFile {
    pub path: String,
    pub content: String,
}

pub struct ParsedFile {
    pub path: String,
    pub content: String,
    pub ast: syn::File,
}

impl ParsedFile {
    pub fn parse(path: &str, content: &str) -> syn::Result<Self> {
        Ok(Self {
            path: path.to_string(),
            content: content.to_string(),
            ast: syn::parse_file(content)?,
        })
    }
}

pub fn parsed(path: &str, content: &str) -> ParsedFile {
    ParsedFile::parse(path, content)
        .unwrap_or_else(|error| panic!("the snippet for `{path}` does not parse: {error}"))
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Severity {
    Error,
    Warning,
}

#[derive(Debug)]
pub struct Violation {
    pub file: String,
    pub line: usize,
    pub message: String,
    pub severity: Severity,
}

impl Violation {
    pub fn error(file: &str, line: usize, message: impl Into<String>) -> Self {
        Self {
            file: file.to_string(),
            line,
            message: message.into(),
            severity: Severity::Error,
        }
    }

    pub fn warn(file: &str, line: usize, message: impl Into<String>) -> Self {
        Self {
            file: file.to_string(),
            line,
            message: message.into(),
            severity: Severity::Warning,
        }
    }

    pub fn severity_label(&self) -> &'static str {
        match self.severity {
            Severity::Error => "ERROR",
            Severity::Warning => "WARN",
        }
    }
}

pub(crate) fn discover_rs_files(root: &str) -> Vec<String> {
    walkdir::WalkDir::new(root)
        .into_iter()
        .filter_map(|e| e.ok())
        .filter(|e| e.file_type().is_file())
        .filter(|e| e.path().extension().map(|ext| ext == "rs").unwrap_or(false))
        .map(|e| e.path().to_string_lossy().to_string())
        .collect()
}

/// The `src/` tree as a snapshot: the walker entry points need every file at once.
pub(crate) fn src_snapshot() -> Vec<SourceFile> {
    tree_snapshot("src")
}

/// Snapshot with paths relative to `tests/`.
pub(crate) fn tests_snapshot() -> Vec<SourceFile> {
    tree_snapshot("tests")
}

fn tree_snapshot(root: &str) -> Vec<SourceFile> {
    let prefix = format!("{root}/");
    discover_rs_files(root)
        .into_iter()
        .map(|full| {
            let content = std::fs::read_to_string(&full).unwrap();
            let path = full.strip_prefix(&prefix).unwrap_or(&full).to_string();
            SourceFile { path, content }
        })
        .collect()
}

pub(crate) fn print_violations(violations: &[Violation]) {
    for v in violations {
        eprintln!(
            "{}:{} [{}] {}",
            v.file,
            v.line,
            v.severity_label(),
            v.message
        );
    }
}

pub(crate) fn assert_violations(violations: &[Violation], rule_name: &str) {
    if !violations.is_empty() {
        print_violations(violations);
        panic!(
            "{} violation(s) found for {}. See output above.",
            violations.len(),
            rule_name
        );
    }
}

/// The violation a path-limited guardrail reports when its scope matches no file:
/// a stale scope would otherwise pass by checking nothing.
fn dead_scope_violation(rule_name: &str, scope: &str) -> Violation {
    Violation::error(
        "src/",
        0,
        format!(
            "{rule_name}: the scope `{scope}` matches no file under `src/`, so this \
             path-limited guardrail guards nothing"
        ),
    )
}

#[test]
fn guardrails_sweep_src() {
    let rules = [
        SweepRule {
            name: "doc standards",
            scope: None,
            check: SweepCheck::Text(check_doc_standards),
        },
        SweepRule {
            name: "long comment run",
            scope: None,
            check: SweepCheck::Text(check_long_comment_runs),
        },
        SweepRule {
            name: "no task reference in a comment",
            scope: None,
            check: SweepCheck::Text(check_task_references),
        },
        SweepRule {
            name: "file length (src)",
            scope: None,
            check: SweepCheck::Text(check_file_length),
        },
        SweepRule {
            name: "WiredApp scope",
            scope: None,
            check: SweepCheck::Text(check_wiredapp_scope),
        },
        SweepRule {
            name: "HTTP storage leak",
            scope: None,
            check: SweepCheck::Text(check_http_storage_leak),
        },
        SweepRule {
            name: "synchronous core",
            scope: None,
            check: SweepCheck::Trees(check_synchronous_core),
        },
        SweepRule {
            name: "application files that import storage",
            scope: Some(APPLICATION_SCOPE),
            check: SweepCheck::Trees(check_application_storage_importers),
        },
        SweepRule {
            name: "server layer boundary",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Text(check_server_layer_boundaries),
        },
        SweepRule {
            name: "form fields urlencoded safety",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Tree(check_form_fields_urlencoded_safe),
        },
        SweepRule {
            name: "mod.rs purity",
            scope: None,
            check: SweepCheck::Tree(check_mod_purity),
        },
        SweepRule {
            name: "sleep has a reason (src)",
            scope: None,
            check: SweepCheck::Tree(|file| {
                if !file.path.ends_with("_tests.rs") {
                    return Vec::new();
                }
                check_sleep_has_reason(file)
            }),
        },
        SweepRule {
            name: "enum variant docs",
            scope: None,
            check: SweepCheck::Tree(check_enum_variant_docs),
        },
        SweepRule {
            name: "nesting depth (src)",
            scope: None,
            check: SweepCheck::Tree(check_nesting_depth),
        },
        SweepRule {
            name: "free fn location",
            scope: None,
            check: SweepCheck::Tree(check_free_fn_location),
        },
        SweepRule {
            name: "inherent impl locality",
            scope: None,
            check: SweepCheck::Trees(check_inherent_impl_locality),
        },
        SweepRule {
            name: "design-rule walker: banned name",
            scope: None,
            check: SweepCheck::Trees(|files| check_banned_name_rows(files, BANNED_NAME_ROWS)),
        },
        SweepRule {
            name: "design-rule walker: call site",
            scope: None,
            check: SweepCheck::Trees(|files| check_call_site_rows(files, CALL_SITE_ROWS)),
        },
        SweepRule {
            name: "design-rule walker: type check",
            scope: None,
            check: SweepCheck::Trees(|files| check_type_check_rows(files, TYPE_CHECK_ROWS)),
        },
        SweepRule {
            name: "design-rule walker: call count",
            scope: None,
            check: SweepCheck::Trees(|files| check_call_count_rows(files, CALL_COUNT_ROWS)),
        },
        SweepRule {
            name: "handlers steer no answer: no part retarget, no page refresh",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Texts(|files| {
                let names = PartNames::new(&shell_parts());
                files
                    .iter()
                    .filter(|file| file.path.starts_with(HTTP_ADAPTER_SCOPE))
                    .flat_map(|file| check_handler_headers(&file.path, &file.content, &names))
                    .collect()
            }),
        },
        SweepRule {
            name: "no template targets a part element or swaps one with outerHTML",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Texts(|files| {
                let names = PartNames::new(&shell_parts());
                template_sources_of(files)
                    .iter()
                    .flat_map(|(path, content)| check_template_targets(path, content, &names))
                    .collect()
            }),
        },
        SweepRule {
            name: "no template has hx-swap-oob",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Texts(|files| {
                template_sources_of(files)
                    .iter()
                    .flat_map(|(path, content)| check_no_out_of_band_swaps(path, content))
                    .collect()
            }),
        },
        SweepRule {
            name: "a literal with a draft control carries data-dialog-form or data-shell-form",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Texts(|files| {
                http_adapter_template_files_of(files)
                    .iter()
                    .filter(|(path, _)| {
                        !DRAFT_CONTROL_EXCEPTIONS
                            .iter()
                            .any(|row| row.path == path.as_str())
                    })
                    .flat_map(|(path, source)| {
                        check_draft_controls_only_in_dialog_forms(path, source)
                    })
                    .collect()
            }),
        },
        SweepRule {
            name: "a dialog fragment carries the id edit-dialog-title",
            scope: Some(HTTP_ADAPTER_SCOPE),
            check: SweepCheck::Texts(|files| {
                http_adapter_template_files_of(files)
                    .iter()
                    .flat_map(|(path, source)| check_dialog_fragments_carry_the_title(path, source))
                    .collect()
            }),
        },
    ];
    assert_sweep("src/", &sweep(src_snapshot(), &rules));
}

#[test]
fn guardrails_sweep_tests() {
    let rules = [
        SweepRule {
            name: "doc standards (tests)",
            scope: None,
            // `check_doc_standards` knows a file of `tests/` by that prefix.
            check: SweepCheck::Text(|path, content| {
                check_doc_standards(&format!("tests/{path}"), content)
            }),
        },
        SweepRule {
            name: "file length (tests)",
            scope: None,
            check: SweepCheck::Text(check_file_length),
        },
        SweepRule {
            name: "browser interactions use the htmx settle counter",
            scope: None,
            check: SweepCheck::Text(check_browser_interactions_use_htmx_settle),
        },
        SweepRule {
            name: "guardrail checks have a doc comment",
            scope: Some(GUARDRAIL_CHECKS_SCOPE),
            check: SweepCheck::Tree(check_guardrail_checks_documented),
        },
        SweepRule {
            name: "sleep has a reason (tests)",
            scope: None,
            check: SweepCheck::Tree(|file| {
                if file.path.starts_with("llm/") || file.path.starts_with("test_utils/") {
                    return Vec::new();
                }
                check_sleep_has_reason(file)
            }),
        },
    ];
    assert_sweep("tests/", &sweep(tests_snapshot(), &rules));
}

#[test]
fn guardrails_clippy_denies_have_rationales() {
    let path = "src/lib.rs";
    let source = std::fs::read_to_string(path).unwrap();
    assert_violations(
        &check_clippy_deny_rationales(path, &source),
        "every denied lint of src/lib.rs has a rationale",
    );
}

#[test]
fn a_dead_scope_names_the_guardrail_and_the_scope() {
    let violation = dead_scope_violation("server layer boundary", "nowhere/");
    assert!(
        violation.message.contains("server layer boundary")
            && violation.message.contains("nowhere/"),
        "{:?}",
        violation.message
    );
}

#[test]
fn guardrails_parts_in_shell() {
    let path = "assets/index.html";
    let content = std::fs::read_to_string(path).unwrap();
    let errors = check_parts_in_shell(path, &content);
    assert_violations(&errors, "parts in the dashboard shell");
}

#[test]
fn guardrails_part_table_matches_the_shell() {
    let table: Vec<ListedPart> = screen_part_table::PARTS
        .iter()
        .map(|part| ListedPart {
            selector: part.selector.to_string(),
            name: part.name.to_string(),
        })
        .collect();
    let path = "assets/index.html";
    let content = std::fs::read_to_string(path).unwrap();
    let errors = check_part_table_matches_shell(path, &content, &table);
    assert_violations(&errors, "the part table of the screen page tests");
}

#[test]
fn guardrails_shell_parts_match_the_server() {
    let server_parts: Vec<&str> =
        chronicler_engine::adapters::driving::http::screen::handlers::screen_part_names().collect();
    let path = "assets/index.html";
    let content = std::fs::read_to_string(path).unwrap();
    let errors = check_shell_parts_match_the_server(path, &content, &server_parts);
    assert_violations(
        &errors,
        "the parts of the shell are the parts the server renders",
    );
}

#[test]
fn guardrails_stub_answers_the_parts_of_the_server() {
    let server_parts: Vec<&str> =
        chronicler_engine::adapters::driving::http::screen::handlers::screen_part_names().collect();
    let path = "tests/test_utils/stub_server.rs";
    let source = std::fs::read_to_string(path).unwrap();
    let errors = check_stub_answers_the_parts_of_the_server(path, &source, &server_parts);
    assert_violations(
        &errors,
        "the stub answers the parts that the server renders",
    );
}

fn scripts_of_assets(wanted: impl Fn(&str) -> bool) -> Vec<(String, String)> {
    let mut scripts: Vec<(String, String)> = std::fs::read_dir("assets")
        .unwrap()
        .filter_map(|entry| entry.ok())
        .map(|entry| entry.path())
        .filter(|path| {
            path.file_name()
                .and_then(|name| name.to_str())
                .map(&wanted)
                .unwrap_or(false)
        })
        .map(|path| {
            let content = std::fs::read_to_string(&path).unwrap();
            (path.to_string_lossy().to_string(), content)
        })
        .collect();
    scripts.sort();
    assert!(!scripts.is_empty(), "no matching script found in assets/");
    scripts
}

fn dashboard_scripts() -> Vec<(String, String)> {
    scripts_of_assets(|name| name.starts_with("dashboard-") && name.ends_with(".js"))
}

fn first_party_scripts() -> Vec<(String, String)> {
    scripts_of_assets(|name| name.ends_with(".js") && !name.ends_with(".min.js"))
}

fn shell_parts() -> Vec<String> {
    part_element_names(&std::fs::read_to_string("assets/index.html").unwrap())
}

fn scripts_that_do_not_write_parts() -> Vec<(String, String)> {
    dashboard_scripts()
        .into_iter()
        .filter(|(path, _)| !path.ends_with("dashboard-screen.js"))
        .collect()
}

#[test]
fn guardrails_scripts_write_no_part() {
    let parts = shell_parts();
    let errors: Vec<Violation> = scripts_that_do_not_write_parts()
        .iter()
        .flat_map(|(path, script)| check_scripts_write_no_part(path, script, &parts))
        .collect();
    assert_violations(
        &errors,
        "dashboard scripts other than the screen script write no part element",
    );
}

#[test]
fn guardrails_scripts_listen_no_part_swaps() {
    let parts = shell_parts();
    let errors: Vec<Violation> = dashboard_scripts()
        .iter()
        .flat_map(|(path, script)| check_scripts_listen_no_part_swaps(path, script, &parts))
        .collect();
    assert_violations(
        &errors,
        "no dashboard script listens for the htmx swap of a part",
    );
}

/// A script that writes `disabled` on purpose, with the reason. A control inside a part is
/// re-rendered by the load that changes its state, so its state comes from the server. The
/// Game settings form is the exception: it lives in the edit dialog, outside every part, so a
/// run that starts or ends while the dialog is open reaches it only through a server-rendered
/// marker of the Games panel.
const WRITES_DISABLED_ALLOWED: &[(&str, &str)] = &[(
    "assets/dashboard-game-settings.js",
    "the Save of the open Game settings form follows the `data-run-held` marker of its Game",
)];

fn writes_disabled_allowed(path: &str) -> bool {
    WRITES_DISABLED_ALLOWED
        .iter()
        .any(|(allowed, _)| *allowed == path)
}

#[test]
fn guardrails_scripts_write_no_disabled() {
    let errors: Vec<Violation> = first_party_scripts()
        .iter()
        .filter(|(path, _)| !writes_disabled_allowed(path))
        .flat_map(|(path, script)| check_scripts_write_no_disabled(path, script))
        .collect();
    assert_violations(
        &errors,
        "no first-party script writes `disabled`: the server renders every control state",
    );
}

#[test]
fn guardrails_disabled_write_exceptions_are_used() {
    let scripts = first_party_scripts();
    let unused: Vec<&str> = WRITES_DISABLED_ALLOWED
        .iter()
        .filter(|(path, _)| {
            scripts
                .iter()
                .find(|(script_path, _)| script_path == path)
                .map(|(script_path, script)| {
                    check_scripts_write_no_disabled(script_path, script).is_empty()
                })
                .unwrap_or(true)
        })
        .map(|(path, _)| *path)
        .collect();
    assert!(
        unused.is_empty(),
        "these `WRITES_DISABLED_ALLOWED` entries name a script that writes no `disabled`: {unused:?}"
    );
}

#[test]
fn guardrails_scripts_fetch_only_the_screen_reads() {
    let errors: Vec<Violation> = dashboard_scripts()
        .iter()
        .flat_map(|(path, script)| check_scripts_fetch_only_the_screen_reads(path, script))
        .collect();
    assert_violations(
        &errors,
        "no dashboard script calls `fetch(` except the two reads of dashboard-screen.js",
    );
}

#[test]
fn guardrails_no_source_aborts_a_request_or_times_one_out() {
    let errors: Vec<Violation> = first_party_scripts()
        .iter()
        .chain(template_sources().iter())
        .flat_map(|(path, content)| check_no_abort_or_timeout_source(path, content))
        .collect();
    assert_violations(
        &errors,
        "no script or template aborts a request or times one out: status 0 reads as no answer",
    );
}

fn http_adapter_template_files_of(files: &[SourceFile]) -> Vec<(String, String)> {
    files
        .iter()
        .filter(|file| file.path.starts_with(HTTP_ADAPTER_SCOPE))
        .filter(|file| !file.path.ends_with("_tests.rs"))
        .map(|file| (file.path.clone(), file.content.clone()))
        .collect()
}

fn http_adapter_template_files() -> Vec<(String, String)> {
    http_adapter_template_files_of(&src_snapshot())
}

fn template_sources_of(files: &[SourceFile]) -> Vec<(String, String)> {
    let mut sources = http_adapter_template_files_of(files);
    sources.push((
        "assets/index.html".to_string(),
        std::fs::read_to_string("assets/index.html").unwrap(),
    ));
    sources
}

fn template_sources() -> Vec<(String, String)> {
    template_sources_of(&src_snapshot())
}

#[test]
fn guardrails_draft_control_exceptions_are_used() {
    let errors = check_draft_control_exceptions_are_used(
        &http_adapter_template_files(),
        DRAFT_CONTROL_EXCEPTIONS,
    );
    assert_violations(
        &errors,
        "every draft-control exception names a file that needs it",
    );
}

fn routes_with_words() -> Vec<&'static str> {
    chronicler_engine::adapters::driving::http::utils::answer_words::ANSWER_WORDS
        .iter()
        .map(|row| row.route)
        .collect()
}

#[test]
fn guardrails_post_routes_have_words() {
    let path = "src/adapters/driving/http/builders/router.rs";
    let source = std::fs::read_to_string(path).unwrap();
    let errors = check_post_routes_have_words(path, &source, &routes_with_words());
    assert_violations(&errors, "every post route has a row in the words table");
}

#[test]
fn guardrails_post_handlers_can_answer_an_error() {
    let path = "src/adapters/driving/http/builders/router.rs";
    let source = std::fs::read_to_string(path).unwrap();
    let http_sources = template_sources();
    let errors =
        check_post_handlers_can_answer_an_error(path, &source, &http_sources, HTML_ANSWER_ALLOWED);
    assert_violations(&errors, "no post handler returns a plain Html<String>");
}

#[test]
fn guardrails_words_rows_are_router_routes() {
    let router = std::fs::read_to_string("src/adapters/driving/http/builders/router.rs").unwrap();
    let words_path = "src/adapters/driving/http/utils/answer_words.rs";
    let words = std::fs::read_to_string(words_path).unwrap();
    let errors = check_words_rows_are_router_routes(&router, words_path, &words);
    assert_violations(
        &errors,
        "every row of the words table is a route of the router",
    );
}

#[test]
fn guardrails_request_paths_have_words() {
    let rows = routes_with_words();
    let errors: Vec<Violation> = template_sources()
        .iter()
        .flat_map(|(path, content)| check_request_paths_have_words(path, content, &rows))
        .collect();
    assert_violations(
        &errors,
        "every hx-get and hx-post path of a template matches a row of the words table",
    );
}
