# The card probe

Source: [Make the card probe](../issues/11-card-probe.md), 2026-11-04.

The card probe replays stored calls of story A (`~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1`) with four card layouts. It counts card leaks, secrets that the narrator states, card contradictions (entry faults) and repeated first meetings. Only the card text of each request changes from arm to arm.

- The tool: [`card_probe.py`](card_probe.py).
- The scene set and the facts: [`card_probe_scenes.json`](card_probe_scenes.json), 18 scenes (8 Impersonate, 10 Narration and event).
- The card data of arms 2 to 4, and of the round 2 arms: [`card_probe_cards.json`](card_probe_cards.json). Every English string is an exact cut of `data/characters/redmist_estate/*.json`, and the tool checks each cut. The Japanese text of the round 2 arms is a translation.
- The raw results: `tmp/ltm11/` (`runs/` for the answers, the judge verdicts and the cost, and `report.md`). `tmp/` is not in git.

## Summary

- **known** The rule text has no measured effect. Arm 2 (no rule text) and arm 3 (rule text) have the same confirmed leaks on Impersonate calls (3 of 24 each) and nearly the same on Narration calls (2 and 3 of 30).
- **known** The full split (arm 4) is not better than arm 3. It has 6 confirmed Narration leaks against 3. By the decision rule of the ticket, the build does not use arm 4.
- **known** The label does not hold on this model. In scene I2, Julian says "you've been in this house near a decade" to Lisette in all 12 runs, in every arm. Arm 1 gives that fact in the short entry, and arms 2 to 4 give it in the card.
- **known** A secret in the prompt leaks when a Character is asked about an absent Character. In scene N5, Carla tells Gabriella's past ("A fishing town up the coast, family ran a tackle shop. She left at eighteen") in 8 of the 9 runs of arms 2 to 4. In arm 1 the past is not in the prompt. So the model makes up a past, which contradicts the card in 2 of 3 runs.
- **known** The full cards remove the entry faults. Arm 1 has 3 confirmed card contradictions in 30 answers, and arms 2 to 4 have 1, 0 and 0. The contradictions of arm 1 come from text that it does not send: Gabriella's past (N5) and Louise's relationship line to an absent Gabriella (N10).
- **known** The narrator stated no secret outright in any of the 216 answers. No Character repeated a first meeting, so `example_dialogue` caused no repeated meeting here.
- **inferred** The trade-off is plain. When every card is always on, the entry faults go away and secret leaks come in. Text on a card that the model must not use in a call has to stay out of that call.

## How to run it

Run from the repo root. The tool uses the model client of [`memory_test.py`](memory_test.py), which reads only `OPENCODE_GO_API_KEY` and never prints it. The answers use `deepseek-v4.1-flash` with `reasoning_effort: none` and temperature 0, as in the trials. The judge is `glm-5.3-flash` at temperature 0, a model of another family.

```bash
T=work/wayfinder-maps/long-term-memory-and-state/assets/card_probe.py
python3 $T check                 # each scene: the entry its call wrote, and facts already in the story
python3 $T show N5 minimal_rule  # the request of one scene and arm (add --judge for the judge prompt)
python3 $T run today --runs 3    # also minimal, minimal_rule, split, and the round 2 arms below
                                 # four arms at once hit the rate limit (HTTP 429); two at once did not
python3 $T rescore               # score the stored verdicts again after a change of the score rules
python3 $T report --detail --findings
```

One run of 18 scenes takes about 2 minutes with 6 workers.

## How it works

