# Plan: background sub-agent answers arrive in time, and a sub-agent's report is not replaced

**Date:** 2026-12-15. Reviewed with `improve-ai-plan` on 2026-12-15. Owner accepted the lplan round on 2026-12-15.
**Status:** Released 2026-12-16 as `agent-extensions` `v0.1.11` (merged to `main`, fast-forward to `5dfd67f`); `.pi/settings.json` loads it. Ticket 171 is closed in the `retro-issue-bucket` map.
**Ticket:** 171 of the `retro-issue-bucket` map, deleted on close; its gist is in the map's Decisions so far. Full text in git history.
**Code:** `/workspace/agent-extensions/pi/extensions/pi-inline-subagents/` (repo `notsonormal/agent-extensions`). Chronicler Engine loads it from the tag `v0.1.10` in `.pi/settings.json`.

**Goal:**
- An answer from a background sub-agent reaches its parent at the next pause between tool calls, not when the parent's turn ends.
- An answer that the parent already has is not delivered again.
- A coordinator sub-agent can wait for its background sub-agents without sleeping in `bash`.
- A sub-agent knows that its parent receives only its last message, and when that message is due.

## Terms

- **Parent**: the main session or a sub-agent that started a sub-agent. The code type is `Caller` (`tools.ts`).
- **Answer box**: the answers of a parent's background sub-agents that have arrived but are not yet in the parent's conversation. Today only a sub-agent has one (`BackgroundAnswers` in `answers.ts`). The main session sends each answer to pi at once.
- **Pause between tool calls**: pi's `turn_end` event. It comes after a model reply and its tool results, before the next model call.

## Facts

Labels: **known** means read in the code or seen in a run. **inferred** means not checked.

