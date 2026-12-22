# Task: play day 2 with a player who stays and one who drifts

Type: task (AFK)
Status: open
Blocked by: [58](58-build-the-pk-girl-night-ends-when-laurie-has-left.md)

## Question

Day 2 of *The PK Girl* must suit two players. One wants to stay in a scene, and one gives the story nothing to work with. Does the story push the first too much, and the second too little?

## Context

- **Origin (owner, 2026-12-22).** He asked whether we still test with Bartle's player styles.
- **What we did (known).** The four styles exist in `scripts/blind_styles/` (Achiever, Explorer, Killer, Socialiser). Round 1 used all four, and Round 2 used all but the Killer. The trial of [ticket 56](56-build-the-pk-girl-day-2-as-small-scenes.md) did not: it had two Autoplay Games and two played by hand.
- **Why Autoplay is not enough (known).** Its Impersonate call reads part of the narrator's own prompt, so it follows the story too well.

## The trial

First add the wind-down Nudges of [ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md), "Next step". Then these Games test them too.

1. **Add a style, `aimless`,** in the form of the other four briefs: a reason to play, and no rules of behaviour. For example: "You play story games to pass the time. You follow no lead, and you wait to see what happens."
2. **Play two blind Games** of 40 Cycles from Scenario 2 (`the_second_morning`) with `scripts/blind_playtest.py`: one Socialiser and one aimless player. Options off. Each needs its own probe server and new database.
3. **A reader who does not know the design** lists each place where the story pushed the player on, and says whether it was too early, right or too late.

Cap `$0.60`, for the engine and the players together.

**Done when** the owner has the list and both stories. The Games are also new material for [ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md), which reads them next.

## Not in scope

- The Achiever, the Explorer and the Killer. They play when all of the World is ready.
