use syn::punctuated::Punctuated;
use syn::spanned::Spanned;
use syn::visit::Visit;
use syn::Token;

use crate::{ParsedFile, Violation};

const WIREDAPP_SCOPE_ALLOWLIST_PREFIXES: &[&str] =
    &["bootstrap/", "adapters/driving/http/", "test_support/"];

/// Restricts `WiredApp` imports to composition-root, HTTP, test-support, and test scopes.
pub fn check_wiredapp_scope(file_path: &str, content: &str) -> Vec<Violation> {
    let mut violations = Vec::new();

    if file_path.starts_with("tests/") {
        return violations;
    }
    if file_path.ends_with("_tests.rs") {
        return violations;
    }
    if WIREDAPP_SCOPE_ALLOWLIST_PREFIXES
        .iter()
        .any(|prefix| file_path.starts_with(prefix))
    {
        return violations;
    }

    for (line_no, line) in content.lines().enumerate() {
        let line_num = line_no + 1;
        let trimmed = line.trim();

        if trimmed.starts_with("//") || trimmed.starts_with("*") {
            continue;
        }

        if (trimmed.starts_with("use ") || trimmed.starts_with("pub use "))
            && trimmed.contains("WiredApp")
        {
            violations.push(Violation::error(
                file_path,
                line_num,
                "Composition-root `WiredApp` is consumed only by `bootstrap/`, \
                 `adapters/driving/http/`, `test_support/`, and `tests/` — \
                 take collaborators as `Arc<...>` parameters instead",
            ));
        }
    }

    violations
}

/// The scope of the path-limited guards below, relative to `src/`. Their tests
/// assert it matches a file, so a stale scope cannot pass by checking nothing.
pub const HTTP_ADAPTER_SCOPE: &str = "adapters/driving/http/";

const WHOLE_STATE_TYPES: [&str; 1] = ["SwipeState"];

/// Flags the fields of the structs the HTTP adapter deserializes that a
/// partial urlencoded body cannot fill.
///
/// axum's `Form` (serde_urlencoded) cannot decode `Vec`/`HashMap` from
/// urlencoded bodies — a single checked checkbox posts one scalar value and
/// the extractor rejects the request with 422. An unchecked checkbox posts
/// nothing, so a `bool` field without `#[serde(default)]` (on the field or on
/// the struct) rejects the request too. Every field of every struct that
/// derives `Deserialize` under `adapters/driving/http/` counts, public or
/// private, in any folder of the adapter.
pub fn check_form_fields_urlencoded_safe(file: &ParsedFile) -> Vec<Violation> {
    let file_path = file.path.as_str();
    if !file_path.starts_with(HTTP_ADAPTER_SCOPE) || file_path.ends_with("_tests.rs") {
        return Vec::new();
    }
    let mut visitor = DeserializedUnsafeFields::default();
    visitor.visit_file(&file.ast);
    visitor
        .fields
        .into_iter()
        .map(|(line, unsafe_field)| Violation::error(file_path, line, unsafe_field.message()))
        .collect()
}

/// [TRIVIAL_ENUM]
enum UnsafeFormField {
    Collection,
    BoolWithoutDefault,
}

impl UnsafeFormField {
    fn message(&self) -> &'static str {
        match self {
            Self::Collection => {
                "form field is a collection: serde_urlencoded cannot decode \
                 `Vec`/`HashMap` from urlencoded bodies (a single checked checkbox \
                 posts one scalar value, so the `Form` extractor rejects with 422) — \
                 use one boolean field per value with `#[serde(default)]`"
            }
            Self::BoolWithoutDefault => {
                "form field is a `bool` without `#[serde(default)]`: an unchecked \
                 checkbox posts nothing, so the `Form` extractor rejects the request \
                 with 422 — put `#[serde(default)]` on the field (or on the struct) \
                 so a missing value reads as `false`"
            }
        }
    }
}

