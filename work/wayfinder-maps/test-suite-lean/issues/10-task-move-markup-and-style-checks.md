# Move markup checks to tier 1 and style-only checks to `layout.rs`

Type: task (AFK)
Status: open
Blocked by: 08

## Question

Apply answers 5 and 6 of [Decide the spec-to-test contract](01-grilling-spec-to-test-contract.md): move the static markup checks out of Playwright into `tests/http/`, and move the style-only browser scenarios to untagged `layout.rs` checks.

## Scope

- Add `scraper` as a dev-dependency (tests only) and a small helper in `tests/http/support/` for parent/child structure checks.
- Move browser_screen.md 44.45 (one error slot per form), 44.46 (unique dialog-opener ids) and browser_dashboard.md 16.17 (main landmark, labelled command input) into `docs/specs/screen.md` / `docs/specs/dashboard.md` under new numbers of those files. Their tests read the shell, each `GET /screen` part and each dialog URL. Delete `tests/browser/stub/slot_sweep.rs` checks that the HTTP tests replace. If the story-log "entry in edit" slot only exists after client JS runs, keep that one part as a browser scenario.
- Find the browser scenarios that assert only computed style, size or position (the [2026-12-13 review](../../../wiki/reports/test-suite-review-2026-12-13.md) counted 6, against `integration_test_standards.md` "Layout-only checks"); remove their scenarios and move their checks into `tests/browser/stub/layout.rs`, untagged.
- Retire the old numbers per the removal rule (answer 7).

## Done when

- `python scripts/validate_feature_spec.py`, `python build.py integration` and `python build.py browser` pass.
- `browser` wall time recorded against the `1ba2812b` baseline (200–228 s) and against `slot_sweep.rs` at 13.0 s.
- `/simple-after-plan` ran before reporting done.
