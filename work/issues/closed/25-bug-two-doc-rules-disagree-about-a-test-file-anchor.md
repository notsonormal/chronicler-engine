# Two doc rules disagree about a DOC anchor in a test file, and the exemption list matches by substring

Source: the guardrail audit of 2026-11-28, re-verified at HEAD `e42069cf`

## The defect

**1. Two rules disagree about the same fact.** `guardrails_doc_standards_tests` (`tests/infrastructure/guardrails/mod.rs:240-250`) runs `check_doc_standards` over every file under `tests/`. That rule errors when a test file's first line starts with `//! [DOC:` (`structure.rs:44-52`).

`guardrails_test_module_header` (`mod.rs:334`) runs `check_test_module_header`. That rule has a branch which parses exactly the same anchor off a test file's first line (`structure.rs:354` onward). Because the first rule fails the build, no committed test file can carry the anchor. The second rule's branch can therefore never be exercised. Both rules are reachable code, and they cannot both be right.

**2. The module-doc exemption matches a substring, not a path component.** `is_module_doc_exempt` (`structure.rs:8-16`) tests `normalized.contains(exempt)` against `MODULE_DOC_EXEMPTIONS = ["lib.rs", "main.rs", "test_support/"]`. Any path that contains one of those strings is exempt. `src/domain/mylib.rs` contains `lib.rs`, so it escapes the module-doc standard. The same weakness applies to `test_support/`, which matches anywhere in a path.

## Impact

Low on its own. It matters because both defects make the doc rules report something other than what they check. One rule exists only to be contradicted. One exemption can be entered by choosing a file name.

## Done when

- One rule owns the question of whether a test file may carry a DOC anchor, and the other defers to it or is deleted.
- The exemption compares a path component or an exact file name, not a substring.
- A test shows that `src/domain/mylib.rs` is not exempt.

## Closing comment (2026-11-29)

Closed by [issue 46](46-task-no-file-header-in-unit-test-files.md). `check_doc_standards` owns the anchor question for a test file, and `test_module_header` lost its DOC branch. `is_module_doc_exempt` compares exact files (`lib.rs`, `main.rs`) and the `test_support/` prefix. A test shows that `src/domain/mylib.rs` is not exempt.
