# A long dialog form hides why a save was refused

Source: the look at every changed screen at the end of [the Rust catch-up](../../wayfinder-maps/go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) (2026-12-25).

## The defect

- **Known:** in the World form at 1280 px, a save with an invalid Map JSON is refused, and the page shows nothing. The error text is under the sticky row of "Create World" and "Cancel". At 375 px only its first line shows. The text can be read only after a scroll to the end of the form.
- **Known:** the cause is in the shared assets, so Rust and Go both have it. `dashboard-errors.js` scrolls the error into view with `scrollIntoView({ block: "nearest" })`. The browser does not know that the sticky row (`#edit-dialog .form-actions` in `styles.css`) covers the lowest part of the dialog.
- **Known:** the Tab key has the same problem. It puts the focus on the Narrator Mode and Map JSON fields while the row covers part of them.
- **Inferred:** other long dialog forms do the same, because their error stands directly above the row too. Only the World form was tried.

Evidence: `~/.local/share/chronicler-evidence/issues/117/`.

## Proposed fix

Give `#edit-dialog` a `scroll-padding-bottom` of at least the height of the row. One line covers the errors and the focus.

## Done when

- A browser test shows that the whole error text of a refused World save is visible at 1280 and 375 px, and that the row covers no focused field.
- The same holds for each other form with an error text above the row.
