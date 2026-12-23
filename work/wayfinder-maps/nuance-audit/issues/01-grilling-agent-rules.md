# Decide the agent rules: the "better pattern" clause and the commit

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

What does the owner intend at these two sites of the agent rules?

1. **"If the new pattern is an improvement, update the older code" (N14).** `AGENTS.md:345` says to stop and recommend a refactor when a feature has no natural place. The after-plan skill (`.agents/skills/chronicler-after-plan-workflow/SKILL.md:23`, deleted on 2026-12-17, readable at commit `f5687fa4`) says to use the better pattern and update the older code. Neither says when to stop, or how complete the update must be. A partial update is how a second form of a job starts. Choices: new code always matches the existing pattern and a better pattern is a separate task; or the update must be complete in the same change, checked by a count; or something else.
2. **A commit (N15).** `AGENTS.md` says "Don't commit without explicit approval". `simple-after-plan/SKILL.md:23` says "Then commit". The `correct` skill settles the same conflict for itself. Choices: the skill asks to commit; or a skill step that says "commit" counts as approval.

## Context

- For each site: read its entry in [the sites](../assets/sites-2.md): the readings, the evidence, the options. Re-check each cited line against the current tree first, because the evidence cites the tree at `dad238e1`.
- The answer for each site is its intended reading and its disposition: delete the other forms, enforce one form with a type or a guardrail, or write one rule sentence. Prefer the first two.
- For each site that touches another map, record whether this map or the other map makes the change (map Notes, "Other maps").
- The answer graduates one task ticket per site (or per group of sites that one change closes). Each task blocks [Run the closing repeat probe](08-task-closing-repeat-probe.md).
- The N14 answer goes first because it decides how every later task ticket of this map changes code. It blocks the four other area tickets.
- Related medium sites that can be decided in the same session if time allows: who fixes a review finding (N30), the after-plan skills kept equal by hand (N29). They are fog until the probe of the medium sites.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The "better pattern" sentence is gone from the rules, and the skill that held it is deleted. The commit rule covers only `main`, and branch commits need no approval. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
