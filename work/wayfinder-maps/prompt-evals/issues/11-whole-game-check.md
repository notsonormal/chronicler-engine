# Run one whole game with the kept changes

Type: task (AFK)
Status: open
Blocked by: 05, 10

## Question

Does a whole Autoplay run with all the kept changes hold up against a reference run on the commit before them?

## Context

- **Why (owner, charting).** A gain on single calls may not hold over a long story. Only a whole game shows: the cache over a long history, history cuts, drift of repetition and voice, a wrong state feeding the next Narration, Triggers, early stops, and the budget end to end ([survey](../../../issues/assets/74-prompt-eval-loop/survey.md)).
- **How (known).** `python scripts/trial.py run` on `redmist_julian`, about 3 M tokens and 20 minutes for 100 Cycles, and `trial.py compare` for the two packs. Score both runs with the judges of [Build and check the judges](07-build-and-check-the-judges.md).
- If the run shows harm, split the kept changes to find the cause.
- An engine change from [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) that is built on this map adds its ticket to the Blocked by line.

## Done when

The run holds up against the reference, or the change that caused harm is found and dropped. The owner approves the merge.
