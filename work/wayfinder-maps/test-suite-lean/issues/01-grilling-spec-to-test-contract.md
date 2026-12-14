# Decide the spec-to-test contract

Type: grilling (HITL)
Status: resolved

## Question

How should `docs/specs/`, `tests/STRATEGY.md`, and `scripts/validate_feature_spec.py` enforce spec-to-test coverage without locking every route variation and HTML check into a 1:1 test that bloats the build?

Specifically, settle:

1. **Spec granularity (keeping 1 behaviour = 1 scenario = 1 test, spec-first intact):** The owner confirmed keeping spec tests as the main layer (no swing back to Rust unit tests) and keeping 1-to-1 matching between a behaviour in `docs/specs/` and its test (no many-to-one tags). Confirm the rule for writing a scenario at behaviour level rather than micro-variation level.
2. **Replacing per-route "Complete specs" with cross-route rules (`tests/STRATEGY.md`):** Currently every distinct success, refusal, and error response on every route requires its own scenario. Confirm replacing that with one shared contract scenario per cross-cutting mechanism (busy `409`, stale Game `409`, bad ID `400`, panel `500`, JS `reportAnswer`, `#edit-dialog` outside `[data-part]`), keeping per-route scenarios only for route-specific behaviour.
3. **Keeping browser specs strictly for real browser behaviour (`browser_*.md` vs Tier 1 HTTP):** Move pure static HTML and template-attribute sweeps (`slot_sweep.rs` at 13.0 s, `16.17` landmarks) down from `browser_*.md` to Tier 1 HTTP (`<feature>.md`, still spec tests!), keep pure computed-style checks out of `browser_*.md`, and confirm whether we should keep pure JS logic in fast stub browser tests (once harness overhead drops) or ever allow `node --test` JS unit tests.
4. **Hygiene and pruning rules:** Fail `validate_feature_spec.py` on duplicate scenario IDs (`docs/specs/games.md` `20.74`, also retro ticket 165, now moved out in the [retro map](../../retro-issue-bucket/map.md)), check `tests/browser/stub/runners.rs` → `run_checks` wiring (surfaced by [ticket 04](04-task-batch-tier-2-browser-runners.md)), add an explicit spec-pruning rule to `tests/STRATEGY.md`, and decide whether `build_history.size_suffix` should stop flagging intentional test-count decreases.

## Context

- Read [integration and browser test review, 2026-12-13](../../../wiki/reports/test-suite-review-2026-12-13.md), `tests/STRATEGY.md`, `docs/diataxis/reference/coding_standards/integration_test_standards.md`, and `scripts/validate_feature_spec.py`.
- Prior decision to keep in mind: on 2026-12-04 ([ticket 25](../../../_closed/unclebob-quality-tools/issues/25-grilling-act-on-redundant-tests.md)), spec tests became the main layer and 919 unpinned unit/storage tests were deleted, while ~300 of 421 HTTP spec tests caught zero unique mutants in that same matrix (`2c629fe0`) but stayed untouched because of spec pinning.
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

Done when each question has an owner answer under `## Answer`, and the implementation + suite-pruning tickets it unblocks are added to the map (graduating the relevant items from `Not yet specified`).

## Answer

Owner decisions on 2026-12-13 (an `/lplan` session at `chronicler-engine@3f32c5be`). Facts measured on that tree: 699 of 720 scenarios had exactly one tagged test, 21 had 2–4, and no test carried two tags. `docs/specs/screen.md` already held cross-route Properties (I.1–I.7) and sweep scenarios (45.3, 45.4, 45.17, 45.20, 45.23) whose route tables are checked against the router. `tests/http/` had no HTML parser.

