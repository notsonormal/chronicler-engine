# The short form of the story memory, measured

Source: [Measure a short form of the story memory](../issues/18-short-form-memory-test.md), 2026-12-04. This asset holds the measurement. The ticket's Answer is not here.

## Summary

- **known** The short form scores 78 % (74 to 80 %) at the high frequency and 66 % (66 to 66 %) at the medium frequency. These are the 35 kept questions over 3 runs each. The scene entries score 92 % (89 to 97 %), the whole story 95 %.
- **known** Neither frequency is within the noise of about 10 points. High is 14 points under the scene entries, medium 26 points. High scores like the base (77 %), and medium like the one 600-word summary (67 %).
- **known** The list is small. High costs about 65 tokens for each Cycle, medium about 36, against 105 for the scene entries. One summary is about 340 tokens at both frequencies. So the list grows with the number of summaries, not with the Messages each one covers.
- **known** The form holds. 51 of 51 writer calls answered on the first try, and every answer could be read. Every answer had 2 key facts. 44 of 51 had exactly 5 events, and the rest had 6 or 7.
- **inferred** The short form loses small exact values (a length, a colour, a dish), places, times of day and reasons. Every loss is in the writer: the summaries do not hold the fact. One loss is built into the form: with no story time field, no summary says which day it is, so F40 ("how many days remain") fails in every run of both frequencies.
- **known** The short form keeps who learned what as well as the scene entries do in this set. It answers 3 of the 4 kept questions in 5 of its 6 runs, the scene entries in 1 of 3. It also keeps the plot facts.
- **known** High holds all seven lost facts of the two pilot stories. Medium holds six, and the seventh in part: it says the drawer was opened but not that the desk was oak. Neither form gives the day of a fact.

## What I ran

From the repo root. The tool reads the key itself. `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1` is story A.

```bash
T=work/wayfinder-maps/long-term-memory-and-state/assets/memory_test.py
C=work/wayfinder-maps/long-term-memory-and-state/assets/candidates
O=<a scratch folder>
python3 $T write $C/short_form_medium.json $O/probe-medium     # one form probe, 6 writer calls
# the controls: copied from tmp/ltm04/runs/, the scene entries from scene-entries/runs/ (not rerun)
for f in medium high; do for r in 1 2 3; do
  python3 $T run $C/short_form_$f.json --first-run $r --runs 1 --out $O &
done; done; wait
# the same six commands again with --workers 3, to ask the questions that the rate limit refused
python3 $T report --out $O --detail                              # -> short-form/report.md
python3 $T scenes <memory folders of one frequency> --markdown <file>   # -> short-form/summaries-*.md
python3 short-form/probes/lost-facts/lost_facts.py $C/short_form_<f>.json tmp/lt01/redmist_julian/trial-1 <out> 400
python3 short-form/probes/lost-facts/lost_facts.py $C/short_form_<f>.json tmp/lt03/redmist_julian/trial-1 <out> 600
```

The six runs started at the same time. The provider refused 31 question calls with HTTP 429 after four tries each. No writer call was refused. I ran the six commands again one after the other with 3 workers. A run skips the questions it already answered, so the second pass asked only the 31. No question was asked twice.

## The form and the writer prompt

The candidates: [`candidates/short_form_medium.json`](candidates/short_form_medium.json) and [`candidates/short_form_high.json`](candidates/short_form_high.json). They differ only in `part_tokens`. The schedule is `append_cut` with `"form": "short"` ([the memory test](memory-test.md), "The short form").

**What the writer gets.** The Messages of its call and the cast names, as the scene entry writer gets them. It gets no earlier summary. Why: the design names only the Messages and the cast. The scene entry writer read the last entry for the story time and the place, and the short form has neither field.

**What one summary holds.** One JSON object for each writer call:

| Field | Meaning |
|---|---|
| `from`, `to` | The first and the last Message. The tool sets them to the range of the call, as the engine sets the range. The model's range matched the call in 51 of 51 answers. |
| `events` | The event progression: 5 bullet points, in story order, one sentence each, past tense. |
| `key_facts` | 2 bullet points: the facts the story will most need later, one sentence each. |

