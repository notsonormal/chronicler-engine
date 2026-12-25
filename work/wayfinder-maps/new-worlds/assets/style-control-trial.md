# Style control from a clean page

The report of [ticket 74](../issues/74-task-control-the-style-and-structure-from-a-clean-page.md) and [ticket 75](../issues/75-task-the-same-gestures-and-questions-come-back.md), 2026-12-24. Model: DeepSeek V4.1 Flash, reasoning effort low. Cost: $0.71 of a $1.00 cap, without the played Games. Raw answers and scripts: `~/.local/share/chronicler-evidence/new-worlds/style-control/`.

## Answer

**Corrected 2026-12-25 by [ticket 77](../issues/77-task-which-parts-of-the-system-preset-do-anything.md):** the short rules of these two presets lost the one block of today's rules that works, so the player can claim almost anything. Do not ship them as they are. Today's rules can also stay beside a style: they do not break it. Today's output format does.

**A cheap model can hold a chosen style and structure.** Earlier trials failed because they added the style to a prompt that already asked for something else. Three things give control:

1. **Take the other style rules out.** A short set of rules says how a turn works. One style says how it reads.
2. **Put the style last,** after the story, and not in the World's Writing style box.
3. **Write the style as a form.** Name each part or each kind of line, with a number for its length. Do not describe a mood.

Two styles were played in the real engine: **Visual novel** and **By scene**. Both held to the end of a Game of 23 commands. They need no engine change: they are System presets, in [assets/prose-style-presets](prose-style-presets/).

## What was measured

Five styles that differ in structure: the owner's three parts (scene, talk, what follows), a visual novel script, one terse paragraph, slow long prose, and a shape that follows the kind of moment. Code checks each structure. An answer passes only when it breaks no rule, so one wrong paragraph fails it. The numbers are for comparing ways. They do not say how good an answer reads.

**On a clean page** (a small scene in notes, no preset, no earlier Narrations), 60 answers for each way:

| How the style is asked | Pass |
|---|---|
| A description of the structure | 41 of 60 |
| An example only | 17 of 60 |
| Both | 44 of 60 |

The guides of the roleplay community say that an example works best. For structure, this trial says the opposite.

**With the real Game added back,** 15 stored calls and 5 styles, 75 answers for each row:

| What the call holds | Pass |
|---|---|
| The command only | 49 |
| The facts of The PK Girl, no story | 35 |
| The facts and the story, style last | 26 |
| The same, with an example | 34 |
| The same, style as a form | 36 |
| The same, style at the top of the prompt | 20 |
| Today's rules, style last in place of today's output format | 24 |
| Today's whole prompt, style in the World's Writing style box | 16 |

So no single part breaks the control. Each part weakens it. The place of the style and today's output format cost the most of what we can change.

**Over ten turns** of one story, the form does not fade: 16 of 25 turns pass in the first half and 16 of 25 in the second. The plain description falls from 12 to 9.

**Naming the kind of moment first helps.** For the By scene style, 35 to 37 of 45 answers pass when the model writes a label such as `MOMENT: talk` first, and 28 of 45 when it must decide silently. The player would see that label, so the played version decides silently. An engine that removes the label could use the better one.

**GLM 5.3 Flash is worse at this:** 15 of 75 with the same form. It mostly writes too much. Only low effort was tried.

## In the real engine

Four Games with the changed World of tickets 73 and 76, about 75 commands. The second pair has 23 commands each:

| | By scene | Visual novel |
|---|---|---|
| Median words, first half and second half | 100 and 78 | 129 and 120 |
| Longest Narration (the big events) | 198 | 266 |
| Share of speech, first half and second half | 26 % and 59 % | 59 % and 68 % |

These are impressions from reading them, not measurements. The people carry the story in both. They tease, interrupt and disagree. A long evening at Monika's house stays worth reading.

## The two faults that come back (ticket 75)

- **The player says too much in the visual novel style.** One line repairs it: he "speaks once at most, the words that the command gives him". Turns with two or more lines of his fell from 44 % to 10 %, and to 12 % in a second run.
- **Someone takes hold of the player's sleeve or arm. No repair worked.** A first line in the prompt looked good (4 of 78 answers against 15 of 78). With more answers and one more line beside it, the effect was gone: 27 of 195 against 32 of 195. A line in Laurie's card did nothing (36 of 195). An earlier gesture does not cause the next one: 13 % when one was near, 15 % when none was. It sits in a few moments, when Laurie is afraid or begs, and on the motorcycle, where it is right.
- **Repeated questions** did not come back in these Games. Laurie asks for silence about her power more than once, but the player never answered her.

## Limits

- One model, one World, one person's reading. No reader compared the two styles blind.
- The slow and terse styles were not played in the engine.
- The longest Game is 23 commands. A cut of the story history was not reached.
- Options and Impersonate still use their own presets.
