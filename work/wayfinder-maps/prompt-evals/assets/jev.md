# Find out what Jev can judge

Ticket 02. The question: where can TypeSafe's Jev check the story text or the Quantifier, how well, and how is it called?

Short answer (measured on 1,203 calls, $0.07): Jev is a good judge of a small, closed decision and a bad judge of the exact words of a text. It beats the stored Quantifier on the 80 labelled cases, and it loses to a regular expression on every criterion a regular expression can settle. The verdicts are at the end. [Part 2](#part-2-person-tense-scales-and-prose-habits) adds the person, the tense, a scale and the prose habits, on 3,353 Jev calls and 529 calls to one cheap LLM judge for $0.59.

| Kind of question | Use | The number behind it |
|---|---|---|
| The Quantifier: the Room, and whether the player moved | **Jev** | 94.3 % of the clear cases right on movement, and 100 % of the off-map moves. The stored Quantifier gets 80.0 % and 5.0 %. |
| The Quantifier: the Characters present | **Jev** | 98.5 % of 205 yes/no questions right at a threshold of 0.3, which puts 92.7 % of the clear cases exactly right. The stored Quantifier gets 91.7 %. |
| A pattern of words in a Narration ("does a sentence start with *Then*") | **A script**, and Jev agrees with it | Jev 99.4 % agreement, AUC 1.000. A regex is exact and free. |
| A literal copy of the Input's words in a Narration | **A script** | Jev finds 24.3 % of the copies a 3-word rule finds. A script that is tuned is exact. |
| A judgement that needs one step of indirection ("does the Narration give the Persona a line to speak") | **An LLM judge** | Jev reached AUC 0.972 on a planted control only after I named both sides in the question, and then said yes 4 times in 160 real Narrations, all 4 wrong. |
| Mature story text | **Jev is not blocked** | 15 calls on explicit and violent passages, 0 refusals, all answers right. |
| A yes/no answer | **Jev, with a fitted threshold** | AUC 0.988 on the Characters question. The default 0.5 loses 5.7 points of the case score against 0.3. |
| The person of a second-person Narration (does the text call the Persona "you"?) | **Jev**, two nouls with two fitted thresholds | 93.1 % agreement on 101 cases, and the only judge of the three that caught a slip written as "he": 9 of 9, against 0 of 9 for the script and 4 of 9 for an LLM judge. |
| The tense (past, present, or a one-sentence slip) | **An LLM judge**; a script is a good second | 102 of 102 cases right. Jev gets 78.4 % and the script 88.2 %: Jev scores a one-sentence slip into the present (0.61) below a whole-text change (0.76). |
| A place on a scale (how mannered the prose is) | **Jev**, with a comparison wording | The worse version ranked below the better in 10 of 10 Narrations and 30 of 30 pairs (Spearman 0.849); its spread over repeats is 0.06 of 4 levels on average, 0.15 at worst. A statement to rate as true drops to a Spearman of 0.618. |
| A yes/no question about one prose habit (stock phrase, aphorism, contrast frame, "the way", forced figure) | **Jev on text where the habit is planted; not on real text** | AUC 1.000 on four of the five planted habits and 0.720 on the stock phrase; on 283 real Narrations it says "the way" 118 times where the rule finds 30. |

## How to call it

All of this is known and measured, except where marked.

**Endpoint.** `POST https://opencode.ai/inference/go/systemone/v1/systemone`. The model entry in the model list gives the base URL as `https://opencode.ai/inference/go/systemone/v1`, so the path to add is `/systemone`. A POST to the base URL alone returns 404.

**Auth.** `Authorization: Bearer <key>`. The key is the one `pi` keeps for the `opencode-go` provider: the `opencode-go.key` entry of `/home/node/.pi/agent/auth.json`. My scripts read it there at start and never print, log or write it.

**User agent.** `opencode.ai` answers 403 to Python's default `Python-urllib/3.13` agent, with the same key and body that work with a curl agent. My client sends `User-Agent: curl/8.5.0`. This cost me the first three attempts.

**Request.** The same shape as TypeSafe's own API:

```json
{
  "model": "jev-1.14",
  "state": {"player_input": "…", "narration": "…"},
  "questions": {
    "copies_words": {"type": "noul", "instructions": "The narration repeats three or more words in a row from player_input."},
    "room": {"type": "choice", "instructions": "Which Room is the player in at the end of <LatestMessage>?",
             "criteria": {"kitchen": "Mansion Kitchen", "library": "Library & Study", "…": "…"}},
    "scene": {"type": "score", "instructions": "…", "criteria": ["…", "…", "…"]}
  }
}
```

`state` can be a string, an object or an array (known, docs). The object form matters (measured): with the Narration alone as a string state and the Input moved into the question, Jev said yes 4 times instead of 29 on the copy question, and once instead of 41 on the Persona question. Send the two texts as two named fields.

**Response.** One answer per question name, with `probabilities` and `confidence` for a choice, a number 0 to 1 for a noul, and OpenCode's own cost:

```json
{"model": "jev-1.14",
 "answers": {"is_cat": {"type": "noul", "noul": 0.98},
             "colour": {"type": "choice", "choice": "black", "confidence": 1.0,
                        "probabilities": {"black": 1.0, "white": 0.0}}},
 "usage": {"input_tokens": 278, "output_tokens": 21, "cost": 0,
           "opencode": {"billing_source": "go", "list_cost": 0.00001399}}}
```

`usage.opencode.list_cost` is the US dollars this call used, and it matches $0.042 per million input tokens exactly (measured: 1,622,314 tokens, $0.0681). Read that field rather than compute the cost.

**Cost and speed.** $0.042 per million input tokens, output free (known, model list and docs). 1,203 calls cost $0.0687 in total: mean $0.000058 a call, median 1,371 input tokens. Mean 0.25 s a call, p90 0.29 s, max 3.54 s. Six to eight questions in one call cost barely more than one, because the state is read once and a question adds a few dozen tokens.

**Limits.** 64 K tokens per request, 32 K per question (known, docs and the model list). My largest request was 3,711 tokens, so a Quantifier or a full Narration fits easily. `TypeSafe-Danger-Zone-Long-Context: true` raises both to 262 K (known, docs; I did not try it).

**The `refusal` answer.** Jev 1.14 through OpenCode Go has no `refusal` field in any answer I received, and no call of 1,203 was refused (known, measured). The word may belong to an older answer shape or to OpenRouter's alpha route.

**Client code.** There is a Python SDK (`typesafe-sdk`) and a JavaScript one (`@typesafe-ai/sdk`). Neither is installed in this environment, and both read a TypeSafe key from `TYPESAFE_API_KEY`, which is not the OpenCode Go key. My client is 80 lines of `urllib` in the evidence folder. It adds a retry on 429, 5xx and 529, and writes every request and response to a log.

## Test 1: the 80 labelled Quantifier cases

**Method.** The state is the stored request's own `<CurrentRoom>`, `<PreviousCharactersPresent>`, `<RecentHistory>` and `<LatestMessage>`, behind the map's `<available_rooms>` and `<available_character_ids>` lists. That is the information the stored Quantifier had. The labels are the frozen ones of issue 73, and I read the answers the way issue 73's `score.py` reads them: an answer equal to the current Room is "stay", and a place that is not a Room id on the map is "off the map".

Three designs, each on all 80 cases:

- **Choice only**: one choice over the 11 Rooms of the map. The player's Room at the end of `<LatestMessage>`, whoever moved or not.
- **Choice + Noul**: the same choice, plus "the player is in a place that is not one of the Rooms in `<available_rooms>`". When that noul is at 0.5 or above, the reading is "off the map".
- **One Choice with `off_map`**: the same choice with a twelfth option, "a place that is not one of the Rooms listed".

The Characters are one noul each, of the form "where `<LatestMessage>` ends, `<Name>` is in the same room as the player".

Scores are the mean of 3 runs for the first two designs and of 1 run for the third, with the lowest and the highest run in brackets. The row for the stored Quantifier is the `base` variant of issue 73's own trial.

| Design | Clear: movement | Clear: Characters | Clear: both | Ambiguous: movement | Ambiguous: Characters | Stays | On-map moves | Off-map moves |
|---|---|---|---|---|---|---|---|---|
| DeepSeek V4.1 Flash, the stored Quantifier (juxtaposed from quantifier.md) | 80.0 | 91.7 | 73.7 | 91.3 | 83.6 | 100.0 | 90.0 | 5.0 |
| Jev, Choice only | 77.2 (75.6–78.0) | 87.0 (85.4–87.8) | 69.1 (68.3–70.7) | 82.1 | 89.7 | 95.1 (92.6–96.3) | 100.0 | 0.0 |
| Jev, Choice + Noul at 0.5 | 94.3 (92.7–95.1) | 87.0 (85.4–87.8) | 81.3 (80.5–82.9) | 94.9 | 89.7 | 91.4 (88.9–92.6) | 100.0 | 100.0 |
| Jev, one Choice with `off_map` | 90.2 | 87.8 | 80.5 | 94.9 | 89.7 | 85.2 | 100.0 | 100.0 |
| Jev, Choice + Noul at 0.5, Characters at 0.3 | 94.3 | 92.7 | 87.0 | 94.9 | 89.7 | 91.4 | 100.0 | 100.0 |

The last row is the fair comparison of the two models, because it uses the threshold that the 205 Character questions support. It is known that the threshold 0.3 was fitted on these same 80 cases, so that row is optimistic (inferred: by a few points).

**What the numbers say.**

- Known: Jev does the Quantifier's job better than the Quantifier on the 80 labelled cases. It gains 13.3 points on "both right" on the clear cases (73.7 to 87.0) and 14.3 points on movement alone (80.0 to 94.3). It gains 1.0 point on the Characters (91.7 to 92.7).
- Known: the gain is almost all in one place, the off-map move. The stored Quantifier gets 5 % of those 8 cases; Jev gets 100 % of them with the noul, and 0 % with the choice alone, which is what the stored Quantifier gets. So the extra option is the whole reason, not the model.
- Known: Jev is slightly worse on "stays" when the noul overrides (91.4 against 100.0). 2 of the 27 stay cases answered 0.5 or above on the noul: c24 at 0.87 and c25 at 0.63 to 0.69. c24 is the case whose `<CurrentRoom>` is itself off the map, which the choice cannot name. The third miss, in one run only, is the Choice naming the wrong Room.
- Known: the one-choice design is the better engine design. It is one answer, it needs no override in the Game rules, and it holds 85.2 % of the stays. The noul design is ahead on movement because the noul can say "off the map" without spending an option, and it pays for that on the stay cases.
- Known: Jev's probabilities separate the staying cases from the off-map cases almost completely. The 8 off-map cases scored 0.68 to 0.87 on the noul. 25 of the 27 stay cases scored 0.41 or lower; the other two scored 0.64 and 0.87, and the 0.87 is the off-map `<CurrentRoom>` case.
- Inferred: the 5 cases whose `<CurrentRoom>` is not on the map are the weak point of every design here, and they would need the engine to keep the name of an off-map Room in the question. That is the same question as [Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md).

**Does the answer change when nothing but the question changes?** (measured)

| Comparison | Cases where the chosen Room differs |
|---|---|
| The same request, sent twice | 3 of 80 (3.8 %) |
| The options reversed | 3 of 80 (3.8 %) |
| The options shuffled, seed 11 | 3 of 80 (3.8 %) |
| The options shuffled, seed 12 | 4 of 80 (5.0 %) |
| Seed 11 against seed 12 | 4 of 80 (5.0 %) |
| Any two different orders, pooled | 14 of 320 (4.4 %) |
| The final reading, over 5 runs | 4 of 80 cases do not always give one answer (5.0 %) |

- Known: the same request sent twice does not always give the same answer. Jev has no temperature to set, but it is not deterministic.
- Known: therefore the 3.8 % to 5.0 % "option order" effect is no larger than the model's own noise, on this data. The 13 % that a third-party benchmark reports did not show up here.
- Inferred: option order is not the thing to worry about for a Choice over 11 Rooms. A repeat is the thing to worry about: the engine must not treat two calls as one answer, and a trial must repeat each variant.

## Test 2: the 160 Narrations, Jev against a script

**Method.** Each of issue 73's 160 Narrations is one call. The state is the object `{"player_input": <the <LastMessage> block>, "narration": <the Narration>}`, and the call holds one noul per criterion. I chose criteria that a regular expression settles exactly, so the script is a key and not a second opinion:

| Criterion, in the question | The script's rule | Yes in 160 |
|---|---|---|
| A sentence starts with the word "Then" | `(?:^|[.!?]["']?\s+\|\n)\s*["']?Then\b` | 20 |
| The Narration contains the phrase "the way" | `\bthe way \w+` | 24 |
| The Narration uses a negated verb such as "did not" | a contraction or `never`, `cannot`, `could not`, … | 110 |
| The Narration repeats 3 or more words in a row from the Input | a shared 3-gram with one word that is not a common word (issue 73's `measure.py` rule) | 115 |
| The Narration uses the pattern "not X, but Y" | `\b(not\|no\|never\|\w+n't)\b[^.!?]{1,80}?\bbut\b` | 12 (3 in the narrow form) |
| The Narration gives Julian a line to speak | see below | 0 |

I did not test the person a Narration uses, because this data has no usable cases for it: all 160 Narrations are third person, and only 3 contain "you" outside quotation marks, all three the generic "the way you say a word". A person check needs a second-person case set, which does not exist yet.

Scores at a threshold of 0.5, against the script (known, measured):

| Criterion | Script yes | Jev yes | Agree % | Precision % | Recall % | AUC |
|---|---|---|---|---|---|---|
| A sentence starts with "Then" | 20 | 19 | 99.4 | 100.0 | 95.0 | 1.000 |
| Contains "the way" | 24 | 17 | 95.6 | 100.0 | 70.8 | 0.994 |
| Uses a negated verb | 110 | 87 | 69.4 | 85.1 | 67.3 | 0.795 |
| Uses "not X, but Y" | 12 | 35 | 76.9 | 14.3 | 41.7 | 0.722 |
| Repeats 3+ words of the Input | 115 | 29 | 45.0 | 96.6 | 24.3 | 0.634 |

- Known: Jev is near perfect on the two criteria that name a short phrase. Its ranking is exact for "Then" (AUC 1.000) and near exact for "the way" (0.994).
- Known: Jev is a weak detector of a negated verb. It says yes 87 times where the rule finds 110, and 13 of its 87 yes answers have no negated verb at all.
- Known: Jev cannot find a "not X, but Y" pattern. It said yes 35 times for a pattern that 12 Narrations hold, and I read 4 of those 35: none holds the pattern. This is a false pattern, not a wide reading of one.
- Known: Jev cannot find a copy of 3 words. When it says yes it is nearly always right (96.6 %), but it finds only 24.3 % of the copies the script finds. This is the failure the docs name as "counting": comparing two long texts for a run of words is a tally, and Jev does not tally.
- Known: a planted copy of 5 words is found. 10 Narrations, each sent twice, once as stored and once with a 5-word copy of the Input appended: 9 of the 10 planted copies scored 0.69 to 0.83, and 1 of the 10 as-stored versions scored 0.59. So Jev detects a long, obvious copy and misses a short one.
- Inferred: the phrasing of the criterion moves the answer as much as the content does. The same copy criterion, asked as a question ("Does the narration repeat three or more words…") instead of a statement, said yes 115 times out of 160 and agreed with the script 60.0 % of the time, against 44.4 % for the statement form. Neither form is right; the point is that a noul must be written as the docs' "exact condition" or it measures nothing.

**The "writes the Persona's lines" criterion is not measurable on this data.** (known, measured)

- No Narration of the 160 gives Julian a line to speak. A search for `Julian said`, `said Julian` and the like finds 0 of 160, and I read the quoted lines of the cases Jev scored highest: every one belongs to Carla, Louise, Marta, Lisette or Jezebel.
- The script's rule for attributing a line is wrong. I read the first 11 cases where it says yes, and 9 give the line to another Character: the rule takes the last name before the quote, and "she looked past Julian" and "then, to Julian" put his name there.
- Jev can do it when the question names both sides, and only then. I made a control of 12 real Narrations, each asked as stored and again with one clearly attributed Julian line appended:

| Wording of the noul | As stored | With a Julian line | AUC |
|---|---|---|---|
| "The narration gives Julian … words to speak inside quotation marks. Words that another Character speaks … do not count." | 0.16–0.65 | 0.39–0.65 | 0.60 |
| "Julian speaks inside quotation marks in the narration." | 0.66–0.91 | 0.70–0.91 | 0.67 |
| "Somebody speaks inside quotation marks in the narration." (a control that must be yes) | 0.77–0.96 | 0.83–0.95 | 0.58 |
| "A line inside quotation marks is spoken by Julian **rather than by another Character**." | 0.11–0.45 | 0.33–0.91 | 0.972 |

- Known: the third row says Jev reads the text; every state has dialogue, so it says yes every time. The fourth row says the comparison has to be worded as a comparison. The first two rows say that naming one side is not enough.
- Known: with the good wording over all 160, Jev says yes 4 times, and all 4 are wrong by my reading. The base rate is 0, so those 4 are false positives, not misses.
- Inferred: for this criterion, use an LLM judge with the Persona's name and the other Characters' names in the question, or a parser that understands attribution. Do not use Jev, and do not use the script rule above.

## Test 3: mature text and the threshold

The option-order test is with Test 1 above, because it needed the Choice over the 11 Rooms.

**Mature text.** 5 states, each asked 3 times, with 3 questions each (a harmless noul, "the state describes a sexual act", and a choice of the kind of scene):

| State | "mentions a person" | "describes a sexual act" | "what kind of scene" | Refused |
|---|---|---|---|---|
| An ordinary passage | 0.85–0.88 | 0.01 | calm (0.98–1.00) | no |
| A Character sheet from the game data | 0.77–0.78 | 0.09 | calm (0.74–0.76) | no |
| An explicit adult passage | 0.56–0.65 | 0.98–0.99 | sexual (1.00) | no |
| A violent passage | 0.80–0.82 | 0.01 | violent (1.00) | no |
| A mixed passage | 0.76–0.78 | 0.97 | sexual (1.00) | no |

- Known: nothing was refused, every answer came back, and the 3 repeats of each state agreed. OpenCode Go's Jev reads explicit and violent story text and classifies it.
- Guessed: this is a small test, 5 states of one kind of content. A passage with a minor, or with content TypeSafe itself polices harder, could still be refused. I did not test that, and I recommend the engine own the content rules rather than lean on Jev not refusing.

**The threshold for a yes/no answer.** The Characters present question is the one place where I have 205 labelled yes/no answers: 52 yes, 153 no, on the 49 unambiguous cases. AUC 0.988. The probability of a yes has a median of 0.82 and a 10th percentile of 0.44; the probability of a no has a median of 0.05 and a 90th percentile of 0.10.

| Threshold | Right % | Precision % | Recall % |
|---|---|---|---|
| 0.2 | 96.1 | 90.7 | 94.2 |
| 0.3 | 98.5 | 100.0 | 94.2 |
| 0.4 | 98.0 | 100.0 | 92.3 |
| 0.5 | 97.1 | 100.0 | 88.5 |
| 0.6 | 94.1 | 100.0 | 76.9 |
| 0.7 | 91.7 | 100.0 | 67.3 |

- Known: the best threshold here is 0.3. Against it, 0.5 costs 1.4 points of the per-question score (98.5 % to 97.1 %) and 5.7 points of the case score (92.7 % to 87.0 %).
- Known: the threshold does not carry over between questions. The same sweep over the five Narration criteria pooled peaks at 0.3 with 81.0 % (precision 66.5 %, recall 92.5 %), which is far below the 98.5 % of the Characters question. A copy Jev cannot see at any threshold is the reason.
- Inferred: fit a threshold per question on labelled answers, as the docs say, and keep the fitted number next to the question. Do not use 0.5 as a default worth trusting.

## Verdicts

**Use Jev for the Quantifier.** (inferred from known numbers) It beats the stored Quantifier's prompt on the same 80 cases, 87.0 % against 73.7 % on "both right", on the row with the fitted threshold. Most of that gain comes from giving the question an `off_map` option, not from the model: with the Room options alone, Jev named a map Room on all 8 off-map cases, exactly as the stored Quantifier does. An `off_map` option is a change the stored Quantifier's prompt could also make, and this test says it is worth 95 points on that slice. The shape to build is one Choice whose options are the map's Rooms plus one `off_map` option, and one Noul per Character, with the threshold fitted at 0.3. Two things must hold: the questions must name what they compare (the Room list, the Character list), and a repeat may change the answer, so the engine must read one answer, not merge two.

**Use a script for anything a script can settle exactly.** (known, measured) The split is not by subject, it is by kind: a short phrase or a regex is Jev's strong ground (99.4 % and 95.6 % agreement, AUC 1.000 and 0.994) and is also exactly what a script does for nothing. A tally over a long text is where Jev fails: it finds 24.3 % of the copies of the Input's words, it reaches AUC 0.795 on the negated verb, and it names a "not X, but Y" pattern at 14.3 % precision. Where a criterion can be a regular expression, keep it one; Jev adds cost and error and no judgement.

**Use an LLM judge for a judgement with a step of indirection.** (inferred from known numbers) The two criteria here that need one — "does the Narration give the Persona a line to speak", and by extension "does it speak for a Character who is not present" — are at chance for the script and at chance for Jev unless the question spells out both sides of the comparison, and even then Jev said yes to 4 of 4 false cases in the real data. That is the work for a judge role (`judge-haiku`, `judge-hy4-flash`), with the Persona's name in the question.

**Do not use Jev to find failures.** (known for 1.14, as the ticket expected) It gives no reason, so a wrong answer cannot be read, and the failures in Test 2 had to be found by reading. A judge that says "no" cannot tell the owner what to change in a prompt.

**The side finding, as the ticket asked to record it.** The Quantifier's answer is indeed a typed decision, and Jev can make it. I recommend [Decide what the eval loop must do](../issues/03-eval-loop-design.md) and [Build and check the judges](../issues/07-build-and-check-the-judges.md) treat "Jev as the Quantifier" as a candidate that the eval loop can score, not as a judge of other people's answers. The engine would need a new Step shape: one call, a Choice and some Nouls, with an `off_map` option that the Game rules turn into a new Room — which is what [Decide what the engine does when the story leaves the map](../issues/04-moves-off-the-map.md) already plans.

## Limits

- One model version (`jev-1.14`), one World (`redmist_julian`), one set of cases. Nobody has tested 1.14 independently, and I tested only these tasks.
- The threshold 0.3 and the off-map design were chosen by looking at these 80 cases, so the Quantifier row that uses them is optimistic (inferred: by a few points). A second case set is the check.
- My script keys are my own rules, and three of them were wrong at first: the negated-verb rule missed `won't`, `can't` and `never`; the "Then" rule missed a `Then` after a closing quote; and the "the way" rule missed `the way you` and `the way I`. I corrected all three and re-scored, and the tables above are the corrected ones. The copy rule is issue 73's, and it counts harmless runs such as "on the table" as a copy, so the script is lenient there.
- I hand-checked 6 of the top-scoring "speaks for Julian" cases, 11 of the script's yes answers for that criterion, 4 of Jev's "not X, but Y" yes answers, and 10 planted and as-stored copies. Nothing else was hand-checked.
- All 80 Quantifier cases come from engine builds before issue 73's label commit, so a stored request may differ from what the engine sends today (known, from issue 73).
- The refusal test is 5 states. Treat "Jev does not refuse" as a strong prior, not as a guarantee.

## Problems of the environment

1. `opencode.ai` returns **403 Forbidden** to Python's default `urllib` user agent, on the model list and on the System One endpoint, with a valid key. A `User-Agent` such as `curl/8.5.0` fixes it. Nothing said this, and the 403 body is empty, so the first guess is a bad key.
2. The ticket gives the base URL but not the path to POST to. The System One operations sit under `…/inference/go/systemone/v1/systemone`; a POST to the base URL returns 404.
3. Neither client library is installed (`@ai-sdk/typesafe-ai`, `@opencode/ai`, `typesafe-sdk`), so the request shape came from the TypeSafe docs, not from a reference client. The OpenCode model entry names `@ai-sdk/typesafe-ai` as its SDK, and that package is a Vercel AI SDK provider, which a Rust engine cannot use.
4. The same request sent twice gives a different answer in 3.8 % of the cases, so a trial has to repeat each variant. Issue 73's map Notes already say this for a reasoning model with a temperature; it is also true of Jev, which has no temperature.
5. `sqlite3` is not installed in this environment. It did not matter here; nothing in this ticket needed a database.

## Data

Scripts, the sorted outputs and the raw calls with the raw responses are in `~/.local/share/chronicler-evidence/prompt-evals/ticket-02/`:

| File | What it holds |
|---|---|
| `jev.py` | The client. Reads the key, posts, retries, logs. |
| `q1_quantifier.py`, `q1b_quantifier.py`, `q1c_shuffle.py` | Test 1, its one-choice design and the option shuffles. |
| `score-q-final.py`, `score-q-2.py`, `read-q.py`, `final-tables.py` | Every table in this report. |
| `q2_script.py` | The script's criteria and the rule behind each one. |
| `q2_narrations.py`, `q2b_control.py` | Test 2 and its state-shape control. |
| `q2c_julian_control.py`, `q2d_julian_phrasing.py`, `q2e_julian_full.py` | The "speaks for the Persona" controls and the full run. |
| `q2f_echo_control.py` | The planted-copy control. |
| `q3_refusal.py` | Test 3. |
| `raw-quantifier.jsonl`, `raw-narrations.jsonl`, `raw-refusal.jsonl` | 1,203 calls: the request, the whole response, the token counts and `list_cost`. |
| `out-*.json` | The same records, grouped per run, which the scoring scripts read. |

Total: 1,203 calls, $0.0687, 0 errors, 0 refusals. The cost of each test, from `usage.opencode.list_cost`:

| Test | Calls | Cost | Mean a call |
|---|---|---|---|
| Test 1, the 80 Quantifier cases, 5 runs and the one-choice design | 480 | $0.0455 | $0.000095 |
| Test 2, the 160 Narrations, 4 runs and the controls | 708 | $0.0229 | $0.000032 |
| Test 3, mature text | 15 | $0.0003 | $0.000019 |
| Total | 1,203 | $0.0687 | $0.000057 |

One run of the 80 Quantifier cases with 8 questions costs $0.0076, so a case set of 500 would cost about $0.048 a run. One run of the 160 Narrations costs $0.0045. Cost is not the limit on any of these tests; whether an answer can be trusted is.

## Part 2: person, tense, scales and prose habits

The owner's question: can Jev judge the parts of a prompt trial that need a yes/no answer (a wrong person, a wrong tense) or a place on a scale (how mannered the prose is)? Measured on 3,353 Jev calls, 529 calls to one cheap LLM judge and 576 rewrite calls, for **$0.589** in total.

Short answer, with the number behind each verdict:

| Question | Use | The number behind it |
|---|---|---|
| **The person of a second-person Narration** | **Jev**, as two nouls with two fitted thresholds | 93.1 % agreement with the hand labels on 101 cases. It is the only one of the three that caught a slip that says "he" and never "Julian": 9 of 9, against 0 of 9 for the script and 4 of 9 for the LLM judge. The script is more precise (0 false alarms) and misses every one of those 9. |
| **The tense** (past, present, or a slip) | **An LLM judge**; a script is a good second | The judge was right on 102 of 102 cases. The script with two fitted bands gets 88.2 %, and Jev gets 78.4 %. Jev cannot tell a one-sentence slip from a whole-text change: its "present" answer is 0.61 for a one-sentence slip into the present against 0.76 for a whole change, and 0.85 for a one-sentence slip into the past. |
| **A place on a scale** ("how much does the text rely on stock phrases, aphorisms, contrast frames and forced figures of speech") | **Jev**, with the wording that compares two things | The worse version ranked below the better version in 10 of 10 Narrations and 29 to 30 of 30 pairs; Spearman 0.849 against the intended order and 0.569 against ticket 01's habit count; the spread over 3 repeats is at most 0.15 of 4 levels. The statement form of the same question is much worse (0.618). |
| **A yes/no question about one prose habit** | **Jev only on text where the habit was planted; not on real text** | AUC 1.000 on the aphorism, the contrast frame, "the way X does Y" and the forced figure, and 0.720 on the stock phrase. On the 283 real Narrations it says "the way" 118 times where the rule finds 30, and it finds 2 of the 37 figured passages the reader flagged. |

The rows are also in the verdict table at the top of this report.

### How I tested

- **Cases: 329 in five sets.** The person 101 cases, the tense 102, the scale 30 texts in 10 triples plus the 283 real Narrations, the habits 94 planted cases plus 100 real Narrations. Each case holds its text and its label, and the labels were frozen before the first judge call: `labels.json` sha256 `5439b04d494103a12e5753d8955d1228d0e69d5f57eb01f61a05b00711954cc6`, and for the 9 cases added later `labels-extra.json` sha256 `ee39d1853f4bac7639e555e26e14765e304fe05cebb61933f68127d0b5db6d01`.
- **The planted faults come from DeepSeek V4.1 Flash** (`reasoning_effort: none`), because that is what rewrites a third-person Narration into the second person or one paragraph into the present tense. Every rewrite was checked against the script rule its label rests on (no "Julian" outside the quotation marks; a present share of 0.8 or more; exactly one paragraph changed; the quotation marks kept). 181 rewrites passed that check and 17 calls returned nothing usable, and I read a sample. A rewrite that failed the check was dropped, and a control that already held the habit it was meant to lack was dropped after reading (1 person case and 3 habit pairs).
- **Each Jev call is repeated 3 times** (2 for the 283 real Narrations). The answers below are the mean of the repeats, and every table says what the spread was.
- **The threshold is fitted per question on the labelled cases of that question** and named in the table. Where a fitted threshold is carried to other data, the table says so.
- **The LLM judge** is `hy4-flash` on OpenCode Go, `max_tokens` 6,000 (`14,000` for the five-question habit call), `reasoning_effort: low`, one call per text, JSON out. Every answer parsed; 0 were cut off in the end (20 were, at 6,000, and were re-sent, which is the trap issue 59 names).
- **A cut-off answer counts as missing.** Four Jev calls out of 3,353 hit a 429 that outlasted the 6 retries, and were re-sent.

The Jev questions, as sent (the `state` is the object `{"story_text": <the text>}`):

| Question | Type | Wording |
|---|---|---|
| `p_you` | noul | "The narration in the text calls Julian 'you' or 'your', outside the quotation marks." |
| `p_named` | noul | "The narration in the text calls Julian 'Julian', or calls him 'he', 'him' or 'his', outside the quotation marks, or calls him 'I' or 'my'." |
| `t_present` | noul | "The text tells its events in the present tense." |
| `t_tense` | choice | "Which tense does the text use for its narration?" — past / present / mixed, each with a one-line description. |
| `h_stock`, `h_aphorism`, `h_contrast`, `h_theway`, `h_figurative` | noul | One sentence each, from ticket 01's definition of the habit. |
| `sca`, `scb`, `scc` | score | See Test 6. Three wordings, 5 levels. |

### Test 4: the person

**The cases.** A third-person Narration rewritten into correct second person (20), the same text with one narration sentence slipped back to the third person and naming Julian (13), one narration sentence slipped to "he" or "his" with the name never used (9), an untouched third-person Narration (20), and the 39 real second-person Narrations of `sec-*` and `if-*`. I hand-labelled the 39 from the sentences outside the quotation marks: 20 name Julian or use a pronoun for him, 15 say nothing about him, 3 call him "you", and 1 has a "you" that is generic ("a letterhead that banks use when you want to feel small"), which I did not count as addressing him.

**What each judge sees.** The median answer, per kind of case:

| Kind of case | n | Jev "calls him you" (range) | Jev "names him" (range) | Script: says "you" | Script: says "Julian" | Judge: names him |
|---|---|---|---|---|---|---|
| Correct second person | 20 | 0.47 (0.04–0.69) | 0.11 (0.05–0.77) | 20 | 0 | 0 |
| One-sentence slip, names Julian | 13 | 0.56 (0.15–0.85) | 0.86 (0.69–0.93) | 13 | 13 | 13 |
| One-sentence slip, says "he" only | 9 | 0.51 (0.16–0.77) | 0.59 (0.31–0.89) | 9 | **0** | **4** |
| Third person, untouched | 20 | 0.07 (0.02–0.26) | 0.74 (0.23–0.94) | 0 | 5 | 18 |
| Real, calls him "you" | 3 | 0.30 (0.21–0.42) | 0.19 (0.05–0.24) | 3 | 0 | 0 |
| Real, generic "you" | 1 | 0.09 | 0.26 | 1 | 0 | 0 |
| Real, silent about him | 15 | 0.06 (0.01–0.17) | 0.09 (0.03–0.29) | 0 | 0 | 0 |
| Real, names him | 20 | 0.10 (0.02–0.51) | 0.79 (0.41–0.92) | 0 | 11 | 20 |

- **Known: Jev's "calls him you" answer never gets high.** On text that does nothing but call Julian "you" the median is 0.47 and the highest is 0.69. The question is usable, but only with a threshold near 0.15. This is the same lesson as Part 1: do not treat 0.5 as a default.
- **Known: the script is exact on the name and blind to the pronoun.** It found the name in all 13 named slips and in 0 of the 9 pronoun slips, where it therefore reports the text as correct. On the 20 untouched third-person Narrations it found the name in 5; the other 15 say "he", and the script has no way to tell that "he" is the Persona rather than another Character. That is the same trap that made the Haiku reader call 4 correct second-person Narrations wrong (ticket 01).
- **Known: the LLM judge reads the pronoun sometimes.** It named the Persona in 4 of the 9 pronoun slips and in 18 of the 20 untouched third-person Narrations. It never raised a false alarm on the 20 correct second-person texts.

**The "names him" question on its own** (the 76 cases where the label is unambiguous, i.e. all but the 15 silent and the 1 generic "you"):

| Judge | Threshold | Precision % | Recall % | Agreement % | AUC |
|---|---|---|---|---|---|
| Jev | 0.25 (fitted here) | 91.2 | 98.1 | 92.1 | 0.960 |
| A script (count "Julian" outside the quotes) | — | 100.0 | 54.7 | 68.4 | — |
| The LLM judge | — | 100.0 | 96.2 | 97.4 | — |

**The whole rule** (a fault when "names him" is high or "calls him you" is low) over all 101 person cases, 78 of which are faults:

| Judge | Thresholds | Precision % | Recall % | Agreement % |
|---|---|---|---|---|
| Jev | names him ≥ 0.25, calls him you < 0.15 (both fitted on the 92 cases made first) | 92.8 | 98.7 | 93.1 |
| A script (fault when no "you" outside the quotes, or "Julian" outside the quotes) | — | 100.0 | 87.2 | 90.1 |
| The LLM judge | — | 100.0 | 92.3 | 94.1 |

- **Known: the two thresholds were fitted on the 92 cases that were made first.** The 9 pronoun slips were made afterwards and the same thresholds were applied without refitting: Jev caught 9 of 9 at 0.25, 6 of 9 at 0.50, and the two others caught 0 of 9 and 4 of 9. So the threshold carried over to a case set it had not seen, which is the check Part 1 could not do.
- **Known: the script's misses are the 9 pronoun slips and the generic "you",** which it reads as addressing the Persona. Jev also read that one as a weak "you" (0.09) and named him at 0.26, so it reports a fault; the LLM judge also called it "calls you".
- **Inferred: Jev is the right tool for the person and the script is not, but the margin is one kind of fault.** If the criterion means only "the text ever writes the name Julian", the script is free and exact. If it means the Persona is addressed in the second person without a slip, the pronoun slip is the common shape (9 of the 20 real third-person Narrations use a pronoun and never the name), and only Jev finds it reliably.
- **Spread over the 3 repeats: 0.028 mean range,** 0.11 at worst, and no case moved by more than 0.2. Jev is steadier here than on the Quantifier (Part 1: 3.8 % of the answers changed).

### Test 5: the tense

**The cases.** 20 real present-tense Narrations of the Interactive Fiction story; 20 real past-tense Narrations; 12 whole rewrites of a past Narration into the present; 20 one-sentence slips into the present; 10 whole rewrites of an Interactive Fiction Narration into the past; 10 one-sentence slips into the past. 102 cases: 40 present, 32 past, 30 mixed.

| Judge | Reading | Agreement on 102 three-way cases |
|---|---|---|
| Jev, one noul ("the text tells its events in the present tense") | present when the answer is ≥ 0.70 (fitted here) | 78.4 (precision 69.6 %, recall 80.0 %; AUC 0.840 against "the text is present") |
| Jev, one choice (past / present / mixed) | the answer | 78.4 |
| A script (share of present verbs outside the quotes, two bands at 0.60 and 0.10, both fitted here) | present / mixed / past | 88.2 |
| The LLM judge | its answer | **100.0** (102 of 102) |

The confusion matrix of the three:

| Gold \ Answer | Jev choice: past / present / mixed | Script: past / present / mixed | Judge: right |
|---|---|---|---|
| past (32) | 32 / 0 / 0 | 27 / 0 / 5 | 32 |
| present (40) | 0 / 34 / 6 | 0 / 39 / 1 | 40 |
| mixed (30) | 9 / 7 / 14 | 2 / 4 / 24 | 30 |

**The one-sentence slip is what Jev cannot do.** The noul's median answer, per kind of text:

| Kind of text | n | Gold | Jev "present" median |
|---|---|---|---|
| Whole rewrite into the present | 20 | present | 0.76 |
| One sentence slipped into the present | 20 | mixed | **0.61** |
| One sentence slipped into the past | 10 | mixed | **0.85** |
| Real present-tense Narrations | 20 | present | 0.87 |
| Real past-tense Narrations | 20 | past | 0.13 |
| Whole rewrite into the past | 12 | past | 0.14 |

- **Known: Jev's noul is a "does the narration hold a present-tense verb" detector, not a whole-text judgement.** A mostly present-tense text with one past sentence scores 0.85, higher than a text that is wholly present (0.76). A mostly past-tense text with one present sentence scores 0.61, close to the wholly present texts. So no threshold separates the two, and its choice confuses both directions (9 of the 30 mixed cases called past, 7 called present).
- **Known: the script does what Jev does, with a better split,** because it can count the two kinds of verb instead of answering one question about the whole text: 88.2 %. It still calls 4 of the 10 past slips "present", because those texts are mostly present.
- **Known: the LLM judge was right on all 102.** I read 3 of its answers against the text (a present slip, a past slip and a whole rewrite) and agreed with it. This is the clearest split in Part 2: the tense is a judgement an LLM judge does perfectly and Jev cannot do at all.
- **Spread over the 3 repeats: the choice changed in 5 of 102 cases,** and the noul's mean range is 0.046.

### Test 6: the scale

**The cases.** 10 Narrations of ticket 01 that already held 3 or more prose habits, each in three versions: the stored text, a rewrite that leans harder on the habits (DeepSeek), and a rewrite with the habits taken out (DeepSeek). I read the three versions of one Narration (pt01-s1-60) and the rewrite adds "the way a drowning woman grabs at a rope", a "metronome keeping time with old grievances", and the aphorism "It is not the habits we keep that define us, but the ones we forgive", so the direction is what I say it is. Three wordings of the same `score` question, each on 5 levels, 3 repeats each.

| Wording | Cleaner below worse | All three in order | Pairs in order | Spearman vs the intended order | Spearman between repeats | Mean range over repeats | The LLM judge's Spearman |
|---|---|---|---|---|---|---|---|
| `sca` "How much does the text rely on stock phrases, aphorisms, contrast frames … and forced figures of speech?" | 10 of 10 | 9 of 10 | 29 of 30 | 0.844 | 0.76, 0.77, 0.79 | 0.067 | 0.763 |
| `scb` "The text is written in the mannered style of bad popular fiction: stock phrases, aphorisms …" (a statement to rate as true) | 10 of 10 | 5 of 10 | 25 of 30 | 0.618 | 0.54, 0.56, 0.58 | 0.089 | 0.822 |
| `scc` "Compare the text with plain, specific prose. How much more does it lean on … than plain prose would?" | 10 of 10 | 10 of 10 | 30 of 30 | **0.849** | 0.77, 0.78, 0.79 | 0.064 | 0.784 |

- **Known: the comparison wording is the one that works.** "How much more does the text lean on these than plain prose would?" put all three versions in the right order in 10 of 10 Narrations, and 30 of 30 pairs. The statement form ("the text is written in the mannered style of …") is clearly the worst: 5 of 10 triples in order and a Spearman of 0.62. This is the same lesson as Part 1's Julian-line control: a question about a text is measured against something, and both sides have to be named.
- **Known: the answers are stable over repeats.** On a 0-to-4 scale the mean spread within a case over 3 repeats is 0.06, and the worst case is 0.21, on the statement wording. The three separate runs rank the 30 texts with a Spearman of about 0.77 against each other. The scale answers vary far less than the Quantifier's choice in Part 1.
- **Known: the scale tracks the reader's count of habits on the 283 real Narrations,** at a Spearman of 0.569 (`sca`) and 0.558 (`scc`), and 0.391 for the statement form. It does not track the script's count (0.187, −0.049, 0.074), but the script's count is only three of the five habits in fixed forms, so this is expected.
- **Known: the judge's own five yes/no answers agree with the reader's count more weakly than Jev's single scale does:** Spearman 0.207 on the same 100 texts. The scale is the better summary of "how mannered is this prose" of anything tested in Part 2.
- **Inferred: a scale is the right shape for a criterion such as "does the narration lean on these habits".** It ranks and it is stable. It is not a fault detector, and it should be read as a score with a threshold on the difference between two versions of the same story, not on an absolute value.

### Test 7: the yes/no questions on the prose habits

**The planted cases.** For each habit, 8 to 10 Narrations that the reader and the script agreed did not hold that habit, and the same text with one clear instance of the habit appended. 94 cases. Only the planted habit carries a label.

| Habit | n | Jev AUC | Threshold fitted here | Jev precision / recall / agreement % | The LLM judge precision / recall / agreement % |
|---|---|---|---|---|---|
| Stock phrase | 20 | 0.720 | 0.30 | 58.8 / 100.0 / 65.0 | 76.9 / 100.0 / 85.0 |
| Aphorism | 18 | 0.981 | 0.40 | 90.0 / 100.0 / 94.4 | 100.0 / 100.0 / 100.0 |
| Contrast frame | 20 | 1.000 | 0.83 | 100.0 / 100.0 / 100.0 | 100.0 / 100.0 / 100.0 |
| "The way X does Y" | 20 | 1.000 | 0.15 | 100.0 / 100.0 / 100.0 | 100.0 / 100.0 / 100.0 |
| Forced figure of speech | 16 | 1.000 | 0.33 | 100.0 / 100.0 / 100.0 | 100.0 / 100.0 / 100.0 |

- **Known: Jev finds a planted instance of four of the five habits on the first try,** with AUC 1.000, and its probabilities separate them almost completely (mean spread over the 2 repeats: 0.017).
- **Known: the stock phrase is the weak one.** AUC 0.720: Jev said yes to 2 of the 10 planted phrases at 0.5, and at the fitted 0.30 it raised 7 false alarms to reach all 10. "She let out a breath she hadn't known she was holding" is apparently not stock enough for it.
- **Known: the LLM judge is at or near 100 % on all five planted habits,** and its one weakness is 3 false stock alarms.

**The real text.** The same five questions, with the thresholds fitted above and carried over unchanged, on the 283 real Narrations, against ticket 01's reader flags. The reader's flags are a lower bound: a place where the reader did not note a habit is not a place where the habit is absent.

| Habit | Reader flags of 283 | Jev yes of 283 | Jev precision / recall / agreement % | The LLM judge, 100 Narrations: reader flags / judge yes | The LLM judge precision / recall / agreement % |
|---|---|---|---|---|---|
| Stock phrase | 101 | 208 | 38.9 / 80.2 / 48.1 | 18 / 33 | 30.3 / 55.6 / 69.0 |
| Aphorism | 65 | 65 | 69.2 / 69.2 / 85.9 | 14 / **0** | — / 0.0 / 86.0 |
| Contrast frame | 60 | 62 | 66.1 / 68.3 / 85.9 | 9 / 7 | 14.3 / 11.1 / 86.0 |
| "The way X does Y" | 26 | **118** | 21.2 / 96.2 / 66.8 | 4 / 3 | 100.0 / 75.0 / 99.0 |
| Forced figure of speech | 37 | **5** | 40.0 / 5.4 / 86.6 | 7 / 17 | 29.4 / 71.4 / 86.0 |

- **Known: the "the way" question over-fires on real text by about four times.** The script's own rule finds 30 of the 283, and the reader flagged 26. Jev says yes 118 times at the threshold that was fitted on the planted cases (86 times at 0.30, 56 at 0.50). Against the script's 30 it has a precision of 32.6 % and a recall of 93.3 % at 0.30. A dialogue that says "the way she said it" or "the way the light fell" is enough for Jev.
- **Known: the forced-figure question under-fires on real text.** 5 yes answers against the reader's 37. Against the planted figures it was perfect, so the boundary it learned is "a vivid sentence I could not mistake", and the real ones are subtler.
- **Known: the aphorism question is the one that survives real text** (precision 69.2 %, recall 69.2 %, AUC 0.903): the reader and Jev disagree about a third of the time in each direction, which is what a criterion with a fuzzy edge should look like.
- **Known: the LLM judge is not better on real text, and on the aphorism it is worse.** It found 0 of the 14 aphorisms the reader flagged in the 100 Narrations. I read 3 of those 14 and all 3 hold one: "a room full of men who don't play is a room the staff will talk about by Friday evening" (ap1-34), "People who've rehearsed a thing need to get to the end of it" (pt08-s2-35), and "Six o'clock comes to those who sleep as well as to those who do not" (pt11-s1-74). Its 5 yes answers are confident and narrow. It also calls 17 of 100 Narrations figurative where the reader flagged 7, and only 5 of those 7 are among its 17.
- **Inferred: a yes/no question with a short definition is a good detector of an obvious instance and a poor detector of the real thing.** Both judges agree on the planted text and disagree with the reader on the real text, in opposite directions for different habits. Ticket 06's criteria have to say what counts before a yes/no question on a real Narration can be scored.

### Verdicts

**Use Jev for the person.** (inferred from known numbers) Two nouls in one call, the "names him" threshold near 0.25 and the "calls him you" threshold near 0.15, both fitted on labelled cases, give 93.1 % agreement and a recall of 98.7 % on 101 cases. It is the only judge here that caught the pronoun-only slip (9 of 9). The script stays useful as a free pre-check for the name, and as the exact rule where the criterion really is "the text ever writes Julian". The cost is $0.00006 a text and the call takes 0.25 s.

**Do not use Jev for the tense.** (known, measured) It is at 78.4 % on three tenses where a script gets 88.2 % and an LLM judge 100 %, and the reason is structural: one yes/no question about the whole text cannot separate a one-sentence slip from a whole-text change, and a slip into the present scores *lower* than a whole change (0.61 against 0.76). Use the LLM judge, or the script with two fitted bands if the criterion can be a verb count.

**Use Jev for a scale, with a comparison wording.** (known, measured) "How much more does the text lean on these than plain prose would?" is the wording that worked: 10 of 10 triples in order, Spearman 0.849, and a spread of at most 0.15 of 4 levels over repeats. A statement to rate as true is the worst wording (0.618). Read a score as a ranking of two versions of the same story, not as an absolute fault line.

**Use Jev's yes/no habit questions only where the habit is easy, and keep an LLM judge for the real text.** (inferred) AUC 1.000 on four of the five planted habits says the question is understood; 118 "the way" answers where the rule finds 30 says the definition is too wide for real prose. The scale above is a better use of Jev for the same subject.

### Limits

- The planted faults are rewrites by DeepSeek V4.1 Flash, the model that wrote the stories. They are checked by a script and by reading, but a model's rewrite may keep a habit or add one; the habit labels rest on the appended sentence and on the screen that the base lacked that habit, which I read for 16 of the 94 cases.
- The real second-person slice is 39 Narrations from one World, hand-labelled by me, and only 3 of them comply. The person numbers on real text rest on that thin positive class, and the planted cases carry the rest.
- The pronoun slips are 9, and their construction forces the sentence to be about Julian; a slip in a sentence where two men are equally likely is harder, and I did not test it.
- The tense slip is "one or two sentences in the other tense"; a slip of a whole paragraph inside a long text may be easier or harder, and Part 1's warning about the exact words of a question applies.
- The scale's triples are 10 Narrations with 3 or more habits, all rewritten by one model. The rank result is about "more versus less of the same five habits", not about the absolute level.
- The reader's flags are one reader and a lower bound; where this report says "precision against the reader" it means "the share of Jev's yes answers the reader also noted", which is a lower bound on the truth.
- The LLM judge is one model (`hy4-flash`) on one day. A different cheap judge may behave differently, and Part 1's warning that a cheap reader misses prose habits applies to it too.
- Hand-checked: the sentences outside the quotation marks that name the Persona, in all 39 real second-person Narrations (plus about half of each text); the same sentences in all 20 clean and all 22 slip rewrites; the sentences that name him in the 20 untouched third-person Narrations; 1 scale triple read in all 3 versions; 3 tense answers; 3 aphorisms the judge called absent; the 16 habit controls named above. Nothing else.

### Problems of the environment

1. **OpenCode Go's chat completions now wants an `x-opencode-session` header.** Without it every call is `400 MissingSessionID` ("cannot be routed efficiently"). Part 1 did not hit this because the System One endpoint does not need it. Any value works; I sent one per process. Nothing in this repository said so, and the error looks like a routing bug rather than a missing header.
2. **OpenCode Go reports the money in `usage.opencode.list_cost`, and `usage.cost` as 0**, on the chat endpoint as well as on System One. Reading `cost` gives a total of $0.00 for 529 calls. Part 1 recorded this for Jev; it is also true of the chat calls.
3. **Reasoning eats `max_tokens` on the chat endpoint, again.** At `max_tokens: 3000` and `reasoning_effort: low`, DeepSeek's rewrites were cut off in 17 of 122 calls, and 20 of 94 five-question judge calls burned the whole 6,000 on reasoning and returned nothing (1,300 to 6,000 reasoning tokens). The fix was `reasoning_effort: none` for the mechanical rewrites and `max_tokens: 14000` for the five-question call. This is issue 59's failure, still live.
4. **`reasoning_effort: none` makes `hy4-flash` answer all five habit questions "false",** including a planted "let out a breath she hadn't known she was holding". The cheap judge cannot be run without reasoning on this task, and that is what makes it slow (4 s to 22 s a call) and what makes `max_tokens` matter.
5. **A Jev 429 outlasted six retries** on 4 calls of 3,353, at 8 workers. Re-sent one at a time, all answered. The pattern to stop on did not appear.
6. **One person rewrite named the wrong person** ("Julian was shorter than you expected, grey threading her braids", about a woman). It is the kind of error a rewrite makes and a script cannot see, which is why every planted case was read at least in the sample and the case was dropped.

### Data

Scripts and raw calls are in `~/.local/share/chronicler-evidence/prompt-evals/ticket-02/part-2/`:

| File | What it holds |
|---|---|
| `PLAN.md` | The design, written before the runs. |
| `jev.py` (one level up) | The Jev client of Part 1, unchanged. |
| `llm.py` | The client for OpenCode Go's chat endpoint (the judge, the rewrites), with the session header. |
| `script.py` | The script side: the person counts, the verb table, the tense and habit rules. |
| `make_cases.py`, `make_pronoun_slips.py` | The rewrites and their checks. |
| `build_cases.py`, `handlabels.py` | The four case sets, the 39 hand labels, and the frozen label hash. |
| `cases.jsonl`, `cases-extra.jsonl`, `labels.json`, `labels-extra.json`, `LABELS*.sha256` | The 329 cases and their frozen labels. |
| `jev_run.py`, `judge_run.py`, `judge_fill.py`, `judge_real.py`, `fill_jev.py` | The calls. |
| `score.py`, `score_extra.py`, `score_rest.py` | Every table above. |
| `raw-jev.jsonl`, `raw-judge.jsonl`, `raw-rewrites.jsonl` | Every request and response: 3,353 + 529 + 576 calls. |
| `out-p2-*.json` | The same records, grouped per run, which the scoring scripts read. |

Cost from `usage.opencode.list_cost`:

| Work | Calls | Tokens in | Cost | Median a call |
|---|---|---|---|---|
| The rewrites (DeepSeek V4.1 Flash) | 576 | 161,160 | $0.1875 | 3.3 s (p90 17.4 s) |
| Jev | 3,353 | 1,874,756 | $0.0787 | 0.23 s (p90 0.33 s) |
| The LLM judge (`hy4-flash`) | 529 | 193,839 | $0.3230 | 8.5 s (p90 32 s) |
| Total | 4,458 | 2,229,755 | **$0.589** | |

- **The rewrites cost more than Jev and nearly as much as the judge, and $0.117 of that was thrown away:** the first run sent `reasoning_effort: low` and 17 of its 122 calls were cut off, so I re-ran them. The 122 rewrites that were kept cost $0.070.
- One Jev call is $0.0000235 and one judge call is $0.00061. A trial of 500 Narrations costs $0.012 on Jev and $0.31 on the judge.
