# Find which idea groups match problems from the last 60 days of sessions

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

For each of the 30 groups in [the draft groups](../assets/candidate-groups.md), which problems from the sessions of 2026-09-29 to 2026-11-28 would the group address? And which recurring problems does no group address?

## Context

The owner wants to weigh the groups against the problems the work actually had, not against the comparison pages.

Sources, in this order:

1. The distilled records, because they already cite sessions: the tickets, `audit.md` and Won't do list of `work/wayfinder-maps/retro-issue-bucket/`, and `work/wayfinder-maps/weekly-retro-2026-11-04/assets/` (`README.md` and `findings/sessions-owner.md`, `findings/sessions-delegates.md`, `findings/tooling-env.md`). Also any retro or friction pack under `work/_closed/` from that window, for example `agent-workflow-friction`.
2. The raw sessions: `~/.pi/agent/sessions/--workspace-chronicler-engine--/*.jsonl`, about 1,414 files in the window (1.4 GB). About 622 are owner sessions and the rest are delegates, whose `session_info` line has a name starting `delegate ·`. Each line is JSON; entries of `"type":"message"` with `message.role` `user` hold what the owner wrote. Read the owner's messages, not whole files. Owner corrections ("no", "that's wrong", "you didn't", "again") and repeated complaints are the strongest evidence. Use a script to extract and search them; do not read 1.4 GB by hand.

## Output

`../assets/overlap-session-problems.md`:

1. Method: the sources read, the scripts or searches run, and the number of owner messages scanned.
2. One section per group, in the draft's order: each problem it would address, with evidence (session file name and date, a short quote of the owner, or the record that cites it), and how often it recurs (count of sessions, with the search used). A group with no evidence says "no evidence found", with the searches tried.
3. "Problems no group covers": recurring problems from the sessions that match no group, with the same evidence.
4. A summary table: group number, number of problems, number of sessions, the strongest example.

Do not judge whether a group is worth adopting. Report evidence only, marked known, inferred or guessed.

## Answer

Every one of the 30 groups matches at least one problem from the window. 28 groups also have owner turns behind them. Groups 3 and 10 rest on records only. The reading is [Which session problems each idea group would address](../assets/overlap-session-problems.md).

The scan covered 1,407 session files from 2026-09-29 to 2026-11-28. 622 of those sessions are the owner's, with 2,112 typed owner turns. 784 are delegate sessions, and one file has no user turn. Each group names one search over the owner turns, so every count can be run again.

Group 3 has no owner phrase. Even so, 9 tests that cannot fail sit in 8 of 67 reviewer reports. Group 10 has none either, and rests on one panic and one research note.

Six problems recur and no group names them. They are grilling volume, the state of a map, harness churn, the shared checkout, the docs tree, and a model workaround with no exit test. The retro map is itself a case of the second one: 37 ticket files sit in it, and its open list names 22.

Each item is marked known, inferred or guessed. Nothing is ranked.

## Comments

- 2026-11-28 (owner, via the coordinator): Many entries rest on one or two owner quotes. A single quote shows that a problem happened once, not that it recurs, and it is not a reason to do or not do a group. Only the counted entries show a pattern.
