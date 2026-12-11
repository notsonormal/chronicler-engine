# Find out what Jev can judge

Ticket 02. The question: where can TypeSafe's Jev check the story text or the Quantifier, how well, and how is it called?

Short answer (measured on 1,203 calls, $0.07): Jev is a good judge of a small, closed decision and a bad judge of the exact words of a text. It beats the stored Quantifier on the 80 labelled cases, and it loses to a regular expression on every criterion a regular expression can settle. The verdicts are at the end.

| Kind of question | Use | The number behind it |
|---|---|---|
| The Quantifier: the Room, and whether the player moved | **Jev** | 94.3 % of the clear cases right on movement, and 100 % of the off-map moves. The stored Quantifier gets 80.0 % and 5.0 %. |
| The Quantifier: the Characters present | **Jev** | 98.5 % of 205 yes/no questions right at a threshold of 0.3, which puts 92.7 % of the clear cases exactly right. The stored Quantifier gets 91.7 %. |
| A pattern of words in a Narration ("does a sentence start with *Then*") | **A script**, and Jev agrees with it | Jev 99.4 % agreement, AUC 1.000. A regex is exact and free. |
| A literal copy of the Input's words in a Narration | **A script** | Jev finds 24.3 % of the copies a 3-word rule finds. A script that is tuned is exact. |
| A judgement that needs one step of indirection ("does the Narration give the Persona a line to speak") | **An LLM judge** | Jev reached AUC 0.972 on a planted control only after I named both sides in the question, and then said yes 4 times in 160 real Narrations, all 4 wrong. |
| Mature story text | **Jev is not blocked** | 15 calls on explicit and violent passages, 0 refusals, all answers right. |
| A yes/no answer | **Jev, with a fitted threshold** | AUC 0.988 on the Characters question. The default 0.5 loses 5.7 points of the case score against 0.3. |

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