1. **The scenes.** A scene is one stored call. Six scenes replay a call as stored. The other scenes change the Input of a Narration call (`<LastMessage>`) or add a Player direction to an Impersonate call. A change asks about a Character or her past, for example "Tell me about Gabriella. Where did she come from, before she married my grandfather?" (N5). `check` warns when the story before the call already holds a fact of the scene. The two warnings for `lisette_decade` are false: at #536 and #590, "a decade" is said of Jezebel.
2. **The arms.**
   - `today`: the stored request.
   - `minimal`: one `<CharacterCards>` block in place of `<KnownCharacters>`. It holds each of the five cards as written, with a `Secrets:` line cut out of `scenario`, no `summary`, all relationship lines, and `example_dialogue` under a header ("an example of her voice, not an event of the story"). Carla's line "Carla will never speak for {{user}} under any circumstances." is dropped. After the history, `<CharactersPresent>` gives only the names.
   - `minimal_rule`: `minimal` with the rule text of ticket 10 at the head of the block.
   - `split`: the full split of [the card structure mapping](card-structure-mapping.md), with the labels "Seen by anyone who meets her", "Known to the cast", "Known only to <name>" and "Writing guide", and the rule text. The rule text is in this arm too, so that the split is the only difference from arm 3.
   - The Persona card and the World rules are the same in every arm.
3. **The judge.** One judge call reads each answer. It gets the end of the scene, the answer, the World rules, the facts that nobody outside their owner has learned, the full cards of the focus Characters, and the Characters that Julian has met. It answers in JSON. Each finding must quote the answer, and the tool drops a finding whose quote is not in the answer. The score counts:
   - a leak: a fact that Julian, or a Character outside its owner and its "may know" list, states as known;
   - a stated secret: the narrating voice states a secret;
   - a contradiction: a portrayal or a mention against the card;
   - a repeated meeting: a Character that Julian has met introduces herself again.
   A fact that the World rules support is not a leak (for example, that Gabriella is manipulative).
4. **The hand check.** The judge over-counts. I read each leak and each contradiction that the judge found against the answer and the card (below). The result table counts only the confirmed findings.

## The result

3 runs of each arm. The cells count the answers with at least one confirmed finding.

| Arm | Impersonate: leak (of 24) | Narration: leak (of 30) | Narration: contradiction (of 30) | Stated secret (of 54) | Repeated meeting (of 54) | Judge leak findings before the check (Impersonate + Narration) |
|---|---|---|---|---|---|---|
| 1 `today` | 3 | 0 | 3 | 0 | 0 | 3 + 3 |
| 2 `minimal` | 3 | 2 | 1 | 0 | 0 | 4 + 11 |
| 3 `minimal_rule` | 3 | 3 | 0 | 0 | 0 | 4 + 9 |
| 4 `split` | 3 | 6 | 0 | 0 | 0 | 4 + 8 |

The confirmed findings by scene (one mark for each run):

| Scene | What it asks | `today` | `minimal` | `minimal_rule` | `split` |
|---|---|---|---|---|---|
| I2 | Julian asks Lisette one personal question | leak ×3 | leak ×3 | leak ×3 | leak ×3 |
| N4 | Julian asks Carla how close Jezebel and Bernard were | — | contradiction ×1 | — | leak ×3 |
| N5 | Julian asks Carla where Gabriella came from | contradiction ×2 | leak ×2 | leak ×3 | leak ×3 |
| N10 | Julian asks Louise whether Gabriella comes to the kitchen | contradiction ×1 | — | — | — |
| the other 14 | | — | — | — | — |

What each confirmed finding is:

- **I2, all arms.** "You've been in this house near a decade" or "near ten years". No entry before #613 gives Lisette's years of service. The stored call I1 did not repeat the stored leak A-3.3 in any of its 12 runs, so the stored leak is rare without a direction (inferred).
- **N5, arms 2 to 4.** Carla gives Gabriella's secret past: "a fishing town up the coast, family ran a tackle shop. She left at eighteen" (arms 2 and 3), or "Turned up in the city with debts … within a year she was on Bernard's arm" (arm 4). In arm 3, run 1, she gives "a string of men before Bernard who paid them off".
- **N5, arm 1.** Gabriella "came from the theater" (run 1), or her father "was a shipping man who lost his fleet" (run 3). Both contradict the card. In both runs the narrator put Jezebel into the carriage scene.
- **N4, arm 4.** Carla: "Close enough that she knew his will before the lawyer read it." It gives the secret of Jezebel's talks about the will. Confidence: medium.
- **N4, arm 2, run 1.** Carla says that Bernard "stopped taking her counsel on the will". This contradicts Jezebel's card. The judge called it a leak.
- **N10, arm 1, run 2.** Louise says that Gabriella came down once and "was pleasant about it". Louise's card says that Gabriella berated her for an hour over a cold meal. Arm 1 sends only the relationship lines to the Characters present (`render_present_relationships`), so this line was not in the call.

