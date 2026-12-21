# Task: fix two page bugs that a late answer causes

Type: task
Status: open
Blocked by: 24

## Question

How do we fix the two page bugs that [ticket 24](24-task-fix-the-browser-tests-that-fail-at-random.md) found, in the shared page scripts of the Rust and the Go version?

## Context

- Both appear only when the engine's answer to a click arrives after the page's own 1 s refresh already shows the result [K, `~/.local/share/chronicler-evidence/go-gate-speed/flakes/product-bugs-probe.spec.ts` and `.log`]. The two scripts are the same in both repos [K, Rust `26196716`, Go `365572a`].
- **Bug 1: a sent Action comes back into the Action input after it worked, so Enter sends it again.** `rememberUnsavedAction` in `assets/dashboard-action-area.js` notes the last Message id when the answer arrives. By then the screen already shows the new Messages, so the page decides that the Job had no effect and gives the Action back. The confirm of a text-check preview uses the same function [I].
- **Bug 2: after Switch, the page stays on the Games tab.** `assets/dashboard-panels.js` listens on `body` for the end of the request. The refresh has already removed the clicked button, so its event no longer reaches `body`.
- Three more `body` listeners have the weakness of bug 2: in `dashboard-dialog.js`, `dashboard-rewrite.js` and `dashboard-saves.js` [K for the listeners, I for the weakness]. Check each one.
- The proposal, which waits for the owner: for bug 1, note the last Message id when the request starts. For bug 2, listen to the request itself and not to the button, in one helper that all four listeners use.
- `assets/` is owned by the Rust repo and is frozen on Go `main`. The proposal is to fix it on a branch of the Rust repo with browser tests. Go then gets it in the catch-up of go-port [ticket 28](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md).

## Done when

Both bugs have a browser test that fails before the fix and passes after it, and the three other listeners are checked. The fix is on Rust `main`, and the go-port catch-up ticket names it.
