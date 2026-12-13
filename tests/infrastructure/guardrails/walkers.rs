use syn::spanned::Spanned;
use syn::visit::Visit;

use crate::walker_rows::JOB_RECORD_TYPES;
use crate::{guards_nothing, ParsedFile, Violation};

pub enum BannedName {
    /// A `static` item declaration; a `&'static str` lifetime is not an item.
    StaticItem,
    /// A name that starts with this prefix, in a type, a `use` tree, or an
    /// expression path.
    NamePrefix(&'static str),
    /// A name that holds this part, which covers a family of names that share one
    /// word (an `AfterNarrationAgent`, an `EndOfJobAgent`, an `AgentRunner`).
    NameContains(&'static str),
}

pub struct BannedNameRow {
    /// The design-rule number this row enforces.
    pub rule: u8,
    /// Why the rule holds, printed in every violation of the row.
    pub reason: &'static str,
    /// A path prefix relative to `src/`.
    pub scope: &'static str,
    pub banned: &'static [BannedName],
}

pub struct CallSiteRow {
    /// The design-rule number this row enforces.
    pub rule: u8,
    /// Why the rule holds, printed in every violation of the row.
    pub reason: &'static str,
    /// A path prefix relative to `src/`.
    pub scope: &'static str,
    /// The associated callees (`Type::method`) or bare method or free-function
    /// names (`hold`) this row guards: a rule about one type may name several
    /// of its methods.
    ///
    /// `Type::method` matches a path call (`Type::method(..)`) and a method
    /// call whose receiver ends in an identifier or field named the
    /// snake_case of `Type` (`active_game.get()`, `self.active_game.set(..)`).
    /// The method-call half needs no type information, so it relies on that
    /// naming: a receiver stored under another name is not matched.
    pub callees: &'static [&'static str],
    /// What may call it, relative to `src/`: an entry ending in `/` allows
    /// every file under that folder, any other entry allows one exact file.
    /// Empty allows no file.
    pub allowed: &'static [&'static str],
}

fn row_violation(
    file: &str,
    line: usize,
    kind: &str,
    rule: u8,
    reason: &str,
    item: &str,
) -> Violation {
    Violation::error(
        file,
        line,
        format!("{kind} violation of design rule {rule}: {item}, in `{file}`. {reason}"),
    )
}

/// Whether `path` is selected by an allowlist entry: a folder entry (ending in
/// `/`) covers everything under it, any other entry names one file.
fn allowed(path: &str, allowed: &[&str]) -> bool {
    allowed.iter().any(|entry| match entry.strip_suffix('/') {
        Some(_) => path.starts_with(entry),
        None => *entry == path,
    })
}

/// Runs one row over the files under its scope, and reports the row when its scope
/// selects no file.
fn scan_row<'a>(
    files: &[&'a ParsedFile],
    kind: &str,
    rule: u8,
    scope: &str,
    on_file: impl Fn(&'a ParsedFile, &mut Vec<Violation>),
) -> Vec<Violation> {
    let mut selected = files
        .iter()
        .filter(|candidate| candidate.path.starts_with(scope))
        .peekable();
    if selected.peek().is_none() {
        return vec![guards_nothing(
            "src/",
            &format!("the {kind} walker row of design rule {rule}"),
            format!("it matches no file under `{scope}`"),
        )];
    }
    let mut violations = Vec::new();
    for source in selected {
        on_file(source, &mut violations);
    }
    violations
}

/// Runs the banned-name table: each row's scope must not name a banned name.
pub fn check_banned_name_rows(files: &[&ParsedFile], rows: &[BannedNameRow]) -> Vec<Violation> {
    let mut violations = Vec::new();
    for row in rows {
        violations.extend(scan_row(
            files,
            "banned name",
            row.rule,
            row.scope,
            |file, out| {
                BannedNameVisitor {
                    path: &file.path,
                    row,
                    violations: out,
                }
                .visit_file(&file.ast);
            },
        ));
    }
    violations
}

struct BannedNameVisitor<'a> {
    path: &'a str,
    row: &'a BannedNameRow,
    violations: &'a mut Vec<Violation>,
}

impl BannedNameVisitor<'_> {
    fn report(&mut self, ident: &syn::Ident, what: &str) {
        let item = format!("{what} `{ident}`");
        let violation = row_violation(
            self.path,
            ident.span().start().line,
            "banned name",
            self.row.rule,
            self.row.reason,
            &item,
        );
        self.violations.push(violation);
    }

    fn check_names(&mut self, ident: &syn::Ident, what: &str) {
        let name = ident.to_string();
        let banned = self.row.banned.iter().any(|banned| match banned {
            BannedName::NamePrefix(prefix) => name.starts_with(prefix),
            BannedName::NameContains(part) => name.contains(part),
            BannedName::StaticItem => false,
        });
        if banned {
            self.report(ident, what);
        }
    }
}

