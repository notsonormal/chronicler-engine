# Research: prose styles and turn structures that interactive stories use

Type: research (AFK)
Status: claimed
Blocked by: —

## Question

Which named prose styles and which structures for one turn of text do writers of interactive stories use, and which of them fit one Narration in Chronicler? A turn is the text between two choices of the player.

## Context

- **Origin (owner, 2026-12-24).** A player said that The PK Girl drags. The faster kidnapping ([ticket 63](63-build-the-pk-girl-kidnapping-comes-sooner.md)) solves a part of it. The owner thinks that the writing itself is also a cause, with any model, and that there are styles and structures that he does not know. He named other popular interactive fiction, Japanese visual novels (which need fewer visual descriptions, because they show pictures), and normal prose fiction.
- **His own idea for a structure.** First paragraph: the scene and any action. Middle: dialogue. Last paragraph: follow-up action, or some direction for the next scene. Without dialogue, the last paragraph does more to move the story on. When the dialogue is enough, the last paragraph can go.
- **What the Narrations look like now (known, measured 2026-12-24).** All are from `deepseek-v4.1-flash`. "His structure" is narration, then speech, then narration.

  | Stored Games | Narrations | Median words | Median paragraphs | Spoken share of the words | No speech | His structure | Ends on a paragraph with speech |
  |---|---|---|---|---|---|---|---|
  | Round 2 (`design-round-2`) | 208 | 148 | 4 | 44 % | 4 % | 14 % | 66 % |
  | Day 2 (`day-2-scenes`) | 123 | 160 | 4 | 36 % | 3 % | 11 % | 78 % |
  | The new opening (`ticket-63`) | 60 | 194 | 5 | 6 % | 35 % | 12 % | 42 % |

- **What the source game does (known, `~/.local/share/chronicler-evidence/new-worlds/pk-girl-extracts/conversations.md`).** A reply of a Character is often one to three sentences, mostly speech, with one short gesture. The player answers from a menu of up to three lines.
- **The product.** The player types a short command or picks an Option, and one Narration answers. The dashboard can show a Room image and portraits. Read `VISION.md` and the entries Narration, Narrator Mode, Options and Writing style of `CONTEXT.md`.

## What to find

1. **Turn structures.** For each: its name, its parts in order, when writers use it, its usual length, and what makes it move the story. Look at least at: the parser tradition (Inform, Emily Short), choice games (the style guides of Choice of Games and inkle), storylets (Failbetter), Disco Elysium's short dialogue lines, visual novels (ADV against NVL text boxes, and how scripts pace lines), game books, the "scene and sequel" and "motivation and reaction" units of Dwight Swain, and how game masters describe a scene and hand it back to the players.
2. **Prose styles.** Name 6 to 10 that differ clearly from each other. For each: what a reader notices, 3 to 5 plain traits that a writer can follow (sentence length, share of dialogue, how much description, distance to the protagonist, humour), a known work, and a story that it fits badly.
3. **What makes text drag.** What editors and designers name as causes, and what they do about each one. Separate a cause in one turn (such as too much description) from a cause across turns (such as every turn having the same shape).
4. **How they end a turn.** What the last lines do so that the player wants to act, without a question to the player or a list of choices.
5. **Pictures.** What visual novels leave out of the text because the screen shows it, and what the text must then still do.

## Rules

- Use first-hand sources: style guides, articles and talks of the people who made the games, published scripts, and books on the craft. Give the URL and the date that you read it. Mark each claim known, inferred or guessed.
- Quote a source in at most two sentences.
- Do not rank the styles, and do not write a prompt. The owner picks by taste.
- How to make a model follow a style is [ticket 66](66-research-how-to-make-a-model-keep-a-prose-style.md).
- No change to code or data, and no paid model calls.

## Output

`assets/research-prose-styles-and-turn-structures.md`: a summary of at most 15 lines in plain words, a table of the turn structures, a table of the styles, the causes of dragging with their cures, and the open questions for the owner. Then the detail with its sources.

## Answer
