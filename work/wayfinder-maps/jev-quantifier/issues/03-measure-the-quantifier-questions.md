# Measure the Quantifier questions on both case sets

Type: research (AFK)
Status: resolved
Blocked by: 02

## Question

Which Jev questions give the best Room and Characters answers on both case sets: one Choice over the Rooms against one Noul per Room, and today's Characters question against one that names both sides?

## Context

- **Known.** Jev's Characters list scores between DeepSeek at reasoning "none" and "low" (92.7 % against 85.4 % and 99.2 % on the clear cases, [jev-quantifier.md](../../../_closed/prompt-evals/assets/jev-quantifier.md)). A question that names both sides helped Jev in ticket 02's Persona control. A calibration audit of `jev-1.13` found one Noul per option, normalised, far better calibrated than one Choice ([issue 76's survey](../../../issues/assets/76-decision-model-usage/survey.md)).
- **The threshold.** Fit it on one set and report it on the other.
- **Repeats.** At least 3, because 3.8 % of repeated requests change answer.

## Done when

`../assets/quantifier-questions.md` reports each question design on both sets, with the threshold fitted on one and scored on the other, time per call and cost.

## Answer

Resolved, corrected 2026-12-15. Report: [quantifier-questions.md](../assets/quantifier-questions.md). The first version compared Jev with a shipped baseline built with a defective prompt builder (a stale copy of the old rules after the new preset; the shipped preset file was never affected); every shipped number here is from a corrected, checked re-run. Cost in `list_cost`: $0.4750 for the first round and $0.4084 for the correction, $0.8834 in all. Raw files: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-03/` and `~/.local/share/chronicler-evidence/prompt-evals/ticket-15/remeasure/`.

- **Pooled, Jev's movement ties the shipped Quantifier (known).** Over the 96 clear cases of both sets, each scored with the values fitted on the other: R1 (one Choice) 91.0 %, R2 (one Noul per Room, fitted stay rule) 92.0 %, shipped DeepSeek V4.1 Flash (reasoning low) 91.7 %. Per set the order flips: the shipped Quantifier leads on `issue73` (96.7 % against R1's 90.2 %, 2.7 cases) and Jev leads on `second` (R1 91.5 % against 87.9 %, 2 cases).
- **This contradicts ticket 12's 12-point lead (inferred cause).** Ticket 12 compared Jev with the preset before ticket 15 at reasoning "none". Like for like on `issue73` at reasoning low, the old preset reads 82.9 % against Jev's 90.2 % and the shipped preset 96.7 %. Nothing here isolates which of the two causes counts for how much.
- **Jev's Characters are 5.9 to 8.0 points worse (known).** 91.3–93.4 % against 99.3 %; "both right" 84–85 % against 91.0 %. The question that names both sides (K2) changes the Characters answers more than a repeat does (25 of 492 answers against 4 of 164) but not for the better.
- **R1 needs no fitted Room value; R2 does (known).** R1/K1 still uses a Characters threshold. R2 by argmax is 86.1 %, because it calls 31 % of the `second` stays a move; R2's fitted stay margin moved from +0.15 to +0.20 between sets.
- **The thresholds agree (known).** Characters thresholds fitted on one set were 0.30 or 0.35; the cross-fitted values are the result. 0.35 is the best value read in-sample on both sets, but it beats 0.30 by less than one case, so I keep 0.30 for K1 (useful range 0.30–0.40).
- **Jev is faster and cheaper (known).** One at a time: 0.24–0.25 s median (p90 0.27–0.38 s) per call at about $0.00009, against 3.28 s (p90 5.49 s) and $0.00029 for the shipped Quantifier; Room questions in a request do not move the Characters answers.
- **Recommendation (beyond the ticket; inferred): R1 and K1 for the Room, and do not give the Characters to Jev.** What the LLM still does is [ticket 05](05-decide-how-jev-and-an-llm-share-the-quantifier.md)'s decision. Unverified claims are listed in the report.
