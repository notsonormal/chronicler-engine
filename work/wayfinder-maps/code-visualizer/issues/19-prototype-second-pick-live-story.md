# Build the second pick: live story

Type: prototype
Status: claimed
Blocked by: 14, 20

## Question

Can a click in the running dashboard show the story of its request, clear enough to follow it from the page to the database?

## Context

- Read the map's [Notes](../map.md#notes) and the Answer of [ticket 14](14-task-compare-the-prototypes-and-pick-two.md) first. The common brief is `/workspace/code-map/prototypes/BRIEF.md`.
- New folder `prototypes/live-story/`, a copy of what it needs from `live-page` and `recorded-run`. Both old prototypes stay as they are. It uses port 19447, the port of `live-page`; only one of the two runs at a time.
- **Test the idea before the build.** Put one live recording of `POST /action` and one of a request that has no stored recording, such as `POST /retrigger`, into the story of `recorded-run` at a width of 700 pixels. Both must read well with the rules that exist. If they do not, write down why, stop, and take pure "unrolled request" as the second pick instead.
- **The page:** the running app on one side, the story on the other. A click in the app shows the story of that request a moment later: the steps in the order of time, lanes for the layers, the line "the answer is sent", what it read and wrote. A step opens its code with the calls that ran. The divider moves, and one key gives the story the full width.
- **Before a click**, pointing at a control shows what would run, from the index. The page must make clear which of the two it shows: "ran just now" or "can run".
- **A branch:** the app shows outlines on the controls that run changed code. The story of a request marks the changed steps, the new ones and the gone ones. For the old side, the same click runs in the old app in the background, when that is possible; otherwise the stored recording or the index says it.
- **A job after the answer** (94 % of the calls of `POST /action`) must appear in the story while it runs, and not only at its end.
- **Friction:** the first build of a commit takes about 3 minutes. A command builds it in advance, so that an agent can run it when it finishes a branch.
- **Do not take over:** the long branch report of `live-page`, lists of package pairs, the full tree of the index beside the story, a chat that is open from the start.
- The app under test uses a mock model and its own database. Never the owner's data.

## Done when

`node prototypes/live-story/start.mjs` runs it. It is scored on the hard set and on the new set of ticket 20, beside `live-page`, `recorded-run` and the plain diff page. The Answer follows the map's Answer rules.
