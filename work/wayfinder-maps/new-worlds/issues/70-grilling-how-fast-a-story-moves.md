# Grilling: how fast a story moves

Type: grilling
Status: open
Blocked by: [60](60-task-can-a-model-tell-when-a-scene-may-end.md), [66](66-research-how-to-make-a-model-keep-a-prose-style.md), [68](68-task-try-prose-styles-on-the-pk-girl.md)

## Question

How does a player or a World set the speed of a story, for example quick, normal or no rush, and what does each choice change?

## Context

- **Origin (owner, 2026-12-24).** "We should be able to set the tone or speed of the story (quick, normal, no rush, etc)". A player had said that The PK Girl drags.
- **Speed has two parts (inferred).**
  - **In one Narration:** how much happens, and how much description there is. Text in the prompt can change this.
  - **Over the story:** how many Narrations pass before the next event. In The PK Girl, 19 of the 32 Triggers wait for a fixed count of Narrations (known, `data/worlds/the_pk_girl/triggers.json` at `fc1495ec`). For example, the kidnapping waits for 2, and the late event of the plaza for 20. A sentence in the prompt does not change these counts.
- **So a prompt line alone is half a setting (inferred).** With "no rush", the narrator would linger, and an event would still cut the scene at its count.
- **What may help.** [Ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md) tests a Nudge that ends a long scene at a natural pause. The speed could set when that Nudge starts, in place of many counts written by hand.
- **It is hard to know when a scene should end (owner, 2026-12-24).** "Maybe some people would like to hang around Monika's house for ages. Or wander around the plaza for 2 hours with different characters."
- **Today the story ends both of those scenes by force (known, `triggers.json`).** Four events only say that time has run out:

  | Event | Narrations before it comes |
  |---|---|
  | `second_morning_backstop`, the first night at Monika's house | 8 |
  | `the_day_slips_by`, the plaza | 20 |
  | `the_evening_passes`, the dinner | 14 |
  | `second_night_backstop`, the second night | 12 |

  The other events are things that happen to the player, for example the kidnapping or Octal at the warehouse.
- **Response Length is something else.** It sets the words of one Narration. A quick story can have long Narrations.
- **Tone.** The World's Writing style field holds it today. The PK Girl's says "Light and quick", which is a tone and a speed in one sentence.

## Questions to settle

1. **One setting or part of the prose style?** Recommended: its own setting, because a player may want the same style at another speed.
2. **Who sets it?** Recommended: the World suggests, and the player changes it for each Game, also in the middle of a Game.
3. **What it changes.** Recommended: both parts, the prompt and the time before events. An event in which something happens, such as the kidnapping, stays as it is. Only the events that say "time has run out" follow the speed.
4. **"No rush".** Recommended (proposed to the owner on 2026-12-24, no answer yet): time never runs out by itself, so nothing has to know when a scene should end. The player ends it, with what he does. A Character may sometimes offer the way on, and the offer is dropped when the player does something else. When the player only waits, the narrator uses the offer.
   - **To solve:** Autoplay and a passive player need the offer, or the story stalls. In the Game `taken-in-front`, `second_night_backstop` is what took Laurie, so the story needs another way to that point. A World also needs enough to do in the plaza for a stay of two hours.
5. **Tone.** Does it stay with the World, or can the player change it for a Game?

## What to try first

With the best style of ticket 68, send the same stored calls with a line for "quick" and a line for "no rush". If a judge cannot tell the answers apart, the prompt line does nothing. Cap `$0.20`.

## Answer
