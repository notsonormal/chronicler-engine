# Build and check the judges

Type: task (AFK)
Status: resolved
Blocked by: 02, 03, 06

## Question

For each criterion of [Agree the criteria for good story text](06-agree-the-criteria.md), build a checker and show that it is right, with the method that ticket chose.

## Context

- **Checkers.** A script where the criterion is mechanical (person, tense, words, label lines, a copy of the Input). Otherwise an LLM judge with a short rubric, or Jev where [Find out what Jev can judge](02-try-jev-as-a-judge.md) says it fits. Part 1 of that ticket (2026-12-10): never use Jev for a criterion that a regex settles, or for one that needs a step of indirection, and always repeat it, because the same request can give a different answer. Part 2 (2026-12-11): use Jev for the person (two questions, thresholds near 0.15 and 0.25) and for a scale worded as a comparison with plain prose; use an LLM judge for the tense; a yes/no question on one prose habit disagrees with the reader on real text, for Jev and the LLM judge alike. Fit each threshold on labelled cases, and record the probability. Where the checkers live and how the loop calls them: the checker contract in [Build the eval loop and the test cases](08-build-the-eval-loop-and-cases.md) (2026-12-11), built at the same time as this ticket.
- **Outside practice (known, [issue 76's survey](../../../issues/assets/76-decision-model-usage/survey.md)).** Published uses keep Jev for the pass/fail part of a rubric and a reasoning judge for the part that needs a reason. Shipped gates use two thresholds and a band between them for "review". Record the probability, not only the verdict, so that a threshold can be tuned again without new calls.
- **Judge models to compare.** Cheap models first, none through OpenRouter: Claude Haiku 5.5, Hy4 Flash, DeepSeek V4.1 Flash, GLM 5.3 Flash. The agent roles `judge-haiku` and `judge-hy4-flash` exist for agent-run judging; a judge inside the loop calls the model from a script. Avoid a judge of the same model that wrote the text (DeepSeek V4.1 Flash) where another judge does as well.
- **Shape of the work (owner, 2026-12-11).** The first run started 13 Opus readers as `pi -p` processes at once and the machine ran out of memory. The work now has three steps, and no agent starts another agent or a `pi` process:
  1. One implementer agent builds the checkers and the judge script, runs the cheap judges as script calls on the real outputs, and writes the list of outputs for Opus (see [criteria.md](../assets/criteria.md), "How a judge is shown to be right"). Then it stops.
  2. One `judge-opus` agent, started by the coordinator, labels that list.
  3. The coordinator scores the checkers against the labels with the script and finishes `judges.md`.
  The 139 Opus labels of the first run are kept in `~/.local/share/chronicler-evidence/prompt-evals/ticket-07/opus-labels/` and count as reference labels. A script cannot call Opus or Haiku: the Anthropic login is a subscription login through pi, not an API key.
- **Faults added on purpose.** Take Narrations that pass, add one known fault (for example, a switch to first person, or a line in the player's voice), and check that the judge catches it. Unchanged Narrations measure false alarms.
- **Reasoning budget (known, issue 59).** GLM 5.3 lost all 72 verdicts at `max_tokens: 400` because reasoning used the budget. It worked at 3000 with low reasoning. Count a cut-off verdict as missing, and report it.

## Done when

`../assets/judges.md` has a row for each criterion of [criteria.md](../assets/criteria.md): the checker, the share of added faults it catches, its false alarm rate, its precision against the reference reader `judge-opus` on the outputs it flags, and its misses on the clean sample (ticket 06, Option C as amended), and the cost per 100 outputs. The checkers are in `scripts/eval/checkers/` with their tests, and merge with the owner's approval. A checker that fails the check is not used, and the report says so.

## Answer (2026-12-12)

Report: [judges.md](../assets/judges.md). Raw data: `~/.local/share/chronicler-evidence/prompt-evals/ticket-07/`. The checkers are in `scripts/eval/checkers/` and their rubrics in `scripts/eval/rubrics/`, merged as `dbd186d0` (2026-12-12). The tests are in `scripts/tests/test_eval_checkers.py`.

- 9 of the 16 criteria have a checker that passes: person (Jev, for the Narration and Impersonate), tense (Hy4 Flash), Opens by repeating the last line (GLM 5.3 Flash), the short Action and the question rate (scripts), and AI prose (Jev's comparison scale, for both).
- 7 criteria have none, and Parroting fails as a report count. The cheap judges agree with Opus on 30 to 57 % of what they flag. Part of the gap is the reference: in 4 of 9 disagreements read, the judge quoted a fault that Opus did not mark. The work goes on in [Make the failing judges agree with the reference](13-make-the-failing-judges-agree.md).
- The step 2 list was cut from 180 records in 11 parts to 122 records for one reader: the clean sample was dropped, because the first-run labels already hold 24 to 75 outputs per criterion that both judges call clean, and each earlier story is written once.
- Spend: $2.27 for the cheap judges, plus one `judge-opus` agent, plus $0.09 for the end-to-end run.
- The end-to-end run (2026-12-12) scored the 20 fixed points of `narration-issue73` with every Narration checker through the eval loop: 180 of 180 verdicts, none missing. The case set holds no Impersonate Input, so the 5 Impersonate-only checkers ran only against a fake provider in the tests.
- The field renames rewrote the two outside-check folders of ticket 08 in place (`ticket08-outside-check-none` and `-low`: `role` in `jobs.jsonl`, and the new case-set checksum in `trial.json`, which now also covers the cases). Their scores did not change: 82.1 % and 80.5 %. No copy of the old files was kept.
- A document review of the 10 rubrics found sentences that widen or narrow the agreed criteria. The rubrics merge as measured; [ticket 13](13-make-the-failing-judges-agree.md) changes them and measures again.
- Merge: approved by the owner (2026-12-12), once the after-build checks and the full gate pass. The 7 checkers that do not pass merge too, marked as not passed, so the keep-or-drop rule leaves them out.
