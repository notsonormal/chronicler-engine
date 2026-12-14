# Keep the wiki as history

Source: owner discussion on 2026-12-14, during the review of the agent workflow ([Agent workflow review](../../wiki/work-streams/agent-workflow.md)).

## Problem

The wiki in `work/wiki/` is a dated history. The Remember section of the `chief-of-staff` skill (`.agents/skills/chief-of-staff/SKILL.md`, "Write history, not the present") says that a wiki page never claims to describe how things are now. A few wiki statements still read as if they bind work today. An agent that reads one can take it as a rule for all work. But the owner may have said it once, for one piece of work, and he may have changed his mind since.

The frame for this issue (owner, 2026-12-14): a statement by the owner is a decision for the work in which he made it, at that date. It binds new work only when it is in code, a check, a spec, `VISION.md`, `AGENTS.md` or `CODING_STANDARDS.md`. A ruling that holds in general is better as code or a check than as prose.

Example, checked on 2026-12-14 at `9aa2eb1e`:

- [Harness calibration, 2026-12](../../wiki/reports/harness-calibration-2026-12.md), the bullet "2026-12-10, providers (owner)": no model goes through OpenRouter, except TypeSafe's Jev decision model. No code, check or other doc holds it.

The same page shows the right shape for a rule of one map. It records the judge chunking rule (about 10 to 15 stories per subagent call) as history, and the version in force sits in the map that owns it, [judges.md](../../wayfinder-maps/prompt-evals/assets/judges.md).

## Goal

Every wiki statement stays history by default. The aim is fewer statements that bind work, not more.

1. List the wiki statements that seem to bind work today, each with its page, its date and your recommendation.
2. Put the list to the owner in one round. For each statement, he says whether it still holds and whether it applies beyond the work where he said it. Do not decide this for him.
3. For a statement that holds in general, prefer a check (a test, a guardrail or a validator rule). Use the doc that owns its scope only when no check can carry it, and link that doc from the wiki page.
4. Leave every other statement as history.

## Done when

The owner has answered for each statement on the list. Each one is a check, sits in the doc that owns it with the wiki page linking to it, or stays as history. `python build.py validate-docs` and `python build.py validate-work-records` pass.

## Handoff

- [Agent workflow review](../../wiki/work-streams/agent-workflow.md) records the 2026-12-13 and 2026-12-14 sessions that led to this issue, including why the first framing ("move every live rule into a doc") was dropped.
- `docs/AGENTS.md` §Where a fact lives says which layer owns which kind of fact.
- `docs/agents/issue-tracker.md` describes the wiki and the other work records.

Suggested skills:

- `chief-of-staff`, section Remember: the history voice of the wiki and its Lint operation.
- `lplan`: put the list of statements to the owner as one round of proposals.
- `consider-the-bitter-lesson`: a check outlasts a prose rule, and leaving a statement as history is often the right answer.
- `writing-for-agents`: only if a rule ends up in `AGENTS.md` or a skill.
- `document-review`: only if a rule moves into a doc, to check its new home and that no other doc goes stale.

## Resolution (2026-12-14)

The wiki audit found no hidden binding rules needing new checks or standing docs. The owner pivoted this issue to reshaping `work/wiki/` into two folders (`work-streams/` for concise stream consolidations and `reports/` for standalone investigations, audits, and decision records), trimming diary bloat from the seven work-stream pages, deleting the unindexed scratch file `unclebob-quality-tools-map-run.md`, and updating [Wiki index](../../wiki/index.md), `docs/agents/issue-tracker.md`, and `.agents/skills/chief-of-staff/SKILL.md`.
