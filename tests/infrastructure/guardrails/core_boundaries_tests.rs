use crate::core_boundaries::*;
use crate::ParsedFile;

const FIXTURE_ASYNC_ALLOWED: &[AllowedFile] = &[AllowedFile {
    path: "application/fixture/awaits.rs",
    reason: "the fixture reason of the async entry",
}];

/// One synchronous file in each folder of the synchronous core, so no scope is dead.
fn synchronous_core_with(extra: &[(&str, &str)]) -> Vec<ParsedFile> {
    let mut files = vec![
        crate::parsed("application/sync_service.rs", "fn plain() {}\n"),
        crate::parsed("domain/model/plain.rs", "fn plain() {}\n"),
        crate::parsed("adapters/driven/storage/plain.rs", "fn plain() {}\n"),
    ];
    files.extend(
        extra
            .iter()
            .map(|(path, content)| crate::parsed(path, content)),
    );
    files
}

const ALLOWED_ASYNC_PROBE: (&str, &str) = (
    "application/fixture/awaits.rs",
    "async fn wait(handle: Handle) { handle.await; }\n",
);

#[test]
fn check_synchronous_core_catches_async_fn_await_and_async_block() {
    let violations = check_synchronous_core_with(
        &synchronous_core_with(&[
            ALLOWED_ASYNC_PROBE,
            (
                "application/pipeline/probe.rs",
                "async fn run(task: Task) {\n    task.await;\n}\nfn spawn() { let _f = async {}; }\n",
            ),
            (
                "domain/model/probe.rs",
                "fn make() { let _c = async || 1; }\n",
            ),
            (
                "adapters/driven/storage/probe.rs",
                "impl Storage {\n    async fn read(&self) {}\n}\n",
            ),
        ]),
        FIXTURE_ASYNC_ALLOWED,
    );
    let found: Vec<(&str, usize)> = violations
        .iter()
        .map(|violation| (violation.file.as_str(), violation.line))
        .collect();
    assert_eq!(
        found,
        vec![
            ("application/pipeline/probe.rs", 1),
            ("application/pipeline/probe.rs", 2),
            ("application/pipeline/probe.rs", 4),
            ("domain/model/probe.rs", 1),
            ("adapters/driven/storage/probe.rs", 2),
        ],
        "{violations:?}"
    );
    assert_eq!(
        violations[0].message,
        "`async fn` in the synchronous core (`application/`, `domain/`, \
         `adapters/driven/storage/`): make the code synchronous and let the HTTP handler run it \
         on the blocking pool with `spawn_blocking`. If the file truly needs async, add it to \
         `ASYNC_ALLOWED` in `tests/infrastructure/guardrails/core_boundaries.rs` with its reason"
    );
}

#[test]
fn check_synchronous_core_allows_the_listed_file_tests_and_other_folders() {
    let violations = check_synchronous_core_with(
        &synchronous_core_with(&[
            ALLOWED_ASYNC_PROBE,
            (
                "application/pipeline/job_tests.rs",
                "async fn probe(task: Task) { task.await; }\n",
            ),
            (
                "adapters/driving/http/handlers.rs",
                "async fn handler(task: Task) { task.await; }\n",
            ),
            (
                "adapters/driven/llm/client.rs",
                "async fn call(task: Task) { task.await; }\n",
            ),
        ]),
        FIXTURE_ASYNC_ALLOWED,
    );
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn check_synchronous_core_catches_an_unused_allowlist_entry() {
    let violations = check_synchronous_core_with(
        &synchronous_core_with(&[("application/fixture/awaits.rs", "fn wait() {}\n")]),
        FIXTURE_ASYNC_ALLOWED,
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].file, "application/fixture/awaits.rs");
    assert_eq!(
        violations[0].message,
        "this `ASYNC_ALLOWED` entry names a file that has no async code: remove the entry from \
         `tests/infrastructure/guardrails/core_boundaries.rs`. Its reason was: the fixture \
         reason of the async entry"
    );
}

#[test]
fn check_synchronous_core_catches_a_dead_scope() {
    let files = vec![
        crate::parsed(ALLOWED_ASYNC_PROBE.0, ALLOWED_ASYNC_PROBE.1),
        crate::parsed("domain/model/plain.rs", "fn plain() {}\n"),
    ];
    let violations = check_synchronous_core_with(&files, FIXTURE_ASYNC_ALLOWED);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(violations[0].message.contains("adapters/driven/storage/"));
}

const FIXTURE_STORAGE_IMPORTERS: &[AllowedFile] = &[
    AllowedFile {
        path: "application/fixture/catalogue.rs",
        reason: "the fixture reason of the catalogue",
    },
    AllowedFile {
        path: "application/fixture/writer.rs",
        reason: "the fixture reason of the writer",
    },
];

