# Research: a source dossier of The PK Girl

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

What does The PK Girl hold that a World could use? Collect its story, cast, places, events and relationship routes as facts from the game's own text, so that the shape of the World can be decided and the World written from it.

## Context

- Read [the map](../map.md) first, and the C4 section of [the long list](../assets/research-a-long-list-of-source-stories.md). The owner picked The PK Girl as the first new World (2026-12-16). Words are from `CONTEXT.md`.
- **The source.** The PK Girl by Robert Goodwin (ADRIFT 4, 2002, fourth release 2006, freely released; not an adult game). Seven chapters. The game's help text says the chapters can be finished with little puzzle-solving, and that eight female characters each have a relationship score and a special ending.
- **Where the text is.** The decoded game file is at `~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt` (211,984 lines; ADRIFT 4 data written as lines: rooms, objects, tasks, events, characters, variables). Grep it; do not read it whole. Lines starting with `#` in tasks mark chapters and situations (for example `# CHAPTER 1`, `# start Chapter 4`). The owner's web player is at `/workspace/pk-girl` (`README.md`); it decodes the game's portraits from the file, and `src/ui/PortraitPane.tsx` and `src/engine/` show how.
- **What to collect** (each fact with its line number in the decoded text):
  1. **The story by chapter:** where each chapter happens, who is there, what happens, and how it ends. Note which events the player causes and which happen on their own.
  2. **The cast:** for each named character, their description, personality, situation, relationships with the others, and two or three short lines of their own dialogue that show their voice. Mark the eight characters with a relationship score.
  3. **The relationship routes:** for each of the eight scores, what raises or lowers it (choices, tasks, events), and what the special ending is.
  4. **The places:** grouped by area (the mall, the bridge area, Monika's house and so on), each with its description in one or two lines, and the chapters it is used in.
  5. **Events that could become Triggers:** arrivals, discoveries, attacks and turning points, with what causes each.
  6. **Possible starting points for Scenarios:** moments where the situation is clear and the next choice is open, with who is present.
  7. **The puzzles:** a short list of what they are, so the World can leave them out knowingly.
  8. **The portraits:** which characters have a portrait in the file.
- **Facts, not design.** Do not decide the shape of the World, and do not write World, Scenario or Character text. Ticket 07 decides the shape with the owner.
- **Quoting.** Short quotes (a line or two) in the dossier are fine. Longer extracts, such as full room or character descriptions, go into `~/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/`, one file per topic, and the dossier links them.
- **Scope limits.** No change to code, data or other work records. No model calls. Do not commit.

## Output

`assets/pk-girl-dossier.md`: a summary of ten lines at most, then one section per item above, and open questions for the owner. Mark any claim not read from the decoded text as `inferred` or `guessed`.