1. **known**: A sub-agent's answer box is emptied only when its turn ends. `Child.turns()` (`child.ts`) waits for the session to go idle, then sends all held answers as one message that starts a new turn.
2. **known**: The parent of a sub-agent receives only the sub-agent's last message (`session.getLastAssistantText()` in `Child.runWith`).
3. **known**: The main session sends each answer with `deliverAs: "followUp"` (`index.ts`, `deliver()`). pi delivers a follow-up only when the agent would stop, so a busy main session sees an answer only after its final reply of the run. `pi-herdr-delegate` does the same, but no project on this machine loads it.
4. **known**: `subagent_send` to a finished sub-agent continues it and returns the new answer. It does not touch the earlier answer that is still in the answer box. So that earlier answer is delivered later as well.
5. **known**: There is no tool that waits for a background sub-agent. Its start message says "Its answer will arrive as a message; do not wait or poll for it."
6. **known**, ticket 12 build sub-agent (`01a271c0-7ad2`): it started `a10` and `a11` in the background, tried `TaskOutput {block: true}` (no such tool), slept in `bash` for 17 minutes, collected both answers with `subagent_send`, and wrote its full report at 00:52:30. The two held answers then arrived, and its reply "Both late messages … repeat what I already handled" is what its parent received.
7. **known**, reproduced on 2026-12-15 with sub-agent `a5`: start a background sub-agent, sleep 40 s in `bash`, continue the sub-agent with `subagent_send`, write a one-line `FINAL-REPORT`. The answer that reached the main session was a reply to the late held answer, not the `FINAL-REPORT` line. This run is the acceptance check (Checks, 1).
8. **known**, pi 1.10.0: a `turn_end` handler can return `{ entries: [{ type: "custom_message", … }], continue: true }`. pi writes the entries to the session after the turn's tool results and makes at least one more model call (`docs/extensions.md`, "turn_start / turn_end"; `_dispatchTurnEndBoundary` in `dist/core/agent-session.js`). The event carries `outcome`: `completed`, `aborted` or `error`.
9. **known**: Other pi sub-agent extensions avoid this failure in one or more of these ways: they forbid background sub-agents below level 1 (`avtc-pi-subagent`, `@gotgenes/pi-subagents`, `@narumitw/pi-subagents`); they have a wait tool (`pi-subagents` `bg_wait`, `@tintinweb/pi-subagents` and gotgenes `get_subagent_result wait:true`, narumitw `subagent_wait`, `@oai404iao/pi-subagent` `wait_agent`); they mark an answer as read so it is not sent again (tintinweb, gotgenes); they deliver at the pause between tool calls (tintinweb #387, narumitw, `pi-subagents`). tintinweb's changelog #387 describes our follow-up behaviour as its bug: "a parent busy with tool calls could see a finished child minutes late, after its final answer". The code is in `/tmp/research/subagent-compare/`.

## Design

One answer box per parent, for the main session too. It holds each answer with the id of its sub-agent. Answers leave the box in four ways, and only once:

| Way out | When | Parent |
|---|---|---|
| `turn_end` entry | The turn completed (`outcome: "completed"`) and the box is not empty | Both. `continue: true`, so a final reply with no tool calls is followed by one more model call |
| New turn | The parent is idle: a sub-agent's run loop (`turns()`), or the main session when an answer arrives while it is idle | Both |
| `subagent_send` result | The parent continues a finished sub-agent whose earlier answer is still in the box: the result holds that answer first, then the new one | Both |
| `subagent_wait` result | The parent waits for that sub-agent | Both (Open decisions, D1) |

The message that carries answers ends with one line:
- Sub-agent, some still running: "Still running: a7. Your run stays open until they answer."
- Sub-agent, none left: "All your background sub-agents have answered. Your parent receives only your last message, so make your next final answer complete."
- Main session: "Still running: a7." when some are, else nothing.

## Steps

Work in the worktree `/workspace/worktrees/agent-extensions/subagent-answers-in-time`, branch `subagent-answers-in-time`, based on `main` (`v0.1.10`).

1. **Answer box keyed by sub-agent** (`answers.ts`). Store `{ id, text }`. Add `takeFor(id)`, the ids still to come, and `waitFor(ids, timeoutMs, signal)`, which resolves with the answers of those ids that came before the timeout. Keep `reset()` and the per-run rule: an answer of an earlier run is dropped.
2. **Text of a delivery** (`format.ts`). One pure function builds the message from the answers, the ids still running and the kind of parent. `child.ts` and `index.ts` both use it.
3. **Caller exposes its box** (`tools.ts`). Replace `awaitBackground(child, answer)` with `answers` (the box) plus `onAnswer()`, which the main session uses for its idle path. Callers: `mainCaller` in `index.ts` and `Child` in `child.ts`.
4. **Sub-agent: deliver at `turn_end`** (`child.ts`). Add a `turn_end` handler to the inline extension that `Child.create` already makes for `pin-task`. When `outcome` is `completed` and the box is not empty, it returns the delivery as a `custom_message` entry with `continue: true`. `turns()` keeps its idle path and uses the same text.
5. **Main session: hold, then deliver at `turn_end`** (`index.ts`). An answer that arrives while the main session is idle starts a turn at once (`pi.sendMessage` with `triggerTurn: true`). Otherwise it is held. `pi.on("turn_end")` delivers it as in step 4. `pi.on("agent_settled")` handles what is left after an aborted or failed run (D2).
6. **No second delivery after `subagent_send`** (`tools.ts`). Before it continues a finished sub-agent, `subagent_send` takes that sub-agent's held answer from the box and puts it at the start of its result.
7. **`subagent_wait`** (`tools.ts`), if D1 says so. Parameters: `ids` (optional; default every background sub-agent of this parent that is running or has a held answer) and `timeout` in seconds (default 600, at most 3600). It runs inside `caller.whileWaiting`, so a sub-agent gives up its place in the run limit while it waits. It returns the answers that came, and names the ids still running ("the wait does not stop them") and the ids whose answer was delivered before. An id that is not the caller's own gives the error of `notOwnChildText`.
8. **Tool and prompt text** (`tools.ts`, `tree.ts`). The background start message says how the answer comes: at the next pause between tool calls, or through `subagent_wait`. `subagentPrompt` for a sub-agent that can delegate says: "Your run stays open until your background sub-agents answer. Your parent receives only your last message." Remove "do not wait or poll for it" if D1 adds the wait tool.
9. **README** of `pi-inline-subagents`: Use table, Nesting ("Background at every level"), Files, Tests.
10. **Release** (owner approval): merge to `main` of `agent-extensions`, tag `v0.1.11`, and change the tag in `/workspace/chronicler-engine/.pi/settings.json`. Restart pi.

## Checks

Unit tests (`node --test`, then `npm run typecheck`, both through `npm test` in the repo root):
- `answers.test.ts` (new): `takeFor` removes only that answer; an answer of an earlier run is dropped; `waitFor` resolves on the last requested id, on timeout with the ids still running, and on abort.
- `index.test.ts`: the delivery text for each of the three cases in Design.

End-to-end checks, in a pi process that loads the branch (D3):
1. The reproduction of Fact 7, unchanged. Before the fix: the main session gets a reply to the late answer. After: it gets the `FINAL-REPORT` line, and the sub-agent's session shows the earlier answer inside the `subagent_send` result.
2. The same, with the sub-agent's `bash` sleep 40 s and the background sub-agent's answer ready after about 5 s: the answer is in the sub-agent's session right after the `bash` result, before its next model reply.
3. Main session: start a background sub-agent, then run a 40 s `bash` sleep in the same reply. The answer is in the conversation right after the `bash` result, not after the final reply.
4. If D1 adds `subagent_wait`: a coordinator starts two background sub-agents and calls `subagent_wait`. Its row in the widget says `waiting for a…` while it waits, and both answers are in the tool result.

## Not in scope

- `pi-herdr-delegate`. It has the same follow-up delivery, but no project on this machine loads it.
- Answers delivered inside one long tool call. pi cannot add a message in the middle of a tool call, so a `bash` sleep still delays an answer until the sleep ends. `subagent_wait` is the fix for that case.
- Forbidding background sub-agents below level 1 (the `avtc-pi-subagent` approach). It would also fix the ticket, but a coordinator would lose its parallel slices.
- A report tool or file that the sub-agent must write.
- Changes to the run limit or to the `whileWaiting` protocol.

## What already exists

- `BackgroundAnswers` (`answers.ts`): the per-run box, `next()` and `reset()`. Step 1 extends it and adds no new class.
- `Caller.whileWaiting` and `PlaceHolder` (`place-holder.ts`): a sub-agent gives up its place while it waits. `subagent_wait` reuses it unchanged.
- The inline extension of `Child.create` (`child.ts`, `pin-task`): the place for the `turn_end` handler.
- `ownChild` and `notOwnChildText` (`tree.ts`): ownership checks for `subagent_wait`.
- `withSteers`, `endText` and `childLabel` (`format.ts`): the text of each answer, unchanged.
- pi's `turn_end` boundary with entries (Fact 8): no steer queue and no own timers are needed.

## Failure modes

| New code path | Failure | Handled |
|---|---|---|
| `turn_end` entry | pi rejects the entry, so the taken answers are lost | Partly: the entry is a plain `custom_message` of a type pi allows. If a check shows a rejection in pi's error report, put the answers back in the box. Test it in end-to-end check 2 |
| `turn_end` on an aborted or failed turn | An entry would go into a run that is ending | Yes: deliver only when `outcome` is `completed`; the rest waits for the idle path or `agent_settled` |
| Answer arrives after the last `turn_end` of a run | It is held, but no `turn_end` follows | Yes: a sub-agent's `turns()` loop takes it when idle; the main session takes it at `agent_settled` |
| Main session idle check races with a new prompt | `sendMessage` with `triggerTurn` while pi is streaming | Yes: pi then queues it as a steer (`sendCustomMessage`), which is still delivered at the next pause |
| `continue: true` on every `turn_end` with answers | A loop of model calls | No loop: the entry is added only when the box has answers, and each answer leaves the box once |
| `subagent_wait` timeout | The parent gets nothing | Yes: the result names the ids still running; the sub-agents keep running |
| `subagent_wait` with Esc or a stop | The wait never ends | Yes: `waitFor` takes the tool call's abort signal |
| Sub-agent continued after a failed run | An answer of the failed run enters the new run | Yes: unchanged per-run rule of `BackgroundAnswers` |
| The model ignores the new text and still replies to a late answer with a short note | The report is replaced again | Partly: steps 4 to 6 remove the late duplicates that caused both seen cases; the "make your next final answer complete" line covers real late answers |
| Another extension's `turn_end` handler drops `event.entries`, returns `continue: false`, or adds an invalid entry | The taken answer is lost, or enters without a model call | Accepted (review finding 3): `emitBoundary` drops all entries when one is invalid. A full fix would confirm each answer on the `entry_appended` of its message. No loaded extension does this today |
| A real late answer comes while a sub-agent writes its final report | The reply to it replaces the report | Partly (review finding 4): only the prompt and the answer footer guard it. A structural fix, such as reporting all assistant text since the last answer message, is out of scope |
| Esc during a tool call in the main session | `outcome` is `completed`, so `turn_end` adds the answer to the stopped run | Accepted (review finding 6): pi continues after tool results anyway, and the aborted signal ends the next call. The answer is in the transcript at once instead of through `nextTurn` |

## Review (`improve-ai-plan`, 2026-12-15)

Claims checked against the code: Facts 1 to 5 and 8 (files named in each). Fact 7 was run again for this plan.

Fixed in the plan during the review:
- The first draft used pi's steer queue (`deliverAs: "steer"`), as tintinweb does. pi 1.10.0 has a `turn_end` boundary with entries (Fact 8). It needs no own outbox timers, and it has no queue that Esc clears. The plan uses it instead.
- The first draft changed `pi-herdr-delegate` too. No project here loads it, so it is out of scope.
- The first draft dropped the held answer on `subagent_send`. That loses the earlier answer when the new one is short. Step 6 puts it in the result instead.
- Added the agent's own failure modes: an answer after the last `turn_end`, and an aborted turn.
- Added end-to-end check 1 as a before-and-after check: it fails on `v0.1.10` today (Fact 7).

Blast radius: `Caller` has two implementations, `mainCaller` (`index.ts`) and `Child` (`child.ts`). `awaitBackground` has one caller, `runAndAnswer` (`tools.ts`). The main session's change affects every project that loads the extension at the new tag: three on this machine, each pinned to its own tag, so only Chronicler Engine changes at step 10.

Wiring: `subagent_wait` is registered by `subagentTools`, which `index.ts` calls for the main session and `tools.ts` passes as `customTools` to a sub-agent that may delegate. The `turn_end` handlers are registered in `index.ts` (main) and `Child.create` (sub-agent).

Rules: `agent-extensions` has no coding standards file. Tests follow the README rule: only modules without pi imports get automated tests, and the run loop is checked end to end.

## Decisions

The owner accepted all of these on 2026-12-15, with the recommended option each time: D1 add `subagent_wait`; D2 an answer during a run stopped with Esc waits for the next message (`nextTurn`); D3 the agent runs the four end-to-end checks with `pi -p -e <worktree extension>`, for these checks only. Also accepted: keep background sub-agents below level 1, change the main session's delivery too, include a held answer in the `subagent_send` result, and leave `pi-herdr-delegate` out.

The options as they were asked:

1. **D1: Add `subagent_wait`?** Options: add it (step 7); leave it out, and let a coordinator end its turn or sleep in `bash`. Recommendation: add it. The coordinator of Fact 6 looked for a wait tool first, and 5 of the 6 compared extensions that allow background sub-agents in a sub-agent have one.
2. **D2: An answer that arrives during a main-session run that you stop with Esc.** Options: it starts a new turn as soon as the run stops (Claude Code and tintinweb); it waits and goes in with your next message (`deliverAs: "nextTurn"`). Recommendation: wait for your next message, because Esc means stop. The widget's hint line already says that the sub-agent finished.
3. **D3: Who runs the end-to-end checks?** They need a pi process that loads the branch. Options: you restart pi on the branch and run the four checks; I run `pi -p -e <worktree extension>` from `bash` for these checks only (the README's own test method); I drive a pi pane with `hc`. Recommendation: allow `pi -p` for these checks. The sub-agent rule "never start pi from bash" otherwise forbids it.

## Build result (2026-12-16)

Branch `subagent-answers-in-time` in `/workspace/worktrees/agent-extensions/subagent-answers-in-time`, 4 commits on `main` (`v0.1.10`). `npm test` (node tests and typecheck) passes after each commit.

1. `063bd5f` Each answer once: the box keys answers by sub-agent, and `subagent_send` puts a held answer at the start of its result. It fixes both seen cases alone, so it can be released alone.
2. `c866aae` Delivery at `turn_end`, for the main session and sub-agents; Esc rule (D2).
3. `60ea53d` `subagent_wait` (D1), tool and prompt texts, README.
4. `5dfd67f` Fixes from the `strong-reviewer` review.

Deviation from step 3: the `Caller` keeps `awaitBackground` and adds `answers` (the box); there is no separate `onAnswer` on it. The main session's box calls its own `onAnswer`.

End-to-end checks with `pi -p --agent-dir <clean dir> --no-extensions -e <branch>` (the clean agent folder keeps the global permission extension out of the sub-agents). All four pass on the final head:
1. The reproduction: the main session gets the `FINAL-REPORT` line; no copy of the answer comes after it.
2. In the level-1 session, the background answer is right after the `bash` result, before the next model reply.
3. The same in the main session.
4. `subagent_wait` returns when the second of two slices answers, with both answers.

Not checked end to end: Esc in the main session, an answer that comes while the main session is idle, compaction. The `subagent_send` path with a held answer is now rare (the answer must come while the model writes its reply) and is covered by unit tests only.

Review (`strong-reviewer`): no path delivers an answer twice. Fixed: a background `subagent_send` lost its held answers when the run limit failed (finding 1); an answer held during an idle compaction that failed, or a `/tree` summary, waited for the next prompt (finding 2); after Esc, a later idle answer pulled the held ones into a turn (finding 5); text and duplicate-code findings. Accepted risks are in Failure modes.
