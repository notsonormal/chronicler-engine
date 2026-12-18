use std::path::Path;
use std::sync::LazyLock;

pub mod answer_words;
pub mod core_boundaries;
pub mod dashboard_copies;
pub mod enums;
pub mod free_fn;
pub mod inherent_impl;
pub mod layers;
pub mod model_markers;
pub mod nesting;
pub mod screen;
pub mod sources;
pub mod storage_rows;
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
pub use dashboard_copies::*;
pub use inherent_impl::*;
pub use enums::*;
pub use free_fn::*;
pub use layers::*;
pub use model_markers::*;
pub use nesting::*;
pub use screen::*;
pub use sources::*;
pub use storage_rows::*;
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
mod dashboard_copies_tests;

#[cfg(test)]
mod inherent_impl_tests;

#[cfg(test)]
mod free_fn_tests;

#[cfg(test)]
mod model_markers_tests;

#[cfg(test)]
mod screen_tests;

#[cfg(test)]
mod test_hygiene_tests;

#[cfg(test)]
mod sources_tests;

#[cfg(test)]
mod storage_rows_tests;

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

/// The path is relative to its own tree.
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

#[cfg(test)]
pub fn refs<T>(items: &[T]) -> Vec<&T> {
    items.iter().collect()
}

pub fn parsed(path: &str, content: &str) -> ParsedFile {
    ParsedFile::parse(path, content)
        .unwrap_or_else(|error| panic!("the snippet for `{path}` does not parse: {error}"))
}

#[derive(Debug)]
pub struct Violation {
    pub file: String,
    pub line: usize,
    pub message: String,
}

impl Violation {
    pub fn new(file: &str, line: usize, message: impl Into<String>) -> Self {
        Self {
            file: file.to_string(),
            line,
            message: message.into(),
        }
    }
}

pub(crate) fn line_of(content: &str, offset: usize) -> usize {
    content[..offset].matches('\n').count() + 1
}