The prompt adds two lines to the bare form: "Keep the exact names, numbers and objects" and the Marinara line "Record what happened without treating past states as current". It gives no list of what to keep beyond that. Why: the design asks whether the plain form is enough. The scene entry prompt has a long list of what to keep, so part of the gap may be the prompt and not the form (inferred, not measured).

**What the narrator sees.** One `<StoryMemory>` block at the end of the user message before the history, as with the scene entries:

```
<Opening>
(the first Message of the story, word for word)
</Opening>

<Summaries>
Summaries of past parts of the story, oldest first. Each summary records what happened then. A state that a summary describes (a place, a mood, an object, a plan) may have changed since.

[#524-#548]
Event progression:
- ...
Key facts:
- ...
</Summaries>
```

**The two frequencies.** A frequency is the size of one writer call in tokens of Messages: 4,000 for medium, 2,000 for high. The tool splits the Messages of a cut into the fewest calls of about that size, evenly at Message boundaries.

| | Writer calls per cut | Writer calls per run | Messages per call |
|---|---|---|---|
| medium (4,000) | 1, 1, 1, 2, 1 | 6 | 12 to 25 (2,000 to 3,900 tokens) |
| high (2,000) | 2, 2, 2, 3, 2 | 11 | 8 to 14 (1,300 to 2,100 tokens) |

The fourth cut has 4,080 tokens of Messages, so medium splits it into two halves of about 2,000. The engine splits greedily at 4,000 tokens, which would give a call of 3,880 tokens and a call of one Message (known from the Message sizes). I chose the even split so that no summary covers a single Message.

**The rules of the engine in the tool.** A try that is cut off at the answer limit, or that the tool cannot read, is tried once more with the same prompt (`docs/specs/story_memory.md`). A call fails when both tries fail. A failed call stops its cut, and its Messages go to the next cut. No try failed, so these rules were not exercised by the score.

## The score

Shape `full`, story A, 35 kept questions. The controls are the stored runs of [the memory test](memory-test.md). The scene entries are the stored runs of [the scene entries, measured](scene-entries.md). The one_summary and base rows are from that asset. None of them was rerun.

| Arm | Fact (21) | Time (10) | Who (4) | All kept, mean (min to max) |
|---|---|---|---|---|
| none | 0, 0, 0 | 0, 0, 0 | 0, 0, 0 | 0 % (0 to 0) |
| one_summary | 12, 15, 11 | 9, 10, 7 | 2, 2, 2 | 67 % (57 to 77) |
| **short_form_medium** | **13, 13, 13** | **7, 7, 7** | **3, 3, 3** | **66 % (66 to 66)** |
| base_rolling_summary | 16, 16, 15 | 9, 9, 10 | 2, 2, 2 | 77 % (77 to 77) |
| **short_form_high** | **16, 14, 18** | **9, 9, 8** | **3, 3, 2** | **78 % (74 to 80)** |
| scene_entries | 21, 19, 20 | 10, 10, 10 | 3, 2, 2 | 92 % (89 to 97) |
| whole | 21, 21, 21 | 10, 9, 9 | 3, 3, 3 | 95 % (94 to 97) |

**known** The fact questions make most of the gap. High misses 3 to 7 of 21, medium 8 of 21 in every run. The scene entries miss 0 to 2.

**known** Medium gave the same score in all three runs (23 of 35), but not the same answers. F06, F24, F27, F31, F37 and F39 change between its runs.

**known** On who learned what, both frequencies match or pass the scene entries in this set. Medium is right on F12, F23 and F36 in every run. The scene entries miss F12 once and F36 once. All forms miss F14. With 4 questions, this is no evidence that the short form is better here (inferred).

The full table of every question is in [`short-form/report.md`](short-form/report.md).

## The questions that the short form misses in every run but the scene entries answer

Sorted by what was lost. "Writer" means that no summary of that run holds the fact. I checked it by a word search of the summaries of each run (for example "two years", "lavender", "parlor", "cousin", "three o'clock", "stew", "mussel").

