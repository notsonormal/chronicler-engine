# Filter the LLM Messages tab by Game and record the call kind

Type: task
Status: resolved
Blocked by: —

## Question

Build answer 6 of [Decide the boundary between Role health and failure feedback](03-grilling-role-health-and-failure-feedback-boundary.md) (owner, 2026-12-13), from [LLM messages know their Game](../../../issues/closed/66-feature-llm-messages-know-their-game.md).

1. **The Game filter.** The LLM Messages tab gets a Game dropdown. It defaults to the active Game and has an "All Games" option. The filter reads the `game_id` that [Link each LLM message to its Game and keep 1,000](../../../issues/closed/80-feature-link-each-llm-message-to-its-game-and-keep-1000.md) already records. The 1,000-row retention stays global, not per Game. A row whose Game was deleted (no `game_id`) shows only under "All Games".
2. **The call kind.** One migration (`src/adapters/driven/storage/utils/plumbing.rs`, `schema.sql`) adds a nullable `call_kind` column to `llm_messages`. Its values: `narration`, `impersonate`, `event`, `quantifier`, `options`, `story_memory`, `rewrite`. Every call records its kind: a typed value in the domain (`CallSettings` or the `LlmMessage`), not a string built at each call site. Each row of the tab shows its kind. Rows saved before the migration read with no call kind.

## Context

- Independent of [ticket 09](09-task-dismissible-banner-settings-role-rows-and-health-guards.md), which adds no migration, and of [ticket 06](06-task-atomic-turn-save-pending-row-and-single-job-stop.md). If 06 lands first, rebase on it: both touch the narrator's call.
- Add `call_kind` to `CONTEXT.md` only if the glossary needs the word; the kinds reuse its words (Narration, Impersonate, Quantifier, Options, story memory, Rewrite).
- Specs before tests: `docs/specs/llm_messages.md`, `docs/specs/browser_llm_messages.md`, and `docs/diataxis/reference/storage.md` for the column and the migration.
- Tests: a migration test on a database of the version before (old rows read with no kind); HTTP tests that each call kind is recorded and that the filter answers the active Game by default and every Game under "All Games"; a stub-tier browser test in `tests/browser/stub/llm_messages.rs` for the dropdown and the kind on a row.
- Visual styling stays with [Dashboard design](../../dashboard-design/map.md).

## Done when

1. Both items are built, with their spec scenarios and tests.
2. `python build.py test-pattern` for each new test, `python build.py integration`, `python build.py browser` and `python build.py validate-docs` pass, and the answer lists them.

## Answer

2026-12-13, implemented on `turn-flow/10-llm-messages-filter-kind`:

- **Call kind (`CallKind`) & migration 43:** Added `CallKind` (`narration`, `impersonate`, `event`, `quantifier`, `options`, `story_memory`, `rewrite`) and `LlmMessage::call_kind: Option<CallKind>` (`src/domain/model/llm_message.rs`). `LlmCallRecorder` (`src/application/llm_recorder.rs`) requires `call_kind: CallKind` on every call and records it for both successful and failed attempts; `Narrator::narrate`, `quantify_room_with_llm_call`, `options_with_llm_call`, and `StoryMemoryWriter::run` each pass their `CallKind`. Migration `43` (bumped from `42` when reconciling with `main`'s migration `42`, `add_llm_message_call_kind_column` in `src/adapters/driven/storage/utils/plumbing.rs` and `src/adapters/driven/storage/utils/schema.sql`) adds nullable `call_kind TEXT` to `llm_messages`; pre-migration rows read with `call_kind: None`.
- **Game filter (`LlmMessagesFilter`):** Added `LlmMessagesFilter` (`All`, `Game(GameId)`) and `llm_game` query support on `GET /screen?parts=llm-messages` (`src/adapters/driving/http/screen/handlers/screen.rs`, `app_state.rs`, `templates.rs`, `view_models.rs`, `assets/dashboard-screen.js`). The `#llm-messages-game-filter` dropdown defaults to the active Game (or `"All Games"` when no Game is active), resets when the active Game switches, shows deleted-Game rows (`game_id IS NULL`) only under `"All Games"`, and keeps the global 1,000-row retention limit. Each row displays its call kind when present, and the record dialog title includes it when known.
- **Specs & docs:** Updated `docs/specs/llm_messages.md` (Scenarios `33.9`–`33.12`), `docs/specs/browser_llm_messages.md` (Scenario `35.7`), `docs/specs/browser_screen.md`, `docs/specs/screen.md`, `docs/diataxis/reference/storage.md`, and `docs/diataxis/reference/frontend/dashboard.md`.
- **Tests:**
  - Migration & storage: `test_a_v42_database_upgrades_to_v43_and_old_rows_read_with_no_call_kind` (`src/adapters/driven/storage/utils/plumbing_tests.rs`), `filtered_listing_returns_only_one_game_or_all_including_deleted_game_rows` (`tests/storage/llm_message_storage.rs`), plus call-kind recording assertions in `llm_recorder_tests.rs`, `options/agent_tests.rs`, `quantifier/agent_tests.rs`, and `memory/agent_tests.rs`.
  - HTTP (`tests/http/llm_messages.rs`): updated `33.1`, `33.3`, `33.9` and added `test_every_call_records_its_call_kind_and_shows_it_on_its_row_http` (`33.10`), `test_llm_messages_game_filter_defaults_to_active_and_switches_http` (`33.11`), and `test_invalid_llm_game_query_answers_400_and_renders_nothing_http` (`33.12`).
  - Browser (`tests/browser/stub/llm_messages.rs`, `tests/browser/stub/drafts.rs`): `check_game_filter_switches_between_games_and_all_games_and_shows_call_kind` (`35.7`).
- **Full gate (`python build.py`, `logs/build_20261213_232639_400870.log`):** exit 0 — formatting, clippy, docs (`validate_docs`, `validate_work_records`, Vale), duplicate check, 261/261 guardrail tests, 1,028/1,028 integration tests (2 `llm` tests skipped), and 47/47 browser tests passed. `python scripts/verify_coverage.py check` reported 0 warnings.
