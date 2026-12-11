# How people use Jev and other decision models

Ticket 76, written 2026-12-11. The question: how do people use TypeSafe's Jev and similar small decision models, and what works or fails for them?

## Short answer

- **The main public use is a bounded decision inside ordinary code, not an agent step (known).** People ask for one Choice over a closed list, or a handful of Nouls, and let the code branch. TypeSafe sells exactly this and calls it "AI-powered software, not agents" (https://docs.typesafe.ai/concepts/how-to-build-with-system-one, read 2026-12-11). The largest body of examples, more than 700 entries in one community list (P34; a second list claims 997), is mostly this shape: triage, routing, gating, tagging, ranking, context pruning.
- **As a judge it works on a binary or bounded rubric, and it is cheap and steady (known, one third-party experiment).** LangChain ran Jev against GPT-5.6 Luna, GPT-5.6 Terra and Claude Sonnet 4.6 on 5 fixed agent runs, 100 repeats each. Jev matched the human oracle on all 500 binary pass/fail decisions, and its score variance was 92 to 913 times lower than the LLM judges, at $0.00035 a call (https://www.langchain.com/blog/jev-agent-evals-langsmith, September 2026). The same post says low cost also scales a wrong judge, so human review stays.
- **As a router or gate it is the published pattern, and the published numbers are good (known, vendor and OpenRouter).** OpenRouter's own cookbooks give a cascade where a cheap model drafts, Jev checks the draft against the retrieved text, and the frontier model runs only on failure: on a 50-question benchmark it shipped the same zero wrong answers as always using the frontier model, at about 7 % of the cost (https://openrouter.ai/docs/cookbook/evaluate-and-optimize/jev-verified-cascade, read 2026-12-11). A second cookbook turns a tool-call guard into approve, block or review from three Nouls, for under $0.0001 a call.
- **Its promises about probability are the weak part (known, two independent audits).** Jev 1.13 gave a hidden fair coin 0.83 to 0.93 on "heads", and a hidden fair die face 1 on all 400 trials with a mean reported probability of 82.9 % (https://github.com/MohitSV/jev-calibration-audit, 2026-10-04; https://news.ycombinator.com/item?id=49816899, 2026-09-23). Stated base rates move Choice in a step, not in proportion. Noul is much better than Choice: one Noul per option, normalised, cut held-out Brier error from 0.067 to 0.003 (same audit; the paper is P21).
- **The people who ship it in games and roleplay make the model the referee of a decision the writer must not make (known, several projects).** A SillyTavern extension freezes Jev's rulings before the prose model runs, so "the writer never grades its own homework" (https://github.com/dkauser12/rp-director, read 2026-12-11). Marinara Engine ships decision models as a first-class setting for exactly our Quantifier questions, "Does the latest message move the scene to a new place?", "who is in the scene", and lorebook activation (https://marinaraengine.net/docs/connections/decision-models/, read 2026-12-11).
- **Good single decisions do not add up to a finished task (known, one benchmark).** In a 100-puzzle grid benchmark where Jev picks one move per step, it picked an optimal move in 90 % of 495 fixed positions but finished only 57 of 100 games (https://github.com/Exemocaro/System-One-Control-Bench, listed at https://github.com/yibie/awesome-jev, read 2026-12-11, community-run).
- **What fails is consistent across reports:** exact words and counting, true randomness, comparing two things unless the question names both sides, image order in "which is best", and any task that needs a step of reasoning. Most of that matches our own measurements in [jev.md](../../wayfinder-maps/prompt-evals/assets/jev.md).

## What we already measured (do not repeat here)

[jev.md](../../wayfinder-maps/prompt-evals/assets/jev.md) reports 1,203 calls of Jev 1.14 on our data and $0.0687. It found Jev a good judge of a small, closed decision (94.3 % on movement with an `off_map` Noul, 92.7 % on Characters at a threshold of 0.3) and a bad judge of the exact words of a text (24.3 % of the copies a 3-word rule finds). Repeated calls differ in 3.8 % of cases. Option order moved nothing beyond that noise. No call was refused on mature text. This survey does not rerun any of that. It reports what others found.

## Method and what the labels mean

Primary sources first: TypeSafe docs and blog, OpenRouter docs, cookbooks and model list, the vendors of neighbouring decision models, model cards and papers for small judges, and the code and notes of projects that call Jev. Community reports (Reddit, Hacker News, curated lists, personal blogs) come second and are marked anecdotal. Each claim gives a URL and a date. One live call to the OpenRouter model list on 2026-12-11 gave the prices in the model table. I made no paid model calls.

Labels: **known** means a source states it. **Inferred** means I draw it from sources. **Guessed** means it is my guess. **Anecdotal** means a person reports it without a method I can check.

Two limits on the evidence. First, several of the public projects are days old and machine-written; the curated list that collects them warns about "same-day bulk submissions" itself. Second, the vendor numbers are vendor numbers: OpenRouter's cookbooks and TypeSafe's blog come from the sellers, and LangChain sells the eval tooling it tested with.

## Sources

### Primary

| # | Source | Date | What it is |
|---|---|---|---|
| P1 | https://docs.typesafe.ai/concepts/system-one | read 2026-12-11 | The four primitives, no prose, "calibration does not guarantee that an individual answer is correct" |
| P2 | https://docs.typesafe.ai/concepts/how-to-build-with-system-one | read 2026-12-11 | TypeSafe's build guide: decompose state and questions, combine in code, route on uncertainty |
| P3 | https://docs.typesafe.ai/primitives/noul | read 2026-12-11 | Reading a Noul, thresholds 0.7 and 0.3, wording rules, one Noul per condition |
| P4 | https://docs.typesafe.ai/models | read 2026-12-11 | $0.042 per million input tokens, output free, 64 K per request, 32 K per question |
| P5 | https://typesafe.ai/blog/introducing-system-one-models-and-jev | 2026-09-15 | Launch post: RLCD, the Doom demo at about 10 decisions a second and $7 an hour |
| P6 | https://typesafe.ai/blog/jev-1-14 | 2026-10-14 | 1.14 release: images, Box, danger-zone context |
| P7 | https://openrouter.ai/docs/guides/features/decisions | read 2026-12-11 | The Decisions API, the `refusal` answer, the model families |
| P8 | https://openrouter.ai/docs/guides/community/jev | read 2026-12-11 | "22 decision models from 13 makers" as of 2026-10-16; cookbook index |
| P9 | https://openrouter.ai/docs/guides/routing/routers/jev-router | read 2026-12-11 | Jev Router: Jev picks the model and the reasoning effort per request |
| P10 | https://openrouter.ai/docs/cookbook/building-agents/gate-tool-calls-with-jev | read 2026-12-11 | Approve, block or review from three Nouls, under $0.0001 a call |
| P11 | https://openrouter.ai/docs/cookbook/evaluate-and-optimize/jev-verified-cascade | read 2026-12-11 | Draft, verify, escalate: same zero wrong answers at about 7 % of cost on 50 questions |
| P12 | https://openrouter.ai/api/v1/models?output_modalities=decisions | 2026-12-11 | 48 decision models with prices and context, fetched live |
| P13 | https://docs.liquid.ai/guides/decision-model-guide | read 2026-12-11 | Liquid's migration table, LLM pattern to primitive, including "LLM-as-judge replacement" |
| P14 | https://blog.cloudflare.com/clef-decision-models/ | 2026-10-01 | Clef, open weights under Apache 2.0, Jev-API compatible |
| P15 | https://docs.inceptionlabs.ai/capabilities/decisions | read 2026-12-11 | Mercury Decide on `POST /v1/decisions` |
| P16 | https://marinaraengine.net/docs/connections/decision-models/ | read 2026-12-11 | Marinara Engine's decision-model feature: statements, thresholds, time limits, wrong-answer plan |
| P17 | https://www.langchain.com/blog/jev-agent-evals-langsmith | September 2026 (it advertises a 2026-09-22 livestream) | Jev as an agent-eval judge against three LLM judges |
| P18 | https://oumi.ai/blog/jev-vs-fine-tuning-banking77 | 2026-09-28 | Jev 79 % zero-shot, 92.4 % with 24 retrieved examples; fine-tuned 4B at about 93 % |
| P19 | https://oumi.ai/blog/how-to-build-a-decision-model-like-jev | 2026-10-19 | How a decision model works: one readout token, 255 options, 2 to 10 score levels |
| P20 | https://github.com/MohitSV/jev-calibration-audit | 2026-10-04 | Exact-target audit of Jev 1.13 and three open models |
| P21 | https://doi.org/10.5281/zenodo.23175660 | 2026-10-06 | The audit as a paper |
| P22 | https://huggingface.co/prometheus-eval/prometheus-7b-v2.0 and https://arxiv.org/abs/2405.01535 | 2024-05-02 | Prometheus 2: open 7B and 8x7B evaluator, absolute and pairwise |
| P23 | https://huggingface.co/flowaicom/Flow-Judge-v0.1 | 2024-09 | Flow Judge, 3.8B, Phi-3.5-mini, 8 K context, rubric scores |
| P24 | https://huggingface.co/PatronusAI/glider | 2024-12 | Glider, Phi-3.5-mini judge, arbitrary rubric, 8 K context |
| P25 | https://huggingface.co/PatronusAI/Llama-3-Patronus-Lynx-8B-Instruct | 2024-07 | Lynx: hallucination judge for RAG |
| P26 | https://docs.galileo.ai/concepts/luna/luna, https://evalengineering.galileo.ai/eval-engineering-book/scaling-evals-with-slms and https://arxiv.org/abs/2602.18583 | 2026-02-20 | Luna-2: single-token graders that return log-probabilities, sub-50 ms claimed |
| P27 | https://huggingface.co/ibm-granite/granite-guardian-3.1-2b | 2024-12-18 | Granite Guardian: risk detection in prompts and responses |
| P28 | https://www.lmsys.org/blog/2024-07-01-routellm/ and https://arxiv.org/html/2406.18665v2 | 2024-07-01 | RouteLLM: cost cuts of 85 % on MT Bench at 95 % of GPT-4 quality |
| P29 | https://docs.notdiamond.ai/docs/what-is-model-routing | read 2026-12-11 | Not Diamond: trained routers, legacy API retired 2026-12-16 |
| P30 | https://github.com/saembit/jeff-ink | read 2026-12-11 | Interactive fiction over inkjs: one Choice over the story's own choices plus none, two Nouls |
| P31 | https://github.com/dkauser12/rp-director | read 2026-12-11 | SillyTavern extension: Jev rules before the writer runs |
| P32 | https://github.com/mossyfield/ST-jeved | read 2026-12-11 | SillyTavern extension: sensors, rules, lists, rerolls |
| P33 | https://github.com/valentynkit/jev-plays-pokemon-red | 2026-09-22 | Pokémon Red: code owns the route, Jev picks the branches, Brier score kept |
| P34 | https://github.com/yibie/awesome-jev (and https://github.com/heyjunpenn/awesome-jev, which claims 997 projects) | read 2026-12-11 | Curated list of more than 700 entries in 16 categories, 30 of them in "Game & Simulation"; the list itself warns about bulk, machine-written submissions |
| P35 | https://github.com/Exemocaro/System-One-Control-Bench | read 2026-12-11 | 100 key-and-door puzzles, one Choice per move; 90 % optimal moves, 57 games finished |
| P36 | https://opencode.ai/docs/console/go | read 2026-12-11 | OpenCode Go: subscription access, including Jev 1.14 at $0.042 per million input |
| P37 | https://github.com/SSSHHHTTTUUUR/jev-proxy | read 2026-12-11 | Loopback proxy that sends coding-agent decision points to Jev |

### Community and secondary (anecdotal unless the entry says otherwise)

| # | Source | Date | What it is |
|---|---|---|---|
| C1 | https://news.ycombinator.com/item?id=50072702 | 2026-10-13 | Ask HN: "Anyone using Jev / other decision models? What for?", seven answers |
| C2 | https://news.ycombinator.com/item?id=49717558 | 2026-09-15 | Launch thread, about 1,989 points and 520 comments |
| C3 | https://news.ycombinator.com/item?id=49816899 | 2026-09-23 | "Jev Can't Be Calibrated": coin and die tests, with author replies |
| C4 | https://news.ycombinator.com/item?id=49845172 | 2026-09 | Show HN: Jev Plays Pokémon Red, and the "the harness does 99 % of the work" objection |
| C5 | https://www.reddit.com/r/SillyTavernAI/comments/1wl7uje/ | 2026-09-20 | "Jev might be the next frontier for improving roleplays" |
| C6 | https://www.reddit.com/r/LocalLLaMA/comments/1wmyvzp/ | 2026-09-22 | "Jev is very good. Your own data is better." |
| C7 | https://www.reddit.com/r/LocalLLaMA/comments/1x2cyy4/ | 2026-10-10 | Reported dialogue-attribution test: Jev 97.6 %, fine-tuned D1 93.6 % off-book |
| C8 | https://agentjournal.dev/blog/llm-judge-vs-feature-extraction/ | read 2026-12-11 | One direct Jev question beats 12 to 14 scored dimensions on three tasks |
| C9 | https://www.fratepietro.com/2026/how-to-build-a-decision-model-like-jev/ | 2026-10-19 | Third-party reading: 1.13 gave 0.99 Red on a soft target, 1.14 gave 0.52 |
| C10 | https://systemonemodels.org/examples/discussions/introducing-system-one-models-and-jev-hacker-news-launch/ | read 2026-12-11 | A summary site for the launch thread; not primary |

## What Jev is, and what the four answer types are for (known)

Jev reads a `state` and answers named typed questions. It writes no prose, no reasoning trace and no explanation. The answer types are Noul (the probability of yes), Choice (one option out of a closed list, plus a probability for each option and a confidence), Score (a position on 2 to 10 ordered levels with a probability per level) and Box (four edges in an image, added in 1.14 on 2026-10-14, with image input) (P1, P4, P6, P19).

- Price is $0.042 per million input tokens and output is free (P4, and the live model list P12 gives the same number). Context is 64 K per request and 32 K per question, raised to 262 K with `TypeSafe-Danger-Zone-Long-Context` (P4, and our own reading in jev.md).
- Choice takes at most 255 options; a long option description eats the room, so about forty long plot summaries is the practical ceiling (P19; TypeSafe's own `infinite_cardinality_choice` cookbook says the same: https://github.com/typesafe-ai/typesafe-public-examples, read 2026-12-11).
- A Noul has no separate confidence field, because the probability is the whole answer (P3).
- The docs state their own limit plainly: calibration is measured across groups, and "it does not guarantee that an individual answer is correct" (P1).
- By 2026-12-11 OpenRouter listed 48 decision models behind the same API, from 13 or more makers (P12; P8 said 22 on 2026-10-16). The endpoint and the four answer types are becoming a standard, and code written against them can change `model` and keep the rest.
- Anecdotal, the launch thread: the argument was not whether a model can classify, which is old, but whether the typed API is the right shape. The thread's most-repeated point was that a typed answer cannot be malformed but can still be wrong (C2, C10, 2026-09-15). That is the same point our own test makes from the other side.

### How the answer types get used in practice

| Type | The use people put it to | Evidence |
|---|---|---|
| Noul | A gate or a checklist: one condition per question, combined in code. The most-used type in reports. | P2, P3, P10, P20 |
| Choice | A closed set: a category, a tool subset, an authored story choice, the next Room. | P8, P10, P30, P35 |
| Score | A rubric level or a small ordered scale, or a per-item ranking score. | P17, P30, P34 |
| Box | Locate one thing in an image. Early, and only Jev 1.14 and a few others. | P8, P12 |

## Use 1: as a judge or eval scorer

**What works (known, one careful third-party experiment).** LangChain's LangSmith team asked whether Jev is a third kind of agent evaluator, next to code checks and LLM judges. They froze 5 weather-agent runs, asked two signals per run (a quality score and a binary pass/fail), and asked a human to label the same runs as an oracle. Each judge ran 100 repeats (P17, September 2026).

- Jev matched the oracle on all 500 binary decisions. GPT-5.6 Terra matched 99.8 %, GPT-5.6 Luna 96.4 %, Claude Sonnet 4.6 80.0 %.
- Jev's mean per-case score variance was 0.0000149. Luna was 433 times higher, Terra 913 times, Claude 92 times.
- Jev cost $0.00035 a call in that run.
- The authors are careful about cause: "this experiment cannot tell us why Jev's scores varied less", and they warn that a cheap, consistently wrong judge produces bad feedback at scale. So human review stays in the loop.

**What works (known, a second source).** A blog with a named method compares one direct Jev question per row against scoring 12 to 14 Jev dimensions and combining them with locally fitted weights, on three classification tasks, and finds the single question better: 0.9076 against 0.8373 on one of them (C8, read 2026-12-11, secondary but with numbers). Inferred: a broad "score the quality" rubric is the wrong shape for this model; a narrow question is the right one, which is what TypeSafe's own guide says (P2).

**What the field calls this shape.** Galileo's Luna-2 is a small model trained for evaluation metrics that returns log-probabilities in one token instead of writing a verdict, and its paper argues that multi-token LLM judges are "slow, expensive, and operationally non-deterministic" (P26, 2026-02-20). Liquid's guide lists "LLM-as-judge replacement" as a headline use of decision models (P13). So the "small judge that returns a number" is a product category, not only a Jev trick.

**What fails (known).** Jev gives no reason. Every source that uses it as a judge pairs it with something else for diagnosis, or reads the probabilities. Our own verdict is the same: a judge that says "no" cannot tell the owner what to change in a prompt.

**Older, still-used judges for comparison (known).** Prometheus 2 (7B and 8x7B, absolute and pairwise, custom rubric, 2024-05), Flow Judge (3.8B, Phi-3.5-mini, 8 K context, 2024-09), Glider (Phi-3.5-mini, arbitrary rubric, 183 metrics and 685 domains in training, 2024-12), Lynx (8B, RAG hallucination only, 2024-07) and Granite Guardian (2B, risk detection, 2024-12) are all generative judges: they write a verdict or a score in text, and you parse it. Their published cases are rubric grading and safety, not a fast gate. Inferred: they are the fallback when a decision model's closed answer space does not fit the judgement.

**The alternative is your own small model (one vendor experiment, one anecdote; Oumi sells fine-tuning).** Oumi fine-tuned a 4B model on BANKING77 in about 30 minutes and reached about 93 %, against Jev's 92.4 % with 24 retrieved examples and 79 % without (P18, 2026-09-28). A community post with the same conclusion is titled "Jev is very good. Your own data is better" (C6, 2026-09-22, anecdotal). Inferred: Jev avoids training and a retrieval step only if the categories move; when the taxonomy is stable and labelled data exists, a fine-tune is the simpler production path. For Chronicler the categories are ours and stable (Rooms, Characters, criteria), but the labelled data is not there yet, which is what issues 07 and 12 would build.

## Use 2: as a router, gate or cascade in an agent pipeline

This is the most-documented use, and it has the clearest numbers.

**The cascade (known, vendor).** OpenRouter's cookbook "Cut LLM Cost with a Jev-Verified Cascade" drafts an answer with a cheap model, sends question, excerpts and draft to Jev, and asks one Choice: `supported`, `unsupported` or `declined`, with a confidence. The draft ships when the verdict is `supported` at or above `ACCEPT_CONFIDENCE = 0.8`; otherwise a frontier model rewrites and is checked again; if that fails too, a person gets it (P11). On the 50-question worked example the cascade "shipped the same zero wrong answers as running Astra on every question, at about 7 % of the cost". The page also tells you how to tune: start at 0.8, raise to 0.9 if a wrong `supported` shipped, lower to 0.7 if the handoff queue is mostly correct answers. Guessed: the 50 questions are the author's own and are not a benchmark.

**The gate (known, vendor).** "Gate Agent Tool Calls with Jev" replaces a blanket human-approval rule with three Nouls per tool call (is the call in scope, is it destructive, does the ticket support it), and maps fixed thresholds to `approve`, `block` and `review` (P10). The cost is "under $0.0001 per call in our runs". The pattern is strictly three-way: the middle band goes to a person, never to a guess. The code fails closed: a missing answer or a number outside 0 to 1 throws, so a broken check never becomes an approval.

**The product form (known).** OpenRouter sells `typesafe/jev-router`: Jev reads the request and picks a model and a reasoning effort from a low, medium or high cost tier, with include and exclude model lists (P9). NVIDIA's NeMo Switchyard traffic router can also use Jev (listed in P34, read 2026-12-11). So routing is the use that vendors productised first.

**What people report (anecdotal, C1; one tool, P37).**
- A video-editor developer uses Jev to choose which subset of 100+ tools to send to the LLM, and to classify whether the user is saying hello or asking for work.
- One person replaced a small LLM ranker in a dynamic context loader with Jev and reports 5 to 10 seconds saved per round, "no precision loss", and a smaller bill. That is a cascade with a ranker in the Jev seat.
- Another reimplemented Claude Code's auto mode, moved prompt-injection detection "from llm judges to classifier judge", and ranks web_search results with it.
- A coding-agent proxy sends its decision points to Jev: the `jev-proxy` repo calls it "a separate judge" for discrete decision points (P37).

**The older routers for comparison (known).** RouteLLM trained routers on Chatbot Arena preference data and reports cost cuts of over 85 % on MT Bench, 45 % on MMLU and 35 % on GSM8K at 95 % of GPT-4 quality (P28, 2024-07-01). Not Diamond trains a custom router on your evaluation data and predicts which candidate model gives the best answer for the lowest cost (P29). Both are trained routers that score queries; Jev Router is a decision model used as one. Inferred: the difference matters for auditability, because a Jev route can be logged with the questions it was asked, and a trained router returns only its prediction.

**What fails (reported, not verified).** A run over 33,047 catalog entries, 164 queries and 9,831 graded pairs is said to have found that Jev reranking alone did not beat vector retrieval (listed in P34 as "Jev reranking is not a free win", an X post, 2026-10; I could not open the post, so treat the number as reported by the list, not known). Inferred: Jev is a judge of a pair, not a substitute for a retrieval score.

## Use 3: as a state tracker or extractor

**The closest external match to our Quantifier is Marinara Engine (known, shipped product).** Marinara documents decision models as an optional feature that answers yes/no questions about the story: "Does the latest message move the scene to a new place?" is their own example. The model is used for agent activation questions, prompt statements, lorebook Require and Trigger checks, who speaks next in a group chat, "who is in the scene" before each reply in a merged roleplay group, and roleplay scene boundaries for memory recall (P16, read 2026-12-11). Its design choices are worth reading as a list of hard-won defaults:

- Each answer is a probability that code compares with a threshold; Choice is one answer from a short list.
- The default threshold is 0.5 for TypeSafe, OpenRouter, a custom System One server and chat models, and 0.1 for its own Open-Jev model. It warns that "probabilities are not comparable between models" and that the same example can score 0.99 on one and 0.2 on another.
- For local chat models it asks one yes/no question per statement and reads one token's probabilities, because a chat model's log-probabilities are the only number available. A runtime with no log-probabilities "answers a flat 1 or 0".
- Time limits are per statement: 1.5 s for TypeSafe or OpenRouter, 4 s for a local chat model, and a late answer counts as no answer. It says some hosted services answer slower than 1.5 s "which makes decisions look randomly broken".
- The state is a fixed window: the last 5 messages for statements, the agent's Scan Depth for activation, plus a roster of names and 300 characters of each character's description for the scene question. Older messages drop first.
- Its "Plan for wrong answers" says: use a decision to fine-tune a reply, never for something the chat cannot do without; do not gate consent, content warnings or safety instructions on a decision; give an activation question a bypass after N messages so a model stuck on "no" cannot silence an agent forever.

**What fails (known, same page).** A rejected or over-budget request gives no answer. Statements go one at a time on a local server. A thinking model that cannot answer in one word needs a separate setting, and the answer then takes seconds. Guessed: these are the failures of any state tracker that puts a model in the loop, not of Jev alone.

**Extraction is a neighbouring product, not Jev's job (known).** OpenRouter serves a separate Extractions API with `text`, `number`, `date`, `list` and `estimate` fields (P7), and Liquid's d1 adds `Text`, `Number`, `Date` and `Spans` answers (P13). Jev's four types are decisions, not field extraction. Inferred: a state tracker that needs to copy a name or a number out of the text should use an extraction model or a parser, and keep Jev for yes/no and Choice.

**Aggregate state at scale (anecdotal, P34).** One project asks 60 Score questions and 7 Noul moderation checks per batch of 10,000 synthetic personas, then batches Choice questions in waves of 600 to 3,000. That is the "many questions over one state" pattern at its largest, and it is community code, not a measured result.

## Use 4: in games, roleplay and interactive fiction

This is where the closest neighbours to Chronicler live, and the pattern is stable: **code owns the world, the decision model owns the referee's call, and the writer model writes.**

**Interactive fiction (known).** `jeff-ink` wraps an inkjs story so the player types instead of clicks. Each typed line becomes one request: a Choice over the story's current authored choices plus a `none` option, and two Nouls ("are they asking for help", "are they talking about something outside the story"). Nothing is generated, so the story can only go where the author wrote it to go. Defaults are a threshold of 0.5 for the winning choice, 6 lines of recent context, and optional extra Nouls per project (P30). The author says it "may not be perfect but it's better than nothing", which is the honest summary of a Jev parser.

**Roleplay, SillyTavern (known, two extensions).**
- `rp-director` makes Jev the referee. Each turn: find the exact sentence that is the player's move, route it (your attempt, an order to a character, or a hand-off), rule one probability that the move succeeds and pass it through an editable outcome table with optional dice, place each character on the genre pack's meters, record whether a secret was revealed, and pick the lorebook entries. The ruling is frozen before the writer runs and handed to the writer as instructions, "not suggestions". Anything the judge cannot pin down is left unruled, and the writer is simply not told a ruling (P31). Cost is 1 request per turn with no move, 3 for an attempt, about a third of a second each.
- `ST-jeved` gives the user sensors (Score over 2 to 10 steps, Choice over 2 to 255 options, Noul) and rules that fire when conditions match on N of the last M messages. Actions are: nudge the prompt, reroll the reply once, add or remove a list entry, or run an STscript. A sensor repeats over a list, one answer per entry in the same call. It waits at most 3 seconds and then sends the reply with no instruction (P32).
- The Reddit post that started this line of work reports Jev at about 200 ms and $0.0005 a call, "roughly equivalent to high Luna/Terra", and stresses that Jev "cannot write prose" (C5, 2026-09-20, anecdotal).
- A separate anecdote is worth our attention because it cuts against our own result. A commenter reports Jev at 97.6 % on attributing each line of dialogue in novels to the right speaker, against 93.6 % for a 3B model fine-tuned on 10,000 lines (C7, 2026-10-10, in a removed thread, so treat it as a claim). Our own test found Jev at chance on "does the Narration give Julian a line to speak" until the question named both sides. Inferred: the two results agree if the novel question named the speaker, which is the "name both sides" rule again, and they disagree about whether that rule is enough for attribution.

**Games (known, community code).**
- TypeSafe's own launch demo plays Doom at about 10 decisions a second for about $7 an hour, on a structured state, and the post adds that "a non-AI doom bot could play better" (P5, 2026-09-15).
- Jev Plays Pokémon Red reads game memory into a typed snapshot, keeps the goal stack and the route in code, and calls Jev only where the game branches, with a Brier score over faint predictions (P33). The Show HN thread objected that the harness builds the collision grid and runs A* and so "does 99 % of the work" (C4). Inferred: both statements are true at once. That is the intended split, and it is also why such demos say little about the model.
- A chess project makes every legal move an option of one Choice, so an illegal move is impossible rather than unlikely, and shows a live panel that scores each claimed confidence against a one-ply material check (P34). A Kotlin NES emulator does the same with an open model behind the Jev interface: 900 logged decisions at about 400 ms never once answered off the menu (P34).
- `Jevtown` runs a 10,000-persona audience simulation on Score and Noul questions (P34). `Vaguely Right` is a daily guessing game where Jev places your answer on a spectrum and scores the distance (C1, 2026-10-13, anecdotal).
- The strongest counter-example: in the 100-puzzle grid benchmark, Jev picked an optimal move in 90 % of 495 fixed positions but finished only 57 of 100 games, while Gemma 4 26B finished 61, DeepSeek V4.1 Flash 60, and a reasoning configuration 80 (P35, community-run). Inferred: a per-step accuracy of 90 % still compounds into half the tasks failing, which is the same arithmetic that governs a 94 % Room question over a long story.

**What fails in games (known and inferred).** Every game report has the same shape: the model is never allowed to invent a move, the option list is closed, and code validates the answer against the engine. Where that discipline is missing, the demo is not evidence. No report shows Jev writing or judging prose quality, which is the part Chronicler needs most.

## Use 5: tips on writing the questions

These come from the vendor docs (P2, P3), our own measurements, and independent audits. I mark where they disagree with our practice.

**Shape of the question.**
- Ask one atomic question, not a compound one. "Is the customer angry and asking for a refund" is two Nouls (P3). TypeSafe calls decomposition "probably the most important concept in this guide" (P2).
- Phrase it so that a high number means yes. An inverted question ("is the message free of personal data") gets read backwards by later code (P3).
- A statement works as well as a question. Try both on your own data and keep the better one (P3).
- Name both sides of a comparison. Our own test is the clearest evidence: "a line is spoken by Julian rather than by another Character" reached AUC 0.972 where naming only Julian was at chance (jev.md). The audit finds the same: a Choice pulls toward the word "heads" rather than the option key (P20).
- Define the boundary with `criteria` true/false descriptions when the boundary is subtle, and with `what`, `not_for` and `examples` per option when two options are easily confused (P2, P3). Keep the field names the same across options so the model can compare them.
- Put data in named fields, not spliced into a sentence. Use backticked paths such as `ticket.message` to point at a value (P2). Our test agrees: sending the Narration alone as a string, with the Input inside the question, dropped yes answers from 29 to 4 (jev.md).

**Thresholds and calibration.**
- Start at 0.7 for yes and 0.3 for no, and use the band between them for a third path: a person, or a bigger model (P3, P2). Marinara's equivalent is a 0.5 default with a per-agent override (P16).
- Fit the threshold per question on labelled answers, and keep the fitted number next to the question. The threshold does not carry from one question to another (jev.md).
- Do not fit a threshold to a handful of cases (P3 says this explicitly). Our 0.3 was fitted on 80 cases and is therefore optimistic. Inferred: a second case set is the check, as jev.md already says.
- Probabilities are not comparable between models, so a threshold belongs to a model version as well as to a question (P16). One third-party reading says 1.13 answered 0.99 on a target whose true answer was a distribution, and 1.14, trained on soft targets, answered 0.52 (C9, 2026-10-19, secondary and unverified by me). Inferred: pin the version in a threshold's name, as TypeSafe advises for reproducibility (P8's `jev-latest` note).
- One Noul per option, then normalise, beat one Choice when the real answer is a distribution. On the audit's held-out targets this cut Brier error from 0.067 to 0.003, and on ChaosNLI and DICES the normalised Noul came closer to the human vote distribution than Choice (P20). This is the most actionable independent finding in the whole survey, and it pushes against our current one-Choice design for the Room.
- Choice probabilities are a step function on stated base rates: moving a base rate from 45 % to 55 % moved the answer by 0.59 to 0.89 where the correct move is 0.10 (P20).
- Do not trust a probability on a question whose answer is random. A hidden fair coin got 0.83 to 0.93 for "heads", and a hidden fair die got face 1 on 400 of 400 trials at a mean of 82.9 % (P20, C3). Inferred: use Nouls for "is this true", never for "what will the dice do".
- Read `confidence` on Choice and Score, and route the low-confidence middle band somewhere safe (P2, P10).
- Keep `usage.cost` and the raw probabilities in a log so a threshold can be re-tuned over history without new calls. Two projects do exactly this (P34, "metajev"; and the classification cookbook in P8).

**Repeats and order.**
- A repeat can change the answer: 3.8 % on our data with no temperature to set (jev.md). Record one answer; do not merge two. The vendor markets self-consistency and ships a consistency cookbook, so treat drift as a measured property to watch, not a bug (P2 and its cookbook link).
- Option order was not a problem for us on 11 Rooms, and the audit found the pull came from the wording, not the position (jev.md, P20). Inferred: fix the wording before you shuffle.

**Size of the state.**
- Send only the context the question needs. TypeSafe calls the alternative "context rot" (P2).
- Keep the option list inside the limits: 255 options at most, and roughly forty when each option is a long description (P19).
- A local model in Marinara sends the last 5 messages, a name-and-description roster, and cuts at 30,000 tokens for a hosted account (P16). Our largest request was 3,711 tokens, well inside every limit (jev.md).
- Ask many questions about one state in one request: questions run in parallel and cost little extra (P2, P19, and our own 6 to 8 questions per call).
- When the cast is large, ask by name only and let code decide, rather than spilling the roster (P16).

**What to keep in code.**
- Anything a regular expression settles exactly stays a regular expression (jev.md).
- Anything that needs a step of reasoning is an LLM judge's job, not a decision model's (jev.md, P17's caveat, and the coin and die results).
- Combine the answers in code with weights you control, and escalate the uncertain band (P2, P10).

## The models found

Prices are US dollars per million input tokens, from the live OpenRouter list on 2026-12-11 (P12) unless another URL is given. Output is free for every decision model on that list. "Typed answers" means the closed answer types, not generated text.

| Model | What it is | Price | Typed answers | Who uses it, and for what |
|---|---|---|---|---|
| TypeSafe Jev 1.14 | Proprietary, hosted; the first System One model; 64 K per request, 262 K with the danger header | $0.042 | Noul, Choice, Score, Box | Judges and evals (P17), gates and cascades (P10, P11), the Jev Router (P9), SillyTavern and IF (P30, P31, P32), games (P5, P33) |
| TypeSafe Jev Router | A routing model, not a decision endpoint | priced as Jev | Choice of model and effort | OpenRouter requests that want a cost tier and a model pick (P9) |
| Cloudflare Clef, Clef-flash, Clef-omni | Open weights, Apache 2.0; 27 B, 9 B and a mixture-of-experts member; "fully Jev-API compatible" | $0.24, $0.038, $0.15 | Noul, Choice, Score, Box | Workers AI default for classification and routing; also run through NVIDIA NeMo (P14) |
| Liquid d1.2, d1.2-ultra, d1.3-ultra | Omnimodal: text, images, audio; served on the System One path | $0.02, $0.042, $0.042 | Noul, Choice, Score, Box, Boxes, Text, Number, Date, Spans | Classification, routing, scoring, reranking, extraction; Liquid's guide is written as a migration from LLM calls (P13) |
| OpenAI gpt-6-luna-decisions | GPT-6 Luna served through the Decisions API; 1.05 M context | $0.10 | Noul, Choice, Score | The obvious pick when you already have an OpenAI key (C1); multimodal "best photo" attempts (C1, failed) |
| Microsoft Decision 1.1 | Text, with images added in 1.1; 32 K | $0.042 | Noul, Choice, Score | Listed on OpenRouter; I found no usage report (P12) |
| Perplexity Decider v1.2, flash, v1.3 free | 27 B and 4 B; 262 K | $0.02, $0.01, free | Noul, Choice, Score | Listed; no usage report found (P12) |
| Google Gemini Decision 1 | Gemini served through the Decisions API; 262 K | $0.10 | Noul, Choice, Score | Listed; no usage report found (P12) |
| Baseten Base Labs: Joey 1, Groundhog 1, Elephant 1, Mammoth 1, Bison 1 | 2 B to 31 B, built on Qwen and Gemma bases | $0.01 to $0.10 | Noul, Choice, Score | Listed; a spread of sizes is the point (P12) |
| Nace.AI Drex v1.5, v2.0, drex-max, drex-max-finance | 9 B, 35 B mixture-of-experts with 3 B active, and a finance-tuned member | $0.04 to $0.06 | Noul, Choice, Score | Listed; finance is the named vertical (P12) |
| Inception Mercury Decide | Up to 14 decisions a second; System One endpoint | about $70 per million tasks (https://artificialanalysis.ai/decision-models/mercury-decide, read 2026-12-11) | Noul, Choice, Score | Listed on OpenRouter; the page said no provider had served it since 2026-11-08 (P15) |
| Open reimplementations: Laya, Open-Jev 2B and 9B, SemIf/OpenJev, von, strands-decider 2B | Free, local, Apache or MIT; speak the System One or Jev API | $0 | Noul, Choice, Score | Marinara installs Open-Jev as its built-in decision model, about 0.25 s a statement on a long chat; a NES emulator runs SemIf on a local Qwen3.5-4B (P16, P34) |
| Prometheus 2 (7 B, 8x7 B) | Open generative evaluator, absolute and pairwise, custom rubric; also used as an RLHF reward model | self-hosted | Generated score in text | Rubric grading and pairwise comparison of model answers (P22) |
| Flow Judge v0.1 (3.8 B) | Open generative judge on Phi-3.5-mini, 8 K context | self-hosted | Generated score in text | Cheap local LLM judge with a custom rubric (P23) |
| Patronus Glider | Open generative judge on Phi-3.5-mini, 8 K | self-hosted | Generated score in text | Arbitrary rubric over texts, conversations and RAG (P24) |
| Patronus Lynx (8 B) | Open hallucination judge for RAG | self-hosted | Generated verdict in text | "Is the answer faithful to the document" (P25) |
| Galileo Luna-2 | Single-token graders that return log-probabilities; sub-50 ms claimed | vendor | A number per metric | Production eval metrics and real-time guardrails; the closest published cousin of Jev's argument (P26) |
| Granite Guardian 3.1 (2 B) | Open risk detectors for prompts and responses | self-hosted | Generated verdict in text | Guardrails: harm, jailbreak, groundedness (P27) |
| RouteLLM | Trained routers on preference data | research code | A model choice, no probability | Cost cuts of 85 % on MT Bench at 95 % of GPT-4 quality (P28) |
| Not Diamond | Trained router per customer; custom routers from your eval data | vendor | A model choice | Routing across providers; legacy API retired 2026-12-16 (P29) |

Two things stand out in the table. First, Jev's price is now the middle of the market, not a bargain: at least nine models cost $0.01 to $0.04 per million input, and at least eight cost more, from $0.05 to $0.24. Second, everyone copies the same four answer types, so the interesting difference is the quality of the answers and the calibration, not the interface.

## What works, and what fails, across the reports

| Use | What works (known unless marked) | What fails |
|---|---|---|
| Judge or scorer | A binary pass/fail or a narrow rubric; steady across repeats; $0.0001 to $0.0004 a call | No reasons, so faults cannot be read; a cheap wrong judge scales its error; a broad "score quality" rubric does worse than one narrow question (C8, inferred) |
| Router, gate, cascade | Three-way approve, block, review on fixed thresholds; one verification question per draft; fail closed on a missing answer | Reranking a catalog did not beat vector retrieval (reported, P34); a verifier that does not name both sides checks nothing (jev.md) |
| State tracker | Closed Choice over known places and people; one Noul per condition; code holds the truth and the model only confirms | No answer when the call is late or over budget; drift when each step is right about 90 % of the time and the story is long (P35); a model that cannot say "unsure" will guess |
| Games and IF | Closed option lists, an illegal answer impossible by construction; the harness owns the world | Every good demo needs a harness, so the demo is weak evidence; no report of judging prose quality; coin and die questions get confident nonsense |
| Writing questions | Atomic, positively phrased, both sides named, structured state, a fitted threshold per question | Fitting a threshold to a handful of cases; assuming one threshold works for two questions or two models; using one Choice where the answer is a distribution (P20) |

The most important cross-cutting failure, in my reading: **a decision model replaces a prompt, so it inherits every ambiguity the prompt had, and hides it behind a number.** The threshold, the option list and the wording become the whole contract.

## What this means for Chronicler

Inferred and kept short. Nothing here is a decision; it is input for issues 07, 12 and 75.

**For our judges (issue 07).**
- Use Jev for the pass/fail or bounded part of a rubric, and keep the reasoning judge for the part that needs a reason. LangChain's result, and its own caveat, is the same split our [jev.md](../../wayfinder-maps/prompt-evals/assets/jev.md) verdict reached from the other direction.
- Prefer a three-way answer (pass, review, fail) over a binary one. Every shipped gate in the sources does this, and it costs nothing: the band between two thresholds is code, not another call.
- A Judge should expose the probability, not only the verdict, and a trial should record it. That is what makes a threshold re-tunable over history without new calls.

**For a Jev-first Quantifier (issue 12).**
- The public pattern is Jev as a fast check with a large model behind it, not Jev alone. Our plan to measure "Jev first, LLM when unsure" is the same shape as the cascade in P11, and the cascade's published result is the right prior: most cases never reach the big model.
- Two concrete candidates the survey adds to the trial. First, one Noul per Room, normalised, against one Choice over the Rooms: the audit says Choice handles a distribution badly and Noul handles it well (P20). That is a design our own test did not try. Second, keep our `off_map` Noul, which already carries the movement gain.
- The 90 % per-step to 57 % per-task result (P35) is the strongest argument for the engine reconciling state in code and treating Jev's answer as one input. A Quantifier that is 94 % right per Narration still drifts over a hundred Narrations.
- Marinara's shipped defaults are worth copying as constraints: a per-statement time limit with "late means no answer", a fixed state window, a per-answer threshold, and a rule that consent, content warnings and safety never depend on a decision.

**Where the evidence is thin.** All of it is about classification, gating and routing. Nothing public measures a decision model on story state across a long Game, which is exactly what issue 12 would measure. Guessed: our own 80 cases are still the best evidence for that question, and the survey mainly says which designs to compare.

## Where I found nothing

- **No report of Jev judging prose quality.** Every "judge" use I found scores a binary or bounded property: pass/fail, grounded or not, which category. No one reports Jev scoring the quality of a narrative.
- **No measured accuracy for the shipped roleplay integrations.** Marinara, `ST-jeved` and `rp-director` document their statements and their fallbacks, and none publishes an error rate on real chats.
- **No AI Dungeon, KoboldAI, NovelAI or Discord-bot use of Jev.** Searches returned nothing. The interactive-fiction uses I found are one inkjs wrapper and two SillyTavern extensions.
- **No independent replication of LangChain's judge experiment.** One post, one dataset of 5 runs.
- **No paper on decision models for narrative or game state tracking.** The nearest research is on calibration (P20) and on single-token evaluation (P26).
- **No published use of a reward model as the fast scorer in this pattern.** Prometheus 2 is offered as a reward model as well as a judge (P22), but I found no project that uses one as a Jev-style scorer.
- **No third-party guide to the OpenCode Go System One path.** OpenCode documents the plan and the model entry, and two community repos call the endpoint (P36, P37), but there is no usage guidance like OpenRouter's cookbooks.

## Problems of the environment

1. **The free Exa search quota ran out.** Searches returned `429 rate limit reached` several times, and some queries had to be rerun or replaced with direct fetches. There is no Exa key configured. This is the main reason some topics have thin sourcing.
2. **GitHub code search is not available without a token, and `grep.app` answers with a Vercel checkpoint.** I could not do the literal code search for `api/alpha/decisions` the ticket asked for. I used GitHub's unauthenticated repository search, raw README files, and two curated lists instead. A token would close this gap.
3. **Reddit pages do not extract.** `fetch_content` returned "Could not extract readable content" for r/LocalLLaMA and r/SillyTavernAI. Those claims come from search snippets and are marked anecdotal.
4. **Two cited URLs 404.** The "Jev Can't Be Calibrated" blog post (`alexmolas.com/2026/09/23/jev-calibration.html`) is gone, so I cited the Hacker News thread and its author's reply instead; `artificialanalysis.ai/decision-models` also 404s, so the Mercury figure comes from the per-model page.
5. **One source could not be opened at all.** The "Jev reranking is not a free win" claim is an X post that I could only read through the curated list's summary. It is marked as reported, not verified.
6. **No paid calls were made**, so every number here is someone else's measurement. The one live request was the free OpenRouter model list.