1. **One scenario = exactly one test, enforced.** `validate_feature_spec.py` fails when a scenario has more than one tagged test or a test carries more than one tag. The 20 scenarios with extra tests (actions.md 2.5; autoplay.md 41.8, 41.9, 41.13, 41.18, 41.22, 41.23; browser_autoplay.md 42.5; browser_dashboard.md 16.40, 16.73, 16.74; browser_rewrite.md 48.32; dashboard.md 39.20; failure_display.md 38.14, 38.21; prompt_presets.md 21.25, 21.37; screen.md 45.17; story_log.md 8.16; worlds.md 25.5) get their tests merged or are split into scenarios. `tests/STRATEGY.md` drops "Several tests may carry the tag of one scenario".
2. **Shared responses are stated once and swept once (HTTP).** "Complete specs" changes: a route's spec covers only its route-specific responses. A response from a shared mechanism (busy `409`, stale Game `409`, bad message `400`/`422`, `415`, `403`, failed part `500`) is a Property of the spec that owns the mechanism (`screen.md`), checked by one sweep scenario whose route table is checked against the router. The busy sweep grows to every write route and checks that the busy refusal comes before other checks. Per-route repeats (3.4, 12.1, 15.1, 24.21, 41.8, 47.32, 47.39, 8.18, 36.8, and repeated typed-name/duplicate-name/error-fragment rules) are then deleted.
3. **Same rule for client failure reporting (browser).** One sweep scenario (grown from browser_dashboard.md 16.73) covers `reportAnswer` routing: a refusal goes to the notice, an invalid answer of a typed form goes to its slot. A control keeps its own scenario only for an effect beyond the report (keeps typed text, re-enables Send, keeps the preview). Which scenarios stay is decided in a browser pruning grilling, per the map's pruning rule.
4. **Granularity.** A scenario states one "when X, then Y" rule that the client observes. A new scenario needs a different response, state change, or client effect. Another input that follows the same rule extends the existing test (another pass of its loop) or gets no end-to-end test. Mutation uniqueness is not the criterion.
5. **Static markup checks move to tier 1 through their spec.** browser_screen.md 44.45 (one error slot per form), 44.46 (unique dialog-opener ids) and browser_dashboard.md 16.17 (main landmark, labelled command input) move to `screen.md` / `dashboard.md` and become `tests/http/` tests that read the shell, `GET /screen` parts and each dialog URL. The surface rule stays. `scraper` is added as a dev-dependency for tier-1 structure checks. The "entry in edit" part of 44.45 stays in the browser tier if the edit form exists only after client JS runs.
6. **Style-only checks go to `layout.rs`, untagged; JS logic stays in tier-2 stub tests.** The 6 browser scenarios that assert only computed style, size or position lose their scenario, and their checks move to `tests/browser/stub/layout.rs`. No `node --test` JS unit tests.
7. **A rule for removing scenarios in `tests/STRATEGY.md`.** A scenario is removed when a sweep covers it, when another scenario states the same rule, or when it asserts markup or content rather than behaviour. Its test goes in the same commit, and its number is never reused. `build_history.size_suffix` stays as it is (it only prints the delta and never fails).
8. **Scenario numbers are unique per spec file, not across specs (owner's change to the proposal).** `validate_feature_spec.py` fails on a number declared twice in one file. Only the second `20.74` in `games.md` is renumbered, with its tag. `settings.md` keeps 20.9, 20.10 and 20.61.
9. **Runner wiring needs no new check.** `tests/STRATEGY.md` names clippy's dead-code lint as the check that each module's `run_checks` is called (ticket 04 review, `064cec19`; confirm with a quick test in the build).
10. **Graduation.** Four tickets follow on the map: the contract build, the HTTP shared-rule cleanup, the tier-1 move of markup checks with the style-only moves, and the browser pruning grilling.
11. **Every scenario reference names its spec file, enforced in `tests/` and `docs/specs/`.** A `Scenario N.N` / `SCENARIO N.N` mention fails unless a spec file name is on the same line (one violation at `3f32c5be`: `tests/browser/prompt_presets.rs:8`). Bare numbers without the word "Scenario" stay review-only. `work/` is history and is exempt. `scripts/validate_docs.py` already forbids scenario citations in `docs/diataxis/`.
12. **The `N.M` format stays.** No renumbering. A new scenario takes the next free number under its file's highest prefix.
