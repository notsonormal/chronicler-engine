# Measure the Quantifier questions on both case sets

Type: research (AFK)
Status: resolved
Blocked by: 02

## Question

Which Jev questions give the best Room and Characters answers on both case sets: one Choice over the Rooms against one Noul per Room, and today's Characters question against one that names both sides?

## Context

- **Known.** Jev's Characters list scores between DeepSeek at reasoning "none" and "low" (92.7 % against 85.4 % and 99.2 % on the clear cases, [jev-quantifier.md](../../prompt-evals/assets/jev-quantifier.md)). A question that names both sides helped Jev in ticket 02's Persona control. A calibration audit of `jev-1.13` found one Noul per option, normalised, far better calibrated than one Choice ([issue 76's survey](../../../issues/assets/76-decision-model-usage/survey.md)).
- **The threshold.** Fit it on one set and report it on the other.
- **Repeats.** At least 3, because 3.8 % of repeated requests change answer.

## Done when

`../assets/quantifier-questions.md` reports each question design on both sets, with the threshold fitted on one and scored on the other, time per Cycle and cost.

## Answer

Resolved. Report: [quantifier-questions.md](../assets/quantifier-questions.md). Jev: 2128 requests (plus 372 in two smoke runs) and the DeepSeek baseline of 984 answers (the loop runs two prompts); $0.475 of `list_cost` in all. Raw files: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-03/`.

- **Jev's movement ties the shipped Quantifier; it does not beat it (known).** Pooled over the 96 clear cases of both sets, each scored with the values fitted on the other: R1 (one Choice) 91.0 %, R2 (one Noul per Room, fitted stay rule) 92.0 %, shipped DeepSeek V4.1 Flash (reasoning low) 92.0 %. Ticket 12's 12-point lead was against the preset before ticket 15.
- **Jev's Characters are 6 to 8 points worse (known).** 91.3–93.4 % against 99.0 %; "both right" 84–85 % against 91.7 %. The question that names both sides (K2) did not help (92.7 % and 91.3 % against 93.4 % and 92.4 %).
- **R1 needs no fitted value and R2 does (known).** R2 by argmax is 86.1 %, because it calls 31 % of the `second` stays a move. R2's fitted stay margin moved from +0.15 to +0.20 between sets. R1's fitted rule is unstable (a gain of 11 stay points costs 33 off-map points).
- **Thresholds carry over (known).** Characters thresholds fitted on one set were 0.30 or 0.35 on the other; the clear-case Characters score is highest at 0.35 on both sets for R1 K1, and 0.3 is 1.2–1.6 points below it.
- **Jev is faster and cheaper (known).** 0.25 s median and 0.34–0.38 s p90 per Cycle at about $0.00009, against 3.6 s, 8.1 s and $0.00024 for the shipped Quantifier; Room questions in a request do not move the Characters answers.
- **Recommendation (inferred): R1 and K1 for the Room, and do not give the Characters to Jev.** What the LLM still does is [ticket 05](05-decide-how-jev-and-an-llm-share-the-quantifier.md)'s decision. Unverified claims are listed in the report.
