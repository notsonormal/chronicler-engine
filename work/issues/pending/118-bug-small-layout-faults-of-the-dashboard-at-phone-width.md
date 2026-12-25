# Small layout faults of the dashboard, most of them at phone width

Source: the look at every changed screen at the end of [the Rust catch-up](../../wayfinder-maps/go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) (2026-12-25). All come from the assets or texts that Rust and Go share. Evidence: `~/.local/share/chronicler-evidence/issues/118/`.

## The defects (all known)

1. **Settings at 375 px:** the line "Last call failed at …" of a Degraded Role does not wrap. It runs out of its card, and its Details button is off the screen. Cause: `.error-disclosure { white-space: nowrap }` and `.role-health-slot { flex: 0 0 auto }`.
2. **LLM Messages at 375 px:** the Open button is cut off on most cards, worse with an ERROR badge, and gone on a card with a long model name. Cause: `.llm-message-header` does not wrap.
3. **Story log at 375 px:** a very long single word in an event name runs under the buttons and hides the time. Fix: `overflow-wrap: anywhere`.
4. **Undefined colours:** `styles.css` uses `--color-border-light` and `--color-text-secondary` and defines neither. The border of the Room button is therefore brighter than that of its neighbours.
5. **Dialogs:** the buttons stand 1 px from the lower edge until the form is scrolled to its end, and 21 px there.
6. **Settings:** "The connection test failed." touches the buttons above it.
7. **Texts:** the dialog of a recorded call has the title "Objective check (Objective check)". The Prompt Presets page writes "Objective Check", and Settings writes "Objective check".
8. **Room dialog, every width:** Save and Cancel touch. Its `.form-actions` has no `gap`, because each form sets the row by a rule of its own. One shared rule for `.form-actions` also covers faults 5 and 6.
9. **Games tab at phone width:** the name of the active Game shrinks to 23 px at 480 px and to nothing at 375 px, and the Persona goes under the Rename button. The Delete button of a saved Game stands 17 px outside its card at 375 px.
10. **Game tab at 768 px and below:** the portraits of the Characters present cannot be seen. The picture of the Room fills the low sidebar, and `overflow: hidden` cuts off the rest without a way to scroll. [What the sidebar shows](../../wayfinder-maps/dashboard-design/issues/08-the-visual-sidebar.md) decides its content.
11. **Game tab, every width:** the line "Restored swipe 2 / 2" touches the lower edge of the window. `.restore-notice` has no space below it.

Faults 8 to 11 come from the check of the whole dashboard on Go `main` at `1d6c58c` (2026-12-25).

## Done when

- Each fault is gone at 375, 768 and 1280 px, and a layout test covers faults 1 to 3 and 8 to 10.
- A check finds a CSS variable that is used and not defined.
