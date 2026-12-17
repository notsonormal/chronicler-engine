use syn::spanned::Spanned;
use syn::visit::Visit;

use std::collections::BTreeSet;

use crate::walker_rows::{
    GENERATION_CALLEES, JOB_RECORD_RULE, JOB_RECORD_TYPES, JOB_ROLE_RULE, JOB_STEP_RUNNER,
    WRITER_HOLD_RULE,
};
use crate::{guards_nothing, ParsedFile, Violation};

pub enum BannedName {
    /// A `static` item declaration; a `&'static str` lifetime is not an item.
    StaticItem,
    NamePrefix(&'static str),
    NameContains(&'static str),
}

pub struct BannedNameRow {
    pub rule: u8,
    pub reason: &'static str,
    /// A path prefix relative to `src/`.
    pub scope: &'static str,
    pub banned: &'static [BannedName],
}

pub struct CallSiteRow {
    pub rule: u8,
    pub reason: &'static str,
    /// A path prefix relative to `src/`.
    pub scope: &'static str,
    /// Callees this row guards: `Type::method` or a bare method or free-function
    /// name. `Type::method` also matches a method call whose receiver ends in the
    /// snake_case of `Type`; the method half has no type information, so a receiver
    /// stored under another name is not matched.
    pub callees: &'static [&'static str],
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
    Violation::new(
        file,
        line,
        format!("{kind} violation of design rule {rule}: {item}, in `{file}`. {reason}"),
    )
}

fn allowed(path: &str, allowed: &[&str]) -> bool {
    allowed.iter().any(|entry| match entry.strip_suffix('/') {
        Some(_) => path.starts_with(entry),
        None => *entry == path,
    })
}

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

fn associated_type(callee: &str) -> Option<&str> {
    let parts: Vec<&str> = callee.split("::").collect();
    parts.len().checked_sub(2).map(|index| parts[index])
}

fn callee_name(callee: &str) -> &str {
    let parts: Vec<&str> = callee.split("::").collect();
    parts[parts.len() - 1]
}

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

/// Each hit is the line and the callee that matched.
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

fn path_call_hits<'a>(node: &syn::ExprCall, callees: &[&'a str]) -> Vec<&'a str> {
    let syn::Expr::Path(callee) = node.func.as_ref() else {
        return Vec::new();
    };
    callees
        .iter()
        .copied()
        .filter(|wanted| path_matches_callee(&callee.path, wanted))
        .collect()
}

fn method_call_hits<'a>(node: &syn::ExprMethodCall, callees: &[&'a str]) -> Vec<&'a str> {
    callees
        .iter()
        .copied()
        .filter(|wanted| {
            node.method == callee_name(wanted)
                && associated_type(wanted)
                    .is_none_or(|type_name| receiver_names_type(&node.receiver, type_name))
        })
        .collect()
}

impl<'ast> Visit<'ast> for CallCollector<'_> {
    fn visit_expr_call(&mut self, node: &'ast syn::ExprCall) {
        let line = node.func.span().start().line;
        for wanted in path_call_hits(node, self.callees) {
            self.hits.push((line, wanted));
        }
        syn::visit::visit_expr_call(self, node);
    }

    fn visit_expr_method_call(&mut self, node: &'ast syn::ExprMethodCall) {
        let line = node.method.span().start().line;
        for wanted in method_call_hits(node, self.callees) {
            self.hits.push((line, wanted));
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
            self.violations.push(Violation::new(
                self.path,
                line,
                format!(
                    "{position} type `{name}` breaks design rule {JOB_RECORD_RULE}: a Job step \
                     passes ids, not records. Pass the id and let the step that needs the record \
                     load it"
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

/// Design rule 8: a Step loads late. A function that loads once and then reaches two model
/// Roles hands the second Role a stale copy, so each Step of a Job reaches at most one Role
/// (`GENERATION_CALLEES`).
///
/// A closure that goes to `run_step` is a Step of its own, so a function that only orders Steps
/// reaches no Role itself. Functions are matched by name, so keep the function names of
/// `job.rs` distinct.
pub fn check_each_job_step_reaches_one_role(file: &ParsedFile) -> Vec<Violation> {
    let functions = file_functions(&file.ast);
    let mut violations = Vec::new();
    for function in &functions {
        let name = function.ident.to_string();
        let line = function.ident.span().start().line;
        let mut scopes = vec![(
            line,
            scan_scope(&functions, |scan| scan.visit_block(function.block)),
        )];
        while let Some((scope_line, scope)) = scopes.pop() {
            for closure in &scope.step_closures {
                scopes.push((
                    closure.span().start().line,
                    scan_scope(&functions, |scan| scan.visit_expr(&closure.body)),
                ));
            }
            let reached = scope_reach(&scope, &functions, &mut vec![name.clone()]);
            if reached > 1 {
                violations.push(Violation::new(
                    &file.path,
                    scope_line,
                    format!(
                        "function `{name}` reaches {reached} model Role calls in one Step, and \
                         design rule {JOB_ROLE_RULE} allows one: a Step that loads once and \
                         then calls two Roles gives the second a stale copy. Give each Role \
                         call its own Step, which loads when it starts"
                    ),
                ));
            }
        }
    }
    violations
}

struct FileFunction<'ast> {
    ident: &'ast syn::Ident,
    block: &'ast syn::Block,
    free: bool,
}

fn file_functions(ast: &syn::File) -> Vec<FileFunction<'_>> {
    let mut functions = Vec::new();
    for item in &ast.items {
        match item {
            syn::Item::Fn(function) => functions.push(FileFunction {
                ident: &function.sig.ident,
                block: &function.block,
                free: true,
            }),
            syn::Item::Impl(impl_block) => {
                for impl_item in &impl_block.items {
                    if let syn::ImplItem::Fn(function) = impl_item {
                        functions.push(FileFunction {
                            ident: &function.sig.ident,
                            block: &function.block,
                            free: false,
                        });
                    }
                }
            }
            _ => {}
        }
    }
    functions
}

#[derive(Default)]
struct StepScope<'ast> {
    role_calls: usize,
    helper_calls: BTreeSet<String>,
    step_closures: Vec<&'ast syn::ExprClosure>,
}

fn scan_scope<'ast>(
    functions: &[FileFunction],
    visit: impl FnOnce(&mut StepScopeScan<'_, 'ast>),
) -> StepScope<'ast> {
    let mut scan = StepScopeScan {
        functions,
        scope: StepScope::default(),
    };
    visit(&mut scan);
    scan.scope
}

