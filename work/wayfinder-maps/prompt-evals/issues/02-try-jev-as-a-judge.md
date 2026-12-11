# Find out what Jev can judge

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Where can TypeSafe's Jev decision model check the story text or the Quantifier, how well, and how is it called?

## Context

- **What Jev is (known, OpenRouter and TypeSafe docs).** A "System One" decision model. It writes no text. A request holds a `state` (the content to judge) and typed questions: yes or no (`noul`), one choice from a list (`choice`), or a place on a scale of up to 10 levels (`score`). Each answer comes with probabilities. $0.042 per million input tokens, output free, about 0.4 s per call.
- **Provider (owner, 2026-12-10).** Use OpenCode Go. Its model list has `jev-1.14` (type `decision`, context 64 K, `recommended_api: systemone`, base URL `https://opencode.ai/inference/go/systemone/v1`). The request shape there, and how a script authenticates to it, are part of this ticket. If OpenCode Go does not work, use OpenRouter: `POST https://openrouter.ai/api/alpha/decisions`, model `typesafe/jev-1.14`; `OPENROUTER_API_KEY` is set in the agent's environment. Never print a key.
- **Independent evidence (known).** arXiv 2609.37647 tested version 1.13 on 37 datasets: strong on classification. It and the open models tested all got worse on rubric judgments and fine-grained labels. Yes/no probabilities needed a tuned threshold. A third-party benchmark ([metatext.io](https://metatext.io/system-one/jev-published-benchmarks)) lists a 13 % flip rate when option order changes, and state limits of about 32 K tokens. No one has tested 1.14 independently.
- **Limits that matter here (inferred).** It gives no reason for a verdict, so it cannot help find failures, and a failed verdict cannot be read. It may refuse mature story content: the API has a `refusal` answer.
- **Tests with a known answer (no owner needed).**
  - The 80 labelled Quantifier cases of issue 73 (`~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/labels.jsonl`, `cases.jsonl`): ask Jev the movement and the Characters present as choice questions, and compare with the labels and with the DeepSeek Quantifier ([quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md)).
  - Criteria a script can score on issue 73's 160 Narrations, such as the person and tense, label lines, or a copy of the player's words: compare Jev with the script.
  - Refusals on the stories' mature passages, option-order flips, and thresholds for yes/no questions.
- **Side finding to record, not to build.** The Quantifier's answer is itself a typed decision, so Jev might do the Quantifier's job.

## Done when

`../assets/jev.md` gives how to call it, what it costs, its scores on each test above, and a verdict for each kind of question: use Jev, use an LLM judge, or use a script. [Build and check the judges](07-build-and-check-the-judges.md) reads it. Budget: a few dollars at most.

## Answer

Resolved 2026-12-10. Report: [jev.md](../assets/jev.md). Raw data and scripts: `~/.local/share/chronicler-evidence/prompt-evals/ticket-02/`. 1,203 calls on OpenCode Go for $0.07, no errors and no refusals.

- **Jev answers a small, closed decision well, and the exact words of a text badly (known).** On the 80 labelled Quantifier cases it is right on movement in 94.3 % of the clear cases (the DeepSeek Quantifier: 80.0 %). Almost all of the gain comes from one extra option, "a place that is not one of the Rooms listed". With the Rooms alone, Jev also names a map Room on all 8 off-map moves.
- **A script beats Jev wherever a script can settle the answer (known).** Jev agrees with a regex on a short phrase (99.4 %), but finds only 24.3 % of the copies of the player's words.
- **An LLM judge is needed for a judgement with one step of indirection (inferred).** Example: "does the Narration give the Persona a line to speak". Jev said yes 4 times in 160 Narrations, and all 4 were wrong.
- **Jev gives no reason, so it cannot find failures (known).** The same request can also give a different answer (3.8 % of the cases), so each variant needs repeats.
- **How to call it (known).** `POST https://opencode.ai/inference/go/systemone/v1/systemone` with the OpenCode Go key, and a `User-Agent` header that is not Python's default (that default gets a 403 that looks like a bad key).

## Part 2: the questions Part 1 did not test (owner, 2026-12-10)

The owner asked whether Jev can judge parts of the trials with yes/no questions, such as a wrong person or tense, or rate the text on a scale. Part 1 did not answer that:

- **The person was not tested**, because all 160 Narrations of issue 73 are in third person. Ticket 01 has since added 83 outputs in second person, and only 3 of the 41 second-person Narrations call Julian "you".
- **The tense was not tested.** No story changes tense, so a test needs faults added on purpose.
- **A scale (`score`) was never tried.**
- **The prose habits that ticket 01 found** (stock phrases, aphorisms, forced figures of speech) were not asked. Only "not X, but Y" was, and Jev failed it (14.3 % precision).

Part 2 tests each of these against labels that are known: faults added on purpose, and labels frozen before the first call. It compares Jev with a script where one exists, and with one cheap LLM judge. It adds a Part 2 section and verdict rows to [jev.md](../assets/jev.md).

### Answer to Part 2

Resolved 2026-12-11. Report: the "Part 2" section of [jev.md](../assets/jev.md). Raw data and scripts: `~/.local/share/chronicler-evidence/prompt-evals/ticket-02/part-2/`. 3,353 Jev calls, 529 calls to the LLM judge (`hy4-flash`) and 576 rewrites, for $0.59. Most thresholds were fitted on the same cases they are scored on, so the numbers are a little optimistic.

- **The person: Jev (known).** Two yes/no questions in one call ("does the text call him you", "does it name him"), with thresholds near 0.15 and 0.25: 93.1 % agreement on 101 cases. The LLM judge reaches 94.1 % and the script 90.1 %. Jev is the only one that caught a slip written as "he" without the name: 9 of 9, against 4 of 9 for the LLM judge and 0 of 9 for the script. Those 9 cases were made after the thresholds were fitted. Jev's answer to "calls him you" never goes above 0.69, so the default threshold of 0.5 is wrong for it.
- **The tense: an LLM judge, not Jev (known).** The LLM judge was right on 102 of 102 cases, a script that counts verbs on 88.2 % and Jev on 78.4 %. Jev cannot tell a one-sentence slip from a whole text in the other tense, because one question about the whole text cannot separate them.
- **A scale: Jev, if the question compares (known).** "How much more does the text lean on these habits than plain prose would?" put three versions of a Narration in the right order in 10 of 10 cases. A statement to rate as true did it in 5 of 10. A score ranks two versions of the same text. It is not a fault line.
- **One yes/no question per prose habit: neither judge agrees with the reader on real text (known).** Both find a habit that was added on purpose (Jev's AUC is 1.000 on four of five habits). On the 283 real Narrations, Jev says "the way X does Y" 118 times where the reader flagged 26, and finds 5 of the reader's 37 forced figures. The LLM judge found 0 of the 14 aphorisms the reader flagged in 100 Narrations. So the definitions of the habits come first: ticket 06 must say what counts.
- **Environment (known).** The LLM judge (`hy4-flash`) answers every habit question "no" when reasoning is off. With reasoning on, a call takes 4 to 22 s and needs `max_tokens` near 14,000 for five questions. Reasoning that uses the whole `max_tokens` (issue 59) is still a live failure.

