# Decide the spec-to-test contract

Type: grilling (HITL)
Status: open

## Question

How should `docs/specs/`, `tests/STRATEGY.md`, and `scripts/validate_feature_spec.py` enforce spec-to-test coverage without locking every route variation and HTML check into a 1:1 test that bloats the build?

Specifically, settle:

1. **Cardinality (`SCENARIO` tags vs tests):** Keep strict 1-scenario-to-1-test, allow one test (or table-driven contract test) to cite multiple scenarios (`SCENARIO: 25.1, 25.2`), or replace per-case scenario IDs with coarser workflow/contract scenarios?
2. **Scope of "Complete specs" (`tests/STRATEGY.md`):** Currently every distinct success, refusal, and error response on every route requires its own scenario, which multiplies shared extractor/gate/error checks across `screen.md` and per-feature specs. What belongs in a spec scenario vs a shared route-table test vs a unit test?
3. **The `browser_*.md` surface wall (`find_surface_violations` in `scripts/validate_feature_spec.py`):** Today `browser_*.md` scenarios can only be covered in `tests/browser/`, which traps static HTML and template-attribute sweeps (`slot_sweep.rs` at 13.0 s, `16.17` landmarks) inside Playwright. Should we move static-HTML scenarios into `<feature>.md` (Tier 1), relax the surface check, or define a clearer boundary between HTTP-observed and DOM-observed specs?
4. **Enforcing the unit-test exception list and duplicate-ID hygiene:** Should `docs/specs/` stop declaring scenarios for functions already on `tests/STRATEGY.md`'s unit-test exception list (`HistoryCut::of`, `TokenBudget`, `game_rules::apply`, `parse_options`, `failure_body_head`, `HarperTextChecker`), and should `validate_feature_spec.py` fail on duplicate scenario IDs (such as `docs/specs/games.md` `20.74`, declared at `:352` and `:537`)?
5. **Epilogue test-count signal:** `build_history.size_suffix` flags any drop in test count as a warning. Should it stop treating intentional pruning/consolidation as a regression signal, or stay as a simple delta?

## Context

- Read [integration and browser test review, 2026-12-13](../../../wiki/test-suite-review-2026-12-13.md), `tests/STRATEGY.md`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`, and `scripts/validate_feature_spec.py`.
- Prior decision to keep in mind: on 2026-12-04 ([ticket 25](../../../_closed/unclebob-quality-tools/issues/25-grilling-act-on-redundant-tests.md)), spec tests became the main layer and 919 unpinned unit/storage tests were deleted, while ~300 of 421 HTTP spec tests caught zero unique mutants in that same matrix (`2c629fe0`) but stayed untouched because of spec pinning.
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

Done when each question has an owner answer under `## Answer`, and the implementation + suite-pruning tickets it unblocks are added to the map (graduating the relevant items from `Not yet specified`).
