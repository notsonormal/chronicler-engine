# Scroll anchoring unpins the story log while the images of a Message load

Type: bug
Source: the browser tests of the Go repo, 2026-12-19 (go-port ticket 01, branch `go-port/01-setup`). The browser scenario `browser_story_log.md` 18 failed in about half of the gate runs on the Death Flag opening.

## What the player sees

This is the same symptom as [issue 69](../closed/69-bug-the-story-log-stops-short-of-its-end-while-images-load.md), and it still happens after that fix. The player opens a Game on Death Flag, whose opening Message holds twelve images. The story log stops 400 to 870 px above its end. It happens most often when the images come from a warm cache or a fast local server.

## Why it happens (known in the Go repo, inferred for Rust)

- Issue 69 added `followStoryLogBottomWhenAnImageArrives` in `assets/dashboard-story-log.js`. It writes the bottom at each image `load` event while `storyLogPinnedToBottom` is true.
- The images have no height until they decode (`width:100%; height:auto`). When several images decode in one frame, the log grows before their `load` events run.
- Chrome's scroll anchoring then moves `scrollTop` by itself and fires a `scroll` event. `pinStoryLogToItsScrollPosition` measures a gap of 400 to 870 px at that event. Its "this is the follow's own write" guard does not match, so it sets the pin to false. The `load` events then come, and the follow ignores them.
- **In-page log of a failing run (Go repo):**

  ```
  236ms scroll  pin=true  top=5804 sh=6353 gap=0
  259ms scroll  pin=true  top=6252 sh=7668 gap=867   (grew +1315, scrollTop +448, no load event yet)
  259ms frame   pin=FALSE
  536ms+ img-load ... pin=false                      (every load is ignored)
  ```

- **Reproduction:** a capture `load` listener on `document` replays each image's `load` event 400 ms late. It failed 6 of 6 runs. With `#story-log { overflow-anchor: none }`, the same reproduction failed 0 of 6 runs, and plain runs failed 0 of 8. The reproduction is `tmp/zz_repro.spec.ts.keep` in the Go worktree `/workspace/worktrees/chronicler-engine-go/01-setup`. It is git-ignored.
- **Rust:** not run, because a current Rust binary needs a build. The dashboard JS, the CSS, `index.html` and `data/` in the Go repo are byte-identical to the Rust `main` at `7bef27a`. So Rust very likely has the same defect. Rust's test of scenario 18 uses a text-only stub, so it cannot show this.
- **Also seen:** an image that fails to load changes the height of its box too (42 px). The follow listens to `load` only.

## Questions for triage

- Which fix? (a) Unpin only on a scroll that the player causes, such as a `scrollTop` that went down, or a wheel, touch or key event. (b) `overflow-anchor: none` on `#story-log`, so only the follows move it. (b) is one line and removed every failure. (a) also keeps the player's own scroll position safe from anchoring, but it needs more code.
- Should the follow also run on an image `error` event?
- A new spec scenario, "the log still follows its bottom after a burst of images", with a test in both repos that uses the deferred-load technique. The Go test of scenario 18 now holds the image requests, so it checks only what scenario 18 says.

## Done when

On the Death Flag opening, with deferred `load` events, the story log ends at its bottom in 10 of 10 runs, in the Rust browser tests. The fix reaches the Go repo through the next sync of the shared files.
