# Measure the Quantifier questions on both case sets

Type: research (AFK)
Status: claimed
Blocked by: 02

## Question

Which Jev questions give the best Room and Characters answers on both case sets: one Choice over the Rooms against one Noul per Room, and today's Characters question against one that names both sides?

## Context

- **Known.** Jev's Characters list scores between DeepSeek at reasoning "none" and "low" (92.7 % against 85.4 % and 99.2 % on the clear cases, [jev-quantifier.md](../../prompt-evals/assets/jev-quantifier.md)). A question that names both sides helped Jev in ticket 02's Persona control. A calibration audit of `jev-1.13` found one Noul per option, normalised, far better calibrated than one Choice ([issue 76's survey](../../../issues/assets/76-decision-model-usage/survey.md)).
- **The threshold.** Fit it on one set and report it on the other.
- **Repeats.** At least 3, because 3.8 % of repeated requests change answer.

## Done when

`../assets/quantifier-questions.md` reports each question design on both sets, with the threshold fitted on one and scored on the other, time per Cycle and cost.
