# Build: event Narrations move the player, and the last sync

Type: build
Status: claimed
Blocked by: 52

## Question

Does Go do the rest of what Rust does at `8c4dbd92`?

## Context

- **Rows of the [report](../assets/rust-catch-up.md):** B6 to B9 and rule R13. Read the shared rules in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) first.
- **Scenarios:** `actions` 8, 44, 45; `retrigger` 2, 10; `rewrite` 16; `swipe_new` 11, 16, 32; `story_log` 28; `story_memory` 45; `browser_options` 6; `browser_rewrite` 15; `autoplay` 20 (words only).
- **Sync:** `654b2b7a` at the start, then `8c4dbd92` at the end. **Size:** 250 to 300 lines of production Go (inferred).
- **A rule turned around.** Today an event Narration moves nobody. Now it moves the player, as an ordinary Narration does. The Go tests of `retrigger` 2 and 10, `rewrite` 16 and `swipe_new` 11 check the old rule and stay green after the sync.

## Plan

1. Sync to `654b2b7a`, record the prompts, and rewrite the tests of the changed scenarios.
2. Movement: remove the exception for event Narrations around `moveIfNamed` in `rules.Apply`. The story log shows the Room and the event on one Message. Change R14, R17 and G5 of `models/d1/spec.md`.
3. The Region of an added Room, with its three cases (B6) and the fallback for an unknown name (R13).
4. The memory writer turns reasoning off: `settings.EffortOff` on its copy of the Connection.
5. The two new browser tests for the scroll of the story log and the layout, plus the Rust browser test `check_an_event_narration_does_not_scroll_the_page`, which has no scenario.
6. Sync to `8c4dbd92`. It changes the data of The PK Girl and some words of the specs. Record the prompts and the DOM parity page of `worlds` again.

Nothing stored changes shape in this ticket.

## The renamed Objectives of The PK Girl

Migration 8 of [ticket 49](49-build-objectives-with-needs-and-material.md) turns `the_card_in_the_plaza` and `the_cafe` into `the_plaza`, and `the_evening_at_monikas` into `home_for_dinner`. It does so only when the shipped World has the new keys, and they come with the sync to `8c4dbd92`. After that sync, Game 1 of the old database must be current at `the_plaza`, with everything it needs done. Test the other two keys against the real shipped World too.

## Done when

The done-when of a slice in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) holds, and `shared.lock` names `8c4dbd92`.