| Kind of loss | Question | Scene entries right | High wrong | Medium wrong | Where it was lost |
|---|---|---|---|---|---|
| An exact value | F05: How long did Marguerite sit with Bernard as his nurse? ("his last two years") | 2 of 3 | 3 of 3 | 3 of 3 | Writer. The summaries say she was a nurse, never for how long. |
| An exact value | F07: What colour was Gabriella's gown? (lavender) | 3 of 3 | 1 of 3 | 3 of 3 | Writer. No medium summary names the colour. High keeps it in 2 runs. |
| An exact value | F34: What dish would Louise make "if nobody were watching"? | 3 of 3 | 2 of 3 | 3 of 3 | Writer. Only high run 3 names the fish stew. |
| A place | F08: Where did Gabriella say she would be that afternoon? (the west parlor) | 3 of 3 | 2 of 3 | 3 of 3 | Writer. Only high run 2 keeps "west parlor". |
| A time | F40: How many days remain until the master-key handoff? | 3 of 3 | 3 of 3 | 3 of 3 | Writer, by the form. Every run keeps "Friday at ten". No summary says what day it is now, so the narrator answers "I don't know". |
| A time | F26: Since what hour had Campion held the codicil? (three o'clock) | 3 of 3 | 0 of 3 | 3 of 3 | Writer. High keeps it in every run, medium in none. |
| A reason | F19: Why did Tomas refuse a morning meeting? | 1 of 3 | 3 of 3 | 3 of 3 | Writer. No summary keeps the queue of shopkeepers. The scene entries also lose it in 2 runs. |
| Another kind: a small fact about a person | F18: Which staff member has a cousin on the east side? (the gatekeeper) | 3 of 3 | 0 of 3 | 3 of 3 | Writer. High keeps it in every run, medium in none. |

Also lost in 2 of 3 runs while the scene entries answer every run, beside F07, F08 and F34 of the table:

- High: F24 (who had the room prepared). Two of its runs say "Lisette led them" to a room with a fire lit, and drop that Carla had it prepared.
- Medium: F27 (where Campion keeps the codicil), F31 (by what hour Julian must leave: two of its runs have no "half seven"), F37 (who came with Bernard: "a young doctor").

**inferred** Each loss is a small detail of a scene, not a plot fact. The plot facts that the 600-word summary lost (F22 who took Campion's call, F23 that Lisette knows about it) are kept by both frequencies in every run. Seven bullets of about 33 words hold the plot and drop the detail.

**inferred** Medium loses what high keeps (F18, F26 in every run). So a higher frequency recovers details, at about the same size for each summary. F05, F19 and F40 stay lost at both frequencies. F40 cannot be recovered by frequency, because the form has no story time.

## The form checks

From `python3 $T scenes` ([`short-form/summaries-medium.md`](short-form/summaries-medium.md), [`short-form/summaries-high.md`](short-form/summaries-high.md)), 3 runs of each frequency.

| Check | Medium | High |
|---|---|---|
| Answers the tool can read, first try | 18 of 18 | 33 of 33 |
| Model's range the same as the call's | 18 of 18 | 33 of 33 |
| Exactly 5 events | 16 of 18 (2 with 6) | 28 of 33 (4 with 6, 1 with 7) |
| Exactly 2 key facts | 18 of 18 | 33 of 33 |
| Words per bullet, mean of each summary | 27 to 48 | 26 to 48 |

**known** The bullets are long. A bullet often holds two or three acts joined by "and". The longest has 67 words. The prompt asked for one sentence, and the model kept to one sentence by making it long. The count rule held better than the length.

**inferred** (from reading run 1) The key facts mostly repeat an event with more detail. They do not add a kind of fact that the events lack.

## The sizes

Token counts: a writer answer is its usage count. A rendered summary is counted at 4.2 characters per token, as in [the scene entries, measured](scene-entries.md).

| | Medium | High | Scene entries |
|---|---|---|---|
| One summary or entry, mean (min to max) | 342 tokens (285 to 433) | 336 tokens (270 to 457) | 220 tokens (115 to 471) |
| Items in the list after the fifth cut | 6 | 11 | 25 to 31 |
| List tokens after the fifth cut, 3 runs | 2,116, 2,035, 2,019 | 3,732, 3,687, 3,669 | 5,633, 5,996, 6,413 |
| Tokens for each Cycle | about 36 | about 65 | about 105 |

- The list covers Messages #524 to #637: 57 Cycles and 19,500 tokens (known, ticket 16). Medium is about a ninth of the Messages it covers, high about a fifth, and the scene entries about a third (inferred from these figures).
- The list after each cut, run 1 (known): medium 433, 722, 1,035, 1,703, 2,116. High 699, 1,345, 1,923, 2,914, 3,732.
- The memory block at the last cut, with the opening (126 tokens) and the head line: about 2,300 tokens for medium and 3,900 for high (known). The scene entries need about 5,800.

**The space of the list.** The Cycles that a share of the history space holds, at the tokens per Cycle above (inferred).

| History size | Share | Space | Medium (36 per Cycle) | High (65 per Cycle) | Scene entries (105 per Cycle) |
|---|---|---|---|---|---|
| 16,000 (the trial size) | 10 % | 1,600 | about 44 Cycles | about 25 | about 15 |
| | 25 % | 4,000 | about 111 | about 62 | about 38 |
| | 50 % | 8,000 | about 222 | about 123 | about 76 |
| 65,536 (the default) | 10 % | 6,554 | about 182 | about 101 | about 62 |
| | 25 % | 16,384 | about 454 | about 253 | about 156 |
| | 50 % | 32,768 | about 908 | about 505 | about 312 |

**inferred** The rate holds at the default size, because the size of one call is fixed by the frequency, not by the cut. A cut of about 16,000 tokens makes about 4 medium calls or 8 high calls. The scene entries had a different rate in their one large call (69 tokens per Cycle), because there the call size changed.

**inferred** At 10 % of the trial size, high keeps about 25 Cycles of summaries, the scene entries about 15. This test shows every item, so it cannot show whether more Cycles of the short form beat fewer Cycles of scene entries once the oldest leave.

## The failed calls

Counted by the engine rule: a try cut off at the limit, or an answer the tool cannot read, tried once more. A call fails when both tries fail.

- The 6 runs: 0 of 51 calls failed, and 0 tries failed (known).
- The form probe: 0 of 6 (known).
- The lost-facts probe: 0 of 26 (known).
- The largest answer was 442 tokens, under the cap of 2,000 (known).

The 31 question calls that the provider refused (HTTP 429) are not writer calls, and the engine rule does not count them. They were asked again (see "What I ran").

## The cost

| | Writer calls per run | Writer prompt tokens per run | Writer answer tokens per run | All prompt tokens per run |
|---|---|---|---|---|
| short_form_medium | 6 | 21,364 | 1,950 to 2,042 | 674,000 to 677,000 |
| short_form_high | 11 | 22,644 | 3,523 to 3,591 | 715,000 to 717,000 |
| scene_entries | 5 | 23,500 | 6,000 to 6,800 | 774,000 to 790,000 |
| none | 0 | 0 | 0 | 642,000 |

- **known** One writer call: about 3,560 prompt tokens and 330 answer tokens for medium, and about 2,060 and 324 for high. The prompt tokens per run are about the same at both frequencies, because each Message is sent once.
- **known** The writer side of a run costs about 23,400 tokens for medium and 26,200 for high, against about 30,000 for the scene entries. The answers are a third to a half of those of the scene entries.
- **inferred** High doubles the number of writer calls. Since the writer runs after the response ([ticket 21](../issues/21-write-the-story-memory-after-the-response.md)), the extra calls cost time only in the background.
- **known** The narrator side costs less than the scene entries, because the block is smaller. The "all prompt tokens per run" column holds every call of a run: the questions, the grader, the writer calls and the second pass.
- **known** The cached share of the test runs is 54 to 66 % for medium and 51 to 69 % for high. The runs ran six at a time under a rate limit, so this share says little about the engine (inferred).
- The form probe and the lost-facts probe cost 6 and 26 writer calls, about 21,000 and 71,000 prompt tokens (known).

## The seven lost facts

**How I checked it.** As in [the scene entries, measured](scene-entries.md): the two pilot stories (story P is `tmp/lt01/redmist_julian/trial-1`, story Q is `tmp/lt03/redmist_julian/trial-1`) have no `<ConversationHistory>` block, so the tool cannot find their cuts. The probe [`lost_facts.py`](short-form/probes/lost-facts/lost_facts.py) takes each story from its first Message to #400 (P) or #600 (Q). It splits it into calls of about 4,000 or 2,000 tokens with the tool's split, and chains the calls. I read the summaries myself. One run of each frequency.

| Story | Fact (first Message) | High (2,000) | Medium (4,000) |
|---|---|---|---|
| P | Julian and Gabriella met (#338) | yes. #335-#345: "Gabriella greeted Julian, remarking he was taller than expected and naming herself his grandfather's wife" | yes. #323-#345: "At the front doors Gabriella greeted Julian" |
| P | Bernard stopped paying eight weeks before he died (#369) | yes. #357-#365: "stopped paying eight weeks before he died" | yes. #346-#365: "payments stopped eight weeks before Bernard died" |
| P | The debt is 740,000 (#363) | yes. #357-#365: "the estate owed seven hundred and forty thousand" | yes. #346-#365: "debts of seven hundred and forty thousand" |
| P | Pell has served 30 years (#367) | yes. #366-#374: "Ambrose Pell, who has held the Redmist account thirty years" | yes. #366-#381: the same words |
| Q | The desk was opened on day one, an oak desk (#541) | yes, without the day. #535-#544: "an oak desk", and #545-#554: "Julian unlocked the third drawer" | in part. #544-#560: "open the third drawer". No summary says oak, and none gives the day |
| Q | The revolver (#547) | yes. #545-#554: "an old loaded revolver that he cleared and set on the blotter" | yes. #544-#560: "a loaded revolver … Julian cleared and set aside the revolver" |
| Q | The first "If you are reading this" letter (#543) | yes, its content. #535-#544: "Julian read the letter, which named him Bernard's chosen heir" | yes, its content. #524-#543: "Bernard's letter states he chose Julian" |

**known** High holds 7 of 7, medium 6 of 7 and one in part. Neither keeps the words "if you are reading this". The fault in story Q was a second letter that repeats the first, and both forms record that the first letter exists and what it said. **known** Neither form gives the story day of a fact. The scene entries held each fact "on the day and with the value".

## Limits

- **One story for the score.** All questions come from story A.
- **No summary left the prompt.** The test shows every summary, so the trade of more Cycles against more detail is not measured.
- **No failed call in the score.** The retry and the failure rules are in the tool, but no run hit them.
- **The prompt is lean on purpose.** A keep list like that of the scene entries might recover some details. That would test a different prompt, not the plain form.
- **The split differs from the engine's.** The tool splits evenly, the engine greedily. On story A this changes only the fourth cut of medium.
- **The lost-facts cuts are the probe's, not the engine's.** One run of each frequency.
- **The test scores recall, not use in play.** A trial measures use.

## Files

- The candidates: [`candidates/short_form_medium.json`](candidates/short_form_medium.json), [`candidates/short_form_high.json`](candidates/short_form_high.json).
- The tool: [`memory_test.py`](memory_test.py), schedule `append_cut` with `form` and `part_tokens`. The guide: [`memory-test.md`](memory-test.md).
- The summaries of run 1 of both frequencies, for the owner: [`short-form/summaries-r1.md`](short-form/summaries-r1.md).
- The writer records of the 6 runs: [`short-form/memory/`](short-form/memory/). The answers and the cost: [`short-form/runs/`](short-form/runs/). The score report: [`short-form/report.md`](short-form/report.md). The form checks and sizes: [`short-form/summaries-medium.md`](short-form/summaries-medium.md) and [`short-form/summaries-high.md`](short-form/summaries-high.md).
- The probes: [`short-form/probes/form-probe/`](short-form/probes/form-probe/) and [`short-form/probes/lost-facts/`](short-form/probes/lost-facts/), with the script and the summaries of each story and frequency.
