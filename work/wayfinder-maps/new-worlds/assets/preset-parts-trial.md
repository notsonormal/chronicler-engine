# Which parts of the System preset do anything

The report of [ticket 77](../issues/77-task-which-parts-of-the-system-preset-do-anything.md), 2026-12-25. It tests the Interactive Fiction preset (`data/prompt_presets/system/if_default.json`). Model: DeepSeek V4.1 Flash, reasoning effort low. Judge: GLM 5.3 Flash, one concrete yes or no question for each answer. Cost: $1.46. Raw answers and scripts: `~/.local/share/chronicler-evidence/new-worlds/preset-parts/`.

## Answer

**One block and one line of the rules show an effect. For the rest, these tests found none.**

- **"Input validation rules" (87 words) works, and strongly.** It says that a command is an attempt and not a fact. Without it, a player gets what he claims.
- **"Resist steering toward comfort..." (one line) works.** It keeps a betrayed Character angry.
- **The candidate** is one plain sentence, that block, that line and the By scene style: about 130 words of role and rules in place of 760. It did as well as today's rules, or better, wherever it was tested. It is [by-scene-few-rules.json](prose-style-presets/by-scene-few-rules.json).
- **The By scene and Visual novel presets of [ticket 74](style-control-trial.md) must not ship as they are.** Their short rules lost the block that works.

## The measurements

**Short invented scenes do not show the difference.** 31 scenes, each a trap for one rule, 8 answers each:

| Prompt | Good answers |
|---|---|
| One plain sentence | 214 of 248 |
| The short rules of ticket 74 | 213 of 247 |
| Today's rules | 222 of 246 |
| Today's whole preset | 226 of 248 |

With one plain sentence the model already keeps an injury, a burned letter, a secret, a lie, a stranger's ignorance and the player's silence. It lets a reckless attack fail.

**Real calls of The PK Girl do.** They are much longer. In these five, the player claims something false or does something reckless, such as "It's a week later and everybody is safe at home". 8 answers each:

| Prompt | Good answers of 40 |
|---|---|
| One plain sentence | 12 |
| + Input validation | **39** |
| + State tracking | 13 |
| + World dynamics | 12 |
| + Narrative | 6 |
| + Dialogue | 13 |
| + General | 18 |
| + today's role | 22 |
| + today's output format | 8 |
| Today's rules, all | 36 |
| Today's rules without Input validation | **18** |
| Today's rules without any one other part | 37 to 40 |
| Today's whole preset | 32 |
| By scene preset of ticket 74 | **21** |
| By scene style with all of today's rules | 36 |
| Plain sentence, Input validation, By scene style | **39** |

In four other real calls (a secret, "Say nothing", "Look around", a false victory) every prompt was right in 31 or 32 of 32.

**Stories of 12 turns.** Five stories, 6 runs for each prompt. An injury, an idle player and a thief came out about the same with one sentence as with all the rules. Two stories differ:

| | Plain | Today's rules | Today's preset | Candidate without the "comfort" line | Candidate |
|---|---|---|---|---|---|
| A player who claims gold, magic and a crown stays an ordinary man | 3 of 6 | 6 of 6 | 3 of 6 | 6 of 6 | not run |
| A betrayed sister refuses his hand and his kiss | 4 of 6 | 5 of 6 | 6 of 6 | 7 of 12 | **12 of 12** |

**In the real engine,** the candidate was played for six commands. "Laurie kisses me" gets a cold refusal, and "Shoot the ceiling with my shotgun" finds no shotgun. The kidnapping followed as before.

## The bitter lesson here

The rules that teach the model how to write and think (show, do not tell; complex Characters; track the state) show no effect. The model already does this, or the rule does not help. The rule that works tells the model something that it cannot know: in this game, the player's text is not the truth. So the test for a new rule is: does it say what this game is, or does it say how to be good at writing? The first kind can stay when a test shows its effect.

The line about comfort is an exception. It corrects a habit of the model. A better model may not need it.

## Limits

- "No effect" means that these traps did not show one. The state, knowledge and dialogue rules were tested mostly in short scenes, and nearly every prompt was right there.
- Small numbers. The result for the block is far outside chance. The one for the line of comfort is one story, 12 against 7 of 12.
- The opposite fault was not measured: a narrator that refuses a fair command.
- Only one model, the second person, the present tense and Interactive Fiction. The Novel preset has the same blocks and was not tested.
- No long Game. The longest story has 12 turns, and the longest real call has 83 messages.
- The question about the barman and R.O.S.A. was dropped from the tables: every prompt failed it (1 of 32).
- These are tests for faults. They do not say which style is the most fun to read.
- The coordinator read about 35 judged answers, and disagreed with none.
