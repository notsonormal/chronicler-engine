# Map: Jev in the Quantifier

Labels: wayfinder:map
Status: open

## Destination

The engine has a Connection for decision models, and the Quantifier uses Jev for the parts Jev decides better than an LLM. How Jev and an LLM share the Quantifier's work, including who names a new place, is decided on this map. The result is measured as at least as right as today's Quantifier on a fresh case set and in one whole Game.

## On hold (owner, 2026-12-15)

Nobody works on this map's tickets for now. They stay open.

- **Today, Jev is probably not worth using in the Quantifier (inferred).** [Ticket 03](issues/03-measure-the-quantifier-questions.md) found that Jev ties today's Quantifier on the Room and is 6 to 8 points worse on the Characters present. It is about 13 times faster and about a third of the cost. But the player already reads the Narration while the Quantifier works, the money saved is about 1.5 cents per 100 Cycles, and Jev cannot name a new place, so an LLM call is still needed for every new Room. A second kind of Connection and its fallback cost more than that.
- **The question may come back.** If the engine uses Jev for other things, such as [the game-rules map](../game-rules/map.md), the Connection exists anyway. One Jev request can answer several questions at once, so the Quantifier's questions could join a request the engine already makes. Whether an LLM Quantifier can answer those other questions as accurately is not known.

## Notes

- **Origin (owner, 2026-12-14).** [Decide what happens off the map](../../_closed/prompt-evals/issues/04-moves-off-the-map.md) moved the Jev Quantifier here, because it is several concerns and not one issue: a new kind of Connection, the Quantifier's questions, what happens when Jev fails, the proof, and the share with the game-rules map. The LLM Quantifier learns to name a place off the map first, in [Build added Rooms on the Quantifier](../../_closed/prompt-evals/issues/15-build-added-rooms-on-the-quantifier.md).
- **What is known.** [jev.md](../../_closed/prompt-evals/assets/jev.md) (how to call Jev, its traps, what it judges well) and [jev-quantifier.md](../../_closed/prompt-evals/assets/jev-quantifier.md) (Jev first, then one DeepSeek call after an "off the map" answer: 96.7 % on movement in the clear cases, against 78.5 % for the shipped Quantifier; 0.24 s per Cycle on the map, 1.73 s with the second call). Both measured issue 73's 80 cases only, and the 0.3 threshold was fitted on them. The same request gives a different answer 3.8 % of the time. [Issue 76's survey](../../issues/assets/76-decision-model-usage/survey.md) covers outside practice: Marinara Engine's decision models, and one Noul per option calibrating better than one Choice.
- **The owner's doubt (2026-12-14).** The Quantifier is not a choice between an LLM and a decision model. Even when Jev decides the Room, a new Room needs something that names it, and a mix of Jev and an LLM may make the Quantifier much more complicated. [Decide how Jev and an LLM share the Quantifier's work](issues/05-decide-how-jev-and-an-llm-share-the-quantifier.md) holds that question.
- **Shared with the game-rules map.** This map designs and builds the Connection for decision models; [the game-rules map](../game-rules/map.md) uses it for its rules and keeps the rules. That map's rule applies here too: the engine must still work with no decision model set.
- **Providers (owner, 2026-12-10).** Jev goes through OpenCode Go first, and OpenRouter only if OpenCode Go does not work.
- **Evidence rules.** Mark each claim known, inferred or guessed. Every trial runs through `scripts/eval/`, and a trial that needs something the loop cannot do adds it there with a test (owner's rule, carried from the closed prompt-evals map). Raw output goes to `~/.local/share/chronicler-evidence/jev-quantifier/`; reports go to `assets/`. Quantifier case sets live in `scripts/eval/cases/` and are scored by `scripts/eval/loop.py`.
- **Skills.** `grilling` and `domain-modeling` for the HITL tickets. New words (decision model, Noul, Choice) go into `CONTEXT.md` only when a design ticket settles them.

## Decisions so far

- [Research the decision-model API](issues/01-research-the-decision-model-api.md) — no single API: three wire shapes; Jev is one model among several; a decision Connection needs a provider profile, a wire shape, a model id and pin policy, cost reading and a retry policy; System One first covers OpenCode Go. Report: [decision-model-api.md](assets/decision-model-api.md).
- [Label a second Quantifier case set](issues/02-label-a-second-quantifier-case-set.md) — `quantifier-jev-second`: 84 labelled cases (55 clear, 29 ambiguous; 33 stay, 19 to a map Room, 32 off the map) from other stories than `quantifier-issue73`; the stored answers of today's Quantifier get movement right in 42 of 55 clear cases (selection saw those answers).
- [Measure the Quantifier questions on both case sets](issues/03-measure-the-quantifier-questions.md) — pooled over both sets, Jev's movement ties the shipped Quantifier (91.0 % against 91.7 %; the order flips per set), so ticket 12's 12-point lead does not hold against today's preset. Jev's Characters present are 5.9–8.0 points worse (91–93 % against 99.3 %), and naming both sides in the question does not help. Jev answers in about 0.25 s against 3.28 s, at about a third of the cost. Report: [quantifier-questions.md](assets/quantifier-questions.md).
- [Find why the Quantifier moves a Persona that stays](issues/06-find-why-the-quantifier-moves-a-persona-that-stays.md) — 9 of the 12 wrong stays on the second set are cases whose current place is an added Room, which the Quantifier names again in plain words. Most of these are a property of requests recorded before ticket 15: today's engine lists added Rooms by the name the Quantifier wrote, so they would most likely read as stays. A one-sentence prompt fix helped 1 case and is not shipped. Report: [quantifier-stay-misses.md](assets/quantifier-stay-misses.md).

## Not yet specified

- **What a Cycle does when Jev is late or fails, and how long it waits.** Marinara Engine waits 1.5 s and treats a late answer as no answer. The choices depend on how the Connection reports a timeout and on how the Quantifier's work is shared.
- **Pinning the Jev version.** Answers may change between `jev-1.14` and a later version; whether the Connection names a version and how a change is re-measured.
- **Triggers that ask Jev their condition.** Shared with the game-rules map, once its design asks for it.

## Out of scope

- **Jev as a judge of story text.** [jev.md](../../_closed/prompt-evals/assets/jev.md) found a script or an LLM judge better on every text criterion but the person of a Narration, and Jev gives no reason, so a wrong answer cannot be read. The eval harness's judges stay as they are.