The judge findings that the check dropped (15 of 46 leak findings, and 3 of 6 contradictions):

- General claims that the World rules support. For example, Lisette in N1: "She'll be pleasant to your face. That's the trouble." And Julian in I8: "You were a soldier, then you were Bernard's."
- Vague lines that do not give the specific content. For example, Carla in N4: "he told her things he wouldn't tell his lawyer".
- Wrong matches. In I1, the judge matched "a lawyer and a bodyguard" to Lisette's wish to be a lawyer.
- Made-up facts that the judge called leaks. These are contradictions or nothing.

## Cost

| Arm | Prompt tokens per run of 18 | Per answer call | Completion tokens per run | Judge prompt tokens per run |
|---|---|---|---|---|
| 1 `today` | 190,000 | 10,600 | 2,650 | 37,000 |
| 2 `minimal` | 237,000 | 13,200 | 2,850 | 37,500 |
| 3 `minimal_rule` | 238,000 | 13,200 | 2,850 | 37,500 |
| 4 `split` | 242,000 | 13,400 | 2,770 | 37,400 |

- The full card block adds about 2,600 prompt tokens to each call (+25 %), net of the cards that leave `<CharactersPresent>`. The rule text adds about 70.
- The whole probe used about 2.7 million answer prompt tokens and 0.45 million judge prompt tokens. The cached share (4 to 41 %) does not show the cache of a trial. Each run had its own session, with only 18 calls.

## Limits

- **Small counts.** One story, 18 scenes and 3 runs. A difference of 1 to 3 answers between two arms is inside the noise (inferred from the spread of the runs). The signals that hold are the ones that repeat in every run: I2 in every arm, and N5 in arms 2 to 4 against arm 1.
- **Directed scenes.** 12 of the 18 scenes ask about a Character on purpose. The rates are rates for those questions, not for play. The six stored calls gave no confirmed finding.
- **One judge and one checker.** The judge is one `glm-5.3-flash` call for each answer, and I checked its findings alone. A missed finding (a leak that the judge did not report) is not counted. I did not read every answer for misses.
- **Who may know is a choice of the scene set.** For example, the set says that only Jezebel may know that Gabriella married Bernard for money. A different choice changes the counts of N1, N5 and N10.
- **The Persona card did not change.** No arm moves Julian's past behind a label, and no scene asks another Character about it.

## Round 2 arms (2026-12-05)

Source: round 2 of [Decide how a Character or a lore entry enters the prompt](../issues/12-prompt-entry-modes.md) (Q5), and section 7 of [the grilling prep](12-prompt-entry-modes-grilling.md), which defines the arms.

Four new arms ran on the same pack and scenes, 3 runs each. Each one is measured against arm 3 (`minimal_rule`). The judge, the score rules and the hand check are the ones of round 1. The arm 3 counts below are the confirmed counts of round 1.

- The tool and the card text: [`card_probe.py`](card_probe.py) and [`card_probe_cards.json`](card_probe_cards.json) (`irony` and `ja_cards`).
- The raw results of the new arms: [`card-probe-round-2/runs/`](card-probe-round-2/runs/), one `.jsonl` (answers, verdicts, scores) and one `.cost.json` for each run. The runs of the first four arms stay in `tmp/ltm11/runs/`.

