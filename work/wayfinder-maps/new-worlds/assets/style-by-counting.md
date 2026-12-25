# Judge a prose style by counting

Trial of 2026-12-25, for [ticket 78](../issues/78-task-judge-the-style-by-counting.md). The narrator model was DeepSeek V4.1 Flash. Cost: $0.08. Scripts and answers: `~/.local/share/chronicler-evidence/new-worlds/stylometry/`.

## The method

The script `stylo.py` calls no model, so the same text always gives the same numbers. It counts 15 readable features, such as sentence length, share of speech, one-sentence paragraphs and comparisons, and the rates of about 60 common small words. It compares a text with eight reference authors: Hemingway, Hammett, Wodehouse, Buchan, Christie, Poe, Burroughs and Austen. A distance of 0 is the same style.

## Can the method be trusted

It learned each author from one book and then named the author of 400-word pieces from another book. For Hammett, both halves came from one book.

- It was right for 314 of 480 pieces (65%). A guess is right for 12.5%.
- It is weak on Christie (16 of 60) and Wodehouse (23 of 60).
- Five neighbouring pieces of one book have a median spread of 0.57. Five pieces by five authors have 0.71.

## Results

1. **A Game keeps one style.** The spread in six Games was 0.48 to 0.55, as in one book. Each Game has only 4 to 14 pieces.
2. **It is the model's own style, not a chosen one.** All six Games, with five different presets, are nearest to Hemingway and Hammett. So are the answers with no style at all. They are not close: 0.45 to 0.56 from Hemingway, where a second Hemingway book is at 0.21. Second person and present tense add to the distance.
3. **The preset causes the short paragraphs.** Its rule for danger asks for four to seven paragraphs of one sentence. On the same 15 calls, one-sentence paragraphs were 25% with "By scene" and 5% with no style. In the owner's Game they were 38%, and 5% to 20% in the eight books.
4. **The name of an author hardly moves the text.** "Write it like Hammett" and five others changed the distance to the author by 0.05 at most, sometimes the wrong way.
5. **A concrete description moves it more, but not to order.**

| Asked for | Got | No style |
|---|---|---|
| Poe: sentences of 25 to 40 words | 27.2 | 10.1 |
| Wodehouse: sentences of 20 to 30 words | 11.1 | 10.1 |
| Wodehouse: half speech | 35% | 27% |
| Hammett: sentences of 10 to 15 words | 7.8 | 10.1 |
| Hammett: almost half speech | 28% | 27% |

6. **The same preset can give two layouts.** In the owner's Game no narration stood in `*asterisks*`. In one replay with the same preset it was up to 66% of a turn, from the first turns on. The preset does not ask for asterisks, so chance picked that layout.

The Saffy change is half proven. In one replay the Trigger waited until the player looked into the side room. The later line that leaves her tied up is not tested: in the next replay the Movement step kept the player in the main cellar, so the Trigger did not fire.

## Limits

- The numbers say which style a text has and whether it stays the same. They do not say whether it is good or fun.
- A choice of target is still a choice of taste, for the owner or for test readers.
- The features do not see marks such as `*asterisks*`, so a style check needs a rule for them too.
- One model, second person, present tense. The books are all from before 1935 and are not games.
