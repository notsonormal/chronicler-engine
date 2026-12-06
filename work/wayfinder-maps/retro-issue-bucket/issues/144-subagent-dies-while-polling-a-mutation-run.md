# A sub-agent that polls a long mutation run loses its work when it dies

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The implementer of unclebob ticket 31 started a three-hour mutation run and then polled it with `sleep` in one turn. Its process ended during a poll, and nothing reported the loss. Must a sub-agent stop after it starts a long run and hand the result to the coordinator?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a2474f` and its implementer session `01a24809` (ticket 31, worktree `write-ahead-test-rule`).

- **known** The implementer deleted 11 tests and started `python build.py mutants start --all --file …` at 21:09 (run `20261205-210944-all`, 222 mutants).
- **known** It then ran `sleep 1750` / `sleep 1780` followed by `mutants status`, four times. The session file ends at 22:43:54 with a `sleep 1780` call that has no result. The run was at 115 of 222.
- **inferred** The process died during the sleep. No error is in the session file, and the coordinator got no report. The owner noticed at 00:37 ("it's likely that the agent stopped running").
- **known** The run finished on its own (164 caught, 3 new survivors). The coordinator read the result and finished the ticket: restored 2 tests, ran a proof run and `--no-browser`, wrote the report.
- **known** The delegated brief asked the implementer to run the mutation proof itself and report the verdicts.

## Options to decide

- **A.** A brief line in the chief-of-staff skill: a sub-agent starts a run longer than about 30 minutes, reports the run id and its state, and stops. The coordinator reads `mutants status` and the result, then resumes the sub-agent or finishes the work.
- **B.** The same rule in the wayfinder skill, for a ticket whose proof is a mutation run.
- **C.** No change: a dead sub-agent is rare, and the run survives it.
