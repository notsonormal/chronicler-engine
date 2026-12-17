# Decide how `pi-inline-subagents` falls back to another model when a role's provider is full or fails

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

Sometimes the provider of a sub-agent's role has no free place, or the model call fails on a rate limit. Should `pi-inline-subagents` then start the sub-agent on a fallback model, and not wait or fail? If yes, what starts the fallback, and which roles may use it?

## Context

Source: the 14-day code review session of 2026-12-17 (main checkout, reviewers launched from 00:24 to 01:51). The owner asked for this ticket on 2026-12-17.

- **Known:** `pi-inline-subagents` (`notsonormal/agent-extensions` `v0.1.11`, loaded by `.pi/settings.json`) lets at most 5 sub-agents of one provider run at once, counted over every pi session on the machine. The others wait in order (`pi/extensions/pi-inline-subagents/run-limit.ts`, `place-holder.ts`).
- **Known:** in the review, seven `reviewer` sub-agents on `anthropic` waited at places 7 to 13. The five that started at about 00:30 were still running after more than an hour. The `opencode-go` sub-agents of the same review started at once and finished first. The review took about 2 hours, and the queue on `anthropic` was most of that wait.
- **Known:** a role file (`~/.pi/agent/agents/*.md`) gives one `model`. `roles.ts` reads `name`, `description`, `model`, `tools` and `thinking`, and no fallback key.
- **Known:** a model call that ends with `stopReason: "error"` makes the sub-agent fail (`child.ts:319`). There is no retry and no other model.
- **Known:** the parent can already pick another model by hand: the `subagent` tool takes `model`. It cannot see in advance how long a queue is. It learns its place only after the start.
- **Known:** `pi-herdr-delegate` in the same repo has `spare_model`, the opposite case: it uses a second model while the Anthropic subscription has spare 5-hour capacity. It reads the state file of `rate-limit-wait`, and that state file has the use of the 5-hour and 7-day windows.
- **Inferred:** a fallback model is weaker than the role's model for the `strong-*` roles. Those roles exist because a wrong judgement is expensive (`AGENTS.md`, Sub-agents). A silent fallback could weaken a final pre-merge review.

## Options

- **(A) Fallback on a long queue.** A role names `fallback_model`. When its place in the queue is above a limit, or it has waited longer than a limit, the sub-agent starts on the fallback model.
- **(B) Fallback on a failure.** When the model call fails on a rate limit or on a provider error, the sub-agent is started again on `fallback_model`.
- **(C) Both (A) and (B).**
- **(D) No automatic fallback.** When the `subagent` tool queues a sub-agent, it returns the queue length of each provider. The parent can then stop the sub-agent and start it again on another model by hand.

For (A), (B) and (C), also decide:

1. Do the `strong-*` roles get a fallback, or must they wait?
2. Can the parent turn the fallback off for one call (for example, `fallback: false`)?
3. How does the parent learn that a fallback model ran? For example, the answer and the list row could name the model.
4. What is the limit for (A): a place in the queue, a wait time, or both?

## Recommendation

(C) for `reviewer`, `implementer` and `scout`, and no fallback for `strong-*` roles. The parent can turn it off for each call, and the answer names the model that ran. The limit for (A) is a wait of about 10 minutes. A place in the queue says little about how long the five running sub-agents still need.
