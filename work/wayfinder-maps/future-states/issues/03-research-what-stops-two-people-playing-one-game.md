# Research: what stops two people from playing one Game today

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

What is missing in Chronicler Engine for two people, each at their own computer, to play one Game together, and how large is each missing part?

## Context

- The owner's idea 6 in [the idea list](../assets/ideas.md). Player 1 writes, player 2 writes or skips the turn, then the model writes. The owner named what blocks it: hosting, many Games running at once, and a way to invite someone into a Game. He does not know whether logins are needed. He wants the blockers looked at first (owner, 2026-12-12).
- `PRODUCT.md` (as of 2026-12-12): a release is a local install with no accounts, and every player sees every tab.
- Check at least these parts, each with file paths and the commit you read:
  - **Hosting.** Which address the server listens on, what protects it today, and what a second person on another machine would reach. Also whether every request is safe to expose (the tuning tabs, the Settings with provider keys).
  - **Many Games at once.** The one active-Game pointer (`src/application/games/active.rs`, `GameCatalogue::active_game_id`, `CurrentGame`). [Issue 01](../../../issues/pending/01-per-tab-games.md) already plans a Game for each browser tab; say how far it goes toward this.
  - **The busy state.** How the generation gate and the Job system behave when two people act on one Game, or on two Games at once.
  - **One Game, two players.** A Game has one Persona today. Say what two players in one Game would change: two Personas, or two people who share one Persona, and how the narrator and the prompt see them.
  - **Turns.** How an Input from player 2, or a skipped turn, would fit the Input, Narration and Cycle of today.
  - **Live updates.** How the story reaches the screen today (polling or other), and whether a second screen sees a new Message.
  - **Invites and logins.** What the smallest way to let a known person in would be (for example a secret link) against accounts. Do not design it; list the options and what each needs.
- Do not design the feature. The decision is ticket 05.

## Output

`work/wayfinder-maps/future-states/assets/research-what-stops-multiplayer.md`: one section for each part above, each with what exists, what is missing, a size (small, medium, large, labelled guessed unless measured), and the open maps and issues it touches, listed as "also in". Mark each claim known, inferred or guessed.
