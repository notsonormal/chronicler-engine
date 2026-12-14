# Move markup checks to tier 1 and style-only checks to `layout.rs`

Type: task (AFK)
Status: resolved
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

## Answer

Done on branch `test-suite-lean/10-markup-and-style-checks`.

- **HTML parser helper (`Cargo.toml`, `Cargo.lock`, `tests/http/support/html_structure.rs`):** Added `scraper = { version = "0.29", default-features = false, features = ["errors"] }` under `[dev-dependencies]` and created `tests/http/support/html_structure.rs` for document, fragment, direct-child, parent, label, and text assertions.
- **Moved static markup scenarios to Tier 1 HTTP:**
  - `docs/specs/browser_dashboard.md` `16.17` moved to `docs/specs/dashboard.md` `Scenario 39.27` (`test_the_shell_exposes_a_main_landmark_and_a_labelled_command_input` in `tests/http/dashboard.rs`; skipped `39.24`–`39.26` because `turn-flow/integration` declares those numbers).
  - `docs/specs/browser_screen.md` `44.45` moved to `docs/specs/screen.md` `Scenario 45.30` (`test_each_form_with_its_own_slot_or_report_slot_panel_renders_one_slot` in `tests/http/screen_load.rs`).
  - `docs/specs/browser_screen.md` `44.46` moved to `docs/specs/screen.md` `Scenario 45.31` (`test_each_control_that_opens_the_dialog_renders_a_unique_id` in `tests/http/screen_load.rs`).
- **Story-log edit slot and `tests/browser/stub/slot_sweep.rs`:** `NarrationLogTemplate` renders `.edit-actions` and `[data-error-slot]` on the server. `showEditForm` in `assets/dashboard-story-log.js` only replaces `.text` with `#edit-textarea` and sets `data-editing`, while live edit error routing stays tested under `docs/specs/browser_story_log.md` `Scenario 30.25`. Moving the static slot check to Tier 1 left nothing in `tests/browser/stub/slot_sweep.rs`, so the file and its wiring were deleted.
- **Retired style-only browser scenarios moved untagged to `tests/browser/stub/layout.rs`:**
  - `docs/specs/browser_dashboard.md` `16.41` -> `check_generation_error_is_drawn_in_the_error_colour_and_reads_without_details`
  - `docs/specs/browser_dashboard.md` `16.43` -> `check_the_longest_failure_sentence_of_each_kind_reads_in_full`
  - `docs/specs/browser_dashboard.md` `16.52` -> `check_the_open_dialog_is_centred_in_the_viewport`
  - `docs/specs/browser_dashboard.md` `16.80` -> `check_a_long_sentence_without_details_reads_in_full`
  - `docs/specs/browser_autoplay.md` `42.10` -> `check_the_budget_field_carries_the_visible_label_cycles`
  - `docs/specs/browser_story_log.md` `30.28` -> `check_author_images_fill_the_column_under_the_height_limit`
  - `docs/specs/browser_rewrite.md` `48.3` -> `check_the_story_log_and_the_panel_split_the_width_in_half` (moved out of `tests/browser/rewrite.rs`)
- **Rebalanced stub batches:** Updated `tests/browser/stub/runners.rs` across eight batches (`batch_1` 31, `batch_2` 30, `batch_3` 30, `batch_4` 31, `batch_5` 29, `batch_6` 30, `batch_7` 32, `batch_8` 30).
- **Verification:**
  - `python scripts/validate_feature_spec.py`: `712` declared, `712` covered, `0` gaps, `0` orphans, `0` surface mismatches.
  - Full gate (`python build.py`, log `logs/build_20261214_213431_1325503.log`): exited `0` in `264.01s`. `guardrails` passed (`260` tests), `integration` passed (`905` tests, `2` `--llm-only` skipped), and `browser` passed (`13` tests in `187.848s` nextest / `191.01s` step under load `4.08` to `13.28`, against the `1ba2812b` baseline of `200–228 s` and `slot_sweep.rs` at `13.0 s`). An earlier standalone `python build.py browser` run before the final review polish (`logs/build_20261214_212422_1295246.log`) finished in `166.768s` nextest / `170.10s` step under load `8.64` to `12.10`.

