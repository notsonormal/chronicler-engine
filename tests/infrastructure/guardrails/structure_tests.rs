//! Tests for `structure.rs` guardrail.

use crate::structure::*;

#[test]
fn test_check_doc_standards_catches_missing_anchor() {
    let violations =
        check_doc_standards("src/narrative/parser.rs", "//! Narrative parser module\n");
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("DOC anchor"));
}

#[test]
fn test_check_doc_standards_allows_correct_doc() {
    let violations = check_doc_standards(
        "src/narrative/parser.rs",
        "//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]\n\
         //! Narrative parser module\n",
    );
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_rejects_forbidden_anchor() {
    let violations = check_doc_standards(
        "src/narrative/parser.rs",
        "//! [DOC: work/plans/architecture.md]\n\
         //! Narrative parser module\n",
    );
    assert_eq!(violations.len(), 2);
    assert!(violations.iter().any(|v| v.message.contains("not allowed")));
    assert!(
        violations
            .iter()
            .any(|v| v.message.contains("must resolve under"))
    );
}

#[test]
fn test_check_doc_standards_test_file_rejects_a_doc_anchor_after_a_blank_line() {
    for path in ["src/narrative/parser_tests.rs", "tests/http/actions.rs"] {
        let violations = check_doc_standards(
            path,
            "\n//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]\nuse super::*;\n",
        );
        assert_eq!(violations.len(), 1, "{path}");
        assert_eq!(violations[0].line, 2);
        assert!(violations[0].message.contains("never carries a DOC anchor"));
    }
}

#[test]
fn test_check_doc_standards_unit_test_file_without_header_ok() {
    let violations = check_doc_standards("src/narrative/parser_tests.rs", "use super::*;\n");
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_unit_test_file_rejects_a_summary_header() {
    let violations = check_doc_standards(
        "src/narrative/parser_tests.rs",
        "\n//! Narrative parser tests\nuse super::*;\n",
    );
    assert_eq!(violations.len(), 1);
    assert_eq!(violations[0].line, 2);
    assert!(
        violations[0]
            .message
            .contains("src/narrative/parser_tests.rs")
    );
    assert!(violations[0].message.contains("carry no `//!` header"));
    assert!(violations[0].message.contains("plain `//` comment"));
}

#[test]
fn test_check_doc_standards_unit_test_file_allows_a_plain_comment() {
    let violations = check_doc_standards(
        "src/narrative/parser_tests.rs",
        "// The parser keeps a trailing tag, which these cases rely on.\nuse super::*;\n",
    );
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_exempts_exact_files_and_a_prefix_only() {
    let header = "//! Helper summary\n";
    assert_eq!(check_doc_standards("src/lib.rs", header).len(), 0);
    assert_eq!(check_doc_standards("src/main.rs", header).len(), 0);
    assert_eq!(
        check_doc_standards("src/test_support/fixtures.rs", header).len(),
        0
    );
    assert_eq!(
        check_doc_standards("test_support/fixtures.rs", header).len(),
        0
    );
    assert_eq!(check_doc_standards("lib.rs", header).len(), 0);
}

#[test]
fn test_check_doc_standards_does_not_exempt_a_file_that_ends_like_an_exempt_one() {
    for path in [
        "src/domain/mylib.rs",
        "src/domain/remain.rs",
        "src/domain/not_test_support/x.rs",
    ] {
        let violations = check_doc_standards(path, "//! Summary only\n");
        assert_eq!(violations.len(), 1, "{path}");
        assert!(violations[0].message.contains("DOC anchor"), "{path}");
    }
}

#[test]
fn test_check_doc_standards_test_file_rejects_anchor() {
    let violations = check_doc_standards(
        "src/narrative/parser_tests.rs",
        "//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]\n",
    );
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("Test file"));
}

#[test]
fn test_check_mod_purity_catches_fn_in_mod() {
    let src = "fn helper() {}\n";
    let violations = check_mod_purity(&crate::parsed("src/narrative/mod.rs", src));
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("function"));
}

#[test]
fn test_check_mod_purity_allows_use_and_mod_only() {
    let src = "pub mod sub;\nuse std::path::Path;\n";
    let violations = check_mod_purity(&crate::parsed("src/narrative/mod.rs", src));
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_mod_purity_skips_non_mod_rs() {
    let src = "fn helper() {}\n";
    let violations = check_mod_purity(&crate::parsed("src/narrative/parser.rs", src));
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_mod_purity_skips_server_mod() {
    let src = "fn helper() {}\n";
    let violations = check_mod_purity(&crate::parsed("src/server/mod.rs", src));
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_file_length_allows_short() {
    let violations = check_file_length("src/foo.rs", "fn x() {}\n");
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_file_length_catches_too_long() {
    let body: String = "fn x() {}\n".repeat(2001);
    let violations = check_file_length("src/big.rs", &body);
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("2001"));
    assert!(violations[0].message.contains("max 2000"));
}

#[test]
fn test_check_file_length_boundary_exactly_2000_ok() {
    let body: String = "fn x() {}\n".repeat(2000);
    let violations = check_file_length("src/big.rs", &body);
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_file_length_counts_non_blank_only() {
    let mut body = String::new();
    for _ in 0..100 {
        body.push_str("fn x() {}\n");
    }
    for _ in 0..500 {
        body.push_str("   \n");
    }
    let violations = check_file_length("src/foo.rs", &body);
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_catches_a_missing_test_module_header() {
    let violations = check_doc_standards(
        "tests/integration/world_smoke.rs",
        "use crate::setup;\nfn run() {}\n",
    );
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("module header"));
}

#[test]
fn test_check_doc_standards_allows_a_good_test_summary() {
    let violations = check_doc_standards(
        "tests/integration/world_smoke.rs",
        "//! Smoke tests for world persistence.\n",
    );
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_needs_no_test_module_header_in_a_tests_rs_file() {
    let violations = check_doc_standards("tests/integration/foo_tests.rs", "use crate::setup;\n");
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_needs_no_test_module_header_in_src() {
    let violations = check_doc_standards("src/narrative/parser_tests.rs", "use crate::setup;\n");
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_doc_standards_rejects_a_multi_line_test_summary() {
    let violations = check_doc_standards(
        "tests/integration/world_smoke.rs",
        "//! Line one of summary.\n\
         //! Line two continues here.\n",
    );
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("multi-line"));
}

#[test]
fn test_check_doc_standards_rejects_the_anchor_but_not_the_header_after_it() {
    let violations = check_doc_standards(
        "tests/integration/world_smoke.rs",
        "//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]\n\
         //! World persistence smoke tests.\n",
    );
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("has a DOC anchor"));
}

#[test]
fn test_check_doc_standards_rejects_a_trivial_test_summary() {
    let violations = check_doc_standards("tests/integration/world_smoke.rs", "//! hi\n");
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("trivial"));
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_rejects_raw_click() {
    let content = "with_test_page(a, b, c, |page, _| async move {\n    \
                   page.locator(\"#x\").await.click(None).await;\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("htmx settle counter"));
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_scans_by_path_not_marker() {
    let content = "custom_entry(|page, _| async move {\n    \
                   page.locator(\"#x\").await.click(None).await;\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 1);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_rejects_raw_set_checked() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   page.locator(\"#c\").await.set_checked(true, None).await;\n});\n";
    let violations =
        check_browser_interactions_use_htmx_settle("browser/prompt_presets.rs", content);
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("set_checked("));
    assert!(violations[0].message.contains("settle-guard-exempt"));
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_allows_trailing_marker() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   page.locator(\"#c\").await.set_checked(true, None).await // settle-guard-exempt: input carries no hx-trigger; form posts via the gated Save click.\n});\n";
    let violations =
        check_browser_interactions_use_htmx_settle("browser/prompt_presets.rs", content);
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_marker_does_not_leak_to_next_line() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   // settle-guard-exempt: (unrelated note)\n    \
                   page.locator(\"#x\").await.click(None).await;\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 1);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_check_substring_needs_the_dot() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   post_action_check(&app, \"/options\").await;\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_rejects_raw_select_option() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   page.locator(\"#s\").await.select_option(\"v\", None).await;\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/options.rs", content);
    assert_eq!(violations.len(), 1);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_rejects_dispatch_event() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   document.querySelector('#s').dispatchEvent(new Event('change'));\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("dispatchEvent("));
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_rejects_request_submit() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   document.getElementById('f').requestSubmit();\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 1);
    assert!(violations[0].message.contains("requestSubmit("));
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_allows_gated_helpers() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   click_and_settle(&page, \"#x\", \"#y\").await;\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_exempts_stub_tier() {
    let content = "with_test_page(a, b, c, |page, _| async move {\n    \
                   page.locator(\"#x\").await.click(None).await;\n});\n";
    let violations =
        check_browser_interactions_use_htmx_settle("browser/stub/dashboard.rs", content);
    assert_eq!(violations.len(), 0);
}

#[test]
fn test_check_browser_interactions_use_htmx_settle_ignores_comments() {
    let content = "with_test_page(x, y, z, |page, _| async move {\n    \
                   // prefer click_and_settle over .click(\n});\n";
    let violations = check_browser_interactions_use_htmx_settle("browser/worlds.rs", content);
    assert_eq!(violations.len(), 0);
}
