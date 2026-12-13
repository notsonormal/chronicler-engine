# Unify screen busy reads and HTTP error answer policy

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Collapse two decision-free core Rust duplications from [the uncomplect audit](../../../wayfinder-maps/uncomplect-audit/assets/REPORT.md). First, unify repeated Busy reads during a screen load (U25). Second, unify scattered HTTP error wording and status policies (U10).

## Context

- **U25** ([uncomplect ticket 11](../../../wayfinder-maps/uncomplect-audit/issues/11-task-one-busy-read-for-each-screen-load.md)): one `GET /screen` load reads the busy registry up to six times across `busy_of_game`, `is_busy`, `autoplay_holds`, and `GameViewQuery::status`. It also reads the Game row several times.
- **U10** ([uncomplect report](../../../wayfinder-maps/uncomplect-audit/assets/REPORT.md)): `answer_for_error` takes `AnswerPolicy` at about 30 call sites, with most passing the same policy. `into_engine_error` repeats at 9 sites, and missing Games or LLM failures answer with inconsistent status codes and text across routes.
- Both findings are structural cleanups that require no product grilling. The remaining model-call and recorder findings (U4, U6, U7, and U15) stay in [uncomplect-audit](../../../wayfinder-maps/uncomplect-audit/map.md) behind its grilling tickets. U21's three hook traits stay out of scope per `hex-comparison` C-30.

## Scope

1. Verify U25 and U10 against current `main` (re-check line numbers and any changes from recent merges).
2. **U25:** Read busy state and the active Game snapshot once per `GET /screen` load into `ScreenView`. Pass that snapshot into every part renderer instead of re-querying the registry.
3. **U10:** Replace `AnswerPolicy` and duplicate error mappers (`into_engine_error`, `llm_error_string`, and ad-hoc not-found strings) with one typed `Refusal` and one exhaustive error mapper. Every route then maps one error kind to one status code and message.
4. Keep every player-visible wording contract in `docs/specs/` passing, or stop and ask before changing any spec wording.
5. After merging, mark [uncomplect ticket 11](../../../wayfinder-maps/uncomplect-audit/issues/11-task-one-busy-read-for-each-screen-load.md) resolved by this ticket.

## Done when

- One `/screen` load reads busy state once.
- `AnswerPolicy` and duplicate error mappers are gone, replaced by one exhaustive error-to-answer mapping.
- `python build.py --no-browser` passes cleanly (plus `/verify-gate` if any tracked gate file changes).

## Answer

Verified U25 and U10 against `HEAD` (both held) and implemented both unifications (uncomplect ticket 11 stays open until this work merges, per scope item 5):

1. **Single busy and active `Game` snapshot per `GET /screen` load (U25):**
   - Added `BusySnapshot` (`of`, `is_busy`, `autoplay_holds`) and `GameWriter::busy_snapshot` in `src/application/generation/gate.rs`, exposed via `GameViewQuery::busy_snapshot` in `src/application/games/view_query.rs`.
   - Updated `screen_handler` (`src/adapters/driving/http/screen/handlers/screen.rs`) to read `busy_snapshot()` and the active `Game` row (`game_catalogue.game(game_id)`) once after `revision_snapshot()` and `active_game_id()`, storing both on `ScreenView` (`src/adapters/driving/http/screen/handlers/parts.rs`).
   - Passed `BusySnapshot` slices/predicates and the active `Game` snapshot into all part renderers (`render_header`, `render_story_log`, `render_rewrite_panel`, `render_options_dock`, `send_control_answer`, `autoplay_controls_answer`, `render_status_display`, and `render_games_panel`), removed `busy_of_game` and its wrapper functions from `action_controls.rs`, and removed `GameViewQuery::is_busy`, `GameViewQuery::autoplay_holds`, and `game_failure`.
   - Added the plain-`Job` `BusySnapshot` mutant test (`test_busy_snapshot_reports_a_plain_job_as_not_held_by_autoplay`) in `src/application/generation/gate_tests.rs` and `CallSiteRow` guardrail rules 19–21 in `tests/infrastructure/guardrails/walker_rows.rs` (with detection cases in `walker_tests.rs`).

2. **Unified HTTP error answer policy (U10):**
   - Replaced `ApplicationError::Validation(String)`, `into_engine_error`, `from_engine_error`, and `EngineError::llm_error_string` with typed `MissingRecord` and `Refusal` (`NotFound`, `AlreadyExists`, `InUse`, `Invalid`) in `src/application/errors.rs` (preserving `"LLM Error: "` recorder formatting via `LlmFailure::Display` in `src/application/llm_recorder.rs`).
   - Added `NotAccepted::NotFound(MissingRecord)` in `src/application/generation/gate.rs` so `GameWriter::edit` reports `MissingRecord::Message` instead of an ad-hoc string. Kept `PromptPresetService::require_preset` (`EngineError::PresetNotFound`) and `GameViewQuery`'s `require_game`/`require_world` (`EngineError::{GameNotFound, WorldNotFound}`) as `EngineError` because they serve mid-Job failure reporting (`GenerationFailure::unreadable`) or broken active-Game invariants (`500`), not client refusals (`docs/specs/failure_display.md` 38.2, 38.5, 38.18).
   - Removed `AnswerPolicy` and duplicate response builders (`status_response`, `bad_request`, `forbidden`, `internal_error`); moved HTTP `StatusCode` ownership into `AnswerOutcome::status` in `src/adapters/driving/http/utils/answer_words.rs` (`ErrorAnswer::not_found`, `ErrorAnswer::forbidden`, `answer_response(ErrorAnswer)`).
   - Replaced `answer_for_error` in `src/adapters/driving/http/utils/error.rs` with one exhaustive match over `ApplicationError`, updated `IntoResponse for ApplicationError` and all HTTP handlers (`action`, `chat_window`, `games`, `layout`, `prompt_presets`, `screen`, `settings`, `worlds`), and replaced ad-hoc `"not found"` strings with `MissingRecord` plus `check_http_answers_no_ad_hoc_not_found` in `tests/infrastructure/guardrails/answer_words.rs`.
