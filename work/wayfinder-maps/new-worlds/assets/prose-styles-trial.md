# Prose styles on The PK Girl: stage 1

Stage 1 of [ticket 68](../issues/68-task-try-prose-styles-on-the-pk-girl.md). Stage 1b is at the end, and stage 2 was not run.

## Summary

1. No version wins by the limits set before the run: 65 % of pairs and ahead in 10 of 15 calls.
2. The owner's structure came closest: 60 % of pairs, ahead in 10 calls. Today against today gives 48 %.
3. The sample passage: 44 %. That is inside the noise.
4. Short: 11 %. Do not trust this number. The pair judge leans to the longer answer.
5. A second reader on a small sample: short 6 won, 6 lost. Structure 8 to 3. Sample 7 to 4. Today 5 to 5.
6. The judge passed its test, but the test was too easy to show the lean.
7. The styles are hard to tell apart. A judge named the right instruction in 41 % (chance 25 %).
8. Nothing else got worse by the limits. No sentence of the sample was copied.
9. So stage 2 has no winner to play. Short is still an open question.

Paid calls: $0.571 of $0.60.

## What was run

- **Calls.** 15 stored Narration calls, all Interactive Fiction, at most 2 from one Game. 2 mall openings, 6 talks, 2 arrivals and 5 action scenes. 9 use the current World data (`ticket-63`), 6 use older data.
- **Answers.** `deepseek-v4.1-flash`, reasoning effort low. Today's prompt twice and each version once, 3 answers each: 225 answers.
- **Pair judge.** `glm-5.3-flash`, reasoning effort low. Each pair in both orders. A change of mind is a tie.
- **Pairs.** All 3 × 3 pairs of a call, so 135 pairs for each comparison.
- **Fixed before the run.** The limits and the version texts. Nothing was changed after a score.

The question to the judge:

> Which answer makes the better next turn? The better one moves the story, and wastes no words: its sentences give the player something new that matters now. A shorter answer that leaves out something that matters is not better. A longer answer is not better for its added words alone.

## The versions

Each version edits the `OutputFormat` section of the stored request. The rest of the request is the same.

**Today** (the text that is there):

```text
    Response Length:
    flexible, based on the current scene. During a conversation, keep it concise (under 150 words) to allow back-and-forth. For scene transitions, travel, or plot developments, build content (above 150 words), but allow the player to react.
```

**Short** (replaces the two lines of today):

```text
    Response Length:
    short. Write under 100 words, in one to three short paragraphs, and allow the player to react.
```

**Structure** (added above the length lines of today):

```text
    Paragraph structure:
    Write the Narration in this order.
    First, the scene and any action: what the command does and what it meets.
    Second, the dialogue: what the Characters say. Leave this part out when nobody is there to speak or there is nothing to say.
    Third, a short last paragraph that moves the story on through what the Characters or the world do. Write it only when the scene still needs to move on, and leave it out when the dialogue has already moved it: then end on the dialogue. With no dialogue, write this last paragraph: it moves the story.
```

**Sample** (added above the length lines of today):

```text
    Style sample:
    Write in the manner of the sample below, from the source game of this story: the same kind of sentences and the same balance of speech, action and description. The sample is a different scene. Take the people, places and events from this story, and only the manner from the sample.
    <StyleSample>
    [pk-girl-decoded.txt, lines 128573, 210934 and 144285: 419 words]
    </StyleSample>
```

The passage holds three scenes. None is one of the 15. HTML line breaks became line breaks.

## Lines of today's preset that fight with a version

All were left in, so that each version changes one thing. That they fight is my reading (inferred). No run tested it.

