# Browser tests still poll `edit-dialog.open` directly instead of `support::wait_until_dialog_closed`

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

`62cfa3e8` added `support::wait_until_dialog_closed` for the `<dialog>` `close` event timing race in `settings.rs`, and `wsl-build-slots` hit the exact same race twice in `tests/browser/stub/screen_saves.rs` (where a private helper shadowed `support::wait_until_dialog_closed` and polled `.open` directly). Other browser test files still poll `edit-dialog.open` directly. Should a guardrail enforce `wait_until_dialog_closed` (and ban shadowing it) across `tests/browser/`, or should remaining sites stay review-only?

## Context

Source: `/retro` 2026-12-15 of the `wsl-build-slots` build (coordinator `5e62d898` tasks 70 and 88, and `DialogRaceFixer` `2a5557d6`, commit `4cdf6b52` on `wsl-build-slots`).

- **known** `assets/dashboard-dialog.js:93-99` runs `returnFocusAfterClose()`, `editDialogBody.replaceChildren()`, `editDialog.removeAttribute("data-saving")`, and `renderDialogStatus()` inside the `editDialog` `close` event listener, which fires a task after `dialog.close()` synchronously sets `.open = false`.
- **known** Commit `62cfa3e8` added `support::wait_until_dialog_closed` (`tests/browser/stub/support.rs:189-195`, checking `!dialog_is_open(page) && dialog_body_is_empty(page)`) after `run_stub_batch_8` failed 7 of 10 runs on WSL in `tests/browser/stub/settings.rs`.
- **known** In `wsl-build-slots`, `python build.py` failed twice in a row on `run_stub_batch_1` (`check_the_dialog_says_saving_until_the_screen_shows_the_save`, `tests/browser/stub/screen_saves.rs:238`: `left: "Saving…", right: ""`) because `screen_saves.rs:18-27` defined a private `wait_until_dialog_closed` checking only `.open` and line `226-235` polled `.open` directly.
- **known** On `main`, raw `document.getElementById('edit-dialog').open` checks remain in `tests/browser/stub/game_settings.rs:195,281,295`, `tests/browser/stub/form_failures.rs:179,246`, `tests/browser/stub/prompt_presets.rs:150,187`, `tests/browser/autoplay.rs:47`, and `tests/browser/games.rs:126`. (Note: some checks verify the dialog stays open or closed mid-flow rather than waiting after `close()`, so any guardrail would need a clear rule or exemption comment like `settle-guard-exempt` in `tests/infrastructure/guardrails/structure.rs:190`.)
- **known** Unlike [Won't do 92](../map.md#wont-do) ("Add a shared helper only if a second check hits it"), the shared helper `support::wait_until_dialog_closed` already exists and a second test file (`screen_saves.rs`) hit the same race on WSL.

## Options to decide

- **A.** Migrate post-close `edit-dialog` waits in `tests/browser/` to `wait_until_dialog_closed`, and add a guardrail in `tests/infrastructure/guardrails/structure.rs` banning raw `edit-dialog.open` checks (with an exemption comment where asserting "stays open") and local `fn wait_until_dialog_closed` definitions.
- **B.** Migrate only post-close `edit-dialog.open` waits in `tests/browser/stub/` to `support::wait_until_dialog_closed` without adding a new guardrail.
- **C.** Leave remaining files as-is until a check flakes (`Won't do` 92 pattern).

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. The Go Playwright tests read `.open` only for `<details>` elements, never for the dialog. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
