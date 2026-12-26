# The story log loses its end when the window gets narrower

Source: the look at every changed screen at the end of [the Rust catch-up](../../wayfinder-maps/go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) (2026-12-25). The script is shared by Rust and Go.

## The defect

- **Known:** the story log stands at its end, and the window goes from 768 to 375 px wide. The log then stands 629 to 1070 px above its end, and it does not follow new Narrations.
- **Known:** Esc on the editor of a long last Message leaves the log 407 px above its end.
- **Inferred:** the narrower text makes the log longer, the browser sends a scroll event before the `ResizeObserver` runs, and `dashboard-story-log.js` reads that event as the player scrolling up.
- **Guessed:** turning a phone does the same. Nobody tried it.

Evidence: `~/.local/share/chronicler-evidence/issues/119/`.

## Done when

- A log at its end stays at its end through a change of the window width and through a cancelled edit, and follows the next Narration.
- A player who has scrolled up keeps the place.
- A browser test shows each.

[Issue 113](113-bug-a-late-scroll-can-close-an-error-detail-that-the-player-just-opened.md) is also about a scroll that the player did not make. Look at both together.
