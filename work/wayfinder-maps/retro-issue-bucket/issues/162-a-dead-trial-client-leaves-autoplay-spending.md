# A trial client that dies leaves Autoplay playing, and its pack is lost

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`scripts/trial.py run` starts Autoplay on a probe server and writes the pack only at the end. When the client dies, the server keeps playing and spending, and nothing of the run is saved. Should a trial stop Autoplay when its client goes, and write its pack as it goes?

## Context

Source: `/retro` 2026-12-12 of prompt-evals ticket 08, coordinator session `01a25c6f`.

- **known** Ticket 08's first agent (a21) started 3 probe servers with `python build.py run … &` from bash, and 3 `trial.py run` clients against them. The session crash (ticket 161) killed the clients with `TimeoutError: timed out` at 23:50. The servers' parent shells belong to init, so they outlived the agent. They kept playing Autoplay until the coordinator killed them at about 00:00: 22, 24 and 25 Cycles of 100.
- **known** The three pack folders under `~/.local/share/chronicler-evidence/prompt-evals/ticket-08/autoplay/*/trial-1/` are empty, because `trial.py` writes the pack after the last Cycle. The calls are still in the probe databases (`db/eval08_*.db`, table `llm_messages`), and they were the evidence for issue 78.
- **inferred** A client killed by the kernel (SIGKILL) cannot run a clean-up handler. Only a server-side rule (Autoplay stops when no client asks for its state for N seconds) or a cost cap on the server would stop it.
- **known, 2026-12-12** [Issue 80](../../../issues/closed/80-feature-link-each-llm-message-to-its-game-and-keep-1000.md) answers the lost pack: each LLM message records its Game, the engine keeps 1,000 of them, `trial.py run` writes each call of its Game to `calls.jsonl` as the trial plays, and `trial.py rebuild <pack> --db <db>` rebuilds the whole pack (calls, story, a `run.json` whose stop reason says the client died) and exports it. Rows written before the migration have no Game, so the ticket-08 runs stay lost. What stays open here is the server side: Autoplay keeps playing, and spending, after its client dies.

## Options to decide

- **A.** `trial.py` writes each call to the pack as it reads it, and stops Autoplay on SIGTERM, SIGINT and normal errors. It does not help on SIGKILL.
- **B.** A probe server started for a trial gets a time or Cycle limit from `trial.py` (for example, the Autoplay Cycle count is already the limit, and the server exits when Autoplay ends).
- **C.** A brief rule: a coordinator that loses an agent kills its probe servers first. This is what happened by hand.
- **D.** Nothing: the cost was small (about 70 Cycles of DeepSeek V4.1 Flash).
