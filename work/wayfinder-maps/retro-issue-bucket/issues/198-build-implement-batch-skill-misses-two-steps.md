# `/implement-batch` leaves a slice's gate red on the map links, and its branch cleanup fails

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can the text of `.agents/skills/implement-batch/SKILL.md` say who fixes the `map.md` links that a slice's deletions break, and how the slice branch is deleted?

## Context

Source: `/retro` 2026-12-15 of the `retro-fixes-1215` batch run (coordinator session and its sub-agents).

- **Known:** the skill gives `map.md` to the coordinator, and a build ticket's resolution deletes its source tickets. A slice that deletes a source ticket leaves a link to it in the map's Open tickets list, so `validate-work-records` fails the slice's own full gate. In this batch slices a, c and d finished with that failure, and slices e and f, branched later, failed their `--no-browser` and full gate on it until the coordinator fixed the map on the integration branch and the slices merged it.
- **Known:** step 4 says to delete the slice branch after the merge. `git branch -d retro-fixes-1215/slice-d` fails with "not fully merged" while the main checkout is on `main`, because `-d` checks the current `HEAD`, not the integration branch. `-D` after `git merge-base --is-ancestor` works. (Second sighting 2026-12-16 in `91d5ab8e` steps 76–77 on `character-and-persona-editor/13-world-personas`.)
- **Known:** a slice that branches before the coordinator merges `main` into the integration branch hits `assets/index.html` conflicts when `main` bumps `?v=` numbers (this batch's issue 92 removes them); step 6 merges `main` once, at the end.

## Done when

1. Step 4 says the slice edits the Open tickets list of `map.md` to unlink what it deletes (the Decisions line stays the coordinator's), or the coordinator does it before the first slice gate runs.
2. Step 4 says to delete a merged slice branch with `git branch -D` after `git merge-base --is-ancestor <slice> <integration>`.
