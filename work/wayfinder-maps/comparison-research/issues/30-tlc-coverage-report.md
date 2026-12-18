# Run the gate model with the TLC coverage report

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 4 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-23, the coverage half (VibeStack fails a check when a guard never allows its event, because "always rules alone are satisfied by a system that does nothing").

## The idea

`verify-gate` runs TLC with `-coverage`, and a step of the model that no run ever takes is reported. Ticket 06 measured `-coverage 1` on the `delete-race` config at 2.0 s and 123 MiB; a step that is never taken shows as `0:0`.

Whether the report warns or fails is not decided.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Research: the model and property checks](06-vibestack-model-checks.md) and [its pack](../assets/research-vibestack-model-checks.md).
- `.agents/skills/verify-gate/SKILL.md`.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). No evidence of a model step that never runs. The mutants already show that the rules depend on the model's steps.
