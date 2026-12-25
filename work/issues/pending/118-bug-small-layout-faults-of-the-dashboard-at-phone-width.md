# Small layout faults of the dashboard, most of them at phone width

Source: the look at every changed screen at the end of [the Rust catch-up](../../wayfinder-maps/go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) (2026-12-25). All come from the assets or texts that Rust and Go share. Evidence: `~/.local/share/chronicler-evidence/issues/118/`.

## The defects (all known)

1. **Settings at 375 px:** the line "Last call failed at …" of a Degraded Role does not wrap. It runs out of its card, and its Details button is off the screen. Cause: `.error-disclosure { white-space: nowrap }` and `.role-health-slot { flex: 0 0 auto }`.
2. **LLM Messages at 375 px:** the Open button is cut off on a card with an ERROR badge, and gone on a card with a long model name. Cause: `.llm-message-header` does not wrap.
3. **Story log at 375 px:** a very long single word in an event name runs under the buttons and hides the time. Fix: `overflow-wrap: anywhere`.
4. **Undefined colours:** `styles.css` uses `--color-border-light` and `--color-text-secondary` and defines neither. The border of the Room button is therefore brighter than that of its neighbours.
5. **Dialogs:** the buttons stand 1 px from the lower edge until the form is scrolled to its end, and 21 px there.
6. **Settings:** "The connection test failed." touches the buttons above it.
7. **Texts:** the dialog of a recorded call has the title "Objective check (Objective check)". The Prompt Presets page writes "Objective Check", and Settings writes "Objective check".

## Done when

- Each fault is gone at 375, 768 and 1280 px, and a layout test covers faults 1 to 3.
- A check finds a CSS variable that is used and not defined.
