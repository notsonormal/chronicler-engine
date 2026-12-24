# Task: the chase never ends when the player skips the bridge

Type: task
Status: open
Blocked by: —

## Question

How do the Objectives of The PK Girl follow a player who goes straight to the grey building?

## Context

- **The fault (known, played on 2026-12-24).** The player rode from the mall straight to the grey building and went down to the cellar. `the_chase` stayed current for all 9 Narrations. Its `done_when` asks that he "has reached Langston Bridge and lost the white helicopter's trail", and he never stopped at the bridge.
- **What the player sees.** The Objective still says that a helicopter carries Cassie away. So the narrator flew Cassie out of the cellar a second time, and the rescue could not begin.
- **A milder form (known).** In another Game, the player was already inside the building when `the_bridge_lead` became current. "Go down" then led back outside, because Laurie wanted to ask at the bar.
- **Where:** `data/worlds/the_pk_girl/objectives.json`, `the_chase`, `the_bridge_lead` and `the_small_window`. The same fault can sit in any `done_when` that names the usual way and not the result.
- **The evidence:** `~/.local/share/chronicler-evidence/new-worlds/pk-prompt-play/`. The milder form is in `chronicler_3061.db`, Game 2. The copy of `chronicler_3062.db` misses the end of Game 3, where the fault was, because the copy left out the newest writes. To see it again, play these commands from the mall: "Get on the bike, Laurie. West.", "Ride to the big grey building.", "Find a way in at the back.", "Go down to the cellar, quietly.", "Look for Cassie.", "Break the lock."

## Plan

1. Write each `done_when` of the chain so that it is also true when the player is already past it. Example: "has reached Langston Bridge, or has found the grey building".
2. Check the other Objectives of the World for the same fault.
3. Play the start twice on a fresh database: once straight to the grey building, once by the bar.

This is World data. It reaches the Go version with the last sync.

## Done when

A player who goes straight to the grey building meets the rescue, and the way by the bar still works.
