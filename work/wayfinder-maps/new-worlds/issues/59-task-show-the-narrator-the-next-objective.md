# Task: show the narrator the next Objective

Type: task (AFK trial, then the owner decides)
Status: open
Blocked by: —

## Question

Does the story fit together better when the narrator also reads what comes after the current scene? Or does it then rush ahead?

## Context

- **Origin (owner, 2026-12-22).** "Should the story know what the next objectives are?" It could then tell when a Game does not move towards them.
- **Today (known).** `<Objective>` holds only the directions of the current Objectives. [The spec](../../../../docs/specs/objectives.md), scenario 1, says that no later direction shows.
- **Why it matters (known, `~/.local/share/chronicler-evidence/new-worlds/day-2-scenes/cafe-then-gammex/`).** The narrator put Laurie in the kitchen at night. Only the next Objective said that she leaves alone before dawn. It opened one Message later and contradicted the scene.
- **It fits decision 53,** which keeps context in and does not hide it.
- **Recommended in question 5 of [ticket 55](55-grilling-rethink-how-a-story-is-steered.md):** the open scenes and the next one, never the whole plot.

## The trial

1. Take stored Narration calls: 10 from the end of a scene, and 10 from the middle of a scene. Use the Games in `~/.local/share/chronicler-evidence/new-worlds/day-2-scenes/` and `design-round-2/`. Take the calls of the kitchen scene in `cafe-then-gammex` too.
2. Replay each call as stored, and with the direction of the next Objective added under its own line, for example "What comes after this. It is not time for it yet." 3 times each.
3. A reader who does not know the version marks each answer: does it fit what comes next, does it start the next scene too early, does it give away a secret?

"Next" means each waiting Objective whose needed Objectives are all current or ended.

`scripts/eval/loop.py run` replays stored calls with text edits. Cap `$0.30`.

**Done when** the owner has the counts and six pairs of answers to read. If he says yes, file a build ticket. It changes `render_objective` and scenario 1 of the spec.

## Not in scope

- Options and Impersonate. More plot in Options can mean more leaks, and [ticket 57](57-task-try-options-and-impersonate-without-the-objective-text.md) asks what they should read at all.

## Failure modes

- **The narrator rushes.** The 10 calls from the middle of a scene are there to show it.
- **A direction is written for its own time,** such as "The third day is dawning". Read too early, it can look like a fact. If so, the World needs a second, shorter sentence for each Objective. Tell the owner, because that is more to write.
