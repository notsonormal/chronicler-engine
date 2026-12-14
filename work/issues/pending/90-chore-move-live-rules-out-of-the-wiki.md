# Move live rules out of the wiki

Source: owner discussion on 2026-12-14, during the review of the agent workflow ([Agent workflow review](../../wiki/efforts/agent-workflow.md)).

## Problem

The wiki in `work/wiki/` is a dated history. The Remember section of the `chief-of-staff` skill (`.agents/skills/chief-of-staff/SKILL.md`, "Write history, not the present") says that a wiki page never claims to describe how things are now. Some pages still hold rules that agents must follow today. An agent finds such a rule only if it happens to read the page, and nothing keeps the rule true when it changes.

Known example, checked on 2026-12-14 at `9aa2eb1e`:

- [Harness calibration, 2026-12](../../wiki/harness-calibration-2026-12.md), the bullet "2026-12-10, providers (owner)": no model goes through OpenRouter, except TypeSafe's Jev decision model. No other doc holds this rule. `AGENTS.md`, `ENVIRONMENT.md`, `.pi/agents/` and the skills do not mention it.

The same page also shows the right shape. It records the judge chunking rule (about 10 to 15 stories per subagent call) as history, and the live rule sits in the map that owns it, [judges.md](../../wayfinder-maps/prompt-evals/assets/judges.md). On 2026-12-14 that file moved the reader from `judge-hydrogen` to `judge-sonnet`, and the wiki page did not have to change.

## Goal

1. Find every live rule in `work/wiki/`. A live rule is a sentence that tells an agent or the owner what to do now, not what happened on a date.
2. For each rule, decide whether it still holds. Ask the owner when that is unclear.
3. Move each rule that holds to the doc that owns its scope. Drop each rule that no longer holds.
4. Leave the dated story of each rule in the wiki, with a link to the rule's new home or a dated line that says why it was dropped.

## To decide before it is ready

- Where the rules of each scope live. The 2026-12-14 discussion of owner rulings with a scope may settle this (see the effort page). Candidates: `AGENTS.md` (how agents work in this repo), `ENVIRONMENT.md` (the machine and the providers), `CODING_STANDARDS.md` (code and doc rules that no check enforces), `docs/agents/` (the work-record process), and a map's Notes (one map).

## Done when

Every page in `work/wiki/` reads as dated history. Each live rule it held is either in the doc that owns its scope, with the wiki page linking to it, or dropped with a dated line in the wiki that says why. `python build.py validate-docs` and `python build.py validate-work-records` pass.

## Handoff

- [Agent workflow review](../../wiki/efforts/agent-workflow.md) records the 2026-12-13 and 2026-12-14 sessions that led to this issue.
- `docs/AGENTS.md` §Where a fact lives says which layer owns which kind of fact.
- `docs/agents/issue-tracker.md` describes the wiki and the other work records.

Suggested skills:

- `chief-of-staff`, section Remember: the history voice of the wiki and its Lint operation. This issue is a Lint pass with one question.
- `document-review`: judge each new home with the test of its doc type, and check that no other doc goes stale.
- `writing-for-agents`: a rule that moves into `AGENTS.md` or a skill must change what an agent does.
- `consider-the-bitter-lesson`: before you move a rule, ask whether a capable model still needs it. Dropping it can be the better fix.
- `lplan` or `grilling`: when the scope of a rule, or whether it still holds, needs the owner.
