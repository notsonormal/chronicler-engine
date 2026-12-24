# Task: a check for prose that drags

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Which rules tell us that a Narration drags, and can a script or a judge model apply them reliably?

## Context

- **The owner does not read samples (owner, 2026-12-24).** It is hard for him to tell what drags. He wants the agent to judge by meaning, structure and general rules of writing. So the check must be shown to be right in another way.
- **No rule that a turn must end on a hook (owner, 2026-12-24).** If each turn does, the text becomes a constant "what do you want to do next?". The endings are not the likely cause (inferred): only 5 to 12 % of the stored Narrations end on a question (known, measured 2026-12-24).
- **What exists.** [The criteria of the prompt evals](../../../_closed/prompt-evals/assets/criteria.md) hold "AI prose", person, tense and others, and the way that a judge is shown to be right. None of them measures dragging. The loop is `scripts/eval/loop.py`. A judge criterion is a rubric in `scripts/eval/rubrics/` and a small checker that calls `judge_fault_verdict` in `scripts/eval/checkers/_llm_judge.py`. Its judge is GLM 5.3 Flash, which is not the model that writes our Narrations.
- **The causes of dragging:** [the report of ticket 65](../assets/research-prose-styles-and-turn-structures.md). **Measures:** the measures section of [the report of ticket 66](../assets/research-how-to-make-a-model-keep-a-prose-style.md).
- **The stored Narrations.** `design-round-2` and `day-2-scenes` keep one file for each call, in `calls/`. `ticket-63` keeps `llm_messages.json` for each Game, where `call_kind` is `narration`. `tmp/prose_shape.py` in the main checkout already reads all three.
- **A long Narration is a suspect, not a fault.** Report the words and paragraphs next to the rules, and do not count them as a rule. Ticket 68 tests the length.

## What to do

1. **Write at most eight rules** from the causes of dragging in tickets 65 and 66. Each rule says what is a fault and what is not, with an example of each. Cover one turn (for example description that changes nothing, or a turn in which nothing changes) and a run of turns (for example the same shape again and again, or a push at the player in every turn).
2. **Use a script where a count is enough:** words, share of speech, order of the paragraphs, repeated shapes, questions at the end. Use a judge model for the rest.
3. **Show that the check works, without the owner:**
   - **Planted faults.** Take good passages, add one fault on purpose, and see whether the check finds it.
   - **Text by people.** Passages of the source game (`~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`) and of published interactive fiction, mixed with our Narrations and without labels. A rule that calls most of the human text faulty is a bad rule, or needs its limits written down.
   - **A second reader.** `judge-sonnet` reads the cases on which the check and the plan disagree.
   - **Keep the test apart.** Write and adjust the rules on one part of the texts. Report the result on texts that the rules never saw. A good result is a planted fault found in 8 of 10 cases, and human text called faulty in at most 2 of 10.
4. **Drop a rule that fails these tests.** Then score the stored Narrations of `design-round-2`, `day-2-scenes` and `ticket-63` once. The result says what our Narrations do wrong most often.

Cap `$0.50` of paid calls.

## Failure modes

- **No rule passes.** Say so. Then ticket 68 can only use the counts and blind pairs, and that is a useful result.
- **The judge knows the source.** Remove names of the World and signs of the format (`<br>`, `%player_name%`) from the human text, or the judge can guess what it reads.
- **Text of other authors** stays in the evidence folder. It does not go into the repo, apart from short quotes.

## Not in scope

- A change to the engine, a preset or a World.
- New Narrations. This ticket reads stored ones only.

## Limits to state in the answer

The check finds faults that writers agree on. It does not say that a story is fun. Play answers that: the owner's own, and that of the player who gave the feedback, if he or she plays again.

## Output

`assets/prose-check.md` with the rules, the test results and the scores of the stored Narrations. The scripts go in `scripts/eval/` only if ticket 68 uses them.

## Answer

[The report](../assets/prose-check.md) (2026-12-24) has the rules, the tests and the scores. The judge calls cost $0.19. The coordinator repeated the scoring from the stored answers and got the same numbers.

- **The check does not show that our Narrations often drag (known for the three rules that passed).** Of 391 Narrations, 14 % have a narrator who explains what a look or a line means, and a second reader confirmed only 12 of 30 of those flags. A block of background is in 1 %. A third demand on the player in a row is in 4 %.
- **Five rules failed the test,** for example "nothing changes" and "the same shape again". So the check says nothing about those causes.
- **It cannot be the main judge of ticket 68.** It has too few flags to separate styles in single answers. The third demand in a row can be used in long Games.
- **What is left as a suspect (inferred):** the length, and the scenes themselves.
- The scripts are in `~/.local/share/chronicler-evidence/new-worlds/prose-check/scripts/`.
