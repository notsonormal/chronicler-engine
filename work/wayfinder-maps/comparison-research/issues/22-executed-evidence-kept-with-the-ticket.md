# The agent runs its change and keeps the evidence with the ticket

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 2 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Ids W-4, W-15, W-18 and the manual half of W-16, with W-19 and W-26 as cautions (Willison: "Never assume … works until … executed"; Showboat demo documents record each command with its real output; before and after screenshots).

## The idea

Before an agent calls a change done, it exercises the change itself: a command, a request to the probe server, or a browser run. It keeps the evidence in the ticket's `assets/` folder, not in git-ignored `tmp/`: a short record of each command with its real output, and a screenshot for a change the owner can see.

Two cautions belong with it. A check that can never pass, such as an exact compare of output with timestamps, is worse than no check (W-19). An agent misses defects in its own screenshots, so the owner looks at the shot (W-26).

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Research: the review ideas](03-willison-review-ideas.md): `.agents/skills/chronicler-ui-investigator/SKILL.md` saves its screenshot to `tmp/`; 80 PNG files are tracked under `work/`.
- [The weekly retro's tmp evidence finding](../../weekly-retro-2026-11-04/assets/tmp-evidence.md): the gate deletes trial evidence in `tmp/`.
- The [fable audit map](../../fable-audit/map.md): each finding says how it was proved.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). A conduct rule with no counted problem behind it.
