# A decision made after a background agent starts cannot reach it

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

How does a decision that the owner makes mid-run reach a background sub-agent that is already working?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../../_closed/unclebob-quality-tools/map.md)).

- **known** The owner put `tests/http/requires_migration/` out of ticket 29's scope after the phase 2 agent started. The coordinator wrote it into the ticket, but the agent worked from its brief and deleted 62 quarantine tests. The coordinator restored them.
- **known** `subagent` has no way to send a message to a running sub-agent; only a new run, or a resume after it ends.
- **known** 2026-12-05: a session reload killed a background implementer mid-edit (ticket 132 review fixes), leaving half-edited files with no report; a new agent had to read the diff to resume.
- **inferred** A long agent that re-reads its ticket between batches would have seen the line.

## Options to decide

- **A.** Briefs for long batch work say: re-read the ticket file before each batch; it may gain decisions.
- **B.** The coordinator stops and restarts the agent when a decision changes its scope.
- **C.** Nothing: the coordinator checks the diff against later decisions, as it did here.
