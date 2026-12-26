# Browser checks fail when the dashboard page itself scrolls

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should every stub browser check also fail when the document is taller than the window? Then the gate, not a person, catches a change that makes the whole dashboard scroll.

## Context

Source: `/retro` 2026-12-21 of the new-worlds batch-2 session (`01a29859-bb46-7201-a128-7c6de919b972`) and its demo playthrough.

- **known** The batch's screen-reader fix put a `.visually-hidden` "Event: " label inside `.event-header`. `.visually-hidden` is `position: absolute` (`assets/styles.css:185-195`), and `.event-header` had no positioned ancestor. `document.scrollHeight` grew to 2800-3300 px against an 800 px window, and one turn of the mouse wheel moved the whole dashboard off the screen.
- **known** The full gate (13 browser tests), two code reviews and a `/chronicler-ui-investigator` pass at 1280, 768 and 375 px all passed. Only a person-style demo playthrough found it. The fix is `37884357`, with one check for that one screen: `check_an_event_narration_does_not_scroll_the_page` (`tests/browser/stub/story_log.rs:1009`).
- **known** The dashboard is a fixed-height layout: only inner panes such as `#story-log` scroll. Every converging stub check already runs `assert_screen_converged` after its body (`tests/browser/stub/support.rs:95`, `tests/test_utils/convergence.rs:28`), so one shared place runs after each check.

## Done when

1. After each check that `StubRunner::run_checked` runs, the runner asserts that `document.scrollingElement.scrollHeight <= window.innerHeight + 1` on the dashboard, and the failure names the check and both heights. A check that shows a page meant to scroll (if any) opts out by name, with the reason in a comment.
2. Reverting `37884357`'s CSS line makes several existing checks fail, not only the one added for it. Then put the line back.
3. `python build.py browser` passes.

## Further evidence (2026-12-25, the check of the whole Go dashboard)

Source: `/retro` 2026-12-25 of [the Rust catch-up](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md), coordinator session `01a299f5-da2b-77a4-aa3b-9ea1088fc873`.

- **known** Three more faults passed 256 browser tests and a visual review of the changed screens. The buttons of the Room dialog touch each other, the Delete button of a saved Game stands outside its card at 375 px, and the portraits cannot be seen at 768 px and below. They are faults 8 to 10 of [issue 118](../../../issues/pending/118-bug-small-layout-faults-of-the-dashboard-at-phone-width.md).
- **known** The runner that "Done when" names is the Rust one. After the switch, the check belongs in the Go browser tests. `tests/browser/layout.spec.ts` there holds the layout checks, and no test checks the height of the whole page.
- **Change to the plan:** build this in the Go repo only, after the switch.
