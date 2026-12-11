# Find what a prompt eval loop needs, from the trials so far

Source: the owner, 2026-12-10. To test the narrator or the Quantifier, he wants to take the same story and try many versions of a prompt without playing the whole game, like the evals of coding agents. The trials so far should show what the trial loop is missing. A whole-game trial is still needed at times.

## Why

- `scripts/trial.py` plays a whole Autoplay run, so each question costs a full story, and the stories drift apart after the first turn.
- In two days, three throwaway tools replayed stored LLM calls with a prompt change: issue 59's `tmp/an_trial/trial.py` and `judge.py`, and issue 73's temporary `src/trial_replay.rs`. Retro ticket 157 ("No script replays a stored LLM call with a prompt change", now moved to [Decide what the eval loop must do](../../wayfinder-maps/prompt-evals/issues/03-eval-loop-design.md)) asked whether a kept script should do it.

## Steps

1. A read-only survey of every prompt trial so far writes `../assets/74-prompt-eval-loop/survey.md`: per trial, the question, the smallest unit that could answer it (one call, a short chain, a whole story), how it was judged, what it cost, and what went wrong.
2. The owner decides ticket 157, with the survey as its evidence.

## Comments

- 2026-12-10, step 1 done: [survey.md](../assets/74-prompt-eval-loop/survey.md). Closed: step 2 and the owner's eval-loop question moved to the map [Prompt evals](../../wayfinder-maps/prompt-evals/map.md), ticket [Decide what the eval loop must do](../../wayfinder-maps/prompt-evals/issues/03-eval-loop-design.md).