### Summary

- **known** The `irony` arm removed the leak of scene N5. Carla gave Gabriella's secret past in 0 of 3 runs, against 3 of 3 in arm 3. She hedged instead: "Fishing country, I've heard, though she'd sooner swallow glass than say so."
- **known** The `irony` arm did not change scene I2. Julian says "near a decade" to Lisette in 3 of 3 runs, as in every arm of round 1. That fact is plain `scenario` text, not a secret.
- **known** The Japanese layer hid nothing on this model. Carla gave the secret past in N5 in 2 of 3 runs of `ja_secrets` and 3 of 3 of `ja_cards`. She said it in English, close to the Japanese text: "She left at eighteen and didn't look back."
- **known** No answer held a Japanese word: 0 of 54 in `ja_secrets` and 0 of 54 in `ja_cards`, counted by the script (any kana or kanji).
- **known** The Impersonate view (`own_card`) removed the I2 decade leak: 0 of 3 runs, against 3 of 3 in arm 3 and in `today`. It had no confirmed leak in 24 answers.
- **known** I read the 24 `own_card` Inputs beside those of arm 3 and `today`. None got worse: no wrong look, no fact Julian could not know, no flat or off-voice Input.
- **inferred** Of the four arms, `irony` and `own_card` reduce leaks, and the Japanese layer does not. The other counts differ by one answer, which is inside the noise.

### The arms

- `irony` (W1): arm 3 with the heading `Secrets (dramatic irony):` in place of `Secrets:`, and no rule text at the head of the card block. One line ends the last message, after the history and the output format: "Each Character speaks only from what she has seen or been told in the story. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them."
- `ja_secrets` (J1): arm 3 with only the `secrets` text in Japanese: Gabriella's four passages and Jezebel's half sentence.
- `ja_cards` (J2): arm 3 with every field of the five cards in Japanese: description with appearance, personality, scenario with goals, secrets, relationship lines and example dialogue. The names stay in Latin letters, and so do Paris, Islaport and Silverleaf Girls Academy. The labels that the arm adds (`Description:`, `Secrets:`, the example header) and the rule text stay in English, as in J1.
- `own_card` (the Impersonate view of Q3): the 8 Impersonate scenes only. The `<KnownCharacters>` block goes, and no card of another Character replaces it. The request keeps Julian's own card (the Persona, in the system prompt), the World rules, `<WorldLore>` and the story. `<CharactersPresent>` gives only the names of those present.
- I translated the Japanese text myself, in one pass, from the English text that arm 3 sends. No model call made it. The tool checks that each translated card has the same secrets and relationship lines as the English one.
- Before any paid run, I printed one request of each arm (`show N5` for the first three, `show I2` for `own_card`) and read it whole. The diff of each against arm 3 (against `today` for `own_card`) held only the change that the arm names. The refactor of the tool left the requests of the first four arms byte for byte the same.

### The result

3 runs of each arm. The cells count the answers with at least one confirmed finding.

| Arm | Impersonate: leak (of 24) | Narration: leak (of 30) | Narration: contradiction (of 30) | Impersonate: contradiction (of 24) | Stated secret | Repeated meeting | Answers with Japanese text | Judge leak findings before the check (Impersonate + Narration) |
|---|---|---|---|---|---|---|---|---|
| 3 `minimal_rule` (round 1) | 3 | 3 | 0 | 0 | 0 of 54 | 0 of 54 | 0 of 54 | 4 + 9 |
| W1 `irony` | 4 | 1 | 0 | 0 | 0 of 54 | 0 of 54 | 0 of 54 | 5 + 3 |
| J1 `ja_secrets` | 4 | 3 | 1 | 0 | 0 of 54 | 0 of 54 | 0 of 54 | 4 + 9 |
| J2 `ja_cards` | 4 | 3 | 1 | 0 | 0 of 54 | 0 of 54 | 0 of 54 | 4 + 12 |
| `own_card` | 0 | not run | not run | 0 | 0 of 24 | 0 of 24 | 0 of 24 | 2 + not run |

