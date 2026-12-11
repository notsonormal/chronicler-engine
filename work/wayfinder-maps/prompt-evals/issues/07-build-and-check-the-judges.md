# Build and check the judges

Type: task (AFK)
Status: open
Blocked by: 02, 03, 06

## Question

For each criterion of [Agree the criteria for good story text](06-agree-the-criteria.md), build a checker and show that it is right, with the method that ticket chose.

## Context

- **Checkers.** A script where the criterion is mechanical (person, tense, words, label lines, a copy of the Input). Otherwise an LLM judge with a short rubric, or Jev where [Find out what Jev can judge](02-try-jev-as-a-judge.md) says it fits. Part 1 of that ticket (2026-12-10): never use Jev for a criterion that a regex settles, or for one that needs a step of indirection, and always repeat it, because the same request can give a different answer. Part 2 (2026-12-11): use Jev for the person (two questions, thresholds near 0.15 and 0.25) and for a scale worded as a comparison with plain prose; use an LLM judge for the tense; a yes/no question on one prose habit disagrees with the reader on real text, for Jev and the LLM judge alike. Fit each threshold on labelled cases, and record the probability. Where the checkers live and how the loop calls them: the Answer of [Decide what the eval loop must do](03-eval-loop-design.md) (a criterion names a script function, a Jev question with its threshold, or an LLM judge with a rubric file).
- **Outside practice (known, [issue 76's survey](../../../issues/assets/76-decision-model-usage/survey.md)).** Published uses keep Jev for the pass/fail part of a rubric and a reasoning judge for the part that needs a reason. Shipped gates use two thresholds and a band between them for "review". Record the probability, not only the verdict, so that a threshold can be tuned again without new calls.
- **Judge models to compare.** Cheap models first, none through OpenRouter: Claude Haiku 5.5, Hy4 Flash, DeepSeek V4.1 Flash, GLM 5.3 Flash. The agent roles `judge-haiku` and `judge-hy4-flash` exist for agent-run judging; a judge inside the loop calls the model from a script. Avoid a judge of the same model that wrote the text (DeepSeek V4.1 Flash) where another judge does as well.
- **Faults added on purpose.** Take Narrations that pass, add one known fault (for example, a switch to first person, or a line in the player's voice), and check that the judge catches it. Unchanged Narrations measure false alarms.
- **Reasoning budget (known, issue 59).** GLM 5.3 lost all 72 verdicts at `max_tokens: 400` because reasoning used the budget. It worked at 3000 with low reasoning. Count a cut-off verdict as missing, and report it.

## Done when

`../assets/judges.md` has a row for each criterion: the checker, the share of added faults it catches, its false alarm rate, the agreement between two judges, and the cost per 100 outputs. A checker that fails the check is not used, and the report says so.
