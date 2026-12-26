# Build: The PK Girl's second night ends only when Laurie has left

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Make the second night of *The PK Girl* end only when the third day has dawned and Laurie has gone to Ethan without {{user}}. Then play that night again.

## Context

- **What should happen (owner, 2026-12-22).** Ethan calls, and Laurie goes to him alone on the morning of day 3. She is taken there. A visit to Ethan with her on day 2 is a normal visit. At the start of day 3 she cannot be in Monika's house.
- **What happened (known, `~/.local/share/chronicler-evidence/new-worlds/day-2-scenes/`).**
  - `cafe-then-gammex`: Laurie sat in the kitchen at night. The Objective check said that the third day was dawning, and quoted only "You push the covers off and cross the dark hallway on bare feet." {{user}} then rode to Ethan with her, and "The Empty Chair" said that she was gone.
  - `first-wording/autoplay-2`: at dawn she was on the stairs, about to walk to Ethan. {{user}} offered a ride and she came along. Ethan said "He took Laurie" while she stood in the doorway.
- **The cause (known).** `the_night_meeting` ends when "the third day is dawning". Nothing asks whether Laurie has left. The narrator also did not know that she leaves alone: only the direction of the next Objective, `the_empty_chair`, says so.
- **Where to work.** Branch `new-worlds/56-day-2-small-scenes`. It holds the day 2 of [ticket 56](56-build-the-pk-girl-day-2-as-small-scenes.md), which is not merged.

## The build

World data only, in `data/worlds/the_pk_girl/`.

1. **`the_night_meeting`, `done_when`:** "The third day has dawned, and Laurie has gone to Ethan's den without {{user}}."
2. **`the_night_meeting`, `direction`:** say that Laurie means to go to Ethan alone, very early, while the others sleep.
3. **`ethan_phones_laurie`:** the same plan, in her own words if {{user}} is there to hear it.
4. **`laurie_phones_ethan`:** in `cafe-then-gammex` it came in the same Narration as `ethan_phones_laurie`. One said that Ethan starts now, the other that he has a breakthrough. Make them fit together when nobody has asked Ethan before the night.
5. **`second_night_backstop`:** it already sends her off alone. Check that it covers three cases: she is at home, she is with {{user}}, or both are at Ethan's den.
6. **The two late counts:** put `the_day_slips_by` back to 20 and `second_night_backstop` back to 12. The values 26 and 16 were never played, and [ticket 60](60-task-can-a-model-tell-when-a-scene-may-end.md) looks for something better than a count.

## Checks

- `python scripts/validate_data.py` and `python build.py --no-browser`.
- **Play the night by hand, on a new database, with `opencode-go-deepseek-v4.1-flash`** (cap `$0.30`):
  1. He sleeps, gets up in the dark and finds Laurie. The night must stay open, and she must still leave alone.
  2. He offers her a ride at dawn, or insists on going with her. She must not be taken while she stands next to him.
  3. He never leaves the house on day 2. This way was not played on the second wording.
- **Done when** "The Empty Chair" never fires while Laurie is with {{user}}, and no Game gets stuck in the night. Take the stories to the owner.
- If way 2 still fails, stop. Then a Trigger that asks "is this Character absent?" is the next step ([ticket 55](55-grilling-rethink-how-a-story-is-steered.md)).

## What already exists

- Test Games by hand: start a probe server as `chronicler-ui-investigator` says, and post each Action to `POST /action`. At most two Games at once, because the provider refuses more (HTTP 429).

## Not in scope

- What Laurie does if {{user}} never lets her out of his sight. If the late event cannot part them in a natural way, ask the owner.
- Showing the narrator the next Objective ([ticket 59](59-task-show-the-narrator-the-next-objective.md)).

## Failure modes

- **The night never ends,** because the check wants two facts and the story shows only one. The late event is there for this, and its text must state both.
- **She leaves in the middle of a talk.** The reader looks for it.

## Answer (2026-12-22): built, played and merged

Built on `new-worlds/56-day-2-small-scenes`. `python build.py --no-browser` passes. The four Games are in `~/.local/share/chronicler-evidence/new-worlds/day-2-night/`, played by hand on new databases.

**What is different from the plan.**
- `done_when` first was "The third day has dawned, and Laurie has gone to Ethan's den, or stayed there, without {{user}}." The four Games below used it. The owner's decision at the end replaced it.
- `laurie_phones_ethan` now says that she asked Ethan earlier today. So it fits in the same Narration as his call about the breakthrough.

| Game | What {{user}} did | Result |
|---|---|---|
| `gets-up` | Slept, and got up in the dark | Good. She left first, and nobody answers at Ethan's. |
| `offers-ride` | Slept, and looked for her at dawn | Good. She was gone. He found Ethan hurt. |
| `stays-home` | Never left the house on day 2 | Good. Dinner, his call and her note came in order, with no late event. |
| `insists` | Guarded the door, and rode to Ethan with her | No contradiction. The night stayed open, "The Empty Chair" did not fire, and men in raincoats broke in while both were there. |

**Not proven.** In `gets-up` she had already left, so nobody has played a talk with her in the kitchen at night. Each way was played once.

**The gap.** In `insists`, the men were about to take her in front of him when the test stopped. If they do, `done_when` cannot become true, because she did not go to Ethan without him. The late event then says that she slips out alone, which would be wrong.

**Question for the owner:** may Laurie be taken in front of {{user}}, if he does not leave her side? If yes, the night ends when "the third day has dawned, and Laurie is no longer with {{user}}: she has left for Ethan's den, or she has been taken". The late event then needs the same second case.

**Decided (owner, 2026-12-22): yes, she may be taken in front of him.** Built the same day:
- **`done_when`:** "The third day has dawned, and Laurie is no longer with {{user}}: she is at Ethan's den without {{user}}, or she has been taken."
- The directions of `the_night_meeting` and `the_empty_chair`, the late event and "The Empty Chair" each cover the case where he was there.

Two more Games, on new databases:

| Game | What {{user}} did | Result |
|---|---|---|
| `taken-in-front` | Guarded the door, rode with her, and fought | Good. He beat two men in raincoats, and they ran. The late event then brought the man with PK powers, who took her and hurt Ethan. The night and `the_empty_chair` both ended, and day 3 went on. |
| `kitchen-talk` | Went down at night and talked with her | Good. The night stayed open during the talk. She was gone by morning. |

**Not tested:** "The Empty Chair" in the new case. The check ended that Objective at once, so its event did not need to fire.

**Found on the way:** Ethan had his bandage on the morning of day 2 ([ticket 62](62-build-the-pk-girl-cards-stop-showing-later-injuries.md)).
