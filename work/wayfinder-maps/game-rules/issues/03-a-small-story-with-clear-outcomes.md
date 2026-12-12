# Build and play a small story with clear outcomes

Type: prototype (HITL)
Status: open
Blocked by: 02

## Question

Do rules and endings make a story more interesting when the World is built for them, and do the checks still work over a whole Game? The test is a small story whose outcomes are easy to see, for example a dating story with two or three Characters, relationship meters, and good and bad endings.

## Context

- The owner suggested a separate mini-story "that you can control to have more obvious dating-sim-like outcomes" (owner, 2026-12-12). Redmist (ticket 02) tests rules in a story that was not written for them. This ticket tests a story that was.
- Write the World as data (a few Rooms and Characters), with its rule set written beside it, using the kinds of rule that ticket 02 found worth designing. The engine cannot run the rules yet, so the rules run in a script over the Game, after it is played.
- Play it in Autoplay, in a few runs that should reach different endings, then run the checks over each run. Report whether the meters moved as a reader would expect, whether the right ending would have fired and when, and what went wrong.
- Show the owner the World, the rules and one run with its rule trace. He judges whether the story became more interesting.

## Done when

The owner has reacted to the prototype. The Answer records his verdict and the measured results, and the rule kinds the design should support.
