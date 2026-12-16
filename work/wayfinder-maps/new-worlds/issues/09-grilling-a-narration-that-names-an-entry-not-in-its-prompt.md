# Grilling: a Narration that names an entry not in its prompt

Type: grilling
Status: open
Blocked by: 08

## Question

A Narration can name a lore entry or a keyed Character whose text was not in the prompt that wrote it. Without that text, the model makes up what the name means. What does the engine do then: nothing, a Rewrite, a Retry, or first a check by a decision model such as Jev?

## Context

- Read [the map](../map.md) first: its Note "The lorebook". Words are from `CONTEXT.md`. Use `/grilling`.
- **Origin (owner, 2026-12-16, [ticket 08](08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md), round 3).** He wants this in its own ticket so that it is not lost. He thinks a fix is almost certainly needed, and wonders whether it is a use of Jev.
- **When it happens (inferred, from ticket 08's design).** The engine loads what the Input names, and what a fired Trigger lists, before the narrator writes. The narrator can still name something it was not given: a name it read inside a loaded entry (Octal, inside the text of R.O.S.A.), a name from the model's own knowledge, or an arrival in a place that nobody named.
- **It waits for numbers.** The first lorebook build only logs each case, and the view of each call shows it (ticket 08). Play of The PK Girl then gives the counts. The build and the play are not tickets yet: see the map's Not yet specified.
- **The owner's concerns about a Rewrite (2026-12-16, ticket 08, round 2).** It needs its own prompt and its own detection. A key word can match where the entry makes no sense. The Rewrite may change a little, everything or nothing.
- **Known facts.**
  - The engine asks for no streaming (`stream: false` in `src/adapters/driven/llm/transport/utils/request.rs` at `10908a9a`). So a fix can run before the player reads the Narration.
  - A Rewrite today asks the narrator for a new text of the last Message that keeps what happens in it. Its text is a Draft, which becomes a Swipe only when the player uses it (`CONTEXT.md`). An automatic fix needs another path.
  - In a turn, the narrator writes, then the Quantifier decides the Room and who is present, then the engine checks the Triggers. A check for an arrival in a new place must wait for the Quantifier.
  - Jev is a decision model. [Jev in the Quantifier](../../jev-quantifier/map.md) holds its Connection and has been on hold since 2026-12-15. About 4 % of its answers change when the same question is asked again ([the game-rules map](../../game-rules/map.md)).
  - An agent that corrects a written Narration is idea 8 of [the future-states ideas](../../future-states/assets/ideas.md) (from issue 77, closed 2026-12-15).
- **Options from ticket 08 (round 2, proposal 20).**
  - **A.** Nothing: the entry loads for the next call.
  - **B.** After the Quantifier, load what is missing and Rewrite once. Anything the Rewrite brings in waits for the next call.
  - **C.** A Retry from scratch with the entries loaded.
  - **D.** A one-line summary for each name that appears in loaded text but has not loaded.
  - **E.** A decision model first judges whether the Narration relies on the missing entry, and only then B or C runs.

## Output

The chosen fix, written under `## Answer`, with the counts from play that support it, detailed enough to write a build ticket.
