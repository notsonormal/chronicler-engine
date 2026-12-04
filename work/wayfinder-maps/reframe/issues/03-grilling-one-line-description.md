# Grilling: what the engine is, in one line

Type: grilling
Status: open

## Question

Which one sentence says what Chronicler Engine is, and which positions does it carry?

The files give five descriptions today ([the reframe report](../assets/reframe-report.md), section 6.1; all known):

- `VISION.md`: a character chat application, in the family of SillyTavern and Marinara Engine.
- `PRODUCT.md` and `CONTEXT.md`: an interactive fiction engine.
- `README.md`: an interactive fiction / text-adventure engine whose pipeline "resolves player actions".
- `AGENTS.md`: an interactive fiction / text adventure engine with "data-driven game state from JSON configs".
- `docs/diataxis/reference/narrative/narration_system.md` and the Quantifier preset: a Game Master, and a "text adventure game".

The words point an agent at different designs. "Text adventure" suggests that the engine decides what happens and the model tells it. "Character chat" suggests that the model writes and the engine records. The code does the second (the report, section 1).

Decide:

1. The one sentence, and the files that carry it.
2. Two positions that the sentence implies and no file states. Who decides the result of an Action today: the Narrator, inside its one call. Does any part of the engine move the plot: none does. Does a doc state each position as a choice, and where?

The ticket describes the engine as it is. A change to who decides, or a part that moves the plot, is out of scope (map: Out of scope).

## Done when

The owner has chosen the sentence and has ruled on the two positions. The ticket lists each file and line that must change. The edits are a hand-off issue, unless [Grilling: which concepts go through the first pass](01-grilling-first-pass-concepts.md) picks this concept for the first pass.
