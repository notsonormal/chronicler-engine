# Fix Narrator token budget overflow and three silent boot bugs

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Raise the Narrator default token budget for reasoning models and fix the three silent boot bugs recorded in [issue 85](../../../issues/closed/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md).

## Context

- [Issue 78](../../../issues/closed/78-bug-story-memory-fails-at-reasoning-low.md) raised token budgets to `6,144` for agents and story memory at `reasoning_effort = low`, but left `DEFAULT_MAX_TOKENS = 2048` (`src/domain/model/settings.rs`).
- In `eval08_if.db`, a Narrator call spent all `2,048` tokens on reasoning and returned no text.
- All three boot bugs in [issue 85](../../../issues/closed/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md) are live on `main`:
  1. `migrate_up_to` (`src/adapters/driven/storage/utils/plumbing.rs`) opens databases whose `user_version` is above `LATEST_VERSION` without error.
  2. `AgentRunner::from_configs(...).unwrap_or_default()` (`src/bootstrap/wiring.rs`) drops every Agent silently when one `agent_type` is unknown.
  3. Boot resumes through `newest_game_of_world` (`src/adapters/driven/storage/games.rs`) instead of the Games list order (`updated_at`).

## Scope

1. Check every call site that reads `DEFAULT_MAX_TOKENS` (Narrator, Impersonate, token budget, and generation parameters) and raise the default budget so `reasoning_effort = low` does not starve the answer. Pin the budget with tests.
2. Refuse databases with `user_version > LATEST_VERSION` in `migrate_up_to` with an error naming both versions, and test that the database stays unchanged.
3. Skip an unknown `agent_type` in `AgentRunner::from_configs` with a `tracing::warn!` naming the type while keeping all valid Agents, removing the `unwrap_or_default()` fallback.
4. Change boot resume order to `updated_at` to match the Games list, add a regression test where newest Message and newest `updated_at` differ, and update `docs/diataxis/reference/storage.md` and `docs/diataxis/reference/startup.md`.
5. Close [issue 85](../../../issues/closed/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md) after merging.

## Done when

- All four fixes are tested and documented.
- `python build.py --no-browser` passes cleanly.

## Answer

All four fixes are implemented, tested, and documented on `simplify/12-narrator-budget-and-boot-bugs`:

1. **Narrator default token budget (`DEFAULT_MAX_TOKENS`):** Raised `DEFAULT_MAX_TOKENS` from `2048` to `6_144` in `src/domain/model/settings.rs` (matching `DEFAULT_AGENT_MAX_TOKENS` for `reasoning_effort = low`), and added `LlmConnection::default_max_tokens_for` (used in `src/application/pipeline/job.rs`) so history-sharing `System`/`Impersonate` defaults cap at a quarter of `resolve_max_context_tokens()` on small-window providers (e.g., `2_048` on Ollama's `8_192`-token default). Audited all readers (`PresetType::default_max_tokens` in `src/domain/model/prompt_preset.rs`, `CallSettings::default` in `src/domain/model/generation_parameters.rs`, and `TokenBudget::fallback` in `src/application/prompting/token_budget.rs`) and pinned the defaults and small-window cap in `src/domain/model/prompt_preset_tests.rs` and `src/domain/model/settings_tests.rs`. Adjusted `test_a_small_budget_drops_the_oldest_history` in `src/application/prompting/assembler_tests.rs` from `window(6144, DEFAULT_MAX_TOKENS)` to `window(10_240, DEFAULT_MAX_TOKENS)` so the synthetic window still retains partial history.
2. **Refuse newer databases (`user_version > up_to`):** Added a `version > up_to` guard in `migrate_up_to` (`src/adapters/driven/storage/utils/plumbing.rs`) returning `EngineError::Config` naming both `version` and `up_to`, verified in `src/adapters/driven/storage/utils/plumbing_tests.rs` with `LATEST_VERSION + 1` (confirming the refusal names both numbers and `user_version` and existing rows remain unchanged), and updated `docs/diataxis/reference/storage.md` (`## Schema Versions`).
3. **Skip unknown `agent_type`:** Changed `AgentRunner::from_configs` (`src/application/agents/runner.rs`) to log `tracing::warn!` naming the unknown `agent_type` and skip it while keeping valid Agents, returning `Self`. Removed `.unwrap_or_default()` at both call sites in `src/bootstrap/wiring.rs`, updated `src/test_support/context.rs`, and added tests in `src/application/agents/runner_tests.rs` verifying unknown types are skipped while valid Agents still register.
4. **Boot resume order (`updated_at`):** Changed `Storage::newest_game_of_world` (`src/adapters/driven/storage/games.rs`) to `SELECT id FROM games WHERE world_key = ?1 ORDER BY updated_at DESC, id DESC LIMIT 1`, updated doc comments in `games.rs` and `src/adapters/driven/storage/core.rs`, added a bidirectional regression test in `src/bootstrap/run_tests.rs` where newest-Message and newest-`updated_at` orders differ, and updated `docs/diataxis/reference/storage.md` and `docs/diataxis/reference/startup.md`.
5. **Issue 85 closed:** Moved issue 85 to `work/issues/closed/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md` via `python scripts/move_issue.py 85 closed`.