const UNSAFE_COLLECTIONS: [&str; 6] = [
    "Vec",
    "HashMap",
    "BTreeMap",
    "HashSet",
    "LinkedList",
    "VecDeque",
];

#[derive(Default)]
struct DeserializedUnsafeFields {
    fields: Vec<(usize, UnsafeFormField)>,
}

impl<'ast> Visit<'ast> for DeserializedUnsafeFields {
    fn visit_item_struct(&mut self, node: &'ast syn::ItemStruct) {
        if node.attrs.iter().any(derives_deserialize) {
            let struct_has_default = node.attrs.iter().any(is_serde_default);
            for field in &node.fields {
                let line = field.ty.span().start().line;
                if is_unsafe_collection(&field.ty) {
                    self.fields.push((line, UnsafeFormField::Collection));
                } else if is_bool(&field.ty)
                    && !struct_has_default
                    && !field.attrs.iter().any(is_serde_default)
                {
                    self.fields
                        .push((line, UnsafeFormField::BoolWithoutDefault));
                }
            }
        }
        syn::visit::visit_item_struct(self, node);
    }
}

/// `#[serde(default)]` or `#[serde(default = "...")]`, alone or among other serde keys.
fn is_serde_default(attr: &syn::Attribute) -> bool {
    let syn::Meta::List(list) = &attr.meta else {
        return false;
    };
    list.path.is_ident("serde")
        && list
            .tokens
            .clone()
            .into_iter()
            .any(|token| token.to_string() == "default")
}

fn is_bool(ty: &syn::Type) -> bool {
    matches!(ty, syn::Type::Path(type_path) if type_path.qself.is_none() && type_path.path.is_ident("bool"))
}

fn derives_deserialize(attr: &syn::Attribute) -> bool {
    attr.path().is_ident("derive")
        && attr
            .parse_args_with(Punctuated::<syn::Path, Token![,]>::parse_terminated)
            .is_ok_and(|paths| {
                paths.iter().any(|path| {
                    path.segments
                        .last()
                        .is_some_and(|segment| segment.ident == "Deserialize")
                })
            })
}

fn is_unsafe_collection(ty: &syn::Type) -> bool {
    let syn::Type::Path(type_path) = ty else {
        return false;
    };
    type_path.path.segments.last().is_some_and(|segment| {
        UNSAFE_COLLECTIONS
            .iter()
            .any(|collection| segment.ident == collection)
    })
}

/// Prevents HTTP-layer files from referencing the whole-state types directly.
pub fn check_server_layer_boundaries(file_path: &str, content: &str) -> Vec<Violation> {
    let mut violations = Vec::new();

    if file_path.ends_with("mod.rs") || file_path.ends_with("debug.rs") {
        return violations;
    }

    if !file_path.starts_with(HTTP_ADAPTER_SCOPE) {
        return violations;
    }

    for (line_no, line) in content.lines().enumerate() {
        let line_num = line_no + 1;
        let trimmed = line.trim();

        if trimmed.starts_with("//") || trimmed.starts_with("*") {
            continue;
        }

        for state_type in WHOLE_STATE_TYPES {
            if trimmed.contains(state_type) {
                violations.push(Violation::error(
                    file_path,
                    line_num,
                    format!(
                        "HTTP layer file references `{state_type}` — read the state through \
                         `GameViewQuery`"
                    ),
                ));
            }
        }
    }

    violations
}

