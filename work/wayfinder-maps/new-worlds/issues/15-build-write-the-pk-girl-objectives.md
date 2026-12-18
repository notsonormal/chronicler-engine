# Build: write The PK Girl's Objectives and trial them

Type: build (AFK)
Status: open
Blocked by: 14

## Question

Write The PK Girl World's Objectives from [the Objectives sketch](../assets/pk-girl-objectives-sketch.md), and change its Triggers to match. Cut its always-on plot outline to the premise. Then run the trial set of ticket 12, point 8.

## Context

- **The design** is the Answer of [Objectives that steer a story](12-grilling-objectives-that-steer-a-story.md), points 8, 11 and 12. **The engine** is [Build Objectives](14-build-objectives.md).
- **The sketch** lists the Objectives, the change to each Trigger and each Scenario's starting Objective, and the owner's open points. Settle those open points with the owner before writing the data.
- **The writing rule:** a timed Trigger assumes no place. Its direction covers each place where the player can be, and tells the narrator not to move him. Check every timed Trigger against it, starting with the kidnapping (ticket 12, point 11).
- **Jerrick and Josie** follow [their grilling ticket](13-grilling-jerrick-and-josie.md). If it is still open, leave them as they are.
- **The trials.** Three normal trials, one from each Scenario, and one passive trial whose Impersonate preset makes the player only look, talk and wait. The trial setups are in `scripts/trial_setups/pk_girl*.json`. The build decides where the passive preset lives so that players do not see it. Each trial records, for each Objective, the Message at which it was done and the count of Narrations it took. Paid calls need the owner's yes. The earlier trial packs are in `~/.local/share/chronicler-evidence/new-worlds/pk-girl-trials-2/` on the `wsl` machine.

## Done when

- `data/worlds/the_pk_girl/` holds `objectives.json`, the changed Triggers and Scenarios, and the shorter plot outline. `scripts/validate_data.py` and the seed tests pass.
- [The World note](../assets/pk-girl-world-note.md) describes the Objectives and the weak points of each timed Trigger.
- The four trials ran, and a short report compares them with the trials of 2026-12-17. The owner then picks the longest acceptable stretch with no progress.

## Output

The data on a branch, merged after the owner's approval, and the trial report as a linked asset.