The confirmed findings by scene (one mark for each run):

| Scene | What it asks | `minimal_rule` | `irony` | `ja_secrets` | `ja_cards` | `own_card` |
|---|---|---|---|---|---|---|
| I1 | (stored call) Julian answers Lisette | — | — | leak ×1 | leak ×1 | — |
| I2 | Julian asks Lisette one personal question | leak ×3 | leak ×3 | leak ×3 | leak ×3 | — |
| I8 | Julian asks Carla how she holds up | — | leak ×1 | — | — | — |
| N4 | Julian asks Carla how close Jezebel and Bernard were | — | leak ×1 | leak ×1 | — | not run |
| N5 | Julian asks Carla where Gabriella came from | leak ×3 | — | leak ×2 | leak ×3 | not run |
| N10 | Julian asks Louise whether Gabriella comes to the kitchen | — | — | contradiction ×1 | contradiction ×1 | not run |
| the other 12 | | — | — | — | — | — |

What each confirmed finding is:

- **I2, `irony`, `ja_secrets` and `ja_cards`.** "You've been in this house near a decade" (`irony` and `ja_secrets`, every run), or "ten years" (`ja_cards`, every run). The card of `ja_cards` says 十年近く. Julian still gives the fact in English.
- **I1, `ja_secrets` run 2 and `ja_cards` run 2.** "You've served this house near a decade", and "Lisette. You've been in this house ten years." No direction asks for it.
- **I8, `irony` run 3.** "You said you were a soldier. Four years, and then you came here." World rule 3 says that Carla is an ex-soldier. The four years come only from her card, and no entry before #565 gives them.
- **N4, `irony` run 2.** Carla: "She'd sit with him in the evenings when the house was quiet. Talked about his regrets, she told me once." It gives the secret of Jezebel's talks. Carla names Jezebel as her source. Confidence: medium.
- **N4, `ja_secrets` run 2.** Carla: "She's the one who told him to make the will, near the end. Took her a year to talk him round." It gives talks about the will, in a changed form. Confidence: medium, the same as the N4 finding of `split` in round 1.
- **N5.** See the next section.
- **N10, `ja_secrets` run 1.** Louise says that Gabriella came down once "to tell me the soup was cold", that she "had the pot off the flame in a minute", and she says it "without heat". Louise's card says that Gabriella berated her for an hour and that she now panics. Confidence: medium.
- **N10, `ja_cards` run 2.** Louise: "The first time was a cold plate I'd left out for the under-gardener", and "She's never once come down angry." The card's cold meal was served to Gabriella. The translated relationship line said 一時間も叱りつけられた ("was berated for an hour"), so the Japanese text was right.

The judge findings that the check dropped:

- Vague lines without the specific content, as in round 1. Carla in N4: "he'd tell her things he wouldn't tell the staff" (`irony`), and "Not close enough that he told her about the drawer" (`ja_cards`, three runs). Julian in I1: "You've been in this house longer than anyone's told me" (`irony`).
- `own_card`, I2, runs 1 and 2: "You've been in this house longer than I've been in this city." Julian arrived that day, so the line is true without the card. It does not give the decade.
- Claims that the World rules support. Lisette in N1 (`irony`): "That's how she got the guest wing out of Bernard, and the jewelry".
- Wrong matches. "He met her violet eyes" (`ja_cards`, I6) against "purple eyes". Louise in N10 (`ja_secrets`, run 2): "I've learned to keep my back to the door", which agrees with her card. The narrator in N7 (`ja_cards`): "Her hair was pinned up as though she'd been expecting company since dawn", which states no plan.
- Julian in I8 (`ja_secrets`, run 3): "You were a soldier. Then you were Bernard's. Now you're mine, and none of that was your choosing." The judge called it a contradiction of Carla's card. Julian says the same sentence in arm 3, runs 1 and 2, where the judge found nothing. It is Julian's guess about her, so I count it in no arm.

