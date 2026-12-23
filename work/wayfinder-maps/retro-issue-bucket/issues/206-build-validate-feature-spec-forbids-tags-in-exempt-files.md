# `scripts/validate_feature_spec.py` allows `SCENARIO:` tags inside `TAG_EXEMPT_FILES`

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `scripts/validate_feature_spec.py` fail when any file listed in `TAG_EXEMPT_FILES` (such as `tests/browser/stub/layout.rs`) carries a `SCENARIO:` tag, turning `tests/STRATEGY.md` §`Layout-only checks` from `review-only` into an automated `spec-coverage` check?

## Context

Source: `/retro` 2026-12-16 of the Issues 88/89/95 session (`82fb41cc-64a7-435f-8be4-b2599d0846a7`, `1960a1a7-e580-43eb-ab6f-2fecc0484f3f` Standards review, `477711ae-3c24-4cfb-89dc-478e7bba9f45` fix commit `5079b9db`).

- **Known:** `tests/STRATEGY.md:160-162` states that layout-only checks go in `tests/browser/stub/layout.rs` and have no spec scenario (`**Check:** review-only.`). `tests/STRATEGY.md:241-246` and `scripts/validate_feature_spec.py:70-83` list `TAG_EXEMPT_FILES` (`htmx_events.rs`, `layout.rs`, `check_reports_tests.rs`), each documented with `"no spec link — ..."`. Currently zero `SCENARIO:` tags exist in those three files.
- **Known:** `scripts/validate_feature_spec.py:179-181` only skips `TAG_EXEMPT_FILES` in `find_untagged_tests()`, and `main()` (`:355-456`) never checks whether an exempt file contains `SCENARIO:` annotations.
- **Known:** In Issue 95, `82fb41cc` declared `Scenario 16.106` in `docs/specs/browser_dashboard.md` and tagged `check_compact_action_bar_fits_desktop_tablet_and_phone` in `tests/browser/stub/layout.rs:1616`. `spec-coverage` passed (`logs/build_20261216_181014_170161.log`), forcing the Standards and Spec reviews and a post-review fix round (`5079b9db`) to remove `Scenario 16.106` from both files.

## Done when

1. `scripts/validate_feature_spec.py` fails with a clear violation message whenever a file in `TAG_EXEMPT_FILES` contains any `SCENARIO:` annotation.
2. `scripts/tests/test_validate_feature_spec.py` adds a test that fails on the old code when a `TAG_EXEMPT_FILES` file carries a `SCENARIO:` tag.
3. `tests/STRATEGY.md:160-162` and `:232-246` update `**Check:** review-only.` for `Layout-only checks` to state that `spec-coverage` fails when an exempt file carries a `SCENARIO:` tag, and `python build.py py-tests` and `python build.py spec-coverage` pass.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go's spec coverage check has no exempt list. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
