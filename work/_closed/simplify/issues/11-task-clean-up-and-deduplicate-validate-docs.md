# Clean up and deduplicate validate_docs.py

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

How do we remove dead code from `scripts/validate_docs.py`, stop duplicating rules owned by Rust guardrails and `extract_http_routes.py`, and cover its untested link rules?

## Context

From [scripts-audit.md](../assets/scripts-audit.md) (ticket 05):

- `scripts/validate_docs.py` (1,441 lines) carries `WARNING` severity, `warning_count`, and `--strict`, yet no rule in the file ever emits `WARNING`.
- The `arc52:` front-matter rule checks a key that 0 of 32 Diátaxis docs use.
- `check_doc_anchors` and `check_test_support_rules` duplicate `[DOC: ...]` path-form rules already enforced by Rust `tests/infrastructure/guardrails/structure.rs` in the same gate. Only the missing-file check is unique to Python.
- 89 lines of `validate_docs.py` re-parse `http_routes.md` and re-implement `:param` route matching, creating a second route authority alongside `scripts/extract_http_routes.py`.
- The three link rules (`BROKEN_MARKDOWN_LINK`, `STANDARD_PLAN_LINK`, `STANDARD_DOC_BODY_REFERENCE`, 239 lines total) have zero unit tests in `scripts/tests/test_validate_docs.py`.

## Scope

1. Remove `WARNING` severity, `warning_count`, and `--strict` from `scripts/validate_docs.py`. Update any caller that passes `--strict` (for example `.agents/skills/chronicler-docs-hygiene/SKILL.md`).
2. Remove the unused `arc52:` front-matter rule and its tests.
3. Verify that Rust `tests/infrastructure/guardrails/structure.rs` covers all DOC-anchor path-form and test-support rules, then remove the duplicated checks from `scripts/validate_docs.py` while keeping the missing-file existence check.
4. Move the HTTP route-table parsing and matching helpers (`load_route_table`, `route_prefixes`, `route_pattern`, `route_is_listed`, and `TestRouteCheck`) into `scripts/extract_http_routes.py` so one module owns HTTP routes. Keep the doc route check running in the gate.
5. Write failing regression tests first for every form of `BROKEN_MARKDOWN_LINK`, `STANDARD_PLAN_LINK`, and `STANDARD_DOC_BODY_REFERENCE`. Then collapse the three overlapping link checks into one clear rule while keeping every tested case green.

Out of scope: `build.py` and the other scripts in ticket 10, and the shared Rust lexer in `verify_coverage.py`.

## Done when

- Dead `WARNING`/`--strict` plumbing, the `arc52:` rule, and duplicate DOC-anchor path checks are gone.
- `scripts/extract_http_routes.py` is the single authority for HTTP route parsing and matching, and docs are still checked against it in the gate.
- Every link-rule form has regression tests in `scripts/tests/test_validate_docs.py`.
- `python build.py --no-browser` passes cleanly.

## Answer

Merged into `main` as `196192a6` (−393 net lines across 5 files). `scripts/extract_http_routes.py` owns HTTP route parsing and matching, and `validate_docs.py` runs one unified `check_links` pass backed by 24 new link-rule tests.
