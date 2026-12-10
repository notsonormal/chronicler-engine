# The story log stops short of its end while the images of a Message load

Type: bug
Source: the coordinator's visual review of the Game management branch, 2026-12-08 (probe on port 3001, branch `game-management` at `18f7a355`).

## What the player sees

The player starts a new Game on the World "Death Flag: Your Family's Full of Villains". Its opening Message holds twelve images. The Game tab opens in the middle of the opening, 1,344 px above its end: `scrollTop` 5,492 of a possible 6,836. The scroll bar shows that the log is not at its end, but nothing else says so.

![The Game tab after a create: the log shows the middle of the opening](../assets/69-story-log-stops-short/new-game-opens-mid-story.png)

After a reload, the images are in the browser cache, and the same log opens at its end (`scrollTop` 6,836 of 6,836).

## Why it happens (inferred from the code, not traced in a browser)

`followStoryLogBottom` in `assets/dashboard-story-log.js` (about line 207) sets `scrollTop` to the bottom. It retries each frame only until the log can scroll (`storyLogCanScroll`), for at most 1 s. An image that loads later still grows the log, so the bottom moves down and the log stays where it was. Text-only Messages do not show this, because their height is known at the swap.

## Why it matters

- PRODUCT.md principle 1, "The story comes first": the first view of a new Game, or of a switched-to Game, can open in the middle of a Message.
- The same follow runs after each screen load. So a new Narration with an image, which a World can attach, may land below the fold too (guessed, not tried).
- The Game tab review found the same kind of problem with the options dock (P2, `work/wayfinder-maps/game-management/assets/game-tab-review/report.md`, "the log does not move to its bottom").

## Questions for triage

- Should the follow also run when an image inside the log loads, as long as the log was at its end before the load? Or should images get a fixed box (width and height from the stored image) so that the height is known at the swap?
- Does this belong with the story log work in issues 19 and 23?

## Done when

- A browser scenario opens a Game whose newest Message holds images that load after the swap (for example, through a slow image route in the stub server), and checks that the log ends at its bottom once the images have loaded.

## Plan (coordinator, owner asked for the work on 2026-12-09)

- A stored image has no known width and height, so a fixed box is not possible without new data. The follow keeps going instead: a log that is at its end stays at its end while the images of its Messages load. A player who scrolled up is never moved, and an open edit still owns the position.
- "At its end" must be known from before the image grew the log. A check made in the image's `load` event measures the grown log and is always false. So the script keeps a pinned state that a player's scroll updates and a follow sets.
- This is its own fix. Issues 19 and 23 are about reading back through the log, not about the first view.
