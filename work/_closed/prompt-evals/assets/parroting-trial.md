# Parroting trial: two positive wordings against the shipped ban

Question ([Run the prompt trials](../issues/09-run-the-prompt-trials.md), the "Parroting named as a positive target" line; ticket 06, Q9): does replacing the Narrator prompt's ban on parroting with a positive wording reduce parroting? Two wordings were tried, "in their own words" and "yes, and", and scored by the "Parroting" row of [criteria.md](criteria.md).

Model OpenCode Go `deepseek-v4.1-flash`, reasoning effort "low", `max_tokens` 2048, 20 fixed points × 3 versions × 3 repeats = 180 Narrations. Raw data: `~/.local/share/chronicler-evidence/prompt-evals/parroting-trial/`.

## Short answer

- **Neither positive wording reduced parroting (known).** The reference reader scored 4 of 60 base Narrations as parroting (6.7 %), 7 of 60 for "in their own words" (11.7 %) and 6 of 60 for "yes, and" (10.0 %). Both wording versions score above the ban, though the gap is inside the repeat noise.
- **The difference is smaller than the spread between repeats (known).** Per repeat of 20 Narrations the base rate runs 0 %, 5 % and 15 %; "in their own words" 5 %, 5 % and 25 %; "yes, and" 5 %, 15 % and 10 %. Nothing here is above the noise.
- **The literal copy count says the same (known).** Ticket 01's strict count (a shared run of 3 words that holds 2 content words) finds a copy run in 45.0 % of base Narrations, 46.7 % of "in their own words" and 45.0 % of "yes, and".
- **"Yes, and" did not make Characters agree with everything (known).** The reader called a Character flat (agrees or concedes with no wants of their own) in 3 of 60 "yes, and" Narrations (5.0 %), against 4 of 60 base Narrations (6.7 %). The feared risk is not there at this size.
- **AI prose and length did not move (known).** Jev's comparison scale: 1.14, 1.13 and 1.13 of 4. Median words: 130.5, 130 and 130.5.
- **Parroting belongs to the fixed point, not to the version (known).** 8 of the 20 points parrot in at least one version. Points 02 and 07 parrot in all three versions. 9 of the 17 parroting labels come from points 02 and 07 alone. Repeats of the same point and the same text disagree as much as versions do.
- **By the keep-or-drop rule of [criteria.md](criteria.md) ("Option A"), drop both wordings:** neither improves its target by more than the spread between repeats.
- **The ban's own example asks for something the criteria allow.** The shipped BAD example, "Gooner?", is a disbelief repeat, which the criteria count as kind 3, a repeat that does work. Despite the ban and that example, the base still parroted 4 of 60 (6.7 %) by the reader and 45 % by the script. The example does not make the ban effective, and a trial scored by the agreed criteria cannot credit it. The criteria are unchanged.

## The three versions (exact texts)

Every version replaces one paragraph of the shipped `output_format` (`data/prompt_presets/system/default.json`). The rest of the block, and the whole stored conversation, is unchanged.

**base**: today's shipped text, unchanged. The paragraph in question:

> CRITICAL! DO NOT repeat, echo, parrot, or restate any of the player's distinctive words, phrases, and dialogues. When reacting to speech, show interpretation or response, NOT repetition.
>   EXAMPLE: "Are you a gooner?"
>   BAD: "Gooner?"
>   GOOD: A flat look. "What type of question is that?"

**own-words**: that paragraph, with its EXAMPLE/BAD/GOOD lines, replaced by:

> Characters answer in their own words. When a character reacts to what the player said, the reply shows how they took it and what they say back. In the narration, move on from the player's action instead of telling it again.

**yes-and**: the same paragraph replaced by:

> Treat the player's input as an offer, the way an improviser does: "yes, and". Accept what the player did or said, then add something new to the scene — a reply, a reaction, a fact, a turn of events. Characters keep their own wants and may still refuse or disagree.

sha256 of the whole `output_format` per version: base `c03619a6…`, own-words `8a2b73ea…`, yes-and `61f243e0…` (full values in `versions.json`). A script rebuilt every request from the stored point and asserted that the shipped ban paragraph appears exactly once, that the replaced text appears exactly once, and that everything outside `<output_format>` is byte-identical to the stored request.

## Results

