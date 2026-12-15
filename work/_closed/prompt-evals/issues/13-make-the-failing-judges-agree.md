# Make the failing judges agree with the reference

Type: task (AFK)
Status: resolved
Blocked by: 07, 08

## Question

Seven criteria have no checker that passes the check of [Build and check the judges](07-build-and-check-the-judges.md): Skips ahead, Logic or continuity error, Garbled sentence, Tells the whole mystery, Writes Julian, False reference and Writes past Julian. Parroting fails too, as a report count. Can each one get a checker that passes, and if not, what does the loop do with that criterion?

## Context

- **The results.** [judges.md](../assets/judges.md): the two cheap judges agree with Opus on only 30 to 57 % of what they flag. The pass rule is in its section "How a checker passes".
- **Why they disagree (coordinator's reading of 9 outputs).** 3 of 9: the judge flags a fault of another criterion, because each judge call sees one criterion. 2 of 9: the judge is wrong, for example a plain question from Julian flagged as writing past him. 4 of 9: the judge quotes a fault that Opus did not mark, one of them clear. So the reference has errors too.
- **The labels.** 261 Opus labels in `~/.local/share/chronicler-evidence/prompt-evals/ticket-07/` (`opus-labels/` and `opus-review/labels.jsonl` with `key.json`). The 139 first-run labels saw at most 6 earlier Messages, so they cannot be the reference for Logic or continuity error and False reference.
- **The eval loop rule (owner, 2026-12-11).** All work runs through `scripts/eval/`. Scoring a checker against reference labels is a need that comes back with every rubric change, so it goes into the loop as a command with a test, and the labels become a case set with frozen labels.
- **Try, cheapest first:**
  1. The rubric names the other criteria and says to flag only its own.
  2. The judge quotes the words of the answer and, for Logic or continuity error and False reference, the earlier words that they conflict with. A script drops a verdict whose quotes are not in the text.
  3. A larger model on OpenCode Go than the two cheap judges, not DeepSeek V4.1 Flash (it wrote the texts).
  4. Correct the reference: one `judge-opus` agent, started by the coordinator, reads only the disagreements. It sees the judge's quote and its own earlier label, and it keeps or changes the label. It writes the reason for each change.
- **The rubric review of ticket 07 (2026-12-12) is the first thing to try.** A document review of the 10 rubrics in `scripts/eval/rubrics/` found sentences that widen or narrow the agreed criteria. They were measured as they are, so ticket 07 merged them unchanged, and this ticket changes them and measures again. The coordinator checked the first three in the text:
  - The opening paragraph that 9 rubrics share says "never judge the earlier Messages or the Input". In the three Impersonate rubrics, the answer under judgement is an Input.
  - The same paragraph, and `_llm_judge.py`, call the Persona "the player's Character". The glossary says a Character is never the player's. Then "another Character's action" (Writes past Julian) and "A Character gives the full answer" (Tells the whole mystery) can include Julian.
  - False reference says "an action that needs a fact that is not so on the page". That can read as "not on the page", which is the Writes past Julian fault.
  - Tells the whole mystery drops "A Character gives": a reveal in the narrator's own text becomes a fault.
  - Parroting puts the Mode rule into the prompt, but `parroting.py` already applies it.
  - The evidence field asks for quoted dialogue inside JSON, and an unescaped `"` loses the verdict.
  - Four rubrics see only the last 2 Messages but ask whether a fact is new, or whether the story kept a question open. Writes past Julian asks whether the Persona's past is invented, and the judge never sees the Persona's description.
  - Four rubrics add "Not a fault" cases that criteria.md does not have: a short pause inside the scene (Skips ahead); a shared name for a thing, and only the last speaker (Opens by repeating the last line); a guess, a question or a plan (False reference).
  The full list is in `~/.local/share/chronicler-evidence/prompt-evals/ticket-13/rubric-review.md`. A change to the shared paragraph changes the judges that pass too (Wrong tense, Opens by repeating the last line), so measure those again.
- **The judge sees more of the story than the Narrator did (inferred).** A fixed point of `narration-issue73` holds up to 199 earlier Messages, while the Narrator's request held 72, because story memory had replaced the older ones. A Logic or continuity error against text the Narrator never saw is still a fault for the reader, but no prompt change can fix it. Report such faults apart.
- **The owner narrowed three criteria (2026-12-12), after phase 1 started.** Only clear faults count; see the first paragraph of [criteria.md](../assets/criteria.md). Writes past Julian no longer counts Julian's past or world details; False reference no longer counts what could have happened off the page; Writes Julian does not count small gestures, staging or what Julian notices. Phase 1 was briefed before this, so its rows for these three criteria use the old wording. The Opus labels also follow the old wording: the reference correction reads these three criteria again under the new wording, and the rubrics follow it.
- **Split before tuning.** Split the labels into a tuning half and a held-out half before a rubric changes. Report on the held-out half only.
- **Rare criteria.** Writes Julian and Tells the whole mystery appear in about 1.4 % of the Narrations, about 4 each. They cannot be the target of a trial (criteria.md), only a guard. If their precision cannot be measured, say so and keep them as report counts.

## Done when

- `scripts/eval/` has a command that scores a checker against a frozen set of reference labels and prints its row of `judges.md`, with tests.
- `judges.md` has a new row for each of the seven criteria and Parroting: it passes, or it is marked "report only" with the reason.
- The spend is $3 or less, plus one `judge-opus` reading of 100 records or fewer.

## Decision after phase 1 (owner, 2026-12-12)

Option 2: stop trying to make the cheap judges pass. The seven criteria stay "report only"; one blind `judge-opus` reading checks them in tickets 10 and 11 ([criteria.md](../assets/criteria.md), "A criterion with no passing checker"). The prepared Opus correction of the reference labels is not run. Phase 2 changes the rubrics of the three narrowed criteria to the new wording, adds the "only clear faults" rule, measures the two passing judges again, and merges the scoring command and fixes 1 and 2. This replaces the Done-when's Opus reading.

## Phase 1 result (2026-12-12)

Worktree `judges-agree`, branch `prompt-evals-13-judges-agree`, uncommitted; draft rows and runs in `~/.local/share/chronicler-evidence/prompt-evals/ticket-13/`. Spend $2.09 of $3.

- **The scoring command exists:** `python scripts/eval/loop.py agreement judge-reference-ticket07 --criterion <c> --half tuning|held-out|all --run <name>`, over a frozen case set of 723 labelled cases split into halves before any rubric change, with 17 tests.
- **Kept:** the rubric-review fixes (fix 1) and a script that drops a flag whose quote is not in the text (fix 2). **Not kept:** a larger model (Qwen3.7 Plus): 7 to 10 times the cost, and no pass on the held-out half. Six larger OpenCode Go models answer 403 for this workspace.
- **Held-out result:** Opens by repeating the last line passes (94 % precision) and Wrong tense keeps its pass. The other seven criteria and Parroting stay report only: Skips ahead 38 %, Logic or continuity error 57 %, False reference 33 %, Writes past Julian 61 % precision with 21 % missed; Garbled sentence, Tells the whole mystery and Writes Julian have too few labelled faults to show anything. Repeat runs differ (Garbled sentence 4 flags, then 2), so small gains between fixes are noise.
- **Not yet done:** the three criteria the owner narrowed on 2026-12-12 were judged with the old wording, and the prepared Opus correction list (99 records) carries the old wording too. Under the old wording the reference holds 27 Writes past Julian faults, 7 False reference faults and 1 Writes Julian fault; 21 of them are not on the list.
- **Logic or continuity error against text the Narrator did not see:** not answerable from this data; 7 of the 20 faults come from Autoplay runs that kept no Narrator request. Issue 80 keeps each Game's calls, so a later run can answer it.

## Phase 2 result (2026-12-12)

- **Rubrics on the new wording.** Writes past Julian, False reference and Writes Julian now carry the owner's wording from [criteria.md](../assets/criteria.md). The nine fault rubrics share his "only clear faults" sentence. The reference labels follow the old wording, so the agreement rows of these three criteria are report only and do not measure the new rubrics; the case set's notes say so.
- **Opens by repeating the last line no longer passes, and it never passed reliably (known).** Its rubric gained the shared sentence, so it was measured again, three times on each half ($0.05). It missed 36 %, 41 % and 32 % of the labelled faults on the tuning half and 42 %, 36 % and 37 % on the held-out half, against the limit of a third. Precision stayed at 86 % to 94 %. The three runs of phase 1 had missed 27 % to 45 % on the held-out half, so its phase-1 pass came from one run, and the new sentence probably did not change it (inferred: about 14 of 102 verdicts flip between any two runs).
- **Decision (coordinator, 2026-12-12).** Opens by repeating the last line becomes report only, as the seven criteria. The blind `judge-opus` reading of tickets 10 and 11 reads it too. From now on, a judge passes on the mean of three runs, not on one run. Wrong tense keeps its pass: its rubric did not change.
- **Document review of the rubrics (after the measurement).** It found 14 sentences that widen, narrow or contradict the agreed criteria, all fixed: for example, a reference that the page shows could not have happened (no time for it) is now a False reference, a gap that the Narration itself makes stays Skips ahead, and a small detail that conflicts with the page stays a Logic or continuity error. criteria.md's "turn" and "command" became the glossary words, with the same meaning. These edits were not measured: every criterion they touch is report only, and Wrong tense did not change.
- **Code review fixes (2026-12-12).** The agreement command now judges each case three times (`--repeats`, default 3) and decides on the mean. A half that cannot show a figure says "not shown" instead of "fails". The "Other judges check these faults" list of each rubric is built from one file, `scripts/eval/rubrics/definitions.json`; the built prompts are byte-identical to the old ones except that "Wrong person or wrong tense." became two lines. A judge with no earlier Message no longer sees the whole story when its quote is checked.
- **Wrong tense measured again (known), and its pass kept (coordinator's judgement).** The shared judge code changed, so it ran three times on each half ($0.11). It caught 31 of 31 planted faults on every run. The set holds no real tense fault, and the judge flags one real output per run on the tuning half, always the same text ("the seat Julian chose", correct inside present-tense narration). By the letter of the rule that is precision 0 %; [judges.md](../assets/judges.md) note 1 under "After ticket 13" says why the pass stays.
- **Not done: a smaller case-set format (Standards review, 2026-12-12).** `judge-reference-ticket07/cases.jsonl` is 3.6 MB because each case lists every earlier Message by its checksum, though the 723 cases share only 134 histories. Storing each history once would cut it to about 1.3 MB; git stores about 430 KB either way, so the gain is a file that is easier to read and diff. It changes the format of every case set, and ticket 09's trials write case sets in today's format, so it waits until no branch writes case sets.

## Answer (2026-12-12)

Merged to `main` as `9c44aec3` (code commit `63b66462`). Total spend: $2.26 of $3.

- **Scoring command and frozen reference:** `python scripts/eval/loop.py agreement judge-reference-ticket07 --criterion <c> --half tuning|held-out|all --run <name>` scores any checker over `--repeats` (default 3) and decides on the mean, printing "not shown" when a half has no data. The frozen case set holds 723 labelled cases split into tuning and held-out halves.
- **Kept judge fixes:** rubric-review and document-review fixes across the rubrics, the owner's narrowed "only clear faults" wording for Writes Julian, Writes past Julian and False reference, one shared `scripts/eval/rubrics/definitions.json` for the "Other judges check these faults" list, and quote verification that drops flags whose quote is not in the shown text.
- **Final checker status ([judges.md](../assets/judges.md)):** 7 of the 16 criteria have a passing checker (person, tense, question rate, short Action, AI prose; Wrong tense kept its pass by coordinator judgement). 8 criteria (including Opens by repeating the last line, which failed on the 3-run mean) plus Parroting are report only, and one blind `judge-opus` reading scores them in tickets 10 and 11 (owner's option 2).
- **Checks:** full gate passed before merge (1,048 Python tests, 269 guardrail tests, 950 integration tests, 49 browser tests).

