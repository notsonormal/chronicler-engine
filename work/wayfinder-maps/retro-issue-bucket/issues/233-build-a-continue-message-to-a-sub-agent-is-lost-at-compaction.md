# A message that continues a sub-agent is lost when the sub-agent compacts

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `pi-inline-subagents` put a continue message (`subagent_send` to a finished child) back after a compaction, as it does for the child's first task?

## Context

Source: `/retro` 2026-12-20 of the issue 104 branch session (Rust branch `issue-104/busy-state-gap-scenarios`, sub-agent `a7`, `strong-implementer`).

- **known** The coordinator sent `a7` a fix round of about 20 numbered items with `subagent_send`. `a7` did items A1 to A10 and answered: "The summary cut off your list after item 10, so I do not know item 11 or anything after it." The coordinator had to send the rest again.
- **known** `pin-task.ts` in `/workspace/agent-extensions/pi/extensions/pi-inline-subagents/` pins only the child's first task (`this.task`, `child.ts` near line 395). Decision 150 of this map covers that case. A continue message (`continue()`, `child.ts` near line 298) is a later user message, so the summary keeps only its first 256 words.
- **inferred** A long fix round is the normal shape of a `/simple-after-plan` step 3 continue, so every such round with a compaction can lose its end. Here the child said so. A child that does not notice drops the items silently.

## Done when

1. After a compaction, the child sees in full the newest continue message that it has not finished, as well as its first task. The same `context` event as decision 150 does it.
2. A `node --test` case in `pin-task.test.ts` covers a session with a first task, a continue message and a compaction after the continue.
