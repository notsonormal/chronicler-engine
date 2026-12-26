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

## Second trial: what sets the style (2026-12-26)

The owner does not want to copy an author. He asked whether the opening text sets the style, and whether the Writing style section is in the right place or used for the wrong thing. Cost: about $0.16.

**The opening text has some effect.** We played the same eight commands from four openings with the same facts, four times each. No other style text was in the prompt.

| Opening | Sentence length, turns 5-8 | Words in a paragraph, turns 5-8 |
|---|---|---|
| Clipped (4 words in a sentence) | 11.1 | 27.6 |
| Today's (15 words) | 11.9 | 32.8 |
| Long (70 words) | 15.4 | 61.6 |

So an extreme opening pulls the text. Today's opening is not the cause of the short sentences, because it is longer than they are.

**The place has little effect.** We put one description of a voice in five places, on 15 real calls, three answers each. The description bans dashes, which is easy to count.

| Place of the description | Answers with a dash |
|---|---|
| None | 67% |
| System prompt | 30% |
| Before a short Output Format | 20% |
| After a short Output Format | 9% |
| Before today's Output Format (the present place) | 18% |
| After today's Output Format | 18% |

The five places differ by a few answers of 45, so their order is not proven. The other counts were about equal in all places.

**The content has a large effect.** The World's Writing style says little about how the text sounds. Two Worlds have the same sentence. The one of The PK Girl bans the narrator's asides, and the original game's narrator makes them all the time. Other style rules stand in the Output Format.

**The distance to a reference text is not a measure of a voice.** With the description, dashes went from 12 to 0 in 1,000 words, and the narrator made dry remarks. The distance to the original game stayed at about 0.6. Use counts as limits (no dashes, sentence length, paragraph size), and let a person judge the voice.

**An instruction must stay in the prompt.** When the description was removed after four turns, dashes began to come back.

The version to play is [few-rules-world-style.json](prose-style-presets/few-rules-world-style.json), with this Writing style and an opening in the same voice:

```text
The narrator is a friendly storyteller who is slightly too formal for the occasion, and quietly amused by it.
- Whole sentences of about 8 to 20 words, joined into paragraphs of two to five sentences. No fragments and no dashes.
- Now and then the narrator makes one small, dry remark about something ordinary.
- People talk in relaxed remarks of two or three sentences, each in a voice of their own. Speech is about half of the turn.
- Trouble is told in the same calm voice, with one clear event after the other.
```

One Game of 13 commands had no dashes, 11.6 words in a sentence, 39.8 in a paragraph and 5% paragraphs of one sentence. Speech was 21%, not the half that we asked for.

## Third trial: a plain narrator as the default (2026-12-26)

The owner prefers a plain narrator: humor from the narrator depends on what a cheap model finds funny, and the plot, the Characters and the player's choices must carry the story. He asks if the Writing style can be an optional field that a World writes for itself. We used the same 15 calls, with three answers each. Cost: $0.06.

| Style text | Sentence length | Sentences of 25 words or more | Answers where the narrator compares |
|---|---|---|---|
| None | 11.7 | 9% | 9% |
| Plain narrator | 11.2 | 6% | 7% |
| Plain narrator and today's line of The PK Girl | 10.6 | 5% | 7% |
| A gothic World style alone | 18.3 | 29% | 40% |
| Plain narrator, then the gothic World style | 18.5 | 26% | 36% |

- **The model is already plain.** The text for a plain narrator changes little that we can count. Today's line of The PK Girl adds nothing that we can count.
- **A World's style can stand after the default.** It works about as well as alone, also when the two disagree. So the engine does not have to replace the default.
- **"Let them talk" did not add speech.** It was 27% in both cases.
- **The Writing style also goes to calls that write no prose.** The Objective check gets it, and that call only answers if an outcome happened.

The version to play is [plain-narrator.json](prose-style-presets/plain-narrator.json), with an empty Writing style in the World.

## Fourth trial: the length belongs to Response Length (2026-12-26)

The presets that we played wrote a length into the Output Format, so the Response Length setting had no effect. The presets now use `{{response_length}}`. The trial used the changed Interactive Fiction preset on the 15 calls, with three answers each. Cost: $0.05. Six calls are conversations and nine are other scenes.

| Text in the place of `{{response_length}}` | Conversation, median words | Other scenes, median words | Answers over 150 words |
|---|---|---|---|
| Flexible, as shipped | 122 | 198 | 31 of 45 |
| Flexible of Marinara Engine today | 110 | 193 | 23 of 45 |
| "under 150 words", the range of Short | 114 | 120 | 1 of 45 |
| "under 100 words" | 82 | 87 | 0 of 45 |
| A new Flexible with word ranges | 106 | 121 | 2 of 45 |

- **The length text works.** The long turns come from the shipped Flexible, which asks for "above 150 words" and gives no upper limit.
- **Marinara's Flexible does not reach its own range.** It asks for 10 to 50 words in a conversation.
- **The new Flexible** reads: "flexible, based on the current scene. In a conversation, write 40 to 90 words, then stop so that the player can answer. For anything else, write 80 to 130 words. Only when the player reaches a new place or a big event happens, write up to 200 words."
- The built-in presets still use the shipped Flexible. The texts of the setting are in the code, and the owner has not yet chosen a new Flexible. A length set in the built-in preset file is no substitute: the seed refresh does not write it to an existing database.

The removal of the style rules from the Output Format changed nothing that we can count. "Not X, but Y" was in 2 of 45 answers before and in 1 of 45 after.

## Limits

- The numbers say which style a text has and whether it stays the same. They do not say whether it is good or fun.
- A choice of target is still a choice of taste, for the owner or for test readers.
- The features do not see marks such as `*asterisks*`, so a style check needs a rule for them too.
- One model, second person, present tense. The books are all from before 1935 and are not games.
