# A late answer gives back a sent Action, and keeps the Games tab open after a switch

Source: [ticket 24](../../wayfinder-maps/go-gate-speed/issues/24-task-fix-the-browser-tests-that-fail-at-random.md) of the `go-gate-speed` map (2026-12-21), which fixed browser tests that failed at random.

## The defects

Both appear only when the engine's answer to a click arrives after the page's own 1 s refresh already shows the result. The page scripts of both defects are the same in the Rust and the Go version (Rust `26196716`, Go `365572a`).

1. **A sent Action comes back into the Action input after it worked, so Enter sends it again.**
   - **Known:** it happens in the Go version when the answer of `POST /action/check` is 2.5 s late.
   - **Known:** `rememberUnsavedAction` in `assets/dashboard-action-area.js` notes the last Message id when the answer arrives. By then the screen already shows the new Messages, so the page decides that the Job had no effect and gives the Action back.
   - **Inferred:** the confirm of a text-check preview has the same defect, because it calls the same function.
   - **Inferred:** it is rare with a real language model, because the answer must be later than the whole narration.
2. **After Switch on the Games tab, the page stays on the Games tab.**
   - **Known:** it happens in the Go version when the answer of `POST /games/{id}/switch` is 2.5 s late.
   - **Known:** `assets/dashboard-panels.js` listens on `body` for the end of the request. The refresh has already removed the clicked button, so its event no longer reaches `body`.
   - **Inferred:** three more `body` listeners can have the same weakness, in `dashboard-dialog.js`, `dashboard-rewrite.js` and `dashboard-saves.js`.

Evidence: `~/.local/share/chronicler-evidence/issues/112/product-bugs-probe.spec.ts` shows both on the Go version, and `product-bugs-probe.log` beside it has the result.

## Proposal

- For the first defect, note the last Message id when the request starts.
- For the second defect, listen to the request itself and not to the button, in one helper that all four listeners use.

`assets/` is owned by the Rust repo until the switch to Go, so a fix before the switch goes there first.

## Done when

- Each defect has a browser test that fails before the fix and passes after it.
- The three other listeners are checked, and fixed where they have the weakness.

## Comments

- 2026-12-21 (owner decision): not fixed now, so that the speed work on the Go gate goes on without a side task.
