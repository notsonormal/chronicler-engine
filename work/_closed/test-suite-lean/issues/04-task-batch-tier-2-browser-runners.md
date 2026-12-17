# Consolidate Tier-2 browser runners into balanced buckets

Type: task (AFK)
Status: resolved

## Question

Merge the 31 `run_*` `#[tokio::test]` entrypoints under `tests/browser/stub/` into roughly 6–9 balanced runners (~20–30 checks per runner) so `python build.py browser` cuts ~22–25 cold Chromium + Playwright launches without changing any test assertions or `docs/specs/browser_*.md` scenarios.

## Context

- At `chronicler-engine@1ba2812b` ([integration and browser test review, 2026-12-13](../../../wiki/reports/test-suite-review-2026-12-13.md)), `tests/browser/stub/` ran 31 `run_*` entrypoints across `test-threads = 3` (`.config/nextest.toml:9`), paying 82.5 CPU-test-s (mean 2.66 s/runner) in Chromium launch/teardown overhead. Ten runners executed 4 or fewer checks (`swipes.rs` 1; `announcements.rs`, `options.rs`, `slot_sweep.rs` 2 each; `htmx_events.rs`, `screen_morph.rs`, `worlds.rs`, `dashboard::chrome` 3 each; `drafts.rs`, `prompt_presets.rs`, `failure_display::banner` 4 each).
- Keep every `check_*` function and its `SCENARIO:` tag intact; `scripts/validate_feature_spec.py` (`find_unwired_checks`) requires every `check_*` to be wired into a `run_*` runner, and `TAG_EXEMPT_FILES` (`layout.rs`, `htmx_events.rs`) must still pass `spec-coverage`.
- Keep every bucket well under `.config/nextest.toml`'s 180 s `slow-timeout` for `test(/run_/)`, and balanced across 3 threads so no single straggler stretches the tail.
- Check `tests/STRATEGY.md` ("Stub-tier shape") and `docs/diataxis/reference/coding_standards/integration_test_standards.md` to confirm whether their runner-naming notes need a small wording update to match grouped runners.
- Run `/simple-after-plan` before reporting done.

## Done when

- `tests/browser/stub/` launches ~6–9 Chromium runners instead of 31, with all 236 `check_*` functions still wired and passing.
- `python scripts/validate_feature_spec.py` passes with 0 gaps, 0 orphans, 0 unwired checks.
- `python build.py browser` and `python build.py clippy` pass, with before/after `browser` wall time and per-runner durations recorded under `## Answer`.

## Answer

Built on branch `test-suite-lean/04-batch-tier-2-runners` (`409de169`, `3ca37c7e`, `064cec19`) and merged to `main` at `8a279538` on 2026-12-13 (worktree removed).

- **Structure:** Created `tests/browser/stub/runners.rs` with **8** balanced `#[tokio::test]` buckets (`run_stub_batch_1` through `run_stub_batch_8`, 28–31 checks each) and converted all 28 stub modules to `pub(super) async fn run_checks(runner: &mut StubRunner)`. Updated `tests/STRATEGY.md` ("Stub-tier shape") to describe `runners.rs` and `run_checks`. Zero `check_*` assertions or `SCENARIO:` tags changed.
- **Runner count:** `31` stub + `18` Tier-3 = `49` -> **`8` stub + `18` Tier-3 = `26`** (23 cold Chromium launches removed; all 236 `check_*` functions executed and passed; `validate_feature_spec.py` reported `720 declared, 720 covered, 0 gap(s), 0 orphan(s), 0 untagged, 0 unwired, 0 surface mismatch(es)`).
- **`/simple-after-plan` verification:**
  - Comment cleanup (`3ca37c7e`): 156 comment lines deleted and 9 blocks shortened across 23 stub files (all verified under the KEEP test).
  - Code review (`064cec19`): fixed Standards findings — renamed `run_dashboard_and_inputs` (glossary clash with `Input`) and misleading partial names to `run_stub_batch_1`–`8`, added the missing `why` clause on `story_log.rs:1040`, and aligned `tests/STRATEGY.md`. Rejected Spec reviewer's judgement call on `validate_feature_spec.py` not checking `runners.rs` because `tests/browser/mod.rs` has no `#![allow(dead_code)]`, so `clippy -D warnings` enforces that every `pub(super) async fn run_checks` is called.
  - Full gate (`python build.py`, log `logs/build_20261213_183400_3985165.log`): passed (`260` guardrails, `993` integration / `3` skipped, `26` browser).
- **Timings:** Under comparable concurrent host load (immediately after the unbatched 49-runner full gate on `test-suite-lean/05-remove-settings-test-guard`), the `browser` step dropped from **`291.86s`** (`49` runners) to **`213.31s`** (`26` runners, **-78.5 s / -27 %**). Per-bucket durations from `tmp/junit-t04-full-gate.xml` (`450.98s` total stub CPU-test-s vs `496.56s` at `1ba2812b`):
  - `run_stub_batch_3`: `61.559s` (`story_log_edit`, `screen_keeps`, `swipes`, `worlds` — 30 checks)
  - `run_stub_batch_1`: `60.529s` (`screen`, `screen_morph`, `screen_saves` — 31 checks)
  - `run_stub_batch_6`: `60.075s` (`dialog`, `action_controls`, `drafts`, `options` — 30 checks)
  - `run_stub_batch_4`: `57.468s` (`failure_display`, `form_failures`, `prompt_presets`, `announcements` — 29 checks)
  - `run_stub_batch_5`: `56.257s` (`story_log`, `reports`, `llm_messages` — 29 checks)
  - `run_stub_batch_2`: `55.427s` (`layout`, `slot_sweep`, `htmx_events` — 28 checks)
  - `run_stub_batch_7`: `50.887s` (`games`, `game_header`, `game_settings` — 28 checks)
  - `run_stub_batch_8`: `48.779s` (`dashboard`, `autoplay`, `slash_menu`, `settings` — 31 checks)
