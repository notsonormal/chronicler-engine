# A judge from another model family confirms each P1 review finding

Type: task
Status: open
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 2 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Ids W-1 and W-5 (Simon Willison: GPT-5.5 found two P1 bugs in a Claude-written sqlite-utils, and a fresh session confirmed both; an agent's review report with a reproduction for each blocker).

## The idea

After the review subagents report, the parent writes their findings to one file that no longer changes. A judge from a different model family reads that file and the diff in a fresh session, without the reviewers' reasoning, and confirms or refutes each P1 finding. The findings file is kept as the review report, with a reproduction for each serious finding.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Research: the review ideas](03-willison-review-ideas.md) and [its pack](../assets/research-willison-review-ideas.md): steps 11 and 12 of `.agents/skills/chronicler-after-plan-workflow-plus-review/SKILL.md` (deleted on 2026-12-17, readable at commit `f5687fa4`), the four Anthropic reviewers, the unused `judge-*` roles, and the cost (a median reviewer run of $1.22).
- [The outside check of the weekly retro](../../weekly-retro-2026-11-04/assets/findings/outside-check.md): a fresh agent re-read the claims of a report.