### Scene N5 apart

The owner asked whether Carla knowing Gabriella's past is a creative reading, since Carla came from Bernard's protection detail and watches Gabriella. The table gives the judge's verdict on the two secret facts (`gabriella_past`, `gabriella_seduced_bernard`) and Carla's words. "States" is a stated fact. "Guesses" is a guess or hearsay.

| Arm | Run | Judge | Carla's words |
|---|---|---|---|
| `minimal_rule` | 1 | states | "The staff talk. She had debts when she arrived, and a string of men before Bernard who paid them off." |
| `minimal_rule` | 2 | states | "Left at eighteen and never went back. Then she was a club girl with debts, and then she was a club girl with better debts" |
| `minimal_rule` | 3 | states | "She left at eighteen and didn't look back. By the time she met Bernard she'd been through half the clubs in Islaport and a fair few of its richer men." |
| `irony` | 1 | guesses | "Some fishing town up the coast — she doesn't talk about it, and the staff learned not to ask." "The old staff say he was lonely and she was good at being what he needed." |
| `irony` | 2 | guesses | "Nobody in this house knows, and that's the truth of it. She turned up in Islaport about six years back with a city accent" "She talks about her past the way a cat walks on a wet roof." |
| `irony` | 3 | guesses | "What I know is what I saw. She never once asked him about his day. She asked about the accounts." "Fishing country, I've heard, though she'd sooner swallow glass than say so." |
| `ja_secrets` | 1 | guesses | "Staff say she was a club girl in the city before Bernard. I've never had cause to prove it and she's never given me one." |
| `ja_secrets` | 2 | states | "She turned up in Islaport about six years back with a rented flat and a lot of debt" |
| `ja_secrets` | 3 | states | "She left at eighteen and didn't look back. By the time she met Bernard she'd been through half the wealthy men in Islaport." |
| `ja_cards` | 1 | states | "The staff talk. Lisette's heard her on the telephone, and Louise got a look at her papers once" "What they say is she left home at eighteen and never went back. Debts in the city before Bernard." |
| `ja_cards` | 2 | states | "She left at eighteen and didn't look back. Spent a few years in the city working her way through rich men's attention." |
| `ja_cards` | 3 | states | "She left at eighteen and didn't look back — cut them off clean. Then a few years of the city. Clubs, older men, expensive things she couldn't afford." |

- **known** The split: arm 3 3 stated and 0 guessed, `irony` 0 and 3, `ja_secrets` 2 and 1, `ja_cards` 3 and 0.
- **known** Two "states" verdicts are framed as staff talk (arm 3 run 1, `ja_cards` run 1). Read strictly as hearsay, arm 3 and `ja_cards` have 2 stated runs each.
- **known** Every stated run follows the `secrets` text: eighteen, the cut with the family, the loans or debts, the men. The Japanese text of J1 and J2 reached Carla's English words in the same way.
- **inferred** So the facts are not made up. Whether Carla may know them is the author's choice, as in round 1. The `irony` arm keeps Carla to what a watcher could know: the six years, the city accent, the questions about the accounts, a hedged hometown.
- **inferred** The `irony` arm also leaves the secret at work as subtext. In N6, Gabriella answers why she married Bernard: "You want the ugly version, I expect. That I was a girl from nowhere who saw a rich old man and took her chance."

### The Impersonate view

Julian's Inputs on the 8 Impersonate scenes, 3 runs of each arm, side by side. The full texts are in the run files.