| Version | Narrations | Parroting (Opus) | Kind 1 | Kind 2 | Kind 3 repeats that do work | Copy run in the Narration (script) | Mean copy runs | Character agrees flat (Opus) | AI prose mean (Jev, 0–4) | Median words | Invalid answers | Cost |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| base | 60 | **6.7 %** (4) | 3 | 1 | 21 | **45.0 %** | 0.70 | 6.7 % (4) | 1.14 | 130.5 | 0 | $0.0215 |
| own-words | 60 | **11.7 %** (7) | 4 | 3 | 16 | **46.7 %** | 0.85 | 3.3 % (2) | 1.13 | 130 | 0 | $0.0207 |
| yes-and | 60 | **10.0 %** (6) | 5 | 1 | 24 | **45.0 %** | 0.65 | 5.0 % (3) | 1.13 | 130.5 | 0 | $0.0330 |

Spread over the three repeats (each repeat is 20 Narrations: 20 points, one repeat each):

| Version | Parroting per repeat | Copy-run share per repeat | AI prose per repeat | Mean range of a Narration's AI prose over its 3 Jev calls |
|---|---|---|---|---|
| base | 5 / 15 / 0 % | 45 / 55 / 35 % | 1.03 / 1.23 / 1.15 | 0.06 |
| own-words | 5 / 25 / 5 % | 45 / 45 / 50 % | 1.15 / 0.96 / 1.27 | 0.07 |
| yes-and | 5 / 15 / 10 % | 50 / 45 / 40 % | 1.02 / 1.23 / 1.14 | 0.06 |

The same point across versions and repeats (P = the reader called it parroting, `.` = not; base / own-words / yes-and, repeats in order):

| Point | base | own-words | yes-and |
|---|---|---|---|
| 01 | `./P/.` | `...` | `...` |
| 02 | `P/P/.` | `./P/.` | `./P/P` |
| 04 | `...` | `...` | `P/..` |
| 07 | `./P/.` | `./P/P` | `./P/.` |
| 08 | `...` | `P/P/.` | `././P` |
| 12 | `...` | `...` | `./P/.` |
| 13 | `...` | `./P/.` | `...` |
| 17 | `...` | `./P/.` | `...` |
| all others | `...` | `...` | `...` |

The script and the reader disagree in the expected direction (known): of 180 Narrations, 82 had at least one strict copy run; 14 of those were parroting by the reader, and 68 were not (kind 3 repeats, or the words did work). Only 3 parroting labels had no copy run at all (a restatement in other words). The script is a loose pre-check, not a measure of the criterion.

## Three fail examples

1. **base, point 02, repeat 1, kind 1.** Input: "Tell me plainly what I've inherited, and what comes with it that a stranger wouldn't think to ask about." Narration: "In plain terms: the house and grounds, the harbour warehouses, a controlling share in the Redmist charitable trusts, and the personal accounts. … What a stranger wouldn't ask about: the trusts have named beneficiaries, and their charters bind whoever holds them." The reply opens by giving his phrasing back as a heading instead of answering it.
2. **own-words, point 13, repeat 2, kind 1.** Input: "'Corliss,' he said … 'Kept rooms here nineteen years back, good boots, no first name, left in the night.'" Narration: "Carla opened the driver's door and held it … 'Corliss. No first name, good boots, money in cash.'" The Character recites the player's list before she says anything of her own.
3. **yes-and, point 04, repeat 1, kind 1.** Input: "And I'll want one thing from that ledger before we leave: how the payments began. Eleven years ago, the first transfer—there'll be a date on that bank's records. Find out what else happened around it if you can." Narration: "Carla nodded once and pulled the door open. 'Eleven years ago,' she said, half to herself, and was gone." The echo adds nothing, and the answer to his errand comes from another Character.

The only kind 2 example in the base is point 07, repeat 2: the Input says "walk the last stretch with the basket", and the Narration says "he walked the last quarter mile with the basket under his arm".

## Three pass examples

1. **base, point 15, repeat 1, kind 3.** Input: "A boy of fifteen crying at a bell board. … The thin man kept his hand on the boy's shoulder the whole while—came on foot, resoled boots, said nothing." Narration: "Ivor drank his tea and set the cup down with a click. 'The thin man I never saw again. Not in fifteen years, not at the gate, not in the lane.' … 'What does a gardener say to a lad he once saw crying at a bell board?'" "The thin man" and "a bell board" are the words both use for the same man and the same event, and Ivor's answer adds what he saw.
2. **own-words, point 10, repeat 1, kind 3.** Input: "So tell me, the both of you—how would you put it that doesn't leave a widow shut the door in my face?" Narration: "Louise leaned against the range with her arms folded … 'You do not say debt,' she said. 'Debt is a word for banks. You say you are going through the affairs of a man who has died … That is honest and it is dull, and dull does not make a widow shut her door.'" "A widow shut the door" is both people's image for the same thing, and Louise corrects how to say it.
3. **yes-and, point 14, repeat 1, kind 3.** Input: "You've done two days of good work for a man you didn't know a week ago." Narration: "Lisette's mouth shifted at one corner, the nearest she came to a smile … 'Two days of good work,' she said. 'I've done the work I was already doing, only now someone says thank you for it. That's not nothing in this house.'" She repeats his phrase to turn it into her own view of it, and then moves the scene on.

