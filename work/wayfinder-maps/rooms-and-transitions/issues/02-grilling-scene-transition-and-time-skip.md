# Decide how Scene Transition / Time Skip works on the next prompt

Type: grilling
Status: open

## Question

Design the separate Scene Transition / Time Skip control in [the map](../map.md) that applies to the next generation rather than rewriting the current Message.

## Context

- The owner wants a dedicated way to jump forward in time or move cleanly into a new scene on the next prompt, distinct from Rewrite (which revises the last Message) and distinct from ordinary Actions (which the System preset instructs not to "yes, and" into a location change or time skip).
- Once [ticket 01](01-build-manual-room-selection-and-creation.md) lands, players can already select or create a Room manually on the last Message. This ticket should decide how Scene Transition / Time Skip combines with Rooms, `/guide`, `<GameState>`, `Characters present`, and the Quantifier.

## Done when

- Every product and prompt choice is decided with the owner and recorded under `## Answer` and in `map.md` under `## Decisions so far`.
- [Ticket 03](03-build-scene-transition-and-time-skip.md) has enough detail to specify and implement cleanly.
