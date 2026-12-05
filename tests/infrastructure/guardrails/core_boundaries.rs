use syn::spanned::Spanned;
use syn::visit::Visit;

use crate::{dead_scope_violation, ParsedFile, Violation};

/// The file that holds the allowlists, named in every violation so a reader knows where to edit.
const ALLOWLIST_FILE: &str = "tests/infrastructure/guardrails/core_boundaries.rs";

/// A file that an allowlist lets break a core boundary, and why.
pub struct AllowedFile {
    /// A path relative to `src/`.
    pub path: &'static str,
    pub reason: &'static str,
}

/// One violation for each entry of `allowed` whose file is not in `needed`: the
/// boundary no longer needs the entry, so it must go before it hides a new file.
fn stale_allowed_files(
    allowed: &[AllowedFile],
    needed: &[&str],
    list_name: &str,
    stale_because: &str,
) -> Vec<Violation> {
    allowed
        .iter()
        .filter(|entry| !needed.contains(&entry.path))
        .map(|entry| {
            Violation::error(
                entry.path,
                0,
                format!(
                    "this `{list_name}` entry names a file that {stale_because}: remove the \
                     entry from `{ALLOWLIST_FILE}`. Its reason was: {}",
                    entry.reason
                ),
            )
        })
        .collect()
}

/// The folders of the synchronous core, relative to `src/`. Async I/O stays in the
/// HTTP layer, and the application runs on the blocking pool, so the services and
/// storage need no async trait and no runtime in a unit test.
pub const SYNCHRONOUS_CORE_SCOPES: &[&str] =
    &["application/", "domain/", "adapters/driven/storage/"];

pub const ASYNC_ALLOWED: &[AllowedFile] = &[AllowedFile {
    path: "application/generation/job_tasks.rs",
    reason: "a tier-1 test awaits the tokio `JoinHandle` of each Job task, \
             which only an async wait can do",
}];

/// Rejects an `async fn`, an `async` block or closure, and an `.await` in a
/// production file of the synchronous core, and an `ASYNC_ALLOWED` entry that
/// names a file with no async code.
pub fn check_synchronous_core(files: &[ParsedFile]) -> Vec<Violation> {
    check_synchronous_core_with(files, ASYNC_ALLOWED)
}

/// [`check_synchronous_core`] with the allowlist as a parameter.
pub fn check_synchronous_core_with(
    files: &[ParsedFile],
    allowed: &[AllowedFile],
) -> Vec<Violation> {
    let rule_name = "synchronous core";
    let mut violations: Vec<Violation> = SYNCHRONOUS_CORE_SCOPES
        .iter()
        .filter(|scope| !files.iter().any(|file| file.path.starts_with(*scope)))
        .map(|scope| dead_scope_violation(rule_name, scope))
        .collect();
    let core_folders = SYNCHRONOUS_CORE_SCOPES
        .iter()
        .map(|scope| format!("`{scope}`"))
        .collect::<Vec<_>>()
        .join(", ");
    let mut needed = Vec::new();
    for file in files {
        let in_core = SYNCHRONOUS_CORE_SCOPES
            .iter()
            .any(|scope| file.path.starts_with(scope));
        if !in_core || file.path.ends_with("_tests.rs") {
            continue;
        }
        let mut finder = AsyncCode::default();
        finder.visit_file(&file.ast);
        if finder.hits.is_empty() {
            continue;
        }
        if allowed.iter().any(|entry| entry.path == file.path) {
            needed.push(file.path.as_str());
            continue;
        }
        for (line, what) in finder.hits {
            violations.push(Violation::error(
                &file.path,
                line,
                format!(
                    "{what} in the synchronous core ({core_folders}): make the code synchronous \
                     and let the HTTP handler run it on the blocking pool with `spawn_blocking`. \
                     If the file truly needs async, add it to `ASYNC_ALLOWED` in \
                     `{ALLOWLIST_FILE}` with its reason"
                ),
            ));
        }
    }
    violations.extend(stale_allowed_files(
        allowed,
        &needed,
        "ASYNC_ALLOWED",
        "has no async code",
    ));
    violations
}

/// The async code of one file. It does not see inside macro bodies, so an `.await`
/// inside `tokio::select!` or `join!` is not found.
#[derive(Default)]
struct AsyncCode {
    hits: Vec<(usize, &'static str)>,
}

impl<'ast> Visit<'ast> for AsyncCode {
    fn visit_signature(&mut self, node: &'ast syn::Signature) {
        if let Some(asyncness) = &node.asyncness {
            self.hits.push((asyncness.span.start().line, "`async fn`"));
        }
        syn::visit::visit_signature(self, node);
    }

    fn visit_expr_async(&mut self, node: &'ast syn::ExprAsync) {
        self.hits
            .push((node.async_token.span.start().line, "`async` block"));
        syn::visit::visit_expr_async(self, node);
    }

    fn visit_expr_closure(&mut self, node: &'ast syn::ExprClosure) {
        if let Some(asyncness) = &node.asyncness {
            self.hits
                .push((asyncness.span.start().line, "`async` closure"));
        }
        syn::visit::visit_expr_closure(self, node);
    }

