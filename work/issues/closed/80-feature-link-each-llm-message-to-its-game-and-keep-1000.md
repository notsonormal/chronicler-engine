# Link each LLM message to its Game, and keep the newest 1,000

Source: the owner, 2026-12-12: "it's not associated with a game and also it's limited to about 50 messages … We should really just keep the last 500 or something instead of 50. Or even a thousand."

**Overlaps [issue 66](../pending/66-feature-llm-messages-know-their-game.md)** (filed 2026-12-08, found by the code review on 2026-12-12). Issue 80 builds its storage part: each LLM message records its Game, and old rows read with no Game. Two parts of issue 66 stay there: the LLM Messages tab shows the calls of one Game, and a row records the kind of call (an Impersonate call is recorded as `narrator`).

## Why

Trials and debugging read the stored model calls (`llm_messages`). Today the table has no Game column and keeps only the newest 50 rows (`LLM_MESSAGE_RETENTION_LIMIT`, `src/adapters/driven/storage/llm_messages.rs`).

- **A crash loses the calls (known).** A 100-Cycle Autoplay run makes about 250 calls. `scripts/trial.py` must copy each row out while the trial plays. When the client died on 2026-12-11, the server kept playing and the calls were lost (retro ticket 162).
- **Calls of different Games mix (known).** `trial.py` says that its token count "covers every model call that the server made during the trial, because `llm_messages` has no Game column".
- **The engine already knows the Game at call time (known).** `CallSettings.game` (`src/domain/model/generation_parameters.rs`) carries it for the session header.

## The design (coordinator, 2026-12-12)

- **A Game column.** Each LLM message records the Game whose call it is. A call made outside a Game keeps no Game.
- **Retention of 1,000 rows** over all Games. A row is about 40 KB (measured on `db/eval08_third.db`; a Narrator row is about 70 KB), so 1,000 rows are about 40 MB. That holds about four 100-Cycle runs.
- **Deleting a Game deletes its LLM messages.** Resetting a Game keeps them.
- **Role health reads the newest call of each Role with a query.** Today `role_health` (`src/application/games/view_query.rs`) reads the whole retained table on each render of the failure banner. At 1,000 rows that is about 40 MB for each render.
- **The dashboard panel of LLM messages still shows the newest 50.**
- **`trial.py` reads the calls of its own Game,** and can rebuild a pack from the database after its client dies.

## Done when

The migration, the storage, role health, `trial.py`, `CONTEXT.md` ("LLM message") and `docs/diataxis/reference/storage.md` follow the design, with tests; the full gate passes.

## Answer (2026-12-12)

Merged to `main` as `1acb8ce3` (code commit `c33a416a`).

- **Storage and migration 38:** `llm_messages` gained a nullable `game_id` (`ON DELETE CASCADE`) with indexes for Game lookups and newest-row-per-Role queries. Retention rose from 50 to 1,000 rows over all Games. A Game reset moves its LLM messages to the new Game inside the delete transaction; a call ending after its Game is deleted stores no Game.
- **Role health:** queries only the newest row per Role (`newest_llm_message_of_role`). The dashboard panel still shows the newest 50 rows.
- **`scripts/trial.py`:** writes each call of its Game to `calls.jsonl` as a trial plays, refuses a database without the `game_id` column, and adds `trial.py rebuild <pack> --db <db>` to rebuild `calls.jsonl`, `story.json` and `run.json` after a dead client and export the pack.
- **Checks:** full gate passed before merge (19 steps, 962 integration tests, 49 browser tests).
- **Remaining in [issue 66](../pending/66-feature-llm-messages-know-their-game.md):** filtering the LLM Messages tab by Game, and recording the kind of call.