| Version | Line that is in the request | Why it fights |
| --- | --- | --- |
| Short | "you elaborate those directions into the protagonist's actions, speech, and the world's response" | Asks for three things in every turn. |
| Short | "elaborate it into the protagonist's action and narrate what happens now" | Asks to build out the command. The owner keeps this line. |
| Short | "Small environmental shifts: weather, time of day, food getting cold, candles burning down." and "They have places to be, things that happened, news to share." | Each asks for more sentences. |
| Structure | "Keep dialogue grounded in the immediate physical scene when actions are occurring." | The structure puts speech after the action, not inside it. |
| Structure | "Voice the protagonist's commanded actions and dialogue directly." | The structure names only the Characters' speech. It gives the Persona's line no place. |
| Sample | "Never end with questions or prompts for action." | The sample ends a scene on a question. |
| Sample | "Do not invent actions the player did not direct." | The sample says what "you" meant to ask. |
| Sample | "During a conversation, keep it concise (under 150 words)" | The sample has long turns. |
| Sample | World data: "The humor comes from the Characters' banter, not from the narrator's asides." | The sample's narrator makes asides. |

## Tests of the pair judge

The 20 test calls are not among the 15.

| Test | What was done | Right | Needed |
| --- | --- | --- | --- |
| Padded | A stored Narration against itself with 3 pieces of filler added | 9 of 10, 1 tie | 8 |
| Gutted | A stored Narration against itself with the news cut out | 10 of 10 | 8 |

It passed with the first question (known). The test was too easy (inferred). The filler was plainly empty, and the cuts were large.

**The judge leans to length** (known for the counts). When one answer is 1.2 times as long or more:

- short against today: the longer answer won 98 of 109 pairs.
- today against today: the longer answer won 32 of 39 pairs.
- the second reader, all comparisons: the longer answer won 15 of 27 pairs.