pub(crate) fn guards_nothing(file: &str, guardrail: &str, because: impl Into<String>) -> Violation {
    Violation::new(
        file,
        0,
        format!(
            "{guardrail} guards nothing: {}. Point it at the code it guards, or remove it.",
            because.into()
        ),
    )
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

pub(crate) fn src_snapshot() -> Vec<SourceFile> {
    tree_snapshot("src")
}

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
        eprintln!("{}:{} {}", v.file, v.line, v.message);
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

static SHELL_PART_NAMES: LazyLock<PartNames> = LazyLock::new(|| PartNames::new(&shell_parts()));

const HTTP_ADAPTER_PRODUCTION: Scope = Scope {
    under: &[HTTP_ADAPTER_SCOPE],
    files: Files::Production,
    ..Scope::TREE
};

#[test]
fn guardrails_sweep_src() {
    let rules = [
        SweepRule {
            name: "doc standards",
            scope: Scope::TREE,
            check: SweepCheck::Text(check_doc_standards),
        },
        SweepRule {
            name: "long comment run",
            scope: Scope::TREE,
            check: SweepCheck::Text(check_long_comment_runs),
        },
        SweepRule {
            name: "no task reference in a comment",
            scope: Scope::TREE,
            check: SweepCheck::Text(check_task_references),
        },
        SweepRule {
            name: "file length (src)",
            scope: Scope::TREE,
            check: SweepCheck::Text(check_file_length),
        },
        SweepRule {
            name: "WiredApp scope",
            scope: Scope {
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Text(check_wiredapp_scope),
        },
        SweepRule {
            name: "HTTP storage leak",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(check_http_storage_leak),
        },
        SweepRule {
            name: "synchronous core",
            scope: Scope {
                under: SYNCHRONOUS_CORE_SCOPES,
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Trees(check_synchronous_core),
        },
        SweepRule {
            name: "application files that import storage",
            scope: Scope {
                under: &[APPLICATION_SCOPE],
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Trees(check_application_storage_importers),
        },
        SweepRule {
            name: "test support writes through the storage API",
            scope: Scope {
                under: &["test_support/"],
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Text(check_test_support_writes_through_storage),
        },
        SweepRule {
            name: "stored JSON is read by `Json<T>`",
            scope: Scope {
                under: &[STORAGE_SCOPE],
                except: &[
                    "adapters/driven/storage/utils/json_column.rs",
                    "adapters/driven/storage/utils/built_in_default_seeds.rs",
                ],
                files: Files::Production,
            },
            check: SweepCheck::Text(check_stored_json_is_read_by_json_column),
        },
        SweepRule {
            name: "HTTP reads are not swallowed",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Tree(check_http_reads_are_not_swallowed),
        },
        SweepRule {
            name: "option values come from a view",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(check_option_values_come_from_a_view),
        },
        SweepRule {
            name: "server layer boundary",
            scope: Scope {
                under: &[HTTP_ADAPTER_SCOPE],
                ..Scope::TREE
            },
            check: SweepCheck::Text(check_server_layer_boundaries),
        },
        SweepRule {
            name: "form fields urlencoded safety",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Tree(check_form_fields_urlencoded_safe),
        },
        SweepRule {
            name: "mod.rs purity",
            scope: Scope::TREE,
            check: SweepCheck::Tree(check_mod_purity),
        },
        SweepRule {
            name: "sleep has a reason (src)",
            scope: Scope {
                files: Files::Tests,
                ..Scope::TREE
            },
            check: SweepCheck::Text(check_sleep_has_reason),
        },
        SweepRule {
            name: "enum variant docs",
            scope: Scope::TREE,
            check: SweepCheck::Tree(check_enum_variant_docs),
        },
        SweepRule {
            name: "nesting depth (src)",
            scope: Scope::TREE,
            check: SweepCheck::Tree(check_nesting_depth),
        },
        SweepRule {
            name: "free fn location",
            scope: Scope {
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Tree(check_free_fn_location),
        },
        SweepRule {
            name: "inherent impl locality",
            scope: Scope {
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Trees(check_inherent_impl_locality),
        },
        SweepRule {
            name: "design-rule walker: banned name",
            scope: Scope::TREE,
            check: SweepCheck::Trees(|files| check_banned_name_rows(files, BANNED_NAME_ROWS)),
        },
        SweepRule {
            name: "design-rule walker: call site",
            scope: Scope::TREE,
            check: SweepCheck::Trees(|files| check_call_site_rows(files, CALL_SITE_ROWS)),
        },
        SweepRule {
            name: "design rule 7: a Job step passes ids, not records",
            scope: Scope {
                under: &[JOB_FILE],
                ..Scope::TREE
            },
            check: SweepCheck::Tree(check_job_passes_ids_not_records),
        },
        SweepRule {
            name: "design rule 8: a Job Step reaches at most one model Role",
            scope: Scope {
                under: &[JOB_FILE],
                ..Scope::TREE
            },
            check: SweepCheck::Tree(check_each_job_step_reaches_one_role),
        },
        SweepRule {
            name: "design rule 18: the writer holds the guard once",
            scope: Scope {
                under: &[WRITER_FILE],
                ..Scope::TREE
            },
            check: SweepCheck::Tree(check_writer_holds_the_guard_once),
        },
        SweepRule {
            name: "handlers steer no answer: no part retarget, no page refresh",
            scope: Scope {
                under: &[HTTP_ADAPTER_SCOPE],
                ..Scope::TREE
            },
            check: SweepCheck::Text(|path, source| {
                check_handler_headers(path, source, &SHELL_PART_NAMES)
            }),
        },
        SweepRule {
            name: "no template targets a part element or swaps one with outerHTML",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(|path, source| {
                check_template_targets(path, source, &SHELL_PART_NAMES)
            }),
        },
        SweepRule {
            name: "no template has hx-swap-oob",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(check_no_out_of_band_swaps),
        },
        SweepRule {
            name: "a literal with a draft control carries data-dialog-form or data-shell-form",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(|path, source| {
                if DRAFT_CONTROL_EXCEPTIONS.iter().any(|row| row.path == path) {
                    return Vec::new();
                }
                check_draft_controls_only_in_dialog_forms(path, source)
            }),
        },
        SweepRule {
            name: "a dialog fragment carries the id edit-dialog-title",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(check_dialog_fragments_carry_the_title),
        },
        SweepRule {
            name: "only the model adapter names a chat-template marker",
            scope: Scope {
                except: &[MODEL_ADAPTER],
                files: Files::Production,
                ..Scope::TREE
            },
            check: SweepCheck::Text(check_names_no_chat_template_marker),
        },
        SweepRule {
            name: "no HTTP production file writes an ad-hoc not-found string",
            scope: HTTP_ADAPTER_PRODUCTION,
            check: SweepCheck::Text(check_http_answers_no_ad_hoc_not_found),
        },
    ];
    assert_sweep("src/", &sweep(src_snapshot(), &rules));
}

#[test]
fn guardrails_sweep_tests() {
    let rules = [
        SweepRule {
            name: "doc standards (tests)",
            scope: Scope::TREE,
            // `check_doc_standards` knows a file of `tests/` by that prefix.
            check: SweepCheck::Text(|path, content| {
                check_doc_standards(&format!("tests/{path}"), content)
            }),
        },
        SweepRule {
            name: "file length (tests)",
            scope: Scope::TREE,
            check: SweepCheck::Text(check_file_length),
        },
        SweepRule {
            name: "browser interactions use the htmx settle counter",
            // The path scope cannot be escaped by renaming a runner.
            scope: Scope {
                under: &["browser/"],
                except: &["browser/stub/"],
                files: Files::All,
            },
            check: SweepCheck::Text(check_browser_interactions_use_htmx_settle),
        },
        SweepRule {
            name: "guardrail checks have a doc comment",
            scope: Scope {
                under: &[GUARDRAIL_CHECKS_SCOPE],
                except: &[GUARDRAIL_REGISTRY],
                files: Files::Production,
            },
            check: SweepCheck::Tree(check_guardrail_checks_documented),
        },
        SweepRule {
            name: "sleep has a reason (tests)",
            scope: Scope {
                except: &["llm/", "test_utils/"],
                ..Scope::TREE
            },
            check: SweepCheck::Text(check_sleep_has_reason),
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
fn guardrails_parts_in_shell() {
    let path = "assets/index.html";
    let content = std::fs::read_to_string(path).unwrap();
    let mut errors = check_parts_in_shell(path, &content);
    errors.extend(check_template_targets(path, &content, &SHELL_PART_NAMES));
    errors.extend(check_no_out_of_band_swaps(path, &content));
    assert_violations(
        &errors,
        "parts in the dashboard shell: no target names a part, no out-of-band swap",
    );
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
    let errors: Vec<Violation> = scripts_that_do_not_write_parts()
        .iter()
        .flat_map(|(path, script)| check_scripts_write_no_part(path, script, &SHELL_PART_NAMES))
        .collect();
    assert_violations(
        &errors,
        "dashboard scripts other than the screen script write no part element",
    );
}

#[test]
fn guardrails_slash_palette_offers_only_engine_commands() {
    let path = "assets/dashboard-slash-menu.js";
    let script = std::fs::read_to_string(path).unwrap();
    let errors = check_slash_commands_are_engine_commands(path, &script, |command| {
        chronicler_engine::domain::model::action::Action::parse(command).is_engine_command()
    });
    assert_violations(&errors, "the slash palette offers only engine commands");
}

#[test]
fn guardrails_disclosure_template_matches_the_server() {
    use chronicler_engine::adapters::driving::http::utils::error::{error_disclosure, raw_error_detail};
    let path = "assets/index.html";
    let content = std::fs::read_to_string(path).unwrap();
    let server = error_disclosure("popover", "line", &raw_error_detail("raw"));
    let errors = check_disclosure_template_matches_the_server(path, &content, &server);
    assert_violations(
        &errors,
        "the shell template of the error disclosure has the markup of the server",
    );
}

#[test]
fn guardrails_scripts_build_no_disclosure_markup() {
    let errors: Vec<Violation> = dashboard_scripts()
        .iter()
        .flat_map(|(path, script)| check_scripts_build_no_disclosure_markup(path, script))
        .collect();
    assert_violations(
        &errors,
        "no dashboard script writes the markup of the error disclosure",
    );
}

#[test]
fn guardrails_scripts_listen_no_part_swaps() {
    let errors: Vec<Violation> = dashboard_scripts()
        .iter()
        .flat_map(|(path, script)| {
            check_scripts_listen_no_part_swaps(path, script, &SHELL_PART_NAMES)
        })
        .collect();
    assert_violations(
        &errors,
        "no dashboard script listens for the htmx swap of a part",
    );
}

const WRITES_DISABLED_ALLOWED: &[(&str, &str)] = &[(
    "assets/dashboard-game-settings.js",
    "the Save of the open Game settings form follows `data-settings-held`, and the New Game form follows whether the chosen World has a Persona",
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
    let unused: Vec<Violation> = WRITES_DISABLED_ALLOWED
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
        .map(|(path, reason)| {
            guards_nothing(
                path,
                "the `WRITES_DISABLED_ALLOWED` entry",
                format!("its script writes no `disabled`. Its reason was: {reason}"),
            )
        })
        .collect();
    assert_violations(&unused, "every `WRITES_DISABLED_ALLOWED` entry is used");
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

fn http_adapter_template_files() -> Vec<(String, String)> {
    src_snapshot()
        .into_iter()
        .filter(|file| HTTP_ADAPTER_PRODUCTION.selects(&file.path))
        .map(|file| (file.path, file.content))
        .collect()
}

fn template_sources() -> Vec<(String, String)> {
    let mut sources = http_adapter_template_files();
    sources.push((
        "assets/index.html".to_string(),
        std::fs::read_to_string("assets/index.html").unwrap(),
    ));
    sources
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

/// Every `PATH_EXEMPT_PATHS` entry grandfathers one existing file, so a stale
/// path would exempt a future file at that path without review.
#[test]
fn guardrails_free_fn_exempt_paths_exist() {
    let missing: Vec<&str> = PATH_EXEMPT_PATHS
        .iter()
        .filter(|path| !Path::new("src").join(path).is_file())
        .copied()
        .collect();
    assert!(
        missing.is_empty(),
        "`PATH_EXEMPT_PATHS` in tests/infrastructure/guardrails/free_fn.rs names no file under `src/`: {missing:?}"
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
