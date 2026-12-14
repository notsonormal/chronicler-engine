# A sub-agent that starts background sub-agents loses its final report

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How should a delegate that starts its own background sub-agents make sure its full final report reaches its parent, when late messages from its children resume it after it has answered?

## Context

- **Source:** Retro of the `test-suite-lean` coordinator session `01a27189` (2026-12-13 to 2026-12-14) and its sub-agent sessions.
- Seen 3 times: ticket 12 build (`2026-12-13T23-32-49-496Z_01a271c0-7ad2`), the ticket 08 after-plan pass (`…01a271c0-e16b`) and the integration comment fixer (`…01a275bc-68b3`). Each answered, was resumed by late child messages, and its last answer (the one the parent receives) was a short acknowledgement such as "These three messages are the same reports I read … I had already acted on them".
- The coordinator had to ask each one again ("Your earlier final report did not reach the coordinator"), costing one turn and a re-sent report each time.
- Not the same as Won't do 41 (a long report cut, with the cut naming `result.json`): here the report is replaced, not cut.
- Options to weigh: delegates run their own sub-agents in the foreground only; a delegate repeats its full report in every later answer; the brief asks for the report to be written to a file under `tmp/` and named in every answer.