impl<'ast> Visit<'ast> for BannedNameVisitor<'_> {
    fn visit_item_static(&mut self, node: &'ast syn::ItemStatic) {
        let bans_static = self
            .row
            .banned
            .iter()
            .any(|banned| matches!(banned, BannedName::StaticItem));
        if bans_static {
            let ident = &node.ident;
            self.report(ident, "static item");
        }
        syn::visit::visit_item_static(self, node);
    }

    fn visit_type_path(&mut self, node: &'ast syn::TypePath) {
        if let Some(segment) = node.path.segments.last() {
            let ident = &segment.ident;
            self.check_names(ident, "type");
        }
        syn::visit::visit_type_path(self, node);
    }

    fn visit_expr_path(&mut self, node: &'ast syn::ExprPath) {
        for segment in &node.path.segments {
            let ident = &segment.ident;
            self.check_names(ident, "path");
        }
        syn::visit::visit_expr_path(self, node);
    }

    /// A trait bound, as in `Box<dyn AfterNarrationAgent>`: the trait's own path is not a
    /// type path, so the type and import walks do not reach it.
    fn visit_trait_bound(&mut self, node: &'ast syn::TraitBound) {
        if let Some(segment) = node.path.segments.last() {
            let ident = &segment.ident;
            self.check_names(ident, "trait bound");
        }
        syn::visit::visit_trait_bound(self, node);
    }

    fn visit_item_use(&mut self, node: &'ast syn::ItemUse) {
        let mut idents = Vec::new();
        use_tree_idents(&node.tree, &mut idents);
        for ident in idents {
            self.check_names(&ident, "import");
        }
        syn::visit::visit_item_use(self, node);
    }
}

fn use_tree_idents(tree: &syn::UseTree, found: &mut Vec<syn::Ident>) {
    match tree {
        syn::UseTree::Path(path) => {
            found.push(path.ident.clone());
            use_tree_idents(&path.tree, found);
        }
        syn::UseTree::Name(name) => found.push(name.ident.clone()),
        syn::UseTree::Rename(rename) => found.push(rename.ident.clone()),
        syn::UseTree::Group(group) => {
            for item in &group.items {
                use_tree_idents(item, found);
            }
        }
        syn::UseTree::Glob(_) => {}
    }
}

fn path_matches_callee(path: &syn::Path, callee: &str) -> bool {
    let parts: Vec<&str> = callee.split("::").collect();
    let actual: Vec<String> = path
        .segments
        .iter()
        .map(|segment| segment.ident.to_string())
        .collect();
    if actual.len() < parts.len() {
        return false;
    }
    actual[actual.len() - parts.len()..]
        .iter()
        .zip(parts)
        .all(|(found, want)| found == want)
}

/// The type of an associated callee: the segment before the last one.
fn associated_type(callee: &str) -> Option<&str> {
    let parts: Vec<&str> = callee.split("::").collect();
    parts.len().checked_sub(2).map(|index| parts[index])
}

fn callee_name(callee: &str) -> &str {
    let parts: Vec<&str> = callee.split("::").collect();
    parts[parts.len() - 1]
}

/// How a type name appears when it is stored in a variable or a field.
fn snake_case(name: &str) -> String {
    let mut rendered = String::new();
    for (index, character) in name.chars().enumerate() {
        if character.is_uppercase() {
            if index > 0 {
                rendered.push('_');
            }
            rendered.extend(character.to_lowercase());
        } else {
            rendered.push(character);
        }
    }
    rendered
}

fn receiver_names_type(receiver: &syn::Expr, type_name: &str) -> bool {
    let expected = snake_case(type_name);
    match receiver {
        syn::Expr::Path(path) => path
            .path
            .segments
            .last()
            .map(|segment| segment.ident == expected)
            .unwrap_or(false),
        syn::Expr::Field(field) => match &field.member {
            syn::Member::Named(name) => name == &expected,
            syn::Member::Unnamed(_) => false,
        },
        syn::Expr::Paren(paren) => receiver_names_type(&paren.expr, type_name),
        syn::Expr::Reference(reference) => receiver_names_type(&reference.expr, type_name),
        _ => false,
    }
}

/// The calls to any of `callees` in one traversal, each with its line and the callee
/// it matched.
struct CallCollector<'a> {
    callees: &'a [&'a str],
    hits: Vec<(usize, &'a str)>,
}

impl<'a> CallCollector<'a> {
    fn new(callees: &'a [&'a str]) -> Self {
        CallCollector {
            callees,
            hits: Vec::new(),
        }
    }
}

impl<'ast> Visit<'ast> for CallCollector<'_> {
    fn visit_expr_call(&mut self, node: &'ast syn::ExprCall) {
        if let syn::Expr::Path(callee) = node.func.as_ref() {
            for &wanted in self.callees {
                if path_matches_callee(&callee.path, wanted) {
                    self.hits.push((node.func.span().start().line, wanted));
                }
            }
        }
        syn::visit::visit_expr_call(self, node);
    }

    fn visit_expr_method_call(&mut self, node: &'ast syn::ExprMethodCall) {
        for &wanted in self.callees {
            let matches = node.method == callee_name(wanted)
                && associated_type(wanted)
                    .is_none_or(|type_name| receiver_names_type(&node.receiver, type_name));
            if matches {
                self.hits.push((node.method.span().start().line, wanted));
            }
        }
        syn::visit::visit_expr_method_call(self, node);
    }
}