/// Prevents HTTP layer files from directly referencing the driven `Storage` namespace.
pub fn check_http_storage_leak(file_path: &str, content: &str) -> Vec<Violation> {
    let mut violations = Vec::new();

    if !file_path.starts_with("adapters/driving/http/") {
        return violations;
    }
    if file_path.ends_with("_tests.rs") || file_path.ends_with("mod.rs") {
        return violations;
    }

    for (line_no, line) in content.lines().enumerate() {
        let line_num = line_no + 1;
        let trimmed = line.trim();

        if trimmed.starts_with("//") || trimmed.starts_with("*") {
            continue;
        }

        if trimmed.contains("adapters::driven::storage::Storage")
            || trimmed.contains("driven::storage::Storage")
            || trimmed.contains("storage::Storage")
        {
            violations.push(Violation::error(
                file_path,
                line_num,
                "HTTP layer file references driven `Storage` directly — use an application-layer service instead",
            ));
        }
    }

    violations
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_check_wiredapp_scope_catches_violation() {
        let violations = check_wiredapp_scope(
            "application/pipeline/mod.rs",
            "use crate::bootstrap::wiring::WiredApp;\n",
        );
        assert_eq!(violations.len(), 1);
        assert!(violations[0].message.contains("WiredApp"));
    }

    #[test]
    fn test_check_wiredapp_scope_catches_pub_use() {
        let violations = check_wiredapp_scope(
            "application/mod.rs",
            "pub use crate::bootstrap::wiring::WiredApp;\n",
        );
        assert_eq!(violations.len(), 1);
    }

    #[test]
    fn test_check_wiredapp_scope_allows_scoped_consumers() {
        for path in [
            "bootstrap/wiring.rs",
            "bootstrap/run.rs",
            "adapters/driving/http/app_state.rs",
            "adapters/driving/http/bootstrap/server.rs",
            "test_support/context.rs",
        ] {
            let violations =
                check_wiredapp_scope(path, "use crate::bootstrap::wiring::WiredApp;\n");
            assert_eq!(violations.len(), 0, "expected {path} to be allowed");
        }
    }

    #[test]
    fn test_check_wiredapp_scope_skips_tests() {
        let violations = check_wiredapp_scope(
            "tests/http/server_impl_wiring.rs",
            "use chronicler::bootstrap::wiring::WiredApp;\n",
        );
        assert_eq!(violations.len(), 0);
        let violations = check_wiredapp_scope(
            "bootstrap/wiring_tests.rs",
            "use crate::bootstrap::wiring::WiredApp;\n",
        );
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_http_storage_leak_catches_fully_qualified_path() {
        let violations = check_http_storage_leak(
            "adapters/driving/http/settings.rs",
            "let s: crate::adapters::driven::storage::Storage = app.storage.clone();\n",
        );
        assert_eq!(violations.len(), 1);
        assert!(violations[0].message.contains("Storage"));
    }

    #[test]
    fn test_check_http_storage_leak_catches_relative_path() {
        let violations = check_http_storage_leak(
            "adapters/driving/http/prompt_presets.rs",
            "fn f(s: storage::Storage) {}\n",
        );
        assert_eq!(violations.len(), 1);
    }

    #[test]
    fn test_check_http_storage_leak_allows_application_service() {
        let violations = check_http_storage_leak(
            "adapters/driving/http/settings.rs",
            "app.settings_service.update_settings(|_| Ok(())).unwrap();\n",
        );
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_http_storage_leak_skips_tests() {
        let violations = check_http_storage_leak(
            "adapters/driving/http/app_state_tests.rs",
            "let s: crate::adapters::driven::storage::Storage;\n",
        );
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_http_storage_leak_skips_other_layers() {
        let violations = check_http_storage_leak(
            "bootstrap/wiring.rs",
            "let s: crate::adapters::driven::storage::Storage;\n",
        );
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_http_storage_leak_skips_comments() {
        let violations = check_http_storage_leak(
            "adapters/driving/http/settings.rs",
            "// crate::adapters::driven::storage::Storage\n",
        );
        assert_eq!(violations.len(), 0);
    }

    /// One struct that derives `Deserialize`, with the given field lines.
    fn form(fields: &str) -> String {
        format!("#[derive(Debug, serde::Deserialize)]\npub struct ProbeForm {{\n{fields}}}\n")
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_catches_violation() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/prompt_presets/handlers/prompt_presets.rs",
            &form("    pub allowed_modes: Vec<String>,\n"),
        ));
        assert_eq!(violations.len(), 1);
        assert_eq!(violations[0].line, 3);
        assert!(violations[0].message.contains("boolean field"));
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_catches_hashmap() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/games/handlers/games.rs",
            "use serde::Deserialize;\n#[derive(Deserialize)]\nstruct Flags {\n    \
             pub flags: std::collections::HashMap<String, bool>,\n}\n",
        ));
        assert_eq!(violations.len(), 1);
        assert!(violations[0].message.contains("serde_urlencoded"));
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_catches_a_private_vec_field() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/prompt_presets/handlers/prompt_presets.rs",
            &form("    allowed_modes: Vec<String>,\n"),
        ));
        assert_eq!(violations.len(), 1);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_catches_a_struct_outside_handlers() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/utils/handler_helpers.rs",
            &form("    message: Vec<u64>,\n"),
        ));
        assert_eq!(violations.len(), 1);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_catches_a_tuple_struct_field() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/games/handlers/games.rs",
            "#[derive(serde::Deserialize)]\nstruct Ids(Vec<u64>);\n",
        ));
        assert_eq!(violations.len(), 1);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_allows_correct() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/prompt_presets/handlers/prompt_presets.rs",
            &form(
                "    #[serde(default)]\n    pub allowed_mode_novel: bool,\n    pub name: String,\n",
            ),
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_skips_a_struct_that_is_not_deserialized() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/games/templates/games.rs",
            "#[derive(Debug, serde::Serialize)]\npub struct RowsView {\n    pub rows: Vec<String>,\n}\n",
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_skips_tests() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/prompt_presets/handlers/prompt_presets_tests.rs",
            &form("    pub allowed_modes: Vec<String>,\n"),
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_skips_a_path_outside_the_http_adapter() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "application/settings_service.rs",
            &form("    pub allowed_modes: Vec<String>,\n"),
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_skips_comments() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/prompt_presets/handlers/prompt_presets.rs",
            &form("    // pub allowed_modes: Vec<String>,\n    pub name: String,\n"),
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_allows_pub_fn_with_vec_param() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/games/handlers/games.rs",
            "pub async fn handler(items: Vec<String>) {}\n",
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_server_layer_boundaries_catches_swipe_state() {
        let violations = check_server_layer_boundaries(
            "adapters/driving/http/renderers.rs",
            "fn render(state: &SwipeState) {}\n",
        );
        assert_eq!(violations.len(), 1);
        assert!(violations[0].message.contains("SwipeState"));
    }

    #[test]
    fn test_check_server_layer_boundaries_allows_a_plain_field() {
        let violations = check_server_layer_boundaries(
            "adapters/driving/http/renderers.rs",
            "fn render(room: &str) {}\n",
        );
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_catches_a_bool_without_default() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/settings/handlers/settings.rs",
            &form("    pub single_user_message: bool,\n"),
        ));
        assert_eq!(violations.len(), 1);
        assert_eq!(violations[0].line, 3);
        assert!(violations[0].message.contains("#[serde(default)]"));
        assert!(violations[0].message.contains("unchecked"));
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_allows_a_bool_with_a_field_default() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/settings/handlers/settings.rs",
            &form(
                "    #[serde(default)]\n    pub single_user_message: bool,\n    \
                 #[serde(rename = \"pin\", default = \"yes\")]\n    pub pin: bool,\n",
            ),
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_allows_a_bool_with_a_struct_default() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/settings/handlers/settings.rs",
            "#[derive(serde::Deserialize)]\n#[serde(default)]\nstruct Flags {\n    \
             pub single_user_message: bool,\n}\n",
        ));
        assert_eq!(violations.len(), 0);
    }

    #[test]
    fn test_check_form_fields_urlencoded_safe_skips_a_bool_of_a_struct_that_is_not_deserialized() {
        let violations = check_form_fields_urlencoded_safe(&crate::parsed(
            "adapters/driving/http/settings/templates/settings.rs",
            "#[derive(serde::Serialize)]\nstruct CardView {\n    pub editing: bool,\n}\n",
        ));
        assert_eq!(violations.len(), 0);
    }
}
