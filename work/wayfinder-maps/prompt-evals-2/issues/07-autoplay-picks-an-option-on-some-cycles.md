# Autoplay picks an Option on some Cycles

Type: build (AFK)
Status: claimed
Blocked by: —

## Question

Can an Autoplay run, when the last Narration offers Options, pick one of them as the player's next Input on some of its Cycles, so that a whole-Game eval run contains clicked Options without changing what a run without Options does?

## Context

- **Known.** The next Job of an Autoplay run is a Continue when the last Message is an Input and an Impersonate in every other case (`JobRequest::next_in_autoplay`, `src/domain/model/generation.rs`; `AutoplayRun::decide`, `src/application/autoplay/driver.rs`; rule in `docs/specs/autoplay.md`). It never reads Options.
- **Known.** A click on an Option in the dashboard fills `#command-input` with the Option's raw text and sends it as an ordinary Action (`useOption`, `assets/dashboard-action-area.js`). The Options of a Narration are stored with that Message and render in `#options-dock` while `options_always_on` is set.
- **Source.** [Ticket 03](03-options-presets-in-a-whole-game.md): its whole-Game check needs an Autoplay run that clicks Options. Filed 2026-12-16 when issue 89 shipped.

## Done when

- When the last Narration has Options and the Cycle takes an Option, the next Job is an Action with the chosen Option's raw text, instead of an Impersonate. The rule is deterministic, and a run with no Options is unchanged (existing scenario 41.1 and the rest of `docs/specs/autoplay.md` still hold). Both clicked and unclicked Cycles occur in a 100-Cycle run.
- A new scenario in `docs/specs/autoplay.md` and the rule sentence it changes, with the tests the spec uses (`tests/http/autoplay.rs`, `docs/specs/` scenario tests).
- The full gate passes, and it merges to `main` with the owner's approval.
