# Delete HTTP repeats of the shared rules

Type: task (AFK)
Status: resolved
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

## Answer

Built on branch `test-suite-lean/09-http-shared-rule-cleanup` (left ready for slice merge; `integration` and `main` not modified).

### Shared sweeps grown and added (`docs/specs/screen.md`, `tests/http/screen.rs`, `tests/http/screen_load.rs`, `tests/http/answer_words.rs`)

- **Busy ordering and coverage (`I.2`, `Scenario 45.3`, `Scenario 45.17`):** Updated `Property I.2` to record the exact busy-check order (`POST /action/check` runs Text Check first on non-slash input and returns `200` on an issue; `POST /autoplay` validates cycle count first per `Scenario 41.9` of `docs/specs/autoplay.md`; `POST /games/:id/settings` parses settings, checks Display name, checks Game existence, and checks presets first). Classified all 35 router `POST` routes via `assert_busy_routes_match_router()` (`12` Job-busy, `1` Autoplay-only-busy, `22` non-busy). Verified idle probes fail later checks without `"Still thinking..."`, then tested those bodies under a held Job (`409`, lines 1–2, `X-Revision`, no status markup, no writes) and shared `run_under_paused_autoplay` across `45.3` and `45.17` for `/autoplay` and `/games/:id/settings`.
- **No active Game (`I.8`, `Scenario 45.29`):** Added `Property I.8` and `Scenario 45.29` (checked against `game_bound_routes_of_router()`), verifying all Game-bound `POST` routes and `GET /debug/is_busy` answer `400` naming `No active game` when no Game is active.
- **Last-Message staleness (`I.9`, `Scenario 45.28`):** Added `Property I.9` and `Scenario 45.28`, sweeping all 8 last-Message routes (`/history/delete`, `/swipe/new`, `/retrigger`, `/message/:id/swipe/:index`, `/rewrite`, `/rewrite/new-draft`, `/rewrite/show`, `/rewrite/use`) with both an older Message id and a deleted Message id (`409` `"The last Message changed..."` / `"The page showed a Message that is no longer the last one."`).
- **Screen and answer-word sweeps (`45.11`, `45.18`, `45.19`, `45.20`, `45.22`, `45.23`):** Expanded `45.11` (`tests/http/screen_load.rs`) to check `HX-Reswap` absent on `/screen?parts=header,settings`, broken `visual-sidebar` (`500`, `error-message`, no panel markup), and failing `settings`, `prompt-presets`, `worlds`, and `games` panels. Expanded `45.18`–`45.23` (`tests/http/answer_words.rs`) to cover `HX-Reswap` absent, all 7 missing-item `POST` routes + `/history/:id`, all 6 missing-record `GET` openers, all 6 typed-name create/edit `"<b>"` error checks, all 7 missing/non-numeric `message` routes, and 20 storage-failure cases in `45.22` (plus verifying the failed text-check save preserves `TextCheckMode::Disabled`).

### Deleted scenarios and covering sweep or kept scenario

- **Busy 409 / busy-before-other-checks (covered by `Scenario 45.3` and `Scenario 45.17`, `docs/specs/screen.md`):**
  - `docs/specs/actions.md` `3.4` (`tests/http/races.rs`) -> `45.3`
  - `docs/specs/options.md` `24.21` (`tests/http/races.rs`) -> `45.3`
  - `docs/specs/story_log.md` `8.7` and `8.18` (`tests/http/races.rs`) -> `45.3`
  - `docs/specs/swipe_switch.md` `36.3` and `36.8` (`tests/http/races.rs`) -> `45.3`
  - `docs/specs/swipe_new.md` `12.1` (`tests/http/swipe_new.rs`) -> `45.3`
  - `docs/specs/retrigger.md` `15.1` (`tests/http/retrigger.rs`) -> `45.3`
  - `docs/specs/autoplay.md` `41.8` (`tests/http/autoplay/run.rs`) -> `45.3` & `45.17`
  - `docs/specs/rewrite.md` `47.32` (`tests/http/rewrite/refusals.rs`) -> `45.3`
- **Stale Game header & missing/non-numeric `message` fields:**
  - `docs/specs/rewrite.md` `47.39` (`tests/http/rewrite/refusals.rs`) -> `Scenario 45.4` & `Scenario 45.17` (`docs/specs/screen.md`)
  - `docs/specs/rewrite.md` `47.33` (`tests/http/rewrite/refusals.rs`) -> `Scenario 45.20` & `Scenario 45.23` (`docs/specs/screen.md`)
- **`LastMessageChanged` 409 (covered by `Scenario 45.28`, `docs/specs/screen.md`):**
  - `docs/specs/story_log.md` `8.17` (`tests/http/story_log.rs`), `docs/specs/swipe_new.md` `12.2` (`tests/http/swipe_new.rs`), `docs/specs/retrigger.md` `15.2` (`tests/http/retrigger.rs`), `docs/specs/swipe_switch.md` `36.6` (`tests/http/swipe_switch.rs`), `docs/specs/rewrite.md` `47.31` (`tests/http/rewrite/refusals.rs`). Removed dead `assert_a_stale_message_is_refused` from `tests/http/support/http_assertions.rs`.
- **No active Game 400 (covered by `Scenario 45.29`, `docs/specs/screen.md`):**
  - `docs/specs/reset.md` `7.4` (`tests/http/reset.rs`), `docs/specs/swipe_new.md` `11.2` (`tests/http/swipe_new.rs`), `docs/specs/retrigger.md` `14.6` (`tests/http/retrigger.rs`), `docs/specs/dashboard.md` `39.10` (`tests/http/dashboard.rs`), `docs/specs/rewrite.md` `47.37` (`tests/http/rewrite/refusals.rs`).
