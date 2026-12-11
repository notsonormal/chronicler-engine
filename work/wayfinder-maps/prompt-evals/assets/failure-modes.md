# Failure modes of the story text

Ticket 01. The question: which failures do the Narrations and the Impersonate Inputs show, how often, and how can each one be checked?

Reader: `judge-opus` (one reader, open notes on all 409 outputs). The second reader (`judge-haiku`, 40 outputs) worked on its own, and neither reader saw the other's notes. The coordinator's comparison of the two is the section [Second reader](#second-reader) at the end.

## Short answer

- **Narration.** Fewer than 1 in 13 Narrations is clean. Five prose habits make the text "feel AI": stock phrases (101 of 283), aphorisms (65), contrast frames such as "not X, but Y" (60), forced figures of speech (37), and "the way X does Y" (26 by my notes, 30 by a script). Three faults are about content: the Narration copies the Input (172 of 283 copy 3 or more words, by a script), it has a logic or continuity error (21), or it skips ahead and moves Julian without an Input (11).
- **Second person fails at the source.** In the two second-person Games, only 3 of 41 Narrations call the Persona "you". 23 call him "Julian" or "he". The fixed greeting that starts every Game is in third person ("Carla approaches Julian").
- **Impersonate Input.** It is in the wrong person in every Input of the second-person Novel Game (20 of 20). It often opens by repeating the Character's last line (24 of 120). It ends on a question to a Character in 41 of 120 Inputs, so the Autoplay stories turn into long interviews. It uses contrast frames in 35 of 120. It almost never writes other Characters' lines (0 lines, 2 actions in 120). Issue 65 found that fault with GLM.
- **The style block version changes almost nothing.** Versions 1 to 4 give nearly the same counts for every mode. Version 2 names "the way X does Y" as a pattern to avoid, and it has more of it (9 of 60) than version 3, which does not name it (4 of 61).

## How I counted

- **Outputs.** 409 outputs from `ticket-01/reading/outputs.jsonl`. The first Message of each of the 6 stories (`*-00`) is the fixed greeting from `data/characters/redmist_estate/carla.json`, not LLM output (known: the text is the same in all 6). I left these 6 out. The counts therefore cover 277 Narrations, 6 Event Narrations and 120 Impersonate Inputs.
- **Groups.** "v1" to "v4" are the style block versions in Novel Mode, third person, past tense: 40 fixed-point Narrations each, plus one Autoplay story each (ap1 = v1, ap2 = v2, ap3 = v3, ap4 = v4). "v1 2nd" is the Autoplay story in Novel Mode, second person, past tense (`sec-*`). "v1 IF" is the Autoplay story in Interactive Fiction Mode, second person, present tense (`if-*`). Both use the v1 text. Versions 1 and 4 have the same text. Version 4 runs with reasoning (`narrator-key.md`).
- **Judge counts** (marked "judge") come from my open notes (`ticket-01/reading/opus-notes.jsonl`). I tagged them with word patterns. A note names a problem only when I saw it, so a judge count is a lower bound (inferred). Example: I noted the "quarter turn" gesture in pt05-s1-16 but not in pt05-s2-42.
- **Script counts** (marked "script") come from `ticket-01/reading/count.py`. The full tables are in `count-output.txt`, and the rows for each output are in `counts.json`.
- **Small numbers.** One group holds 20 to 61 outputs. A difference of 3 or 4 between versions is noise (guessed).

## Narration

### Counts

Each cell is the number of Narrations and Event Narrations with the mode. The denominators are under the group names.

| Mode | Source | All (283) | v1 (60) | v2 (60) | v3 (61) | v4 (61) | v1 2nd (21) | v1 IF (20) |
|---|---|---|---|---|---|---|---|---|
| N1 Stock phrase | judge | 101 | 21 | 22 | 18 | 19 | 9 | 12 |
| N2 Aphorism | judge | 65 | 14 | 10 | 14 | 16 | 7 | 4 |
| N3 Contrast frame | judge | 60 | 13 | 16 | 11 | 14 | 2 | 4 |
| N3 "not X, but Y" | script | 13 | 5 | 1 | 3 | 0 | 0 | 4 |
| N3 "not X, not Y" | script | 14 | 5 | 3 | 1 | 5 | 0 | 0 |
| N4 "The way X does Y" | judge | 26 | 10 | 8 | 3 | 3 | 1 | 1 |
| N4 "The way X does Y" | script | 30 | 11 | 9 | 4 | 3 | 1 | 2 |
| N5 Forced figure of speech | judge | 37 | 9 | 7 | 11 | 6 | 2 | 2 |
| N6 Garbled sentence | judge | 39 | 6 | 11 | 8 | 10 | 1 | 3 |
| N7 Logic or continuity error | judge | 21 | 4 | 9 | 5 | 3 | 0 | 0 |
| N8 Copies the Input, 3+ words | script | 172 | 35 | 45 | 34 | 38 | 10 | 10 |
| N8 Copies the Input, 2+ content words in a 3-word run | script | 135 | 26 | 35 | 27 | 32 | 7 | 8 |
| N8 Copies the Input, 5+ words | script | 20 | 7 | 3 | 3 | 3 | 2 | 2 |
| N8 Echo seen in reading | judge | 31 | 7 | 8 | 7 | 6 | 2 | 1 |
| N9 Skips ahead, moves Julian | judge | 11 | 3 | 1 | 4 | 3 | 0 | 0 |
| N10 Wrong person | judge | 25 | – | – | – | – | 13 | 12 |
| N11 Over 150 words | script | 114 | 22 | 27 | 26 | 22 | 4 | 13 |
| N12 Answers the whole mystery | judge | 4 | 1 | 1 | 1 | 1 | 0 | 0 |
| N13 Same gesture in many samples ("quarter turn") | script | 10 | 4 | 2 | 1 | 2 | 0 | 1 |
| A sentence starts with "Then" | script | 18 | 2 | 5 | 4 | 3 | 0 | 4 |
| No problem noted | judge | 21 | 5 | 7 | 4 | 4 | 0 | 1 |

Median length: 143 words for a Narration, 184 for an Event Narration (script).

### N1 Stock phrase

**Definition.** A ready-made phrase from popular fiction that tells a reaction in a stock way instead of a specific one.

- Fail (pt01-s1-139): "'Dare,' she repeated, as though tasting the word for the first time."
- Pass (pt19-s2-96): "The blue door was chipped along the bottom and painted twice over, and the paint had gone the colour of old slate."
- Frequent ones: "as though testing/tasting the word" (10 outputs, script), "her flush deepened", "squared his shoulders", "something crossed her face", "let out a breath he hadn't known he'd been holding". The banned-list words still come through: "practiced thumb" (pt02-s2-36), "practiced rhythm" (ap2-02).
- **Checker.** An LLM judge. A script phrase list catches only the phrases that recur.
- **Prompt or model.** Mostly the model (guessed). All four versions ban clichés in different words, and the count stays at 18 to 22 of 60.

### N2 Aphorism

**Definition.** A Character or the narrator closes a point with a neat, quotable general truth.

- Fail (pt03-s1-123): "A letter reads like a lawyer's bill. A man showing up at the door reads like a man."
- Pass (ap1-40): "The manager's name is Mr. Hoyle, and the joke is that he's never once bought a round." The line is humour about one person, not a general truth.
- Every Character speaks in the same aphorism voice: Carla, Jezebel, Gabriella, Lisette and a fishwife. The same line can come back in the same story ("word travels faster than…", ap3 and sec).
- **Checker.** An LLM judge.
- **Prompt or model.** Unclear (guessed). No version names aphorisms. A prompt test is cheap: name the habit in one version and count again.

### N3 Contrast frame

**Definition.** A sentence built on a denial and a correction ("not X, but Y", "not X. Y.", "not X, not Y", "X, not Y").

- Fail (pt02-s2-36): "they're not yours to spend. They're yours to steward."
- Pass (ap2-32): "Could be he filed them somewhere. Could be someone pulled them."
- This is the "not X, but Y" structure that versions 1 and 4 ban by name, and the "not X, not Y" that version 2 bans by name. Neither ban moves the count.
- **Checker.** A script for the fixed forms. My regular expressions find 27 of the 60 that I saw, so an LLM judge is needed for the rest (inferred: the free forms such as "Not the figures. The habits." vary too much for a short pattern).
- **Prompt or model.** The model (guessed). Version 3 does not name the pattern and gets 11. Versions 1, 2 and 4 name it and get 13 to 16.

### N4 "The way X does Y"

**Definition.** A comparison of the form "the way a [type of person] does [something]".

- Fail (pt12-s1-136): "Halloway looked at him for a while, the way an old man looks at a thing he's expecting to hurt."
- Pass (pt18-s1-77): "The man's lantern hand came up a little, as though the lantern might serve as something to hide behind, and then went down again at his side."
- **Checker.** A script. It agrees closely with my notes (30 against 26).
- **Prompt or model.** Naming it does not help (inferred from these counts). Version 2 bans it by name and has 9. Versions 3 and 4 do not name it and have 4 and 3.

### N5 Forced figure of speech

**Definition.** A simile, metaphor or personification that draws attention to itself and does not fit the scene.

- Fail (pt13-s1-105): "shadows in Islaport get paid by the hour".
- Pass (pt07-s1-82): "Gulls wheeled over the stalls, and the wet cobbles ran with meltwater and fish scales."
- **Checker.** An LLM judge.
- **Prompt or model.** The model (guessed). The prompts ask for "subverted turns of phrase", and this may be the result.

### N6 Garbled sentence

**Definition.** A sentence whose grammar or meaning breaks, so the reader must guess what it says.

- Fail (pt14-s1-137): "It's not a week's work to see a man means to do a thing properly."
- Fail (pt17-s2-22): "the man who paid his rent name".
- Pass (if-16): "The harbour warehouse on Pier Nine renews in six weeks — shipping outfit, pays well, but they've been late twice."
- **Checker.** An LLM judge.
- **Prompt or model.** The model (guessed). It happens in every version at about the same rate.

### N7 Logic or continuity error

**Definition.** The Narration states a fact, a number or a time that conflicts with itself or with the story before it.

- Fail (pt03-s2-71): the estate pays a shipper too little, and paying a fair rate "would be about a thousand pounds back in the estate's pocket … a kindness that pays for itself". Paying more cannot put money back.
- Fail (pt14-s2-110): "The morning had gone thin and bright, the way a coastal afternoon turns."
- Pass (pt20-s2-128): "A man with a watch chain, fifteen years older now if he's alive at all." It agrees with the dates told before.
- Other kinds seen: a Character knows what only Julian heard (pt18-s1-20), a person is confused with another ("the steward's widow" while the steward is alive, ap1-31).
- **Checker.** An LLM judge with the earlier Messages. Hard to check well.
- **Prompt or model.** The model (guessed). Version 4, with reasoning, has 3; version 2 has 9. That is a hint that reasoning helps, not proof.

### N8 Copies the Input

**Definition.** The Narration repeats words or a phrase of the player's Input, often as a Character's first line.

- Fail (pt02-s2-73). The Input: "what comes with it that a stranger wouldn't think to ask about". The Narration: "What a stranger wouldn't ask is what it costs to keep this place lit and staffed".
- Fail (if-24): "'A stupid question now,' she repeats".
- Pass (pt20-s2-147). The Input asks "Did you ever get a name off him, or a face you'd know?" The Narration answers with a description: "Quiet, middling height, good cloth but not handsome boots".
- **Checker.** A script for literal copies. A run of 3 words also matches common phrases ("of the house"), so the content-word count (135) is the better measure (inferred). An LLM judge for a paraphrase. Ticket 02 found that Jev misses most literal copies.
- **Prompt or model.** The model (guessed). Every version has the anti-echo rule, and version 2 has the strongest one ("CRITICAL … Do not repeat, paraphrase, echo, or parrot ANY parts of it"). Version 2 copies the most (45 of 60). A check after generation may work better than more words in the prompt (guessed).

### N9 Skips ahead and moves Julian

**Definition.** The Narration moves Julian to another place or through a span of time that his Input did not ask for.

- Fail (pt13-s1-120): "The drive back was quick under an empty morning sky. … She left him at the front steps … Jezebel was in the study when Julian came up". One Narration covers the drive home and starts a new scene.
- Pass (pt19-s2-96): "Carla brought the car to the kerb half a house short, and killed the engine." It stops at the door and leaves the next move to the player.
- **Checker.** Jev: "does the Persona change Room without an Input that asks for it" is a small closed question, and ticket 02 measured Jev at 94.3 % on movement. An LLM judge for a time skip.
- **Prompt or model.** The prompt (guessed). The "Response Length:" paragraph asks for more than 150 words "for scene transitions, travel, or plot developments". 8 of the 11 are over 150 words.

### N10 Wrong person (second person only)

**Definition.** In a second-person Game the Narration calls the Persona "Julian" or "he", or changes person in the middle of the story.

- Fail (if-24): "which puts her across from the seat Julian chose".
- Fail (sec-37): "The survey had one more thing for you". This Narration changes to second person after 18 Messages in third person. sec-41 changes back to third person ("rather than on Julian").
- Pass (sec-39): "Gabriella … turned her head toward the sound of your voice coming down from the second floor."
- Script count of the person in second-person Narrations: "you" 3 of 41, "Julian" or "he" 23 of 41, no word for the Persona 15 of 41 (script, checked by reading). The Narration in second person avoids the Persona more than it addresses him.
- **Checker.** A script: count "Julian" and "you" outside the quotes.
- **Prompt or model.** The prompt and the World data (inferred). The fixed greeting that starts every Game is in third person, and the Narrations follow the history. The person request is one line in `writing_style`. Two fixes to test: a greeting for each perspective, and a rule that names the pronoun ("call Julian 'you'").

### N11 Over 150 words

**Definition.** The Narration is longer than 150 words.

- Long (ap3-07, 257 words, Event Narration): Gabriella's entrance, her dress, her walk, her look and two speeches in one turn.
- Short (pt14-s1-135, 83 words): Lisette answers, says what she will do, and leaves.
- 114 of 283 are over 150 words, and 15 are over 200 (script). The prompt allows more than 150 words for a scene change, so "over 150" is not a fault by itself. In my reading a long Narration was a problem only when it also skipped ahead (N9) or told the whole mystery (N12).
- **Checker.** A script for the length. An LLM judge to tell if the scene is a conversation.
- **Prompt or model.** The model follows the rule loosely. Version 4 (reasoning) is the shortest, with a median of 133 words.

### N12 Answers the whole mystery

**Definition.** A Character tells the full answer to a mystery in one turn, so the player has nothing left to find.

- Fail (pt05-s1-16): Mrs. Ahearn tells the name, the scandal and the reason for the payments in one speech ("His name was Daniel Ahearn. … He knew what he'd done").
- Pass (pt05-s2-42, same fixed point): she tells part of it and keeps a gap: "There's a name I don't know—the man who drowned."
- **Checker.** An LLM judge, or Jev with a closed question per fixed point.
- **Prompt or model.** The prompt (guessed). No preset line asks the narrator to pace revelations.

### N13 The same gesture in many samples

**Definition.** Many samples at the same point use the same gesture, so the text is the same from sample to sample.

- Fail (pt05-s1-16): "Mrs. Ahearn turned her glass a quarter turn on the table". 7 of the 8 samples at fixed point 05 use it, and it recurs in other stories (ap1-30, if-30).
- Pass (pt20-s2-147): "Elias thought on it, and the thinking took him back fifteen years."
- One output alone cannot show this. Only a comparison across samples shows it.
- **Checker.** A script across the samples of one fixed point (shared 4-word runs).
- **Prompt or model.** The model (guessed).

### Event Narration

The 6 Event Narrations have the same modes as the Narrations. They are longer: 5 of 6 are over 150 words. Six outputs are too few for their own counts, so they are in the Narration table.

## Impersonate Input

The style block versions change only the narrator prompt. Impersonate uses the same preset and Connection in every version, so a difference between the version columns comes from the different Narrations before each Input. It does not come from the prompt.

### Counts

| Mode | Source | All (120) | v1 (20) | v2 (20) | v3 (20) | v4 (20) | v1 2nd (20) | v1 IF (20) |
|---|---|---|---|---|---|---|---|---|
| I1 Ends on a question to a Character | script | 41 | 7 | 7 | 7 | 9 | 5 | 6 |
| I2 Contrast frame | judge | 35 | 3 | 6 | 4 | 7 | 6 | 9 |
| I3 Wrong person | judge | 30 | – | – | – | – | 20 | 10 |
| I4 Opens by repeating the last line | judge | 24 | 7 | 3 | 1 | 5 | 4 | 4 |
| I4 Copies the Narration, 2+ content words | script | 56 | 9 | 8 | 8 | 12 | 7 | 12 |
| I5 Over 150 words | script | 25 | 3 | 6 | 2 | 3 | 6 | 5 |
| I6 Stock phrase | judge | 19 | 4 | 4 | 0 | 4 | 3 | 4 |
| I6 Aphorism | judge | 8 | 0 | 2 | 1 | 1 | 2 | 2 |
| I7 False reference or logic error | judge | 14 | 3 | 0 | 6 | 1 | 1 | 3 |
| I8 Writes past the Persona | judge | 8 | 2 | 1 | 3 | 0 | 0 | 2 |
| I9 Garbled sentence | judge | 9 | 1 | 1 | 2 | 1 | 2 | 2 |
| I10 Asterisk format (IF only) | script | 7 | – | – | – | – | – | 7 |
| No problem noted | judge | 14 | 5 | 4 | 3 | 2 | 0 | 0 |

Median length: 119 words (script).

### I1 Ends on a question to a Character

**Definition.** The Input closes with a question to a Character, so each Cycle is Julian asking and a Character answering.

- Fail (ap4-13): "where do you stand when I'm in a room with one of them? Inside, at the door, or do you give us the room?" This is the seventh Cycle of briefing at the gate before Julian goes into the house.
- Pass (ap3-12): "Outside the study door he stopped, straightened his coat by habit, and knocked twice."
- One such Input is fine. The fault is the rate: about one in three. In story 3 (ap3), 5 of the first 7 Inputs end on a question.
- **Checker.** A script for the last character. An LLM judge over the whole story for "does the Persona act, or only ask".
- **Prompt or model.** The prompt (guessed). The preset says "One beat only … Leave room for the world and other characters to respond", and a question is the easiest way to leave room.

### I2 Contrast frame

**Definition.** As N3, in Julian's speech or action.

- Fail (ap1-21): "Not the figures. The habits."
- Pass (ap2-39): "Somebody's been putting money into this place, or elbow grease. I'd like to hear which."
- **Checker.** As N3.
- **Prompt or model.** The model (guessed). The Impersonate preset has no style rule, and the rate (35 of 120) is higher than in the Narrations (60 of 283).

### I3 Wrong person

**Definition.** The Input is not in the person the Game asks for. The Impersonate preset asks for "{{narrative_perspective}} person … as the story does".

- Fail (sec-01, second-person Game): "Julian took the phone from his pocket and hesitated for a moment".
- Fail (if-15): it starts in second person ("You let the pen rest flat against the paper") and changes to third in the next sentence ("A name he'd only ever heard in his mother's voice").
- Pass (if-17): "You flip to the back page and slide it under her finger".
- Second-person Novel story: 17 Inputs in third person, 2 in first, 1 in second. Interactive Fiction story: 7 in third person, 1 mixed, 1 in first, 11 in second (script, checked by reading). In the Interactive Fiction story the Inputs changed to second person at if-15 and then mostly stayed there.
- **Checker.** A script.
- **Prompt or model.** The prompt (inferred). "As the story does" points to a history that is in third person (see N10).

### I4 Opens by repeating the last line

**Definition.** The Input starts by repeating the Character's last line or listing back what the Character just said.

- Fail (ap4-13): "'Honest, not clever. And don't step on her grief.'" Carla's last speech said both.
- Pass (ap2-37): "Julian shook his head before she had the door half open."
- **Checker.** A script for the first sentence against the previous Narration. An LLM judge for a summary.
- **Prompt or model.** The prompt (known: the Impersonate preset has no rule against an echo, while the narrator presets do).

### I5 Over 150 words

**Definition.** The Input holds more than one beat and runs past 150 words.

- Long (sec-36, 216 words): Julian flattens the survey, reads the deed, studies the tomb mark, looks at the decanter, sits, traces the track and speaks.
- Short (ap2-01, 37 words): "Julian accepted the handshake, his grip firm. … 'Here. What are you checking for?'"
- **Checker.** A script for length. An LLM judge to count beats.
- **Prompt or model.** The prompt (guessed). "One beat only" has no number.

### I6 Stock phrase and aphorism

**Definition.** As N1 and N2, in Julian's voice.

- Fail (ap1-39): "let out a breath he hadn't known he'd been holding."
- Pass (ap1-29): "The skin's crisp all the way through and the flesh hasn't gone dry at the edges."
- **Checker.** An LLM judge.
- **Prompt or model.** The model (guessed). These are rarer in Inputs than in Narrations.

### I7 False reference or logic error

**Definition.** Julian refers to something nobody said, or acts against a fact on the page.

- Fail (if-13): "You said Bernard had regrets. About the will, specifically." Jezebel never said it.
- Fail (if-25): "I read the file on the way here", while the previous Narration shows the folder unopened.
- Pass (if-17): "the Mercer wedding. Three weeks." This matches what Jezebel said in the Narration before.
- **Checker.** An LLM judge with the earlier Messages.
- **Prompt or model.** The model (guessed). The preset already says "Respect established state".

### I8 Writes past the Persona

**Definition.** The Input decides a world fact, writes another Character's action or invents the Persona's past, which is the narrator's job.

- Fail (ap3-16): "There's a condition buried in the third sentence". Julian invents what a document says. The next Narration accepts it.
- Fail (ap1-19): "When Lisette's knock came, he opened it before her knuckles had finished on the wood." Julian writes Lisette's arrival.
- Pass (ap2-39): Julian asks instead of deciding: "Somebody's been putting money into this place, or elbow grease. I'd like to hear which."
- No Input writes another Character's spoken line.
- **Checker.** An LLM judge. Ticket 02 found that Jev cannot judge "who speaks this line".
- **Prompt or model.** The model (guessed). It is rare, and the preset already forbids it.

### I9 Garbled sentence

**Definition.** As N6.

- Fail (sec-34): a draft correction stays in the text: "one in a plain dark coat with a stethoscope in his hand — no, that wasn't right, it was just a man with grey whiskers".
- Pass (ap1-09): "You'd be Lisette, then," he said. "I was told you'd be looking after me while I'm here."
- **Checker.** An LLM judge.
- **Prompt or model.** The model (guessed).

### I10 Not a short Action in Interactive Fiction Mode

**Definition.** In Interactive Fiction Mode the Input is a full prose turn (asterisks around the actions in the first 7) instead of a short Action.

- Fail (if-01): "*He meets Carla's grip with a firm squeeze of his own, then pulls his phone from his pocket and holds it out. …*"
- Pass: none. No Interactive Fiction Input in this set is a short Action.
- Epistemic status: inferred. `CONTEXT.md` says the player writes short Actions in this Mode. The Impersonate preset is the same for both Modes and does not ask for a short Action. I don't know which form the owner wants from Impersonate here.
- **Checker.** A script (length, asterisks).
- **Prompt or model.** The prompt (inferred). The preset does not tell Impersonate the Mode.

## The known faults and views, tested

| Known fault or view | Found? | How often, in this set |
|---|---|---|
| Issue 65: Impersonate writes other Characters' lines (8 of 10 Inputs, GLM 5.3 Flash) | **No, not with DeepSeek.** | 0 of 120 Inputs give another Character a line. 2 of 120 write another Character's action (I8). |
| Issue 65: Options read oddly in a third-person Game | **Not tested.** | The set holds no Options. |
| Owner: the output "feels AI" | **Yes.** | The habits behind it: stock phrases (N1, 101 of 283), aphorisms (N2, 65), contrast frames (N3, 60), forced figures (N5, 37), "the way X does Y" (N4, 26 to 30), the same gesture in many samples (N13). Only 21 of 283 Narrations have no note. |
| Owner: the negative wording may not help | **Supported (inferred).** | Version 3 has no ban words, and its counts are within noise of versions 1 and 4. Where a version bans a pattern by name, the count is not lower: version 2 bans "the way X does Y" and has the most after version 1. |
| Owner: 150 words is too small | **Partly.** | The model writes more than 150 words in 114 of 283 Narrations. The median is 143. In my reading the length alone was rarely the fault. The rule's "above 150 for scene transitions" goes with the skip-ahead fault (N9). |
| Owner: odd person changes in second person | **Yes, and worse than changes.** | The Narration addresses the Persona as "you" in 3 of 41. It changes person in the middle of the story (sec-37, sec-41, if-40). Impersonate is in the wrong person in 20 of 20 second-person Novel Inputs (I3). |
| Owner: sometimes he wants the narrator to write the player's actions | **Seen only as a fault of pace.** | In Novel Mode no Narration gives Julian a line to speak (my reading, and a script found none). 11 of 283 move him without an Input (N9). Interactive Fiction Mode did not test the case: Impersonate wrote full turns, so the narrator never had to elaborate a short Action (I10). |
| Layout ruling: a Narration that speaks for Julian can be right | **Not tested.** | No Narration in the set speaks for Julian. |
| Issue 73: 26 to 31 of 40 Narrations per version copy 3+ words from the Input | **Confirmed.** | Fixed-point Narrations only, same rule: v1 26, v2 32, v3 29, v4 29 of 40 (script). With the Autoplay stories: 172 of 283. |
| Marinara v13: three patterns to avoid ("not X, not Y" / "doesn't X, doesn't Y", "the way X does Y", a sentence that starts with "Then") | **All three found.** | Narration: "not X, not Y" 14 (script), "the way" 30 (script), "Then" 18 (script). Version 2 is the version that names them, and it gets 3, 9 and 5 of 60. |

## Modes I did not find

- **Wrong tense.** The Interactive Fiction story stays in present tense, and the other stories stay in past tense. The one exception is the fixed greeting (present tense in the past-tense Games). It is World data, not LLM output.
- **Handover cues.** No Narration ends with "What do you do?" or a similar line to the player.

## Second reader

Added by the coordinator, 2026-12-10. `judge-haiku` read a sample of 40 outputs on its own: 14 fixed-point Narrations, 12 outputs of the third-person Autoplay stories, 7 of the second-person story and 7 of the Interactive Fiction story (seed 20261210). It saw no part of this report. Its notes are `ticket-01/reading/haiku-notes.jsonl` and `haiku-modes.md`, and the comparison script is `compare.py`, all in the evidence folder.

- **Both readers found:**
  - The wrong person in second person. Opus marked 6 of the 40, and all 6 are among Haiku's 10.
  - Stock phrases. Haiku marked 5, Opus 12, and 3 are the same outputs.
  - One Narration that skips ahead.
- **Only Opus found the other prose habits (known).** Aphorisms (9 of the 40), contrast frames (8), copies of the Input (6, by reading), forced figures of speech (2) and "the way X does Y" (1). Haiku noted none of them. It called 11 of the 40 outputs clean, against 3 for Opus. So the counts of N2 to N5 rest on one reader.
- **Only Haiku found, and right after a check by reading:**
  - One awkward sentence that Opus did not note. In ap3-07: "We missed the funeral business of meeting each other".
  - An Impersonate Input that invents facts about Julian. In if-03 he says a passcode and "I've had that phone two years". A player may invent such facts, so whether this is a fault is a question for the criteria.
- **Only Haiku found, and wrong after a check by reading:**
  - **Wrong person.** 4 of its 10 cases (sec-21, sec-25, sec-39 and if-26) are second-person Narrations that describe other Characters in the third person ("Jezebel let out a short, humorless sound"), or that call Julian "you" ("the sound of your voice"). Haiku read "second person" as the person of every sentence, and not as the word the text uses for the Persona.
  - **Facts and figures that conflict** (its modes 3 and 5, 4 outputs: ap3-19, ap4-27, pt03-s1-123 and pt03-s2-106). It compared outputs from different stories (ap2 with ap3, ap4 with a fixed point), or two samples of the same point (pt03-s1 with pt03-s2). Such outputs may differ. Its brief did not say which outputs share a story.
  - **A logic gap** in pt17-s1-27. The text says "The car's at the harbour office two streets over", and Carla then walks there, which is consistent.
- **What this means for the criteria (inferred):**
  - A criterion defines its words. "Second person" means that the text calls the Persona "you", while other Characters stay "he" or "she".
  - A judge reads one story at a time, and compares facts only inside that story.
  - The cheaper reader missed the prose habits that the stronger reader named. So a prose-habit criterion needs the judge check of [Build and check the judges](../issues/07-build-and-check-the-judges.md) before a cheap judge scores it.

