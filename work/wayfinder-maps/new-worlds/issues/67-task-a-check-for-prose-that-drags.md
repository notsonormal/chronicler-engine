# Task: a check for prose that drags

Type: task (AFK)
Status: open
Blocked by: [65](65-research-prose-styles-and-turn-structures.md), [66](66-research-how-to-make-a-model-keep-a-prose-style.md)

## Question

Which rules tell us that a Narration drags, and can a script or a judge model apply them reliably?

## Context

- **The owner does not read samples (owner, 2026-12-24).** It is hard for him to tell what drags. He wants the agent to judge by meaning, structure and general rules of writing. So the check must be shown to be right in another way.
- **No rule that a turn must end on a hook (owner, 2026-12-24).** If each turn does, the text becomes a constant "what do you want to do next?". The endings are not the likely cause (inferred): only 5 to 12 % of the stored Narrations end on a question (known, measured 2026-12-24).
- **What exists.** [The criteria of the prompt evals](../../../_closed/prompt-evals/assets/criteria.md) hold "AI prose", person, tense and others, and the way that a judge is shown to be right. None of them measures dragging. The loop is `scripts/eval/loop.py`.

## What to do

1. **Write at most eight rules** from the causes of dragging in tickets 65 and 66. Each rule says what is a fault and what is not, with an example of each. Cover one turn (for example description that changes nothing, or a turn in which nothing changes) and a run of turns (for example the same shape again and again, or a push at the player in every turn).
2. **Use a script where a count is enough:** words, share of speech, order of the paragraphs, repeated shapes, questions at the end. Use a judge model for the rest.
3. **Show that the check works, without the owner:**
   - **Planted faults.** Take good passages, add one fault on purpose, and see whether the check finds it.
   - **Text by people.** Passages of the source game (`~/.local/share/chronicler-evidence/new-worlds/pk-girl-decoded.txt`) and of published interactive fiction, mixed with our Narrations and without labels. A rule that calls most of the human text faulty is a bad rule, or needs its limits written down.
   - **A second reader.** `judge-sonnet` reads the cases on which the check and the plan disagree.
4. **Drop a rule that fails these tests.** Then score the stored Narrations of `design-round-2`, `day-2-scenes` and `ticket-63` once. The result says what our Narrations do wrong most often.

Cap `$0.50` of paid calls.

## Limits to state in the answer

The check finds faults that writers agree on. It does not say that a story is fun. Play answers that: the owner's own, and that of the player who gave the feedback, if he or she plays again.

## Output

`assets/prose-check.md` with the rules, the test results and the scores of the stored Narrations. The scripts go in `scripts/eval/` only if ticket 68 uses them.

## Answer
