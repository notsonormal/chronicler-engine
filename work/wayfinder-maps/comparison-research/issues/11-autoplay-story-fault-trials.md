# Run many Autoplay games to find story faults, and feed what they show into the design

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Ids W-30, W-36 and W-37 (Simon Willison's games).

## The idea

Willison had an agent run more than a thousand simulated playtests overnight and rebalanced his game from the results. Playtesting found story-state faults, such as "a character not being in the right place to complete a quest because a different story element had caused them to move". Watching how the game was played also gave him design input.

For Chronicler: run many Autoplay games of one setup, read them for story faults that a player would meet (a quest that cannot finish, a Character in the wrong Room, a Trigger that never fires), and turn what they show into design changes.

## Also in

These records cover nearby ground. They do not decide this ticket.

- `scripts/trial.py`: runs a test setup through Autoplay on a probe server and writes a reading pack.
- [Decide how to read an output trial](../../../_closed/layout-trials/issues/05-read-an-output-trial.md): a judge reads a run of trials, and the owner reads the findings.
- [Story damage and the false screen](../../fable-audit/assets/story-damage-and-false-screen.md): faults found in Autoplay runs.
- [Autoplay runs history table](../../../issues/pending/03-autoplay-runs-history-table.md): a table of past Autoplay runs.

## Not yet decided

How many games a run needs, who reads them, and what counts as a story fault.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). `scripts/trial.py` runs and resumes Autoplay trials and is in active use; the ticket set no task beyond that.
