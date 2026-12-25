# Build: event Narrations move the player, and the last sync

Type: build
Status: resolved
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

## Answer

Yes. Done on 2026-12-25, merged into the Go branch `rust-catch-up` as `494041b`. `shared.lock` names `8c4dbd92`. The full gate passed with 253 browser tests, and every configuration of the model check passed.

- **Proof:** the running Go program sends every recorded model request byte for byte as Rust `8c4dbd92` does. The recorded pages differ only in whitespace.
- **The old rule:** the only code that kept an event from moving the player was one condition in `rules.Apply`. Retry, Retrigger, a used Draft, deletion and Autoplay follow the general rule. An event still fires no second Trigger in its Job.
- **Four answers for a Region, not three:** left out, `null`, a known id, and anything else. An unknown id takes the Region of the Room that the player leaves and logs a warning.
- **Old Games of The PK Girl:** a converted Game counts every Objective that its World lists before the current one as done. Without this, `ethan_and_rosa` came back in a Game at a renamed Objective or at `the_night_meeting`.
- **More than the ticket asked:** `tests/browser/layout.spec.ts` carries over Rust's layout checks. Three have no Go counterpart: `check_the_longest_failure_sentence_of_each_kind_reads_in_full`, `check_author_images_fill_the_column_under_the_height_limit` and `check_compact_action_bar_fits_desktop_tablet_and_phone`. The file needs no scenario tag, as in Rust.
- **`swipe_new` 16** reports no movement in its own words, so it passes under both rules. `swipe_new` 32 covers the movement.
