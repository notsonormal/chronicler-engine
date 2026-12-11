# Decide how a judge is used, and check it against the owner

Type: grilling (HITL)
Status: open
Blocked by: 06, 07, 08

## Question

For a prose question that no script can score, which judge model and rubric does the loop use, and does the judge agree with the owner's blind reading on a sample?

## Context

- **Earlier judges (known).** The Layout trials pilot used Opus as one judge per story ([judge prompt](../../layout-trials/assets/judge-prompt-pilot.md), "an example, not a standard"). Issue 59 had two other models rate each answer blind; GLM 5.3 lost all 72 verdicts at `max_tokens: 400` and worked at 3000 with low reasoning.
- **Gap (survey, [survey.md](../../../issues/assets/74-prompt-eval-loop/survey.md)).** No rule says when a judge is used, how many judges, or how a disagreement is settled.
- The rubric comes from [Write what good output looks like for each call and voice](06-good-output-per-call-and-voice.md).

## Done when

The agreement between judge and owner is measured on a sample. A judge that does not agree well enough is not used, and those questions stay with the owner's reading.
