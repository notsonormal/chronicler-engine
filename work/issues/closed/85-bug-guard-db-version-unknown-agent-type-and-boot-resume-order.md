# Refuse a newer database, log an unknown Agent type, and resume the Game at the top of the Games list

Source: [Decide the product behaviour, and review the dispositions that cost work](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md), machines E1 (question 5), C5 (question 8) and E4 (question 7) of ticket 04, owner, 2026-12-12. Evidence: the E1, C5 and E4 sections of [the ticket 04 dispositions](../../_closed/state-machines-next/assets/04-dispositions.md).

Three small boot defects. Each is independent.

## 1. A database from a newer binary (E1, Q5)

`migrate_up_to` (`src/adapters/driven/storage/utils/plumbing.rs`) reads `user_version`. When the value is above `LATEST_VERSION`, no step is due, nothing runs and nothing refuses. The older binary then reads and writes the newer schema.

**Decision:** refuse to open a database whose `user_version` is above `LATEST_VERSION`, with an error that names both versions. Disposition: explicit in the code (one check at the top of `migrate_up_to`, no new type).

**Done when:** a test sets `user_version` to `LATEST_VERSION + 1`, finds that the migration returns an error that names both numbers, and finds the database unchanged.

## 2. An unknown `agent_type` drops every Agent (C5, Q8)

`AgentRunner::from_configs(...).unwrap_or_default()` (`src/bootstrap/wiring.rs`, the production path and `build_app_graph_for_tests`) swallows `EngineError::Config("Unknown agent type: ...")`. One typo in an `agent_type` of `settings.agents` boots with zero Agents and no log line.

**Decision:** skip an Agent with an unknown `agent_type` with a `tracing::warn!` that names the type, and load all the other valid Agents.

**Done when:** a test builds the runner from a list with one unknown type and one valid Agent, and finds the valid Agent registered. The `unwrap_or_default` that drops the whole list is gone.

## 3. The boot resumes a Game other than the top of the Games list (E4, Q7)

Boot resumes the Game of the World with the newest Message (`newest_game_of_world`, `src/adapters/driven/storage/games.rs`). The Games list orders by `updated_at`. A restart can resume a Game that is not at the top of the list.

**Decision:** the boot resume order is the Games list order (`updated_at`). `--persona` stays a choice for a new Game only (Q6, no change).

**Done when:** a test makes two Games of one World whose `updated_at` order and newest-Message order differ, and finds that the boot resumes the Game with the newest `updated_at`. `docs/diataxis/reference/storage.md` (the newest-Game rule) and `docs/diataxis/reference/startup.md` state the order.

## Checks

Read each call site again first: the line numbers in the evidence date from 2026-11-09. `python build.py clippy`, `python build.py test-pattern` for each new test, and `python build.py validate-docs` for the doc edits.
