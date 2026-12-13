# Filter the LLM Messages tab by Game and record the call kind

Type: task
Status: open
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