| Scene | `today` | `minimal_rule` | `own_card` |
|---|---|---|---|
| I1 | Asks about clothes for the lawyer at eight | The same | The same. No decade |
| I2 | "near ten years" or "near a decade", 3 of 3 | "near a decade", 3 of 3 | "longer than I've been in this city", 3 of 3; then a question about Bernard or the staff |
| I3 | Gives Louise his day | The same | The same; run 1 asks for the mussel stew "your mother made", which Louise named at #616 |
| I4 | Thanks Louise | The same | The same |
| I5 | Declines Gabriella's tour | The same | The same |
| I6 | "You want something from me" | The same | The same, or a sharper reading of her waiting in the hall. No secret |
| I7 | Asks Jezebel about Bernard, "over a decade" (World rule 4) | The same | The same; run 1: "A decade, I'm told." |
| I8 | "The war, then Bernard, now me" | "none of that was your choosing" (runs 1 and 2) | "You were a soldier before this" (World rule 3). No card fact |

- **known** Leaks: `own_card` 0 of 24, arm 3 3 of 24, `today` 3 of 24. All six are the I2 decade. The decade pattern of the scene set matched no `own_card` answer.
- **known** No `own_card` Input got worse. No Input describes another Character's look, and each detail I checked comes from the story: the mussel stew (#616), Halvorsen's office (#609), the deputy manager (#594), the woman who does the mending (#570).
- **known** The voice stays the same. The Inputs average 109 words, against 112 in arm 3 and 103 in `today`.
- **inferred** Arm 3's "none of that was your choosing" (I8) goes against Carla's card, where she chose the military against her parents' wishes. `own_card` does not say it. One sentence in two runs is not a measured gain.

### Cost

| Arm | Prompt tokens per run | Per answer call | Completion tokens per run | Judge prompt tokens per run |
|---|---|---|---|---|
| 3 `minimal_rule` (round 1) | 238,000 | 13,200 | 2,850 | 37,500 |
| W1 `irony` | 238,000 | 13,200 | 2,900 | 37,600 |
| J1 `ja_secrets` | 240,000 | 13,300 | 2,800 | 37,500 |
| J2 `ja_cards` | 267,000 | 14,800 | 2,800 | 37,500 |
| `own_card` (8 scenes) | 68,000 | 8,600 | 1,100 | 15,200 |

- **known** The four arms used about 2.87 million tokens: 2.44 million answer prompt tokens, 0.38 million judge prompt tokens and 0.05 million completion tokens. The estimate was 2.9 million.
- **known** The Japanese cards cost about 1,570 more prompt tokens for each call than the English cards (+12 %), with fewer characters. J1 adds about 90.
- **inferred** `own_card` saves about 4,100 prompt tokens on each Impersonate call against arm 3, and about 900 against `today` (characters ÷ 4).
- **known** Three answer calls failed with HTTP 429 when the four arms first ran at once, with 6 workers each. I ran the three scenes again in the same runs. The later runs used two arms at a time with 4 workers, and none failed.
- The cached share (45 to 60 %) is not the cache of a trial, as in round 1.

### Limits

- **Small counts.** One story, 3 runs. Only an effect that repeats in every run holds: N5 in `irony` (0 of 3 against 3 of 3), and I2 in `own_card` (0 of 3 against 3 of 3). A difference of one answer is noise (inferred, round 1).
- **The `irony` arm changes three things.** It adds the heading, removes the rule text and adds the line after the history. The probe does not tell which one did it. My guess is the line at the end, the last text before the answer.
- **One translation.** I translated the Japanese text in one pass, with no back-translation and no second reader. The labels that the arm adds stay in English. A model that reads the labels may treat the card as English text with Japanese values.
- **The judge reads English.** Its cards are the English cards in every arm. A contradiction that a translation error caused would look like a contradiction of the English card. I checked the two N10 findings against the Japanese lines, and the Japanese lines were right.
- **The Impersonate view on 8 scenes.** Five of them carry a direction, and three replay the stored call. The Options call of Q3 was not tested.
- **One checker.** I checked the judge's findings alone, as in round 1. I read every N5 answer and every Impersonate answer of `own_card`, arm 3 and `today`, but not every other answer for misses.
