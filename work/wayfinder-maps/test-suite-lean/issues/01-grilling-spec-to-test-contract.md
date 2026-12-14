# Decide the spec-to-test contract

Type: grilling (HITL)
Status: claimed

## Question

How should `docs/specs/`, `tests/STRATEGY.md`, and `scripts/validate_feature_spec.py` enforce spec-to-test coverage without locking every route variation and HTML check into a 1:1 test that bloats the build?

Specifically, settle:

1. **Spec granularity (keeping 1 behaviour = 1 scenario = 1 test, spec-first intact):** The owner confirmed keeping spec tests as the main layer (no swing back to Rust unit tests) and keeping 1-to-1 matching between a behaviour in `docs/specs/` and its test (no many-to-one tags). Confirm the rule for writing a scenario at behaviour level rather than micro-variation level.
2. **Replacing per-route "Complete specs" with cross-route rules (`tests/STRATEGY.md`):** Currently every distinct success, refusal, and error response on every route requires its own scenario. Confirm replacing that with one shared contract scenario per cross-cutting mechanism (busy `409`, stale Game `409`, bad ID `400`, panel `500`, JS `reportAnswer`, `#edit-dialog` outside `[data-part]`), keeping per-route scenarios only for route-specific behaviour.
3. **Keeping browser specs strictly for real browser behaviour (`browser_*.md` vs Tier 1 HTTP):** Move pure static HTML and template-attribute sweeps (`slot_sweep.rs` at 13.0 s, `16.17` landmarks) down from `browser_*.md` to Tier 1 HTTP (`<feature>.md`, still spec tests!), keep pure computed-style checks out of `browser_*.md`, and confirm whether we should keep pure JS logic in fast stub browser tests (once harness overhead drops) or ever allow `node --test` JS unit tests.
4. **Hygiene and pruning rules:** Fail `validate_feature_spec.py` on duplicate scenario IDs (`docs/specs/games.md` `20.74`, also [retro ticket 165](../../retro-issue-bucket/issues/165-duplicate-scenario-ids-pass-spec-validation.md)), check `tests/browser/stub/runners.rs` → `run_checks` wiring (surfaced by [ticket 04](04-task-batch-tier-2-browser-runners.md)), add an explicit spec-pruning rule to `tests/STRATEGY.md`, and decide whether `build_history.size_suffix` should stop flagging intentional test-count decreases.

## Context

- Read [integration and browser test review, 2026-12-13](../../../wiki/test-suite-review-2026-12-13.md), `tests/STRATEGY.md`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`, and `scripts/validate_feature_spec.py`.
- Prior decision to keep in mind: on 2026-12-04 ([ticket 25](../../../_closed/unclebob-quality-tools/issues/25-grilling-act-on-redundant-tests.md)), spec tests became the main layer and 919 unpinned unit/storage tests were deleted, while ~300 of 421 HTTP spec tests caught zero unique mutants in that same matrix (`2c629fe0`) but stayed untouched because of spec pinning.
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

Done when each question has an owner answer under `## Answer`, and the implementation + suite-pruning tickets it unblocks are added to the map (graduating the relevant items from `Not yet specified`).
