# `scripts/cdp.mjs click` does not focus input elements before clicking

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Can `clickStr` in `scripts/cdp.mjs` focus the clicked element (when focusable) before calling `el.click()` so that `cdp.mjs click <selector>` followed by `cdp.mjs type <text>` delivers text into `<input>` and `<textarea>` controls?

## Context

Source: `/retro` 2026-12-15 of the `ui-review-fixes` batch run (session `8ef1fc08`, Ticket 07 UI Investigator).

- **Known:** In `8ef1fc08`, running `node scripts/cdp.mjs click 803E899A '#command-form input[name="command"]' && node scripts/cdp.mjs type 803E899A "/"` printed `Clicked <INPUT> ""` and `Typed 1 characters`, yet the input's value stayed `""` (`focused: undefined`) and `#slash-menu` stayed empty. The investigator had to work around it with `cdp.mjs eval` calling `inp.focus()`.
- **Known:** `clickStr` (`scripts/cdp.mjs:406-441`) runs `el.scrollIntoView(...); el.click();` without calling `el.focus()`, whereas `typeStr` sends `Input.insertText` to whichever element currently holds focus. Earlier clicks in the same session worked only because the command input still held initial page focus.

## Done when

1. `clickStr` in `scripts/cdp.mjs` calls `el.focus()` when `typeof el.focus === 'function'` before `el.click()`.
2. Clicking an `<input>` after focus has moved elsewhere and running `node scripts/cdp.mjs type` populates the input.
