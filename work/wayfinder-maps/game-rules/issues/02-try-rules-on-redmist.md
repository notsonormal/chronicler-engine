# Try a rule set for Redmist Estate on stored Narrations

Type: research (AFK)
Status: open
Blocked by: 01

## Question

Can a decision model tell, from stored Redmist Narrations, when a rule's condition becomes true? The rules are relationship meters, flags, Triggers that ask a question, and good and bad endings. Which kinds of rule work, which do not, and how often is an answer wrong?

## Context

- The owner suggested adding relationship meters and endings to Redmist Estate (owner, 2026-12-12). Redmist has stored Narrations, so this test needs no new play.
- Draft a small rule set on paper for Redmist: two or three meters (for example trust between the Persona and each of two Characters), a few flags or clues, two or three Triggers that ask a question, and two endings. Write each as the typed questions it needs (yes or no, a choice, or a place on a scale), with the time each one is asked (after each Narration). Use the options report's A4, A6, B2 and K2 as the starting point, and take in what ticket 01 decided.
- Label the right answer for each question on a sample of stored Narrations, then run Jev over them. Report, for each kind of rule: how often the answer is right, how often it changes when asked again, and the cost and time per turn. Also report what a wrong answer would do in play: a meter that drifts, a Trigger that fires too early, an ending that ends a Game by mistake.
- Jev's API and its traps: [jev.md](../../../_closed/prompt-evals/assets/jev.md). The scripts of [ticket 12 of prompt evals](../../../_closed/prompt-evals/issues/12-measure-a-quantifier-that-asks-jev-first.md) (`~/.local/share/chronicler-evidence/prompt-evals/ticket-12/`) show a working client. Budget: $2.
- Outside check: label the right answers before running any model, and freeze the labels with a checksum.

## Done when

The pack `assets/redmist-rules-trial.md` holds the rule set, the labels, the results for each kind of rule, and a labelled recommendation of which kinds of rule are worth designing. Its scripts and raw output are in the evidence folder.