- **Failed `/screen` panel loads & non-2xx `HX-Reswap` absent:**
  - `docs/specs/failure_display.md` `38.2` & `38.18`, and `docs/specs/settings.md` `20.23` -> `Scenario 45.11` & `Scenario 45.18` (`docs/specs/screen.md`)
  - `docs/specs/failure_display.md` `38.4` (`tests/http/failure_display.rs`) -> `Scenario 45.18` (`docs/specs/screen.md`) + `Scenario 20.67` (`docs/specs/games.md`)
- **500 storage-failure / error-fragment repeats (covered by `Scenario 45.18`, `45.19`, `45.22`, `docs/specs/screen.md`):**
  - `docs/specs/settings.md` `20.22` (`tests/http/settings.rs`), `docs/specs/prompt_presets.md` `21.13`, `21.39`, `21.41` (`tests/http/prompt_presets.rs`), `docs/specs/worlds.md` `25.9` & `25.12` (and 500 branch of `25.5`) (`tests/http/worlds.rs`), `docs/specs/games.md` `20.70` (`tests/http/games_fragment.rs`).
- **404 missing-record opener repeats (covered by `Scenario 45.18` & `45.19`, `docs/specs/screen.md`):**
  - `docs/specs/games.md` `20.38` (`tests/http/games_fragment.rs`), `docs/specs/prompt_presets.md` `21.5` & `21.8` (`tests/http/prompt_presets.rs`), `docs/specs/worlds.md` `25.14` (`tests/http/worlds.rs`), `docs/specs/settings.md` `20.24` (`tests/http/settings.rs`), `docs/specs/llm_messages.md` `33.5` (`tests/http/llm_messages.rs`).
- **400 missing-target POST & typed-name repeats:**
  - `docs/specs/prompt_presets.md` `21.15`, `21.19`, `21.22`, `21.24` (`tests/http/prompt_presets.rs`) -> `Scenario 45.18` & `45.19` (`docs/specs/screen.md`)
  - `docs/specs/worlds.md` `25.15` & `25.16` (`tests/http/worlds.rs`) -> `Scenario 45.19` & `45.22` (`docs/specs/screen.md`)
  - `docs/specs/settings.md` `20.48` & `20.49` (`tests/http/settings.rs`) -> `Scenario 45.19` (`docs/specs/screen.md`) + `Scenario 20.17` & `20.18` (`docs/specs/settings.md`)
- **Duplicate input variants folded:**
  - `docs/specs/settings.md` `20.10` -> folded into `20.9` (`tests/http/settings.rs`)
  - `docs/specs/prompt_presets.md` `21.30` -> folded into `21.29` (`tests/http/prompt_presets.rs`)
  - `docs/specs/worlds.md` `25.18` -> folded into `25.17`; `25.20` -> folded into `25.19` (`tests/http/worlds.rs`)

### Split and trimmed scenarios

- `docs/specs/worlds.md` `25.5`: split into `25.5` (valid posture patch `200`), `25.26` (invalid value `400` and unchanged World), and `25.27` (unknown World key `400`); dropped 500 branch (covered by `Scenario 45.22` in `docs/specs/screen.md`).
- `docs/specs/autoplay.md` `41.9`: split into `41.9` (`cycles` `400` checks) and `41.31` (`cycles=100` starts a run; skipped `41.30` because `turn-flow/integration` declares that number).
- `docs/specs/prompt_presets.md` `21.25`: split into `21.25` (Interactive Fiction-only activation with `?mode=interactive_fiction` `200`) and `21.49` (activation without mode `400`).
- `docs/specs/settings.md` `20.47`: trimmed to deleting the last Connection (`400`); missing-target and 500 fault checks moved into `45.18`/`45.19`/`45.22` (`docs/specs/screen.md`).

### Shrunk oversized test data

- `tests/http/story_memory/mod.rs`: `LONG.padding` shrank from `2_000` to `450` (~`14,850` tokens across `window = 8192`), preserving all 4 `StoryMemory` calls and `<= MEMORY_WRITER_CALL_TOKENS` / `<= window` assertions in `test_one_cut_writes_at_most_one_history_space`.
- Multi-boot loops collapsed to 1 `TestAppBuilder` boot each: `tests/http/answer_words.rs` (`45.22`: 20 cases via `failures.clear_all()`), `tests/http/changes.rs` (`43.4`: 12 boots -> 1; `43.5`: 6 boots -> 1), and `tests/http/races.rs` (`39.4`: 11 `STOP_ROWS` boots -> 1 `StopHarness` boot using `ScriptedModel::reset_script` in `src/test_support/scripted_model.rs`).

### Checks

- Pre-edit `integration` baseline (`logs/build_20261214_195302_1008943.log`, `load average: 7.79, 8.95, 9.33`): `947 passed, 0 failed` (`42.547s` nextest execute).
- `python .agents/skills/chronicler-comment-fixer/scripts/comment_finder.py --uncommitted`, `python scripts/validate_feature_spec.py` (`719 declared, 719 covered, 0 gap(s)`), `python scripts/validate_docs.py`, `python scripts/validate_work_records.py`, and `python scripts/vale_lint.py --quiet`: all passed (`0` errors).
- Full gate (`uptime && python build.py`, `logs/build_20261214_205030_1192285.log`, `load average: 7.88, 8.52, 8.11` under concurrent sibling builds): `260 passed, 0 failed` guardrails (`4.253s` nextest), `902 passed, 0 failed` integration (`24.096s` nextest vs `21–30 s` `1ba2812b` uncontended baseline; 2 `--llm-only` tests skipped), `13 passed, 0 failed` browser (`203.460s` nextest), total `333.17s`.
