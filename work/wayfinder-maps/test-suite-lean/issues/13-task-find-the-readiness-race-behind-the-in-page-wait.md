# Find the readiness race behind the dropped in-page wait

Type: task (AFK)
Status: open
Blocked by: —

## Question

Why does `check_each_request_carries_the_game_the_page_shows` (tests/browser/stub/) fail about half the time when the page-open wait is one in-page script instead of `wait_for_story_log` plus `wait_for_screen_current`? Fix the cause, then try the in-page wait again.

## Context

- [Speed up the browser harness](12-task-speed-up-the-browser-harness.md), `## Answer`: the in-page wait cut the page-open wait from about 47 ms to about 20 ms per check (about 8 % of one batch), but the check's click on `.delete-btn` timed out after 30 s in 2 of 4 runs. It passed 6 of 6 runs with the old wait, so the change was reverted. The cause was not found.
- Inferred, not checked: a page or check that is ready by one wait's definition and not by the other's is a race a player could also hit.
- Decision behind it: answer 6 of [Decide browser harness trade-offs and `layout.rs`](02-grilling-browser-harness-and-layout.md) (each timing change kept only if measured).

## Done when

- The resolution names the cause, and the fix if the page or the check was wrong.
- The in-page wait is kept only if the check passes 10 of 10 runs and the stub tier is measured faster; otherwise the resolution says why not.
- `python build.py browser` passes.
