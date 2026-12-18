# The review briefs ask the reviewer to look for defects

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 2 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-1 (VibeStack's bug-review skill looks for bugs, leaks and state or rendering faults the checks cannot see, and the work is done only when every P0 and P1 is resolved).

## The idea

The briefs of the review subagents ask for defects by kind: logic bugs, leaks, state faults, rendering faults. Today a pass can report no defects because its brief never asks for one.

## Also in

These records cover nearby ground. They do not decide this ticket.

- Retro ticket 113, "The briefs of `/code-review` ask for no defects" (closed 2026-12-18; its gist is in the Decisions so far of [the retro map](../../retro-issue-bucket/map.md)).
- [A judge confirms each P1 review finding](18-cross-family-judge-of-review-findings.md).

## Answer

Done with retro ticket 113 (owner, 2026-12-18). The Standards section of `docs/agents/review-checklist.md` has point (c): each defect, whether or not a spec or a standard names it, with the file:line and why. The evidence is one case: on 2026-11-13 two defects passed a review whose brief asked for none, and a reviewer told to report defects found one of them.
