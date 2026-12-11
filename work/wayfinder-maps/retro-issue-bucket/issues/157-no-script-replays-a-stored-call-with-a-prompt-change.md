# No script replays a stored LLM call with a prompt change, so each prompt trial writes its own

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Two sessions on the same day each wrote their own throwaway tool to send stored LLM calls again with one prompt change, N times, and to compare the answers. `scripts/trial.py` plays a whole Autoplay run on a probe server, so it cannot answer "does this one prompt change alter the answer at this point of the story?". Should a kept script do that replay, and what must it cover?

## Context

Source: `/retro` 2026-12-09 of the issue 59 coordinator session `01a24bc7` (Author's Note), with the issue 73 prompt-trial sub-agent `01a25cd5` of the chief-of-staff session `01a25c6f` as the second case.

- **known** Issue 59 asked for a trial of the Author's Note. The coordinator wrote `tmp/an_trial/trial.py` (about 90 lines) in the worktree `authors-note`. It reads `raw_request_json` from `llm_messages` in `/workspace/chronicler-engine_manual_plays/db/chronicler_3000.db`, rewrites the request into three versions with regular expressions, and sends each version 8 times to OpenRouter. It also wrote `judge.py` (about 80 lines), which has two other models rate each answer without knowing its version.
- **known** The first judge run lost all 72 GLM 5.3 verdicts. With `max_tokens: 400` the model spent its tokens on reasoning and gave empty content; the script retried 5 times per answer before it gave up. A second run with `max_tokens: 3000` and `reasoning: {effort: low}` worked. Cost: one wasted run of 360 calls.
- **known** On the same day the issue 73 trial sub-agent added a temporary `src/trial_replay.rs` and a reader in `src/application/agents/quantifier/utils/parser.rs` ("TEMPORARY, issue 73 prompt trial") to its worktree, to replay stored Quantifier calls from trial packs.
- **inferred** A replay works on a stored request as the provider got it, so it skips the probe server, the setup file and the Autoplay restarts. It suits a question about one place in the prompt. `trial.py` suits a question about a whole story.
- **unknown** Whether the owner wants the replay to go through the engine's own Connection code (keys from `.env`, the provider adapter) or straight to the provider, as both throwaway tools did.

## Options to decide

- **A.** A `replay` subcommand in `scripts/trial.py`: it reads stored calls by id from a DB or a trial pack, applies a named edit (a Python function, or a find-and-replace file), sends each version N times, and writes a pack that `compare` reads.
- **B.** A blind-judge step next to it: a rubric file and judge models; it shuffles the answers and writes a table for each version. It sets a token limit that leaves room for reasoning.
- **C.** Both A and B.
- **D.** No script. A note in the layout-trials map says how to replay by hand, and warns about reasoning models with a small `max_tokens`.
