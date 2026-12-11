# Survey how people use Jev and other decision models

Source: the owner, 2026-12-10. He asked for a simple check of how people use Jev and similar decision models online.

## Why

- **What we know is from our own tests (known).** Ticket 02 of the [Prompt evals map](../../wayfinder-maps/prompt-evals/map.md) tested Jev on our data ([jev.md](../../wayfinder-maps/prompt-evals/assets/jev.md)). Its outside sources were a benchmark paper and the vendor's docs. We do not know how other people use such models, or which uses work for them.
- **Who reads it.** [Build and check the judges](../../wayfinder-maps/prompt-evals/issues/07-build-and-check-the-judges.md), [Measure a Quantifier that asks Jev first](../../wayfinder-maps/prompt-evals/issues/12-measure-a-quantifier-that-asks-jev-first.md), and the exploration of [issue 75](../in-progress/75-task-explore-new-uses-of-the-quantifier-and-fast-decisions.md).

## Steps

1. A researcher writes `../assets/76-decision-model-usage/survey.md`. It covers how people use Jev and similar models: as judges, as routers or gates in agent pipelines, as state trackers, and in games, roleplay or interactive fiction. It says what works and what fails in those reports, and gives tips on how to write the questions. Each claim has its source and date, and anecdotal evidence is marked.

## Comments

**2026-12-10, coordinator: done.** [survey.md](../assets/76-decision-model-usage/survey.md) cites 47 sources, 37 of them primary. Each claim has its source, its date and an epistemic label. I checked two claims at their sources: Marinara Engine's decision-model page, and the calibration audit's README.

- **Marinara Engine already ships decision models (known, checked at https://marinaraengine.net/docs/connections/decision-models/, 2026-12-11).** Its example statement is "Does the latest message move the scene to a new place?". It also asks who is in the scene before each reply, checks lorebook entries, and picks who speaks next in a group chat. Its defaults: a threshold of 0.5, a time limit of 1.5 s per statement, a late answer counts as no answer and the feature falls back, and consent, content warnings and safety never depend on a decision. So a Jev-first Quantifier moves Chronicler toward the family, not away from it (`VISION.md`).
- **Choice against one Noul per option (known, checked at https://github.com/MohitSV/jev-calibration-audit).** On `jev-1.13`, Choice probabilities are poorly calibrated. One Noul per option, normalised, cut the Brier error from 0.067 to 0.003. The same audit says Choice ranks as well as Noul. The Quantifier reads only the top Room, so this is a candidate to try, not a reason to change the design (inferred).
- **The judge result is thin (inferred).** LangChain's "500 of 500 pass/fail right" comes from 5 agent runs, each repeated 100 times. That shows Jev is consistent. It is weak evidence of accuracy.
- **A gap no source fills (known, survey).** No one has published a measure of a decision model that tracks story state over a long Game.