/// Runs the call-site table: only what a row allows may call its callees.
pub fn check_call_site_rows(files: &[&ParsedFile], rows: &[CallSiteRow]) -> Vec<Violation> {
    let mut violations: Vec<Violation> = Vec::new();
    for row in rows {
        violations.extend(scan_row(
            files,
            "call site",
            row.rule,
            row.scope,
            |file, out| {
                if allowed(&file.path, row.allowed) {
                    return;
                }
                let mut collector = CallCollector::new(row.callees);
                collector.visit_file(&file.ast);
                for (line, callee) in collector.hits {
                    let item = format!("call to `{callee}`");
                    out.push(row_violation(
                        &file.path,
                        line,
                        "call site",
                        row.rule,
                        row.reason,
                        &item,
                    ));
                }
            },
        ));
    }
    violations
}

/// Design rule 7: between the steps of a Job, pass ids. A record that one step loads
/// can go stale in another step's hands, so `job.rs` holds no field and takes no
/// parameter of a record type (`JOB_RECORD_TYPES`).
pub fn check_job_passes_ids_not_records(file: &ParsedFile) -> Vec<Violation> {
    let mut visitor = RecordTypes {
        path: &file.path,
        violations: Vec::new(),
    };
    visitor.visit_file(&file.ast);
    visitor.violations
}

struct RecordTypes<'a> {
    path: &'a str,
    violations: Vec<Violation>,
}

impl RecordTypes<'_> {
    fn check_type(&mut self, ty: &syn::Type, position: &str) {
        let mut finder = BannedTypeFinder {
            banned: JOB_RECORD_TYPES,
            hits: Vec::new(),
        };
        finder.visit_type(ty);
        for (line, name) in finder.hits {
            self.violations.push(Violation::error(
                self.path,
                line,
                format!(
                    "{position} type `{name}` breaks design rule 7: a Job step passes ids, \
                     not records. Pass the id and let the step that needs the record load it"
                ),
            ));
        }
    }
}

impl<'ast> Visit<'ast> for RecordTypes<'_> {
    fn visit_field(&mut self, node: &'ast syn::Field) {
        self.check_type(&node.ty, "field");
        syn::visit::visit_field(self, node);
    }

    fn visit_fn_arg(&mut self, node: &'ast syn::FnArg) {
        if let syn::FnArg::Typed(typed) = node {
            self.check_type(&typed.ty, "parameter");
        }
        syn::visit::visit_fn_arg(self, node);
    }
}

struct BannedTypeFinder<'a> {
    banned: &'a [&'a str],
    hits: Vec<(usize, String)>,
}

impl<'ast> Visit<'ast> for BannedTypeFinder<'_> {
    fn visit_type_path(&mut self, node: &'ast syn::TypePath) {
        if let Some(segment) = node.path.segments.last() {
            let name = segment.ident.to_string();
            if self.banned.contains(&name.as_str()) {
                self.hits.push((segment.ident.span().start().line, name));
            }
        }
        syn::visit::visit_type_path(self, node);
    }
}

/// Design rule 18: each writer takes the guard once, so a check and its writes are
/// one critical section. No function of `gate.rs` calls `hold` twice. A second lock, a
/// weak-ordering atomic in the write path, or a background Agent save that checks
/// "this Swipe is still active" outside `hold` earns a `loom` model test.
pub fn check_writer_holds_the_guard_once(file: &ParsedFile) -> Vec<Violation> {
    function_hold_counts(&file.ast)
        .into_iter()
        .filter(|(_, _, calls)| *calls > 1)
        .map(|(name, line, calls)| {
            Violation::error(
                &file.path,
                line,
                format!(
                    "function `{name}` calls `hold` {calls} times, and design rule 18 allows \
                     one: take the guard once and do the check and its writes under it"
                ),
            )
        })
        .collect()
}

/// Every function definition in `ast`, with the number of `hold` calls in its body.
fn function_hold_counts(ast: &syn::File) -> Vec<(String, usize, usize)> {
    let mut functions: Vec<(&syn::Ident, &syn::Block)> = Vec::new();
    for item in &ast.items {
        match item {
            syn::Item::Fn(function) => functions.push((&function.sig.ident, &function.block)),
            syn::Item::Impl(impl_block) => {
                for impl_item in &impl_block.items {
                    if let syn::ImplItem::Fn(function) = impl_item {
                        functions.push((&function.sig.ident, &function.block));
                    }
                }
            }
            _ => {}
        }
    }
    functions
        .into_iter()
        .map(|(ident, block)| {
            let mut collector = CallCollector::new(&["hold"]);
            collector.visit_block(block);
            (
                ident.to_string(),
                ident.span().start().line,
                collector.hits.len(),
            )
        })
        .collect()
}