fn application_files_with(extra: &[(&str, &str)]) -> Vec<ParsedFile> {
    let mut files: Vec<ParsedFile> = FIXTURE_STORAGE_IMPORTERS
        .iter()
        .map(|entry| {
            crate::parsed(
                entry.path,
                "use crate::adapters::driven::storage::Storage;\n",
            )
        })
        .collect();
    files.extend(
        extra
            .iter()
            .map(|(path, content)| crate::parsed(path, content)),
    );
    files
}

#[test]
fn check_application_storage_importers_catches_an_unlisted_importer() {
    let violations = check_application_storage_importers_with(
        &application_files_with(&[
            (
                "application/new_service.rs",
                "fn plain() {}\nuse crate::adapters::driven::storage::Storage;\n",
            ),
            (
                "application/grouped.rs",
                "use crate::adapters::{driven::{storage::Storage}};\n",
            ),
            (
                "application/inline.rs",
                "fn f() {\n    let _s: crate::adapters::driven::storage::Storage = todo();\n}\n",
            ),
        ]),
        FIXTURE_STORAGE_IMPORTERS,
    );
    let found: Vec<(&str, usize)> = violations
        .iter()
        .map(|violation| (violation.file.as_str(), violation.line))
        .collect();
    assert_eq!(
        found,
        vec![
            ("application/new_service.rs", 2),
            ("application/grouped.rs", 1),
            ("application/inline.rs", 2),
        ],
        "{violations:?}"
    );
    assert!(violations[0].message.contains(
        "`APPLICATION_STORAGE_IMPORTERS` in `tests/infrastructure/guardrails/core_boundaries.rs`"
    ));
}

#[test]
fn check_application_storage_importers_catches_a_renamed_import() {
    let violations = check_application_storage_importers_with(
        &application_files_with(&[
            (
                "application/renamed_type.rs",
                "use crate::adapters::driven::storage::Storage as Store;\n",
            ),
            (
                "application/renamed_module.rs",
                "use crate::adapters::driven::storage as store;\n",
            ),
        ]),
        FIXTURE_STORAGE_IMPORTERS,
    );
    let files: Vec<&str> = violations
        .iter()
        .map(|violation| violation.file.as_str())
        .collect();
    assert_eq!(
        files,
        vec![
            "application/renamed_type.rs",
            "application/renamed_module.rs"
        ],
        "{violations:?}"
    );
}

#[test]
fn check_application_storage_importers_reports_the_first_storage_line_of_a_file() {
    let violations = check_application_storage_importers_with(
        &application_files_with(&[(
            "application/two_mentions.rs",
            "use crate::adapters::driven::storage::Storage;\n\
             fn plain() {}\n\
             fn f(_s: crate::adapters::driven::storage::Tx) {}\n",
        )]),
        FIXTURE_STORAGE_IMPORTERS,
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].line, 1);
}

#[test]
fn check_application_storage_importers_allows_tests_and_other_layers() {
    let violations = check_application_storage_importers_with(
        &application_files_with(&[
            (
                "application/games/catalogue_tests.rs",
                "use crate::adapters::driven::storage::Storage;\n",
            ),
            (
                "bootstrap/wiring.rs",
                "use crate::adapters::driven::storage::Storage;\n",
            ),
            (
                "application/agents/runner.rs",
                "// crate::adapters::driven::storage is named only in a comment\nfn f() {}\n",
            ),
        ]),
        FIXTURE_STORAGE_IMPORTERS,
    );
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn check_application_storage_importers_catches_a_stale_entry() {
    let violations = check_application_storage_importers_with(
        &[
            crate::parsed(
                "application/fixture/catalogue.rs",
                "use crate::adapters::driven::storage::Storage;\n",
            ),
            crate::parsed("application/fixture/writer.rs", "fn plain() {}\n"),
        ],
        FIXTURE_STORAGE_IMPORTERS,
    );
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].file, "application/fixture/writer.rs");
    assert_eq!(
        violations[0].message,
        "this `APPLICATION_STORAGE_IMPORTERS` entry names a file that no longer imports the \
         storage adapter: remove the entry from \
         `tests/infrastructure/guardrails/core_boundaries.rs`. Its reason was: the fixture \
         reason of the writer"
    );
}

#[test]
fn check_synchronous_core_allows_the_async_code_of_each_production_entry() {
    let async_files: Vec<(&str, &str)> = ASYNC_ALLOWED
        .iter()
        .map(|entry| (entry.path, ALLOWED_ASYNC_PROBE.1))
        .collect();
    let violations = check_synchronous_core(&synchronous_core_with(&async_files));
    assert!(violations.is_empty(), "{violations:?}");
}

#[test]
fn check_application_storage_importers_allows_each_production_entry() {
    let files: Vec<ParsedFile> = APPLICATION_STORAGE_IMPORTERS
        .iter()
        .map(|entry| {
            crate::parsed(
                entry.path,
                "use crate::adapters::driven::storage::Storage;\n",
            )
        })
        .collect();
    let violations = check_application_storage_importers(&files);
    assert!(violations.is_empty(), "{violations:?}");
}