    fn visit_expr_await(&mut self, node: &'ast syn::ExprAwait) {
        self.hits
            .push((node.await_token.span.start().line, "`.await`"));
        syn::visit::visit_expr_await(self, node);
    }
}

/// The application folder, relative to `src/`.
pub const APPLICATION_SCOPE: &str = "application/";

/// The production files of `src/application/` that may import the storage
/// adapter. `Storage` has no port trait, so review decides which files sit on
/// the persistence boundary; this list makes each decision a visible edit.
pub const APPLICATION_STORAGE_IMPORTERS: &[AllowedFile] = &[
    AllowedFile {
        path: "application/games/active.rs",
        reason: "the active-Game pointer touches the `updated_at` of the Game it switches to",
    },
    AllowedFile {
        path: "application/games/catalogue.rs",
        reason: "the Game lifecycle lists, reads, creates and renames the saved Games",
    },
    AllowedFile {
        path: "application/games/view_query.rs",
        reason: "the read-side queries read the Game, its world, its story, its dock records \
                 and its LLM messages",
    },
    AllowedFile {
        path: "application/generation/gate.rs",
        reason: "the writer opens every game-record transaction with its `TxToken`",
    },
    AllowedFile {
        path: "application/persona_catalogue.rs",
        reason: "the persona catalogue lists the stored personas",
    },
    AllowedFile {
        path: "application/pipeline/job.rs",
        reason: "the Job reads the settings, the Game, its world bundle and its story \
                 between its steps",
    },
    AllowedFile {
        path: "application/prompt_preset_service.rs",
        reason: "the preset service reads, saves and deletes the prompt presets",
    },
    AllowedFile {
        path: "application/settings_service.rs",
        reason: "the settings service reads and updates the stored settings",
    },
    AllowedFile {
        path: "application/world_catalogue.rs",
        reason: "the world catalogue lists, saves and deletes the stored worlds",
    },
];

/// Rejects a production file of `src/application/` that names
/// `adapters::driven::storage` and is not in `APPLICATION_STORAGE_IMPORTERS`,
/// and an entry of that list that names no such file.
pub fn check_application_storage_importers(files: &[ParsedFile]) -> Vec<Violation> {
    check_application_storage_importers_with(files, APPLICATION_STORAGE_IMPORTERS)
}

/// [`check_application_storage_importers`] with the allowlist as a parameter.
pub fn check_application_storage_importers_with(
    files: &[ParsedFile],
    importers: &[AllowedFile],
) -> Vec<Violation> {
    let mut violations = Vec::new();
    let mut found_importers = Vec::new();
    for file in files {
        if !file.path.starts_with(APPLICATION_SCOPE) || file.path.ends_with("_tests.rs") {
            continue;
        }
        let mut finder = StoragePaths::default();
        finder.visit_file(&file.ast);
        let Some(line) = finder.first_line else {
            continue;
        };
        found_importers.push(file.path.as_str());
        if !importers.iter().any(|entry| entry.path == file.path) {
            violations.push(Violation::error(
                &file.path,
                line,
                format!(
                    "this application file names the storage adapter \
                     (`adapters::driven::storage`) but is not on the persistence boundary: \
                     call an application service that already holds `Storage` (a catalogue, \
                     `GameWriter`, `GameViewQuery`). If review agrees this file belongs on \
                     the boundary, add it to `APPLICATION_STORAGE_IMPORTERS` in \
                     `{ALLOWLIST_FILE}` with its reason"
                ),
            ));
        }
    }
    violations.extend(stale_allowed_files(
        importers,
        &found_importers,
        "APPLICATION_STORAGE_IMPORTERS",
        "no longer imports the storage adapter",
    ));
    violations
}

/// The first line that names `adapters::driven::storage`, in a `use` tree or in a
/// type or expression path. It does not see inside macro bodies, so a path inside
/// `tokio::select!` or `join!` is not found.
#[derive(Default)]
struct StoragePaths {
    first_line: Option<usize>,
}

impl StoragePaths {
    fn record(&mut self, segments: &[String], line: usize) {
        let names_storage = segments
            .windows(3)
            .any(|window| window == ["adapters", "driven", "storage"]);
        if names_storage && self.first_line.is_none_or(|first| line < first) {
            self.first_line = Some(line);
        }
    }

    fn record_use_tree(&mut self, tree: &syn::UseTree, prefix: &mut Vec<String>) {
        match tree {
            syn::UseTree::Path(path) => {
                prefix.push(path.ident.to_string());
                self.record(prefix, path.ident.span().start().line);
                self.record_use_tree(&path.tree, prefix);
                prefix.pop();
            }
            syn::UseTree::Name(name) => {
                prefix.push(name.ident.to_string());
                self.record(prefix, name.ident.span().start().line);
                prefix.pop();
            }
            syn::UseTree::Rename(rename) => {
                prefix.push(rename.ident.to_string());
                self.record(prefix, rename.ident.span().start().line);
                prefix.pop();
            }
            syn::UseTree::Group(group) => {
                for item in &group.items {
                    self.record_use_tree(item, prefix);
                }
            }
            syn::UseTree::Glob(_) => {}
        }
    }
}

impl<'ast> Visit<'ast> for StoragePaths {
    fn visit_item_use(&mut self, node: &'ast syn::ItemUse) {
        self.record_use_tree(&node.tree, &mut Vec::new());
    }

    fn visit_path(&mut self, node: &'ast syn::Path) {
        let segments: Vec<String> = node
            .segments
            .iter()
            .map(|segment| segment.ident.to_string())
            .collect();
        self.record(&segments, node.span().start().line);
        syn::visit::visit_path(self, node);
    }
}
