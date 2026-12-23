# Task: can a model tell when a scene may end?

Type: task (AFK trial, then the owner decides)
Status: open
Blocked by: —

## Question

Can a cheap model read a scene and say whether the story is moving, and whether this is a good moment to end the scene? If it can, the late events and the Nudges no longer have to rely on a count of Narrations alone.

## Context

- **Origin (owner, 2026-12-22).**
  - Raising and lowering the counts is a hack. We need a way to judge the state of the story: it moves towards an Objective, or it spins its wheels.
  - Some players enjoy a scene and want to stay. In general, assume that what the player does is fine, and do not push all the time.
  - A scene that never ends is a problem, and so is a scene that ends too early. He does not know yet how to get that balance.
- **What a count gets wrong (known, `~/.local/share/chronicler-evidence/new-worlds/day-2-scenes/autoplay-1/`).** `the_day_slips_by` came right after the cafe and told the whole dinner in one Message. `second_night_backstop` came just after Saffy appeared, and sent {{user}} home to sleep.

## Read this first: a simpler way did well (known, 2026-12-22)

The narrator already reads the whole story. So it can pick the moment itself, and no new question to a model is needed. A first test put one general Nudge into 16 stored Narration calls, 3 answers each, on `opencode-go-deepseek-v4.1-flash`:

> This scene has gone on for a while. When it reaches a natural pause, such as a goodbye, the end of a talk or an arrival, bring it to its close, and let the story move on: *(what comes next)*. While something is still happening, or a question is still open, carry on with the scene and leave this out.

| Kind of scene | Answers | What the narrator did |
|---|---|---|
| In the middle of something | 24 | Carried on in 19. In 5 it brought the scene to an end inside the story: Octal broke off the fight in 4, and a bartender sent {{user}} away in 1. |
| At a natural pause | 15 | Moved on in about 8. The dinner went on in all 3 of its answers. |
| Stuck (the ride to the bridge, Round 2) | 9 | Arrived in 5. The stored answers arrived in none of the 3. |

- **No answer cut into the middle of a scene,** as the two late events in `autoplay-1` did.
- **An ignored Nudge is not lost,** because it can repeat. In `first-wording/autoplay-2`, `dinner_winds_down` was left out while Monika's burn was treated. Three Narrations later it ended the meal.
- **Limits.** One reader, who knew the labels and also wrote them. The middle and pause cases have no new answers without the Nudge to compare with. The fights may get too short.
- **Evidence:** `~/.local/share/chronicler-evidence/new-worlds/wind-down-nudge/` (`answers.json`, and the script `winddown.py`).

**So the order changes.** First try this Nudge in whole Games (see "Next step" below). Run the trial with the two questions only if the Nudge is not enough.

**Next step.** Add a repeating wind-down Nudge to `the_plaza` and `the_night_meeting`. Move their late events far back, as a last resort. Keep the last case of `second_night_backstop`: in the Game `taken-in-front` it is what took Laurie. Then [ticket 61](61-task-play-day-2-with-a-player-who-stays-and-one-who-drifts.md) shows whether it suits a player who stays and one who drifts.

**If that works, it can become one rule of the engine (inferred).** When a scene has gone on for long, the engine itself adds this text, with the direction of the next Objective as "what comes next". The World author then writes no late Nudges, and fewer late events. It would also answer [ticket 59](59-task-show-the-narrator-the-next-objective.md) in part: the narrator sees the next scene only when it is almost time for it. The owner decides this in [ticket 55](55-grilling-rethink-how-a-story-is-steered.md).

## The second way, if the Nudge is not enough (inferred, not decided)

Two questions, asked after a Narration:

1. **How is the scene going?** Moving (towards its end), enjoying (new things happen, but not towards the end), or stalled (nothing new happens, or {{user}} only waits).
2. **Is this a natural pause?** For example a talk that is over, a goodbye, or an arrival. A fight or an open question is not a pause.

Used together, they could give the balance that the owner asks for:

| The scene | What the engine does |
|---|---|
| Moving | Nothing |
| Enjoying, not long yet | Nothing |
| Enjoying, long | Waits for a natural pause, and then moves on |
| Stalled | A Nudge first. An event if it stays stalled. |

So every scene ends at some time, and none ends in the middle of something. A count still says what "long" is, but it no longer picks the moment.

## The trial

1. **Pick about 40 Narrations** from the stored Games in `~/.local/share/chronicler-evidence/new-worlds/`. Take all kinds: the two cut scenes above, the 19 Messages of cake baking ([ticket 40](40-build-simplify-the-pk-girl-flow.md)), long talks of the Socialiser in Round 2, and fights.
2. **Label them first, before any call.** The owner checks the labels, or at least the 10 that are hardest. "Enjoying" is a matter of taste, and his taste counts.
3. **Ask the model both questions,** 3 times for each Narration, with `opencode-go-deepseek-v4.1-flash`. Give it the text of the story and the current direction.
4. **Count** how often it agrees with the labels, and how often it changes its answer.

Cap `$0.20`.

**Done when** the owner has the table and the wrong answers. A wrong "stalled" is the worst fault, because it pushes a player who is having fun. If the model is good enough, [ticket 55](55-grilling-rethink-how-a-story-is-steered.md) decides the design.

## What already exists

- The Objective check reads the story after each Narration ([the spec](../../../../docs/specs/objectives.md)). The new questions could go into that call. Test them alone first, so that a bad answer has one cause.
- `done_when` already says when a scene is over. This ticket is about a scene that is not over.

## Not in scope

- Any engine change.
- Meters of the player's mood or type ([game rules](../../game-rules/map.md)).

## Failure modes

- **The model cannot tell "enjoying" from "stalled".** Then test question 2 alone. "Long, and a natural pause" would already have prevented both cuts.
