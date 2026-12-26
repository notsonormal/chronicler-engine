# Build: the Story frame and the Writing style of a World

Type: build
Status: resolved
Blocked by: 45, 46, 47

## Question

Does a World in Go have a Story frame and a Writing style that the model gets, as in Rust `84049670`?

## Context

- **Rows of the [report](../assets/rust-catch-up.md):** B1, the part of B5 that this Rust commit holds, and rule R14. Scenarios: `worlds` 5 (changed) and 26 (new). Read the shared rules in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) first.
- **Sync:** `84049670`. **Size:** 200 to 300 lines of production Go (inferred).
- **What the player sees.** The World form has two new texts. The System, Impersonate and Options prompts and the memory writer get them.
- **Two sentences moved [K].** The shipped System presets no longer say "Proactively introduce new challenges, dangers, conflicts, twists, or events that fit the narrative's causality." and "Write plain prose that prefers the specific and understated over the dramatic and general, with subverted turns of phrase and a pinch of dry humor." The shipped Worlds hold such texts now.

## Plan

1. Sync, record the prompts, and rewrite the tests of the changed scenarios.
2. Add the fields to `world.World`, `datafiles.loadWorld`, both stores, the World form and the export.
3. Give the two blocks to the System, Impersonate and Options prompts and to the memory writer. The Quantifier gets neither. Render them in `preset.Vars.Render`. An empty text leaves no trace: the placeholder line and the blank line after it go (R14).
4. **Convert stored Worlds (migration 7).** A stored World gets the two sentences above as its Story frame and Writing style, so its Games are told what they were told before. A custom preset needs nothing: it still holds the sentences in its own text.

## Main risk

The removal of an empty placeholder must match Rust byte for byte.

## Done when

The done-when of a slice in [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) holds, and the old database of [ticket 47](47-build-open-a-database-of-an-older-version.md) shows the two texts on its edited World and on the World that the player made.

## Answer

Yes. Done on 2026-12-24, merged into the Go branch `rust-catch-up` as `af118f2`. The full gate passed with 219 browser tests.

- **Proof:** the running Go program sends all 35 recorded requests byte for byte as Rust `84049670` does. One recording is new: the memory writer on Death Flag, a World with both texts.
- **Old databases:** migration 7 gives the two sentences to each stored World. The old database shows them on its edited World and on the World that the player made.
- **Until ticket [53](53-build-event-narrations-move-the-player-and-the-last-sync.md):** the shipped The PK Girl has no texts at this commit, in Rust too, so its Games get neither sentence. Its own texts come with a later sync.
- **More prompts than before:** the Impersonate, Options and memory writer calls get the two texts of a stored World. Only the System prompt held them before.