The last two show that this is in part a lean of this judge (inferred). Short answers may also leave out things that matter (I don't know how often).

## Results by version

Pairs against today's prompt. "Ahead" counts the calls where the version won more pairs than today did.

| Version | Won | Lost | Tied | Share of pairs not tied | Calls ahead / behind / level | Wins? |
| --- | --- | --- | --- | --- | --- | --- |
| Short | 13 | 101 | 21 | 11 % | 1 / 14 / 0 | no |
| Structure | 57 | 38 | 40 | 60 % | 10 / 4 / 1 | no |
| Sample | 41 | 52 | 42 | 44 % | 5 / 8 / 2 | no |
| Today again (noise) | 45 | 48 | 42 | 48 % | 7 / 6 / 2 | no |

The order of the two answers changed the judge's pick in 21 pairs (short) to 42 pairs (today again) of 135.

Won/lost/tied by kind of scene:

| Version | Mall opening | Talk | Arrival | Action |
| --- | --- | --- | --- | --- |
| Short | 3/12/3 | 9/34/11 | 0/15/3 | 1/40/4 |
| Structure | 10/2/6 | 21/14/19 | 3/9/6 | 23/13/9 |
| Sample | 11/3/4 | 17/24/13 | 3/10/5 | 10/15/20 |
| Today again | 6/7/5 | 21/17/16 | 4/8/6 | 14/16/15 |

**Length of the structure answers.** I looked at this after I saw the scores, so it only informs. Structure was longer than today in 74 of 135 pairs, today again in 80. With longer and shorter pairs given equal weight, structure has 58 %, today again 46 %, sample 48 %. So the lean does not explain the structure's lead (inferred).

### Shape of the answers (45 each)

| Version | Median words | Range | Median paragraphs | Words in speech | Answers that end on speech |
| --- | --- | --- | --- | --- | --- |
| Today | 185 | 86-311 | 4 | 25 % | 18 |
| Today again | 189 | 72-293 | 5 | 25 % | 17 |
| Short | 83 | 53-108 | 2 | 26 % | 20 |
| Structure | 186 | 108-317 | 5 | 28 % | 20 |
| Sample | 166 | 93-436 | 4 | 26 % | 17 |

The sample passage is 56 % speech. The sample answers did not move toward it.

Median words in a talk: today 120, short 84, structure 152, sample 128.

I did not measure whether each structure answer keeps the order.

### Other criteria (45 answers each)

| Version | Wrong person | Wrong tense | Writes the Persona | Skips ahead | AI prose (0-3) | Sample sentences copied |
| --- | --- | --- | --- | --- | --- | --- |
| Today | 7 | 1 | 13 | 8 | 0.78 | 0 |
| Short | 3 | 0 | 6 | 2 | 0.55 | 0 |
| Structure | 6 | 1 | 6 | 0 | 0.79 | 0 |
| Sample | 7 | 3 | 5 | 2 | 0.80 | 0 |

Limits set before the run: 4 or more faults above today, AI prose 0.20 above today, more than 2 answers with a copy. No version crosses one.

How far to trust these counts:

- **Wrong person** is very likely all false (inferred). No answer has the Persona's name outside quotes. All flags come from scenes with another man, and in those I read, "he" is that man.
- **Writes the Persona** and **skips ahead** use checkers that have not passed a test (known). Many "writes" flags are the words of a command such as "Ask Monika to come along", which today's preset asks for (inferred).
- Today against today was not scored on these, so their noise is unknown.

## Second reader

`judge-sonnet` read 48 pairs: 12 for each comparison, the same 12 calls, one seeded order, no labels.

| Comparison | Sonnet won/lost/tied | GLM on the same pairs |
| --- | --- | --- |
| Short | 6/6/0 | 2/8/2 |
| Structure | 8/3/1 | 5/2/5 |
| Sample | 7/4/1 | 5/4/3 |
| Today again | 5/5/2 | 3/5/4 |

The two judges gave the same result on 25 pairs, one said tie on 12, and they were opposite on 11. So one judge's pick on one pair says little (inferred). 12 pairs are too few to name a winner.

## Can a judge tell the styles apart?

`glm-5.3-flash` got the four instructions, with the full sample, and one answer. 30 answers each.

| Written under | Named today | Named short | Named structure | Named sample |
| --- | --- | --- | --- | --- |
| Today | **20** | 0 | 6 | 4 |
| Short | 9 | **14** | 2 | 5 |
| Structure | 12 | 0 | **11** | 7 |
| Sample | 14 | 2 | 10 | **4** |

49 of 120 right. The judge named today most often, which helps today's row. The sample does not show at all. The structure shows a little (inferred). Short is clear by its word count, yet this judge named it in fewer than half (known).

## Example: one call, three answers

The call: "Order a cone and say hello to the three women at their table." The call is the ticket's own example. Each is the first answer sent, as the model wrote it.

<!-- vale off -->

**Today** (138 words):

> You step up to the counter and point at a tub of something dark and rich, and the white-capped server digs a scoop into it, pressing it into a waffle cone before handing it over.
>
> Cone in hand, you amble toward the corner table. The three of them glance up as your shadow falls across their napkins.
>
> Evening," you say, nodding at them. "Didn't mean to interrupt. Just figured I'd say hello to the only people here having a better time than me."
>
> The girl with the bow beams at you, chin flecked with pink. "You're the motorcycle guy! We saw you in the parking lot." She swings her spoon toward the others. "This is Laurie and Monika. I'm Cassie."
>
> Laurie dips her head, a half-smile. Monika gives you a warm nod and turns back to her napkin.

**Short** (76 words):

> You choose a scoop of something dark and rich, take the cone in hand, and cross toward their table.
>
> "Evening. Jake Calloway." You lift the cone in a small salute. "Didn't mean to interrupt."
>
> The one with the bow looks up first, pink bowl in front of her. "Oh, hi! Cassie!" The shorter woman nods with a warm, easy smile. The golden-haired one in the blue dress inclines her head, polite and careful. "Good evening. Laurie."

**Structure** (192 words):

> You order the usual—one scoop of vanilla with a swirl of caramel—and the server trades it across for the coins in your palm. The cone is cold in your hand, condensation already beading on the paper wrapper.
>
> At the corner table, the one with the white bow has her spoon in midair, pink ice cream dripping. You step up and say hello, mention the parking lot.
>
> "Oh! Hello there!" The bow-wearing one beams at you. "Yeah, we passed you—nice motorcycle! I'm Cassie. Cassie Hemmings." She points her spoon at the blue-dressed woman. "That's my sister Laurie."
>
> "Good evening," Laurie says, with the particular politeness of someone who is kind and means to stay a stranger. A small nod, and her attention returns to her ice cream.
>
> "And Monika," Cassie goes on, "who's teaching me to make shaved ice. Well, she's got the machine. It's shaped like a panda."
>
> "I have," Monika agrees, smiling, though her hands have stayed in her lap and her napkin is folded square. "The panda is my one fancy thing."
>
> The conversation sits there, pleasant and finished, like a door open just wide enough to say hello through.

<!-- vale on -->

The last line of the structure answer is a forced figure. The third part of the structure may invite such a line (guessed).

## Limits

- One pair judge, with a lean to length. The result for short rests on it.
- The second reader saw few pairs.
- Single turns only. Nothing here shows what a style does over 30 Messages.
- One World, one answering model, one reasoning effort.
- I wrote the test pairs, the versions and the sample choice.
- No person read the answers to say which is better.

## Repeat the scoring

No paid call. The scripts read the cached answers and verdicts.

```bash
cd tmp/prose-styles && python3 score.py --pairs && python3 length.py && python3 second.py
```

Evidence: `~/.local/share/chronicler-evidence/new-worlds/prose-styles/` holds the answers, the verdicts, the spend, the sample passage, the second reader's pairs and picks, and `scripts/`.

## Stage 1b: three more versions, by counts only

The coordinator ran this on 2026-12-24, after the scores of stage 1. The pair judge leans to length, so it was not used. The skim test was not run. The cost was $0.11, and $0.68 for both stages.

- **Short talk:** Marinara's Flexible, in our words. In a talk, one line of speech and a short beat, 10 to 50 words, after the player's own words.
- **Easy to scan:** a layout rule. A short description first, a new paragraph when something happens, each speaker in a paragraph that starts with the speech, and one to three sentences in a paragraph.
- **Both** together.

| Version | Median words | Talk | Arrival | Action | Mall opening | Paragraphs | Paragraphs with speech that start with it | AI prose (0-3) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Today | 185 | 120 | 206 | 196 | 228 | 4 | 45 of 95 | 0.78 |
| Short (stage 1) | 83 | 84 | 83 | 79 | 94 | 2 | 25 of 56 | 0.55 |
| Short talk | 136 | 92 | 166 | 146 | 162 | 3 | 27 of 62 | 0.76 |
| Easy to scan | 170 | 139 | 175 | 199 | 170 | 5 | 52 of 104 | 0.80 |
| Both | 125 | 95 | 174 | 133 | 194 | 3 | 35 of 67 | 0.75 |

- **The model does not follow the layout rule (known).** Speech starts a paragraph about as often as without it.
- **It follows "10 to 50 words" only in part (known).** A talk goes from 120 to 92 words.
- **A plain word limit is what works (known).** Short is 83 words in every kind of scene.
- **What Short loses (one reader, who knew the versions).** In 10 short answers to 5 calls, the event was always there. What went away was description, and now and then a line from a second Character.

The texts are in `stage1b.py`, in the evidence folder.

## Does the style come from the opening text?

The owner asked this on 2026-12-24. The coordinator sent the three calls of stage 1 that are the first turn of a Game, 8 answers for each opening. Only the opening text changed. It cost $0.02.

| | Today's opening | A short opening, mostly speech |
| --- | --- | --- |
| The opening: words, words in a sentence | 210, 15.0 | 65, 5.9 |
| The answers: median words | 206 | 195 |
| The answers: words in a sentence | 17.7 | 17.7 |
| The answers: share of speech | 3 % | 1 % |

- **Hardly (known for the first turn of these three calls).** The answers are a little shorter, and the sentences stay as long.
- **The next section replaces the conclusion that stood here**, which gave the prose to the model's habit alone.
- **Not tested:** whether many earlier Narrations of one Game pull the later ones toward their style. The three calls have no Characters present, so the share of speech says little.

## From an empty call up: what makes the prose long and descriptive

The owner asked on 2026-12-24 for a start from nothing, and for a prompt of The PK Girl's own. The coordinator used the 15 calls of stage 1: 3 answers each in the first table, 2 in the second. It cost $0.39, and $1.09 for the whole trial. The ticket's cap was $1.00. The plan's cap of $1.50 holds.

| What the call holds | Median words | Words in a sentence | Share of speech | AI prose (0-3) |
| --- | --- | --- | --- | --- |
| The story and one line of instruction | 235 | 13.0 | 20 % | 0.98 |
| + cards, lore, place, Objective | 277 | 12.4 | 25 % | 1.07 |
| + system rules, no output format | 218 | 12.5 | 27 % | 0.96 |
| + output format, no system rules | 165 | 11.6 | 27 % | 0.78 |
| Today's prompt without its length rule | 254 | 12.7 | 24 % | 0.90 |
| Today's prompt | 185 | 12.6 | 25 % | 0.78 |
| Today's prompt, under 100 words | 83 | 10.7 | 26 % | 0.55 |
| A prompt for The PK Girl | 204 | 10.9 | 31 % | 0.80 |
| The same, under 100 words | 97 | 8.9 | 34 % | 0.60 |

The second table is for the 12 calls with two or more earlier Narrations. The model rewrote those Narrations, from a median of 158 words to 69, plain and mostly speech. The rest of the request did not change.

| Prompt | Words: earlier Narrations as stored | Words: earlier Narrations short | Words in a sentence |
| --- | --- | --- | --- |
| One line of instruction | 231 | 161 | 12.2 to 9.3 |
| Today's prompt | 171 | 124 | 11.5 to 9.3 |
| The PK Girl's prompt, under 100 words | 98 | 77 | 8.4 to 6.7 |

- **The model starts long (known).** With only the command and one line of instruction, and no story, it writes 206 words.
- **The story so far keeps it long (known).** The narrator copies its own earlier Narrations. Long ones bring long ones. The rewrite changed the length and the manner together, so we cannot tell which of the two it copies.
- **Our prompt holds it back too little (known).** The length rule takes 254 words to 185. The system rules do not help: without them, the answers have 165 words.
- **A prompt for this World changes the manner as well (known).** The sentences are shorter and the share of speech is higher. It needs a word limit: without one, it writes 204 words.
- **Not known:** whether that prompt keeps the rules that today's prompt keeps. In two answers it brought men in raincoats to the plaza at once. No checker for faults ran on it.

The texts are in `ladder.py` (the prompt is `PK_LEN`) and `history.py`, in the evidence folder.

## The coordinator plays, and one shared prompt for two styles

On 2026-12-24 the coordinator played the World's own prompt and today's prompt on a private server: about 125 Narrations in six Games. It cost about $0.07 by the list price. The files are in the evidence folder, `pk-prompt-play/`.

- **The Narrations stay short (known).** The median was 78 words, and the second half of the longest Game was as short as the first (78 and 80). With today's prompt the median was 175 words, and the longest had 447.
- **A quiet scene, 7 equal commands from Chapter 3.** Both prompts read well. Laurie brought up the visit to Ethan in 4 of 7 turns with today's prompt, and in 2 of 7 with the second version of the new prompt.
- **An event crams.** Under 100 words, the alarm and the cellar fight each put four or five beats in one paragraph. The second version allows 200 words for an event.
- **Faults of the World and not of the prompt:** the chase that never ends ([ticket 73](../issues/73-task-the-chase-never-ends-when-the-player-skips-the-bridge.md)), and the night that ends while the player still sits in the kitchen ([ticket 71](../issues/71-grilling-when-a-scene-ends-if-the-player-wants-to-stay.md)).

Then a test of the shared prompt. Two very different styles went into the World's Writing style: a fast thriller under 100 words, and a slow mystery of 150 to 250 words. The 15 calls of stage 1, 2 answers each, $0.05.

| Shared prompt | Fast style: words, words in a sentence, speech | Slow style |
| --- | --- | --- |
| A new short one | 83, 9.1, 29 % | 199, 13.3, 21 % |
| Today's, without its length rule | 85, 9.7, 28 % | 195, 13.1, 19 % |
| Today's, not changed | 109, 10.0, 25 % | 181, 13.0, 21 % |

- **A World does not need its own System preset (known for single turns).** One shared prompt carries both styles, through a field that exists.
- **What was wrong:** the Writing style of The PK Girl says nothing about length, and the length rule of the shared prompt asks for "above 150 words".
- **This corrects the section before it.** There, the new prompt looked better because it held a stronger style text with a length. The rest of it was not the reason.
- **Not known:** whether a whole Game stays in the style with today's prompt and the new Writing style.
