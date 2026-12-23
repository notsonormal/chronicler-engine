# Build the second pick: live story

Type: prototype
Status: resolved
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

## Answer

Resolved 2026-12-23. **Yes for the story of one click. As a way to review a branch it is weak.** [Ticket 16](16-task-improve-the-second-pick.md) goes on from here.

Commit `2438a96` in `/workspace/code-map`. Start: `node prototypes/live-story/start.mjs`, then http://localhost:19447/. Stop "live page" first, because it uses the same port. `node prototypes/live-story/prepare.mjs <commit>` builds a commit in advance.

![live story: the story of one click](../assets/live-story/3-story.png)

![live story: a step opens its code](../assets/live-story/4-code.png)

![live story: a branch on the app](../assets/live-story/1-branch.png)

**Scores on the hard set**, first version. Each cell has the share of right answers and, in brackets, the median number of actions of the right answers.

| | Task 1 | Task 2 | Task 3 | Task 4 | Total |
| --- | --- | --- | --- | --- | --- |
| Live story | 44% (34.5) | 100% (26) | 89% (16.5) | 67% (31.5) | 69% (26) |
| Live page | 44% (21.5) | 100% (10) | 100% (18) | 100% (35) | 78% (21) |
| Recorded run | 89% (38) | 100% (23) | 100% (16) | 67% (33) | 89% (22.5) |
| Plain diff page | 100% (21) | 67% (25) | 89% (33) | 100% (20) | 91% (21) |

- **The cheap test passed:** both recordings read well at 700 pixels. But 28 and 32 steps are too many to take in at once, so the steps are now in one to five chapters. A fixed rule on recorded facts makes the chapters: the request, each model call, each save.
- **What works:** a click in the app shows what the code did, in the order of time, in columns for page, server, app, domain, database and model. The line "the answer is sent" divides it. The story grows while the Job runs. A step opens its code and marks the calls that ran and those that did not. The same click also runs in the old app, and the story marks new and gone steps. The chat works with a real model.
- **What does not:** the text check of an Action takes about 3 seconds before anything appears. The old app has its own Game, so a different step is an observation and not a proof.
- **The words of a step** come from the comment of the Go function. So they are as true as that comment.
