# Build the Rewrite panel

Type: task (HITL)
Status: resolved
Blocked by: 02, 04

## Question

Build the Rewrite panel in the Game tab, as [the map](../map.md) decides, and let the owner try it.

## Context

- The Game tab is a flex row: the story log takes four parts and the picture sidebar one (`.main-container`, `.story-log` and `.visual-sidebar` in `assets/styles.css`, in the shell `assets/index.html`). While the panel is open, it takes the sidebar's place, and the story log and the panel share the width.
- The Retry, Edit and Delete buttons of a Message are in `NarrationLogTemplate` (`src/adapters/driving/http/templates.rs`). The Rewrite button goes beside Retry, on the last Message only.
- `docs/diataxis/reference/frontend/dashboard.md` names the parts of the screen. Add the panel there.
- The browser scenarios are in `assets/spec/browser_rewrite.md`, written by ticket 01. Move the file to `docs/specs/browser_rewrite.md` with the tests that cover it.

## Done when

- The browser scenarios pass (`python build.py browser`).
- `/chronicler-ui-investigator` screenshots show the panel open beside the story log, a chat with two Drafts, and the story after a Draft is used.
- The owner refits an opening Narration to a new Author's Note with the panel, and says whether it does what he wanted. Record his words in the Answer.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.

## Answer

Built the Rewrite panel in the Game tab and moved `browser_rewrite.md` to `docs/specs/browser_rewrite.md` with Playwright coverage in `tests/browser/rewrite.rs`.

- **UI and diff.** Look A ("Chat") splits the width in half beside `#story-log`. The shell owns `#rewrite-panel`, `.rewrite-close`, `.rewrite-refusal`, and `#rewrite-form` outside the morphed `rewrite-panel` part. Word changes render on the server (`DraftChanges::between`) and toggle with `Show changes`. Stop shows beside the disabled Autoplay button during a Draft Job.
- **Screenshots.** Captured live against `opencode-go-deepseek-v4.1-flash`: [panel with two Drafts](../assets/panel/panel-two-drafts.png), [Show changes toggled](../assets/panel/panel-show-changes.png), and [story after using a Draft](../assets/panel/panel-after-use.png).
- **Owner approval (2026-12-13).** After seeing the screenshots and the live preview on port `19440`, the owner approved merging the branch ("You can merge it in and stop the preview server").
