# Run one whole game with the kept changes

Type: task (AFK)
Status: open
Blocked by: 01, 04, 05, 10, 11, 12, 13, 14, 16

## Question

Does a whole Autoplay run with all the kept changes hold up against a reference run on the commit before them?

## Context

- **Why (owner, charting).** A gain on single calls may not hold over a long story. The survey lists what only a whole game shows: the cache over a long history, history cuts, drift of repetition and voice, a wrong state feeding the next Narration, Triggers, early stops, and the budget end to end.
- **How (known).** `python scripts/trial.py run` on the setup `redmist_julian`, about 3 M tokens and 20 minutes for 100 Cycles; `trial.py compare` for the two packs. The owner reads; the judge of [Decide how a judge is used, and check it against the owner](09-judge-check.md) may help.
- If the run shows harm, split the kept changes to find the cause.
- A new trial ticket of this map adds itself to the Blocked by line.

## Done when

The owner accepts the run, or the change that caused harm is found and reverted.
