# Consolidate Tier-2 browser runners into balanced buckets

Type: task (AFK)
Status: claimed

## Question

Merge the 31 `run_*` `#[tokio::test]` entrypoints under `tests/browser/stub/` into roughly 6–9 balanced runners (~20–30 checks per runner) so `python build.py browser` cuts ~22–25 cold Chromium + Playwright launches without changing any test assertions or `docs/specs/browser_*.md` scenarios.

## Context

- At `chronicler-engine@1ba2812b` ([integration and browser test review, 2026-12-13](../../../wiki/test-suite-review-2026-12-13.md)), `tests/browser/stub/` ran 31 `run_*` entrypoints across `test-threads = 3` (`.config/nextest.toml:9`), paying 82.5 CPU-test-s (mean 2.66 s/runner) in Chromium launch/teardown overhead. Ten runners executed 4 or fewer checks (`swipes.rs` 1; `announcements.rs`, `options.rs`, `slot_sweep.rs` 2 each; `htmx_events.rs`, `screen_morph.rs`, `worlds.rs`, `dashboard::chrome` 3 each; `drafts.rs`, `prompt_presets.rs`, `failure_display::banner` 4 each).
- Keep every `check_*` function and its `SCENARIO:` tag intact; `scripts/validate_feature_spec.py` (`find_unwired_checks`) requires every `check_*` to be wired into a `run_*` runner, and `TAG_EXEMPT_FILES` (`layout.rs`, `htmx_events.rs`) must still pass `spec-coverage`.
- Keep every bucket well under `.config/nextest.toml`'s 180 s `slow-timeout` for `test(/run_/)`, and balanced across 3 threads so no single straggler stretches the tail.
- Check `tests/STRATEGY.md` ("Stub-tier shape") and `docs/diataxis/reference/coding_standards/integration_test_standards.md` to confirm whether their runner-naming notes need a small wording update to match grouped runners.
- Run `/simple-after-plan` before reporting done.

## Done when

- `tests/browser/stub/` launches ~6–9 Chromium runners instead of 31, with all 236 `check_*` functions still wired and passing.
- `python scripts/validate_feature_spec.py` passes with 0 gaps, 0 orphans, 0 unwired checks.
- `python build.py browser` and `python build.py clippy` pass, with before/after `browser` wall time and per-runner durations recorded under `## Answer`.