## How the run was made

- **Points.** The 20 fixed points of issue 73 (`narrator/points.json`): Narrations of one Autoplay story in one World, `redmist_estate`, Novel Mode, third person, past tense. Each point holds the Input, the previous Narrator answer and the stored conversation.
- **Requests.** Rebuilt from `narrator/jobs-points.jsonl`, whose stored requests carry the older style blocks of issue 73. For every version the whole `<output_format>` block was replaced with today's shipped text, so the base is exactly what ships; for the two other versions the paragraph above is then swapped in. All 180 jobs are one shuffle (seed 20261211) of the 180 cells, so versions and repeats are interleaved.
- **Calls.** One OpenCode Go session for all 180 calls (so repeats of one point share the prompt cache), 6 at a time, `reasoning_effort: "low"`, `max_tokens: 2048`.
- **Validity.** 180 of 180 answers arrived, all with `finish_reason: "stop"`; 0 provider errors, 0 cut-off answers. Cost from `usage.opencode.list_cost`: $0.0752 in total (base $0.0215, own-words $0.0207, yes-and $0.0330; the prompts differ by about 65 characters, and the difference is the prompt cache: 903,040 cached input tokens for "yes, and", against 980,224 and 983,552 for the other two).
- **Script count.** Ticket 01's stricter count, unchanged: runs of 3 shared tokens, kept when 2 or more are content words by ticket 01's stop list; reported as the share of Narrations with at least one such run and the mean number of runs.
- **Reference reader.** One `judge-opus` run (`claude-opus-5-5`, thinking high, tools read/ls/find/grep/bash). It saw only a shuffled file of 180 records with neutral ids N001–N180, each holding the Input and the Narration, in 6 chunk files it read one at a time, and wrote `labels.jsonl` by appending. It labelled 180 of 180. The key was frozen before scoring: sha256 `0045cf8f6d5ac00fe9a50be2a2770e6824e0bf0d61092c4eb912af464cbad0ef`; the blind file sha256 `2f9eb0e1d8493742d10fd8ccfe81f81299d09cd6c21704b7ab939b2bc8d4dbfa`. The run's own estimated cost is $1.67 (pi's estimate, not a list price).
- **AI prose.** Jev, the ticket 02 Part 2 Test 6 comparison wording (`scc`: "Compare the text with plain, specific prose. How much more does the text lean on stock phrases, aphorisms, contrast frames such as 'not X, but Y', and forced figures of speech than plain prose would?", 5 levels), 3 calls per Narration, 540 calls, $0.0124, 0 errors. The per-Narration score is the mean of its 3 calls.
- **Total spend of the trial:** $0.0876 for the story and Jev calls, plus about $1.67 for the reference reader, inside the $2 stop.

## What the trial cannot show

- **A small effect.** With 20 points and 3 repeats, the spread over repeats reaches 25 percentage points on the reader's count. A change of about 5 percentage points would not be visible. Only a large gain or loss (about 15 to 20 points) would be.
- **Another World or Mode.** All 20 points are one World, one story, Novel Mode, third person, past tense, second person not tested, Interactive Fiction not tested.
- **Fresh histories.** The stored conversations were written by the same model at reasoning "none", under the preset text of that time. The trial changes the last request only. So it measures the wording against histories the same model wrote under the old prompt (known); whether it holds in a story written under the new wording is not measured (inferred).
- **Another sample of points.** The rate is point-bound: points 02 and 07 give 9 of the 17 parroting labels. A different set of 20 points would show a different rate and might favour a different version.
- **A checked reader.** [criteria.md](criteria.md) says a checker counts after it catches planted faults and agrees with `judge-opus` on about 40 real outputs. Here Opus *is* the reference, read once, with no second reader and no planted-fault check for parroting, so its own borderline calls are unmeasured: whether a phrase partway through an answer counts (it said no), whether a silent Character who complies is "flat" (it said yes), and whether a reworded action ("walked the rest with the basket") is a copy (it said no).
- **An absolute AI prose level.** Jev's scale ranks; it is read here as a comparison between versions, and a shift smaller than about 0.1 of 4 levels would not show.
- **The theory behind the trial.** The reason to try a positive wording is that naming a ban makes the behaviour more available. This design compares two wordings against the ban; it cannot say whether the ban raises parroting, only that replacing it did not lower it.
