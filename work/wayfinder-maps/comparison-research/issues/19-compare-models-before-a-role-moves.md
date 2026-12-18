# Run both models on one real item before a role moves to another model

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 2 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id W-75 (Willison runs one prompt through a second model and compares; he tests a model on a fully described backlog item, two models in fresh sessions, diffs compared blind).

## The idea

Before the model of a role in `.pi/agents/` changes, both models do the same real backlog item in fresh sessions, and the results are compared, blind where possible. The comparison is kept with the change.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Every writing and reviewing role runs on the Anthropic plan and stalls at its 5-hour limit](../../retro-issue-bucket/issues/122-anthropic-only-roles-stall-at-usage-limit.md).
- [Scan the code again with another model family](../../fable-audit/map.md): two families' catalogues compared once.
- Commit `aa715e6` ("Run the researcher subagent on deepseek-v4.1-flash") moved a role on 2026-11-28; whether a comparison came first is not known.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). The owner already compares models when a move matters (the reviewer replay of 2026-12-16 and 17, and the scout briefs rerun on Haiku and Hy4 on 2026-12-17). A fixed rule adds nothing.
