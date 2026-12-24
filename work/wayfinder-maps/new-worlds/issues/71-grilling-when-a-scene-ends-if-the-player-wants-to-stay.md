# Grilling: when a scene ends if the player wants to stay

Type: grilling
Status: open
Blocked by: [61](61-task-play-day-2-with-a-player-who-stays-and-one-who-drifts.md)

## Question

How does a scene end when one player wants to stay in it for hours, and another gives the story nothing to work with?

## Context

- **Origin (owner, 2026-12-24).** "It's hard to know when a scene should end if you don't force it. Maybe some people would like to hang around Monika's house for ages. Or wander around the plaza for 2 hours with different characters." He is not sure of the answer, and asked for a ticket of its own.
- **Earlier (owner, 2026-12-22, [ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md)).** Assume that what the player does is fine. A scene that never ends is a problem, and so is a scene that ends too early.
- **Today the story ends these scenes by force (known, `data/worlds/the_pk_girl/triggers.json`).** Four events only say that time has run out:

  | Event | Narrations of its Objective before it comes |
  |---|---|
  | `second_morning_backstop`, the first night at Monika's house | 8 |
  | `the_day_slips_by`, the plaza | 20 |
  | `the_evening_passes`, the dinner | 14 |
  | `second_night_backstop`, the second night | 12 |

  In the other events, something happens to the player, for example the kidnapping.

## The choices so far (none is decided)

- **A. The player ends the scene.** Time never runs out by itself. A Character sometimes offers the way on, and the offer is dropped when the player does something else. When the player only waits, the narrator uses the offer.
  - Good: nothing has to know when a scene should end.
  - Bad: a passive player or Autoplay may stall.
- **B. The scene ends late, at a natural pause.** This is the wind-down Nudge of ticket 60.
  - Good: every scene ends, and none is cut in the middle.
  - Bad: it still ends a scene that the player enjoys.
- **C. The count ends the scene,** as today.
  - Good: it is simple, and the story always goes on.
  - Bad: it cuts scenes.

The player's speed setting could choose between them ([ticket 70](70-grilling-how-fast-a-story-moves.md)).

## Questions to settle

1. Which choice is the normal one, and does a speed setting offer the others?
2. What tells a player who enjoys a scene from one who is stuck? Is it enough that the narrator reads what he does?
3. What happens to a part of the story that needs time to pass? In the Game `taken-in-front`, `second_night_backstop` is what took Laurie.
4. Does a long stay need more material, for example small things to do in the plaza with each Character? A setting cannot supply that.
5. Does the World author write the end of a scene, or does the engine do it ([ticket 55](55-grilling-rethink-how-a-story-is-steered.md))?

## What to read first

The two Games of ticket 61, one with a player who stays and one with a player who drifts. They show where the story pushed too early or too late.

## Answer
