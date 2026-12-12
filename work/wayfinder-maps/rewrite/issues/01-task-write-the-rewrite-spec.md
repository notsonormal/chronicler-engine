# Write the Rewrite spec

Type: task (AFK, decide and do)
Status: open
Blocked by: —

## Question

Write `docs/specs/rewrite.md`: the scenarios that pin down the decisions of [the map](../map.md), before any code. Settle the points under "Not yet specified" that the spec needs.

## Context

- Every decision is in the map's "Decisions so far". The words Rewrite and Draft are defined in its Notes.
- Follow the format of the other files in `docs/specs/`, for example `swipe_new.md` (Retry) and `swipe_switch.md`. Use the next free section number. On 2026-12-12 the highest one was 46.
- The open points for this ticket:
  - The memory entries of a Swipe made from a Draft. Either copy the entries of the old Swipe, or run the story memory writer in the Job that uses the Draft. The rule that an entry belongs to the Swipe whose Job wrote it is in `docs/specs/story_memory.md`. A rule change goes there first.
  - The wording of the closing block of a Draft prompt.
  - What the panel shows while a Draft is written, and after a failed Draft Job.
  - An open panel when the story changes under it: a Retry or a delete of the Message, or a switch of Game.
- A point that changes what the player sees goes to the owner before the spec settles it. A point inside the engine is decided here, with the reason written in the spec or the map.

## Done when

- `docs/specs/rewrite.md` has a scenario for each of these cases:
  - writing a Draft, a comment that revises it, and another Draft from the Swipe arrows
  - using a Draft, and the Quantifier after it, also for a typed Input, where the Quantifier does not run
  - a Trigger that fires after a Draft is used
  - the copied `/guide` direction
  - a request on a Message that is not the last one, and a request while the Game is busy.
- A browser spec covers the panel: it opens from the last Message, it replaces the picture sidebar, and it closes.
- The open points above are settled, and the map's "Not yet specified" says so.
- The docs checks pass (`python build.py clippy` runs them), and the owner approves the commit.
