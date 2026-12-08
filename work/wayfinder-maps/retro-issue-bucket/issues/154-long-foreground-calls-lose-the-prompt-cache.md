# A sub-agent's foreground call longer than five minutes makes its next turn re-read the whole context

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Sub-agents run on the 5-minute prompt cache (owner, 2026-12-08). A sub-agent that waits on one foreground bash call for longer than that loses its cache, and its next turn writes the whole context again. Should sub-agents get the long cache, should they keep each call under 5 minutes, or is the cost accepted?

## Context

Source: `/retro` 2026-12-08, the coordinator session of issue 68 (`01a25333`, branch `browser-slot`) and its subagent sessions (strong-implementer `01a25334`, comment fixer `01a25356-09ca`, code-review fixer `01a2535d`).

- **known** The strong-implementer ran three cross-checkout proofs as single foreground calls of 6 min 16 s, 5 min 5 s and 5 min 14 s. Its session file shows `cacheRead` 0 with `cacheWrite` 158,532 at 01:29:57 and 165,966 at 01:40:48, each right after a long call. Those two turns cost $1.64 of the session's $5.95 (28 %).
- **known** The global pi settings have `"cacheWarming": "idle"`, and the environment has `PI_CACHE_RETENTION=long`. The owner said on 2026-12-08 that sub-agents still run on the 5-minute cache, so these settings do not protect them.
- **known** `AGENTS.md` asks for every build in the foreground with the bash timeout at 1200 s. The full gate took 217 s and 260 s on 2026-12-08. A browser run that waits for the browser slot, or runs beside another, took 290 s or more.

## Options to decide

- **A.** Sub-agents get the long cache (a pi or sub-agent extension setting, if one exists). This costs more per cache write.
- **B.** A sub-agent splits a run it expects to pass 5 minutes: it starts the run with `&` and a log file, then checks it with short foreground calls. `ENVIRONMENT.md` or the sub-agent brief says so.
- **C.** Nothing: calls this long are rare outside proof work.