struct StepScopeScan<'a, 'ast> {
    functions: &'a [FileFunction<'a>],
    scope: StepScope<'ast>,
}

impl StepScopeScan<'_, '_> {
    /// A free function is called by its bare name, a method through `self` or `Self`; so a
    /// closure parameter that shares a method's name is no call of it.
    fn note_helper(&mut self, name: String, free: bool) {
        if self
            .functions
            .iter()
            .any(|function| function.ident == &name && function.free == free)
        {
            self.scope.helper_calls.insert(name);
        }
    }
}

impl<'ast> Visit<'ast> for StepScopeScan<'_, 'ast> {
    fn visit_expr_call(&mut self, node: &'ast syn::ExprCall) {
        self.scope.role_calls += path_call_hits(node, GENERATION_CALLEES).len();
        if let syn::Expr::Path(callee) = node.func.as_ref() {
            let segments: Vec<String> = callee
                .path
                .segments
                .iter()
                .map(|segment| segment.ident.to_string())
                .collect();
            match segments.as_slice() {
                [name] => self.note_helper(name.clone(), true),
                [owner, name] if owner == "Self" => self.note_helper(name.clone(), false),
                _ => {}
            }
        }
        syn::visit::visit_expr_call(self, node);
    }

    fn visit_expr_method_call(&mut self, node: &'ast syn::ExprMethodCall) {
        if node.method == JOB_STEP_RUNNER {
            self.visit_expr(&node.receiver);
            for argument in &node.args {
                match argument {
                    syn::Expr::Closure(closure) => self.scope.step_closures.push(closure),
                    other => self.visit_expr(other),
                }
            }
            return;
        }
        self.scope.role_calls += method_call_hits(node, GENERATION_CALLEES).len();
        if matches!(node.receiver.as_ref(), syn::Expr::Path(path) if path.path.is_ident("self")) {
            self.note_helper(node.method.to_string(), false);
        }
        syn::visit::visit_expr_method_call(self, node);
    }
}

fn scope_reach(scope: &StepScope, functions: &[FileFunction], calling: &mut Vec<String>) -> usize {
    let mut reach = scope.role_calls;
    for helper in &scope.helper_calls {
        if calling.contains(helper) {
            continue;
        }
        if let Some(function) = functions.iter().find(|function| function.ident == helper) {
            calling.push(helper.clone());
            let body = scan_scope(functions, |scan| scan.visit_block(function.block));
            reach += scope_reach(&body, functions, calling);
            calling.pop();
        }
    }
    reach
}

/// Design rule 18: each writer takes the guard once, so a check and its writes are
/// one critical section. A second lock, a weak-ordering atomic in the write path, or a
/// background Agent save that checks "this Swipe is still active" outside `hold` earns a
/// `loom` model test.
pub fn check_writer_holds_the_guard_once(file: &ParsedFile) -> Vec<Violation> {
    function_hold_counts(&file.ast)
        .into_iter()
        .filter(|(_, _, calls)| *calls > 1)
        .map(|(name, line, calls)| {
            Violation::new(
                &file.path,
                line,
                format!(
                    "function `{name}` calls `hold` {calls} times, and design rule \
                     {WRITER_HOLD_RULE} allows one: take the guard once and do the check and its \
                     writes under it"
                ),
            )
        })
        .collect()
}

fn function_hold_counts(ast: &syn::File) -> Vec<(String, usize, usize)> {
    file_functions(ast)
        .into_iter()
        .map(|function| {
            let mut collector = CallCollector::new(&["hold"]);
            collector.visit_block(function.block);
            (
                function.ident.to_string(),
                function.ident.span().start().line,
                collector.hits.len(),
            )
        })
        .collect()
}
