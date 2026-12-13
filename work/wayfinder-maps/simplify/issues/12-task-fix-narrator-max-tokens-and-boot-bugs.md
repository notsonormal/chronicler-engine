# Fix Narrator token budget overflow and three silent boot bugs

Type: task (AFK)
Status: open
Blocked by: —

## Question

Raise the Narrator default token budget for reasoning models and fix the three silent boot bugs recorded in [issue 85](../../../issues/pending/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md).

## Context

- [Issue 78](../../../issues/closed/78-bug-story-memory-fails-at-reasoning-low.md) raised token budgets to `6,144` for agents and story memory at `reasoning_effort = low`, but left `DEFAULT_MAX_TOKENS = 2048` (`src/domain/model/settings.rs`).
- In `eval08_if.db`, a Narrator call spent all `2,048` tokens on reasoning and returned no text.
- All three boot bugs in [issue 85](../../../issues/pending/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md) are live on `main`:
  1. `migrate_up_to` (`src/adapters/driven/storage/utils/plumbing.rs`) opens databases whose `user_version` is above `LATEST_VERSION` without error.
  2. `AgentRunner::from_configs(...).unwrap_or_default()` (`src/bootstrap/wiring.rs`) drops every Agent silently when one `agent_type` is unknown.
  3. Boot resumes through `newest_game_of_world` (`src/adapters/driven/storage/games.rs`) instead of the Games list order (`updated_at`).

## Scope

1. Check every call site that reads `DEFAULT_MAX_TOKENS` (Narrator, Impersonate, token budget, and generation parameters) and raise the default budget so `reasoning_effort = low` does not starve the answer. Pin the budget with tests.
2. Refuse databases with `user_version > LATEST_VERSION` in `migrate_up_to` with an error naming both versions, and test that the database stays unchanged.
3. Skip an unknown `agent_type` in `AgentRunner::from_configs` with a `tracing::warn!` naming the type while keeping all valid Agents, removing the `unwrap_or_default()` fallback.
4. Change boot resume order to `updated_at` to match the Games list, add a regression test where newest Message and newest `updated_at` differ, and update `docs/diataxis/reference/storage.md` and `docs/diataxis/reference/startup.md`.
5. Close [issue 85](../../../issues/pending/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md) after merging.

## Done when

- All four fixes are tested and documented.
- `python build.py --no-browser` passes cleanly.
