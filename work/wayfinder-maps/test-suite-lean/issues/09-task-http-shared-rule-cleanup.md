# Delete HTTP repeats of the shared rules

Type: task (AFK)
Status: open
Blocked by: 08

## Question

Apply answer 2 of [Decide the spec-to-test contract](01-grilling-spec-to-test-contract.md) to `tests/http/` and the HTTP specs: grow the sweeps so each shared mechanism is checked on every route it applies to, then delete the per-route scenarios and tests that repeat a sweep. Also shrink oversized test data.

## Scope

- Grow the busy sweep in `docs/specs/screen.md` / `tests/http/screen.rs` to every write route, with a body that would otherwise fail a later check, so it also proves that the busy refusal comes first (replacing "before the other checks" scenarios such as story_log.md 8.18, swipe_switch.md 36.8 and rewrite.md 47.32). Add a Property for the order to `screen.md` if none states it.
- Delete the per-route repeats of the sweeps: candidates at `3f32c5be` are actions.md 3.4, swipe_new.md 12.1, retrigger.md 15.1, options.md 24.21, autoplay.md 41.8, rewrite.md 47.32 and 47.39, story_log.md 8.18, swipe_switch.md 36.8, and the repeated typed-name / duplicate-name / error-fragment / bad-message scenarios the [2026-12-13 review](../../../wiki/reports/test-suite-review-2026-12-13.md) counted (~32–40 tests). Keep any part of a scenario that is route-specific (answer 4).
- Shrink oversized test data without losing the rule: the 2,000-Message `LONG` seed in `tests/http/story_memory/` and the 12-boot loops (`races.rs`, `answer_words.rs`, `changes.rs`).
- Split the merged scenarios that state several rules (the Granularity rule: a different response is a different rule). The 2026-12-14 review of `test-suite-lean/integration` found worlds.md 25.5 (200, 400, unknown 400 and a 500 that is a shared-mechanism response), autoplay.md 41.9 (400s and a run that starts) and prompt_presets.md 21.25 (a 200 and a 400). Each was already one scenario with several blocks, so [Implement the spec-to-test contract](08-task-implement-spec-to-test-contract.md) merged their tests instead of splitting them.
- Follow the removal rule (answer 7): delete the test with its scenario; never reuse its number.
- Out of scope: moving scenarios to Rust unit tests (map Out of scope).

## Done when

- Each deleted scenario is listed with the sweep or scenario that covers it in the resolution comment.
- `python scripts/validate_feature_spec.py` and `python build.py --no-browser` pass; `integration` wall time recorded against the `1ba2812b` baseline (21–30 s uncontended).
- `/simple-after-plan` ran before reporting done.
