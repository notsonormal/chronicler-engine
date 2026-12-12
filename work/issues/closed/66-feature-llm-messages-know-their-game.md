# LLM messages know their Game

Type: feature
Source: the owner, 2026-12-08 (chat), after debugging an Autoplay run of the World `death_flag`.

## The problem

An LLM message does not record the Game it was made for. The `llm_messages` table (`src/adapters/driven/storage/utils/plumbing.rs`) and `LlmMessage` (`src/domain/model/llm_message.rs`) hold the agent name, the backend, the model, the prompt, the request, the response and the time, but no Game.

So when several Games run, their calls mix in the LLM Messages tab, and a person who debugs one Game must tell its calls apart by reading the prompts. On 2026-12-06 the calls of the Game `death_flag` in the stable checkout had to be found that way.

Two facts make it worse:

- The table keeps only the newest 50 rows over all Games (`LLM_MESSAGE_RETENTION_LIMIT` in `src/adapters/driven/storage/llm_messages.rs`). Another Game's calls push out the rows of the Game under study.
- An Impersonate call is recorded under the agent name `narrator`, because Impersonate has no Role of its own (`src/application/narration/narrator.rs`). So a row does not say whether it wrote a Narration or an Impersonate Input either.

## Partly built by issue 80 (2026-12-12)

[Issue 80](../closed/80-feature-link-each-llm-message-to-its-game-and-keep-1000.md) records the Game of each LLM message (a call made outside a Game keeps none), keeps 1,000 rows over all Games, and migrates old rows with no Game. What stays here: the LLM Messages tab shows the calls of one Game, and a row records the kind of call.

## To decide in the plan

- Whether every call has a Game. A connection test (`src/application/connection_test_service.rs`) has none, so the column is optional or that call is not recorded.
- Whether the LLM Messages tab filters by Game, or shows the Game of each row.
- Whether the retention limit counts per Game.
- Whether the row also records the kind of call (Narration, Impersonate, Options, Quantifier, story memory), since the agent name does not.

## Done when

- Each LLM message made for a Game records that Game.
- The LLM Messages tab shows the calls of one Game without reading the prompts.
- An existing database migrates, and its old rows read with no Game.

## Comments

- 2026-12-12, closed: consolidated into [the turn-flow map](../../wayfinder-maps/turn-flow/map.md), ticket [Decide the boundary between Role health and failure feedback](../../wayfinder-maps/turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md). The question and the "Done when" above carry over there.
