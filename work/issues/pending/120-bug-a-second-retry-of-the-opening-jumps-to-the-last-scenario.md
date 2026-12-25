# A second Retry of the opening jumps to the last Scenario

Source: the long comparison Game of [the Rust catch-up](../../wayfinder-maps/go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) (2026-12-25), step 65. Rust and Go both do it.

## The defect

- **Known:** a World with several Scenarios gives the opening one Swipe for each. In a new Game of The PK Girl on its first Scenario, press Retry on the opening twice. The first Retry starts from the first Scenario. The second starts from the last one: the Room, the Characters present, the fired Triggers and the Objectives are those of Chapter 6.
- **Known:** the cause is the search for the Scenario. Retry Swipes stand after all Scenario Swipes. The program walks back from the active Swipe to the nearest Swipe that the World wrote, and from a Retry Swipe that is always the last Scenario (Rust `src/domain/model/tail.rs`, `opening_swipe_index`; Go `internal/domain/story/edits.go`, `openingStart`).
- `docs/specs/swipe_new.md` Scenario 9 says that a Retry starts from the Scenario that the player switched to. It does not name a second Retry.

Evidence: `~/.local/share/chronicler-evidence/go-port/compare-game/`.

## Proposed fix

Each Swipe of the opening stores which Scenario it comes from: a Scenario Swipe its own, a Retry Swipe that of the Swipe it was made from. The search goes. An older database cannot know the Scenario of a stored Retry Swipe; those keep the present rule.

## Done when

- A second and a third Retry of the opening start from the same Scenario as the first, with a scenario in `docs/specs/swipe_new.md`.
