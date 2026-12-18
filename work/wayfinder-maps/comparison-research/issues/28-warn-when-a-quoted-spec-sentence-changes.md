# Warn when a spec sentence that a TLA+ rule quotes changes

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 3 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-18 (VibeStack's `spec/lock.json` fingerprints each rule's prose, and a changed rule is listed for review).

## The idea

A warning-only text search, inside `scripts/verify_coverage.py`, that each fragment a rule of `.agents/skills/verify-gate/model/VerifyGate.tla` quotes from `docs/specs/` still appears in the spec. At `1fa05a1`, 17 rules quote 28 fragments, and one has drifted: the model quotes "writer call fails" for scenario 46.5 of `story_memory.md`, which now says "fails on both tries".

## Reopens an earlier decision

[Decide the role of the statechart skill](../../../_closed/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md) rejected a validator without separating drift detection from pairing. The owner reopened that part for this warning on 2026-11-28.

## Also in

These records cover nearby ground. They do not decide this ticket.

- Retro ticket 105 (closed 2026-12-13 in [retro-issue-bucket](../../retro-issue-bucket/map.md#decisions-so-far)).
- [Research: catch spec drift](05-vibestack-spec-drift.md) and [its pack](../assets/research-vibestack-spec-drift.md): the counts and the shapes of the quotes.

## Comments

- 2026-12-13 (coordinator): owner decided under retro decision 105 to drop verbatim spec quotes from `VerifyGate.tla` and `verify-gate/SKILL.md` (keeping scenario IDs + short invariant lines instead, cleaned up in [`turn-flow` ticket 05](../../turn-flow/issues/05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md)), which removes the need for a verbatim-quote warning check. Ready to close as out of scope / superseded.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). Superseded: under retro decision 105 the owner dropped the verbatim spec quotes from the gate model, so no quote is left to drift.
